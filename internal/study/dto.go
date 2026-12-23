package study

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/vulpeculaconst/momiji/internal/server"
	"github.com/vulpeculaconst/momiji/pkg/richtext/humarichtext"
)

// =============================================================================
// Discriminated Union: StudySourceInput
// =============================================================================

// CollectionStudySourceDTO selects a collection (and optional descendant subtree) as a study source.
type CollectionStudySourceDTO struct {
	Kind                  string `json:"kind" const:"collection" doc:"Source discriminator."`
	CollectionID          string `json:"collectionId" minLength:"8" maxLength:"32" doc:"Opaque collection public ID."`
	IncludeSubcollections bool   `json:"includeSubcollections,omitempty" doc:"Include descendant collections in DFS pre-order."`
}

// StudySourceInput is a discriminated union (oneOf + discriminator.mapping) of supported study sources.
type StudySourceInput struct {
	Kind       string
	Collection *CollectionStudySourceDTO
	isNull     bool
}

// Schema exposes an OpenAPI 3.1 discriminated oneOf schema using full $ref mappings
// so openapi-typescript emits a clean TypeScript discriminated union.
func (StudySourceInput) Schema(r huma.Registry) *huma.Schema {
	colRef := r.Schema(reflect.TypeFor[CollectionStudySourceDTO](), true, "")
	return &huma.Schema{
		OneOf: []*huma.Schema{colRef},
		Discriminator: &huma.Discriminator{
			PropertyName: "kind",
			Mapping: map[string]string{
				string(SourceCollection): colRef.Ref,
			},
		},
	}
}

// UnmarshalJSON peeks the discriminator property and decodes into the matching variant.
// Explicitly records null/missing/unknown discriminators so domain validation catches Huma's
// silent null-discriminator skip.
func (s *StudySourceInput) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		*s = StudySourceInput{isNull: true}
		return nil
	}
	var peek struct {
		Kind *string `json:"kind"`
	}
	if err := json.Unmarshal(trimmed, &peek); err != nil {
		return err
	}
	if peek.Kind == nil {
		*s = StudySourceInput{}
		return nil
	}
	switch SourceKind(*peek.Kind) {
	case SourceCollection:
		var col CollectionStudySourceDTO
		if err := json.Unmarshal(trimmed, &col); err != nil {
			return err
		}
		*s = StudySourceInput{Kind: *peek.Kind, Collection: &col}
		return nil
	default:
		*s = StudySourceInput{Kind: *peek.Kind}
		return nil
	}
}

// MarshalJSON encodes the active source variant.
func (s StudySourceInput) MarshalJSON() ([]byte, error) {
	if s.Collection != nil {
		return json.Marshal(s.Collection)
	}
	if s.isNull {
		return []byte("null"), nil
	}
	return json.Marshal(struct {
		Kind string `json:"kind"`
	}{Kind: s.Kind})
}

// =============================================================================
// Discriminated Union: StudySourceSummaryDTO
// =============================================================================

// CollectionStudySourceSummaryDTO describes the collection source snapshot on a study session.
type CollectionStudySourceSummaryDTO struct {
	Kind                  string `json:"kind" const:"collection" doc:"Source discriminator."`
	CollectionID          string `json:"collectionId" doc:"Opaque source collection public ID."`
	CollectionTitle       string `json:"collectionTitle" doc:"Snapshot title of the source collection."`
	IncludeSubcollections bool   `json:"includeSubcollections" doc:"Whether descendant collections were included."`
	ActiveLocale          string `json:"activeLocale" doc:"Resolved study locale used to build card snapshots."`
}

// StudySourceSummaryDTO is a discriminated union describing a session's origin.
type StudySourceSummaryDTO struct {
	Kind       string
	Collection *CollectionStudySourceSummaryDTO
}

// Schema exposes an OpenAPI 3.1 discriminated oneOf schema for session source summaries.
func (StudySourceSummaryDTO) Schema(r huma.Registry) *huma.Schema {
	colRef := r.Schema(reflect.TypeFor[CollectionStudySourceSummaryDTO](), true, "")
	return &huma.Schema{
		OneOf: []*huma.Schema{colRef},
		Discriminator: &huma.Discriminator{
			PropertyName: "kind",
			Mapping: map[string]string{
				string(SourceCollection): colRef.Ref,
			},
		},
	}
}

// MarshalJSON serializes the active source summary variant.
func (s StudySourceSummaryDTO) MarshalJSON() ([]byte, error) {
	if s.Collection != nil {
		return json.Marshal(s.Collection)
	}
	return nil, fmt.Errorf("study: empty StudySourceSummaryDTO variant %q", s.Kind)
}

// UnmarshalJSON decodes a source summary variant by discriminator.
func (s *StudySourceSummaryDTO) UnmarshalJSON(data []byte) error {
	var peek struct {
		Kind string `json:"kind"`
	}
	if err := json.Unmarshal(data, &peek); err != nil {
		return err
	}
	switch SourceKind(peek.Kind) {
	case SourceCollection:
		var col CollectionStudySourceSummaryDTO
		if err := json.Unmarshal(data, &col); err != nil {
			return err
		}
		*s = StudySourceSummaryDTO{Kind: peek.Kind, Collection: &col}
		return nil
	default:
		return fmt.Errorf("study: unknown StudySourceSummaryDTO kind %q", peek.Kind)
	}
}

// =============================================================================
// Discriminated Union: StudyCardDTO
// =============================================================================

// MeaningItemDTO represents one active meaning on a kanji meaning card snapshot.
type MeaningItemDTO struct {
	Text      string `json:"text" doc:"Active meaning text."`
	IsPrimary bool   `json:"isPrimary" doc:"Whether this is a primary canonical meaning."`
	Source    string `json:"source" enum:"base,collection" doc:"Origin of this meaning."`
}

// ReadingItemDTO represents one active reading (stem + okurigana split) on a kanji reading card snapshot.
type ReadingItemDTO struct {
	Reading   string `json:"reading" doc:"Reading stem (kana)."`
	Okurigana string `json:"okurigana" doc:"Trailing okurigana (empty when none)."`
	IsPrimary bool   `json:"isPrimary" doc:"Whether this is a primary reading."`
	IsJoyo    bool   `json:"isJoyo" doc:"Whether this is a Joyo reading."`
	Source    string `json:"source" enum:"base,collection" doc:"Origin of this reading."`
}

// CardComponentRefDTO represents a component chip shown on a study card back.
type CardComponentRefDTO struct {
	ComponentID string  `json:"componentId" doc:"Opaque component entry public ID."`
	Kind        string  `json:"kind" enum:"radical,kanji" doc:"Component entity kind."`
	Character   *string `json:"character,omitempty" nullable:"true" doc:"Glyph character if available."`
	Slug        *string `json:"slug,omitempty" nullable:"true" doc:"Radical slug if component is a radical."`
	DisplayName string  `json:"displayName" doc:"Localized display name or primary meaning."`
	Role        string  `json:"role" doc:"Component role (e.g. semantic, phonetic, component)."`
	Position    *string `json:"position,omitempty" nullable:"true" doc:"Structural position inside the kanji."`
	SortOrder   int     `json:"sortOrder" doc:"Display order."`
}

// StudyCardBaseDTO holds fields shared by every card variant.
type StudyCardBaseDTO struct {
	ID                 string  `json:"id" doc:"Opaque study session card public ID."`
	FacetKey           string  `json:"facetKey" doc:"Facet identifier (e.g. name, meaning, reading:on, reading:kun, writing, reading:vocab)."`
	EntryID            string  `json:"entryId" doc:"Opaque canonical lexicon entry public ID."`
	EntryKind          string  `json:"entryKind" enum:"kanji,radical,vocab" doc:"Canonical entry kind."`
	SourceCollectionID *string `json:"sourceCollectionId,omitempty" nullable:"true" doc:"Source collection public ID if resolved from a deck."`
	Status             string  `json:"status" enum:"pending,cleared,failed" doc:"Card status inside the session."`
	AttemptCount       int     `json:"attemptCount" doc:"Number of submitted attempts on this card."`
	WrongCount         int     `json:"wrongCount" doc:"Number of incorrect or dont_know attempts on this card."`
	LastOutcome        *string `json:"lastOutcome,omitempty" nullable:"true" enum:"correct,incorrect,dont_know" doc:"Most recent outcome recorded on this card."`
	LastOverridden     bool    `json:"lastOverridden" doc:"Whether the most recent outcome used an escape-hatch override."`
}

// KanjiMeaningPayloadDTO contains the resolved prompt/back data for a kanji meaning card.
type KanjiMeaningPayloadDTO struct {
	Character             string                      `json:"character" doc:"Kanji character glyph."`
	ActiveLocale          string                      `json:"activeLocale" doc:"Active session locale."`
	ResolvedMeaningLocale string                      `json:"resolvedMeaningLocale" doc:"Locale that provided the active meanings (may differ when falling back)."`
	Meanings              []MeaningItemDTO            `json:"meanings" nullable:"false" doc:"Active meanings and deck synonyms."`
	UserSynonyms          []string                    `json:"userSynonyms" nullable:"false" doc:"Learner's additive personal synonyms for this entry."`
	MeaningMnemonic       humarichtext.NullableDocDTO `json:"meaningMnemonic" doc:"Resolved meaning mnemonic rich-text document (or null when unset)."`
	MeaningMnemonicLocale string                      `json:"meaningMnemonicLocale" doc:"Locale that provided the meaning mnemonic."`
	MeaningMnemonicSource string                      `json:"meaningMnemonicSource" enum:"base,collection" doc:"Origin of the meaning mnemonic."`
	UserMeaningMnemonic   humarichtext.NullableDocDTO `json:"userMeaningMnemonic" doc:"Learner's personal meaning mnemonic rich-text document (or null when unset)."`
	DeckNote              humarichtext.NullableDocDTO `json:"deckNote" doc:"Optional deck item note rich-text document (or null when unset)."`
	Components            []CardComponentRefDTO       `json:"components" nullable:"false" doc:"Component chips for card back reference."`
	StrokeCount           int                         `json:"strokeCount" doc:"Canonical stroke count."`
	JLPTLevel             *int                        `json:"jlptLevel,omitempty" nullable:"true" doc:"JLPT level (5..1) if assigned."`
	JoyoGrade             *int                        `json:"joyoGrade,omitempty" nullable:"true" doc:"Joyo grade (1..8) if assigned."`
	SourceCollectionID    string                      `json:"sourceCollectionId,omitempty" doc:"Opaque source deck public ID."`
	SourceCollectionTitle string                      `json:"sourceCollectionTitle,omitempty" doc:"Title snapshot of the source deck."`
}

// KanjiReadingPayloadDTO contains the resolved prompt/back data for a kanji reading card.
type KanjiReadingPayloadDTO struct {
	Character             string                      `json:"character" doc:"Kanji character glyph."`
	ReadingType           string                      `json:"readingType" enum:"on,kun,nanori" doc:"Reading type tested by this card."`
	ActiveLocale          string                      `json:"activeLocale" doc:"Active session locale."`
	Readings              []ReadingItemDTO            `json:"readings" nullable:"false" doc:"Active readings of this readingType only."`
	ReadingMnemonic       humarichtext.NullableDocDTO `json:"readingMnemonic" doc:"Resolved reading mnemonic rich-text document (or null when unset)."`
	ReadingMnemonicLocale string                      `json:"readingMnemonicLocale" doc:"Locale that provided the reading mnemonic."`
	ReadingMnemonicSource string                      `json:"readingMnemonicSource" enum:"base,collection" doc:"Origin of the reading mnemonic."`
	UserReadingMnemonic   humarichtext.NullableDocDTO `json:"userReadingMnemonic" doc:"Learner's personal reading mnemonic rich-text document (or null when unset)."`
	Meanings              []string                    `json:"meanings" nullable:"false" doc:"Brief active meaning texts for back reference."`
	DeckNote              humarichtext.NullableDocDTO `json:"deckNote" doc:"Optional deck item note rich-text document (or null when unset)."`
	Components            []CardComponentRefDTO       `json:"components" nullable:"false" doc:"Component chips (phonetic highlighted on On'yomi back)."`
	SourceCollectionID    string                      `json:"sourceCollectionId,omitempty" doc:"Opaque source deck public ID."`
	SourceCollectionTitle string                      `json:"sourceCollectionTitle,omitempty" doc:"Title snapshot of the source deck."`
}

// KanjiMeaningCardDTO is the concrete StudyCardDTO variant for kanji_meaning cards.
type KanjiMeaningCardDTO struct {
	StudyCardBaseDTO
	CardType string                 `json:"cardType" const:"kanji_meaning" doc:"Card type discriminator."`
	Payload  KanjiMeaningPayloadDTO `json:"payload" doc:"Resolved kanji meaning card payload."`
}

// KanjiReadingCardDTO is the concrete StudyCardDTO variant for kanji_reading cards.
type KanjiReadingCardDTO struct {
	StudyCardBaseDTO
	CardType string                 `json:"cardType" const:"kanji_reading" doc:"Card type discriminator."`
	Payload  KanjiReadingPayloadDTO `json:"payload" doc:"Resolved kanji reading card payload."`
}

// StudyFuriganaSegmentDTO represents a surface text run and optional ruby reading.
type StudyFuriganaSegmentDTO struct {
	Text string `json:"text" doc:"Surface text segment."`
	Ruby string `json:"ruby,omitempty" doc:"Optional kana ruby reading."`
}

// VocabSenseRefDTO holds an ordered vocab sense preview on a draft vocab study card.
type VocabSenseRefDTO struct {
	SortOrder int      `json:"sortOrder" doc:"Ordered sense index."`
	POS       []string `json:"pos" nullable:"false" doc:"Canonical part-of-speech codes."`
	Glosses   []string `json:"glosses" nullable:"false" doc:"Locale-resolved glosses."`
}

// VocabKanjiChipRefDTO links a constituent kanji shown on a draft vocab study card back.
type VocabKanjiChipRefDTO struct {
	EntryID        string `json:"entryId" doc:"Opaque kanji entry public ID."`
	Character      string `json:"character" doc:"Kanji character glyph."`
	PrimaryMeaning string `json:"primaryMeaning" doc:"Locale-resolved primary meaning."`
}

// VocabMeaningPayloadDTO contains the draft prompt/back data for a vocab meaning card.
type VocabMeaningPayloadDTO struct {
	DisplayForm           string                      `json:"displayForm" doc:"Primary vocabulary headword."`
	PrimaryReading        string                      `json:"primaryReading" doc:"Primary kana reading."`
	FuriganaSegments      []StudyFuriganaSegmentDTO   `json:"furiganaSegments" nullable:"false" doc:"Furigana ruby segments for the headword."`
	UsuallyKana           bool                        `json:"usuallyKana" doc:"Whether the word is usually written in kana."`
	ActiveLocale          string                      `json:"activeLocale" doc:"Active session locale."`
	ResolvedMeaningLocale string                      `json:"resolvedMeaningLocale" doc:"Locale that supplied active meanings."`
	Meanings              []MeaningItemDTO            `json:"meanings" nullable:"false" doc:"Active meanings and deck synonyms."`
	UserSynonyms          []string                    `json:"userSynonyms" nullable:"false" doc:"Learner's additive personal synonyms for this entry."`
	Senses                []VocabSenseRefDTO          `json:"senses" nullable:"false" doc:"Ordered sense previews for back reference."`
	MeaningMnemonic       humarichtext.NullableDocDTO `json:"meaningMnemonic" doc:"Resolved meaning mnemonic rich-text document (or null when unset)."`
	MeaningMnemonicLocale string                      `json:"meaningMnemonicLocale" doc:"Locale that supplied the meaning mnemonic."`
	MeaningMnemonicSource string                      `json:"meaningMnemonicSource" enum:"base,collection" doc:"Origin of the meaning mnemonic."`
	UserMeaningMnemonic   humarichtext.NullableDocDTO `json:"userMeaningMnemonic" doc:"Learner's personal meaning mnemonic rich-text document (or null when unset)."`
	DeckNote              humarichtext.NullableDocDTO `json:"deckNote" doc:"Optional deck item note rich-text document (or null when unset)."`
	Kanji                 []VocabKanjiChipRefDTO      `json:"kanji" nullable:"false" doc:"Primary-form constituent kanji chips."`
	ParentKanjiID         *string                     `json:"parentKanjiId,omitempty" nullable:"true" doc:"Parent kanji public ID when attached in the source deck."`
	SourceCollectionID    string                      `json:"sourceCollectionId,omitempty" doc:"Opaque source deck public ID."`
	SourceCollectionTitle string                      `json:"sourceCollectionTitle,omitempty" doc:"Title snapshot of the source deck."`
}

// VocabReadingPayloadDTO contains the draft prompt/back data for a vocab reading card.
type VocabReadingPayloadDTO struct {
	DisplayForm           string                      `json:"displayForm" doc:"Primary vocabulary headword."`
	PrimaryReading        string                      `json:"primaryReading" doc:"Primary kana reading."`
	FuriganaSegments      []StudyFuriganaSegmentDTO   `json:"furiganaSegments" nullable:"false" doc:"Furigana ruby segments for the headword."`
	ActiveLocale          string                      `json:"activeLocale" doc:"Active session locale."`
	Readings              []ReadingItemDTO            `json:"readings" nullable:"false" doc:"Active vocabulary readings."`
	ReadingMnemonic       humarichtext.NullableDocDTO `json:"readingMnemonic" doc:"Resolved reading mnemonic rich-text document (or null when unset)."`
	ReadingMnemonicLocale string                      `json:"readingMnemonicLocale" doc:"Locale that supplied the reading mnemonic."`
	ReadingMnemonicSource string                      `json:"readingMnemonicSource" enum:"base,collection" doc:"Origin of the reading mnemonic."`
	UserReadingMnemonic   humarichtext.NullableDocDTO `json:"userReadingMnemonic" doc:"Learner's personal reading mnemonic rich-text document (or null when unset)."`
	Meanings              []string                    `json:"meanings" nullable:"false" doc:"Brief active meaning texts for back reference."`
	Senses                []VocabSenseRefDTO          `json:"senses" nullable:"false" doc:"Ordered sense previews for back reference."`
	DeckNote              humarichtext.NullableDocDTO `json:"deckNote" doc:"Optional deck item note rich-text document (or null when unset)."`
	Kanji                 []VocabKanjiChipRefDTO      `json:"kanji" nullable:"false" doc:"Primary-form constituent kanji chips."`
	ParentKanjiID         *string                     `json:"parentKanjiId,omitempty" nullable:"true" doc:"Parent kanji public ID when attached in the source deck."`
	SourceCollectionID    string                      `json:"sourceCollectionId,omitempty" doc:"Opaque source deck public ID."`
	SourceCollectionTitle string                      `json:"sourceCollectionTitle,omitempty" doc:"Title snapshot of the source deck."`
}

// VocabMeaningCardDTO is the concrete StudyCardDTO variant for vocab_meaning cards.
type VocabMeaningCardDTO struct {
	StudyCardBaseDTO
	CardType string                 `json:"cardType" const:"vocab_meaning" doc:"Card type discriminator."`
	Payload  VocabMeaningPayloadDTO `json:"payload" doc:"Draft vocab meaning card payload."`
}

// VocabReadingCardDTO is the concrete StudyCardDTO variant for vocab_reading cards.
type VocabReadingCardDTO struct {
	StudyCardBaseDTO
	CardType string                 `json:"cardType" const:"vocab_reading" doc:"Card type discriminator."`
	Payload  VocabReadingPayloadDTO `json:"payload" doc:"Draft vocab reading card payload."`
}

// StudyRadicalOriginKanjiRefDTO links the origin kanji shown on a radical naming card back.
// Prefixed with Study to avoid colliding with radicals.RadicalOriginKanjiRefDTO in OpenAPI schemas.
type StudyRadicalOriginKanjiRefDTO struct {
	EntryID        string `json:"entryId" doc:"Opaque kanji entry public ID."`
	Character      string `json:"character" doc:"Origin kanji character glyph."`
	PrimaryMeaning string `json:"primaryMeaning" doc:"Locale-resolved primary meaning."`
}

// RadicalNamingPayloadDTO contains the resolved prompt/back data for a radical naming card.
type RadicalNamingPayloadDTO struct {
	Character             string                         `json:"character" doc:"Radical character glyph."`
	Slug                  string                         `json:"slug" doc:"Canonical radical slug identifier."`
	JapaneseName          string                         `json:"japaneseName,omitempty" doc:"Traditional Japanese radical name (if available)."`
	StrokeCount           int                            `json:"strokeCount" doc:"Canonical stroke count."`
	KangxiNumber          *int                           `json:"kangxiNumber,omitempty" nullable:"true" doc:"Kangxi radical number (1..214) if applicable."`
	Positions             []string                       `json:"positions" nullable:"false" doc:"Typical structural positions inside kanji."`
	OriginKanji           *StudyRadicalOriginKanjiRefDTO `json:"originKanji,omitempty" doc:"Origin kanji from which this radical derives, if any."`
	ActiveLocale          string                         `json:"activeLocale" doc:"Active session locale."`
	ResolvedMeaningLocale string                         `json:"resolvedMeaningLocale" doc:"Locale that provided the active radical names (may differ when falling back)."`
	Meanings              []MeaningItemDTO               `json:"meanings" nullable:"false" doc:"Active radical names and deck synonyms."`
	UserSynonyms          []string                       `json:"userSynonyms" nullable:"false" doc:"Learner's additive personal synonyms for this radical."`
	MeaningMnemonic       humarichtext.NullableDocDTO    `json:"meaningMnemonic" doc:"Resolved meaning mnemonic rich-text document (or null when unset)."`
	MeaningMnemonicLocale string                         `json:"meaningMnemonicLocale" doc:"Locale that provided the meaning mnemonic."`
	MeaningMnemonicSource string                         `json:"meaningMnemonicSource" enum:"base,collection" doc:"Origin of the meaning mnemonic."`
	UserMeaningMnemonic   humarichtext.NullableDocDTO    `json:"userMeaningMnemonic" doc:"Learner's personal meaning mnemonic rich-text document (or null when unset)."`
	DeckNote              humarichtext.NullableDocDTO    `json:"deckNote" doc:"Optional deck item note rich-text document (or null when unset)."`
	SourceCollectionID    string                         `json:"sourceCollectionId,omitempty" doc:"Opaque source deck public ID."`
	SourceCollectionTitle string                         `json:"sourceCollectionTitle,omitempty" doc:"Title snapshot of the source deck."`
}

// RadicalNamingCardDTO is the concrete StudyCardDTO variant for radical_naming cards.
type RadicalNamingCardDTO struct {
	StudyCardBaseDTO
	CardType string                  `json:"cardType" const:"radical_naming" doc:"Card type discriminator."`
	Payload  RadicalNamingPayloadDTO `json:"payload" doc:"Resolved radical naming card payload."`
}

// WritingReadingCueDTO represents a reading cue displayed on a kanji writing card prompt or back.
type WritingReadingCueDTO struct {
	ReadingType string `json:"readingType" enum:"on,kun,nanori" doc:"Reading classification."`
	Reading     string `json:"reading" doc:"Reading stem (kana)."`
	Okurigana   string `json:"okurigana" doc:"Trailing okurigana (empty when none)."`
}

// KanjiWritingPayloadDTO contains the resolved prompt/back data for a kanji writing card.
type KanjiWritingPayloadDTO struct {
	Character             string                      `json:"character" doc:"Target kanji character glyph."`
	StrokeCount           int                         `json:"strokeCount" doc:"Canonical stroke count (falls back to stroke path count)."`
	StrokePaths           []string                    `json:"strokePaths" nullable:"false" doc:"Ordered KanjiVG SVG path data strings."`
	ActiveLocale          string                      `json:"activeLocale" doc:"Active session locale."`
	ResolvedMeaningLocale string                      `json:"resolvedMeaningLocale" doc:"Locale that provided the active meanings (may differ when falling back)."`
	Meanings              []string                    `json:"meanings" nullable:"false" doc:"Active meaning cue texts."`
	Readings              []WritingReadingCueDTO      `json:"readings" nullable:"false" doc:"Active reading cues with readingType and okurigana split."`
	MeaningMnemonic       humarichtext.NullableDocDTO `json:"meaningMnemonic" doc:"Resolved meaning mnemonic rich-text document (or null when unset)."`
	MeaningMnemonicLocale string                      `json:"meaningMnemonicLocale" doc:"Locale that provided the meaning mnemonic."`
	MeaningMnemonicSource string                      `json:"meaningMnemonicSource" enum:"base,collection" doc:"Origin of the meaning mnemonic."`
	UserMeaningMnemonic   humarichtext.NullableDocDTO `json:"userMeaningMnemonic" doc:"Learner's personal meaning mnemonic rich-text document (or null when unset)."`
	DeckNote              humarichtext.NullableDocDTO `json:"deckNote" doc:"Optional deck item note rich-text document (or null when unset)."`
	Components            []CardComponentRefDTO       `json:"components" nullable:"false" doc:"Component chips for card back reference."`
	JLPTLevel             *int                        `json:"jlptLevel,omitempty" nullable:"true" doc:"JLPT level (5..1) if assigned."`
	JoyoGrade             *int                        `json:"joyoGrade,omitempty" nullable:"true" doc:"Joyo grade (1..8) if assigned."`
	SourceCollectionID    string                      `json:"sourceCollectionId,omitempty" doc:"Opaque source deck public ID."`
	SourceCollectionTitle string                      `json:"sourceCollectionTitle,omitempty" doc:"Title snapshot of the source deck."`
}

// KanjiWritingCardDTO is the concrete StudyCardDTO variant for kanji_writing cards.
type KanjiWritingCardDTO struct {
	StudyCardBaseDTO
	CardType string                 `json:"cardType" const:"kanji_writing" doc:"Card type discriminator."`
	Payload  KanjiWritingPayloadDTO `json:"payload" doc:"Resolved kanji writing card payload."`
}

// StudyCardDTO is a discriminated union (oneOf + discriminator.mapping on cardType).
type StudyCardDTO struct {
	CardType      string
	RadicalNaming *RadicalNamingCardDTO
	KanjiMeaning  *KanjiMeaningCardDTO
	KanjiReading  *KanjiReadingCardDTO
	KanjiWriting  *KanjiWritingCardDTO
	VocabMeaning  *VocabMeaningCardDTO
	VocabReading  *VocabReadingCardDTO
}

// Schema exposes an OpenAPI 3.1 discriminated oneOf schema with fixed variant order.
func (StudyCardDTO) Schema(r huma.Registry) *huma.Schema {
	radicalNamingRef := r.Schema(reflect.TypeFor[RadicalNamingCardDTO](), true, "")
	meaningRef := r.Schema(reflect.TypeFor[KanjiMeaningCardDTO](), true, "")
	readingRef := r.Schema(reflect.TypeFor[KanjiReadingCardDTO](), true, "")
	writingRef := r.Schema(reflect.TypeFor[KanjiWritingCardDTO](), true, "")
	vocabMeaningRef := r.Schema(reflect.TypeFor[VocabMeaningCardDTO](), true, "")
	vocabReadingRef := r.Schema(reflect.TypeFor[VocabReadingCardDTO](), true, "")
	return &huma.Schema{
		OneOf: []*huma.Schema{radicalNamingRef, meaningRef, readingRef, writingRef, vocabMeaningRef, vocabReadingRef},
		Discriminator: &huma.Discriminator{
			PropertyName: "cardType",
			Mapping: map[string]string{
				string(CardRadicalNaming): radicalNamingRef.Ref,
				string(CardKanjiMeaning):  meaningRef.Ref,
				string(CardKanjiReading):  readingRef.Ref,
				string(CardKanjiWriting):  writingRef.Ref,
				string(CardVocabMeaning):  vocabMeaningRef.Ref,
				string(CardVocabReading):  vocabReadingRef.Ref,
			},
		},
	}
}

// MarshalJSON encodes the active card variant as a flat JSON object.
func (c StudyCardDTO) MarshalJSON() ([]byte, error) {
	switch {
	case c.RadicalNaming != nil:
		return json.Marshal(c.RadicalNaming)
	case c.KanjiMeaning != nil:
		return json.Marshal(c.KanjiMeaning)
	case c.KanjiReading != nil:
		return json.Marshal(c.KanjiReading)
	case c.KanjiWriting != nil:
		return json.Marshal(c.KanjiWriting)
	case c.VocabMeaning != nil:
		return json.Marshal(c.VocabMeaning)
	case c.VocabReading != nil:
		return json.Marshal(c.VocabReading)
	default:
		return nil, fmt.Errorf("study: empty StudyCardDTO variant %q", c.CardType)
	}
}

// UnmarshalJSON decodes a flat card JSON object by its cardType discriminator.
func (c *StudyCardDTO) UnmarshalJSON(data []byte) error {
	var peek struct {
		CardType string `json:"cardType"`
	}
	if err := json.Unmarshal(data, &peek); err != nil {
		return err
	}
	switch CardType(peek.CardType) {
	case CardRadicalNaming:
		var rn RadicalNamingCardDTO
		if err := json.Unmarshal(data, &rn); err != nil {
			return err
		}
		*c = StudyCardDTO{CardType: peek.CardType, RadicalNaming: &rn}
		return nil
	case CardKanjiMeaning:
		var m KanjiMeaningCardDTO
		if err := json.Unmarshal(data, &m); err != nil {
			return err
		}
		*c = StudyCardDTO{CardType: peek.CardType, KanjiMeaning: &m}
		return nil
	case CardKanjiReading:
		var r KanjiReadingCardDTO
		if err := json.Unmarshal(data, &r); err != nil {
			return err
		}
		*c = StudyCardDTO{CardType: peek.CardType, KanjiReading: &r}
		return nil
	case CardKanjiWriting:
		var w KanjiWritingCardDTO
		if err := json.Unmarshal(data, &w); err != nil {
			return err
		}
		*c = StudyCardDTO{CardType: peek.CardType, KanjiWriting: &w}
		return nil
	case CardVocabMeaning:
		var m VocabMeaningCardDTO
		if err := json.Unmarshal(data, &m); err != nil {
			return err
		}
		*c = StudyCardDTO{CardType: peek.CardType, VocabMeaning: &m}
		return nil
	case CardVocabReading:
		var r VocabReadingCardDTO
		if err := json.Unmarshal(data, &r); err != nil {
			return err
		}
		*c = StudyCardDTO{CardType: peek.CardType, VocabReading: &r}
		return nil
	default:
		return fmt.Errorf("study: unknown StudyCardDTO cardType %q", peek.CardType)
	}
}

// =============================================================================
// Settings, Options, Progress, Session Envelope & Operation DTOs
// =============================================================================

// StudySessionSettingsDTO holds typed client study-mode settings persisted on the session.
type StudySessionSettingsDTO struct {
	Modality          string `json:"modality" enum:"typed,flip" doc:"Primary answer modality."`
	MeaningStrictness string `json:"meaningStrictness" enum:"any_one,all_shown,all_hidden" doc:"Strictness mode for meaning cards."`
	ReadingStrictness string `json:"readingStrictness" enum:"count_shown,count_hidden" doc:"Strictness mode for reading cards."`
	OkuriganaMode     string `json:"okuriganaMode" enum:"guided,strict" doc:"Okurigana display mode for kun'yomi cards."`
}

// PatchStudySessionSettingsDTO supports partial updates to mutable session settings.
// Explicit null values are rejected with 422 via server.PatchValue[T].
type PatchStudySessionSettingsDTO struct {
	Modality          server.PatchValue[string] `json:"modality,omitzero" enum:"typed,flip" doc:"Primary answer modality."`
	MeaningStrictness server.PatchValue[string] `json:"meaningStrictness,omitzero" enum:"any_one,all_shown,all_hidden" doc:"Strictness mode for meaning cards."`
	ReadingStrictness server.PatchValue[string] `json:"readingStrictness,omitzero" enum:"count_shown,count_hidden" doc:"Strictness mode for reading cards."`
	OkuriganaMode     server.PatchValue[string] `json:"okuriganaMode,omitzero" enum:"guided,strict" doc:"Okurigana display mode for kun'yomi cards."`
}

// CreateStudySessionOptionsDTO configures queue construction and initial session settings.
type CreateStudySessionOptionsDTO struct {
	CardTypes   []string                      `json:"cardTypes,omitempty" nullable:"false" minItems:"1" maxItems:"6" uniqueItems:"true" enum:"radical_naming,kanji_meaning,kanji_reading,kanji_writing,vocab_meaning,vocab_reading" doc:"Card types to generate (defaults to all supported types)."`
	Locale      string                        `json:"locale,omitempty" maxLength:"8" doc:"Requested study locale (falls back via root deck locales)."`
	Order       string                        `json:"order,omitempty" enum:"deck_interleaved,shuffled_interleaved" doc:"Queue ordering strategy (default deck_interleaved)."`
	RetryMissed *bool                         `json:"retryMissed,omitempty" doc:"Re-insert missed cards a few slots ahead until cleared (default true)."`
	MaxEntries  *int                          `json:"maxEntries,omitempty" minimum:"1" maximum:"250" doc:"Optional cap on distinct entries before expanding cards."`
	Settings    *PatchStudySessionSettingsDTO `json:"settings,omitempty" doc:"Initial typed session settings."`
}

// CreateStudySessionRequestDTO is the JSON request body for POST /api/v1/study/sessions.
type CreateStudySessionRequestDTO struct {
	Source  StudySourceInput              `json:"source" doc:"Origin of cards for the session."`
	Options *CreateStudySessionOptionsDTO `json:"options,omitempty" doc:"Optional session generation and UI settings."`
}

// UpdateStudySessionRequestDTO is the JSON request body for PATCH /api/v1/study/sessions/{sessionId}.
type UpdateStudySessionRequestDTO struct {
	Settings PatchStudySessionSettingsDTO `json:"settings" doc:"Partial update to mutable session settings."`
}

// RecordCardResultRequestDTO is the JSON request body for POST /api/v1/study/sessions/{sessionId}/cards/{cardId}/result.
type RecordCardResultRequestDTO struct {
	Outcome    string `json:"outcome" enum:"correct,incorrect,dont_know" doc:"Settled card outcome."`
	Overridden bool   `json:"overridden,omitempty" doc:"Whether an escape-hatch override changed the auto-graded outcome."`
	DurationMs *int   `json:"durationMs,omitempty" minimum:"0" maximum:"86400000" doc:"Optional time spent on the card in milliseconds."`
	AttemptKey string `json:"attemptKey,omitempty" maxLength:"64" doc:"Optional idempotency key preventing duplicate commits on retry."`
}

// StudySessionProgressDTO reports derived counters and first-try accuracy for a session.
type StudySessionProgressDTO struct {
	TotalCards           int      `json:"totalCards" doc:"Total cards in this session."`
	ClearedCards         int      `json:"clearedCards" doc:"Cards answered correctly."`
	FailedCards          int      `json:"failedCards" doc:"Cards failed terminally (when retryMissed is false)."`
	RemainingCards       int      `json:"remainingCards" doc:"Cards still pending."`
	FirstTryCorrectCards int      `json:"firstTryCorrectCards" doc:"Cards answered correctly on the very first attempt."`
	TotalAttempts        int      `json:"totalAttempts" doc:"Total submitted attempts across all cards."`
	Accuracy             *float64 `json:"accuracy" nullable:"true" doc:"First-try accuracy ratio (0..1), or null before any card is resolved."`
}

// StudySessionSummaryDTO summarizes a study session without card payloads.
type StudySessionSummaryDTO struct {
	ID             string                  `json:"id" doc:"Opaque study session public ID."`
	Kind           string                  `json:"kind" enum:"adhoc" doc:"Session kind."`
	Status         string                  `json:"status" enum:"active,completed,abandoned" doc:"Session lifecycle status."`
	Source         StudySourceSummaryDTO   `json:"source" doc:"Origin summary of the session."`
	Order          string                  `json:"order" enum:"deck_interleaved,shuffled_interleaved" doc:"Queue ordering strategy."`
	RetryMissed    bool                    `json:"retryMissed" doc:"Whether missed cards re-enter the queue until cleared."`
	CardTypes      []string                `json:"cardTypes" nullable:"false" enum:"radical_naming,kanji_meaning,kanji_reading,kanji_writing,vocab_meaning,vocab_reading" doc:"Enabled card types for this session."`
	Settings       StudySessionSettingsDTO `json:"settings" doc:"Persisted client study-mode settings."`
	Progress       StudySessionProgressDTO `json:"progress" doc:"Session progress and first-try accuracy counters."`
	CreatedAt      time.Time               `json:"createdAt" doc:"Creation timestamp (UTC ISO-8601)."`
	UpdatedAt      time.Time               `json:"updatedAt" doc:"Last update timestamp (UTC ISO-8601)."`
	LastActivityAt time.Time               `json:"lastActivityAt" doc:"Last learner activity timestamp (UTC ISO-8601)."`
	CompletedAt    *time.Time              `json:"completedAt" nullable:"true" doc:"Completion or abandonment timestamp (UTC ISO-8601)."`
	ExpiresAt      time.Time               `json:"expiresAt" doc:"Expiry timestamp after which the session is pruned (UTC ISO-8601)."`
}

// NullableStudyCardDTO wraps *StudyCardDTO so OpenAPI 3.1 emits a 6-variant card union
// plus null — oneOf: [RadicalNamingCardDTO, KanjiMeaningCardDTO, KanjiReadingCardDTO,
// KanjiWritingCardDTO, VocabMeaningCardDTO, VocabReadingCardDTO, {type: "null"}] —
// instead of intersecting (object | null) & (union) in openapi-typescript.
type NullableStudyCardDTO struct {
	Card *StudyCardDTO
}

// Schema exposes a nullable OpenAPI 3.1 discriminated oneOf schema reusing StudyCardDTO.
func (NullableStudyCardDTO) Schema(r huma.Registry) *huma.Schema {
	base := (StudyCardDTO{}).Schema(r)
	base.OneOf = append(base.OneOf, &huma.Schema{Type: huma.TypeNull})
	return base
}

// MarshalJSON encodes null or the active card variant.
func (n NullableStudyCardDTO) MarshalJSON() ([]byte, error) {
	if n.Card == nil {
		return []byte("null"), nil
	}
	return json.Marshal(n.Card)
}

// UnmarshalJSON decodes null or a flat card variant.
func (n *NullableStudyCardDTO) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		n.Card = nil
		return nil
	}
	var card StudyCardDTO
	if err := json.Unmarshal(trimmed, &card); err != nil {
		return err
	}
	n.Card = &card
	return nil
}

// StudySessionDetailDTO returns full session state with the current card and up to 3 lookahead cards.
type StudySessionDetailDTO struct {
	StudySessionSummaryDTO
	CurrentCard   NullableStudyCardDTO `json:"currentCard" doc:"Current card to present, or null when session is complete or abandoned."`
	UpcomingCards []StudyCardDTO       `json:"upcomingCards" nullable:"false" doc:"Next up to 3 pending cards for instant transitions."`
}

// ListStudySessionsResponseDTO wraps study session summaries in Momiji's standard collection envelope.
type ListStudySessionsResponseDTO struct {
	Items []StudySessionSummaryDTO `json:"items" nullable:"false" doc:"Matching non-expired study sessions."`
	Total int                      `json:"total" doc:"Total matching non-expired study sessions."`
}

// =============================================================================
// Huma Input / Output Wrappers
// =============================================================================

type CreateStudySessionInput struct {
	Body CreateStudySessionRequestDTO
}

type CreateStudySessionOutput struct {
	Location string `header:"Location" doc:"URL of the newly created study session."`
	Body     StudySessionDetailDTO
}

type ListStudySessionsHTTPInput struct {
	Status             string `query:"status" default:"active" enum:"active,completed,abandoned,all" doc:"Filter by session status (default active)."`
	SourceCollectionID string `query:"sourceCollectionId" maxLength:"32" doc:"Optional filter by source collection public ID."`
	Limit              int    `query:"limit" default:"20" minimum:"1" maximum:"50" doc:"Maximum number of sessions to return."`
}

type ListStudySessionsOutput struct {
	Body ListStudySessionsResponseDTO
}

type GetStudySessionInput struct {
	SessionID string `path:"sessionId" minLength:"8" maxLength:"32" doc:"Opaque study session public ID."`
}

type StudySessionDetailOutput struct {
	Body StudySessionDetailDTO
}

type UpdateStudySessionHTTPInput struct {
	SessionID string `path:"sessionId" minLength:"8" maxLength:"32" doc:"Opaque study session public ID."`
	Body      UpdateStudySessionRequestDTO
}

type RecordCardResultHTTPInput struct {
	SessionID string `path:"sessionId" minLength:"8" maxLength:"32" doc:"Opaque study session public ID."`
	CardID    string `path:"cardId" minLength:"8" maxLength:"32" doc:"Opaque study session card public ID."`
	Body      RecordCardResultRequestDTO
}

type AbandonStudySessionInput struct {
	SessionID string `path:"sessionId" minLength:"8" maxLength:"32" doc:"Opaque study session public ID."`
}

type DeleteStudySessionInput struct {
	SessionID string `path:"sessionId" minLength:"8" maxLength:"32" doc:"Opaque study session public ID."`
}

// =============================================================================
// Domain <-> DTO Mappers
// =============================================================================

func parsePatchSettings(dto *PatchStudySessionSettingsDTO) (*UpdateSettingsInput, []ValidationIssue) {
	if dto == nil {
		return nil, nil
	}
	var out UpdateSettingsInput
	var issues []ValidationIssue

	if dto.Modality.Set {
		if dto.Modality.Null {
			issues = append(issues, ValidationIssue{Field: "settings.modality", Code: "validation.required"})
		} else {
			v := Modality(dto.Modality.Value)
			out.Modality = &v
		}
	}
	if dto.MeaningStrictness.Set {
		if dto.MeaningStrictness.Null {
			issues = append(issues, ValidationIssue{Field: "settings.meaningStrictness", Code: "validation.required"})
		} else {
			v := MeaningStrictness(dto.MeaningStrictness.Value)
			out.MeaningStrictness = &v
		}
	}
	if dto.ReadingStrictness.Set {
		if dto.ReadingStrictness.Null {
			issues = append(issues, ValidationIssue{Field: "settings.readingStrictness", Code: "validation.required"})
		} else {
			v := ReadingStrictness(dto.ReadingStrictness.Value)
			out.ReadingStrictness = &v
		}
	}
	if dto.OkuriganaMode.Set {
		if dto.OkuriganaMode.Null {
			issues = append(issues, ValidationIssue{Field: "settings.okuriganaMode", Code: "validation.required"})
		} else {
			v := OkuriganaMode(dto.OkuriganaMode.Value)
			out.OkuriganaMode = &v
		}
	}
	return &out, issues
}

func toSummaryDTO(s SessionSummary) (StudySessionSummaryDTO, error) {
	var source StudySourceSummaryDTO
	switch s.Source.Kind {
	case SourceCollection:
		source = StudySourceSummaryDTO{
			Kind: string(s.Source.Kind),
			Collection: &CollectionStudySourceSummaryDTO{
				Kind:                  string(s.Source.Kind),
				CollectionID:          s.Source.CollectionID,
				CollectionTitle:       s.Source.CollectionTitle,
				IncludeSubcollections: s.Source.IncludeSubcollections,
				ActiveLocale:          s.Source.ActiveLocale,
			},
		}
	default:
		return StudySessionSummaryDTO{}, fmt.Errorf("%w: unsupported source kind %q", ErrIncompatibleCardPayload, s.Source.Kind)
	}
	cardTypes := make([]string, 0, len(s.CardTypes))
	for _, ct := range s.CardTypes {
		cardTypes = append(cardTypes, string(ct))
	}
	return StudySessionSummaryDTO{
		ID:          s.ID,
		Kind:        string(s.Kind),
		Status:      string(s.Status),
		Source:      source,
		Order:       string(s.Order),
		RetryMissed: s.RetryMissed,
		CardTypes:   cardTypes,
		Settings: StudySessionSettingsDTO{
			Modality:          string(s.Settings.Modality),
			MeaningStrictness: string(s.Settings.MeaningStrictness),
			ReadingStrictness: string(s.Settings.ReadingStrictness),
			OkuriganaMode:     string(s.Settings.OkuriganaMode),
		},
		Progress: StudySessionProgressDTO{
			TotalCards:           s.Progress.TotalCards,
			ClearedCards:         s.Progress.ClearedCards,
			FailedCards:          s.Progress.FailedCards,
			RemainingCards:       s.Progress.RemainingCards,
			FirstTryCorrectCards: s.Progress.FirstTryCorrectCards,
			TotalAttempts:        s.Progress.TotalAttempts,
			Accuracy:             s.Progress.Accuracy,
		},
		CreatedAt:      s.CreatedAt,
		UpdatedAt:      s.UpdatedAt,
		LastActivityAt: s.LastActivityAt,
		CompletedAt:    s.CompletedAt,
		ExpiresAt:      s.ExpiresAt,
	}, nil
}

func toDetailDTO(d SessionDetail) (StudySessionDetailDTO, error) {
	summary, err := toSummaryDTO(d.SessionSummary)
	if err != nil {
		return StudySessionDetailDTO{}, err
	}
	upcoming := make([]StudyCardDTO, 0, len(d.UpcomingCards))
	for _, c := range d.UpcomingCards {
		dto, err := toCardDTO(c)
		if err != nil {
			return StudySessionDetailDTO{}, err
		}
		upcoming = append(upcoming, dto)
	}
	var current *StudyCardDTO
	if d.CurrentCard != nil {
		dto, err := toCardDTO(*d.CurrentCard)
		if err != nil {
			return StudySessionDetailDTO{}, err
		}
		current = &dto
	}
	return StudySessionDetailDTO{
		StudySessionSummaryDTO: summary,
		CurrentCard:            NullableStudyCardDTO{Card: current},
		UpcomingCards:          upcoming,
	}, nil
}

func toCardDTO(c Card) (StudyCardDTO, error) {
	var lastOutcome *string
	if c.LastOutcome != nil {
		v := string(*c.LastOutcome)
		lastOutcome = &v
	}
	base := StudyCardBaseDTO{
		ID:                 c.ID,
		FacetKey:           c.FacetKey,
		EntryID:            c.EntryID,
		EntryKind:          string(c.EntryKind),
		SourceCollectionID: c.SourceCollectionID,
		Status:             string(c.Status),
		AttemptCount:       c.AttemptCount,
		WrongCount:         c.WrongCount,
		LastOutcome:        lastOutcome,
		LastOverridden:     c.LastOverridden,
	}
	switch c.CardType {
	case CardRadicalNaming:
		p, ok := c.Payload.(RadicalNamingPayload)
		if !ok {
			return StudyCardDTO{}, fmt.Errorf("%w: invalid radical_naming payload type %T", ErrIncompatibleCardPayload, c.Payload)
		}
		meanings := make([]MeaningItemDTO, 0, len(p.Meanings))
		for _, m := range p.Meanings {
			meanings = append(meanings, MeaningItemDTO{
				Text:      m.Text,
				IsPrimary: m.IsPrimary,
				Source:    string(m.Source),
			})
		}
		var origin *StudyRadicalOriginKanjiRefDTO
		if p.OriginKanji != nil {
			o := StudyRadicalOriginKanjiRefDTO(*p.OriginKanji)
			origin = &o
		}
		return StudyCardDTO{
			CardType: string(CardRadicalNaming),
			RadicalNaming: &RadicalNamingCardDTO{
				StudyCardBaseDTO: base,
				CardType:         string(CardRadicalNaming),
				Payload: RadicalNamingPayloadDTO{
					Character:             p.Character,
					Slug:                  p.Slug,
					JapaneseName:          p.JapaneseName,
					StrokeCount:           p.StrokeCount,
					KangxiNumber:          p.KangxiNumber,
					Positions:             nonNilStrings(p.Positions),
					OriginKanji:           origin,
					ActiveLocale:          p.ActiveLocale,
					ResolvedMeaningLocale: p.ResolvedMeaningLocale,
					Meanings:              meanings,
					UserSynonyms:          nonNilStrings(p.UserSynonyms),
					MeaningMnemonic:       humarichtext.NewNullableDocDTO(p.MeaningMnemonic),
					MeaningMnemonicLocale: p.MeaningMnemonicLocale,
					MeaningMnemonicSource: string(p.MeaningMnemonicSource),
					UserMeaningMnemonic:   humarichtext.NewNullableDocDTO(p.UserMeaningMnemonic),
					DeckNote:              humarichtext.NewNullableDocDTO(p.DeckNote),
					SourceCollectionID:    p.SourceCollectionID,
					SourceCollectionTitle: p.SourceCollectionTitle,
				},
			},
		}, nil
	case CardKanjiWriting:
		p, ok := c.Payload.(KanjiWritingPayload)
		if !ok {
			return StudyCardDTO{}, fmt.Errorf("%w: invalid kanji_writing payload type %T", ErrIncompatibleCardPayload, c.Payload)
		}
		readings := make([]WritingReadingCueDTO, 0, len(p.Readings))
		for _, r := range p.Readings {
			readings = append(readings, WritingReadingCueDTO{
				ReadingType: string(r.ReadingType),
				Reading:     r.Reading,
				Okurigana:   r.Okurigana,
			})
		}
		return StudyCardDTO{
			CardType: string(CardKanjiWriting),
			KanjiWriting: &KanjiWritingCardDTO{
				StudyCardBaseDTO: base,
				CardType:         string(CardKanjiWriting),
				Payload: KanjiWritingPayloadDTO{
					Character:             p.Character,
					StrokeCount:           p.StrokeCount,
					StrokePaths:           nonNilStrings(p.StrokePaths),
					ActiveLocale:          p.ActiveLocale,
					ResolvedMeaningLocale: p.ResolvedMeaningLocale,
					Meanings:              nonNilStrings(p.Meanings),
					Readings:              readings,
					MeaningMnemonic:       humarichtext.NewNullableDocDTO(p.MeaningMnemonic),
					MeaningMnemonicLocale: p.MeaningMnemonicLocale,
					MeaningMnemonicSource: string(p.MeaningMnemonicSource),
					UserMeaningMnemonic:   humarichtext.NewNullableDocDTO(p.UserMeaningMnemonic),
					DeckNote:              humarichtext.NewNullableDocDTO(p.DeckNote),
					Components:            toComponentRefDTOs(p.Components),
					JLPTLevel:             p.JLPTLevel,
					JoyoGrade:             p.JoyoGrade,
					SourceCollectionID:    p.SourceCollectionID,
					SourceCollectionTitle: p.SourceCollectionTitle,
				},
			},
		}, nil
	case CardKanjiMeaning:
		p, ok := c.Payload.(KanjiMeaningPayload)
		if !ok {
			return StudyCardDTO{}, fmt.Errorf("%w: invalid kanji_meaning payload type %T", ErrIncompatibleCardPayload, c.Payload)
		}
		meanings := make([]MeaningItemDTO, 0, len(p.Meanings))
		for _, m := range p.Meanings {
			meanings = append(meanings, MeaningItemDTO{
				Text:      m.Text,
				IsPrimary: m.IsPrimary,
				Source:    string(m.Source),
			})
		}
		return StudyCardDTO{
			CardType: string(CardKanjiMeaning),
			KanjiMeaning: &KanjiMeaningCardDTO{
				StudyCardBaseDTO: base,
				CardType:         string(CardKanjiMeaning),
				Payload: KanjiMeaningPayloadDTO{
					Character:             p.Character,
					ActiveLocale:          p.ActiveLocale,
					ResolvedMeaningLocale: p.ResolvedMeaningLocale,
					Meanings:              meanings,
					UserSynonyms:          nonNilStrings(p.UserSynonyms),
					MeaningMnemonic:       humarichtext.NewNullableDocDTO(p.MeaningMnemonic),
					MeaningMnemonicLocale: p.MeaningMnemonicLocale,
					MeaningMnemonicSource: string(p.MeaningMnemonicSource),
					UserMeaningMnemonic:   humarichtext.NewNullableDocDTO(p.UserMeaningMnemonic),
					DeckNote:              humarichtext.NewNullableDocDTO(p.DeckNote),
					Components:            toComponentRefDTOs(p.Components),
					StrokeCount:           p.StrokeCount,
					JLPTLevel:             p.JLPTLevel,
					JoyoGrade:             p.JoyoGrade,
					SourceCollectionID:    p.SourceCollectionID,
					SourceCollectionTitle: p.SourceCollectionTitle,
				},
			},
		}, nil
	case CardKanjiReading:
		p, ok := c.Payload.(KanjiReadingPayload)
		if !ok {
			return StudyCardDTO{}, fmt.Errorf("%w: invalid kanji_reading payload type %T", ErrIncompatibleCardPayload, c.Payload)
		}
		readings := make([]ReadingItemDTO, 0, len(p.Readings))
		for _, r := range p.Readings {
			readings = append(readings, ReadingItemDTO{
				Reading:   r.Reading,
				Okurigana: r.Okurigana,
				IsPrimary: r.IsPrimary,
				IsJoyo:    r.IsJoyo,
				Source:    string(r.Source),
			})
		}
		meanings := make([]string, len(p.Meanings))
		copy(meanings, p.Meanings)
		return StudyCardDTO{
			CardType: string(CardKanjiReading),
			KanjiReading: &KanjiReadingCardDTO{
				StudyCardBaseDTO: base,
				CardType:         string(CardKanjiReading),
				Payload: KanjiReadingPayloadDTO{
					Character:             p.Character,
					ReadingType:           string(p.ReadingType),
					ActiveLocale:          p.ActiveLocale,
					Readings:              readings,
					ReadingMnemonic:       humarichtext.NewNullableDocDTO(p.ReadingMnemonic),
					ReadingMnemonicLocale: p.ReadingMnemonicLocale,
					ReadingMnemonicSource: string(p.ReadingMnemonicSource),
					UserReadingMnemonic:   humarichtext.NewNullableDocDTO(p.UserReadingMnemonic),
					Meanings:              meanings,
					DeckNote:              humarichtext.NewNullableDocDTO(p.DeckNote),
					Components:            toComponentRefDTOs(p.Components),
					SourceCollectionID:    p.SourceCollectionID,
					SourceCollectionTitle: p.SourceCollectionTitle,
				},
			},
		}, nil
	case CardVocabMeaning:
		p, ok := c.Payload.(VocabMeaningPayload)
		if !ok {
			return StudyCardDTO{}, fmt.Errorf("%w: invalid vocab_meaning payload type %T", ErrIncompatibleCardPayload, c.Payload)
		}
		meanings := make([]MeaningItemDTO, 0, len(p.Meanings))
		for _, m := range p.Meanings {
			meanings = append(meanings, MeaningItemDTO{
				Text:      m.Text,
				IsPrimary: m.IsPrimary,
				Source:    string(m.Source),
			})
		}
		return StudyCardDTO{
			CardType: string(CardVocabMeaning),
			VocabMeaning: &VocabMeaningCardDTO{
				StudyCardBaseDTO: base,
				CardType:         string(CardVocabMeaning),
				Payload: VocabMeaningPayloadDTO{
					DisplayForm:           p.DisplayForm,
					PrimaryReading:        p.PrimaryReading,
					FuriganaSegments:      toFuriganaSegmentDTOs(p.FuriganaSegments),
					UsuallyKana:           p.UsuallyKana,
					ActiveLocale:          p.ActiveLocale,
					ResolvedMeaningLocale: p.ResolvedMeaningLocale,
					Meanings:              meanings,
					UserSynonyms:          nonNilStrings(p.UserSynonyms),
					Senses:                toVocabSenseRefDTOs(p.Senses),
					MeaningMnemonic:       humarichtext.NewNullableDocDTO(p.MeaningMnemonic),
					MeaningMnemonicLocale: p.MeaningMnemonicLocale,
					MeaningMnemonicSource: string(p.MeaningMnemonicSource),
					UserMeaningMnemonic:   humarichtext.NewNullableDocDTO(p.UserMeaningMnemonic),
					DeckNote:              humarichtext.NewNullableDocDTO(p.DeckNote),
					Kanji:                 toVocabKanjiChipRefDTOs(p.Kanji),
					ParentKanjiID:         p.ParentKanjiID,
					SourceCollectionID:    p.SourceCollectionID,
					SourceCollectionTitle: p.SourceCollectionTitle,
				},
			},
		}, nil
	case CardVocabReading:
		p, ok := c.Payload.(VocabReadingPayload)
		if !ok {
			return StudyCardDTO{}, fmt.Errorf("%w: invalid vocab_reading payload type %T", ErrIncompatibleCardPayload, c.Payload)
		}
		readings := make([]ReadingItemDTO, 0, len(p.Readings))
		for _, r := range p.Readings {
			readings = append(readings, ReadingItemDTO{
				Reading:   r.Reading,
				Okurigana: r.Okurigana,
				IsPrimary: r.IsPrimary,
				IsJoyo:    r.IsJoyo,
				Source:    string(r.Source),
			})
		}
		meanings := make([]string, len(p.Meanings))
		copy(meanings, p.Meanings)
		return StudyCardDTO{
			CardType: string(CardVocabReading),
			VocabReading: &VocabReadingCardDTO{
				StudyCardBaseDTO: base,
				CardType:         string(CardVocabReading),
				Payload: VocabReadingPayloadDTO{
					DisplayForm:           p.DisplayForm,
					PrimaryReading:        p.PrimaryReading,
					FuriganaSegments:      toFuriganaSegmentDTOs(p.FuriganaSegments),
					ActiveLocale:          p.ActiveLocale,
					Readings:              readings,
					ReadingMnemonic:       humarichtext.NewNullableDocDTO(p.ReadingMnemonic),
					ReadingMnemonicLocale: p.ReadingMnemonicLocale,
					ReadingMnemonicSource: string(p.ReadingMnemonicSource),
					UserReadingMnemonic:   humarichtext.NewNullableDocDTO(p.UserReadingMnemonic),
					Meanings:              meanings,
					Senses:                toVocabSenseRefDTOs(p.Senses),
					DeckNote:              humarichtext.NewNullableDocDTO(p.DeckNote),
					Kanji:                 toVocabKanjiChipRefDTOs(p.Kanji),
					ParentKanjiID:         p.ParentKanjiID,
					SourceCollectionID:    p.SourceCollectionID,
					SourceCollectionTitle: p.SourceCollectionTitle,
				},
			},
		}, nil
	default:
		return StudyCardDTO{}, fmt.Errorf("%w: unsupported card type %q", ErrIncompatibleCardPayload, c.CardType)
	}
}

func toComponentRefDTOs(refs []CardComponentRef) []CardComponentRefDTO {
	out := make([]CardComponentRefDTO, 0, len(refs))
	for _, r := range refs {
		out = append(out, CardComponentRefDTO{
			ComponentID: r.ComponentID,
			Kind:        string(r.Kind),
			Character:   r.Character,
			Slug:        r.Slug,
			DisplayName: r.DisplayName,
			Role:        r.Role,
			Position:    r.Position,
			SortOrder:   r.SortOrder,
		})
	}
	return out
}

func toFuriganaSegmentDTOs(in []FuriganaSegment) []StudyFuriganaSegmentDTO {
	out := make([]StudyFuriganaSegmentDTO, 0, len(in))
	for _, s := range in {
		out = append(out, StudyFuriganaSegmentDTO(s))
	}
	return out
}

func toVocabSenseRefDTOs(in []VocabSenseRef) []VocabSenseRefDTO {
	out := make([]VocabSenseRefDTO, 0, len(in))
	for _, s := range in {
		pos := make([]string, len(s.POS))
		copy(pos, s.POS)
		gl := make([]string, len(s.Glosses))
		copy(gl, s.Glosses)
		out = append(out, VocabSenseRefDTO{
			SortOrder: s.SortOrder,
			POS:       pos,
			Glosses:   gl,
		})
	}
	return out
}

func toVocabKanjiChipRefDTOs(in []VocabKanjiChipRef) []VocabKanjiChipRefDTO {
	out := make([]VocabKanjiChipRefDTO, 0, len(in))
	for _, k := range in {
		out = append(out, VocabKanjiChipRefDTO(k))
	}
	return out
}

func nonNilStrings(in []string) []string {
	out := make([]string, len(in))
	copy(out, in)
	return out
}
