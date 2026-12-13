package overlays

import (
	"time"

	"github.com/vulpeculaconst/momiji/internal/server"
)

// OverlayReadingRefDTO identifies a canonical kanji reading by its natural key.
type OverlayReadingRefDTO struct {
	Type      string `json:"type" enum:"on,kun,nanori" doc:"Reading classification (on, kun, or nanori)"`
	Reading   string `json:"reading" doc:"Kana reading stem"`
	Okurigana string `json:"okurigana" doc:"Okurigana suffix (empty if none)"`
}

// OverlayDTO is the public HTTP JSON representation of a user's private overlay for a lexicon entry.
type OverlayDTO struct {
	EntryID         string                 `json:"entryId" doc:"Canonical lexicon entry public identifier"`
	EntryKind       string                 `json:"entryKind" enum:"kanji,radical" doc:"Kind of canonical lexicon entry"`
	Exists          bool                   `json:"exists" doc:"Whether a persisted overlay currently exists for this entry"`
	MeaningMnemonic string                 `json:"meaningMnemonic" doc:"Personal meaning mnemonic"`
	ReadingMnemonic string                 `json:"readingMnemonic" doc:"Personal reading mnemonic (kanji only)"`
	PersonalNote    string                 `json:"personalNote" doc:"Personal study note"`
	Bookmarked      bool                   `json:"bookmarked" doc:"Whether the entry is bookmarked"`
	Synonyms        []string               `json:"synonyms" nullable:"false" doc:"Personal custom synonyms"`
	Tags            []string               `json:"tags" nullable:"false" doc:"Personal organizational tags"`
	HiddenReadings  []OverlayReadingRefDTO `json:"hiddenReadings" nullable:"false" doc:"Hidden canonical readings (kanji only)"`
	CreatedAt       *time.Time             `json:"createdAt" nullable:"true" doc:"Creation timestamp in UTC ISO-8601 format (null when not saved)"`
	UpdatedAt       *time.Time             `json:"updatedAt" nullable:"true" doc:"Last update timestamp in UTC ISO-8601 format (null when not saved)"`
}

// OverlayEntrySummaryDTO is a concise canonical entry preview attached to overlay list items.
type OverlayEntrySummaryDTO struct {
	EntryID        string  `json:"entryId" doc:"Canonical lexicon entry public identifier"`
	Kind           string  `json:"kind" enum:"kanji,radical" doc:"Kind of canonical lexicon entry"`
	Character      *string `json:"character,omitempty" nullable:"true" doc:"Optional Unicode character"`
	Slug           *string `json:"slug,omitempty" nullable:"true" doc:"Optional ASCII slug (radicals only)"`
	DisplayName    string  `json:"displayName" doc:"Locale-resolved display name or primary meaning"`
	PrimaryMeaning string  `json:"primaryMeaning" doc:"Locale-resolved primary meaning or radical name"`
	StrokeCount    *int    `json:"strokeCount,omitempty" nullable:"true" doc:"Stroke count"`
	KangxiNumber   *int    `json:"kangxiNumber,omitempty" nullable:"true" doc:"Kangxi radical number (1-214, radicals only)"`
	JLPTLevel      *int    `json:"jlptLevel,omitempty" nullable:"true" doc:"JLPT level (1=N1 to 5=N5, kanji only)"`
	JoyoGrade      *int    `json:"joyoGrade,omitempty" nullable:"true" doc:"Joyo school grade (1-8, kanji only)"`
	JapaneseName   *string `json:"japaneseName,omitempty" nullable:"true" doc:"Japanese radical name (radicals only)"`
}

// OverlayListItemDTO pairs a user's overlay with its canonical lexicon entry summary.
type OverlayListItemDTO struct {
	Entry           OverlayEntrySummaryDTO `json:"entry" doc:"Canonical lexicon entry preview"`
	MeaningMnemonic string                 `json:"meaningMnemonic" doc:"Personal meaning mnemonic"`
	ReadingMnemonic string                 `json:"readingMnemonic" doc:"Personal reading mnemonic"`
	PersonalNote    string                 `json:"personalNote" doc:"Personal study note"`
	Bookmarked      bool                   `json:"bookmarked" doc:"Whether the entry is bookmarked"`
	Synonyms        []string               `json:"synonyms" nullable:"false" doc:"Personal custom synonyms"`
	Tags            []string               `json:"tags" nullable:"false" doc:"Personal organizational tags"`
	HiddenReadings  []OverlayReadingRefDTO `json:"hiddenReadings" nullable:"false" doc:"Hidden canonical readings"`
	CreatedAt       time.Time              `json:"createdAt" doc:"Creation timestamp in UTC ISO-8601 format"`
	UpdatedAt       time.Time              `json:"updatedAt" doc:"Last update timestamp in UTC ISO-8601 format"`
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
	EntryID            string   `json:"entryId" doc:"Canonical lexicon entry public identifier"`
	Bookmarked         bool     `json:"bookmarked" doc:"Whether the entry is bookmarked"`
	HasNote            bool     `json:"hasNote" doc:"Whether the entry has a personal note"`
	HasMnemonic        bool     `json:"hasMnemonic" doc:"Whether the entry has a personal meaning or reading mnemonic"`
	SynonymCount       int      `json:"synonymCount" doc:"Number of custom synonyms"`
	HiddenReadingCount int      `json:"hiddenReadingCount" doc:"Number of hidden canonical readings"`
	Tags               []string `json:"tags" nullable:"false" doc:"Personal tags attached to this entry"`
}

// OverlayBadgeListDTO wraps badge lookup results.
type OverlayBadgeListDTO struct {
	Items []OverlayBadgeDTO `json:"items" nullable:"false" doc:"Badges for requested entries that have an overlay"`
	Total int               `json:"total" doc:"Number of returned badge records"`
}

// ListOverlaysInput is the Huma request wrapper for GET /api/v1/me/overlays.
type ListOverlaysInput struct {
	Locale     string                     `query:"locale" default:"en" enum:"en,de" doc:"Display locale for canonical entry preview (de falls back to en)"`
	Kind       string                     `query:"kind" enum:"kanji,radical" doc:"Optional lexicon entry kind filter"`
	Bookmarked server.OptionalParam[bool] `query:"bookmarked" doc:"Optional bookmark status filter"`
	Tag        string                     `query:"tag" doc:"Optional personal tag filter (case-insensitive)"`
	Query      string                     `query:"q" doc:"Optional search across mnemonics, notes, synonyms, tags, and canonical characters/meanings"`
	Sort       string                     `query:"sort" default:"updated_desc" enum:"updated_desc,updated_asc" doc:"Sort order"`
	Limit      int                        `query:"limit" default:"24" minimum:"1" maximum:"100" doc:"Maximum items per page"`
	Cursor     string                     `query:"cursor" doc:"Opaque keyset pagination cursor"`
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
	MeaningMnemonic string                 `json:"meaningMnemonic,omitempty" doc:"Personal meaning mnemonic (max 4000 characters)"`
	ReadingMnemonic string                 `json:"readingMnemonic,omitempty" doc:"Personal reading mnemonic (kanji only, max 4000 characters)"`
	PersonalNote    string                 `json:"personalNote,omitempty" doc:"Personal study note (max 8000 characters)"`
	Bookmarked      bool                   `json:"bookmarked,omitempty" doc:"Whether the entry is bookmarked"`
	Synonyms        []string               `json:"synonyms,omitempty" nullable:"false" doc:"Personal custom synonyms (max 20)"`
	Tags            []string               `json:"tags,omitempty" nullable:"false" doc:"Personal organizational tags (max 20)"`
	HiddenReadings  []OverlayReadingRefDTO `json:"hiddenReadings,omitempty" nullable:"false" doc:"Hidden canonical readings (kanji only, max 50)"`
}

// PutOverlayInput is the Huma request wrapper for PUT /api/v1/me/overlays/{entryId}.
type PutOverlayInput struct {
	EntryID string `path:"entryId" doc:"Canonical lexicon entry public identifier"`
	Body    PutOverlayBody
}

// PatchOverlayBody is the JSON request payload for PATCH /api/v1/me/overlays/{entryId}.
type PatchOverlayBody struct {
	MeaningMnemonic server.PatchValue[string]                 `json:"meaningMnemonic,omitzero" doc:"Personal meaning mnemonic (max 4000 characters)"`
	ReadingMnemonic server.PatchValue[string]                 `json:"readingMnemonic,omitzero" doc:"Personal reading mnemonic (kanji only, max 4000 characters)"`
	PersonalNote    server.PatchValue[string]                 `json:"personalNote,omitzero" doc:"Personal study note (max 8000 characters)"`
	Bookmarked      server.PatchValue[bool]                   `json:"bookmarked,omitzero" doc:"Whether the entry is bookmarked"`
	Synonyms        server.PatchValue[[]string]               `json:"synonyms,omitzero" doc:"Atomic replacement list of custom synonyms (max 20)"`
	Tags            server.PatchValue[[]string]               `json:"tags,omitzero" doc:"Atomic replacement list of personal tags (max 20)"`
	HiddenReadings  server.PatchValue[[]OverlayReadingRefDTO] `json:"hiddenReadings,omitzero" doc:"Atomic replacement list of hidden canonical readings (kanji only, max 50)"`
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
	EntryIDs []string `json:"entryIds" nullable:"false" doc:"Canonical lexicon entry public identifiers (1-100)"`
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
		k := EntryKind(in.Kind)
		f.EntryKind = &k
	}
	if in.Bookmarked.IsSet {
		v := in.Bookmarked.Value
		f.Bookmarked = &v
	}
	return f
}

func toPutInput(b PutOverlayBody) PutInput {
	return PutInput{
		MeaningMnemonic: b.MeaningMnemonic,
		ReadingMnemonic: b.ReadingMnemonic,
		PersonalNote:    b.PersonalNote,
		Bookmarked:      b.Bookmarked,
		Synonyms:        b.Synonyms,
		Tags:            b.Tags,
		HiddenReadings:  toDomainHiddenReadings(b.HiddenReadings),
	}
}

func toPatchInput(b PatchOverlayBody) PatchInput {
	in := PatchInput{
		HasMeaningMnemonic: b.MeaningMnemonic.Set,
		MeaningMnemonic:    b.MeaningMnemonic.Value,
		HasReadingMnemonic: b.ReadingMnemonic.Set,
		ReadingMnemonic:    b.ReadingMnemonic.Value,
		HasPersonalNote:    b.PersonalNote.Set,
		PersonalNote:       b.PersonalNote.Value,
		HasBookmarked:      b.Bookmarked.Set,
		Bookmarked:         b.Bookmarked.Value,
		HasCustomSynonyms:  b.Synonyms.Set,
		CustomSynonyms:     b.Synonyms.Value,
		HasTags:            b.Tags.Set,
		Tags:               b.Tags.Value,
		HasHiddenReadings:  b.HiddenReadings.Set,
	}
	if b.HiddenReadings.Set {
		in.HiddenReadings = toDomainHiddenReadings(b.HiddenReadings.Value)
	}
	return in
}

func toDomainHiddenReadings(raw []OverlayReadingRefDTO) []HiddenReading {
	out := make([]HiddenReading, 0, len(raw))
	for _, r := range raw {
		out = append(out, HiddenReading{
			Type:      ReadingType(r.Type),
			Reading:   r.Reading,
			Okurigana: r.Okurigana,
		})
	}
	return out
}

func toOverlayDTO(o Overlay) OverlayDTO {
	syns := o.Synonyms
	if syns == nil {
		syns = make([]string, 0)
	}
	tags := o.Tags
	if tags == nil {
		tags = make([]string, 0)
	}
	return OverlayDTO{
		EntryID:         o.EntryID,
		EntryKind:       string(o.EntryKind),
		Exists:          o.Exists,
		MeaningMnemonic: o.MeaningMnemonic,
		ReadingMnemonic: o.ReadingMnemonic,
		PersonalNote:    o.PersonalNote,
		Bookmarked:      o.Bookmarked,
		Synonyms:        syns,
		Tags:            tags,
		HiddenReadings:  toHiddenReadingDTOs(o.HiddenReadings),
		CreatedAt:       o.CreatedAt,
		UpdatedAt:       o.UpdatedAt,
	}
}

func toHiddenReadingDTOs(hrs []HiddenReading) []OverlayReadingRefDTO {
	out := make([]OverlayReadingRefDTO, 0, len(hrs))
	for _, hr := range hrs {
		out = append(out, OverlayReadingRefDTO{
			Type:      string(hr.Type),
			Reading:   hr.Reading,
			Okurigana: hr.Okurigana,
		})
	}
	return out
}

func toEntrySummaryDTO(s EntrySummary) OverlayEntrySummaryDTO {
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
	}
}

func toOverlayListDTO(res ListResult) OverlayListDTO {
	items := make([]OverlayListItemDTO, 0, len(res.Items))
	for _, item := range res.Items {
		syns := item.Synonyms
		if syns == nil {
			syns = make([]string, 0)
		}
		tags := item.Tags
		if tags == nil {
			tags = make([]string, 0)
		}
		items = append(items, OverlayListItemDTO{
			Entry:           toEntrySummaryDTO(item.Entry),
			MeaningMnemonic: item.MeaningMnemonic,
			ReadingMnemonic: item.ReadingMnemonic,
			PersonalNote:    item.PersonalNote,
			Bookmarked:      item.Bookmarked,
			Synonyms:        syns,
			Tags:            tags,
			HiddenReadings:  toHiddenReadingDTOs(item.HiddenReadings),
			CreatedAt:       item.CreatedAt,
			UpdatedAt:       item.UpdatedAt,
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
		tags := b.Tags
		if tags == nil {
			tags = make([]string, 0)
		}
		items = append(items, OverlayBadgeDTO{
			EntryID:            b.EntryID,
			Bookmarked:         b.Bookmarked,
			HasNote:            b.HasNote,
			HasMnemonic:        b.HasMnemonic,
			SynonymCount:       b.SynonymCount,
			HiddenReadingCount: b.HiddenReadingCount,
			Tags:               tags,
		})
	}
	return OverlayBadgeListDTO{
		Items: items,
		Total: len(items),
	}
}
