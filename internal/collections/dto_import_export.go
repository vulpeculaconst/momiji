package collections

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
	"github.com/vulpeculaconst/momiji/pkg/richtext/humarichtext"
)

const (
	deckExportFileSuffix    = ".momiji-deck.json"
	deckExportFallbackName  = "deck"
	deckExportMaxUTF8Runes  = 80
	deckExportMaxASCIIBytes = 64
	upperHexDigits          = "0123456789ABCDEF"
)

// DeckExportEntryRefDTO identifies a canonical lexicon entry portably across Momiji instances.
type DeckExportEntryRefDTO struct {
	Kind           string            `json:"kind" enum:"radical,kanji,vocab" doc:"Lexicon entry kind"`
	Slug           string            `json:"slug,omitempty" doc:"Portable radical ASCII slug (radicals only)"`
	Character      string            `json:"character,omitempty" doc:"Unicode character (kanji and character-bearing radicals)"`
	DisplayForm    string            `json:"displayForm,omitempty" doc:"Primary display form (vocab only)"`
	PrimaryReading string            `json:"primaryReading,omitempty" doc:"Primary kana reading (vocab only)"`
	Sources        map[string]string `json:"sources,omitempty" maxProperties:"16" doc:"Optional external dictionary source identifiers keyed by source name"`
}

// DeckExportLocaleOverlayDTO holds non-empty per-locale deck-item overlay customizations in an export.
type DeckExportLocaleOverlayDTO struct {
	MeaningSelectionMode string               `json:"meaningSelectionMode,omitempty" enum:"all_except_hidden,selected_only" doc:"How canonical meanings are selected for this locale (defaults to all_except_hidden)"`
	MeaningRules         []string             `json:"meaningRules,omitempty" nullable:"false" doc:"Normalized lowercase canonical meaning rules for this locale"`
	Synonyms             []string             `json:"synonyms,omitempty" nullable:"false" doc:"Custom deck synonyms for this locale"`
	MeaningMnemonic      *humarichtext.DocDTO `json:"meaningMnemonic,omitempty" doc:"Deck meaning mnemonic for this locale (RichDoc v1)"`
	ReadingMnemonic      *humarichtext.DocDTO `json:"readingMnemonic,omitempty" doc:"Deck reading mnemonic for this locale (RichDoc v1)"`
}

// DeckExportOverlayDTO holds non-empty deck-item overlay customizations in an export.
type DeckExportOverlayDTO struct {
	ReadingSelectionMode string                                `json:"readingSelectionMode,omitempty" enum:"all_except_hidden,selected_only" doc:"How canonical readings are selected (defaults to all_except_hidden)"`
	ReadingRules         []CollectionReadingRuleDTO            `json:"readingRules,omitempty" nullable:"false" doc:"Canonical reading rules (kanji and vocab only)"`
	CustomReadings       []CollectionCustomReadingDTO          `json:"customReadings,omitempty" nullable:"false" doc:"Overlay-added custom readings (kanji and vocab only)"`
	Note                 *humarichtext.DocDTO                  `json:"note,omitempty" doc:"Deck-item study note (RichDoc v1)"`
	Translations         map[string]DeckExportLocaleOverlayDTO `json:"translations,omitempty" doc:"Per-locale meaning, synonym, and mnemonic overlays keyed by locale tag"`
}

// DeckExportAttachedItemDTO represents a depth-1 item attached under a parent kanji in an export.
type DeckExportAttachedItemDTO struct {
	Role    string                `json:"role" enum:"vocab,component" doc:"Relationship role under the parent kanji"`
	Entry   DeckExportEntryRefDTO `json:"entry" doc:"Portable lexicon entry reference"`
	Overlay *DeckExportOverlayDTO `json:"overlay,omitempty" doc:"Non-empty deck-item overlay customizations"`
}

// DeckExportItemDTO represents an ordered top-level item in an exported deck node.
type DeckExportItemDTO struct {
	Entry         DeckExportEntryRefDTO       `json:"entry" doc:"Portable lexicon entry reference"`
	Overlay       *DeckExportOverlayDTO       `json:"overlay,omitempty" doc:"Non-empty deck-item overlay customizations"`
	AttachedItems []DeckExportAttachedItemDTO `json:"attachedItems,omitempty" nullable:"false" doc:"Ordered depth-1 component or vocab items attached under this kanji"`
}

// DeckExportSettingsDTO holds portable deck settings on an exported node.
type DeckExportSettingsDTO struct {
	DefaultIncludeComponents *string  `json:"defaultIncludeComponents,omitempty" enum:"none,direct,recursive" doc:"Default component expansion mode"`
	DefaultSkipEarlierItems  *bool    `json:"defaultSkipEarlierItems,omitempty" doc:"Default skip-earlier-items toggle"`
	EnabledLocales           []string `json:"enabledLocales,omitempty" nullable:"false" doc:"Enabled content locales on the exported root deck"`
	PrimaryLocale            *string  `json:"primaryLocale,omitempty" doc:"Primary content locale on the exported root deck"`
}

// DeckExportNodeDTO represents a deck and its nested sub-decks in a portable export tree.
type DeckExportNodeDTO struct {
	Title       string                 `json:"title" doc:"Deck title"`
	Description *humarichtext.DocDTO   `json:"description,omitempty" doc:"Optional deck description (RichDoc v1)"`
	Settings    *DeckExportSettingsDTO `json:"settings,omitempty" doc:"Deck settings (effective locales on exported root; explicit overrides on descendants)"`
	Items       []DeckExportItemDTO    `json:"items" nullable:"false" doc:"Ordered top-level items in this deck"`
	Children    []DeckExportNodeDTO    `json:"children" nullable:"false" doc:"Ordered child decks"`
}

// DeckExportDTO is the HTTP JSON envelope for GET /api/v1/collections/{collectionId}/export.
type DeckExportDTO struct {
	Format     string            `json:"format" const:"momiji.deck.v1" doc:"Portable deck export format identifier"`
	ExportedAt time.Time         `json:"exportedAt" doc:"Export timestamp in UTC ISO-8601 format"`
	Deck       DeckExportNodeDTO `json:"deck" doc:"Root exported deck tree"`
}

// ExportCollectionInput is the Huma request wrapper for GET /api/v1/collections/{collectionId}/export.
type ExportCollectionInput struct {
	CollectionID string `path:"collectionId" doc:"Opaque collection public ID"`
	IncludeNotes bool   `query:"includeNotes" default:"true" doc:"Include shared deck-item study notes in the export (defaults to true)"`
}

// ExportCollectionOutput is the Huma response for GET /api/v1/collections/{collectionId}/export.
type ExportCollectionOutput struct {
	ContentDisposition string `header:"Content-Disposition" doc:"Suggested attachment filename for downloading the deck export"`
	Body               DeckExportDTO
}

func toDeckExportDTO(e DeckExport) DeckExportDTO {
	return DeckExportDTO{
		Format:     e.Format,
		ExportedAt: e.ExportedAt.UTC(),
		Deck:       toDeckExportNodeDTO(e.Deck),
	}
}

func toDeckExportNodeDTO(n DeckExportNode) DeckExportNodeDTO {
	items := make([]DeckExportItemDTO, 0, len(n.Items))
	for _, it := range n.Items {
		var attached []DeckExportAttachedItemDTO
		if len(it.AttachedItems) > 0 {
			attached = make([]DeckExportAttachedItemDTO, 0, len(it.AttachedItems))
			for _, att := range it.AttachedItems {
				attached = append(attached, DeckExportAttachedItemDTO{
					Role:    string(att.Role),
					Entry:   toDeckExportEntryRefDTO(att.Entry),
					Overlay: toDeckExportOverlayDTO(att.Overlay),
				})
			}
		}
		items = append(items, DeckExportItemDTO{
			Entry:         toDeckExportEntryRefDTO(it.Entry),
			Overlay:       toDeckExportOverlayDTO(it.Overlay),
			AttachedItems: attached,
		})
	}

	children := make([]DeckExportNodeDTO, 0, len(n.Children))
	for _, ch := range n.Children {
		children = append(children, toDeckExportNodeDTO(ch))
	}

	return DeckExportNodeDTO{
		Title:       n.Title,
		Description: humarichtext.FromDocument(n.Description),
		Settings:    toDeckExportSettingsDTO(n.Settings),
		Items:       items,
		Children:    children,
	}
}

func toDeckExportEntryRefDTO(r DeckExportEntryRef) DeckExportEntryRefDTO {
	var sources map[string]string
	if len(r.Sources) > 0 {
		sources = maps.Clone(r.Sources)
	}
	return DeckExportEntryRefDTO{
		Kind:           string(r.Kind),
		Slug:           r.Slug,
		Character:      r.Character,
		DisplayForm:    r.DisplayForm,
		PrimaryReading: r.PrimaryReading,
		Sources:        sources,
	}
}

func toDeckExportSettingsDTO(s *CollectionSettings) *DeckExportSettingsDTO {
	if s == nil {
		return nil
	}
	dto := &DeckExportSettingsDTO{
		DefaultSkipEarlierItems: s.DefaultSkipEarlierItems,
		PrimaryLocale:           s.PrimaryLocale,
	}
	if s.DefaultIncludeComponents != nil {
		v := string(*s.DefaultIncludeComponents)
		dto.DefaultIncludeComponents = &v
	}
	if len(s.EnabledLocales) > 0 {
		locs := make([]string, len(s.EnabledLocales))
		copy(locs, s.EnabledLocales)
		dto.EnabledLocales = locs
	}
	return dto
}

func toDeckExportOverlayDTO(ov *entryoverlay.DeckOverlay) *DeckExportOverlayDTO {
	if ov == nil {
		return nil
	}
	dto := &DeckExportOverlayDTO{
		Note: humarichtext.FromDocument(ov.Note),
	}
	if ov.ReadingSelectionMode != "" && ov.ReadingSelectionMode != entryoverlay.SelectionAllExceptHidden {
		dto.ReadingSelectionMode = string(ov.ReadingSelectionMode)
	}
	if len(ov.ReadingRules) > 0 {
		rules := make([]CollectionReadingRuleDTO, 0, len(ov.ReadingRules))
		for _, rr := range ov.ReadingRules {
			rules = append(rules, CollectionReadingRuleDTO{
				ReadingType: string(rr.ReadingType),
				Reading:     rr.Reading,
				Okurigana:   rr.Okurigana,
			})
		}
		dto.ReadingRules = rules
	}
	if len(ov.CustomReadings) > 0 {
		dto.CustomReadings = toCustomReadingDTOs(ov.CustomReadings)
	}
	if len(ov.Translations) > 0 {
		translations := make(map[string]DeckExportLocaleOverlayDTO, len(ov.Translations))
		for loc, tr := range ov.Translations {
			if tr.IsEmpty() {
				continue
			}
			locDTO := DeckExportLocaleOverlayDTO{
				MeaningMnemonic: humarichtext.FromDocument(tr.MeaningMnemonic),
				ReadingMnemonic: humarichtext.FromDocument(tr.ReadingMnemonic),
			}
			if tr.MeaningSelectionMode != "" && tr.MeaningSelectionMode != entryoverlay.SelectionAllExceptHidden {
				locDTO.MeaningSelectionMode = string(tr.MeaningSelectionMode)
			}
			if len(tr.MeaningRules) > 0 {
				mRules := make([]string, len(tr.MeaningRules))
				copy(mRules, tr.MeaningRules)
				locDTO.MeaningRules = mRules
			}
			if len(tr.Synonyms) > 0 {
				syns := make([]string, len(tr.Synonyms))
				copy(syns, tr.Synonyms)
				locDTO.Synonyms = syns
			}
			translations[loc] = locDTO
		}
		if len(translations) > 0 {
			dto.Translations = translations
		}
	}
	return dto
}

// buildExportContentDisposition returns an attachment Content-Disposition header with a
// sanitized ASCII fallback filename and an RFC 5987 UTF-8 filename*, stripping control
// characters, quotes, and path separators.
func buildExportContentDisposition(title string) string {
	asciiBase := sanitizeExportFilenameASCII(title)
	utf8Base := sanitizeExportFilenameUTF8(title)
	return fmt.Sprintf(
		"attachment; filename=\"%s%s\"; filename*=UTF-8''%s",
		asciiBase,
		deckExportFileSuffix,
		encodeRFC5987ValueChars(utf8Base+deckExportFileSuffix),
	)
}

func sanitizeExportFilenameASCII(title string) string {
	var b strings.Builder
	prevDash := false
	for _, r := range title {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			if b.Len() >= deckExportMaxASCIIBytes {
				break
			}
			b.WriteRune(r)
			prevDash = false
			continue
		}
		if b.Len() > 0 && !prevDash && b.Len() < deckExportMaxASCIIBytes {
			b.WriteByte('-')
			prevDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return deckExportFallbackName
	}
	return out
}

func sanitizeExportFilenameUTF8(title string) string {
	var b strings.Builder
	runeCount := 0
	prevSpace := false
	for _, r := range title {
		if unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp) || isUnsafeFilenameRune(r) {
			if b.Len() > 0 && !prevSpace && runeCount < deckExportMaxUTF8Runes {
				b.WriteByte(' ')
				runeCount++
				prevSpace = true
			}
			continue
		}
		if unicode.IsSpace(r) {
			if b.Len() > 0 && !prevSpace && runeCount < deckExportMaxUTF8Runes {
				b.WriteByte(' ')
				runeCount++
				prevSpace = true
			}
			continue
		}
		if runeCount >= deckExportMaxUTF8Runes {
			break
		}
		b.WriteRune(r)
		runeCount++
		prevSpace = false
	}
	out := strings.Trim(b.String(), " .")
	if out == "" {
		return deckExportFallbackName
	}
	return out
}

func isUnsafeFilenameRune(r rune) bool {
	switch r {
	case '"', '\'', '\\', '/', ':', '*', '?', '<', '>', '|', ';':
		return true
	default:
		return false
	}
}

func encodeRFC5987ValueChars(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if isRFC5987AttrChar(c) {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(upperHexDigits[c>>4])
		b.WriteByte(upperHexDigits[c&0x0F])
	}
	return b.String()
}

func isRFC5987AttrChar(c byte) bool {
	if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') {
		return true
	}
	switch c {
	case '!', '#', '$', '&', '+', '-', '.', '^', '_', '`', '|', '~':
		return true
	default:
		return false
	}
}

// --- Direct Import DTOs ---

// DeckImportEntryRefBody identifies a portable lexicon entry reference inside an import payload.
type DeckImportEntryRefBody struct {
	Kind           string            `json:"kind" minLength:"1" maxLength:"32" doc:"Lexicon entry kind (radical, kanji, or vocab)"`
	Slug           string            `json:"slug,omitempty" maxLength:"128" doc:"Portable radical ASCII slug (radicals only)"`
	Character      string            `json:"character,omitempty" maxLength:"16" doc:"Unicode character (kanji and character-bearing radicals)"`
	DisplayForm    string            `json:"displayForm,omitempty" maxLength:"128" doc:"Primary display form (vocab only)"`
	PrimaryReading string            `json:"primaryReading,omitempty" maxLength:"128" doc:"Primary kana reading (vocab only)"`
	Sources        map[string]string `json:"sources,omitempty" maxProperties:"16" doc:"Optional external dictionary source identifiers keyed by source name"`
}

// DeckImportLocaleOverlayBody holds per-locale overlay customizations inside an import payload.
type DeckImportLocaleOverlayBody struct {
	MeaningSelectionMode string                     `json:"meaningSelectionMode,omitempty" enum:"all_except_hidden,selected_only" doc:"How canonical meanings are selected for this locale (defaults to all_except_hidden)"`
	MeaningRules         []string                   `json:"meaningRules,omitempty" nullable:"false" maxItems:"200" doc:"Normalized lowercase canonical meaning rules for this locale (max 200)"`
	Synonyms             []string                   `json:"synonyms,omitempty" nullable:"false" maxItems:"20" doc:"Custom deck synonyms for this locale (max 20)"`
	MeaningMnemonic      humarichtext.OptionalInput `json:"meaningMnemonic,omitzero" doc:"Deck meaning mnemonic for this locale (RichDoc v1, plain string, or null; max 4000 visible characters)"`
	ReadingMnemonic      humarichtext.OptionalInput `json:"readingMnemonic,omitzero" doc:"Deck reading mnemonic for this locale (RichDoc v1, plain string, or null; max 4000 visible characters)"`
}

// DeckImportOverlayBody holds item-level overlay customizations inside an import payload.
type DeckImportOverlayBody struct {
	ReadingSelectionMode string                                 `json:"readingSelectionMode,omitempty" enum:"all_except_hidden,selected_only" doc:"How canonical readings are selected (defaults to all_except_hidden)"`
	ReadingRules         []CollectionReadingRuleDTO             `json:"readingRules,omitempty" nullable:"false" maxItems:"50" doc:"Canonical reading rules (kanji and vocab only, max 50)"`
	CustomReadings       []CollectionCustomReadingDTO           `json:"customReadings,omitempty" nullable:"false" maxItems:"20" doc:"Overlay-added custom readings (kanji and vocab only, max 20)"`
	Note                 humarichtext.OptionalInput             `json:"note,omitzero" doc:"Deck-item study note (RichDoc v1, plain string, or null; max 8000 visible characters)"`
	Translations         map[string]DeckImportLocaleOverlayBody `json:"translations,omitempty" maxProperties:"32" doc:"Per-locale meaning, synonym, and mnemonic overlays keyed by locale tag"`
}

// DeckImportAttachedItemBody represents a depth-1 attached item under a kanji inside an import payload.
type DeckImportAttachedItemBody struct {
	Role    string                 `json:"role,omitempty" enum:"vocab,component" doc:"Relationship role under the parent kanji (auto-inferred when omitted)"`
	Entry   DeckImportEntryRefBody `json:"entry" doc:"Portable lexicon entry reference"`
	Overlay *DeckImportOverlayBody `json:"overlay,omitempty" doc:"Optional deck-item overlay customizations"`
}

// DeckImportItemBody represents an ordered top-level item inside an imported deck node.
type DeckImportItemBody struct {
	Entry         DeckImportEntryRefBody       `json:"entry" doc:"Portable lexicon entry reference"`
	Overlay       *DeckImportOverlayBody       `json:"overlay,omitempty" doc:"Optional deck-item overlay customizations"`
	AttachedItems []DeckImportAttachedItemBody `json:"attachedItems,omitempty" nullable:"false" maxItems:"2500" doc:"Ordered depth-1 component or vocab items attached under this kanji"`
}

// DeckImportSettingsBody carries optional deck settings inside an import payload.
type DeckImportSettingsBody struct {
	DefaultIncludeComponents *string  `json:"defaultIncludeComponents,omitempty" enum:"none,direct,recursive" doc:"Default component expansion mode"`
	DefaultSkipEarlierItems  *bool    `json:"defaultSkipEarlierItems,omitempty" doc:"Default skip-earlier-items toggle"`
	EnabledLocales           []string `json:"enabledLocales,omitempty" nullable:"false" maxItems:"32" doc:"Enabled content locales (root imports only)"`
	PrimaryLocale            *string  `json:"primaryLocale,omitempty" maxLength:"16" doc:"Primary content locale (root imports only)"`
}

// DeckImportNodeBody represents a deck and its nested sub-decks inside an import payload.
type DeckImportNodeBody struct {
	Title       string                     `json:"title" maxLength:"120" doc:"Deck title (1-120 characters)"`
	Description humarichtext.OptionalInput `json:"description,omitzero" doc:"Optional deck description (RichDoc v1, plain string, or null; max 2000 visible characters)"`
	Settings    *DeckImportSettingsBody    `json:"settings,omitempty" doc:"Optional deck settings"`
	Items       []DeckImportItemBody       `json:"items,omitempty" nullable:"false" maxItems:"2500" doc:"Ordered top-level items in this deck"`
	Children    []DeckImportNodeBody       `json:"children,omitempty" nullable:"false" maxItems:"100" doc:"Ordered child decks"`
}

// DeckImportPayloadBody wraps a portable momiji.deck.v1 export envelope for import.
type DeckImportPayloadBody struct {
	Format     string             `json:"format" minLength:"1" maxLength:"64" doc:"Portable deck export format identifier (momiji.deck.v1)"`
	ExportedAt *time.Time         `json:"exportedAt,omitempty" doc:"Optional original export timestamp"`
	Deck       DeckImportNodeBody `json:"deck" doc:"Root deck tree to import"`
}

// ImportCollectionBody is the JSON request body for POST /api/v1/collections/import.
type ImportCollectionBody struct {
	ParentID              *string               `json:"parentId,omitempty" maxLength:"32" doc:"Optional parent collection public ID to import as a child sub-deck"`
	Visibility            string                `json:"visibility,omitempty" enum:"private,published" doc:"Visibility for root imports (defaults to private; publishing requires curator/admin)"`
	TitleOverride         *string               `json:"titleOverride,omitempty" maxLength:"120" doc:"Optional replacement title for the imported root deck"`
	IncludeNotes          *bool                 `json:"includeNotes,omitempty" doc:"Include deck-item study notes from the import (defaults to true)"`
	UnresolvedEntryPolicy string                `json:"unresolvedEntryPolicy,omitempty" default:"skip" enum:"skip,fail" doc:"How to handle entries that cannot be resolved in the local lexicon (skip or fail)"`
	Payload               DeckImportPayloadBody `json:"payload" doc:"Portable momiji.deck.v1 deck payload"`
}

// ImportCollectionInput is the Huma request wrapper for POST /api/v1/collections/import.
type ImportCollectionInput struct {
	Body ImportCollectionBody
}

// DeckImportUnresolvedItemDTO reports an entry reference that could not be matched during import.
type DeckImportUnresolvedItemDTO struct {
	DeckPath string `json:"deckPath" doc:"Slash-delimited deck path within the imported tree"`
	Kind     string `json:"kind" doc:"Requested entry kind"`
	Key      string `json:"key" doc:"Lookup key for the unresolved entry"`
	Label    string `json:"label" doc:"Human-readable label for the unresolved entry"`
	Reason   string `json:"reason" enum:"not_found,ambiguous,unsupported_kind" doc:"Reason the entry could not be resolved"`
}

// DeckImportWarningDTO reports a non-fatal adjustment applied during deck import.
type DeckImportWarningDTO struct {
	Code     string `json:"code" enum:"detached_children_promoted,overlay_locale_dropped,overlay_rule_pruned" doc:"Machine-readable warning code"`
	DeckPath string `json:"deckPath" doc:"Slash-delimited deck path within the imported tree"`
	Detail   string `json:"detail" doc:"Context detail (entry label or locale tag)"`
}

// DeckImportResultDTO summarizes the outcome of POST /api/v1/collections/import.
type DeckImportResultDTO struct {
	Collection            CollectionDetailDTO           `json:"collection" doc:"Created root or child collection detail"`
	DeckCount             int                           `json:"deckCount" doc:"Total number of decks created across the imported subtree"`
	ImportedItemCount     int                           `json:"importedItemCount" doc:"Total number of items created across the imported subtree"`
	SkippedDuplicateCount int                           `json:"skippedDuplicateCount" doc:"Number of duplicate entry references skipped within the same deck"`
	UnresolvedItems       []DeckImportUnresolvedItemDTO `json:"unresolvedItems" nullable:"false" doc:"Entry references skipped because they could not be resolved"`
	Warnings              []DeckImportWarningDTO        `json:"warnings" nullable:"false" doc:"Non-fatal normalization warnings emitted during import"`
}

// ImportCollectionOutput is the Huma 201 Created response for POST /api/v1/collections/import.
type ImportCollectionOutput struct {
	Location string `header:"Location" doc:"Canonical URI of the imported collection"`
	Body     DeckImportResultDTO
}

func toDomainImportInput(b ImportCollectionBody) (DeckImportInput, error) {
	includeNotes := true
	if b.IncludeNotes != nil {
		includeNotes = *b.IncludeNotes
	}

	var (
		issues     []ValidationIssue
		totalNodes int
		totalItems int
	)

	// Cheap early envelope checks before walking nodes or parsing any RichDoc ASTs.
	if b.Payload.Format != DeckExportFormatV1 {
		appendCappedIssues(&issues, ValidationIssue{
			Field: "payload.format",
			Code:  "collection.import.unsupported_format",
		})
	}
	policy := UnresolvedEntryPolicy(b.UnresolvedEntryPolicy)
	if policy != "" && !policy.Valid() {
		appendCappedIssues(&issues, ValidationIssue{
			Field: "unresolvedEntryPolicy",
			Code:  "collection.import.invalid_policy",
		})
	}
	if b.ParentID != nil {
		if !publicid.IsValid(strings.TrimSpace(*b.ParentID)) {
			appendCappedIssues(&issues, ValidationIssue{
				Field: "parentId",
				Code:  "collection.invalid_id",
			})
		}
		if b.Visibility != "" {
			appendCappedIssues(&issues, ValidationIssue{
				Field: "visibility",
				Code:  "collection.visibility.root_only",
			})
		}
	} else if b.Visibility != "" && !authz.CollectionVisibility(b.Visibility).Valid() {
		appendCappedIssues(&issues, ValidationIssue{
			Field: "visibility",
			Code:  "collection.visibility.invalid",
		})
	}
	if len(issues) > 0 {
		return DeckImportInput{}, &ValidationError{Issues: issues}
	}

	convertOverlay := func(ov *DeckImportOverlayBody, fieldPrefix string) *entryoverlay.DeckOverlay {
		if ov == nil {
			return nil
		}
		noteDoc, noteIssues := parseOptionalRichDoc(fieldPrefix+".note", ov.Note, richtext.LimitsNote)
		appendCappedIssues(&issues, noteIssues...)

		readingRules := make([]entryoverlay.ReadingKey, 0, len(ov.ReadingRules))
		for _, rr := range ov.ReadingRules {
			readingRules = append(readingRules, entryoverlay.ReadingKey{
				ReadingType: entryoverlay.ReadingType(rr.ReadingType),
				Reading:     rr.Reading,
				Okurigana:   rr.Okurigana,
			})
		}
		customReadings := make([]entryoverlay.CustomReading, 0, len(ov.CustomReadings))
		for _, cr := range ov.CustomReadings {
			customReadings = append(customReadings, entryoverlay.CustomReading{
				ReadingType: entryoverlay.ReadingType(cr.ReadingType),
				Reading:     cr.Reading,
				Okurigana:   cr.Okurigana,
				IsPrimary:   cr.IsPrimary,
				SortOrder:   cr.SortOrder,
			})
		}

		var translations map[string]entryoverlay.DeckLocaleOverlay
		if len(ov.Translations) > 0 {
			translations = make(map[string]entryoverlay.DeckLocaleOverlay, len(ov.Translations))
			locs := make([]string, 0, len(ov.Translations))
			for loc := range ov.Translations {
				locs = append(locs, loc)
			}
			slices.Sort(locs)
			for _, loc := range locs {
				tr := ov.Translations[loc]
				cleanLoc := strings.TrimSpace(loc)
				if !utf8.ValidString(loc) || hasUnsafeTextRunes(loc) || cleanLoc == "" || len(loc) > maxImportLocaleKeyBytes {
					appendCappedIssues(&issues, ValidationIssue{
						Field: fieldPrefix + ".translations",
						Code:  "collection.text.invalid",
					})
					continue
				}
				if !entryoverlay.SupportedLocale(strings.ToLower(cleanLoc)) {
					// Skip RichDoc AST parsing on unsupported locales; retain a marker when
					// non-empty input was supplied so planImport emits overlay_locale_dropped.
					hasAny := (tr.MeaningSelectionMode != "" && tr.MeaningSelectionMode != string(entryoverlay.SelectionAllExceptHidden)) ||
						len(tr.MeaningRules) > 0 ||
						len(tr.Synonyms) > 0 ||
						(tr.MeaningMnemonic.Set && !tr.MeaningMnemonic.Null) ||
						(tr.ReadingMnemonic.Set && !tr.ReadingMnemonic.Null)
					if hasAny {
						translations[loc] = entryoverlay.DeckLocaleOverlay{}
					}
					continue
				}
				trPrefix := fieldPrefix + ".translations." + loc
				mm, mmIssues := parseOptionalRichDoc(trPrefix+".meaningMnemonic", tr.MeaningMnemonic, richtext.LimitsMnemonic)
				appendCappedIssues(&issues, mmIssues...)
				rm, rmIssues := parseOptionalRichDoc(trPrefix+".readingMnemonic", tr.ReadingMnemonic, richtext.LimitsMnemonic)
				appendCappedIssues(&issues, rmIssues...)
				translations[loc] = entryoverlay.DeckLocaleOverlay{
					MeaningSelectionMode: entryoverlay.SelectionMode(tr.MeaningSelectionMode),
					MeaningRules:         tr.MeaningRules,
					Synonyms:             tr.Synonyms,
					MeaningMnemonic:      mm,
					ReadingMnemonic:      rm,
				}
			}
		}

		return &entryoverlay.DeckOverlay{
			ReadingSelectionMode: entryoverlay.SelectionMode(ov.ReadingSelectionMode),
			ReadingRules:         readingRules,
			CustomReadings:       customReadings,
			Note:                 noteDoc,
			Translations:         translations,
		}
	}

	convertEntryRef := func(r DeckImportEntryRefBody) DeckExportEntryRef {
		var sources map[string]string
		if len(r.Sources) > 0 {
			sources = maps.Clone(r.Sources)
		}
		return DeckExportEntryRef{
			Kind:           EntryKind(r.Kind),
			Slug:           r.Slug,
			Character:      r.Character,
			DisplayForm:    r.DisplayForm,
			PrimaryReading: r.PrimaryReading,
			Sources:        sources,
		}
	}

	convertSettings := func(s *DeckImportSettingsBody) *CollectionSettings {
		if s == nil {
			return nil
		}
		out := &CollectionSettings{
			DefaultSkipEarlierItems: s.DefaultSkipEarlierItems,
			PrimaryLocale:           s.PrimaryLocale,
		}
		if s.DefaultIncludeComponents != nil {
			m := IncludeComponentsMode(*s.DefaultIncludeComponents)
			out.DefaultIncludeComponents = &m
		}
		if s.EnabledLocales != nil {
			out.EnabledLocales = slices.Clone(s.EnabledLocales)
		}
		return out
	}

	var convertNode func(n DeckImportNodeBody, depth int, fieldPrefix string) (DeckExportNode, error)
	convertNode = func(n DeckImportNodeBody, depth int, fieldPrefix string) (DeckExportNode, error) {
		totalNodes++
		if totalNodes > MaxImportCollections {
			return DeckExportNode{}, ErrImportLimitExceeded
		}
		if depth > MaxCollectionDepth {
			return DeckExportNode{}, ErrMaxDepthExceeded
		}
		if len(n.Children) > MaxChildrenPerCollection {
			return DeckExportNode{}, ErrChildrenLimitReached
		}

		nodeItemCount := len(n.Items)
		for _, it := range n.Items {
			nodeItemCount += len(it.AttachedItems)
		}
		if nodeItemCount > MaxCollectionItems {
			return DeckExportNode{}, ErrItemsLimitReached
		}
		totalItems += nodeItemCount
		if totalItems > MaxImportTotalItems {
			return DeckExportNode{}, ErrImportLimitExceeded
		}

		descDoc, descIssues := parseOptionalRichDoc(fieldPrefix+".description", n.Description, richtext.LimitsDescription)
		appendCappedIssues(&issues, descIssues...)

		items := make([]DeckExportItem, 0, len(n.Items))
		for i, it := range n.Items {
			itemPrefix := fmt.Sprintf("%s.items[%d]", fieldPrefix, i)
			attached := make([]DeckExportAttachedItem, 0, len(it.AttachedItems))
			for j, att := range it.AttachedItems {
				attPrefix := fmt.Sprintf("%s.attachedItems[%d]", itemPrefix, j)
				attached = append(attached, DeckExportAttachedItem{
					Role:    ParentRole(att.Role),
					Entry:   convertEntryRef(att.Entry),
					Overlay: convertOverlay(att.Overlay, attPrefix+".overlay"),
				})
			}
			items = append(items, DeckExportItem{
				Entry:         convertEntryRef(it.Entry),
				Overlay:       convertOverlay(it.Overlay, itemPrefix+".overlay"),
				AttachedItems: attached,
			})
		}

		children := make([]DeckExportNode, 0, len(n.Children))
		for i, ch := range n.Children {
			childPrefix := fmt.Sprintf("%s.children[%d]", fieldPrefix, i)
			cNode, err := convertNode(ch, depth+1, childPrefix)
			if err != nil {
				return DeckExportNode{}, err
			}
			children = append(children, cNode)
		}

		return DeckExportNode{
			Title:       n.Title,
			Description: descDoc,
			Settings:    convertSettings(n.Settings),
			Items:       items,
			Children:    children,
		}, nil
	}

	rootNode, err := convertNode(b.Payload.Deck, 0, "payload.deck")
	if err != nil {
		return DeckImportInput{}, err
	}
	if len(issues) > 0 {
		return DeckImportInput{}, &ValidationError{Issues: issues}
	}

	var exportedAt time.Time
	if b.Payload.ExportedAt != nil {
		exportedAt = b.Payload.ExportedAt.UTC()
	}

	return DeckImportInput{
		ParentID:              b.ParentID,
		Visibility:            authz.CollectionVisibility(b.Visibility),
		TitleOverride:         b.TitleOverride,
		IncludeNotes:          includeNotes,
		UnresolvedEntryPolicy: UnresolvedEntryPolicy(b.UnresolvedEntryPolicy),
		Payload: DeckExport{
			Format:     b.Payload.Format,
			ExportedAt: exportedAt,
			Deck:       rootNode,
		},
	}, nil
}

func toDeckImportResultDTO(r DeckImportResult) DeckImportResultDTO {
	unresolved := make([]DeckImportUnresolvedItemDTO, 0, len(r.UnresolvedItems))
	for _, u := range r.UnresolvedItems {
		unresolved = append(unresolved, DeckImportUnresolvedItemDTO{
			DeckPath: u.DeckPath,
			Kind:     string(u.Kind),
			Key:      u.Key,
			Label:    u.Label,
			Reason:   string(u.Reason),
		})
	}
	warnings := make([]DeckImportWarningDTO, 0, len(r.Warnings))
	for _, w := range r.Warnings {
		warnings = append(warnings, DeckImportWarningDTO{
			Code:     string(w.Code),
			DeckPath: w.DeckPath,
			Detail:   w.Detail,
		})
	}
	return DeckImportResultDTO{
		Collection:            toCollectionDetailDTO(r.Collection),
		DeckCount:             r.DeckCount,
		ImportedItemCount:     r.ImportedItemCount,
		SkippedDuplicateCount: r.SkippedDuplicateCount,
		UnresolvedItems:       unresolved,
		Warnings:              warnings,
	}
}
