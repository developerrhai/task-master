// Package validation decodes and validates request bodies.
package validation

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/go-playground/validator/v10"

	"github.com/rhai/taskmanager/backend/internal/apperror"
)

const maxBody = 1 << 20

var patterns = map[string]*regexp.Regexp{
	"gstin":  regexp.MustCompile(`^[0-9]{2}[A-Z]{5}[0-9]{4}[A-Z][1-9A-Z]Z[0-9A-Z]$`),
	"pan":    regexp.MustCompile(`^[A-Z]{5}[0-9]{4}[A-Z]$`),
	"tan":    regexp.MustCompile(`^[A-Z]{4}[0-9]{5}[A-Z]$`),
	"mobile": regexp.MustCompile(`^\+?[0-9]{10,15}$`),
	"code":   regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,31}$`),
	"color":  regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`),
	"ifsc":   regexp.MustCompile(`^[A-Z]{4}0[A-Z0-9]{6}$`),
}

var messages = map[string]string{
	"required": "This field is required.",
	"email":    "Enter a valid e-mail address.",
	"gstin":    "Enter a valid 15-character GSTIN.",
	"pan":      "Enter a valid PAN, e.g. ABCDE1234F.",
	"tan":      "Enter a valid TAN, e.g. PNEA12345B.",
	"mobile":   "Enter a valid mobile number.",
	"code":     "Use letters, numbers, - or _ (max 32).",
	"color":    "Enter a colour like #BC7A60.",
	"date":     "Enter a date as YYYY-MM-DD.",
	"timezone": "Enter a valid timezone, e.g. Asia/Kolkata.",
	"uuid":     "Must be a valid ID.",
	"ifsc":     "Enter a valid IFSC, e.g. HDFC0001234.",
}

var instance = sync.OnceValue(func() *validator.Validate {
	v := validator.New(validator.WithRequiredStructEnabled())
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "-" {
			return ""
		}
		return name
	})
	for tag, re := range patterns {
		_ = v.RegisterValidation(tag, func(fl validator.FieldLevel) bool { return re.MatchString(fl.Field().String()) })
	}
	_ = v.RegisterValidation("date", func(fl validator.FieldLevel) bool {
		_, err := time.Parse(time.DateOnly, fl.Field().String())
		return err == nil
	})
	return v
})

// Decode reads a JSON body into dst and validates its `validate` tags.
// Unknown fields are rejected, so a client can never smuggle values such as company_id.
func Decode(r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, maxBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var tooBig *http.MaxBytesError
		var typeErr *json.UnmarshalTypeError
		switch {
		case errors.As(err, &tooBig):
			return apperror.New(http.StatusRequestEntityTooLarge, apperror.CodePayloadTooLarge, "The request is too large.")
		case errors.As(err, &typeErr) && typeErr.Field != "":
			return apperror.Field(typeErr.Field, "Has the wrong type.")
		case errors.Is(err, io.EOF):
			return apperror.BadRequest("A JSON body is required.")
		case strings.HasPrefix(err.Error(), "json: unknown field "):
			field := strings.Trim(strings.TrimPrefix(err.Error(), "json: unknown field "), `"`)
			return apperror.Field(field, "Unknown field.")
		default:
			return apperror.BadRequest("The request body is not valid JSON.")
		}
	}
	return Struct(dst)
}

// Struct validates an already populated value.
func Struct(v any) error {
	err := instance().Struct(v)
	if err == nil {
		return nil
	}
	var verrs validator.ValidationErrors
	if !errors.As(err, &verrs) {
		return apperror.Internal("validation", err)
	}
	fields := map[string]string{}
	for _, fe := range verrs {
		// Namespace is "Request.steps[0].approver_type"; drop the struct name.
		_, name, ok := strings.Cut(fe.Namespace(), ".")
		if !ok {
			name = fe.Field()
		}
		fields[name] = message(fe)
	}
	return apperror.Validation(fields)
}

func message(fe validator.FieldError) string {
	if m, ok := messages[fe.Tag()]; ok {
		return m
	}
	switch fe.Tag() {
	case "min", "gte":
		return "Must be at least " + fe.Param() + "."
	case "max", "lte":
		return "Must be at most " + fe.Param() + "."
	case "len":
		return "Must be exactly " + fe.Param() + " characters."
	case "oneof":
		return "Must be one of: " + strings.ReplaceAll(fe.Param(), " ", ", ") + "."
	default:
		return "Invalid value."
	}
}

// Var validates a single value against a tag, e.g. Var(s, "email").
func Var(v any, tag string) error { return instance().Var(v, tag) }

// Password enforces the platform password policy.
func Password(field, p string) error {
	var letter, digit bool
	for _, r := range p {
		letter = letter || unicode.IsLetter(r)
		digit = digit || unicode.IsDigit(r)
	}
	if len(p) < 10 || len(p) > 128 || !letter || !digit {
		return apperror.Field(field, "Use at least 10 characters with letters and numbers.")
	}
	return nil
}
