package humarichtext_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/vulpeculaconst/momiji/pkg/richtext"
	"github.com/vulpeculaconst/momiji/pkg/richtext/humarichtext"
)

func TestSchemas(t *testing.T) {
	reg := huma.NewMapRegistry("#/components/schemas/", huma.DefaultSchemaNamer)

	type samplePayload struct {
		Body        humarichtext.Input          `json:"body"`
		Optional    *humarichtext.OptionalInput `json:"optional,omitempty"`
		Doc         *humarichtext.DocDTO        `json:"doc,omitempty"`
		NullableDoc humarichtext.NullableDocDTO `json:"nullableDoc"`
	}

	s := huma.SchemaFromType(reg, reflect.TypeFor[samplePayload]())
	if s == nil {
		t.Fatal("expected non-nil schema for samplePayload")
	}

	// Verify component schemas were registered cleanly.
	for _, name := range []string{"RichDoc", "RichDocNode", "RichDocMark"} {
		if reg.Map()[name] == nil {
			t.Fatalf("expected component schema %q to be registered", name)
		}
	}

	bodySchema := s.Properties["body"]
	if bodySchema == nil || len(bodySchema.OneOf) != 2 {
		t.Fatalf("expected body oneOf of length 2, got %+v", bodySchema)
	}
	if bodySchema.OneOf[0].Ref != "#/components/schemas/RichDoc" || bodySchema.OneOf[1].Type != huma.TypeString {
		t.Fatalf("unexpected body oneOf variants: %+v", bodySchema.OneOf)
	}

	optSchema := s.Properties["optional"]
	if optSchema == nil || len(optSchema.OneOf) != 3 {
		t.Fatalf("expected optional oneOf of length 3, got %+v", optSchema)
	}
	if optSchema.OneOf[0].Ref != "#/components/schemas/RichDoc" ||
		optSchema.OneOf[1].Type != huma.TypeString ||
		optSchema.OneOf[2].Type != huma.TypeNull {
		t.Fatalf("unexpected optional oneOf variants: %+v", optSchema.OneOf)
	}

	docSchema := s.Properties["doc"]
	if docSchema == nil || docSchema.Ref != "#/components/schemas/RichDoc" {
		t.Fatalf("expected ref to RichDoc for *DocDTO, got %+v", docSchema)
	}

	nullableDocSchema := s.Properties["nullableDoc"]
	if nullableDocSchema == nil || len(nullableDocSchema.OneOf) != 2 {
		t.Fatalf("expected nullableDoc oneOf of length 2, got %+v", nullableDocSchema)
	}
	if nullableDocSchema.OneOf[0].Ref != "#/components/schemas/RichDoc" ||
		nullableDocSchema.OneOf[1].Type != huma.TypeNull {
		t.Fatalf("unexpected nullableDoc oneOf variants: %+v", nullableDocSchema.OneOf)
	}
}

func TestNullableDocDTOMarshal(t *testing.T) {
	empty := humarichtext.NewNullableDocDTO(nil)
	b, err := json.Marshal(empty)
	if err != nil {
		t.Fatalf("marshal nil NullableDocDTO: %v", err)
	}
	if string(b) != "null" {
		t.Fatalf("expected null, got %s", string(b))
	}

	var decoded humarichtext.NullableDocDTO
	if err := json.Unmarshal([]byte("null"), &decoded); err != nil {
		t.Fatalf("unmarshal null NullableDocDTO: %v", err)
	}
	if decoded.Doc != nil || decoded.ToDocument() != nil {
		t.Fatalf("expected nil doc after unmarshaling null, got %+v", decoded)
	}

	doc, err := richtext.FromPlainText("Note", richtext.LimitsDescription)
	if err != nil {
		t.Fatalf("FromPlainText failed: %v", err)
	}
	filled := humarichtext.NewNullableDocDTO(doc)
	b, err = json.Marshal(filled)
	if err != nil {
		t.Fatalf("marshal filled NullableDocDTO: %v", err)
	}
	if err := json.Unmarshal(b, &decoded); err != nil {
		t.Fatalf("unmarshal filled NullableDocDTO: %v", err)
	}
	if decoded.ToDocument().MarshalCanonical() != doc.MarshalCanonical() {
		t.Fatalf("round-trip mismatch: got %s, want %s", decoded.ToDocument().MarshalCanonical(), doc.MarshalCanonical())
	}
}

func TestDocDTORoundTrip(t *testing.T) {
	if humarichtext.FromDocument(nil) != nil {
		t.Fatal("expected nil FromDocument(nil)")
	}
	var nilDTO *humarichtext.DocDTO
	if nilDTO.ToDocument() != nil {
		t.Fatal("expected nil ToDocument on nil receiver")
	}

	doc, err := richtext.FromPlainText("Hello\n\nWorld", richtext.LimitsDescription)
	if err != nil {
		t.Fatalf("FromPlainText failed: %v", err)
	}
	dto := humarichtext.FromDocument(doc)
	if dto == nil {
		t.Fatal("expected non-nil DocDTO")
	}
	back := dto.ToDocument()
	if back.MarshalCanonical() != doc.MarshalCanonical() {
		t.Fatalf("round-trip mismatch: got %s, want %s", back.MarshalCanonical(), doc.MarshalCanonical())
	}
}

func TestInputUnmarshalAndParse(t *testing.T) {
	// Omitted field.
	var omitted struct {
		Body humarichtext.Input `json:"body"`
	}
	if err := json.Unmarshal([]byte(`{}`), &omitted); err != nil {
		t.Fatalf("unmarshal omitted: %v", err)
	}
	if omitted.Body.Set {
		t.Fatal("expected Set=false for omitted field")
	}
	if doc, err := omitted.Body.Parse(richtext.LimitsDescription); err != nil || doc != nil {
		t.Fatalf("expected nil, nil for omitted Parse, got (%v, %v)", doc, err)
	}

	// Explicit null.
	var nulled struct {
		Body humarichtext.OptionalInput `json:"body"`
	}
	if err := json.Unmarshal([]byte(`{"body":null}`), &nulled); err != nil {
		t.Fatalf("unmarshal null: %v", err)
	}
	if !nulled.Body.Set || !nulled.Body.Null || nulled.Body.IsString {
		t.Fatalf("unexpected null flags: %+v", nulled.Body)
	}
	if doc, err := nulled.Body.Parse(richtext.LimitsDescription); err != nil || doc != nil {
		t.Fatalf("expected nil, nil for null Parse, got (%v, %v)", doc, err)
	}

	// Plain-text JSON string.
	var strPayload struct {
		Body humarichtext.Input `json:"body"`
	}
	if err := json.Unmarshal([]byte(`{"body":"Line 1\nLine 2"}`), &strPayload); err != nil {
		t.Fatalf("unmarshal string: %v", err)
	}
	if !strPayload.Body.Set || strPayload.Body.Null || !strPayload.Body.IsString {
		t.Fatalf("unexpected string flags: %+v", strPayload.Body)
	}
	doc, err := strPayload.Body.Parse(richtext.LimitsDescription)
	if err != nil {
		t.Fatalf("parse string failed: %v", err)
	}
	if got := richtext.PlainText(doc); got != "Line 1\nLine 2" {
		t.Fatalf("unexpected plaintext: %q", got)
	}

	// RichDoc JSON object.
	rawObj := `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Hi","marks":[{"type":"bold"}]}]}]}`
	var objPayload struct {
		Body humarichtext.Input `json:"body"`
	}
	if err := json.Unmarshal([]byte(`{"body":`+rawObj+`}`), &objPayload); err != nil {
		t.Fatalf("unmarshal object: %v", err)
	}
	if !objPayload.Body.Set || objPayload.Body.Null || objPayload.Body.IsString {
		t.Fatalf("unexpected object flags: %+v", objPayload.Body)
	}
	doc, err = objPayload.Body.Parse(richtext.LimitsDescription)
	if err != nil {
		t.Fatalf("parse object failed: %v", err)
	}
	if doc.MarshalCanonical() != rawObj {
		t.Fatalf("canonical mismatch: got %s, want %s", doc.MarshalCanonical(), rawObj)
	}

	// Raw byte ceiling preserved and enforced on oversized object.
	huge := `{"body":{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"` + strings.Repeat(" ", 33000) + `"}]}]}}`
	var hugePayload struct {
		Body humarichtext.Input `json:"body"`
	}
	if err := json.Unmarshal([]byte(huge), &hugePayload); err != nil {
		t.Fatalf("unmarshal huge: %v", err)
	}
	_, err = hugePayload.Body.Parse(richtext.LimitsDescription)
	var ve *richtext.ValidationError
	if !errors.As(err, &ve) || ve.Issues[0].Code != richtext.CodePayloadTooLarge {
		t.Fatalf("expected payload_too_large, got %v", err)
	}
}
