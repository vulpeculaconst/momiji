package server_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/vulpeculaconst/momiji/internal/server"
)

func TestOptionalAndPatchValueJSONAndSchema(t *testing.T) {
	t.Parallel()
	type payload struct {
		NullableInt server.Optional[int]      `json:"nullableInt,omitzero"`
		StrictStr   server.PatchValue[string] `json:"strictStr,omitzero"`
	}

	var omitted payload
	if err := json.Unmarshal([]byte(`{}`), &omitted); err != nil {
		t.Fatalf("unmarshal omitted: %v", err)
	}
	if omitted.NullableInt.Set || omitted.NullableInt.Null || omitted.StrictStr.Set || omitted.StrictStr.Null {
		t.Fatalf("expected all flags false on omitted payload, got %+v", omitted)
	}

	var nulled payload
	if err := json.Unmarshal([]byte(`{"nullableInt":null,"strictStr":null}`), &nulled); err != nil {
		t.Fatalf("unmarshal null: %v", err)
	}
	if !nulled.NullableInt.Set || !nulled.NullableInt.Null {
		t.Fatalf("expected NullableInt Set=true Null=true, got %+v", nulled.NullableInt)
	}
	if !nulled.StrictStr.Set || !nulled.StrictStr.Null {
		t.Fatalf("expected StrictStr Set=true Null=true, got %+v", nulled.StrictStr)
	}

	var valued payload
	if err := json.Unmarshal([]byte(`{"nullableInt":4,"strictStr":"abc"}`), &valued); err != nil {
		t.Fatalf("unmarshal values: %v", err)
	}
	if !valued.NullableInt.Set || valued.NullableInt.Null || valued.NullableInt.Value != 4 {
		t.Fatalf("unexpected NullableInt: %+v", valued.NullableInt)
	}
	if !valued.StrictStr.Set || valued.StrictStr.Null || valued.StrictStr.Value != "abc" {
		t.Fatalf("unexpected StrictStr: %+v", valued.StrictStr)
	}

	reg := huma.NewMapRegistry("#/components/schemas/", huma.DefaultSchemaNamer)
	optSchema := (server.Optional[int]{}).Schema(reg)
	if !optSchema.Nullable || optSchema.Type != huma.TypeInteger {
		t.Fatalf("Optional[int] schema = %+v, want nullable integer", optSchema)
	}
	pvSchema := (server.PatchValue[string]{}).Schema(reg)
	if pvSchema.Nullable || pvSchema.Type != huma.TypeString {
		t.Fatalf("PatchValue[string] schema = %+v, want non-nullable string", pvSchema)
	}
}

func TestOptionalParamBinding(t *testing.T) {
	t.Parallel()
	type queryInput struct {
		Grade server.OptionalParam[int] `query:"grade" minimum:"1" maximum:"8"`
	}

	var captured server.OptionalParam[int]
	handler, err := server.NewServer(server.Options{
		RegisterAPI: func(api huma.API) {
			huma.Get(api, "/api/v1/param-test", func(_ context.Context, in *queryInput) (*struct{}, error) {
				captured = in.Grade
				return &struct{}{}, nil
			})
		},
	})
	if err != nil {
		t.Fatalf("server.NewServer: %v", err)
	}

	rec1 := httptest.NewRecorder()
	handler.ServeHTTP(rec1, httptest.NewRequest(http.MethodGet, "/api/v1/param-test", nil))
	if rec1.Code != http.StatusNoContent || captured.IsSet {
		t.Fatalf("omitted param: code=%d captured=%+v", rec1.Code, captured)
	}

	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, "/api/v1/param-test?grade=3", nil))
	if rec2.Code != http.StatusNoContent || !captured.IsSet || captured.Value != 3 {
		t.Fatalf("set param: code=%d captured=%+v", rec2.Code, captured)
	}
}
