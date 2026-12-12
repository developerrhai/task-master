// Package middleware holds the shared HTTP middleware chain:
// request ID -> recover -> logger -> CORS -> rate limit -> auth -> tenant -> module -> authorize.
package middleware

import (
	"context"
	"net/http"
	"regexp"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/rhai/taskmanager/backend/internal/apperror"
	"github.com/rhai/taskmanager/backend/internal/logger"
	"github.com/rhai/taskmanager/backend/internal/principal"
	"github.com/rhai/taskmanager/backend/internal/request"
	"github.com/rhai/taskmanager/backend/internal/response"
)

// Func is a standard middleware.
type Func = func(http.Handler) http.Handler

var safeID = regexp.MustCompile(`^[A-Za-z0-9._-]{8,64}$`)

type logKey struct{}

// logFields is filled by later middleware so the access log can show who called.
type logFields struct{ company, user uuid.UUID }

// RequestID sets X-Request-ID, the request logger and client metadata.
func RequestID(trustProxy bool) Func {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := r.Header.Get("X-Request-ID")
			if !safeID.MatchString(id) {
				id = uuid.NewString()
			}
			w.Header().Set("X-Request-ID", id)
			ctx := request.WithID(r.Context(), id)
			ua := r.UserAgent()
			if len(ua) > 300 {
				ua = ua[:300]
			}
			ctx = request.WithMeta(ctx, request.Meta{IP: request.ClientIP(r, trustProxy), UserAgent: strings.ToValidUTF8(ua, "")})
			ctx = logger.With(ctx, logger.From(ctx).With("request_id", id))
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

// Unwrap lets http.ResponseController reach the flusher (server-sent events).
func (s *statusWriter) Unwrap() http.ResponseWriter { return s.ResponseWriter }

func (s *statusWriter) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

// Logger writes one access-log line per request.
func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		f := &logFields{}
		next.ServeHTTP(sw, r.WithContext(context.WithValue(r.Context(), logKey{}, f)))
		attrs := []any{"method", r.Method, "path", r.URL.Path, "status", sw.status, "duration_ms", time.Since(start).Milliseconds()}
		if f.user != uuid.Nil {
			attrs = append(attrs, "user_id", f.user, "company_id", f.company)
		}
		logger.From(r.Context()).Info("request", attrs...)
	})
}

// Recover turns a panic into a 500 problem response; no stack ever reaches the client.
func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				if v == http.ErrAbortHandler {
					panic(v)
				}
				logger.From(r.Context()).Error("panic", "value", v, "stack", string(debug.Stack()))
				response.WriteError(w, r, apperror.Internal("panic", nil))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// SecurityHeaders applies headers that suit a JSON API.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		// The API only returns data: nothing it sends may be rendered, framed or cached.
		// Handlers that serve files (signed local storage) set their own policy afterwards.
		h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Cache-Control", "no-store")
		h.Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains")
		next.ServeHTTP(w, r)
	})
}

// CORS allows only the configured origins, with credentials.
func CORS(origins []string) Func {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin != "" && originAllowed(origins, origin) {
				h := w.Header()
				h.Set("Access-Control-Allow-Origin", origin)
				h.Set("Access-Control-Allow-Credentials", "true")
				h.Add("Vary", "Origin")
				h.Set("Access-Control-Expose-Headers", "X-Request-ID, Retry-After")
				if r.Method == http.MethodOptions {
					h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
					h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Request-ID, X-Requested-With")
					h.Set("Access-Control-Max-Age", "600")
				}
			}
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// originAllowed supports one "*" inside a pattern (staging preview domains only).
func originAllowed(origins []string, origin string) bool {
	return slices.ContainsFunc(origins, func(p string) bool {
		prefix, suffix, wild := strings.Cut(p, "*")
		if !wild {
			return p == origin
		}
		return len(origin) >= len(prefix)+len(suffix) && strings.HasPrefix(origin, prefix) && strings.HasSuffix(origin, suffix)
	})
}

// CSRF protects cookie-authenticated endpoints with a custom header and an Origin check.
func CSRF(origins []string) Func {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if r.Header.Get("X-Requested-With") != "rhai" || (origin != "" && !originAllowed(origins, origin)) {
				response.WriteError(w, r, apperror.New(http.StatusForbidden, apperror.CodeCSRF, "The request could not be verified."))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// ByIP and ByUser are rate-limit keys.
func ByIP(r *http.Request) string { return request.MetaFrom(r.Context()).IP }

func ByUser(r *http.Request) string {
	if p, ok := principal.From(r.Context()); ok {
		return p.UserID.String()
	}
	return ByIP(r)
}

// RateLimit allows `limit` requests per window for each key. A limiter outage fails open.
func RateLimit(l *Limiter, name string, limit int, window time.Duration, key func(*http.Request) string) Func {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			n, reset := l.Hit(name+":"+key(r), window)
			if n > limit {
				w.Header().Set("Retry-After", strconv.Itoa(int(reset.Seconds())+1))
				response.WriteError(w, r, apperror.New(http.StatusTooManyRequests, apperror.CodeRateLimited, "Too many requests. Please wait and try again."))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
