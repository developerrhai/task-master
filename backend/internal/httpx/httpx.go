// Package httpx holds the generic controller adapters: decode, validate, call the service,
// write the response. Controllers stay one line per endpoint.
package httpx

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"github.com/rhai/taskmanager/backend/internal/request"
	"github.com/rhai/taskmanager/backend/internal/response"
	"github.com/rhai/taskmanager/backend/internal/validation"
)

func write(w http.ResponseWriter, r *http.Request, status int, out any, err error) {
	if err != nil {
		response.WriteError(w, r, err)
		return
	}
	response.JSON(w, status, out)
}

// Get serves a read without parameters.
func Get[Out any](fn func(context.Context) (Out, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		out, err := fn(r.Context())
		write(w, r, http.StatusOK, out, err)
	}
}

// ByID serves an operation on /{id} without a body.
func ByID[Out any](fn func(context.Context, uuid.UUID) (Out, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := request.PathUUID(r, "id")
		if err != nil {
			response.WriteError(w, r, err)
			return
		}
		out, err := fn(r.Context(), id)
		write(w, r, http.StatusOK, out, err)
	}
}

// Body decodes and validates In, then writes the result.
func Body[In, Out any](fn func(context.Context, In) (Out, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in In
		if err := validation.Decode(r, &in); err != nil {
			response.WriteError(w, r, err)
			return
		}
		out, err := fn(r.Context(), in)
		write(w, r, http.StatusOK, out, err)
	}
}

// ByIDBody is Body for /{id} routes.
func ByIDBody[In, Out any](fn func(context.Context, uuid.UUID, In) (Out, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := request.PathUUID(r, "id")
		if err != nil {
			response.WriteError(w, r, err)
			return
		}
		var in In
		if err := validation.Decode(r, &in); err != nil {
			response.WriteError(w, r, err)
			return
		}
		out, err := fn(r.Context(), id, in)
		write(w, r, http.StatusOK, out, err)
	}
}
