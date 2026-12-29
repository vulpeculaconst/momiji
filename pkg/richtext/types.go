// Package richtext provides Momiji's RichDoc v1 JSON AST types, strict
// closed-allowlist validator, anti-DoS ceilings, canonicalizer, and FTS5
// plain-text extractor. It depends only on the Go standard library and
// golang.org/x/text/unicode/norm.
package richtext

import (
	"fmt"
	"strings"
)

// Version is the current RichDoc AST schema version.
const Version = 1

// Structural anti-DoS ceilings shared across all content tiers.
const (
	MaxDepth             = 16
	MaxNodes             = 2000
	MaxURLLen            = 2048
	MaxColSpan           = 10
	MaxRowSpan           = 10
	MaxOrderedListStart  = 9999
	MaxCodeLanguageLen   = 32
	MaxRubyBaseRunes     = 64
	MaxRubyTextRunes     = 128
	MaxCalloutTitleRunes = 120
)

// Machine-readable validation issue codes emitted by pkg/richtext.
const (
	CodeInvalidJSON           = "richtext.invalid_json"
	CodeUnsupportedVersion    = "richtext.unsupported_version"
	CodePayloadTooLarge       = "richtext.payload_too_large"
	CodeNestingTooDeep        = "richtext.nesting_too_deep"
	CodeTooManyNodes          = "richtext.too_many_nodes"
	CodeTooLong               = "richtext.too_long"
	CodeUnsupportedNode       = "richtext.unsupported_node"
	CodeUnsupportedMark       = "richtext.unsupported_mark"
	CodeInvalidAttrs          = "richtext.invalid_attrs"
	CodeInvalidStructure      = "richtext.invalid_structure"
	CodeInvalidURL            = "richtext.invalid_url"
	CodeControlCharDisallowed = "richtext.control_char_disallowed"
)

// NodeType identifies a node in a RichDoc AST.
type NodeType string

// Closed allowlist of RichDoc v1 node types.
const (
	NodeParagraph      NodeType = "paragraph"
	NodeHeading        NodeType = "heading"
	NodeBulletList     NodeType = "bulletList"
	NodeOrderedList    NodeType = "orderedList"
	NodeListItem       NodeType = "listItem"
	NodeBlockquote     NodeType = "blockquote"
	NodeCodeBlock      NodeType = "codeBlock"
	NodeHorizontalRule NodeType = "horizontalRule"
	NodeTable          NodeType = "table"
	NodeTableRow       NodeType = "tableRow"
	NodeTableHeader    NodeType = "tableHeader"
	NodeTableCell      NodeType = "tableCell"
	NodeText           NodeType = "text"
	NodeHardBreak      NodeType = "hardBreak"
	NodeRuby           NodeType = "ruby"
	NodeCallout        NodeType = "callout"
)

// CalloutTone identifies the semantic tone of a callout block node.
type CalloutTone string

// Closed allowlist of callout tones matching Momiji's GuideCallout.
const (
	CalloutToneNote    CalloutTone = "note"
	CalloutToneTip     CalloutTone = "tip"
	CalloutToneWarning CalloutTone = "warning"
)

// MarkType identifies an inline formatting mark on a text node.
type MarkType string

// Closed allowlist of RichDoc v1 mark types.
const (
	MarkBold          MarkType = "bold"
	MarkItalic        MarkType = "italic"
	MarkStrike        MarkType = "strike"
	MarkCode          MarkType = "code"
	MarkLink          MarkType = "link"
	MarkTermHighlight MarkType = "termHighlight"
)

// TermHighlightKind identifies the semantic category of a termHighlight mark.
type TermHighlightKind string

// Closed allowlist of termHighlight kinds matching WaniKani mnemonic categories.
const (
	TermHighlightRadical TermHighlightKind = "radical"
	TermHighlightKanji   TermHighlightKind = "kanji"
	TermHighlightVocab   TermHighlightKind = "vocab"
	TermHighlightReading TermHighlightKind = "reading"
)

// Document is the top-level RichDoc v1 JSON AST object.
type Document struct {
	Version int    `json:"version"`
	Type    string `json:"type"`
	Content []Node `json:"content,omitempty"`
}

// Node represents a single block or inline node in a RichDoc AST.
type Node struct {
	Type    NodeType       `json:"type"`
	Attrs   map[string]any `json:"attrs,omitempty"`
	Content []Node         `json:"content,omitempty"`
	Text    string         `json:"text,omitempty"`
	Marks   []Mark         `json:"marks,omitempty"`
}

// Mark represents an inline formatting mark attached to a text node.
type Mark struct {
	Type  MarkType       `json:"type"`
	Attrs map[string]any `json:"attrs,omitempty"`
}

// Limits configures per-field size ceilings and structural bounds for validation.
type Limits struct {
	MaxVisibleRunes      int
	MaxBytes             int
	MaxDepth             int
	MaxNodes             int
	MaxURLLen            int
	MaxColSpan           int
	MaxRowSpan           int
	MaxOrderedListStart  int
	MaxCodeLanguageLen   int
	MaxRubyBaseRunes     int
	MaxRubyTextRunes     int
	MaxCalloutTitleRunes int
}

// Tiered RichDoc validation limits.
var (
	LimitsDescription = Limits{
		MaxVisibleRunes:      2000,
		MaxBytes:             32 * 1024,
		MaxDepth:             MaxDepth,
		MaxNodes:             MaxNodes,
		MaxURLLen:            MaxURLLen,
		MaxColSpan:           MaxColSpan,
		MaxRowSpan:           MaxRowSpan,
		MaxOrderedListStart:  MaxOrderedListStart,
		MaxCodeLanguageLen:   MaxCodeLanguageLen,
		MaxRubyBaseRunes:     MaxRubyBaseRunes,
		MaxRubyTextRunes:     MaxRubyTextRunes,
		MaxCalloutTitleRunes: MaxCalloutTitleRunes,
	}
	LimitsMnemonic = Limits{
		MaxVisibleRunes:      4000,
		MaxBytes:             64 * 1024,
		MaxDepth:             MaxDepth,
		MaxNodes:             MaxNodes,
		MaxURLLen:            MaxURLLen,
		MaxColSpan:           MaxColSpan,
		MaxRowSpan:           MaxRowSpan,
		MaxOrderedListStart:  MaxOrderedListStart,
		MaxCodeLanguageLen:   MaxCodeLanguageLen,
		MaxRubyBaseRunes:     MaxRubyBaseRunes,
		MaxRubyTextRunes:     MaxRubyTextRunes,
		MaxCalloutTitleRunes: MaxCalloutTitleRunes,
	}
	LimitsNote = Limits{
		MaxVisibleRunes:      8000,
		MaxBytes:             128 * 1024,
		MaxDepth:             MaxDepth,
		MaxNodes:             MaxNodes,
		MaxURLLen:            MaxURLLen,
		MaxColSpan:           MaxColSpan,
		MaxRowSpan:           MaxRowSpan,
		MaxOrderedListStart:  MaxOrderedListStart,
		MaxCodeLanguageLen:   MaxCodeLanguageLen,
		MaxRubyBaseRunes:     MaxRubyBaseRunes,
		MaxRubyTextRunes:     MaxRubyTextRunes,
		MaxCalloutTitleRunes: MaxCalloutTitleRunes,
	}

	limitsStored = Limits{
		MaxVisibleRunes:      100_000,
		MaxBytes:             1 << 20, // 1 MiB
		MaxDepth:             MaxDepth,
		MaxNodes:             MaxNodes,
		MaxURLLen:            MaxURLLen,
		MaxColSpan:           MaxColSpan,
		MaxRowSpan:           MaxRowSpan,
		MaxOrderedListStart:  MaxOrderedListStart,
		MaxCodeLanguageLen:   MaxCodeLanguageLen,
		MaxRubyBaseRunes:     MaxRubyBaseRunes,
		MaxRubyTextRunes:     MaxRubyTextRunes,
		MaxCalloutTitleRunes: MaxCalloutTitleRunes,
	}
)

// Issue describes a single machine-readable RichDoc validation failure.
type Issue struct {
	Code   string         `json:"code"`
	Params map[string]any `json:"params,omitempty"`
}

// ValidationError aggregates one or more RichDoc validation issues.
type ValidationError struct {
	Issues []Issue
}

// Error implements the Go error interface.
func (e *ValidationError) Error() string {
	if e == nil || len(e.Issues) == 0 {
		return "richtext validation failed"
	}
	if len(e.Issues) == 1 {
		return fmt.Sprintf("richtext validation failed: %s", e.Issues[0].Code)
	}
	codes := make([]string, len(e.Issues))
	for i, iss := range e.Issues {
		codes[i] = iss.Code
	}
	return fmt.Sprintf("richtext validation failed: %s", strings.Join(codes, ", "))
}

func newValidationError(code string, params map[string]any) *ValidationError {
	return &ValidationError{
		Issues: []Issue{{Code: code, Params: params}},
	}
}

func effectiveLimits(l Limits) Limits {
	if l.MaxDepth <= 0 {
		l.MaxDepth = MaxDepth
	}
	if l.MaxNodes <= 0 {
		l.MaxNodes = MaxNodes
	}
	if l.MaxURLLen <= 0 {
		l.MaxURLLen = MaxURLLen
	}
	if l.MaxColSpan <= 0 {
		l.MaxColSpan = MaxColSpan
	}
	if l.MaxRowSpan <= 0 {
		l.MaxRowSpan = MaxRowSpan
	}
	if l.MaxOrderedListStart <= 0 {
		l.MaxOrderedListStart = MaxOrderedListStart
	}
	if l.MaxCodeLanguageLen <= 0 {
		l.MaxCodeLanguageLen = MaxCodeLanguageLen
	}
	if l.MaxRubyBaseRunes <= 0 {
		l.MaxRubyBaseRunes = MaxRubyBaseRunes
	}
	if l.MaxRubyTextRunes <= 0 {
		l.MaxRubyTextRunes = MaxRubyTextRunes
	}
	if l.MaxCalloutTitleRunes <= 0 {
		l.MaxCalloutTitleRunes = MaxCalloutTitleRunes
	}
	return l
}

// contentKind describes how a node's children are grouped for validation and
// plain-text extraction.
type contentKind uint8

const (
	contentNone contentKind = iota
	contentInline
	contentBlock
	contentTextOnly
	contentListItems
	contentTableRows
	contentTableCells
)

// nodeSpec declaratively describes a RichDoc node type so future Slice 2
// constructs (entryRef, termHighlight, ruby, callout) plug into the registry
// without rewriting tree walkers.
type nodeSpec struct {
	content         contentKind
	allowedChildren map[NodeType]bool
	minChildren     int
	isBlock         bool
	isText          bool
	meaningfulLeaf  bool
	isCodeBlock     bool
	allowMarks      bool
	disallowedMarks map[MarkType]bool
	validateAttrs   func(attrs map[string]any, limits Limits) (map[string]any, *Issue)
}

// markSpec declaratively describes a RichDoc mark type and its canonical sort
// order.
type markSpec struct {
	order         int
	validateAttrs func(attrs map[string]any, limits Limits) (map[string]any, *Issue)
}

var (
	inlineChildren = nodeTypeSet(NodeText, NodeHardBreak, NodeRuby)
	blockChildren  = nodeTypeSet(
		NodeParagraph,
		NodeHeading,
		NodeBulletList,
		NodeOrderedList,
		NodeBlockquote,
		NodeCodeBlock,
		NodeHorizontalRule,
		NodeTable,
		NodeCallout,
	)
	calloutBlockChildren = nodeTypeSet(
		NodeParagraph,
		NodeHeading,
		NodeBulletList,
		NodeOrderedList,
		NodeCodeBlock,
		NodeHorizontalRule,
	)
	cellBlockChildren = nodeTypeSet(
		NodeParagraph,
		NodeHeading,
		NodeBulletList,
		NodeOrderedList,
		NodeBlockquote,
		NodeCodeBlock,
		NodeHorizontalRule,
	)
	listItemChildren  = nodeTypeSet(NodeListItem)
	tableRowChildren  = nodeTypeSet(NodeTableRow)
	tableCellChildren = nodeTypeSet(NodeTableHeader, NodeTableCell)
	textOnlyChildren  = nodeTypeSet(NodeText)
)

// AllowedNodeTypes lists all RichDoc v1 node types in canonical order.
func AllowedNodeTypes() []NodeType {
	return []NodeType{
		NodeParagraph,
		NodeHeading,
		NodeBulletList,
		NodeOrderedList,
		NodeListItem,
		NodeBlockquote,
		NodeCodeBlock,
		NodeHorizontalRule,
		NodeTable,
		NodeTableRow,
		NodeTableHeader,
		NodeTableCell,
		NodeText,
		NodeHardBreak,
		NodeRuby,
		NodeCallout,
	}
}

// AllowedMarkTypes lists all RichDoc v1 mark types in canonical sort order.
func AllowedMarkTypes() []MarkType {
	return []MarkType{
		MarkBold,
		MarkItalic,
		MarkStrike,
		MarkCode,
		MarkLink,
		MarkTermHighlight,
	}
}

var nodeSpecs = map[NodeType]nodeSpec{
	NodeParagraph: {
		content:         contentInline,
		allowedChildren: inlineChildren,
		minChildren:     0,
		isBlock:         true,
		validateAttrs:   validateNoAttrs,
	},
	NodeHeading: {
		content:         contentInline,
		allowedChildren: inlineChildren,
		minChildren:     0,
		isBlock:         true,
		validateAttrs:   validateHeadingAttrs,
	},
	NodeBulletList: {
		content:         contentListItems,
		allowedChildren: listItemChildren,
		minChildren:     1,
		isBlock:         true,
		validateAttrs:   validateNoAttrs,
	},
	NodeOrderedList: {
		content:         contentListItems,
		allowedChildren: listItemChildren,
		minChildren:     1,
		isBlock:         true,
		validateAttrs:   validateOrderedListAttrs,
	},
	NodeListItem: {
		content:         contentBlock,
		allowedChildren: blockChildren,
		minChildren:     1,
		isBlock:         true,
		validateAttrs:   validateNoAttrs,
	},
	NodeBlockquote: {
		content:         contentBlock,
		allowedChildren: blockChildren,
		minChildren:     1,
		isBlock:         true,
		validateAttrs:   validateNoAttrs,
	},
	NodeCodeBlock: {
		content:         contentTextOnly,
		allowedChildren: textOnlyChildren,
		minChildren:     0,
		isBlock:         true,
		isCodeBlock:     true,
		validateAttrs:   validateCodeBlockAttrs,
	},
	NodeHorizontalRule: {
		content:        contentNone,
		isBlock:        true,
		meaningfulLeaf: true,
		validateAttrs:  validateNoAttrs,
	},
	NodeTable: {
		content:         contentTableRows,
		allowedChildren: tableRowChildren,
		minChildren:     1,
		isBlock:         true,
		validateAttrs:   validateNoAttrs,
	},
	NodeTableRow: {
		content:         contentTableCells,
		allowedChildren: tableCellChildren,
		minChildren:     1,
		isBlock:         true,
		validateAttrs:   validateNoAttrs,
	},
	NodeTableHeader: {
		content:         contentBlock,
		allowedChildren: cellBlockChildren,
		minChildren:     1,
		isBlock:         true,
		validateAttrs:   validateTableCellAttrs,
	},
	NodeTableCell: {
		content:         contentBlock,
		allowedChildren: cellBlockChildren,
		minChildren:     1,
		isBlock:         true,
		validateAttrs:   validateTableCellAttrs,
	},
	NodeText: {
		content:       contentNone,
		isText:        true,
		allowMarks:    true,
		validateAttrs: validateNoAttrs,
	},
	NodeHardBreak: {
		content:       contentNone,
		validateAttrs: validateNoAttrs,
	},
	NodeRuby: {
		content:         contentNone,
		meaningfulLeaf:  true,
		allowMarks:      true,
		disallowedMarks: markTypeSet(MarkCode),
		validateAttrs:   validateRubyAttrs,
	},
	NodeCallout: {
		content:         contentBlock,
		allowedChildren: calloutBlockChildren,
		minChildren:     1,
		isBlock:         true,
		validateAttrs:   validateCalloutAttrs,
	},
}

var markSpecs = map[MarkType]markSpec{
	MarkBold: {
		order:         0,
		validateAttrs: validateNoAttrs,
	},
	MarkItalic: {
		order:         1,
		validateAttrs: validateNoAttrs,
	},
	MarkStrike: {
		order:         2,
		validateAttrs: validateNoAttrs,
	},
	MarkCode: {
		order:         3,
		validateAttrs: validateNoAttrs,
	},
	MarkLink: {
		order:         4,
		validateAttrs: validateLinkAttrs,
	},
	MarkTermHighlight: {
		order:         5,
		validateAttrs: validateTermHighlightAttrs,
	},
}

func nodeTypeSet(types ...NodeType) map[NodeType]bool {
	set := make(map[NodeType]bool, len(types))
	for _, t := range types {
		set[t] = true
	}
	return set
}

func markTypeSet(types ...MarkType) map[MarkType]bool {
	set := make(map[MarkType]bool, len(types))
	for _, t := range types {
		set[t] = true
	}
	return set
}
