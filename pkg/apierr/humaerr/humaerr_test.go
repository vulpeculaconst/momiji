package humaerr_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/vulpeculaconst/momiji/pkg/apierr"
	"github.com/vulpeculaconst/momiji/pkg/apierr/humaerr"
)

type ctxKey struct{}

func TestInstallHumaErrorHandler(t *testing.T) {
	humaerr.Install(func(ctx context.Context) string {
		id, _ := ctx.Value(ctxKey{}).(string)
		return id
	})

	// Non-422 errors normalize Huma's generic "validation failed" message.
	se := huma.NewError(http.StatusUnsupportedMediaType, "validation failed")
	ae, ok := se.(*apierr.APIError)
	if !ok {
		t.Fatalf("expected *apierr.APIError, got %T", se)
	}
	if ae.GetStatus() != http.StatusUnsupportedMediaType || ae.Code != "request.unsupported_media_type" || ae.Message != "Unsupported media type." {
		t.Fatalf("unexpected 415 error: %+v", ae)
	}

	seBad := huma.NewError(http.StatusBadRequest, "validation failed")
	aeBad := seBad.(*apierr.APIError)
	if aeBad.Code != "request.invalid" || aeBad.Message != "Invalid request payload." {
		t.Fatalf("unexpected 400 error: %+v", aeBad)
	}

	// Required-property details placed on parent object ("body" or "body.address") extract field name.
	detailRoot := &huma.ErrorDetail{
		Location: "body",
		Message:  "expected required property body to be present",
	}
	detailNested := &huma.ErrorDetail{
		Location: "body.address",
		Message:  "expected required property city to be present",
	}
	se2 := huma.NewError(http.StatusUnprocessableEntity, "validation failed", detailRoot, detailNested)
	ae2 := se2.(*apierr.APIError)
	if ae2.Code != "validation.failed" || len(ae2.Issues) != 2 {
		t.Fatalf("unexpected validation error: %+v", ae2)
	}
	if ae2.Issues[0].Field != "body" || ae2.Issues[0].Code != "validation.required" {
		t.Fatalf("unexpected root required issue: %+v", ae2.Issues[0])
	}
	if ae2.Issues[1].Field != "address.city" || ae2.Issues[1].Code != "validation.required" {
		t.Fatalf("unexpected nested required issue: %+v", ae2.Issues[1])
	}

	// Passthrough *apierr.APIError is shallow-copied without mutating the sentinel.
	sentinel := apierr.New(http.StatusConflict, "conflict.duplicate", "Already exists.")
	ctx := humaContextWithID(t, "req-xyz")
	wrapped := huma.NewErrorWithContext(ctx, http.StatusConflict, "ignored", sentinel).(*apierr.APIError)
	if wrapped.RequestID != "req-xyz" || sentinel.RequestID != "" {
		t.Fatalf("sentinel mutated or requestId missing: wrapped=%+v sentinel=%+v", wrapped, sentinel)
	}

	// Internal errors mask raw messages and suppress issues.
	se3 := huma.NewError(http.StatusInternalServerError, "sql: database is locked", detailRoot)
	ae3 := se3.(*apierr.APIError)
	if ae3.Code != "internal_error" || strings.Contains(ae3.Message, "sqlite") || strings.Contains(ae3.Message, "locked") || len(ae3.Issues) != 0 {
		t.Fatalf("internal error leaked message or issues: %+v", ae3)
	}
}

type baseHumaContext = huma.Context

type stubHumaContext struct {
	baseHumaContext
	ctx context.Context
}

func (s stubHumaContext) Context() context.Context {
	return s.ctx
}

func humaContextWithID(t *testing.T, id string) huma.Context {
	t.Helper()
	return stubHumaContext{ctx: context.WithValue(t.Context(), ctxKey{}, id)}
}
