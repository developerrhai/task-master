// Command api serves the Task Manager HTTP API and runs the background worker.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rhai/taskmanager/backend/internal/auth"
	"github.com/rhai/taskmanager/backend/internal/config"
	"github.com/rhai/taskmanager/backend/internal/database"
	"github.com/rhai/taskmanager/backend/internal/logger"
	"github.com/rhai/taskmanager/backend/internal/mail"
	"github.com/rhai/taskmanager/backend/internal/modules/chat"
	"github.com/rhai/taskmanager/backend/internal/modules/identity"
	"github.com/rhai/taskmanager/backend/internal/modules/platform"
	"github.com/rhai/taskmanager/backend/internal/modules/work"
	"github.com/rhai/taskmanager/backend/internal/server"
	"github.com/rhai/taskmanager/backend/internal/storage"
)

func main() {
	logger.New("taskmanager-api")
	if err := run(); err != nil {
		slog.Error("stopped", "err", err.Error())
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	db, err := database.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	// Row-level security is the tenant boundary: refuse a role that would ignore it.
	var bypass bool
	if err := db.Pool.QueryRow(ctx, `SELECT rolsuper OR rolbypassrls FROM pg_roles WHERE rolname = current_user`).Scan(&bypass); err != nil {
		return err
	}
	if bypass {
		return errors.New("DATABASE_URL must not be a superuser or BYPASSRLS role")
	}

	tokens := auth.NewTokens(cfg.JWTSecret)
	files := storage.NewLocal(cfg.StorageDir)
	m := server.Modules{
		Identity: identity.NewService(db, tokens),
		Platform: platform.NewService(db),
		Work:     work.NewService(db, files),
		Chat:     chat.NewService(db, files),
	}
	go server.RunWorker(ctx, db, m.Work, mail.New(cfg), cfg.AppURL)

	srv := &http.Server{Addr: cfg.Addr, Handler: server.NewRouter(cfg, db, tokens, m),
		ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 60 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 120 * time.Second}
	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe() }()
	slog.Info("listening", "addr", cfg.Addr, "env", cfg.Env)
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		return srv.Shutdown(shutdown)
	}
}
