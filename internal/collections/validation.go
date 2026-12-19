package collections

import (
	"database/sql"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
)

const cursorVersion = "v1"

type normalizedListFilter struct {
	scope            ListScope
	query            sql.NullString
	containsEntryID  string
	excludeSubtreeOf string
	editableOnly     bool
	cursor           string
	limit            int
}

func validateListFilter(f ListFilter) (normalizedListFilter, []ValidationIssue) {
	var out normalizedListFilter
	var issues []ValidationIssue

	scope := f.Scope
	if scope == "" {
		scope = ScopeAccessible
	}
	if !scope.Valid() {
		issues = append(issues, ValidationIssue{Field: "scope", Code: "collection.scope.invalid"})
	}
	out.scope = scope

	if f.Query != "" {
		q, qIssues := validateQueryString(f.Query)
		issues = append(issues, qIssues...)
		if q != "" {
			out.query = sql.NullString{String: q, Valid: true}
		}
	}

	if eid := strings.TrimSpace(f.ContainsEntryID); eid != "" {
		if !publicid.IsValid(eid) {
			issues = append(issues, ValidationIssue{Field: "containsEntryId", Code: "collection.invalid_id"})
		} else {
			out.containsEntryID = eid
		}
	}

	if exID := strings.TrimSpace(f.ExcludeSubtreeOf); exID != "" {
		if !publicid.IsValid(exID) {
			issues = append(issues, ValidationIssue{Field: "excludeSubtreeOf", Code: "collection.invalid_id"})
		} else {
			out.excludeSubtreeOf = exID
		}
	}

	out.editableOnly = f.EditableOnly
	out.cursor = strings.TrimSpace(f.Cursor)

	limit := f.Limit
	if limit == 0 {
		limit = DefaultCollectionsLimit
	}
	if limit < MinLimit || limit > MaxCollectionsLimit {
		issues = append(issues, ValidationIssue{
			Field:  "limit",
			Code:   "pagination.limit_out_of_range",
			Params: map[string]any{"min": MinLimit, "max": MaxCollectionsLimit},
		})
	} else {
		out.limit = limit
	}

	return out, issues
}

type normalizedListItemsFilter struct {
	locale string
	kind   sql.NullString
	query  sql.NullString
	cursor string
	limit  int
}

func validateListItemsFilter(f ListItemsFilter) (normalizedListItemsFilter, []ValidationIssue) {
	var out normalizedListItemsFilter
	var issues []ValidationIssue

	loc, locErr := normalizeLocale(f.Locale)
	if locErr != nil {
		issues = append(issues, ValidationIssue{Field: "locale", Code: "collection.locale.invalid"})
	}
	out.locale = loc

	if f.Kind != nil {
		if !f.Kind.Valid() {
			issues = append(issues, ValidationIssue{Field: "kind", Code: "collection.items.kind_invalid"})
		} else {
			out.kind = sql.NullString{String: string(*f.Kind), Valid: true}
		}
	}

	if f.Query != "" {
		q, qIssues := validateQueryString(f.Query)
		issues = append(issues, qIssues...)
		if q != "" {
			out.query = sql.NullString{String: q, Valid: true}
		}
	}

	out.cursor = strings.TrimSpace(f.Cursor)
	limit := f.Limit
	if limit == 0 {
		limit = DefaultItemsLimit
	}
	if limit < MinLimit || limit > MaxItemsLimit {
		issues = append(issues, ValidationIssue{
			Field:  "limit",
			Code:   "pagination.limit_out_of_range",
			Params: map[string]any{"min": MinLimit, "max": MaxItemsLimit},
		})
	} else {
		out.limit = limit
	}

	return out, issues
}

type normalizedAddItemEntry struct {
	origIndex         int
	entryID           string
	note              string
	includeComponents IncludeComponentsMode
}

type normalizedAddItemsInput struct {
	locale           string
	entries          []normalizedAddItemEntry
	skipEarlierItems bool
}

func validateAddItemsInput(in AddItemsInput, eff EffectiveCollectionSettings) (normalizedAddItemsInput, []ValidationIssue) {
	var out normalizedAddItemsInput
	var issues []ValidationIssue

	loc, locErr := normalizeLocale(in.Locale)
	if locErr != nil {
		issues = append(issues, ValidationIssue{Field: "locale", Code: "collection.locale.invalid"})
	}
	out.locale = loc

	defaultMode := eff.DefaultIncludeComponents
	if !defaultMode.Valid() {
		defaultMode = IncludeComponentsNone
	}
	if in.IncludeComponents != nil && *in.IncludeComponents != "" {
		if !in.IncludeComponents.Valid() {
			issues = append(issues, ValidationIssue{Field: "includeComponents", Code: "collection.items.include_components_invalid"})
		} else {
			defaultMode = *in.IncludeComponents
		}
	}

	if in.SkipEarlierItems != nil {
		out.skipEarlierItems = *in.SkipEarlierItems
	} else {
		out.skipEarlierItems = eff.DefaultSkipEarlierItems
	}

	if len(in.Entries) == 0 {
		issues = append(issues, ValidationIssue{Field: "entries", Code: "collection.items.empty"})
		return out, issues
	}
	if len(in.Entries) > MaxBatchAddEntries {
		issues = append(issues, ValidationIssue{
			Field:  "entries",
			Code:   "collection.items.too_many",
			Params: map[string]any{"max": MaxBatchAddEntries},
		})
		return out, issues
	}

	out.entries = make([]normalizedAddItemEntry, 0, len(in.Entries))
	for i, e := range in.Entries {
		eid := strings.TrimSpace(e.EntryID)
		if !publicid.IsValid(eid) {
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("entries[%d].entryId", i),
				Code:  "collection.item.invalid_entry_id",
			})
		}
		note, nIssues := validateItemNote(fmt.Sprintf("entries[%d].note", i), e.Note)
		issues = append(issues, nIssues...)

		entryMode := defaultMode
		if e.IncludeComponents != nil && *e.IncludeComponents != "" {
			if !e.IncludeComponents.Valid() {
				issues = append(issues, ValidationIssue{
					Field: fmt.Sprintf("entries[%d].includeComponents", i),
					Code:  "collection.items.include_components_invalid",
				})
			} else {
				entryMode = *e.IncludeComponents
			}
		}

		out.entries = append(out.entries, normalizedAddItemEntry{
			origIndex:         i,
			entryID:           eid,
			note:              note,
			includeComponents: entryMode,
		})
	}

	return out, issues
}

func validateTitle(raw string) (string, []ValidationIssue) {
	if !utf8.ValidString(raw) || hasUnsafeTextRunes(raw, false) {
		return "", []ValidationIssue{{Field: "title", Code: "collection.text.invalid"}}
	}
	clean := norm.NFC.String(strings.TrimSpace(raw))
	if clean == "" {
		return "", []ValidationIssue{{Field: "title", Code: "collection.title.required"}}
	}
	if utf8.RuneCountInString(clean) > MaxTitleRunes {
		return "", []ValidationIssue{{
			Field:  "title",
			Code:   "collection.title.too_long",
			Params: map[string]any{"max": MaxTitleRunes},
		}}
	}
	return clean, nil
}

func validateDescription(raw string) (string, []ValidationIssue) {
	return validateMultilineText("description", "collection.description.too_long", MaxDescriptionRunes, raw)
}

func validateItemNote(field, raw string) (string, []ValidationIssue) {
	return validateMultilineText(field, "collection.item.note_too_long", MaxItemNoteRunes, raw)
}

func validateMultilineText(field, tooLongCode string, maxRunes int, raw string) (string, []ValidationIssue) {
	if !utf8.ValidString(raw) {
		return "", []ValidationIssue{{Field: field, Code: "collection.text.invalid"}}
	}
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	if hasUnsafeTextRunes(normalized, true) {
		return "", []ValidationIssue{{Field: field, Code: "collection.text.invalid"}}
	}
	clean := norm.NFC.String(strings.TrimSpace(normalized))
	if utf8.RuneCountInString(clean) > maxRunes {
		return "", []ValidationIssue{{
			Field:  field,
			Code:   tooLongCode,
			Params: map[string]any{"max": maxRunes},
		}}
	}
	return clean, nil
}

func validateQueryString(raw string) (string, []ValidationIssue) {
	if !utf8.ValidString(raw) || hasUnsafeTextRunes(raw, false) {
		return "", []ValidationIssue{{Field: "q", Code: "collection.text.invalid"}}
	}
	clean := norm.NFC.String(strings.TrimSpace(raw))
	if utf8.RuneCountInString(clean) > MaxQueryRunes {
		return "", []ValidationIssue{{
			Field:  "q",
			Code:   "collection.query.too_long",
			Params: map[string]any{"max": MaxQueryRunes},
		}}
	}
	return clean, nil
}

func hasUnsafeTextRunes(s string, allowNewlineTab bool) bool {
	for _, r := range s {
		if allowNewlineTab && (r == '\n' || r == '\t') {
			continue
		}
		if unicode.IsControl(r) || isBidiFormatRune(r) {
			return true
		}
	}
	return false
}

func isBidiFormatRune(r rune) bool {
	return (r >= 0x202A && r <= 0x202E) ||
		(r >= 0x2066 && r <= 0x2069) ||
		r == 0x200E || r == 0x200F || r == 0x061C
}

// --- Cursors & Mapping Helpers ---

func encodeListCursor(scope ListScope, ts int64, publicID string) string {
	payload := fmt.Sprintf("%s|%s|%d|%s", cursorVersion, scope, ts, publicID)
	return base64.RawURLEncoding.EncodeToString([]byte(payload))
}

func decodeListCursor(raw string, expectedScope ListScope) (string, int64, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return "", 0, ErrInvalidCursor
	}
	parts := strings.Split(string(decoded), "|")
	if len(parts) != 4 || parts[0] != cursorVersion || parts[1] != string(expectedScope) {
		return "", 0, ErrInvalidCursor
	}
	ts, parseErr := strconv.ParseInt(parts[2], 10, 64)
	if parseErr != nil || ts < 0 {
		return "", 0, ErrInvalidCursor
	}
	pubID := parts[3]
	if !publicid.IsValid(pubID) {
		return "", 0, ErrInvalidCursor
	}
	return pubID, ts, nil
}

func encodeItemsCursor(sortOrder int64, entryPublicID string) string {
	payload := fmt.Sprintf("%s|items|%d|%s", cursorVersion, sortOrder, entryPublicID)
	return base64.RawURLEncoding.EncodeToString([]byte(payload))
}

func decodeItemsCursor(raw string) (string, int64, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return "", 0, ErrInvalidCursor
	}
	parts := strings.Split(string(decoded), "|")
	if len(parts) != 4 || parts[0] != cursorVersion || parts[1] != "items" {
		return "", 0, ErrInvalidCursor
	}
	pos, parseErr := strconv.ParseInt(parts[2], 10, 64)
	if parseErr != nil || pos < 0 {
		return "", 0, ErrInvalidCursor
	}
	pubID := parts[3]
	if !publicid.IsValid(pubID) {
		return "", 0, ErrInvalidCursor
	}
	return pubID, pos, nil
}

func normalizeLocale(locale string) (string, error) {
	loc := strings.ToLower(strings.TrimSpace(locale))
	if loc == "" {
		return DefaultLocale, nil
	}
	if !entryoverlay.SupportedLocale(loc) {
		return "", &ValidationError{
			Issues: []ValidationIssue{{Field: "locale", Code: "collection.locale.invalid"}},
		}
	}
	return loc, nil
}

func resolvePairName(locale string, de, en sql.NullString, fallback string) string {
	if locale == "de" {
		if de.Valid && de.String != "" {
			return de.String
		}
		if en.Valid && en.String != "" {
			return en.String
		}
		return fallback
	}
	if en.Valid && en.String != "" {
		return en.String
	}
	if de.Valid && de.String != "" {
		return de.String
	}
	return fallback
}

func boolToInt64(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

func nullUnixPtr(ni sql.NullInt64) *time.Time {
	if !ni.Valid {
		return nil
	}
	t := time.Unix(ni.Int64, 0).UTC()
	return &t
}

func nullStringPtr(ns sql.NullString) *string {
	if !ns.Valid {
		return nil
	}
	v := ns.String
	return &v
}

func nullIntPtr(ni sql.NullInt64) *int {
	if !ni.Valid {
		return nil
	}
	v := int(ni.Int64)
	return &v
}

func nullBoolPtr(ni sql.NullInt64) *bool {
	if !ni.Valid {
		return nil
	}
	v := ni.Int64 != 0
	return &v
}
