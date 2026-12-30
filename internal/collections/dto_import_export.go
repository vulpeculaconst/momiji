package collections

import (
	"fmt"
	"maps"
	"strings"
	"time"
	"unicode"

	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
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
		if unicode.IsControl(r) || isUnsafeFilenameRune(r) {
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
