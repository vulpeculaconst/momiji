package overlays

import (
	"errors"
	"time"

	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/internal/server"
	"github.com/vulpeculaconst/momiji/pkg/apierr"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
	"github.com/vulpeculaconst/momiji/pkg/richtext/humarichtext"
)

// ReadingRuleDTO identifies a canonical kanji or vocab reading rule by its natural key.
type ReadingRuleDTO struct {
	ReadingType string `json:"readingType" enum:"on,kun,nanori,vocab" doc:"Reading classification (on, kun, nanori, or vocab)"`
	Reading     string `json:"reading" doc:"Kana reading stem"`
	Okurigana   string `json:"okurigana" doc:"Okurigana suffix (empty if none)"`
}

// CustomReadingDTO represents an overlay-added custom reading.
type CustomReadingDTO struct {
	ReadingType string `json:"readingType" enum:"on,kun,nanori,vocab" doc:"Reading classification (on, kun, nanori, or vocab)"`
	Reading     string `json:"reading" doc:"Kana reading stem"`
	Okurigana   string `json:"okurigana" doc:"Okurigana suffix (empty if none)"`
	IsPrimary   bool   `json:"isPrimary" doc:"Whether this reading is highlighted as primary"`
	SortOrder   int    `json:"sortOrder" minimum:"0" doc:"Display sort order"`
}

// MeaningRuleDTO identifies a canonical meaning rule by locale and normalized text.
type MeaningRuleDTO struct {
	Locale      string `json:"locale" enum:"en,de" doc:"Meaning locale (en or de)"`
	MeaningNorm string `json:"meaningNorm" doc:"Normalized lowercase meaning text"`
}

// ContentOverlayDTO is the shared content overlay shape used across personal overlays.
type ContentOverlayDTO struct {
	ReadingSelectionMode string                      `json:"readingSelectionMode" enum:"all_except_hidden,selected_only" doc:"How canonical readings are selected"`
	ReadingRules         []ReadingRuleDTO            `json:"readingRules" nullable:"false" doc:"Canonical reading rules (kanji and vocab only)"`
	CustomReadings       []CustomReadingDTO          `json:"customReadings" nullable:"false" doc:"Overlay-added custom readings (kanji and vocab only)"`
	MeaningSelectionMode string                      `json:"meaningSelectionMode" enum:"all_except_hidden,selected_only" doc:"How canonical meanings are selected"`
	MeaningRules         []MeaningRuleDTO            `json:"meaningRules" nullable:"false" doc:"Canonical meaning rules"`
	Synonyms             []string                    `json:"synonyms" nullable:"false" doc:"Custom synonyms"`
	MeaningMnemonic      humarichtext.NullableDocDTO `json:"meaningMnemonic" doc:"Meaning mnemonic (RichDoc v1 or null)"`
	ReadingMnemonic      humarichtext.NullableDocDTO `json:"readingMnemonic" doc:"Reading mnemonic (kanji and vocab only; RichDoc v1 or null)"`
	Note                 humarichtext.NullableDocDTO `json:"note" doc:"Study note (RichDoc v1 or null)"`
}

// OverlayDTO is the public HTTP JSON representation of a user's private overlay for a lexicon entry.
type OverlayDTO struct {
	EntryID   string `json:"entryId" doc:"Canonical lexicon entry public identifier"`
	EntryKind string `json:"entryKind" enum:"kanji,radical,vocab" doc:"Kind of canonical lexicon entry"`
	Exists    bool   `json:"exists" doc:"Whether a persisted overlay currently exists for this entry"`
	ContentOverlayDTO
	Bookmarked bool       `json:"bookmarked" doc:"Whether the entry is bookmarked"`
	Tags       []string   `json:"tags" nullable:"false" doc:"Personal organizational tags"`
	CreatedAt  *time.Time `json:"createdAt" nullable:"true" doc:"Creation timestamp in UTC ISO-8601 format (null when not saved)"`
	UpdatedAt  *time.Time `json:"updatedAt" nullable:"true" doc:"Last update timestamp in UTC ISO-8601 format (null when not saved)"`
}

// OverlayVocabSummaryDTO holds vocab-specific preview fields on an overlay entry summary.
type OverlayVocabSummaryDTO struct {
	DisplayForm    string `json:"displayForm" doc:"Display headword"`
	PrimaryReading string `json:"primaryReading" doc:"Primary kana reading"`
	IsCommon       bool   `json:"isCommon" doc:"Whether this is a common word"`
	UsuallyKana    bool   `json:"usuallyKana" doc:"Whether this word is usually written in kana"`
	FrequencyRank  *int   `json:"frequencyRank,omitempty" nullable:"true" doc:"Optional frequency rank"`
	JLPTLevel      *int   `json:"jlptLevel,omitempty" nullable:"true" doc:"JLPT level (1-5)"`
}

// OverlayEntrySummaryDTO is a concise canonical entry preview attached to overlay list items.
type OverlayEntrySummaryDTO struct {
	EntryID        string                  `json:"entryId" doc:"Canonical lexicon entry public identifier"`
	Kind           string                  `json:"kind" enum:"kanji,radical,vocab" doc:"Kind of canonical lexicon entry"`
	Character      *string                 `json:"character,omitempty" nullable:"true" doc:"Optional Unicode character"`
	Slug           *string                 `json:"slug,omitempty" nullable:"true" doc:"Optional ASCII slug (radicals only)"`
	DisplayName    string                  `json:"displayName" doc:"Locale-resolved display name, primary meaning, or headword"`
	PrimaryMeaning string                  `json:"primaryMeaning" doc:"Locale-resolved primary meaning, radical name, or primary gloss"`
	StrokeCount    *int                    `json:"strokeCount,omitempty" nullable:"true" doc:"Stroke count (kanji and radicals only)"`
	KangxiNumber   *int                    `json:"kangxiNumber,omitempty" nullable:"true" doc:"Kangxi radical number (1-214, radicals only)"`
	JLPTLevel      *int                    `json:"jlptLevel,omitempty" nullable:"true" doc:"JLPT level (1=N1 to 5=N5, kanji and vocab)"`
	JoyoGrade      *int                    `json:"joyoGrade,omitempty" nullable:"true" doc:"Joyo school grade (1-8, kanji only)"`
	JapaneseName   *string                 `json:"japaneseName,omitempty" nullable:"true" doc:"Japanese radical name (radicals only)"`
	Vocab          *OverlayVocabSummaryDTO `json:"vocab,omitempty" doc:"Vocabulary summary payload (vocab only)"`
}

// OverlayListItemDTO pairs a user's overlay with its canonical lexicon entry summary.
type OverlayListItemDTO struct {
	Entry OverlayEntrySummaryDTO `json:"entry" doc:"Canonical lexicon entry preview"`
	ContentOverlayDTO
	Bookmarked bool      `json:"bookmarked" doc:"Whether the entry is bookmarked"`
	Tags       []string  `json:"tags" nullable:"false" doc:"Personal organizational tags"`
	CreatedAt  time.Time `json:"createdAt" doc:"Creation timestamp in UTC ISO-8601 format"`
	UpdatedAt  time.Time `json:"updatedAt" doc:"Last update timestamp in UTC ISO-8601 format"`
}

// OverlayListDTO wraps a paginated list of user overlays.
type OverlayListDTO struct {
	Items      []OverlayListItemDTO `json:"items" nullable:"false" doc:"Matching overlays"`
	Total      int                  `json:"total" doc:"Total matching overlays across all pages"`
	NextCursor string               `json:"nextCursor,omitempty" doc:"Opaque cursor for fetching the next page"`
}

// OverlayTagCountDTO represents a distinct personal tag and its entry count.
type OverlayTagCountDTO struct {
	Tag   string `json:"tag" doc:"Personal tag display form"`
	Count int    `json:"count" doc:"Number of entries carrying this tag"`
}

// OverlayTagListDTO wraps the user's distinct personal tags.
type OverlayTagListDTO struct {
	Items []OverlayTagCountDTO `json:"items" nullable:"false" doc:"Distinct personal tags ordered by count descending"`
	Total int                  `json:"total" doc:"Total number of distinct personal tags"`
}

// OverlayBadgeDTO summarizes lightweight overlay indicators for lexicon grids and lists.
type OverlayBadgeDTO struct {
	EntryID              string   `json:"entryId" doc:"Canonical lexicon entry public identifier"`
	Bookmarked           bool     `json:"bookmarked" doc:"Whether the entry is bookmarked"`
	HasNote              bool     `json:"hasNote" doc:"Whether the entry has a personal note"`
	HasMnemonic          bool     `json:"hasMnemonic" doc:"Whether the entry has a personal meaning or reading mnemonic"`
	ReadingSelectionMode string   `json:"readingSelectionMode" enum:"all_except_hidden,selected_only" doc:"Canonical reading selection mode"`
	MeaningSelectionMode string   `json:"meaningSelectionMode" enum:"all_except_hidden,selected_only" doc:"Canonical meaning selection mode"`
	SynonymCount         int      `json:"synonymCount" doc:"Number of custom synonyms"`
	ReadingRuleCount     int      `json:"readingRuleCount" doc:"Number of canonical reading rules"`
	CustomReadingCount   int      `json:"customReadingCount" doc:"Number of custom readings"`
	MeaningRuleCount     int      `json:"meaningRuleCount" doc:"Number of canonical meaning rules"`
	Tags                 []string `json:"tags" nullable:"false" doc:"Personal tags attached to this entry"`
}

// OverlayBadgeListDTO wraps badge lookup results.
type OverlayBadgeListDTO struct {
	Items []OverlayBadgeDTO `json:"items" nullable:"false" doc:"Badges for requested entries that have an overlay"`
	Total int               `json:"total" doc:"Number of returned badge records"`
}

// ListOverlaysInput is the Huma request wrapper for GET /api/v1/me/overlays.
type ListOverlaysInput struct {
	Locale     string                     `query:"locale" default:"en" enum:"en,de" doc:"Display locale for canonical entry preview (de falls back to en)"`
	Kind       string                     `query:"kind" enum:"kanji,radical,vocab" doc:"Optional lexicon entry kind filter"`
	Bookmarked server.OptionalParam[bool] `query:"bookmarked" doc:"Optional bookmark status filter"`
	Tag        string                     `query:"tag" doc:"Optional personal tag filter (case-insensitive)"`
	Query      string                     `query:"q" maxLength:"128" doc:"Optional search across mnemonics, notes, synonyms, tags, and canonical characters/meanings"`
	Sort       string                     `query:"sort" default:"updated_desc" enum:"updated_desc,updated_asc" doc:"Sort order"`
	Limit      int                        `query:"limit" default:"24" minimum:"1" maximum:"100" doc:"Maximum items per page"`
	Cursor     string                     `query:"cursor" maxLength:"128" doc:"Opaque keyset pagination cursor"`
}

// ListOverlaysOutput is the Huma response for GET /api/v1/me/overlays.
type ListOverlaysOutput struct {
	Body OverlayListDTO
}

// GetOverlayInput is the Huma request wrapper for GET /api/v1/me/overlays/{entryId}.
type GetOverlayInput struct {
	EntryID string `path:"entryId" doc:"Canonical lexicon entry public identifier"`
}

// OverlayOutput is the Huma response for single-entry overlay read/write endpoints.
type OverlayOutput struct {
	Body OverlayDTO
}

// PutOverlayBody is the JSON request payload for PUT /api/v1/me/overlays/{entryId}.
type PutOverlayBody struct {
	ReadingSelectionMode string                     `json:"readingSelectionMode,omitempty" default:"all_except_hidden" enum:"all_except_hidden,selected_only" doc:"Canonical reading selection mode"`
	ReadingRules         []ReadingRuleDTO           `json:"readingRules,omitempty" nullable:"false" maxItems:"50" doc:"Canonical reading rules (kanji and vocab only, max 50)"`
	CustomReadings       []CustomReadingDTO         `json:"customReadings,omitempty" nullable:"false" maxItems:"20" doc:"Custom readings (kanji and vocab only, max 20)"`
	MeaningSelectionMode string                     `json:"meaningSelectionMode,omitempty" default:"all_except_hidden" enum:"all_except_hidden,selected_only" doc:"Canonical meaning selection mode"`
	MeaningRules         []MeaningRuleDTO           `json:"meaningRules,omitempty" nullable:"false" maxItems:"200" doc:"Canonical meaning rules (max 200)"`
	Synonyms             []string                   `json:"synonyms,omitempty" nullable:"false" maxItems:"20" doc:"Personal custom synonyms (max 20)"`
	MeaningMnemonic      humarichtext.OptionalInput `json:"meaningMnemonic,omitzero" doc:"Personal meaning mnemonic (RichDoc v1, plain string, or null; max 4000 visible characters)"`
	ReadingMnemonic      humarichtext.OptionalInput `json:"readingMnemonic,omitzero" doc:"Personal reading mnemonic (kanji and vocab only; RichDoc v1, plain string, or null; max 4000 visible characters)"`
	Note                 humarichtext.OptionalInput `json:"note,omitzero" doc:"Personal study note (RichDoc v1, plain string, or null; max 8000 visible characters)"`
	Bookmarked           bool                       `json:"bookmarked,omitempty" doc:"Whether the entry is bookmarked"`
	Tags                 []string                   `json:"tags,omitempty" nullable:"false" maxItems:"20" doc:"Personal organizational tags (max 20)"`
}

// PutOverlayInput is the Huma request wrapper for PUT /api/v1/me/overlays/{entryId}.
type PutOverlayInput struct {
	EntryID string `path:"entryId" doc:"Canonical lexicon entry public identifier"`
	Body    PutOverlayBody
}

// PatchOverlayBody is the JSON request payload for PATCH /api/v1/me/overlays/{entryId}.
type PatchOverlayBody struct {
	ReadingSelectionMode server.PatchValue[string]             `json:"readingSelectionMode,omitzero" enum:"all_except_hidden,selected_only" doc:"Canonical reading selection mode"`
	ReadingRules         server.PatchValue[[]ReadingRuleDTO]   `json:"readingRules,omitzero" maxItems:"50" doc:"Atomic replacement list of canonical reading rules (kanji and vocab only, max 50)"`
	CustomReadings       server.PatchValue[[]CustomReadingDTO] `json:"customReadings,omitzero" maxItems:"20" doc:"Atomic replacement list of custom readings (kanji and vocab only, max 20)"`
	MeaningSelectionMode server.PatchValue[string]             `json:"meaningSelectionMode,omitzero" enum:"all_except_hidden,selected_only" doc:"Canonical meaning selection mode"`
	MeaningRules         server.PatchValue[[]MeaningRuleDTO]   `json:"meaningRules,omitzero" maxItems:"200" doc:"Atomic replacement list of canonical meaning rules (max 200)"`
	Synonyms             server.PatchValue[[]string]           `json:"synonyms,omitzero" maxItems:"20" doc:"Atomic replacement list of custom synonyms (max 20)"`
	MeaningMnemonic      humarichtext.OptionalInput            `json:"meaningMnemonic,omitzero" doc:"Personal meaning mnemonic (RichDoc v1, plain string, or null; max 4000 visible characters)"`
	ReadingMnemonic      humarichtext.OptionalInput            `json:"readingMnemonic,omitzero" doc:"Personal reading mnemonic (kanji and vocab only; RichDoc v1, plain string, or null; max 4000 visible characters)"`
	Note                 humarichtext.OptionalInput            `json:"note,omitzero" doc:"Personal study note (RichDoc v1, plain string, or null; max 8000 visible characters)"`
	Bookmarked           server.PatchValue[bool]               `json:"bookmarked,omitzero" doc:"Whether the entry is bookmarked"`
	Tags                 server.PatchValue[[]string]           `json:"tags,omitzero" maxItems:"20" doc:"Atomic replacement list of personal tags (max 20)"`
}

// PatchOverlayInput is the Huma request wrapper for PATCH /api/v1/me/overlays/{entryId}.
type PatchOverlayInput struct {
	EntryID string `path:"entryId" doc:"Canonical lexicon entry public identifier"`
	Body    PatchOverlayBody
}

// DeleteOverlayInput is the Huma request wrapper for DELETE /api/v1/me/overlays/{entryId}.
type DeleteOverlayInput struct {
	EntryID string `path:"entryId" doc:"Canonical lexicon entry public identifier"`
}

// DeleteOverlayOutput is the Huma 204 No Content response for DELETE /api/v1/me/overlays/{entryId}.
type DeleteOverlayOutput struct{}

// ListOverlayTagsOutput is the Huma response for GET /api/v1/me/overlay-tags.
type ListOverlayTagsOutput struct {
	Body OverlayTagListDTO
}

// LookupOverlayBadgesBody is the JSON request payload for POST /api/v1/me/overlays/lookup.
type LookupOverlayBadgesBody struct {
	EntryIDs []string `json:"entryIds" nullable:"false" minItems:"1" maxItems:"100" doc:"Canonical lexicon entry public identifiers (1-100)"`
}

// LookupOverlayBadgesInput is the Huma request wrapper for POST /api/v1/me/overlays/lookup.
type LookupOverlayBadgesInput struct {
	Body LookupOverlayBadgesBody
}

// LookupOverlayBadgesOutput is the Huma response for POST /api/v1/me/overlays/lookup.
type LookupOverlayBadgesOutput struct {
	Body OverlayBadgeListDTO
}

// --- Domain <-> DTO Mappers ---

func toListFilter(in *ListOverlaysInput) ListFilter {
	f := ListFilter{
		Locale: in.Locale,
		Tag:    in.Tag,
		Query:  in.Query,
		Sort:   SortBy(in.Sort),
		Limit:  in.Limit,
		Cursor: in.Cursor,
	}
	if in.Kind != "" {
		k := entryoverlay.EntryKind(in.Kind)
		f.EntryKind = &k
	}
	if in.Bookmarked.IsSet {
		v := in.Bookmarked.Value
		f.Bookmarked = &v
	}
	return f
}

func parseOptionalRichDoc(field string, in humarichtext.OptionalInput, limits richtext.Limits) (*richtext.Document, []apierr.ValidationIssue) {
	if !in.Set || in.Null {
		return nil, nil
	}
	doc, err := in.Parse(limits)
	if err == nil {
		return doc, nil
	}
	if ve, ok := errors.AsType[*richtext.ValidationError](err); ok {
		issues := make([]apierr.ValidationIssue, 0, len(ve.Issues))
		for _, iss := range ve.Issues {
			issues = append(issues, apierr.ValidationIssue{
				Field:  field,
				Code:   iss.Code,
				Params: iss.Params,
			})
		}
		return nil, issues
	}
	return nil, []apierr.ValidationIssue{{
		Field: field,
		Code:  richtext.CodeInvalidJSON,
	}}
}

func toPutInput(b PutOverlayBody) (PutInput, []apierr.ValidationIssue) {
	var issues []apierr.ValidationIssue
	mm, mmIssues := parseOptionalRichDoc("meaningMnemonic", b.MeaningMnemonic, richtext.LimitsMnemonic)
	issues = append(issues, mmIssues...)
	rm, rmIssues := parseOptionalRichDoc("readingMnemonic", b.ReadingMnemonic, richtext.LimitsMnemonic)
	issues = append(issues, rmIssues...)
	note, noteIssues := parseOptionalRichDoc("note", b.Note, richtext.LimitsNote)
	issues = append(issues, noteIssues...)
	if len(issues) > 0 {
		return PutInput{}, issues
	}
	return PutInput{
		Content: entryoverlay.ContentOverlay{
			ReadingSelectionMode: entryoverlay.SelectionMode(b.ReadingSelectionMode),
			ReadingRules:         toDomainReadingRules(b.ReadingRules),
			CustomReadings:       toDomainCustomReadings(b.CustomReadings),
			MeaningSelectionMode: entryoverlay.SelectionMode(b.MeaningSelectionMode),
			MeaningRules:         toDomainMeaningRules(b.MeaningRules),
			Synonyms:             b.Synonyms,
			MeaningMnemonic:      mm,
			ReadingMnemonic:      rm,
			Note:                 note,
		},
		Bookmarked: b.Bookmarked,
		Tags:       b.Tags,
	}, nil
}

func toPatchInput(b PatchOverlayBody) (PatchInput, []apierr.ValidationIssue) {
	var issues []apierr.ValidationIssue
	mm, mmIssues := parseOptionalRichDoc("meaningMnemonic", b.MeaningMnemonic, richtext.LimitsMnemonic)
	issues = append(issues, mmIssues...)
	rm, rmIssues := parseOptionalRichDoc("readingMnemonic", b.ReadingMnemonic, richtext.LimitsMnemonic)
	issues = append(issues, rmIssues...)
	note, noteIssues := parseOptionalRichDoc("note", b.Note, richtext.LimitsNote)
	issues = append(issues, noteIssues...)
	if len(issues) > 0 {
		return PatchInput{}, issues
	}
	in := PatchInput{
		HasReadingSelectionMode: b.ReadingSelectionMode.Set,
		ReadingSelectionMode:    entryoverlay.SelectionMode(b.ReadingSelectionMode.Value),
		HasReadingRules:         b.ReadingRules.Set,
		HasCustomReadings:       b.CustomReadings.Set,
		HasMeaningSelectionMode: b.MeaningSelectionMode.Set,
		MeaningSelectionMode:    entryoverlay.SelectionMode(b.MeaningSelectionMode.Value),
		HasMeaningRules:         b.MeaningRules.Set,
		HasSynonyms:             b.Synonyms.Set,
		Synonyms:                b.Synonyms.Value,
		HasMeaningMnemonic:      b.MeaningMnemonic.Set,
		MeaningMnemonic:         mm,
		HasReadingMnemonic:      b.ReadingMnemonic.Set,
		ReadingMnemonic:         rm,
		HasNote:                 b.Note.Set,
		Note:                    note,
		HasBookmarked:           b.Bookmarked.Set,
		Bookmarked:              b.Bookmarked.Value,
		HasTags:                 b.Tags.Set,
		Tags:                    b.Tags.Value,
	}
	if b.ReadingRules.Set {
		in.ReadingRules = toDomainReadingRules(b.ReadingRules.Value)
	}
	if b.CustomReadings.Set {
		in.CustomReadings = toDomainCustomReadings(b.CustomReadings.Value)
	}
	if b.MeaningRules.Set {
		in.MeaningRules = toDomainMeaningRules(b.MeaningRules.Value)
	}
	return in, nil
}

func toDomainReadingRules(raw []ReadingRuleDTO) []entryoverlay.ReadingKey {
	out := make([]entryoverlay.ReadingKey, 0, len(raw))
	for _, r := range raw {
		out = append(out, entryoverlay.ReadingKey{
			ReadingType: entryoverlay.ReadingType(r.ReadingType),
			Reading:     r.Reading,
			Okurigana:   r.Okurigana,
		})
	}
	return out
}

func toDomainCustomReadings(raw []CustomReadingDTO) []entryoverlay.CustomReading {
	out := make([]entryoverlay.CustomReading, 0, len(raw))
	for _, r := range raw {
		out = append(out, entryoverlay.CustomReading{
			ReadingType: entryoverlay.ReadingType(r.ReadingType),
			Reading:     r.Reading,
			Okurigana:   r.Okurigana,
			IsPrimary:   r.IsPrimary,
			SortOrder:   r.SortOrder,
		})
	}
	return out
}

func toDomainMeaningRules(raw []MeaningRuleDTO) []entryoverlay.MeaningRule {
	out := make([]entryoverlay.MeaningRule, 0, len(raw))
	for _, m := range raw {
		out = append(out, entryoverlay.MeaningRule{
			Locale:      m.Locale,
			MeaningNorm: m.MeaningNorm,
		})
	}
	return out
}

func toContentOverlayDTO(c entryoverlay.ContentOverlay) ContentOverlayDTO {
	rMode := c.ReadingSelectionMode
	if rMode == "" {
		rMode = entryoverlay.SelectionAllExceptHidden
	}
	mMode := c.MeaningSelectionMode
	if mMode == "" {
		mMode = entryoverlay.SelectionAllExceptHidden
	}
	readingRules := make([]ReadingRuleDTO, 0, len(c.ReadingRules))
	for _, rr := range c.ReadingRules {
		readingRules = append(readingRules, ReadingRuleDTO{
			ReadingType: string(rr.ReadingType),
			Reading:     rr.Reading,
			Okurigana:   rr.Okurigana,
		})
	}
	customReadings := make([]CustomReadingDTO, 0, len(c.CustomReadings))
	for _, cr := range c.CustomReadings {
		customReadings = append(customReadings, CustomReadingDTO{
			ReadingType: string(cr.ReadingType),
			Reading:     cr.Reading,
			Okurigana:   cr.Okurigana,
			IsPrimary:   cr.IsPrimary,
			SortOrder:   cr.SortOrder,
		})
	}
	meaningRules := make([]MeaningRuleDTO, 0, len(c.MeaningRules))
	for _, mr := range c.MeaningRules {
		meaningRules = append(meaningRules, MeaningRuleDTO{
			Locale:      mr.Locale,
			MeaningNorm: mr.MeaningNorm,
		})
	}
	syns := make([]string, 0, len(c.Synonyms))
	syns = append(syns, c.Synonyms...)
	return ContentOverlayDTO{
		ReadingSelectionMode: string(rMode),
		ReadingRules:         readingRules,
		CustomReadings:       customReadings,
		MeaningSelectionMode: string(mMode),
		MeaningRules:         meaningRules,
		Synonyms:             syns,
		MeaningMnemonic:      humarichtext.NewNullableDocDTO(c.MeaningMnemonic),
		ReadingMnemonic:      humarichtext.NewNullableDocDTO(c.ReadingMnemonic),
		Note:                 humarichtext.NewNullableDocDTO(c.Note),
	}
}

func toOverlayDTO(o Overlay) OverlayDTO {
	tags := make([]string, 0, len(o.Tags))
	tags = append(tags, o.Tags...)
	return OverlayDTO{
		EntryID:           o.EntryID,
		EntryKind:         string(o.EntryKind),
		Exists:            o.Exists,
		ContentOverlayDTO: toContentOverlayDTO(o.Content),
		Bookmarked:        o.Bookmarked,
		Tags:              tags,
		CreatedAt:         o.CreatedAt,
		UpdatedAt:         o.UpdatedAt,
	}
}

func toEntrySummaryDTO(s EntrySummary) OverlayEntrySummaryDTO {
	var vocabDTO *OverlayVocabSummaryDTO
	if s.Vocab != nil {
		vocabDTO = &OverlayVocabSummaryDTO{
			DisplayForm:    s.Vocab.DisplayForm,
			PrimaryReading: s.Vocab.PrimaryReading,
			IsCommon:       s.Vocab.IsCommon,
			UsuallyKana:    s.Vocab.UsuallyKana,
			FrequencyRank:  s.Vocab.FrequencyRank,
			JLPTLevel:      s.Vocab.JLPTLevel,
		}
	}
	return OverlayEntrySummaryDTO{
		EntryID:        s.EntryID,
		Kind:           string(s.Kind),
		Character:      s.Character,
		Slug:           s.Slug,
		DisplayName:    s.DisplayName,
		PrimaryMeaning: s.PrimaryMeaning,
		StrokeCount:    s.StrokeCount,
		KangxiNumber:   s.KangxiNumber,
		JLPTLevel:      s.JLPTLevel,
		JoyoGrade:      s.JoyoGrade,
		JapaneseName:   s.JapaneseName,
		Vocab:          vocabDTO,
	}
}

func toOverlayListDTO(res ListResult) OverlayListDTO {
	items := make([]OverlayListItemDTO, 0, len(res.Items))
	for _, item := range res.Items {
		tags := make([]string, 0, len(item.Tags))
		tags = append(tags, item.Tags...)
		items = append(items, OverlayListItemDTO{
			Entry:             toEntrySummaryDTO(item.Entry),
			ContentOverlayDTO: toContentOverlayDTO(item.Content),
			Bookmarked:        item.Bookmarked,
			Tags:              tags,
			CreatedAt:         item.CreatedAt,
			UpdatedAt:         item.UpdatedAt,
		})
	}
	return OverlayListDTO{
		Items:      items,
		Total:      res.Total,
		NextCursor: res.NextCursor,
	}
}

func toOverlayTagListDTO(tags []TagCount) OverlayTagListDTO {
	items := make([]OverlayTagCountDTO, 0, len(tags))
	for _, t := range tags {
		items = append(items, OverlayTagCountDTO(t))
	}
	return OverlayTagListDTO{
		Items: items,
		Total: len(items),
	}
}

func toOverlayBadgeListDTO(badges []OverlayBadge) OverlayBadgeListDTO {
	items := make([]OverlayBadgeDTO, 0, len(badges))
	for _, b := range badges {
		tags := make([]string, 0, len(b.Tags))
		tags = append(tags, b.Tags...)
		items = append(items, OverlayBadgeDTO{
			EntryID:              b.EntryID,
			Bookmarked:           b.Bookmarked,
			HasNote:              b.HasNote,
			HasMnemonic:          b.HasMnemonic,
			ReadingSelectionMode: string(b.ReadingSelectionMode),
			MeaningSelectionMode: string(b.MeaningSelectionMode),
			SynonymCount:         b.SynonymCount,
			ReadingRuleCount:     b.ReadingRuleCount,
			CustomReadingCount:   b.CustomReadingCount,
			MeaningRuleCount:     b.MeaningRuleCount,
			Tags:                 tags,
		})
	}
	return OverlayBadgeListDTO{
		Items: items,
		Total: len(items),
	}
}
