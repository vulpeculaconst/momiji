// Package humaerr adapts github.com/danielgtaylor/huma/v2 errors to
// pkg/apierr.APIError so core apierr stays free of Huma dependencies.
package humaerr

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/vulpeculaconst/momiji/pkg/apierr"
)

// Install configures Huma's global error constructors so OpenAPI error schemas
// and runtime Huma errors both use *apierr.APIError.
func Install(requestIDFromCtx func(context.Context) string) {
	huma.NewError = func(status int, msg string, errs ...error) huma.StatusError {
		return fromHuma(status, msg, "", errs...)
	}
	huma.NewErrorWithContext = func(ctx huma.Context, status int, msg string, errs ...error) huma.StatusError {
		var reqID string
		if requestIDFromCtx != nil && ctx != nil {
			reqID = requestIDFromCtx(ctx.Context())
		}
		return fromHuma(status, msg, reqID, errs...)
	}
}

func fromHuma(status int, msg, requestID string, errs ...error) *apierr.APIError {
	if status <= 0 {
		status = http.StatusInternalServerError
	}

	code := apierr.DefaultCodeForStatus(status)
	var issues []apierr.ValidationIssue

	for _, err := range errs {
		if err == nil {
			continue
		}
		var ae *apierr.APIError
		if errors.As(err, &ae) {
			if ae.RequestID == "" && requestID != "" {
				return ae.WithRequestID(requestID)
			}
			return ae.WithRequestID(ae.RequestID)
		}

		if status < http.StatusInternalServerError {
			var detailer huma.ErrorDetailer
			if errors.As(err, &detailer) {
				d := detailer.ErrorDetail()
				if d != nil {
					field := extractField(d.Location, d.Message)
					if status == http.StatusUnprocessableEntity || field != "" {
						issues = append(issues, apierr.ValidationIssue{
							Field: field,
							Code:  inferIssueCode(status, d.Message),
						})
					}
				}
			}
		}
	}

	msg = normalizeMessage(status, msg)

	out := apierr.New(status, code, msg).WithRequestID(requestID)
	if status < http.StatusInternalServerError {
		out.Issues = issues
	}
	return out
}

func normalizeMessage(status int, msg string) string {
	if status >= http.StatusInternalServerError {
		// Never leak internal error strings to HTTP clients.
		return http.StatusText(status)
	}
	if status != http.StatusUnprocessableEntity && strings.EqualFold(strings.TrimSpace(msg), "validation failed") {
		switch status {
		case http.StatusBadRequest:
			return "Invalid request payload."
		case http.StatusUnsupportedMediaType:
			return "Unsupported media type."
		default:
			return http.StatusText(status)
		}
	}
	if strings.TrimSpace(msg) == "" {
		return http.StatusText(status)
	}
	return msg
}

func extractField(location, message string) string {
	loc := strings.TrimSpace(location)
	for _, prefix := range []string{"body.", "query.", "path.", "header."} {
		if strings.HasPrefix(loc, prefix) {
			loc = strings.TrimPrefix(loc, prefix)
			break
		}
	}
	if loc == "body" {
		loc = ""
	}

	if prop := extractRequiredProperty(message); prop != "" {
		if loc == "" {
			return prop
		}
		return loc + "." + prop
	}
	return loc
}

func extractRequiredProperty(message string) string {
	const prefix = "expected required property "
	const suffix = " to be present"
	idx := strings.Index(message, prefix)
	if idx < 0 {
		return ""
	}
	rest := message[idx+len(prefix):]
	end := strings.Index(rest, suffix)
	if end <= 0 {
		return ""
	}
	return strings.TrimSpace(rest[:end])
}

func inferIssueCode(status int, message string) string {
	lower := strings.ToLower(message)
	switch {
	case status == http.StatusBadRequest:
		return "request.invalid"
	case strings.Contains(lower, "required"):
		return "validation.required"
	case strings.Contains(lower, "unexpected property"):
		return "validation.unknown_field"
	case strings.Contains(lower, "length") && strings.Contains(lower, ">="):
		return "validation.too_short"
	case strings.Contains(lower, "length") && strings.Contains(lower, "<="):
		return "validation.too_long"
	default:
		return "validation.invalid"
	}
}
