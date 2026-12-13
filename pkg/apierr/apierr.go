// Package apierr provides an application-agnostic, stdlib-only structured
// JSON error envelope for HTTP APIs.
package apierr

import (
	"bytes"
	"encoding/json"
	"net/http"
)

// ValidationIssue describes a single field- or parameter-level validation failure.
type ValidationIssue struct {
	Field  string         `json:"field,omitempty" doc:"Field name or path that failed validation"`
	Code   string         `json:"code" doc:"Machine-readable issue code for client localization"`
	Params map[string]any `json:"params,omitempty" doc:"Optional interpolation parameters for localization"`
}

// APIError is Momiji's unified JSON error envelope shared across HTTP handlers
// and middleware. It structurally satisfies Huma's StatusError and
// ContentTypeFilter interfaces without importing Huma.
type APIError struct {
	status    int
	Code      string            `json:"code" doc:"Machine-readable error code"`
	Message   string            `json:"message" doc:"Human-readable summary for debugging and DX"`
	RequestID string            `json:"requestId,omitempty" doc:"Server request ID for log correlation"`
	Issues    []ValidationIssue `json:"issues,omitempty" nullable:"false" doc:"Field-level validation issues"`
}

// New constructs an APIError with the given HTTP status code, machine-readable
// code, and human-readable message.
func New(status int, code, message string) *APIError {
	if status <= 0 {
		status = http.StatusInternalServerError
	}
	return &APIError{
		status:  status,
		Code:    code,
		Message: message,
	}
}

// Validation constructs a 422 Unprocessable Entity APIError carrying one or
// more field-level validation issues.
func Validation(issues ...ValidationIssue) *APIError {
	return &APIError{
		status:  http.StatusUnprocessableEntity,
		Code:    "validation.failed",
		Message: "One or more fields failed validation.",
		Issues:  issues,
	}
}

// WithRequestID returns a shallow copy of e with RequestID populated.
func (e *APIError) WithRequestID(id string) *APIError {
	if e == nil {
		return nil
	}
	copy := *e
	copy.RequestID = id
	return &copy
}

// Error satisfies the Go error interface.
func (e *APIError) Error() string {
	if e == nil {
		return ""
	}
	if e.Message != "" {
		return e.Message
	}
	return e.Code
}

// GetStatus returns the HTTP status code associated with this error.
func (e *APIError) GetStatus() int {
	if e == nil || e.status <= 0 {
		return http.StatusInternalServerError
	}
	return e.status
}

// ContentType ensures error responses serialize as application/json.
func (e *APIError) ContentType(ct string) string {
	if ct == "" || ct == "application/json" {
		return "application/json"
	}
	return ct
}

// WriteJSON buffers and writes err as an application/json response with
// Cache-Control: private, no-store.
func WriteJSON(w http.ResponseWriter, err *APIError) {
	if err == nil {
		err = New(http.StatusInternalServerError, "internal_error", http.StatusText(http.StatusInternalServerError))
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if encErr := enc.Encode(err); encErr != nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "private, no-store")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"code":"internal_error","message":"Internal Server Error"}` + "\n"))
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "private, no-store")
	w.WriteHeader(err.GetStatus())
	_, _ = w.Write(buf.Bytes())
}

// DefaultCodeForStatus maps an HTTP status code to a default machine-readable error code.
func DefaultCodeForStatus(status int) string {
	switch status {
	case http.StatusBadRequest:
		return "request.invalid"
	case http.StatusUnauthorized:
		return "auth.unauthorized"
	case http.StatusForbidden:
		return "auth.forbidden"
	case http.StatusNotFound:
		return "not_found"
	case http.StatusMethodNotAllowed:
		return "request.method_not_allowed"
	case http.StatusConflict:
		return "conflict"
	case http.StatusRequestEntityTooLarge:
		return "request.too_large"
	case http.StatusUnsupportedMediaType:
		return "request.unsupported_media_type"
	case http.StatusUnprocessableEntity:
		return "validation.failed"
	case http.StatusTooManyRequests:
		return "rate_limited"
	case http.StatusServiceUnavailable:
		return "service_unavailable"
	default:
		if status >= http.StatusInternalServerError {
			return "internal_error"
		}
		return "request.error"
	}
}
