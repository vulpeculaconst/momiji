// Package humarichtext adapts pkg/richtext to github.com/danielgtaylor/huma/v2
// so pkg/richtext stays free of Huma dependencies.
package humarichtext

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"

	"github.com/danielgtaylor/huma/v2"

	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

const (
	richDocSchemaName     = "RichDoc"
	richDocNodeSchemaName = "RichDocNode"
	richDocMarkSchemaName = "RichDocMark"
	richDocSchemaRef      = "#/components/schemas/" + richDocSchemaName
	richDocNodeSchemaRef  = "#/components/schemas/" + richDocNodeSchemaName
	richDocMarkSchemaRef  = "#/components/schemas/" + richDocMarkSchemaName
)

// DocDTO is the OpenAPI-typed output representation of a RichDoc v1 AST.
// Use NullableDocDTO (never *DocDTO with nullable:"true") to emit RichDoc | null in OpenAPI 3.1.
type DocDTO struct {
	Version int       `json:"version"`
	Type    string    `json:"type"`
	Content []NodeDTO `json:"content,omitempty"`
}

// NodeDTO is a node entry in DocDTO.
type NodeDTO struct {
	Type    richtext.NodeType `json:"type"`
	Attrs   map[string]any    `json:"attrs,omitempty"`
	Content []NodeDTO         `json:"content,omitempty"`
	Text    string            `json:"text,omitempty"`
	Marks   []MarkDTO         `json:"marks,omitempty"`
}

// MarkDTO is an inline formatting mark in NodeDTO.
type MarkDTO struct {
	Type  richtext.MarkType `json:"type"`
	Attrs map[string]any    `json:"attrs,omitempty"`
}

// FromDocument converts a *richtext.Document to a *DocDTO. A nil document
// returns nil.
func FromDocument(doc *richtext.Document) *DocDTO {
	if doc == nil {
		return nil
	}
	return &DocDTO{
		Version: doc.Version,
		Type:    doc.Type,
		Content: nodesToDTO(doc.Content),
	}
}

// ToDocument converts a *DocDTO back into a *richtext.Document. A nil receiver
// returns nil.
func (d *DocDTO) ToDocument() *richtext.Document {
	if d == nil {
		return nil
	}
	return &richtext.Document{
		Version: d.Version,
		Type:    d.Type,
		Content: dtoToNodes(d.Content),
	}
}

func nodesToDTO(nodes []richtext.Node) []NodeDTO {
	if len(nodes) == 0 {
		return nil
	}
	out := make([]NodeDTO, len(nodes))
	for i := range nodes {
		out[i] = NodeDTO{
			Type:    nodes[i].Type,
			Attrs:   nodes[i].Attrs,
			Content: nodesToDTO(nodes[i].Content),
			Text:    nodes[i].Text,
			Marks:   marksToDTO(nodes[i].Marks),
		}
	}
	return out
}

func dtoToNodes(nodes []NodeDTO) []richtext.Node {
	if len(nodes) == 0 {
		return nil
	}
	out := make([]richtext.Node, len(nodes))
	for i := range nodes {
		out[i] = richtext.Node{
			Type:    nodes[i].Type,
			Attrs:   nodes[i].Attrs,
			Content: dtoToNodes(nodes[i].Content),
			Text:    nodes[i].Text,
			Marks:   dtoToMarks(nodes[i].Marks),
		}
	}
	return out
}

func marksToDTO(marks []richtext.Mark) []MarkDTO {
	if len(marks) == 0 {
		return nil
	}
	out := make([]MarkDTO, len(marks))
	for i := range marks {
		out[i] = MarkDTO{
			Type:  marks[i].Type,
			Attrs: marks[i].Attrs,
		}
	}
	return out
}

func dtoToMarks(marks []MarkDTO) []richtext.Mark {
	if len(marks) == 0 {
		return nil
	}
	out := make([]richtext.Mark, len(marks))
	for i := range marks {
		out[i] = richtext.Mark{
			Type:  marks[i].Type,
			Attrs: marks[i].Attrs,
		}
	}
	return out
}

func ensureRichDocSchemas(r huma.Registry) {
	schemas := r.Map()
	if _, exists := schemas[richDocMarkSchemaName]; !exists {
		markEnum := make([]any, 0, len(richtext.AllowedMarkTypes()))
		for _, mt := range richtext.AllowedMarkTypes() {
			markEnum = append(markEnum, string(mt))
		}
		schemas[richDocMarkSchemaName] = &huma.Schema{
			Type: huma.TypeObject,
			Properties: map[string]*huma.Schema{
				"type": {
					Type: huma.TypeString,
					Enum: markEnum,
				},
				"attrs": {
					Type:                 huma.TypeObject,
					AdditionalProperties: true,
				},
			},
			Required:             []string{"type"},
			AdditionalProperties: false,
		}
	}

	if _, exists := schemas[richDocNodeSchemaName]; !exists {
		nodeEnum := make([]any, 0, len(richtext.AllowedNodeTypes()))
		for _, nt := range richtext.AllowedNodeTypes() {
			nodeEnum = append(nodeEnum, string(nt))
		}
		schemas[richDocNodeSchemaName] = &huma.Schema{
			Type: huma.TypeObject,
			Properties: map[string]*huma.Schema{
				"type": {
					Type: huma.TypeString,
					Enum: nodeEnum,
				},
				"attrs": {
					Type:                 huma.TypeObject,
					AdditionalProperties: true,
				},
				"content": {
					Type:  huma.TypeArray,
					Items: &huma.Schema{Ref: richDocNodeSchemaRef},
				},
				"text": {
					Type: huma.TypeString,
				},
				"marks": {
					Type:  huma.TypeArray,
					Items: &huma.Schema{Ref: richDocMarkSchemaRef},
				},
			},
			Required:             []string{"type"},
			AdditionalProperties: false,
		}
	}

	if _, exists := schemas[richDocSchemaName]; !exists {
		schemas[richDocSchemaName] = &huma.Schema{
			Type: huma.TypeObject,
			Properties: map[string]*huma.Schema{
				"version": {
					Type:  huma.TypeInteger,
					Const: richtext.Version,
				},
				"type": {
					Type:  huma.TypeString,
					Const: "doc",
				},
				"content": {
					Type:  huma.TypeArray,
					Items: &huma.Schema{Ref: richDocNodeSchemaRef},
				},
			},
			Required:             []string{"version", "type"},
			AdditionalProperties: false,
		}
	}
}

// Schema registers RichDoc, RichDocNode, and RichDocMark as regular object
// schemas in r and returns a $ref to #/components/schemas/RichDoc.
// Note: Huma v2 panics on nullable:"true" struct tags pointing at object $refs
// (schema.go:787); use NullableDocDTO for RichDoc | null fields.
func (DocDTO) Schema(r huma.Registry) *huma.Schema {
	ensureRichDocSchemas(r)
	return &huma.Schema{Ref: richDocSchemaRef}
}

// NullableDocDTO wraps *DocDTO so OpenAPI 3.1 emits
// oneOf: [{ $ref: "#/components/schemas/RichDoc" }, { type: "null" }]
// without hitting Huma v2's panic on nullable:"true" object $refs.
// Do NOT tag NullableDocDTO fields with nullable:"true".
type NullableDocDTO struct {
	Doc *DocDTO
}

// NewNullableDocDTO wraps doc as a NullableDocDTO.
func NewNullableDocDTO(doc *richtext.Document) NullableDocDTO {
	return NullableDocDTO{Doc: FromDocument(doc)}
}

// ToDocument returns the underlying *richtext.Document or nil.
func (n NullableDocDTO) ToDocument() *richtext.Document {
	return n.Doc.ToDocument()
}

// MarshalJSON encodes null or the underlying RichDoc JSON object.
func (n NullableDocDTO) MarshalJSON() ([]byte, error) {
	if n.Doc == nil {
		return []byte("null"), nil
	}
	return json.Marshal(n.Doc)
}

// UnmarshalJSON decodes null or a RichDoc JSON object.
func (n *NullableDocDTO) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		n.Doc = nil
		return nil
	}
	var d DocDTO
	if err := json.Unmarshal(trimmed, &d); err != nil {
		return err
	}
	n.Doc = &d
	return nil
}

// Schema emits oneOf: [{ $ref: "#/components/schemas/RichDoc" }, { type: "null" }].
func (NullableDocDTO) Schema(r huma.Registry) *huma.Schema {
	ensureRichDocSchemas(r)
	return &huma.Schema{
		OneOf: []*huma.Schema{
			{Ref: richDocSchemaRef},
			{Type: huma.TypeNull},
		},
	}
}

// Input accepts either a RichDoc v1 JSON object or a plain-text JSON string.
// It retains the exact raw JSON bytes so handlers can enforce byte ceilings and
// closed-key validation via Parse.
type Input struct {
	Raw      []byte
	Set      bool
	Null     bool
	IsString bool
}

// Schema emits oneOf: [{ $ref: "#/components/schemas/RichDoc" }, { type: "string" }].
func (Input) Schema(r huma.Registry) *huma.Schema {
	ensureRichDocSchemas(r)
	return &huma.Schema{
		OneOf: []*huma.Schema{
			{Ref: richDocSchemaRef},
			{Type: huma.TypeString},
		},
	}
}

// UnmarshalJSON captures the raw JSON payload without losing byte count or
// swallowing malformed ASTs.
func (i *Input) UnmarshalJSON(data []byte) error {
	i.Set = true
	i.Raw = append(i.Raw[:0], data...)
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		i.Null = true
		i.IsString = false
		return nil
	}
	i.Null = false
	i.IsString = len(trimmed) > 0 && trimmed[0] == '"'
	return nil
}

// Parse validates and converts the captured JSON payload against limits.
// JSON strings go through richtext.FromPlainText, JSON objects go through
// richtext.ParseAndValidate, and omitted/null/empty values return nil, nil.
func (i Input) Parse(limits richtext.Limits) (*richtext.Document, error) {
	if !i.Set || i.Null {
		return nil, nil
	}
	trimmed := bytes.TrimSpace(i.Raw)
	if len(trimmed) == 0 {
		return nil, nil
	}
	if i.IsString {
		if limits.MaxBytes > 0 && len(trimmed) > limits.MaxBytes {
			return nil, &richtext.ValidationError{
				Issues: []richtext.Issue{{
					Code:   richtext.CodePayloadTooLarge,
					Params: map[string]any{"max": limits.MaxBytes},
				}},
			}
		}
		dec := json.NewDecoder(bytes.NewReader(trimmed))
		var s string
		if err := dec.Decode(&s); err != nil {
			return nil, &richtext.ValidationError{
				Issues: []richtext.Issue{{Code: richtext.CodeInvalidJSON}},
			}
		}
		if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
			return nil, &richtext.ValidationError{
				Issues: []richtext.Issue{{Code: richtext.CodeInvalidJSON}},
			}
		}
		return richtext.FromPlainText(s, limits)
	}
	return richtext.ParseAndValidate(trimmed, limits)
}

// OptionalInput accepts a RichDoc v1 JSON object, a plain-text JSON string, or
// explicit null. Do NOT tag *OptionalInput with nullable:"true".
type OptionalInput struct {
	Input
}

// Schema emits oneOf: [{ $ref: "#/components/schemas/RichDoc" }, { type: "string" }, { type: "null" }].
func (OptionalInput) Schema(r huma.Registry) *huma.Schema {
	ensureRichDocSchemas(r)
	return &huma.Schema{
		OneOf: []*huma.Schema{
			{Ref: richDocSchemaRef},
			{Type: huma.TypeString},
			{Type: huma.TypeNull},
		},
	}
}
