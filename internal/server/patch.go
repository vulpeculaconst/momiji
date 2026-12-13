package server

import (
	"bytes"
	"encoding/json"
	"reflect"

	"github.com/danielgtaylor/huma/v2"
)

// Optional distinguishes omitted vs explicit null vs concrete value in JSON
// PATCH payloads and exposes a nullable OpenAPI 3.1 schema (type: [<T>, "null"]).
type Optional[T any] struct {
	Set   bool
	Null  bool
	Value T
}

// UnmarshalJSON tracks whether the field was provided as null or a concrete value.
func (o *Optional[T]) UnmarshalJSON(data []byte) error {
	o.Set = true
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		o.Null = true
		var zero T
		o.Value = zero
		return nil
	}
	o.Null = false
	return json.Unmarshal(trimmed, &o.Value)
}

// Schema exposes a nullable OpenAPI 3.1 schema for Optional[T].
func (o Optional[T]) Schema(r huma.Registry) *huma.Schema {
	inner := huma.SchemaFromType(r, reflect.TypeFor[T]())
	if inner == nil {
		return &huma.Schema{Nullable: true}
	}
	cp := *inner
	cp.Nullable = true
	return &cp
}

// PatchValue distinguishes omitted vs explicit null vs concrete value for
// non-nullable PATCH fields so OpenAPI does not advertise null while explicit
// null payloads can still be rejected with 422 instead of silently ignored.
type PatchValue[T any] struct {
	Optional[T]
}

// Schema exposes a non-nullable OpenAPI 3.1 schema for PatchValue[T].
func (p PatchValue[T]) Schema(r huma.Registry) *huma.Schema {
	inner := huma.SchemaFromType(r, reflect.TypeFor[T]())
	if inner == nil {
		return &huma.Schema{}
	}
	cp := *inner
	cp.Nullable = false
	return &cp
}

// OptionalParam wraps a query parameter so handlers can distinguish omitted
// parameters from explicit zero/empty values.
type OptionalParam[T any] struct {
	Value T
	IsSet bool
}

// Receiver returns the underlying Value field for Huma parameter binding.
func (o *OptionalParam[T]) Receiver() reflect.Value {
	return reflect.ValueOf(o).Elem().Field(0)
}

// OnParamSet records whether the parameter was explicitly provided in the request.
func (o *OptionalParam[T]) OnParamSet(isSet bool, _ any) {
	o.IsSet = isSet
}

// Schema exposes the underlying OpenAPI 3.1 schema for T.
func (o OptionalParam[T]) Schema(r huma.Registry) *huma.Schema {
	inner := huma.SchemaFromType(r, reflect.TypeFor[T]())
	if inner == nil {
		return &huma.Schema{}
	}
	cp := *inner
	return &cp
}
