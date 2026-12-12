// Package response writes every HTTP response of the API.
package response

import (
	"encoding/json"
	"net/http"
)

type Page struct {
	NextCursor string `json:"next_cursor,omitempty"`
	Limit      int    `json:"limit"`
}

func write(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// JSON writes {"data": ...}.
func JSON(w http.ResponseWriter, status int, data any) {
	write(w, status, map[string]any{"data": data})
}

func OK(w http.ResponseWriter, data any)      { JSON(w, http.StatusOK, data) }
func Created(w http.ResponseWriter, data any) { JSON(w, http.StatusCreated, data) }
func NoContent(w http.ResponseWriter)         { w.WriteHeader(http.StatusNoContent) }

// Paginated writes {"data": [...], "page": {...}}. A nil slice is written as [].
func Paginated[T any](w http.ResponseWriter, items []T, nextCursor string, limit int) {
	if items == nil {
		items = []T{}
	}
	write(w, http.StatusOK, map[string]any{"data": items, "page": Page{NextCursor: nextCursor, Limit: limit}})
}

// List writes an unpaginated, bounded collection as {"data": [...]}.
func List[T any](w http.ResponseWriter, items []T) {
	if items == nil {
		items = []T{}
	}
	JSON(w, http.StatusOK, items)
}
