package kanji

import (
	"errors"
	"slices"
	"time"

	"github.com/vulpeculaconst/momiji/internal/server"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
	"github.com/vulpeculaconst/momiji/pkg/richtext/humarichtext"
)

// KanjiReadingDTO is the public HTTP JSON representation of a kanji reading.
type KanjiReadingDTO struct {
	Type      string `json:"type" enum:"on,kun,nanori" doc:"Reading classification (on, kun, or nanori)"`
	Reading   string `json:"reading" doc:"Kana reading stem"`
	Okurigana string `json:"okurigana" doc:"Okurigana suffix (empty if none)"`
	IsPrimary bool   `json:"isPrimary" doc:"Whether this is a primary reading"`
	IsJoyo    bool   `json:"isJoyo" doc:"Whether this is an official Joyo reading"`
	SortOrder int    `json:"sortOrder" doc:"Display sort order"`
}

// KanjiReadingInputDTO is the request payload for a kanji reading.
type KanjiReadingInputDTO struct {
	Type      string `json:"type" enum:"on,kun,nanori" doc:"Reading classification (on, kun, or nanori)"`
	Reading   string `json:"reading" doc:"Kana reading stem"`
	Okurigana string `json:"okurigana,omitempty" doc:"Optional okurigana suffix"`
	IsPrimary bool   `json:"isPrimary,omitempty" doc:"Whether this is a primary reading"`
	IsJoyo    *bool  `json:"isJoyo,omitempty" doc:"Whether this is an official Joyo reading (defaults to true)"`
	SortOrder int    `json:"sortOrder,omitempty" minimum:"0" doc:"Display sort order (non-negative)"`
}

// KanjiMeaningDTO is the public HTTP JSON representation of a localized kanji meaning.
type KanjiMeaningDTO struct {
	Text      string `json:"text" doc:"Localized kanji meaning"`
	IsPrimary bool   `json:"isPrimary" doc:"Whether this is a primary meaning"`
	SortOrder int    `json:"sortOrder" doc:"Display sort order"`
}

// KanjiMeaningInputDTO is the request payload for a localized kanji meaning.
type KanjiMeaningInputDTO struct {
	Text      string `json:"text" doc:"Localized kanji meaning"`
	IsPrimary bool   `json:"isPrimary,omitempty" doc:"Whether this is a primary meaning"`
	SortOrder int    `json:"sortOrder,omitempty" minimum:"0" doc:"Display sort order (non-negative)"`
}

// KanjiTranslationDTO is the public HTTP JSON representation of a kanji's localized content.
type KanjiTranslationDTO struct {
	Locale          string                      `json:"locale" enum:"en,de" doc:"Locale code"`
	Meanings        []KanjiMeaningDTO           `json:"meanings" nullable:"false" doc:"Localized meanings"`
	MeaningMnemonic humarichtext.NullableDocDTO `json:"meaningMnemonic" doc:"Meaning mnemonic (RichDoc v1 or null)"`
	ReadingMnemonic humarichtext.NullableDocDTO `json:"readingMnemonic" doc:"Reading mnemonic (RichDoc v1 or null)"`
	EtymologyNote   humarichtext.NullableDocDTO `json:"etymologyNote" doc:"Etymology note (RichDoc v1 or null)"`
}

// KanjiTranslationInputDTO is the request payload for a single locale's meanings and notes.
type KanjiTranslationInputDTO struct {
	Meanings        []KanjiMeaningInputDTO     `json:"meanings" nullable:"false" doc:"Localized meanings"`
	MeaningMnemonic humarichtext.OptionalInput `json:"meaningMnemonic,omitzero" doc:"Optional meaning mnemonic (RichDoc v1, plain string, or null)"`
	ReadingMnemonic humarichtext.OptionalInput `json:"readingMnemonic,omitzero" doc:"Optional reading mnemonic (RichDoc v1, plain string, or null)"`
	EtymologyNote   humarichtext.OptionalInput `json:"etymologyNote,omitzero" doc:"Optional etymology note (RichDoc v1, plain string, or null)"`
}

// KanjiTagDTO is the public HTTP JSON representation of a key-value lexicon tag.
type KanjiTagDTO struct {
	Key   string `json:"key" doc:"Tag key (1-64 characters after trimming)"`
	Value string `json:"value" doc:"Tag value (0-128 characters after trimming)"`
}

// KangxiRadicalRefDTO is the resolved summary of a kanji's traditional Kangxi radical.
type KangxiRadicalRefDTO struct {
	ID           string  `json:"id" doc:"Public radical identifier"`
	Slug         string  `json:"slug" doc:"Radical ASCII slug"`
	Character    *string `json:"character,omitempty" nullable:"true" doc:"Optional Unicode character"`
	KangxiNumber *int    `json:"kangxiNumber,omitempty" nullable:"true" doc:"Optional Kangxi radical number (1-214)"`
	Name         string  `json:"name" doc:"Locale-resolved radical name"`
}

// DerivedRadicalRefDTO is the resolved summary of a radical derived from this kanji.
type DerivedRadicalRefDTO struct {
	ID        string  `json:"id" doc:"Public radical identifier"`
	Slug      string  `json:"slug" doc:"Radical ASCII slug"`
	Character *string `json:"character,omitempty" nullable:"true" doc:"Optional Unicode character"`
	Name      string  `json:"name" doc:"Locale-resolved radical name"`
}

// KanjiComponentRefDTO is a resolved component (radical or kanji) in a kanji's decomposition.
type KanjiComponentRefDTO struct {
	ComponentID string  `json:"componentId" doc:"Public ID of the referenced radical or kanji"`
	Kind        string  `json:"kind" enum:"radical,kanji" doc:"Kind of lexicon entry"`
	Character   *string `json:"character,omitempty" nullable:"true" doc:"Optional Unicode character"`
	Slug        *string `json:"slug,omitempty" nullable:"true" doc:"Optional radical slug (present for radical components)"`
	DisplayName string  `json:"displayName" doc:"Locale-resolved display name or primary meaning"`
	Role        string  `json:"role" enum:"semantic,phonetic,component" doc:"Structural role"`
	Position    *string `json:"position,omitempty" nullable:"true" enum:"hen,tsukuri,kanmuri,ashi,tare,nyou,kamae,inside" doc:"Optional structural position"`
	SortOrder   int     `json:"sortOrder" doc:"Display sort order"`
}

// KanjiComponentInputDTO is the request payload for a kanji component edge.
type KanjiComponentInputDTO struct {
	ComponentID string  `json:"componentId" doc:"Public ID of the referenced radical or kanji"`
	Role        string  `json:"role" enum:"semantic,phonetic,component" doc:"Structural role"`
	Position    *string `json:"position,omitempty" nullable:"true" enum:"hen,tsukuri,kanmuri,ashi,tare,nyou,kamae,inside" doc:"Optional structural position"`
	SortOrder   int     `json:"sortOrder,omitempty" minimum:"0" doc:"Display sort order (non-negative)"`
}

// KanjiListItemDTO is the public HTTP JSON representation of a kanji in list responses.
type KanjiListItemDTO struct {
	ID              string            `json:"id" doc:"Public Kanji identifier"`
	Character       string            `json:"character" doc:"Single UTF-8 kanji character"`
	Codepoint       string            `json:"codepoint" doc:"Unicode codepoint (e.g. U+6D77)"`
	StrokeCount     int               `json:"strokeCount" doc:"Total stroke count"`
	KangxiRadicalID *string           `json:"kangxiRadicalId,omitempty" nullable:"true" doc:"Public ID of traditional Kangxi radical"`
	JLPTLevel       *int              `json:"jlptLevel,omitempty" nullable:"true" doc:"JLPT level (1=N1 to 5=N5)"`
	JoyoGrade       *int              `json:"joyoGrade,omitempty" nullable:"true" doc:"Joyo school grade (1-8)"`
	FrequencyRank   *int              `json:"frequencyRank,omitempty" nullable:"true" doc:"Corpus frequency rank"`
	CompositionType *string           `json:"compositionType,omitempty" nullable:"true" enum:"pictograph,ideograph,compound_ideograph,phono_semantic,derivative,borrowing" doc:"Rikusho composition type"`
	ResolvedLocale  string            `json:"resolvedLocale" doc:"Locale resolved for meanings"`
	Meanings        []KanjiMeaningDTO `json:"meanings" nullable:"false" doc:"Locale-resolved meanings"`
	Readings        []KanjiReadingDTO `json:"readings" nullable:"false" doc:"Kanji readings"`
	Tags            []KanjiTagDTO     `json:"tags" nullable:"false" doc:"Key-value metadata tags"`
	CreatedAt       time.Time         `json:"createdAt" doc:"Creation timestamp in UTC ISO-8601 format"`
	UpdatedAt       time.Time         `json:"updatedAt" doc:"Last update timestamp in UTC ISO-8601 format"`
}

// KanjiDetailDTO is the full public HTTP JSON representation of a kanji.
type KanjiDetailDTO struct {
	ID               string                         `json:"id" doc:"Public Kanji identifier"`
	Character        string                         `json:"character" doc:"Single UTF-8 kanji character"`
	Codepoint        string                         `json:"codepoint" doc:"Unicode codepoint (e.g. U+6D77)"`
	StrokeCount      int                            `json:"strokeCount" doc:"Total stroke count"`
	KangxiRadical    *KangxiRadicalRefDTO           `json:"kangxiRadical,omitempty" doc:"Resolved traditional Kangxi radical"`
	DerivedRadicals  []DerivedRadicalRefDTO         `json:"derivedRadicals" nullable:"false" doc:"Radicals derived from this kanji"`
	JLPTLevel        *int                           `json:"jlptLevel,omitempty" nullable:"true" doc:"JLPT level (1=N1 to 5=N5)"`
	JoyoGrade        *int                           `json:"joyoGrade,omitempty" nullable:"true" doc:"Joyo school grade (1-8)"`
	FrequencyRank    *int                           `json:"frequencyRank,omitempty" nullable:"true" doc:"Corpus frequency rank"`
	CompositionType  *string                        `json:"compositionType,omitempty" nullable:"true" enum:"pictograph,ideograph,compound_ideograph,phono_semantic,derivative,borrowing" doc:"Rikusho composition type"`
	Readings         []KanjiReadingDTO              `json:"readings" nullable:"false" doc:"Kanji readings"`
	Components       []KanjiComponentRefDTO         `json:"components" nullable:"false" doc:"Structural components (radicals and kanji)"`
	ResolvedLocale   string                         `json:"resolvedLocale" doc:"Locale resolved for top-level meanings and mnemonics"`
	Meanings         []KanjiMeaningDTO              `json:"meanings" nullable:"false" doc:"Locale-resolved meanings"`
	MeaningMnemonic  humarichtext.NullableDocDTO    `json:"meaningMnemonic" doc:"Locale-resolved meaning mnemonic (RichDoc v1 or null)"`
	ReadingMnemonic  humarichtext.NullableDocDTO    `json:"readingMnemonic" doc:"Locale-resolved reading mnemonic (RichDoc v1 or null)"`
	EtymologyNote    humarichtext.NullableDocDTO    `json:"etymologyNote" doc:"Locale-resolved etymology note (RichDoc v1 or null)"`
	Translations     map[string]KanjiTranslationDTO `json:"translations" nullable:"false" doc:"All available translations keyed by locale"`
	Tags             []KanjiTagDTO                  `json:"tags" nullable:"false" doc:"Key-value metadata tags"`
	StrokePaths      []string                       `json:"strokePaths" nullable:"false" doc:"Ordered KanjiVG SVG stroke path definitions on a 109x109 viewBox (empty when unavailable)"`
	UsedInKanjiCount int                            `json:"usedInKanjiCount" doc:"Number of other kanji using this kanji as a component"`
	UsedInVocabCount int                            `json:"usedInVocabCount" doc:"Number of distinct vocabulary entries using this kanji"`
	CreatedAt        time.Time                      `json:"createdAt" doc:"Creation timestamp in UTC ISO-8601 format"`
	UpdatedAt        time.Time                      `json:"updatedAt" doc:"Last update timestamp in UTC ISO-8601 format"`
}

// KanjiListDTO wraps a paginated collection of kanji.
type KanjiListDTO struct {
	Items      []KanjiListItemDTO `json:"items" nullable:"false" doc:"Matching kanji items"`
	Total      int                `json:"total" doc:"Total matching kanji across all pages"`
	NextCursor string             `json:"nextCursor,omitempty" doc:"Opaque cursor for fetching the next page"`
}

// ListKanjiInput is the Huma request wrapper for GET /api/v1/kanji.
type ListKanjiInput struct {
	Locale          string                       `query:"locale" default:"en" enum:"en,de" doc:"Display locale (de falls back to en)"`
	Query           string                       `query:"q" doc:"Search across character, readings, and meanings"`
	Character       string                       `query:"character" doc:"Exact kanji character filter"`
	RadicalID       string                       `query:"radicalId" doc:"Filter by Kangxi radical, direct component, or canonical radical (matches variants)"`
	ComponentID     string                       `query:"componentId" doc:"Filter by direct component public ID (radical or kanji)"`
	PhoneticID      string                       `query:"phoneticId" doc:"Filter by phonetic component public ID"`
	JLPT            []int                        `query:"jlpt,explode" minimum:"1" maximum:"5" nullable:"false" doc:"Filter by JLPT levels (1=N1 to 5=N5); repeat parameter for multiple levels"`
	Grade           server.OptionalParam[int]    `query:"grade" minimum:"1" maximum:"8" doc:"Filter by Joyo school grade (1-8)"`
	MinStrokes      server.OptionalParam[int]    `query:"minStrokes" minimum:"1" maximum:"64" doc:"Minimum stroke count"`
	MaxStrokes      server.OptionalParam[int]    `query:"maxStrokes" minimum:"1" maximum:"64" doc:"Maximum stroke count"`
	CompositionType string                       `query:"compositionType" enum:"pictograph,ideograph,compound_ideograph,phono_semantic,derivative,borrowing" doc:"Filter by Rikusho composition type"`
	TagKey          server.OptionalParam[string] `query:"tagKey" doc:"Filter by tag key"`
	TagValue        server.OptionalParam[string] `query:"tagValue" doc:"Filter by tag value"`
	Sort            string                       `query:"sort" enum:"relevance,frequency,strokes,jlpt,id" doc:"Sort order"`
	Order           string                       `query:"order" enum:"asc,desc" doc:"Sort direction (asc or desc; defaults to each sort's natural direction; ignored for relevance)"`
	Limit           int                          `query:"limit" default:"50" minimum:"1" maximum:"100" doc:"Maximum items per page"`
	Cursor          string                       `query:"cursor" doc:"Opaque keyset pagination cursor"`
}

// ListKanjiOutput is the Huma response for GET /api/v1/kanji.
type ListKanjiOutput struct {
	Body KanjiListDTO
}

// GetKanjiInput is the Huma request wrapper for GET /api/v1/kanji/{kanjiId}.
type GetKanjiInput struct {
	KanjiID string `path:"kanjiId" doc:"Public Kanji identifier"`
	Locale  string `query:"locale" default:"en" enum:"en,de" doc:"Display locale (de falls back to en)"`
}

// GetKanjiOutput is the Huma response for GET /api/v1/kanji/{kanjiId}.
type GetKanjiOutput struct {
	Body KanjiDetailDTO
}

// CreateKanjiBody is the JSON request payload for POST /api/v1/kanji.
type CreateKanjiBody struct {
	Character       string                              `json:"character" doc:"Single UTF-8 kanji character"`
	StrokeCount     int                                 `json:"strokeCount" minimum:"1" maximum:"64" doc:"Stroke count (1-64)"`
	KangxiRadicalID *string                             `json:"kangxiRadicalId,omitempty" nullable:"true" doc:"Optional public ID of traditional Kangxi radical"`
	JLPTLevel       *int                                `json:"jlptLevel,omitempty" nullable:"true" minimum:"1" maximum:"5" doc:"Optional JLPT level (1=N1 to 5=N5)"`
	JoyoGrade       *int                                `json:"joyoGrade,omitempty" nullable:"true" minimum:"1" maximum:"8" doc:"Optional Joyo school grade (1-8)"`
	FrequencyRank   *int                                `json:"frequencyRank,omitempty" nullable:"true" minimum:"1" doc:"Optional frequency rank (>= 1)"`
	CompositionType *string                             `json:"compositionType,omitempty" nullable:"true" enum:"pictograph,ideograph,compound_ideograph,phono_semantic,derivative,borrowing" doc:"Optional Rikusho composition type"`
	Readings        []KanjiReadingInputDTO              `json:"readings" nullable:"false" doc:"At least one reading"`
	Components      []KanjiComponentInputDTO            `json:"components,omitempty" nullable:"false" doc:"Optional structural components"`
	Translations    map[string]KanjiTranslationInputDTO `json:"translations" nullable:"false" doc:"Localized translations keyed by locale (en, de)"`
	Tags            []KanjiTagDTO                       `json:"tags,omitempty" nullable:"false" doc:"Optional key-value tags"`
}

// CreateKanjiInput is the Huma request wrapper for POST /api/v1/kanji.
type CreateKanjiInput struct {
	Body CreateKanjiBody
}

// CreateKanjiOutput is the Huma 201 Created response for POST /api/v1/kanji.
type CreateKanjiOutput struct {
	Location string `header:"Location" doc:"Canonical URI of the created kanji"`
	Body     KanjiDetailDTO
}

// PatchKanjiBody is the JSON request payload for PATCH /api/v1/kanji/{kanjiId}.
type PatchKanjiBody struct {
	Character       *string                              `json:"character,omitempty" doc:"Single UTF-8 kanji character"`
	StrokeCount     *int                                 `json:"strokeCount,omitempty" minimum:"1" maximum:"64" doc:"Stroke count (1-64)"`
	KangxiRadicalID server.Optional[string]              `json:"kangxiRadicalId,omitzero" doc:"Public ID of traditional Kangxi radical (null to clear)"`
	JLPTLevel       server.Optional[int]                 `json:"jlptLevel,omitzero" minimum:"1" maximum:"5" doc:"JLPT level 1-5 (null to clear)"`
	JoyoGrade       server.Optional[int]                 `json:"joyoGrade,omitzero" minimum:"1" maximum:"8" doc:"Joyo school grade 1-8 (null to clear)"`
	FrequencyRank   server.Optional[int]                 `json:"frequencyRank,omitzero" minimum:"1" doc:"Frequency rank >= 1 (null to clear)"`
	CompositionType server.Optional[string]              `json:"compositionType,omitzero" enum:"pictograph,ideograph,compound_ideograph,phono_semantic,derivative,borrowing" doc:"Rikusho composition type (null to clear)"`
	Readings        *[]KanjiReadingInputDTO              `json:"readings,omitempty" nullable:"false" doc:"Atomic replacement list of readings"`
	Components      *[]KanjiComponentInputDTO            `json:"components,omitempty" nullable:"false" doc:"Atomic replacement list of components"`
	Translations    *map[string]KanjiTranslationInputDTO `json:"translations,omitempty" nullable:"false" doc:"Atomic replacement map of translations"`
	Tags            *[]KanjiTagDTO                       `json:"tags,omitempty" nullable:"false" doc:"Atomic replacement list of tags"`
}

// PatchKanjiInput is the Huma request wrapper for PATCH /api/v1/kanji/{kanjiId}.
type PatchKanjiInput struct {
	KanjiID string `path:"kanjiId" doc:"Public Kanji identifier"`
	Body    PatchKanjiBody
}

// PatchKanjiOutput is the Huma 200 OK response for PATCH /api/v1/kanji/{kanjiId}.
type PatchKanjiOutput struct {
	Body KanjiDetailDTO
}

// DeleteKanjiInput is the Huma request wrapper for DELETE /api/v1/kanji/{kanjiId}.
type DeleteKanjiInput struct {
	KanjiID string `path:"kanjiId" doc:"Public Kanji identifier"`
}

// DeleteKanjiOutput is the Huma 204 No Content response for DELETE /api/v1/kanji/{kanjiId}.
type DeleteKanjiOutput struct{}

// --- Domain <-> DTO Mappers ---

func toListFilter(in *ListKanjiInput) ListFilter {
	f := ListFilter{
		Locale:      in.Locale,
		Query:       in.Query,
		Character:   in.Character,
		RadicalID:   in.RadicalID,
		ComponentID: in.ComponentID,
		PhoneticID:  in.PhoneticID,
		Sort:        SortBy(in.Sort),
		Order:       SortOrder(in.Order),
		Limit:       in.Limit,
		Cursor:      in.Cursor,
	}
	if len(in.JLPT) > 0 {
		f.JLPTLevels = slices.Clone(in.JLPT)
	}
	if in.Grade.IsSet {
		v := in.Grade.Value
		f.JoyoGrade = &v
	}
	if in.MinStrokes.IsSet {
		v := in.MinStrokes.Value
		f.MinStrokes = &v
	}
	if in.MaxStrokes.IsSet {
		v := in.MaxStrokes.Value
		f.MaxStrokes = &v
	}
	if in.CompositionType != "" {
		ct := CompositionType(in.CompositionType)
		f.CompositionType = &ct
	}
	if in.TagKey.IsSet {
		v := in.TagKey.Value
		f.TagKey = &v
	}
	if in.TagValue.IsSet {
		v := in.TagValue.Value
		f.TagValue = &v
	}
	return f
}

func toCreateInput(b CreateKanjiBody) (CreateInput, []ValidationIssue) {
	var compType *CompositionType
	if b.CompositionType != nil {
		ct := CompositionType(*b.CompositionType)
		compType = &ct
	}
	translations, issues := toDomainTranslations(b.Translations)
	if len(issues) > 0 {
		return CreateInput{}, issues
	}
	return CreateInput{
		Character:       b.Character,
		StrokeCount:     b.StrokeCount,
		KangxiRadicalID: b.KangxiRadicalID,
		JLPTLevel:       b.JLPTLevel,
		JoyoGrade:       b.JoyoGrade,
		FrequencyRank:   b.FrequencyRank,
		CompositionType: compType,
		Readings:        toDomainReadings(b.Readings),
		Components:      toDomainComponents(b.Components),
		Translations:    translations,
		Tags:            toDomainTags(b.Tags),
	}, nil
}

func toPatchInput(b PatchKanjiBody) (PatchInput, []ValidationIssue) {
	out := PatchInput{
		Character:   b.Character,
		StrokeCount: b.StrokeCount,
		KangxiRadicalID: PatchField[string]{
			Set:   b.KangxiRadicalID.Set,
			Null:  b.KangxiRadicalID.Null,
			Value: b.KangxiRadicalID.Value,
		},
		JLPTLevel: PatchField[int]{
			Set:   b.JLPTLevel.Set,
			Null:  b.JLPTLevel.Null,
			Value: b.JLPTLevel.Value,
		},
		JoyoGrade: PatchField[int]{
			Set:   b.JoyoGrade.Set,
			Null:  b.JoyoGrade.Null,
			Value: b.JoyoGrade.Value,
		},
		FrequencyRank: PatchField[int]{
			Set:   b.FrequencyRank.Set,
			Null:  b.FrequencyRank.Null,
			Value: b.FrequencyRank.Value,
		},
		CompositionType: PatchField[CompositionType]{
			Set:   b.CompositionType.Set,
			Null:  b.CompositionType.Null,
			Value: CompositionType(b.CompositionType.Value),
		},
	}

	var issues []ValidationIssue
	if b.Readings != nil {
		rs := toDomainReadings(*b.Readings)
		out.Readings = &rs
	}
	if b.Components != nil {
		cs := toDomainComponents(*b.Components)
		out.Components = &cs
	}
	if b.Translations != nil {
		ts, trIssues := toDomainTranslations(*b.Translations)
		issues = append(issues, trIssues...)
		out.Translations = &ts
	}
	if b.Tags != nil {
		tags := toDomainTags(*b.Tags)
		out.Tags = &tags
	}
	return out, issues
}

func toDomainReadings(in []KanjiReadingInputDTO) []Reading {
	out := make([]Reading, 0, len(in))
	for _, r := range in {
		isJoyo := true
		if r.IsJoyo != nil {
			isJoyo = *r.IsJoyo
		}
		out = append(out, Reading{
			Type:      ReadingType(r.Type),
			Reading:   r.Reading,
			Okurigana: r.Okurigana,
			IsPrimary: r.IsPrimary,
			IsJoyo:    isJoyo,
			SortOrder: r.SortOrder,
		})
	}
	return out
}

func toDomainComponents(in []KanjiComponentInputDTO) []ComponentInput {
	out := make([]ComponentInput, 0, len(in))
	for _, c := range in {
		var pos *ComponentPosition
		if c.Position != nil {
			p := ComponentPosition(*c.Position)
			pos = &p
		}
		out = append(out, ComponentInput{
			ComponentID: c.ComponentID,
			Role:        ComponentRole(c.Role),
			Position:    pos,
			SortOrder:   c.SortOrder,
		})
	}
	return out
}

func parseOptionalRichDoc(field string, in humarichtext.OptionalInput, limits richtext.Limits) (*richtext.Document, []ValidationIssue) {
	if !in.Set || in.Null {
		return nil, nil
	}
	doc, err := in.Parse(limits)
	if err == nil {
		return doc, nil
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
	return nil, []ValidationIssue{{Field: field, Code: richtext.CodeInvalidJSON}}
}

func toDomainTranslations(in map[string]KanjiTranslationInputDTO) (map[string]TranslationInput, []ValidationIssue) {
	out := make(map[string]TranslationInput, len(in))
	var issues []ValidationIssue
	for loc, tr := range in {
		meanings := make([]Meaning, 0, len(tr.Meanings))
		for _, m := range tr.Meanings {
			meanings = append(meanings, Meaning(m))
		}
		mm, mmIssues := parseOptionalRichDoc("translations."+loc+".meaningMnemonic", tr.MeaningMnemonic, richtext.LimitsMnemonic)
		issues = append(issues, mmIssues...)
		rm, rmIssues := parseOptionalRichDoc("translations."+loc+".readingMnemonic", tr.ReadingMnemonic, richtext.LimitsMnemonic)
		issues = append(issues, rmIssues...)
		en, enIssues := parseOptionalRichDoc("translations."+loc+".etymologyNote", tr.EtymologyNote, richtext.LimitsNote)
		issues = append(issues, enIssues...)
		out[loc] = TranslationInput{
			Meanings:        meanings,
			MeaningMnemonic: mm,
			ReadingMnemonic: rm,
			EtymologyNote:   en,
		}
	}
	return out, issues
}

func toDomainTags(in []KanjiTagDTO) []Tag {
	out := make([]Tag, 0, len(in))
	for _, t := range in {
		out = append(out, Tag(t))
	}
	return out
}

func toKanjiListDTO(res ListResult) KanjiListDTO {
	items := make([]KanjiListItemDTO, 0, len(res.Items))
	for _, item := range res.Items {
		items = append(items, toKanjiListItemDTO(item))
	}
	return KanjiListDTO{
		Items:      items,
		Total:      res.Total,
		NextCursor: res.NextCursor,
	}
}

func toKanjiListItemDTO(k KanjiListItem) KanjiListItemDTO {
	return KanjiListItemDTO{
		ID:              k.ID,
		Character:       k.Character,
		Codepoint:       k.Codepoint,
		StrokeCount:     k.StrokeCount,
		KangxiRadicalID: k.KangxiRadicalID,
		JLPTLevel:       k.JLPTLevel,
		JoyoGrade:       k.JoyoGrade,
		FrequencyRank:   k.FrequencyRank,
		CompositionType: compositionTypeToStringPtr(k.CompositionType),
		ResolvedLocale:  k.ResolvedLocale,
		Meanings:        toMeaningDTOs(k.Meanings),
		Readings:        toReadingDTOs(k.Readings),
		Tags:            toTagDTOs(k.Tags),
		CreatedAt:       k.CreatedAt.UTC(),
		UpdatedAt:       k.UpdatedAt.UTC(),
	}
}

func toKanjiDetailDTO(k Kanji) KanjiDetailDTO {
	var kangxi *KangxiRadicalRefDTO
	if k.KangxiRadical != nil {
		kangxi = &KangxiRadicalRefDTO{
			ID:           k.KangxiRadical.ID,
			Slug:         k.KangxiRadical.Slug,
			Character:    k.KangxiRadical.Character,
			KangxiNumber: k.KangxiRadical.KangxiNumber,
			Name:         k.KangxiRadical.Name,
		}
	}

	derived := make([]DerivedRadicalRefDTO, 0, len(k.DerivedRadicals))
	for _, dr := range k.DerivedRadicals {
		derived = append(derived, DerivedRadicalRefDTO(dr))
	}

	components := make([]KanjiComponentRefDTO, 0, len(k.Components))
	for _, c := range k.Components {
		components = append(components, KanjiComponentRefDTO{
			ComponentID: c.ComponentID,
			Kind:        string(c.Kind),
			Character:   c.Character,
			Slug:        c.Slug,
			DisplayName: c.DisplayName,
			Role:        string(c.Role),
			Position:    componentPositionToStringPtr(c.Position),
			SortOrder:   c.SortOrder,
		})
	}

	translations := make(map[string]KanjiTranslationDTO, len(k.Translations))
	for loc, tr := range k.Translations {
		translations[loc] = KanjiTranslationDTO{
			Locale:          tr.Locale,
			Meanings:        toMeaningDTOs(tr.Meanings),
			MeaningMnemonic: humarichtext.NewNullableDocDTO(tr.MeaningMnemonic),
			ReadingMnemonic: humarichtext.NewNullableDocDTO(tr.ReadingMnemonic),
			EtymologyNote:   humarichtext.NewNullableDocDTO(tr.EtymologyNote),
		}
	}

	strokePaths := make([]string, 0, len(k.StrokePaths))
	strokePaths = append(strokePaths, k.StrokePaths...)

	return KanjiDetailDTO{
		ID:               k.ID,
		Character:        k.Character,
		Codepoint:        k.Codepoint,
		StrokeCount:      k.StrokeCount,
		KangxiRadical:    kangxi,
		DerivedRadicals:  derived,
		JLPTLevel:        k.JLPTLevel,
		JoyoGrade:        k.JoyoGrade,
		FrequencyRank:    k.FrequencyRank,
		CompositionType:  compositionTypeToStringPtr(k.CompositionType),
		Readings:         toReadingDTOs(k.Readings),
		Components:       components,
		ResolvedLocale:   k.ResolvedLocale,
		Meanings:         toMeaningDTOs(k.Meanings),
		MeaningMnemonic:  humarichtext.NewNullableDocDTO(k.MeaningMnemonic),
		ReadingMnemonic:  humarichtext.NewNullableDocDTO(k.ReadingMnemonic),
		EtymologyNote:    humarichtext.NewNullableDocDTO(k.EtymologyNote),
		Translations:     translations,
		Tags:             toTagDTOs(k.Tags),
		StrokePaths:      strokePaths,
		UsedInKanjiCount: k.UsedInKanjiCount,
		UsedInVocabCount: k.UsedInVocabCount,
		CreatedAt:        k.CreatedAt.UTC(),
		UpdatedAt:        k.UpdatedAt.UTC(),
	}
}

func toReadingDTOs(in []Reading) []KanjiReadingDTO {
	out := make([]KanjiReadingDTO, 0, len(in))
	for _, r := range in {
		out = append(out, KanjiReadingDTO{
			Type:      string(r.Type),
			Reading:   r.Reading,
			Okurigana: r.Okurigana,
			IsPrimary: r.IsPrimary,
			IsJoyo:    r.IsJoyo,
			SortOrder: r.SortOrder,
		})
	}
	return out
}

func toMeaningDTOs(in []Meaning) []KanjiMeaningDTO {
	out := make([]KanjiMeaningDTO, 0, len(in))
	for _, m := range in {
		out = append(out, KanjiMeaningDTO(m))
	}
	return out
}

func toTagDTOs(in []Tag) []KanjiTagDTO {
	out := make([]KanjiTagDTO, 0, len(in))
	for _, t := range in {
		out = append(out, KanjiTagDTO(t))
	}
	return out
}

func compositionTypeToStringPtr(p *CompositionType) *string {
	if p == nil {
		return nil
	}
	s := string(*p)
	return &s
}

func componentPositionToStringPtr(p *ComponentPosition) *string {
	if p == nil {
		return nil
	}
	s := string(*p)
	return &s
}
