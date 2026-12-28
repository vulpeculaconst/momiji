package study

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/vulpeculaconst/momiji/internal/server"
	"github.com/vulpeculaconst/momiji/internal/studycard/carddto"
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

// Shared card payload and leaf DTO aliases from internal/studycard/carddto.
// Preserving exact Go type names keeps Huma's OpenAPI schema component names unchanged.
type (
	MeaningItemDTO                = carddto.MeaningItemDTO
	ReadingItemDTO                = carddto.ReadingItemDTO
	CardComponentRefDTO           = carddto.CardComponentRefDTO
	StudyRadicalOriginKanjiRefDTO = carddto.StudyRadicalOriginKanjiRefDTO
	WritingReadingCueDTO          = carddto.WritingReadingCueDTO
	StudyFuriganaSegmentDTO       = carddto.StudyFuriganaSegmentDTO
	VocabSenseRefDTO              = carddto.VocabSenseRefDTO
	VocabKanjiChipRefDTO          = carddto.VocabKanjiChipRefDTO
	RadicalNamingPayloadDTO       = carddto.RadicalNamingPayloadDTO
	KanjiWritingPayloadDTO        = carddto.KanjiWritingPayloadDTO
	KanjiMeaningPayloadDTO        = carddto.KanjiMeaningPayloadDTO
	KanjiReadingPayloadDTO        = carddto.KanjiReadingPayloadDTO
	VocabMeaningPayloadDTO        = carddto.VocabMeaningPayloadDTO
	VocabReadingPayloadDTO        = carddto.VocabReadingPayloadDTO
)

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

// RadicalNamingCardDTO is the concrete StudyCardDTO variant for radical_naming cards.
type RadicalNamingCardDTO struct {
	StudyCardBaseDTO
	CardType string                  `json:"cardType" const:"radical_naming" doc:"Card type discriminator."`
	Payload  RadicalNamingPayloadDTO `json:"payload" doc:"Resolved radical naming card payload."`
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
		payload, err := carddto.ToRadicalNamingPayloadDTO(c.Payload)
		if err != nil {
			return StudyCardDTO{}, err
		}
		return StudyCardDTO{
			CardType: string(CardRadicalNaming),
			RadicalNaming: &RadicalNamingCardDTO{
				StudyCardBaseDTO: base,
				CardType:         string(CardRadicalNaming),
				Payload:          payload,
			},
		}, nil
	case CardKanjiWriting:
		payload, err := carddto.ToKanjiWritingPayloadDTO(c.Payload)
		if err != nil {
			return StudyCardDTO{}, err
		}
		return StudyCardDTO{
			CardType: string(CardKanjiWriting),
			KanjiWriting: &KanjiWritingCardDTO{
				StudyCardBaseDTO: base,
				CardType:         string(CardKanjiWriting),
				Payload:          payload,
			},
		}, nil
	case CardKanjiMeaning:
		payload, err := carddto.ToKanjiMeaningPayloadDTO(c.Payload)
		if err != nil {
			return StudyCardDTO{}, err
		}
		return StudyCardDTO{
			CardType: string(CardKanjiMeaning),
			KanjiMeaning: &KanjiMeaningCardDTO{
				StudyCardBaseDTO: base,
				CardType:         string(CardKanjiMeaning),
				Payload:          payload,
			},
		}, nil
	case CardKanjiReading:
		payload, err := carddto.ToKanjiReadingPayloadDTO(c.Payload)
		if err != nil {
			return StudyCardDTO{}, err
		}
		return StudyCardDTO{
			CardType: string(CardKanjiReading),
			KanjiReading: &KanjiReadingCardDTO{
				StudyCardBaseDTO: base,
				CardType:         string(CardKanjiReading),
				Payload:          payload,
			},
		}, nil
	case CardVocabMeaning:
		payload, err := carddto.ToVocabMeaningPayloadDTO(c.Payload)
		if err != nil {
			return StudyCardDTO{}, err
		}
		return StudyCardDTO{
			CardType: string(CardVocabMeaning),
			VocabMeaning: &VocabMeaningCardDTO{
				StudyCardBaseDTO: base,
				CardType:         string(CardVocabMeaning),
				Payload:          payload,
			},
		}, nil
	case CardVocabReading:
		payload, err := carddto.ToVocabReadingPayloadDTO(c.Payload)
		if err != nil {
			return StudyCardDTO{}, err
		}
		return StudyCardDTO{
			CardType: string(CardVocabReading),
			VocabReading: &VocabReadingCardDTO{
				StudyCardBaseDTO: base,
				CardType:         string(CardVocabReading),
				Payload:          payload,
			},
		}, nil
	default:
		return StudyCardDTO{}, fmt.Errorf("%w: unsupported card type %q", ErrIncompatibleCardPayload, c.CardType)
	}
}
