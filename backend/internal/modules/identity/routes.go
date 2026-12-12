package identity

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/rhai/taskmanager/backend/internal/apperror"
	"github.com/rhai/taskmanager/backend/internal/auth"
	"github.com/rhai/taskmanager/backend/internal/httpx"
	"github.com/rhai/taskmanager/backend/internal/middleware"
	"github.com/rhai/taskmanager/backend/internal/response"
	"github.com/rhai/taskmanager/backend/internal/validation"
)

const cookieName = "tm_refresh"

// The web app reaches the API through a same-origin rewrite, so the cookie can stay SameSite=Lax.
func setCookie(w http.ResponseWriter, value string, maxAge int, secure bool) {
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode})
}

func cookie(r *http.Request) string {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return ""
	}
	return c.Value
}

// AuthRoutes mounts /auth: sign-in, refresh and sign-out.
func AuthRoutes(s *Service, limiter *middleware.Limiter, origins []string, secure bool) chi.Router {
	r := chi.NewRouter()
	write := func(w http.ResponseWriter, req *http.Request, out Session, err error) {
		if err != nil {
			response.WriteError(w, req, err)
			return
		}
		setCookie(w, out.refresh, int(auth.RefreshTTL.Seconds()), secure)
		response.OK(w, out)
	}
	r.With(middleware.RateLimit(limiter, "login", 60, time.Minute, middleware.ByIP)).Post("/login", func(w http.ResponseWriter, req *http.Request) {
		var in LoginInput
		if err := validation.Decode(req, &in); err != nil {
			response.WriteError(w, req, err)
			return
		}
		out, err := s.Login(req.Context(), in)
		write(w, req, out, err)
	})
	r.With(middleware.CSRF(origins)).Post("/refresh", func(w http.ResponseWriter, req *http.Request) {
		if cookie(req) == "" {
			response.WriteError(w, req, apperror.Unauthorized())
			return
		}
		out, err := s.Refresh(req.Context(), cookie(req))
		write(w, req, out, err)
	})
	r.With(middleware.CSRF(origins)).Post("/logout", func(w http.ResponseWriter, req *http.Request) {
		if err := s.Logout(req.Context(), cookie(req)); err != nil {
			response.WriteError(w, req, err)
			return
		}
		setCookie(w, "", -1, secure)
		response.NoContent(w)
	})
	return r
}

// Mount registers the team routes on the company router.
func Mount(r chi.Router, s *Service) {
	r.Put("/me/password", httpx.Body(s.ChangePassword))
	r.Group(func(r chi.Router) {
		r.Use(middleware.RequireManager)
		r.Post("/users", httpx.Body(s.AddMember))
		r.Put("/users/{id}/contact", httpx.ByIDBody(s.Contact))
		r.Post("/users/{id}/toggle", httpx.ByID(s.Toggle))
		r.Post("/users/{id}/password", httpx.ByIDBody(s.Reset))
		r.Put("/capacity", httpx.Body(s.Capacity))
	})
}
