package collections

import (
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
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
	origIndex            int
	entryID              string
	note                 string
	includeComponents    IncludeComponentsMode
	parentEntryID        string
	parentRole           ParentRole
	insertBeforeEntryID  string
	hasReadingMode       bool
	readingSelectionMode entryoverlay.SelectionMode
	hasReadingRules      bool
	readingRules         []entryoverlay.ReadingKey
}

type normalizedAddItemsInput struct {
	locale              string
	entries             []normalizedAddItemEntry
	skipEarlierItems    bool
	excludeComponentIDs []string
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

		parentID := ""
		if e.ParentEntryID != nil {
			p := strings.TrimSpace(*e.ParentEntryID)
			if p != "" {
				if !publicid.IsValid(p) {
					issues = append(issues, ValidationIssue{
						Field: fmt.Sprintf("entries[%d].parentEntryId", i),
						Code:  "collection.item.invalid_parent_entry_id",
					})
				} else {
					parentID = p
				}
			}
		}

		var parentRole ParentRole
		if e.ParentRole != nil && *e.ParentRole != "" {
			switch {
			case !e.ParentRole.Valid():
				issues = append(issues, ValidationIssue{
					Field: fmt.Sprintf("entries[%d].parentRole", i),
					Code:  "collection.item.parent_role_invalid",
				})
			case parentID == "" && (e.ParentEntryID == nil || strings.TrimSpace(*e.ParentEntryID) == ""):
				issues = append(issues, ValidationIssue{
					Field: fmt.Sprintf("entries[%d].parentRole", i),
					Code:  "collection.item.parent_role_invalid",
				})
			default:
				parentRole = *e.ParentRole
			}
		}

		insertBeforeID := ""
		if e.InsertBeforeEntryID != nil {
			b := strings.TrimSpace(*e.InsertBeforeEntryID)
			if b != "" {
				if !publicid.IsValid(b) {
					issues = append(issues, ValidationIssue{
						Field: fmt.Sprintf("entries[%d].insertBeforeEntryId", i),
						Code:  "collection.item.insert_before_not_in_collection",
					})
				} else {
					insertBeforeID = b
				}
			}
		}

		if parentID != "" && insertBeforeID != "" {
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("entries[%d].insertBeforeEntryId", i),
				Code:  "collection.item.insert_before_conflict",
			})
		}

		hasReadingMode := false
		var readingMode entryoverlay.SelectionMode
		if e.ReadingSelectionMode != nil && *e.ReadingSelectionMode != "" {
			hasReadingMode = true
			if !e.ReadingSelectionMode.Valid() {
				issues = append(issues, ValidationIssue{
					Field: fmt.Sprintf("entries[%d].readingSelectionMode", i),
					Code:  "overlay.reading_selection_mode.invalid",
				})
			} else {
				readingMode = *e.ReadingSelectionMode
			}
		}

		hasReadingRules := e.ReadingRules != nil
		var readingRules []entryoverlay.ReadingKey
		if hasReadingRules {
			readingRules = make([]entryoverlay.ReadingKey, len(e.ReadingRules))
			copy(readingRules, e.ReadingRules)
		}

		out.entries = append(out.entries, normalizedAddItemEntry{
			origIndex:            i,
			entryID:              eid,
			note:                 note.MarshalCanonical(),
			includeComponents:    entryMode,
			parentEntryID:        parentID,
			parentRole:           parentRole,
			insertBeforeEntryID:  insertBeforeID,
			hasReadingMode:       hasReadingMode,
			readingSelectionMode: readingMode,
			hasReadingRules:      hasReadingRules,
			readingRules:         readingRules,
		})
	}

	if len(in.ExcludeComponentIDs) > MaxExcludeComponentIDs {
		issues = append(issues, ValidationIssue{
			Field:  "excludeComponentIds",
			Code:   "collection.items.exclude_components_too_many",
			Params: map[string]any{"max": MaxExcludeComponentIDs},
		})
	} else if len(in.ExcludeComponentIDs) > 0 {
		seenEx := make(map[string]struct{}, len(in.ExcludeComponentIDs))
		out.excludeComponentIDs = make([]string, 0, len(in.ExcludeComponentIDs))
		for i, raw := range in.ExcludeComponentIDs {
			id := strings.TrimSpace(raw)
			if !publicid.IsValid(id) {
				issues = append(issues, ValidationIssue{
					Field: fmt.Sprintf("excludeComponentIds[%d]", i),
					Code:  "collection.item.invalid_entry_id",
				})
				continue
			}
			if _, dup := seenEx[id]; dup {
				continue
			}
			seenEx[id] = struct{}{}
			out.excludeComponentIDs = append(out.excludeComponentIDs, id)
		}
	}

	return out, issues
}

func validatePreviewComponentsInput(in PreviewComponentsInput, eff EffectiveCollectionSettings) (normalizedAddItemsInput, []ValidationIssue) {
	entries := make([]AddItemEntryInput, 0, len(in.Entries))
	for _, e := range in.Entries {
		entries = append(entries, AddItemEntryInput{
			EntryID:           e.EntryID,
			IncludeComponents: e.IncludeComponents,
		})
	}
	return validateAddItemsInput(AddItemsInput{
		Locale:            in.Locale,
		Entries:           entries,
		IncludeComponents: in.IncludeComponents,
		SkipEarlierItems:  in.SkipEarlierItems,
	}, eff)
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

func validateDescription(doc *richtext.Document) (*richtext.Document, []ValidationIssue) {
	return validateRichDoc("description", doc, richtext.LimitsDescription)
}

func validateItemNote(field string, doc *richtext.Document) (*richtext.Document, []ValidationIssue) {
	return validateRichDoc(field, doc, richtext.LimitsNote)
}

func validateRichDoc(field string, doc *richtext.Document, limits richtext.Limits) (*richtext.Document, []ValidationIssue) {
	if doc == nil {
		return nil, nil
	}
	clean, err := richtext.ValidateDoc(doc, limits)
	if err == nil {
		return clean, nil
	}
	if ve, ok := errors.AsType[*richtext.ValidationError](err); ok {
		issues := make([]ValidationIssue, 0, len(ve.Issues))
		for _, iss := range ve.Issues {
			issues = append(issues, ValidationIssue{
				Field:  field,
				Code:   iss.Code,
				Params: iss.Params,
			})
		}
		return nil, issues
	}
	return nil, []ValidationIssue{{Field: field, Code: richtext.CodeInvalidStructure}}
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

type normalizedVocabSuggestionsFilter struct {
	scope              VocabSuggestionScope
	readingRaw         string
	includeUsuallyKana bool
	query              string
	locale             string
	cursor             string
	limit              int
}

func validateVocabSuggestionsFilter(f VocabSuggestionsFilter) (normalizedVocabSuggestionsFilter, []ValidationIssue) {
	var out normalizedVocabSuggestionsFilter
	var issues []ValidationIssue

	scope := f.Scope
	if scope == "" {
		scope = VocabScopeDeck
	}
	if !scope.Valid() {
		issues = append(issues, ValidationIssue{Field: "scope", Code: "collection.vocab_suggestions.scope_invalid"})
	}
	out.scope = scope

	loc, locErr := normalizeLocale(f.Locale)
	if locErr != nil {
		issues = append(issues, ValidationIssue{Field: "locale", Code: "collection.locale.invalid"})
	}
	out.locale = loc

	reading := strings.TrimSpace(norm.NFC.String(f.Reading))
	if reading != "" {
		switch {
		case !utf8.ValidString(reading) || hasUnsafeTextRunes(reading, false) || utf8.RuneCountInString(reading) > MaxVocabSuggestionReadingRune:
			issues = append(issues, ValidationIssue{Field: "reading", Code: "collection.vocab_suggestions.reading_invalid"})
		case strings.Count(reading, ".") > 1 || strings.HasPrefix(reading, ".") || strings.HasSuffix(reading, "."):
			issues = append(issues, ValidationIssue{Field: "reading", Code: "collection.vocab_suggestions.reading_invalid"})
		default:
			out.readingRaw = reading
		}
	}

	if f.Query != "" {
		q, qIssues := validateQueryString(f.Query)
		issues = append(issues, qIssues...)
		out.query = q
	}

	out.includeUsuallyKana = f.IncludeUsuallyKana
	out.cursor = strings.TrimSpace(f.Cursor)

	limit := f.Limit
	if limit == 0 {
		limit = DefaultVocabSuggestionsLimit
	}
	if limit < MinLimit || limit > MaxVocabSuggestionsLimit {
		issues = append(issues, ValidationIssue{
			Field:  "limit",
			Code:   "pagination.limit_out_of_range",
			Params: map[string]any{"min": MinLimit, "max": MaxVocabSuggestionsLimit},
		})
	} else {
		out.limit = limit
	}

	return out, issues
}

func shortQueryHash(q string) string {
	if q == "" {
		return "0"
	}
	sum := sha256.Sum256([]byte(q))
	return hex.EncodeToString(sum[:4])
}

func encodeVocabSuggestionsCursor(
	scope VocabSuggestionScope,
	readingKey string,
	includeKana bool,
	query string,
	isCommon int64,
	freqSortKey int64,
	vocabID int64,
) string {
	kanaFlag := "0"
	if includeKana {
		kanaFlag = "1"
	}
	payload := fmt.Sprintf("%s|vsug|%s|%s|%s|%s|%d|%d|%d",
		cursorVersion, scope, shortQueryHash(readingKey), kanaFlag, shortQueryHash(query), isCommon, freqSortKey, vocabID)
	return base64.RawURLEncoding.EncodeToString([]byte(payload))
}

type vocabSuggestionCursor struct {
	isCommon    int64
	freqSortKey int64
	vocabID     int64
}

func decodeVocabSuggestionsCursor(
	raw string,
	expectedScope VocabSuggestionScope,
	expectedReadingKey string,
	expectedIncludeKana bool,
	expectedQuery string,
) (vocabSuggestionCursor, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return vocabSuggestionCursor{}, ErrInvalidCursor
	}
	parts := strings.Split(string(decoded), "|")
	if len(parts) != 9 || parts[0] != cursorVersion || parts[1] != "vsug" {
		return vocabSuggestionCursor{}, ErrInvalidCursor
	}
	kanaFlag := "0"
	if expectedIncludeKana {
		kanaFlag = "1"
	}
	if parts[2] != string(expectedScope) ||
		parts[3] != shortQueryHash(expectedReadingKey) ||
		parts[4] != kanaFlag ||
		parts[5] != shortQueryHash(expectedQuery) {
		return vocabSuggestionCursor{}, ErrInvalidCursor
	}
	isCommon, err := strconv.ParseInt(parts[6], 10, 64)
	if err != nil || (isCommon != 0 && isCommon != 1) {
		return vocabSuggestionCursor{}, ErrInvalidCursor
	}
	freqKey, err := strconv.ParseInt(parts[7], 10, 64)
	if err != nil || freqKey < 1 {
		return vocabSuggestionCursor{}, ErrInvalidCursor
	}
	vocabID, err := strconv.ParseInt(parts[8], 10, 64)
	if err != nil || vocabID < 1 {
		return vocabSuggestionCursor{}, ErrInvalidCursor
	}
	return vocabSuggestionCursor{
		isCommon:    isCommon,
		freqSortKey: freqKey,
		vocabID:     vocabID,
	}, nil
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

func nullParentRolePtr(ns sql.NullString) *ParentRole {
	if !ns.Valid || ns.String == "" {
		return nil
	}
	r := ParentRole(ns.String)
	return &r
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
