package richtext

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

var codeLanguageRe = regexp.MustCompile(`^[a-z0-9_+-]{1,32}$`)

// ParseAndValidate strictly decodes and validates raw RichDoc JSON bytes against
// limits. It enforces limits.MaxBytes before parsing JSON and returns nil, nil
// when a valid document canonicalizes to empty.
func ParseAndValidate(raw []byte, limits Limits) (*Document, error) {
	limits = effectiveLimits(limits)
	if limits.MaxBytes > 0 && len(raw) > limits.MaxBytes {
		return nil, newValidationError(CodePayloadTooLarge, map[string]any{"max": limits.MaxBytes})
	}

	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return nil, newValidationError(CodeInvalidJSON, nil)
	}
	if err := validateJSONObjectKeys(trimmed); err != nil {
		return nil, err
	}

	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.DisallowUnknownFields()
	dec.UseNumber()

	var doc Document
	if err := dec.Decode(&doc); err != nil {
		return nil, newValidationError(CodeInvalidJSON, nil)
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return nil, newValidationError(CodeInvalidJSON, nil)
	}

	return validateDocInternal(&doc, limits, true)
}

type jsonFrame struct {
	kind      byte // '{' or '['
	fieldKind byte // 'd' doc, 'n' node, 'm' mark, 'c' content array, 'k' marks array, 'a' attrs, 'x' other
	expectKey bool
	lastKey   string
	seen      map[string]struct{}
}

func validateJSONObjectKeys(trimmed []byte) error {
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()

	var stack []jsonFrame
	finishValue := func() {
		if len(stack) > 0 && stack[len(stack)-1].kind == '{' {
			stack[len(stack)-1].expectKey = true
		}
	}

	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			if len(stack) != 0 {
				return newValidationError(CodeInvalidJSON, nil)
			}
			return nil
		}
		if err != nil {
			return newValidationError(CodeInvalidJSON, nil)
		}

		switch t := tok.(type) {
		case json.Delim:
			switch t {
			case '{':
				fk := byte('x')
				if len(stack) == 0 {
					fk = 'd'
				} else {
					parent := stack[len(stack)-1]
					if parent.kind == '[' {
						switch parent.fieldKind {
						case 'c':
							fk = 'n'
						case 'k':
							fk = 'm'
						}
					} else if parent.kind == '{' && parent.lastKey == "attrs" && (parent.fieldKind == 'n' || parent.fieldKind == 'm') {
						fk = 'a'
					}
				}
				stack = append(stack, jsonFrame{
					kind:      '{',
					fieldKind: fk,
					expectKey: true,
					seen:      make(map[string]struct{}),
				})
			case '[':
				fk := byte('x')
				if len(stack) > 0 {
					parent := stack[len(stack)-1]
					if parent.kind == '{' && (parent.fieldKind == 'd' || parent.fieldKind == 'n') && parent.lastKey == "content" {
						fk = 'c'
					} else if parent.kind == '{' && parent.fieldKind == 'n' && parent.lastKey == "marks" {
						fk = 'k'
					}
				}
				stack = append(stack, jsonFrame{
					kind:      '[',
					fieldKind: fk,
				})
			case '}', ']':
				if len(stack) == 0 {
					return newValidationError(CodeInvalidJSON, nil)
				}
				want := byte('{')
				if t == ']' {
					want = '['
				}
				if stack[len(stack)-1].kind != want {
					return newValidationError(CodeInvalidJSON, nil)
				}
				stack = stack[:len(stack)-1]
				finishValue()
			default:
				return newValidationError(CodeInvalidJSON, nil)
			}
		case string:
			if len(stack) > 0 && stack[len(stack)-1].kind == '{' && stack[len(stack)-1].expectKey {
				top := &stack[len(stack)-1]
				if _, dup := top.seen[t]; dup {
					return newValidationError(CodeInvalidJSON, nil)
				}
				if !isExactAllowedKey(top.fieldKind, t) {
					return newValidationError(CodeInvalidJSON, nil)
				}
				top.seen[t] = struct{}{}
				top.lastKey = t
				top.expectKey = false
			} else {
				finishValue()
			}
		default:
			finishValue()
		}
	}
}

func isExactAllowedKey(fieldKind byte, key string) bool {
	switch fieldKind {
	case 'd':
		return key == "version" || key == "type" || key == "content"
	case 'n':
		return key == "type" || key == "attrs" || key == "content" || key == "text" || key == "marks"
	case 'm':
		return key == "type" || key == "attrs"
	default:
		return true
	}
}

// ValidateDoc validates and canonicalizes an already-decoded RichDoc AST
// against limits. A nil input or a document that canonicalizes to empty
// returns nil, nil.
func ValidateDoc(doc *Document, limits Limits) (*Document, error) {
	if doc == nil {
		return nil, nil
	}
	limits = effectiveLimits(limits)
	return validateDocInternal(doc, limits, true)
}

func validateDocInternal(doc *Document, limits Limits, checkCanonicalBytes bool) (*Document, error) {
	if doc.Version != Version {
		return nil, newValidationError(CodeUnsupportedVersion, nil)
	}
	if doc.Type != "doc" {
		return nil, newValidationError(CodeInvalidStructure, nil)
	}

	state := &validationState{limits: limits}
	content, err := state.validateChildren(doc.Content, blockChildren, 1, 0)
	if err != nil {
		return nil, err
	}

	out := &Document{
		Version: Version,
		Type:    "doc",
		Content: content,
	}

	plain := PlainText(out)
	if strings.TrimSpace(plain) == "" && !hasMeaningfulLeaf(out.Content) {
		return nil, nil
	}

	if limits.MaxVisibleRunes > 0 && utf8.RuneCountInString(plain) > limits.MaxVisibleRunes {
		return nil, newValidationError(CodeTooLong, map[string]any{"max": limits.MaxVisibleRunes})
	}

	if checkCanonicalBytes && limits.MaxBytes > 0 {
		canonical := out.MarshalCanonical()
		if len(canonical) > limits.MaxBytes {
			return nil, newValidationError(CodePayloadTooLarge, map[string]any{"max": limits.MaxBytes})
		}
	}

	return out, nil
}

// FromPlainText converts plain user text into a canonical RichDoc v1 AST.
// It normalizes CRLF/CR to LF, checks UTF-8 and control/bidi characters,
// replaces tabs with spaces, NFC-normalizes, trims outer whitespace, and splits
// blank-line-separated blocks into paragraphs with hardBreak nodes for single
// newlines. Empty input returns nil, nil.
func FromPlainText(s string, limits Limits) (*Document, error) {
	limits = effectiveLimits(limits)
	if limits.MaxBytes > 0 && len(s) > limits.MaxBytes {
		return nil, newValidationError(CodePayloadTooLarge, map[string]any{"max": limits.MaxBytes})
	}
	if !utf8.ValidString(s) {
		return nil, newValidationError(CodeControlCharDisallowed, nil)
	}

	normalized := strings.ReplaceAll(s, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")

	for _, r := range normalized {
		if isDisallowedControlOrBidi(r, true) {
			return nil, newValidationError(CodeControlCharDisallowed, nil)
		}
	}

	normalized = strings.ReplaceAll(normalized, "\t", " ")
	normalized = norm.NFC.String(normalized)
	normalized = strings.TrimSpace(normalized)
	if normalized == "" {
		return nil, nil
	}

	lines := strings.Split(normalized, "\n")
	var content []Node
	var paraLines []string
	flushParagraph := func() {
		if len(paraLines) == 0 {
			return
		}
		inlines := make([]Node, 0, len(paraLines)*2-1)
		for i, line := range paraLines {
			if i > 0 {
				inlines = append(inlines, Node{Type: NodeHardBreak})
			}
			inlines = append(inlines, Node{Type: NodeText, Text: line})
		}
		content = append(content, Node{
			Type:    NodeParagraph,
			Content: inlines,
		})
		paraLines = paraLines[:0]
	}

	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			flushParagraph()
			continue
		}
		paraLines = append(paraLines, line)
	}
	flushParagraph()

	if len(content) == 0 {
		return nil, nil
	}

	doc := &Document{
		Version: Version,
		Type:    "doc",
		Content: content,
	}
	return validateDocInternal(doc, limits, true)
}

// ParseStored parses a persisted canonical RichDoc JSON string using relaxed
// byte/rune limits while keeping structural ceilings enforced. An empty string
// returns nil, nil.
func ParseStored(raw string) (*Document, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	return ParseAndValidate([]byte(raw), limitsStored)
}

// ParseStoredLegacy reads either a persisted RichDoc JSON object (via
// ParseStored) or legacy plain-text snapshots (via FromPlainText with
// LimitsNote). An empty string returns nil, nil.
func ParseStoredLegacy(raw string) (*Document, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, nil
	}
	if strings.HasPrefix(trimmed, "{") {
		return ParseStored(trimmed)
	}
	return FromPlainText(raw, LimitsNote)
}

// MarshalCanonical serializes d into deterministic canonical JSON without HTML
// escaping. A nil receiver returns the empty string "".
func (d *Document) MarshalCanonical() string {
	if d == nil {
		return ""
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(d); err != nil {
		return ""
	}
	return strings.TrimSuffix(buf.String(), "\n")
}

const (
	ctxInCodeBlock uint8 = 1 << iota
	ctxInCallout
	ctxInTableCell
)

type validationState struct {
	limits    Limits
	nodeCount int
}

func (s *validationState) validateChildren(children []Node, allowed map[NodeType]bool, depth int, ctxFlags uint8) ([]Node, error) {
	if len(children) == 0 {
		return nil, nil
	}
	if depth > s.limits.MaxDepth {
		return nil, newValidationError(CodeNestingTooDeep, map[string]any{"max": s.limits.MaxDepth})
	}

	out := make([]Node, 0, len(children))
	for i := range children {
		n, err := s.validateNode(&children[i], allowed, depth, ctxFlags)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, nil
}

func (s *validationState) validateNode(node *Node, allowed map[NodeType]bool, depth int, ctxFlags uint8) (Node, error) {
	s.nodeCount++
	if s.nodeCount > s.limits.MaxNodes {
		return Node{}, newValidationError(CodeTooManyNodes, map[string]any{"max": s.limits.MaxNodes})
	}
	if depth > s.limits.MaxDepth {
		return Node{}, newValidationError(CodeNestingTooDeep, map[string]any{"max": s.limits.MaxDepth})
	}

	spec, ok := nodeSpecs[node.Type]
	if !ok {
		return Node{}, newValidationError(CodeUnsupportedNode, nil)
	}
	if !allowed[node.Type] {
		return Node{}, newValidationError(CodeInvalidStructure, nil)
	}
	if (ctxFlags&ctxInCallout) != 0 && (node.Type == NodeCallout || node.Type == NodeBlockquote || node.Type == NodeTable) {
		return Node{}, newValidationError(CodeInvalidStructure, nil)
	}
	if (ctxFlags&ctxInTableCell) != 0 && (node.Type == NodeCallout || node.Type == NodeTable) {
		return Node{}, newValidationError(CodeInvalidStructure, nil)
	}

	attrs, issue := spec.validateAttrs(node.Attrs, s.limits)
	if issue != nil {
		return Node{}, &ValidationError{Issues: []Issue{*issue}}
	}

	inCodeBlock := (ctxFlags & ctxInCodeBlock) != 0
	if spec.isText {
		return s.validateTextNode(node, inCodeBlock)
	}

	if node.Text != "" {
		return Node{}, newValidationError(CodeInvalidStructure, nil)
	}

	var marks []Mark
	if len(node.Marks) > 0 {
		if !spec.allowMarks || inCodeBlock {
			return Node{}, newValidationError(CodeUnsupportedMark, nil)
		}
		var err error
		marks, err = validateMarks(node.Marks, s.limits, spec.disallowedMarks)
		if err != nil {
			return Node{}, err
		}
	}

	if spec.content == contentNone {
		if len(node.Content) > 0 {
			return Node{}, newValidationError(CodeInvalidStructure, nil)
		}
		return Node{
			Type:  node.Type,
			Attrs: attrs,
			Marks: marks,
		}, nil
	}

	if len(node.Content) < spec.minChildren {
		return Node{}, newValidationError(CodeInvalidStructure, nil)
	}

	childFlags := ctxFlags
	if spec.isCodeBlock {
		childFlags |= ctxInCodeBlock
	}
	if node.Type == NodeCallout {
		childFlags |= ctxInCallout
	}
	if node.Type == NodeTableCell || node.Type == NodeTableHeader {
		childFlags |= ctxInTableCell
	}
	children, err := s.validateChildren(node.Content, spec.allowedChildren, depth+1, childFlags)
	if err != nil {
		return Node{}, err
	}

	return Node{
		Type:    node.Type,
		Attrs:   attrs,
		Content: children,
		Marks:   marks,
	}, nil
}

func (s *validationState) validateTextNode(node *Node, inCodeBlock bool) (Node, error) {
	if len(node.Content) > 0 {
		return Node{}, newValidationError(CodeInvalidStructure, nil)
	}
	if node.Text == "" {
		return Node{}, newValidationError(CodeInvalidStructure, nil)
	}
	if !utf8.ValidString(node.Text) {
		return Node{}, newValidationError(CodeControlCharDisallowed, nil)
	}
	for _, r := range node.Text {
		if isDisallowedControlOrBidi(r, inCodeBlock) {
			return Node{}, newValidationError(CodeControlCharDisallowed, nil)
		}
	}

	normalizedText := norm.NFC.String(node.Text)

	if len(node.Marks) > 0 && inCodeBlock {
		return Node{}, newValidationError(CodeUnsupportedMark, nil)
	}

	marks, err := validateMarks(node.Marks, s.limits, nil)
	if err != nil {
		return Node{}, err
	}

	return Node{
		Type:  NodeText,
		Text:  normalizedText,
		Marks: marks,
	}, nil
}

func validateMarks(marks []Mark, limits Limits, disallowed map[MarkType]bool) ([]Mark, error) {
	if len(marks) == 0 {
		return nil, nil
	}

	seen := make(map[MarkType]bool, len(marks))
	out := make([]Mark, 0, len(marks))
	for _, m := range marks {
		spec, ok := markSpecs[m.Type]
		if !ok || disallowed[m.Type] {
			return nil, newValidationError(CodeUnsupportedMark, nil)
		}
		if seen[m.Type] {
			return nil, newValidationError(CodeInvalidStructure, nil)
		}
		seen[m.Type] = true

		attrs, issue := spec.validateAttrs(m.Attrs, limits)
		if issue != nil {
			return nil, &ValidationError{Issues: []Issue{*issue}}
		}
		out = append(out, Mark{
			Type:  m.Type,
			Attrs: attrs,
		})
	}

	slices.SortFunc(out, func(a, b Mark) int {
		return markSpecs[a.Type].order - markSpecs[b.Type].order
	})

	return out, nil
}

func validateNoAttrs(attrs map[string]any, _ Limits) (map[string]any, *Issue) {
	if len(attrs) > 0 {
		return nil, &Issue{Code: CodeInvalidAttrs}
	}
	return nil, nil
}

func validateHeadingAttrs(attrs map[string]any, _ Limits) (map[string]any, *Issue) {
	if len(attrs) != 1 {
		return nil, &Issue{Code: CodeInvalidAttrs}
	}
	raw, ok := attrs["level"]
	if !ok {
		return nil, &Issue{Code: CodeInvalidAttrs}
	}
	level, ok := parseExactInt(raw)
	if !ok || level < 2 || level > 4 {
		return nil, &Issue{Code: CodeInvalidAttrs}
	}
	return map[string]any{"level": level}, nil
}

func validateOrderedListAttrs(attrs map[string]any, limits Limits) (map[string]any, *Issue) {
	if len(attrs) == 0 {
		return nil, nil
	}
	if len(attrs) != 1 {
		return nil, &Issue{Code: CodeInvalidAttrs}
	}
	raw, ok := attrs["start"]
	if !ok {
		return nil, &Issue{Code: CodeInvalidAttrs}
	}
	start, ok := parseExactInt(raw)
	if !ok || start < 1 || start > limits.MaxOrderedListStart {
		return nil, &Issue{Code: CodeInvalidAttrs}
	}
	if start == 1 {
		return nil, nil
	}
	return map[string]any{"start": start}, nil
}

func validateCodeBlockAttrs(attrs map[string]any, limits Limits) (map[string]any, *Issue) {
	if len(attrs) == 0 {
		return nil, nil
	}
	if len(attrs) != 1 {
		return nil, &Issue{Code: CodeInvalidAttrs}
	}
	raw, ok := attrs["language"]
	if !ok {
		return nil, &Issue{Code: CodeInvalidAttrs}
	}
	lang, ok := raw.(string)
	if !ok {
		return nil, &Issue{Code: CodeInvalidAttrs}
	}
	if lang == "" {
		return nil, nil
	}
	if len(lang) > limits.MaxCodeLanguageLen || !codeLanguageRe.MatchString(lang) {
		return nil, &Issue{Code: CodeInvalidAttrs}
	}
	return map[string]any{"language": lang}, nil
}

func validateTableCellAttrs(attrs map[string]any, limits Limits) (map[string]any, *Issue) {
	if len(attrs) == 0 {
		return nil, nil
	}
	var out map[string]any
	for k, raw := range attrs {
		var maxSpan int
		switch k {
		case "colspan":
			maxSpan = limits.MaxColSpan
		case "rowspan":
			maxSpan = limits.MaxRowSpan
		default:
			return nil, &Issue{Code: CodeInvalidAttrs}
		}
		v, ok := parseExactInt(raw)
		if !ok || v < 1 || v > maxSpan {
			return nil, &Issue{Code: CodeInvalidAttrs}
		}
		if v == 1 {
			continue
		}
		if out == nil {
			out = make(map[string]any, 2)
		}
		out[k] = v
	}
	return out, nil
}

func validateLinkAttrs(attrs map[string]any, limits Limits) (map[string]any, *Issue) {
	if len(attrs) != 1 {
		return nil, &Issue{Code: CodeInvalidAttrs}
	}
	raw, ok := attrs["href"]
	if !ok {
		return nil, &Issue{Code: CodeInvalidAttrs}
	}
	href, ok := raw.(string)
	if !ok {
		return nil, &Issue{Code: CodeInvalidAttrs}
	}
	normalized, issue := validateURLWithMaxLen(href, limits.MaxURLLen)
	if issue != nil {
		return nil, issue
	}
	return map[string]any{"href": normalized}, nil
}

func validateTermHighlightAttrs(attrs map[string]any, _ Limits) (map[string]any, *Issue) {
	if len(attrs) != 1 {
		return nil, &Issue{Code: CodeInvalidAttrs}
	}
	raw, ok := attrs["kind"]
	if !ok {
		return nil, &Issue{Code: CodeInvalidAttrs}
	}
	kind, ok := raw.(string)
	if !ok {
		return nil, &Issue{Code: CodeInvalidAttrs}
	}
	switch TermHighlightKind(kind) {
	case TermHighlightRadical, TermHighlightKanji, TermHighlightVocab, TermHighlightReading:
		return map[string]any{"kind": kind}, nil
	default:
		return nil, &Issue{Code: CodeInvalidAttrs}
	}
}

func validateSingleLineAttrText(raw any, maxRunes int) (string, *Issue) {
	s, ok := raw.(string)
	if !ok {
		return "", &Issue{Code: CodeInvalidAttrs}
	}
	if !utf8.ValidString(s) {
		return "", &Issue{Code: CodeControlCharDisallowed}
	}
	for _, r := range s {
		if isDisallowedControlOrBidi(r, false) {
			return "", &Issue{Code: CodeControlCharDisallowed}
		}
	}
	normalized := strings.TrimSpace(norm.NFC.String(s))
	if normalized == "" || (maxRunes > 0 && utf8.RuneCountInString(normalized) > maxRunes) {
		return "", &Issue{Code: CodeInvalidAttrs}
	}
	return normalized, nil
}

func validateRubyAttrs(attrs map[string]any, limits Limits) (map[string]any, *Issue) {
	if len(attrs) != 2 {
		return nil, &Issue{Code: CodeInvalidAttrs}
	}
	rawBase, okBase := attrs["base"]
	rawRT, okRT := attrs["rt"]
	if !okBase || !okRT {
		return nil, &Issue{Code: CodeInvalidAttrs}
	}
	base, issue := validateSingleLineAttrText(rawBase, limits.MaxRubyBaseRunes)
	if issue != nil {
		return nil, issue
	}
	rt, issue := validateSingleLineAttrText(rawRT, limits.MaxRubyTextRunes)
	if issue != nil {
		return nil, issue
	}
	return map[string]any{"base": base, "rt": rt}, nil
}

func validateCalloutAttrs(attrs map[string]any, limits Limits) (map[string]any, *Issue) {
	if len(attrs) < 1 || len(attrs) > 2 {
		return nil, &Issue{Code: CodeInvalidAttrs}
	}
	rawTone, ok := attrs["tone"]
	if !ok {
		return nil, &Issue{Code: CodeInvalidAttrs}
	}
	tone, ok := rawTone.(string)
	if !ok {
		return nil, &Issue{Code: CodeInvalidAttrs}
	}
	switch CalloutTone(tone) {
	case CalloutToneNote, CalloutToneTip, CalloutToneWarning:
	default:
		return nil, &Issue{Code: CodeInvalidAttrs}
	}

	out := map[string]any{"tone": tone}
	rawTitle, hasTitle := attrs["title"]
	if !hasTitle {
		if len(attrs) != 1 {
			return nil, &Issue{Code: CodeInvalidAttrs}
		}
		return out, nil
	}
	if len(attrs) != 2 {
		return nil, &Issue{Code: CodeInvalidAttrs}
	}
	title, issue := validateSingleLineAttrTextAllowEmpty(rawTitle, limits.MaxCalloutTitleRunes)
	if issue != nil {
		return nil, issue
	}
	if title == "" {
		return out, nil
	}
	out["title"] = title
	return out, nil
}

func validateSingleLineAttrTextAllowEmpty(raw any, maxRunes int) (string, *Issue) {
	s, ok := raw.(string)
	if !ok {
		return "", &Issue{Code: CodeInvalidAttrs}
	}
	if !utf8.ValidString(s) {
		return "", &Issue{Code: CodeControlCharDisallowed}
	}
	for _, r := range s {
		if isDisallowedControlOrBidi(r, false) {
			return "", &Issue{Code: CodeControlCharDisallowed}
		}
	}
	normalized := strings.TrimSpace(norm.NFC.String(s))
	if maxRunes > 0 && utf8.RuneCountInString(normalized) > maxRunes {
		return "", &Issue{Code: CodeInvalidAttrs}
	}
	return normalized, nil
}

func parseExactInt(v any) (int, bool) {
	switch n := v.(type) {
	case json.Number:
		s := n.String()
		if s == "" {
			return 0, false
		}
		for i, r := range s {
			if i == 0 && r == '-' {
				if len(s) == 1 {
					return 0, false
				}
				continue
			}
			if r < '0' || r > '9' {
				return 0, false
			}
		}
		i, err := strconv.Atoi(s)
		if err != nil {
			return 0, false
		}
		return i, true
	case int:
		return n, true
	case int8:
		return int(n), true
	case int16:
		return int(n), true
	case int32:
		return int(n), true
	case int64:
		if n < math.MinInt || n > math.MaxInt {
			return 0, false
		}
		return int(n), true
	case uint:
		if uint64(n) > uint64(math.MaxInt) {
			return 0, false
		}
		return int(n), true
	case uint8:
		return int(n), true
	case uint16:
		return int(n), true
	case uint32:
		return int(n), true
	case uint64:
		if n > uint64(math.MaxInt) {
			return 0, false
		}
		return int(n), true
	case float64:
		if math.IsNaN(n) || math.IsInf(n, 0) || math.Trunc(n) != n {
			return 0, false
		}
		if n < float64(math.MinInt) || n > float64(math.MaxInt) {
			return 0, false
		}
		return int(n), true
	default:
		return 0, false
	}
}

func isDisallowedControlOrBidi(r rune, allowNewlineAndTab bool) bool {
	if r <= 0x001F {
		if allowNewlineAndTab && (r == '\n' || r == '\t') {
			return false
		}
		return true
	}
	if r >= 0x007F && r <= 0x009F {
		return true
	}
	if (r >= 0x202A && r <= 0x202E) || (r >= 0x2066 && r <= 0x2069) || r == 0x061C || r == 0xFEFF {
		return true
	}
	return false
}

func hasMeaningfulLeaf(nodes []Node) bool {
	for i := range nodes {
		if spec, ok := nodeSpecs[nodes[i].Type]; ok && spec.meaningfulLeaf {
			return true
		}
		if hasMeaningfulLeaf(nodes[i].Content) {
			return true
		}
	}
	return false
}
