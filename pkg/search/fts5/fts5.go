// Package fts5 builds and sanitizes SQLite FTS5 MATCH expressions.
//
// All user-supplied text is tokenized, stripped of NUL and control characters,
// and quoted as FTS5 string literals so untrusted input cannot trigger syntax
// errors or inject FTS5 operators (AND, OR, NOT, NEAR, -, :, *, ^, parens, braces).
package fts5

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/vulpeculaconst/momiji/pkg/search"
)

// Expr represents a composable SQLite FTS5 MATCH AST node.
type Expr interface {
	isExpr()
}

type termExpr struct {
	raw    string
	prefix bool
}

func (*termExpr) isExpr() {}

type phraseExpr struct {
	raw string
}

func (*phraseExpr) isExpr() {}

type columnExpr struct {
	cols  []string
	inner Expr
}

func (*columnExpr) isExpr() {}

type boolOp int

const (
	opAnd boolOp = iota
	opOr
)

type boolExpr struct {
	op    boolOp
	exprs []Expr
}

func (*boolExpr) isExpr() {}

// Term constructs a query matching all tokens in raw.
//
// When prefix is true, the single token (or the final token when raw contains
// multiple whitespace-separated tokens) is emitted with a trailing `*` prefix
// operator (`"token"*`, or `"t1" AND "t2"*` for multi-token input).
func Term(raw string, prefix bool) Expr {
	return &termExpr{raw: raw, prefix: prefix}
}

// Prefix constructs a prefix-matching query for raw (`"token"*`, or
// `"t1" AND "t2"*` for multi-token input).
func Prefix(raw string) Expr {
	return Term(raw, true)
}

// Exact constructs an exact-token query for raw (`"token"`, or `"t1" AND "t2"`
// for multi-token input).
func Exact(raw string) Expr {
	return Term(raw, false)
}

// Phrase constructs an ordered adjacent-token FTS5 phrase literal (`"word1 word2"`),
// dropping empty or punctuation-only words.
func Phrase(raw string) Expr {
	return &phraseExpr{raw: raw}
}

// FromTerm converts a parsed search.Term into an FTS5 expression, using Phrase
// for quoted terms and Prefix for unquoted terms.
func FromTerm(t search.Term) Expr {
	if t.Quoted {
		return Phrase(t.Value)
	}
	return Prefix(t.Value)
}

// Column constrains inner to a single validated FTS5 column identifier (`col : ...`).
func Column(col string, inner Expr) Expr {
	return &columnExpr{cols: []string{col}, inner: inner}
}

// Columns constrains inner to one or more validated FTS5 column identifiers
// (`col : ...` for a single valid column, `{col1 col2} : ...` for multiple).
func Columns(cols []string, inner Expr) Expr {
	return &columnExpr{cols: slices.Clone(cols), inner: inner}
}

// ColumnSet is a reusable, immutable set of FTS5 column identifiers for scoping
// queries concisely.
type ColumnSet struct {
	cols []string
}

// Cols constructs a ColumnSet targeting the given FTS5 column identifiers.
func Cols(cols ...string) ColumnSet {
	return ColumnSet{cols: slices.Clone(cols)}
}

// Match constrains inner to this ColumnSet.
func (c ColumnSet) Match(inner Expr) Expr {
	return Columns(c.cols, inner)
}

// Prefix constrains a prefix-matching query for raw to this ColumnSet.
func (c ColumnSet) Prefix(raw string) Expr {
	return c.Match(Prefix(raw))
}

// Exact constrains an exact-token query for raw to this ColumnSet.
func (c ColumnSet) Exact(raw string) Expr {
	return c.Match(Exact(raw))
}

// Phrase constrains an ordered phrase query for raw to this ColumnSet.
func (c ColumnSet) Phrase(raw string) Expr {
	return c.Match(Phrase(raw))
}

// FromTerm constrains FromTerm(t) to this ColumnSet.
func (c ColumnSet) FromTerm(t search.Term) Expr {
	return c.Match(FromTerm(t))
}

// All combines FromTerm(t) in this ColumnSet for every term in terms using AND.
// It returns nil when terms is empty.
func (c ColumnSet) All(terms []search.Term) Expr {
	if len(terms) == 0 {
		return nil
	}
	exprs := make([]Expr, 0, len(terms))
	for _, t := range terms {
		exprs = append(exprs, c.FromTerm(t))
	}
	return And(exprs...)
}

// And combines exprs with logical AND, collapsing empty children and flattening
// nested AND expressions.
func And(exprs ...Expr) Expr {
	return &boolExpr{op: opAnd, exprs: slices.Clone(exprs)}
}

// Or combines exprs with logical OR, collapsing empty children and flattening
// nested OR expressions.
func Or(exprs ...Expr) Expr {
	return &boolExpr{op: opOr, exprs: slices.Clone(exprs)}
}

// Build renders expr into a safe SQLite FTS5 MATCH expression string.
// It returns "" when expr is nil or reduces to empty after sanitization.
func Build(expr Expr) string {
	return buildNode(expr).render()
}

type nodeKind int

const (
	kindEmpty nodeKind = iota
	kindAtom
	kindCol
	kindAnd
	kindOr
)

type builtNode struct {
	kind  nodeKind
	text  string
	parts []builtNode
}

func (n builtNode) render() string {
	switch n.kind {
	case kindEmpty:
		return ""
	case kindAtom, kindCol:
		return n.text
	case kindAnd:
		return renderBool(n.parts, " AND ", kindOr)
	case kindOr:
		return renderBool(n.parts, " OR ", kindAnd)
	default:
		return ""
	}
}

func renderBool(parts []builtNode, sep string, wrapKind nodeKind) string {
	var b strings.Builder
	for i, part := range parts {
		if i > 0 {
			b.WriteString(sep)
		}
		rendered := part.render()
		if part.kind == wrapKind {
			b.WriteByte('(')
			b.WriteString(rendered)
			b.WriteByte(')')
		} else {
			b.WriteString(rendered)
		}
	}
	return b.String()
}

func buildNode(expr Expr) builtNode {
	if expr == nil {
		return builtNode{kind: kindEmpty}
	}

	switch e := expr.(type) {
	case *termExpr:
		return buildTerm(e.raw, e.prefix)
	case *phraseExpr:
		return buildPhrase(e.raw)
	case *columnExpr:
		return buildColumn(e.cols, e.inner)
	case *boolExpr:
		return buildBool(e.op, e.exprs)
	default:
		return builtNode{kind: kindEmpty}
	}
}

func buildTerm(raw string, prefix bool) builtNode {
	tokens := tokenize(raw)
	if len(tokens) == 0 {
		return builtNode{kind: kindEmpty}
	}
	if len(tokens) == 1 {
		lit := quoteLiteral(tokens[0])
		if prefix {
			lit += "*"
		}
		return builtNode{kind: kindAtom, text: lit}
	}

	parts := make([]builtNode, len(tokens))
	for i, tok := range tokens {
		lit := quoteLiteral(tok)
		if prefix && i == len(tokens)-1 {
			lit += "*"
		}
		parts[i] = builtNode{kind: kindAtom, text: lit}
	}
	return builtNode{kind: kindAnd, parts: parts}
}

func buildPhrase(raw string) builtNode {
	tokens := tokenize(raw)
	if len(tokens) == 0 {
		return builtNode{kind: kindEmpty}
	}
	return builtNode{
		kind: kindAtom,
		text: quoteLiteral(strings.Join(tokens, " ")),
	}
}

func buildColumn(rawCols []string, inner Expr) builtNode {
	cols := sanitizeColumns(rawCols)
	if len(cols) == 0 {
		return builtNode{kind: kindEmpty}
	}
	child := buildNode(inner)
	if child.kind == kindEmpty {
		return builtNode{kind: kindEmpty}
	}

	var b strings.Builder
	if len(cols) == 1 {
		b.WriteString(cols[0])
	} else {
		b.WriteByte('{')
		b.WriteString(strings.Join(cols, " "))
		b.WriteByte('}')
	}
	b.WriteString(" : ")

	// FTS5 rejects unparenthesized chained column filters (`a : b : "x"`) and
	// binds `:` tighter than AND/OR, so non-atomic inner nodes must be grouped.
	if child.kind == kindAtom {
		b.WriteString(child.text)
	} else {
		b.WriteByte('(')
		b.WriteString(child.render())
		b.WriteByte(')')
	}

	return builtNode{kind: kindCol, text: b.String()}
}

func buildBool(op boolOp, exprs []Expr) builtNode {
	targetKind := kindAnd
	if op == opOr {
		targetKind = kindOr
	}

	parts := make([]builtNode, 0, len(exprs))
	for _, sub := range exprs {
		child := buildNode(sub)
		switch child.kind {
		case kindEmpty:
			continue
		case targetKind:
			parts = append(parts, child.parts...)
		default:
			parts = append(parts, child)
		}
	}

	switch len(parts) {
	case 0:
		return builtNode{kind: kindEmpty}
	case 1:
		return parts[0]
	default:
		return builtNode{kind: targetKind, parts: parts}
	}
}

// tokenize splits raw on Unicode whitespace, strips NUL and non-space control
// characters, and drops tokens that contain no letters or numbers.
func tokenize(raw string) []string {
	if raw == "" {
		return nil
	}

	clean := strings.ToValidUTF8(raw, "")
	var tokens []string
	var buf strings.Builder
	hasAlnum := false

	flush := func() {
		if hasAlnum && buf.Len() > 0 {
			tokens = append(tokens, buf.String())
		}
		buf.Reset()
		hasAlnum = false
	}

	for _, r := range clean {
		switch {
		case unicode.IsSpace(r):
			flush()
		case unicode.IsControl(r), r == utf8.RuneError:
			continue
		default:
			if unicode.IsLetter(r) || unicode.IsNumber(r) {
				hasAlnum = true
			}
			buf.WriteRune(r)
		}
	}
	flush()

	return tokens
}

func quoteLiteral(token string) string {
	return `"` + strings.ReplaceAll(token, `"`, `""`) + `"`
}

func sanitizeColumns(rawCols []string) []string {
	if len(rawCols) == 0 {
		return nil
	}

	out := make([]string, 0, len(rawCols))
	seen := make(map[string]struct{}, len(rawCols))
	for _, raw := range rawCols {
		col := strings.TrimSpace(raw)
		if !isValidColumn(col) {
			continue
		}
		if _, dup := seen[col]; dup {
			continue
		}
		seen[col] = struct{}{}
		out = append(out, col)
	}
	return out
}

func isValidColumn(col string) bool {
	if col == "" {
		return false
	}
	for i := range len(col) {
		c := col[i]
		isAlphaNum := (c >= 'a' && c <= 'z') ||
			(c >= 'A' && c <= 'Z') ||
			(c >= '0' && c <= '9') ||
			c == '_'
		if !isAlphaNum {
			return false
		}
	}
	switch strings.ToUpper(col) {
	case "AND", "OR", "NOT", "NEAR":
		return false
	default:
		return true
	}
}
