// Package search provides a schema-driven structured query parser with typed
// field handles for Momiji's lexicon search.
package search

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Term represents a free-text or text-field search token.
type Term struct {
	Value  string
	Quoted bool
}

// Range represents an inclusive integer range where nil bounds are open-ended.
type Range struct {
	Min *int
	Max *int
}

// Intersect computes the intersection of r and other.
// It returns false when the resulting minimum exceeds the resulting maximum.
func (r Range) Intersect(other Range) (Range, bool) {
	var minVal *int
	switch {
	case r.Min != nil && other.Min != nil:
		v := max(*r.Min, *other.Min)
		minVal = &v
	case r.Min != nil:
		v := *r.Min
		minVal = &v
	case other.Min != nil:
		v := *other.Min
		minVal = &v
	}

	var maxVal *int
	switch {
	case r.Max != nil && other.Max != nil:
		v := min(*r.Max, *other.Max)
		maxVal = &v
	case r.Max != nil:
		v := *r.Max
		maxVal = &v
	case other.Max != nil:
		v := *other.Max
		maxVal = &v
	}

	if minVal != nil && maxVal != nil && *minVal > *maxVal {
		return Range{}, false
	}
	return Range{Min: minVal, Max: maxVal}, true
}

// Parser parses a raw field value into a typed value T.
type Parser[T any] interface {
	Parse(raw string) (T, error)
}

// ParserFunc adapts an ordinary function into a Parser[T].
type ParserFunc[T any] func(raw string) (T, error)

// Parse implements Parser[T].
func (f ParserFunc[T]) Parse(raw string) (T, error) {
	return f(raw)
}

// FieldError records a typed field value that failed parsing or validation.
type FieldError struct {
	Field string
	Raw   string
	Err   error
}

// Error formats the field error for debugging and logging.
func (e FieldError) Error() string {
	return fmt.Sprintf("field %q value %q: %v", e.Field, e.Raw, e.Err)
}

// Unwrap returns the underlying parse or validation error.
func (e FieldError) Unwrap() error {
	return e.Err
}

// Registration is a field or foreign-field declaration passed to NewSchema.
type Registration interface {
	register(b *schemaBuilder) error
}

// TextOption configures a Text field.
type TextOption interface {
	applyText(cfg *fieldConfig)
}

// IntOption configures an Int field.
type IntOption interface {
	applyInt(cfg *fieldConfig)
}

// RangeOption configures an IntRange field.
type RangeOption interface {
	applyRange(cfg *fieldConfig)
}

// EnumOption configures an Enum field.
type EnumOption interface {
	applyEnum(cfg *fieldConfig)
}

// CustomOption configures a Custom field.
type CustomOption interface {
	applyCustom(cfg *fieldConfig)
}

// AliasesOption configures alternative prefix names for any field type.
type AliasesOption struct {
	names []string
}

func (o AliasesOption) applyText(cfg *fieldConfig) {
	cfg.aliases = append(cfg.aliases, o.names...)
}

func (o AliasesOption) applyInt(cfg *fieldConfig) {
	cfg.aliases = append(cfg.aliases, o.names...)
}

func (o AliasesOption) applyRange(cfg *fieldConfig) {
	cfg.aliases = append(cfg.aliases, o.names...)
}

func (o AliasesOption) applyEnum(cfg *fieldConfig) {
	cfg.aliases = append(cfg.aliases, o.names...)
}

func (o AliasesOption) applyCustom(cfg *fieldConfig) {
	cfg.aliases = append(cfg.aliases, o.names...)
}

// Aliases adds alternative prefix names that resolve to the same field.
func Aliases(names ...string) AliasesOption {
	return AliasesOption{names: slices.Clone(names)}
}

// BoundsOption restricts Int or IntRange values to an inclusive [min, max] interval.
type BoundsOption struct {
	min int
	max int
}

func (o BoundsOption) applyInt(cfg *fieldConfig) {
	if o.min > o.max {
		cfg.setErr(fmt.Errorf("invalid bounds [%d, %d]: min > max", o.min, o.max))
		return
	}
	cfg.hasBounds = true
	cfg.minBound = o.min
	cfg.maxBound = o.max
}

func (o BoundsOption) applyRange(cfg *fieldConfig) {
	if o.min > o.max {
		cfg.setErr(fmt.Errorf("invalid bounds [%d, %d]: min > max", o.min, o.max))
		return
	}
	cfg.hasBounds = true
	cfg.minBound = o.min
	cfg.maxBound = o.max
}

// Bounds restricts Int or IntRange values to the inclusive interval [min, max].
func Bounds(min, max int) BoundsOption {
	return BoundsOption{min: min, max: max}
}

// InSetOption restricts Int values to an explicit set of integers.
type InSetOption struct {
	values []int
}

func (o InSetOption) applyInt(cfg *fieldConfig) {
	if len(o.values) == 0 {
		cfg.setErr(errors.New("InSet requires at least one allowed value"))
		return
	}
	cfg.hasSet = true
	cfg.allowedInts = make(map[int]struct{}, len(o.values))
	for _, v := range o.values {
		cfg.allowedInts[v] = struct{}{}
	}
}

// InSet restricts Int values to an explicit set of allowed integers.
func InSet(values ...int) InSetOption {
	return InSetOption{values: slices.Clone(values)}
}

// ParserOption configures a custom typed Parser[T] on a field.
type ParserOption[T any] struct {
	parser Parser[T]
}

func (o ParserOption[T]) applyText(cfg *fieldConfig) {
	p, ok := any(o.parser).(Parser[Term])
	if !ok || o.parser == nil {
		cfg.setErr(errors.New("WithParser on Text field requires a non-nil Parser[Term]"))
		return
	}
	cfg.textParser = p
}

func (o ParserOption[T]) applyInt(cfg *fieldConfig) {
	p, ok := any(o.parser).(Parser[int])
	if !ok || o.parser == nil {
		cfg.setErr(errors.New("WithParser on Int field requires a non-nil Parser[int]"))
		return
	}
	cfg.intParser = p
}

func (o ParserOption[T]) applyRange(cfg *fieldConfig) {
	p, ok := any(o.parser).(Parser[Range])
	if !ok || o.parser == nil {
		cfg.setErr(errors.New("WithParser on IntRange field requires a non-nil Parser[Range]"))
		return
	}
	cfg.rangeParser = p
}

// WithParser configures a custom typed Parser[T] for a field.
func WithParser[T any](p Parser[T]) ParserOption[T] {
	return ParserOption[T]{parser: p}
}

// WithParserFunc configures a custom parser function for a field.
func WithParserFunc[T any](fn func(string) (T, error)) ParserOption[T] {
	if fn == nil {
		return ParserOption[T]{}
	}
	return ParserOption[T]{parser: ParserFunc[T](fn)}
}

type fieldConfig struct {
	aliases     []string
	hasBounds   bool
	minBound    int
	maxBound    int
	hasSet      bool
	allowedInts map[int]struct{}
	textParser  Parser[Term]
	intParser   Parser[int]
	rangeParser Parser[Range]
	err         error
}

func (c *fieldConfig) setErr(err error) {
	if c.err == nil {
		c.err = err
	}
}

type fieldDef struct {
	name    string
	aliases []string
	parse   func(raw string, quoted bool) (any, error)
}

// Field is a compile-time typed handle for reading parsed values from a Query.
type Field[T any] struct {
	def     *fieldDef
	initErr error
}

// Name returns the canonical field name.
func (f Field[T]) Name() string {
	if f.def == nil {
		return ""
	}
	return f.def.name
}

// All returns all parsed values for this field in query appearance order.
func (f Field[T]) All(q Query) []T {
	if f.def == nil || len(q.values) == 0 {
		return nil
	}
	rawVals := q.values[f.def]
	if len(rawVals) == 0 {
		return nil
	}
	out := make([]T, 0, len(rawVals))
	for _, raw := range rawVals {
		if v, ok := raw.(T); ok {
			out = append(out, v)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// First returns the first parsed value for this field, if present.
func (f Field[T]) First(q Query) (T, bool) {
	if f.def == nil || len(q.values) == 0 {
		var zero T
		return zero, false
	}
	rawVals := q.values[f.def]
	for _, raw := range rawVals {
		if v, ok := raw.(T); ok {
			return v, true
		}
	}
	var zero T
	return zero, false
}

func (f Field[T]) register(b *schemaBuilder) error {
	if f.initErr != nil {
		return f.initErr
	}
	if f.def == nil {
		return errors.New("search: cannot register zero-value Field")
	}
	return b.addField(f.def)
}

// Text declares a free-form text field producing Term values.
func Text(name string, opts ...TextOption) Field[Term] {
	var cfg fieldConfig
	for _, opt := range opts {
		if opt == nil {
			return Field[Term]{initErr: fmt.Errorf("search: field %q: nil option", name)}
		}
		opt.applyText(&cfg)
		if cfg.err != nil {
			return Field[Term]{initErr: fmt.Errorf("search: field %q: %w", name, cfg.err)}
		}
	}
	def := &fieldDef{
		name:    name,
		aliases: cfg.aliases,
		parse: func(raw string, quoted bool) (any, error) {
			if cfg.textParser != nil {
				return cfg.textParser.Parse(raw)
			}
			return Term{Value: raw, Quoted: quoted}, nil
		},
	}
	return Field[Term]{def: def}
}

// Int declares an integer field with optional parser, Bounds, and InSet constraints.
func Int(name string, opts ...IntOption) Field[int] {
	var cfg fieldConfig
	for _, opt := range opts {
		if opt == nil {
			return Field[int]{initErr: fmt.Errorf("search: field %q: nil option", name)}
		}
		opt.applyInt(&cfg)
		if cfg.err != nil {
			return Field[int]{initErr: fmt.Errorf("search: field %q: %w", name, cfg.err)}
		}
	}
	def := &fieldDef{
		name:    name,
		aliases: cfg.aliases,
		parse: func(raw string, _ bool) (any, error) {
			var (
				val int
				err error
			)
			if cfg.intParser != nil {
				val, err = cfg.intParser.Parse(raw)
			} else {
				val, err = strconv.Atoi(strings.TrimSpace(raw))
			}
			if err != nil {
				return nil, err
			}
			if cfg.hasBounds && (val < cfg.minBound || val > cfg.maxBound) {
				return nil, fmt.Errorf("value %d out of bounds [%d, %d]", val, cfg.minBound, cfg.maxBound)
			}
			if cfg.hasSet {
				if _, ok := cfg.allowedInts[val]; !ok {
					return nil, fmt.Errorf("value %d not in allowed set", val)
				}
			}
			return val, nil
		},
	}
	return Field[int]{def: def}
}

// IntRange declares an integer range field supporting `4`, `4..8`, `4..`, `..8`, `>=4`, and `<=8`.
func IntRange(name string, opts ...RangeOption) Field[Range] {
	var cfg fieldConfig
	for _, opt := range opts {
		if opt == nil {
			return Field[Range]{initErr: fmt.Errorf("search: field %q: nil option", name)}
		}
		opt.applyRange(&cfg)
		if cfg.err != nil {
			return Field[Range]{initErr: fmt.Errorf("search: field %q: %w", name, cfg.err)}
		}
	}
	def := &fieldDef{
		name:    name,
		aliases: cfg.aliases,
		parse: func(raw string, _ bool) (any, error) {
			var (
				rng Range
				err error
			)
			if cfg.rangeParser != nil {
				rng, err = cfg.rangeParser.Parse(raw)
			} else {
				rng, err = parseIntRange(raw)
			}
			if err != nil {
				return nil, err
			}
			if rng.Min != nil && rng.Max != nil && *rng.Min > *rng.Max {
				return nil, fmt.Errorf("invalid range %d..%d: min > max", *rng.Min, *rng.Max)
			}
			if cfg.hasBounds {
				if rng.Min != nil && (*rng.Min < cfg.minBound || *rng.Min > cfg.maxBound) {
					return nil, fmt.Errorf("range minimum %d out of bounds [%d, %d]", *rng.Min, cfg.minBound, cfg.maxBound)
				}
				if rng.Max != nil && (*rng.Max < cfg.minBound || *rng.Max > cfg.maxBound) {
					return nil, fmt.Errorf("range maximum %d out of bounds [%d, %d]", *rng.Max, cfg.minBound, cfg.maxBound)
				}
			}
			return rng, nil
		},
	}
	return Field[Range]{def: def}
}

func parseIntRange(raw string) (Range, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return Range{}, errors.New("empty range")
	}
	if rest, ok := strings.CutPrefix(s, ">="); ok {
		v, err := strconv.Atoi(strings.TrimSpace(rest))
		if err != nil {
			return Range{}, fmt.Errorf("invalid >= bound: %w", err)
		}
		return Range{Min: &v}, nil
	}
	if rest, ok := strings.CutPrefix(s, "<="); ok {
		v, err := strconv.Atoi(strings.TrimSpace(rest))
		if err != nil {
			return Range{}, fmt.Errorf("invalid <= bound: %w", err)
		}
		return Range{Max: &v}, nil
	}
	if left, right, ok := strings.Cut(s, ".."); ok {
		left = strings.TrimSpace(left)
		right = strings.TrimSpace(right)
		if left == "" && right == "" {
			return Range{}, errors.New("range '..' requires at least one bound")
		}
		var rng Range
		if left != "" {
			v, err := strconv.Atoi(left)
			if err != nil {
				return Range{}, fmt.Errorf("invalid range start: %w", err)
			}
			rng.Min = &v
		}
		if right != "" {
			v, err := strconv.Atoi(right)
			if err != nil {
				return Range{}, fmt.Errorf("invalid range end: %w", err)
			}
			rng.Max = &v
		}
		if rng.Min != nil && rng.Max != nil && *rng.Min > *rng.Max {
			return Range{}, fmt.Errorf("invalid range %d..%d: min > max", *rng.Min, *rng.Max)
		}
		return rng, nil
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return Range{}, fmt.Errorf("invalid integer: %w", err)
	}
	return Range{Min: &v, Max: &v}, nil
}

// Enum declares a string enum field matched case-insensitively and normalized
// to the canonical spelling from allowed.
func Enum(name string, allowed []string, opts ...EnumOption) Field[string] {
	var cfg fieldConfig
	for _, opt := range opts {
		if opt == nil {
			return Field[string]{initErr: fmt.Errorf("search: field %q: nil option", name)}
		}
		opt.applyEnum(&cfg)
		if cfg.err != nil {
			return Field[string]{initErr: fmt.Errorf("search: field %q: %w", name, cfg.err)}
		}
	}
	if len(allowed) == 0 {
		return Field[string]{initErr: fmt.Errorf("search: field %q: enum requires at least one allowed value", name)}
	}

	canonicalByLower := make(map[string]string, len(allowed))
	for _, val := range allowed {
		if val == "" {
			return Field[string]{initErr: fmt.Errorf("search: field %q: enum value must not be empty", name)}
		}
		lower := strings.ToLower(val)
		if _, dup := canonicalByLower[lower]; dup {
			return Field[string]{initErr: fmt.Errorf("search: field %q: duplicate enum value %q", name, val)}
		}
		canonicalByLower[lower] = val
	}

	def := &fieldDef{
		name:    name,
		aliases: cfg.aliases,
		parse: func(raw string, _ bool) (any, error) {
			canonical, ok := canonicalByLower[strings.ToLower(strings.TrimSpace(raw))]
			if !ok {
				return nil, fmt.Errorf("unknown enum value %q", raw)
			}
			return canonical, nil
		},
	}
	return Field[string]{def: def}
}

// Custom declares a field backed by an arbitrary Parser[T].
func Custom[T any](name string, parser Parser[T], opts ...CustomOption) Field[T] {
	if parser == nil {
		return Field[T]{initErr: fmt.Errorf("search: field %q: parser must not be nil", name)}
	}
	var cfg fieldConfig
	for _, opt := range opts {
		if opt == nil {
			return Field[T]{initErr: fmt.Errorf("search: field %q: nil option", name)}
		}
		opt.applyCustom(&cfg)
		if cfg.err != nil {
			return Field[T]{initErr: fmt.Errorf("search: field %q: %w", name, cfg.err)}
		}
	}
	def := &fieldDef{
		name:    name,
		aliases: cfg.aliases,
		parse: func(raw string, _ bool) (any, error) {
			return parser.Parse(raw)
		},
	}
	return Field[T]{def: def}
}

type foreignRegistration struct {
	names []string
}

func (f foreignRegistration) register(b *schemaBuilder) error {
	if len(f.names) == 0 {
		return errors.New("search: Foreign requires at least one field name")
	}
	for _, name := range f.names {
		if err := b.addForeign(name); err != nil {
			return err
		}
	}
	return nil
}

// Foreign declares prefix names belonging to another entity type so queries
// using them mark Query.HasForeign() instead of degrading to literal text.
func Foreign(names ...string) Registration {
	return foreignRegistration{names: slices.Clone(names)}
}

// Schema defines the supported fields, aliases, and foreign prefixes for parsing.
type Schema struct {
	fields  map[string]*fieldDef
	foreign map[string]struct{}
}

type schemaBuilder struct {
	fields  map[string]*fieldDef
	foreign map[string]struct{}
	seen    map[string]string
}

func (b *schemaBuilder) reserve(name, kind string) (string, error) {
	if !isValidFieldName(name) {
		return "", fmt.Errorf("search: invalid %s name %q", kind, name)
	}
	lower := strings.ToLower(name)
	if existing, dup := b.seen[lower]; dup {
		return "", fmt.Errorf("search: %s name %q collides with %s", kind, name, existing)
	}
	b.seen[lower] = fmt.Sprintf("%s %q", kind, name)
	return lower, nil
}

func (b *schemaBuilder) addField(def *fieldDef) error {
	lowerName, err := b.reserve(def.name, "field")
	if err != nil {
		return err
	}
	b.fields[lowerName] = def

	for _, alias := range def.aliases {
		lowerAlias, err := b.reserve(alias, fmt.Sprintf("alias of %q", def.name))
		if err != nil {
			return err
		}
		b.fields[lowerAlias] = def
	}
	return nil
}

func (b *schemaBuilder) addForeign(name string) error {
	lower, err := b.reserve(name, "foreign field")
	if err != nil {
		return err
	}
	b.foreign[lower] = struct{}{}
	return nil
}

// NewSchema constructs a validated Schema from field and foreign registrations.
func NewSchema(regs ...Registration) (*Schema, error) {
	b := &schemaBuilder{
		fields:  make(map[string]*fieldDef, len(regs)),
		foreign: make(map[string]struct{}),
		seen:    make(map[string]string, len(regs)),
	}
	for _, reg := range regs {
		if reg == nil {
			return nil, errors.New("search: nil registration")
		}
		if err := reg.register(b); err != nil {
			return nil, err
		}
	}
	return &Schema{
		fields:  b.fields,
		foreign: b.foreign,
	}, nil
}

// MustNewSchema calls NewSchema and panics if registration validation fails.
func MustNewSchema(regs ...Registration) *Schema {
	s, err := NewSchema(regs...)
	if err != nil {
		panic(err)
	}
	return s
}

func isValidFieldName(name string) bool {
	if name == "" {
		return false
	}
	for i := range len(name) {
		c := name[i]
		isStart := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
		isRest := isStart || c == '_' || c == '-'
		if i == 0 && !isStart {
			return false
		}
		if !isRest {
			return false
		}
	}
	return true
}

// Query holds the parsed free-text terms, typed field values, foreign-field flag,
// and per-field errors produced by Schema.Parse.
type Query struct {
	freeTerms  []Term
	values     map[*fieldDef][]any
	hasForeign bool
	errors     []FieldError
}

// FreeTerms returns a copy of the free-text terms in query order.
func (q Query) FreeTerms() []Term {
	return slices.Clone(q.freeTerms)
}

// HasForeign reports whether any foreign field prefix was present in the query.
func (q Query) HasForeign() bool {
	return q.hasForeign
}

// HasErrors reports whether any registered field value failed parsing or validation.
func (q Query) HasErrors() bool {
	return len(q.errors) > 0
}

// Errors returns a copy of the field parse/validation errors in query order.
func (q Query) Errors() []FieldError {
	return slices.Clone(q.errors)
}

// IsEmpty reports whether the query contains no free terms, typed field values,
// foreign fields, or errors.
func (q Query) IsEmpty() bool {
	return len(q.freeTerms) == 0 && len(q.values) == 0 && !q.hasForeign && len(q.errors) == 0
}

// Parse tokenizes raw and resolves registered prefixes, aliases, and foreign fields.
func (s *Schema) Parse(raw string) Query {
	tokens := tokenizeQuery(raw)
	if len(tokens) == 0 {
		return Query{}
	}

	var q Query
	for _, tok := range tokens {
		if !tok.hasPrefix {
			if tok.value == "" {
				continue
			}
			q.freeTerms = append(q.freeTerms, Term{
				Value:  tok.value,
				Quoted: tok.quoted,
			})
			continue
		}

		lowerPrefix := strings.ToLower(tok.prefix)
		if s != nil {
			if _, isForeign := s.foreign[lowerPrefix]; isForeign {
				if tok.value == "" && !tok.quoted {
					continue
				}
				q.hasForeign = true
				continue
			}
			if def, ok := s.fields[lowerPrefix]; ok {
				if tok.value == "" && !tok.quoted {
					// Ignore empty trailing prefix such as "on:".
					continue
				}
				val, err := def.parse(tok.value, tok.quoted)
				if err != nil {
					q.errors = append(q.errors, FieldError{
						Field: def.name,
						Raw:   tok.value,
						Err:   err,
					})
					continue
				}
				if q.values == nil {
					q.values = make(map[*fieldDef][]any)
				}
				q.values[def] = append(q.values[def], val)
				continue
			}
		}

		// Unknown prefix degrades gracefully to a literal free-text Term.
		literal := tok.prefix + ":" + tok.value
		q.freeTerms = append(q.freeTerms, Term{
			Value:  literal,
			Quoted: tok.quoted,
		})
	}
	return q
}

type rawToken struct {
	hasPrefix bool
	prefix    string
	value     string
	quoted    bool
}

func tokenizeQuery(raw string) []rawToken {
	var tokens []rawToken
	i := 0
	n := len(raw)

	for i < n {
		for i < n {
			r, size := utf8.DecodeRuneInString(raw[i:])
			if !unicode.IsSpace(r) {
				break
			}
			i += size
		}
		if i >= n {
			break
		}

		tok, next := scanToken(raw, i)
		i = next
		tokens = append(tokens, tok)
	}

	return tokens
}

func scanToken(raw string, start int) (rawToken, int) {
	if raw[start] == '"' {
		val, next := scanQuoted(raw, start+1)
		return rawToken{
			value:  val,
			quoted: true,
		}, next
	}

	i := start
	n := len(raw)
	colonIdx := -1
	for i < n {
		r, size := utf8.DecodeRuneInString(raw[i:])
		if unicode.IsSpace(r) {
			break
		}
		if raw[i] == ':' && colonIdx == -1 {
			colonIdx = i
			if i+1 < n && raw[i+1] == '"' {
				prefix := raw[start:colonIdx]
				val, next := scanQuoted(raw, i+2)
				if prefix == "" {
					return rawToken{
						value:  ":" + val,
						quoted: true,
					}, next
				}
				return rawToken{
					hasPrefix: true,
					prefix:    prefix,
					value:     val,
					quoted:    true,
				}, next
			}
		}
		i += size
	}

	if colonIdx > start {
		return rawToken{
			hasPrefix: true,
			prefix:    raw[start:colonIdx],
			value:     raw[colonIdx+1 : i],
			quoted:    false,
		}, i
	}
	return rawToken{
		value:  raw[start:i],
		quoted: false,
	}, i
}

func scanQuoted(raw string, start int) (string, int) {
	var b strings.Builder
	i := start
	n := len(raw)
	for i < n {
		c := raw[i]
		if c == '"' {
			return b.String(), i + 1
		}
		if c == '\\' && i+1 < n {
			next := raw[i+1]
			if next == '"' || next == '\\' {
				b.WriteByte(next)
				i += 2
				continue
			}
		}
		r, size := utf8.DecodeRuneInString(raw[i:])
		b.WriteRune(r)
		i += size
	}
	// Unclosed quote recovers gracefully by returning content up to EOF.
	return b.String(), n
}
