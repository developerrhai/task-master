package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/rhai/taskmanager/backend/internal/apperror"
	"github.com/rhai/taskmanager/backend/internal/auth"
	"github.com/rhai/taskmanager/backend/internal/principal"
	"github.com/rhai/taskmanager/backend/internal/response"
)

// PrincipalLoader checks that the session, user and company are all still active.
type PrincipalLoader interface {
	Load(ctx context.Context, claims auth.Claims) (principal.Principal, error)
}

// Authenticate verifies the bearer token and puts the Principal in the context.
func Authenticate(tokens *auth.Tokens, loader PrincipalLoader) Func {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			if !ok {
				response.WriteError(w, r, apperror.Unauthorized())
				return
			}
			claims, err := tokens.ParseAccess(raw)
			if err != nil {
				response.WriteError(w, r, apperror.Unauthorized())
				return
			}
			p, err := loader.Load(r.Context(), claims)
			if err != nil {
				response.WriteError(w, r, err)
				return
			}
			if f, ok := r.Context().Value(logKey{}).(*logFields); ok {
				f.company, f.user = p.CompanyID, p.UserID
			}
			next.ServeHTTP(w, r.WithContext(principal.With(r.Context(), p)))
		})
	}
}

// RequireCompany guards company routes.
func RequireCompany(next http.Handler) http.Handler {
	return guard(next, func(p principal.Principal) bool { return p.CompanyID != uuid.Nil })
}

// RequirePlatform guards the Super Admin console.
func RequirePlatform(next http.Handler) http.Handler {
	return guard(next, func(p principal.Principal) bool { return p.Platform })
}

// RequireManager allows company admins and managers.
func RequireManager(next http.Handler) http.Handler {
	return guard(next, principal.Principal.Manager)
}

func guard(next http.Handler, allow func(principal.Principal) bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !allow(principal.Must(r.Context())) {
			response.WriteError(w, r, apperror.Forbidden())
			return
		}
		next.ServeHTTP(w, r)
	})
}
