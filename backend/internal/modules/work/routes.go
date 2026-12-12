package work

import (
	"context"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"unicode"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/rhai/taskmanager/backend/internal/apperror"
	"github.com/rhai/taskmanager/backend/internal/httpx"
	"github.com/rhai/taskmanager/backend/internal/middleware"
	"github.com/rhai/taskmanager/backend/internal/request"
	"github.com/rhai/taskmanager/backend/internal/response"
)

// create, update and remove adapt a State method to a route.
func create[In any](s *Service, fn func(*State, *uuid.UUID, In) error) http.HandlerFunc {
	return httpx.Body(func(ctx context.Context, in In) (Done, error) {
		return s.mutate(ctx, func(st *State) error { return fn(st, nil, in) })
	})
}

func update[In any](s *Service, fn func(*State, *uuid.UUID, In) error) http.HandlerFunc {
	return httpx.ByIDBody(func(ctx context.Context, id uuid.UUID, in In) (Done, error) {
		return s.mutate(ctx, func(st *State) error { return fn(st, &id, in) })
	})
}

func act[In any](s *Service, fn func(*State, uuid.UUID, In) error) http.HandlerFunc {
	return httpx.ByIDBody(func(ctx context.Context, id uuid.UUID, in In) (Done, error) {
		return s.mutate(ctx, func(st *State) error { return fn(st, id, in) })
	})
}

func run[In any](s *Service, fn func(*State, In) error) http.HandlerFunc {
	return httpx.Body(func(ctx context.Context, in In) (Done, error) {
		return s.mutate(ctx, func(st *State) error { return fn(st, in) })
	})
}

func simple(s *Service, fn func(*State, uuid.UUID) error) http.HandlerFunc {
	return httpx.ByID(func(ctx context.Context, id uuid.UUID) (Done, error) {
		return s.mutate(ctx, func(st *State) error { return fn(st, id) })
	})
}

// Mount registers the workspace routes on the company router. Permission checks live in the rules.
func Mount(r chi.Router, s *Service) {
	r.Get("/workspace", httpx.Get(s.Workspace))
	r.Post("/workspace/demo", httpx.Get(func(ctx context.Context) (Done, error) { return s.mutate(ctx, (*State).LoadDemo) }))
	r.Post("/workspace/check", httpx.Get(func(ctx context.Context) (Done, error) { return s.mutate(ctx, nil) }))
	r.Post("/notifications/read", httpx.Get(s.MarkRead))

	r.Post("/projects", create(s, (*State).SaveProject))
	r.Put("/projects/{id}", update(s, (*State).SaveProject))
	r.Delete("/projects/{id}", simple(s, (*State).DeleteProject))
	r.Post("/projects/{id}/workflow", act(s, (*State).GenerateWorkflow))
	r.Post("/items", create(s, (*State).SaveItem))
	r.Put("/items/{id}", update(s, (*State).SaveItem))
	r.Delete("/items/{id}", simple(s, (*State).DeleteItem))

	r.Post("/tasks", create(s, (*State).SaveTask))
	r.Post("/tasks/bulk", run(s, (*State).Bulk))
	r.Post("/tasks/import", run(s, (*State).Import))
	r.Post("/tasks/from-template", run(s, (*State).CreateFromTemplate))
	r.Get("/tasks/{id}", httpx.ByID(s.Detail))
	r.Put("/tasks/{id}", update(s, (*State).SaveTask))
	r.Delete("/tasks/{id}", simple(s, (*State).DeleteTask))
	r.Post("/tasks/{id}/transition", act(s, (*State).Transition))
	r.Post("/tasks/{id}/checks", act(s, (*State).SetCheck))
	r.Post("/tasks/{id}/comments", act(s, (*State).AddComment))
	r.Post("/tasks/{id}/logs", act(s, (*State).LogTime))
	r.Post("/tasks/{id}/timer/start", simple(s, (*State).StartTimer))
	r.Post("/tasks/{id}/timer/stop", act(s, (*State).StopTimer))
	r.Post("/tasks/{id}/checkins", act(s, (*State).AddCheckIn))
	r.Post("/tasks/{id}/files", s.upload)
	r.Get("/files/{id}", s.download)
	r.Post("/files/{id}/ack", httpx.ByID(s.Acknowledge))

	r.Post("/milestones", create(s, (*State).SaveMilestone))
	r.Put("/milestones/{id}", update(s, (*State).SaveMilestone))
	r.Post("/risks", create(s, (*State).SaveRisk))
	r.Put("/risks/{id}", update(s, (*State).SaveRisk))
	r.Post("/changes", create(s, (*State).SaveChange))
	r.Put("/changes/{id}", update(s, (*State).SaveChange))
	r.Post("/changes/{id}/decision", act(s, (*State).DecideChange))
	r.Post("/documents", create(s, (*State).SaveDocument))
	r.Put("/documents/{id}", update(s, (*State).SaveDocument))

	r.Post("/templates", run(s, (*State).AddTemplate))
	r.Post("/recurring", run(s, (*State).AddRecurring))
	r.Post("/recurring/{id}/toggle", simple(s, (*State).ToggleRecurring))
	r.Post("/views", run(s, (*State).AddView))
	r.With(middleware.RequireManager).Put("/settings", httpx.Body(s.SaveSettings))
}

func (s *Service) upload(w http.ResponseWriter, r *http.Request) {
	id, err := request.PathUUID(r, "id")
	if err != nil {
		response.WriteError(w, r, err)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, MaxFile+1<<16)
	f, head, err := r.FormFile("file")
	if err != nil {
		response.WriteError(w, r, apperror.Field("file", "Select a non-empty file of at most 10 MB."))
		return
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil || len(data) == 0 || len(data) > MaxFile {
		response.WriteError(w, r, apperror.Field("file", "Select a non-empty file of at most 10 MB."))
		return
	}
	to, err := uuid.Parse(r.FormValue("to_id"))
	if err != nil {
		response.WriteError(w, r, apperror.Field("to_id", "Choose an active recipient."))
		return
	}
	note := clip(r.FormValue("note"), 1000)
	out, err := s.Upload(r.Context(), id, to, clip(cleanName(head.Filename), 180), note, data)
	if err != nil {
		response.WriteError(w, r, err)
		return
	}
	response.Created(w, out)
}

func (s *Service) download(w http.ResponseWriter, r *http.Request) {
	id, err := request.PathUUID(r, "id")
	if err != nil {
		response.WriteError(w, r, err)
		return
	}
	name, data, err := s.Download(r.Context(), id)
	if err != nil {
		response.WriteError(w, r, err)
		return
	}
	// Always a download, never rendered by the browser.
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	_, _ = w.Write(data)
}

func cleanName(n string) string {
	n = strings.Map(func(c rune) rune {
		if unicode.IsControl(c) || c == '/' || c == '\\' || c == '"' {
			return '_'
		}
		return c
	}, strings.ToValidUTF8(n, ""))
	if n == "" {
		return "file"
	}
	return n
}

func clip(s string, n int) string {
	if r := []rune(strings.TrimSpace(s)); len(r) > n {
		return string(r[:n])
	}
	return strings.TrimSpace(s)
}
