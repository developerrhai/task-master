// Package server wires the modules into the HTTP router and the background worker.
package server

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/rhai/taskmanager/backend/internal/apperror"
	"github.com/rhai/taskmanager/backend/internal/auth"
	"github.com/rhai/taskmanager/backend/internal/config"
	"github.com/rhai/taskmanager/backend/internal/database"
	"github.com/rhai/taskmanager/backend/internal/middleware"
	"github.com/rhai/taskmanager/backend/internal/modules/chat"
	"github.com/rhai/taskmanager/backend/internal/modules/identity"
	"github.com/rhai/taskmanager/backend/internal/modules/platform"
	"github.com/rhai/taskmanager/backend/internal/modules/work"
	"github.com/rhai/taskmanager/backend/internal/response"
)

type Modules struct {
	Identity *identity.Service
	Platform *platform.Service
	Work     *work.Service
	Chat     *chat.Service
}

// NewRouter mounts ALL routes. Chain: request ID -> logger -> recover -> CORS -> auth ->
// rate limit -> tenant -> controller.
func NewRouter(cfg config.Config, db *database.DB, tokens *auth.Tokens, m Modules) http.Handler {
	r := chi.NewRouter()
	limiter := middleware.NewLimiter()
	r.Use(middleware.RequestID(cfg.TrustProxy), middleware.Logger, middleware.Recover,
		middleware.SecurityHeaders, middleware.CORS(cfg.CORSOrigins))
	r.NotFound(func(w http.ResponseWriter, req *http.Request) {
		response.WriteError(w, req, apperror.NotFound("Endpoint"))
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, req *http.Request) {
		response.WriteError(w, req, apperror.New(http.StatusMethodNotAllowed, apperror.CodeBadRequest, "Method not allowed."))
	})
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) { response.OK(w, map[string]string{"status": "ok"}) })
	r.Get("/readyz", func(w http.ResponseWriter, req *http.Request) {
		if err := db.Ping(req.Context()); err != nil {
			response.WriteError(w, req, apperror.Internal("database not ready", err))
			return
		}
		response.OK(w, map[string]string{"status": "ready"})
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Mount("/auth", identity.AuthRoutes(m.Identity, limiter, cfg.CORSOrigins, cfg.Production()))
		r.Group(func(r chi.Router) {
			r.Use(middleware.Authenticate(tokens, m.Identity), middleware.RateLimit(limiter, "api", 600, time.Minute, middleware.ByUser))

			// Super Admin console.
			r.Route("/platform", func(r chi.Router) {
				r.Use(middleware.RequirePlatform)
				platform.Mount(r, m.Platform)
			})

			// Company (tenant) routes.
			r.Group(func(r chi.Router) {
				r.Use(middleware.RequireCompany)
				identity.Mount(r, m.Identity)
				work.Mount(r, m.Work)
				chat.Mount(r, m.Chat)
			})
		})
	})
	return r
}
