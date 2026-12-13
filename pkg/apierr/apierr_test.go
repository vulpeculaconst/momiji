package apierr_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/vulpeculaconst/momiji/pkg/apierr"
)

func TestValidationAndWriteJSON(t *testing.T) {
	err := apierr.Validation(apierr.ValidationIssue{
		Field:  "body",
		Code:   "smoke.note.too_long",
		Params: map[string]any{"max": 200},
	}).WithRequestID("req-123")

	if err.GetStatus() != http.StatusUnprocessableEntity {
		t.Fatalf("GetStatus() = %d, want 422", err.GetStatus())
	}
	if got := err.ContentType("application/json"); got != "application/json" {
		t.Fatalf("ContentType() = %q, want application/json", got)
	}

	rec := httptest.NewRecorder()
	apierr.WriteJSON(rec, err)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Fatalf("Content-Type = %q, want application/json", ct)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "private, no-store" {
		t.Fatalf("Cache-Control = %q, want private, no-store", cc)
	}

	var decoded struct {
		Code      string                   `json:"code"`
		Message   string                   `json:"message"`
		RequestID string                   `json:"requestId"`
		Issues    []apierr.ValidationIssue `json:"issues"`
	}
	if uErr := json.Unmarshal(rec.Body.Bytes(), &decoded); uErr != nil {
		t.Fatalf("unmarshal: %v", uErr)
	}
	if decoded.Code != "validation.failed" || decoded.RequestID != "req-123" {
		t.Fatalf("unexpected envelope: %+v", decoded)
	}
	if len(decoded.Issues) != 1 || decoded.Issues[0].Field != "body" || decoded.Issues[0].Code != "smoke.note.too_long" {
		t.Fatalf("unexpected issues: %+v", decoded.Issues)
	}
	if maxVal, ok := decoded.Issues[0].Params["max"].(float64); !ok || maxVal != 200 {
		t.Fatalf("unexpected params: %+v", decoded.Issues[0].Params)
	}
}
