package response

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/rhai/taskmanager/backend/internal/apperror"
	"github.com/rhai/taskmanager/backend/internal/logger"
	"github.com/rhai/taskmanager/backend/internal/request"
)

// WriteError is the ONLY place that writes error responses (RFC 9457 problem+json).
func WriteError(w http.ResponseWriter, r *http.Request, err error) {
	var ae *apperror.Error
	if !errors.As(err, &ae) {
		ae = apperror.Internal("unhandled", err)
	}
	log := logger.From(r.Context())
	if ae.Status >= http.StatusInternalServerError {
		log.Error("request failed", "code", ae.Code, "err", err.Error())
	} else {
		log.Info("request rejected", "code", ae.Code, "status", ae.Status)
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(ae.Status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"type":       "https://docs.rhai-tasks.local/errors/" + strings.ToLower(ae.Code),
		"title":      ae.Message,
		"status":     ae.Status,
		"code":       ae.Code,
		"fields":     ae.Fields,
		"request_id": request.ID(r.Context()),
	})
}
