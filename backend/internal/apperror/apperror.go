// Package apperror defines the only error type that is shown to API clients.
package apperror

import (
	"errors"
	"fmt"
	"net/http"
)

type Error struct {
	Code    string            // stable machine code
	Status  int               // HTTP status
	Message string            // safe human message (no internals)
	Fields  map[string]string // field -> message, for validation errors
	Cause   error             // internal cause: logged, never sent to the client
}

func (e *Error) Error() string {
	if e.Cause != nil {
		return e.Code + ": " + e.Message + ": " + e.Cause.Error()
	}
	return e.Code + ": " + e.Message
}

func (e *Error) Unwrap() error { return e.Cause }

func New(status int, code, msg string) *Error {
	return &Error{Code: code, Status: status, Message: msg}
}

func Validation(f map[string]string) *Error {
	return &Error{Code: CodeValidation, Status: http.StatusUnprocessableEntity, Message: "Please correct the highlighted fields.", Fields: f}
}

// Field is a validation error on a single field.
func Field(name, msg string) *Error { return Validation(map[string]string{name: msg}) }

func BadRequest(msg string) *Error { return New(http.StatusBadRequest, CodeBadRequest, msg) }
func NotFound(what string) *Error  { return New(http.StatusNotFound, CodeNotFound, what+" not found.") }
func Forbidden() *Error {
	return New(http.StatusForbidden, CodeForbidden, "You do not have permission to do this.")
}
func Unauthorized() *Error {
	return New(http.StatusUnauthorized, CodeUnauthorized, "Please sign in again.")
}
func Conflict(code, msg string) *Error { return New(http.StatusConflict, code, msg) }
func Business(code, msg string) *Error { return New(http.StatusUnprocessableEntity, code, msg) }

// Stale is returned when an edit carries an outdated version.
func Stale() *Error {
	return Conflict(CodeVersionConflict, "Someone else changed this record. Reload and try again.")
}

func Internal(msg string, cause error) *Error {
	if cause == nil {
		cause = errors.New(msg)
	} else {
		cause = fmt.Errorf("%s: %w", msg, cause)
	}
	return &Error{Code: CodeInternal, Status: http.StatusInternalServerError, Message: "Something went wrong. Please try again.", Cause: cause}
}

// Is reports whether err is an application error with the given code.
func Is(err error, code string) bool {
	var ae *Error
	return errors.As(err, &ae) && ae.Code == code
}
