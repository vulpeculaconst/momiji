package vocab

import (
	"errors"
	"time"

	"github.com/vulpeculaconst/momiji/internal/server"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
	"github.com/vulpeculaconst/momiji/pkg/richtext/humarichtext"
)

// VocabTagDTO is the public HTTP JSON representation of a key-value lexicon tag.
type VocabTagDTO struct {
	Key   string `json:"key" minLength:"1" maxLength:"64" doc:"Tag key"`
	Value string `json:"value" maxLength:"128" doc:"Tag value (empty string for flag-style tags)"`
}

// VocabFormDTO is the public HTTP JSON representation of a written word form.
type VocabFormDTO struct {
	Text         string   `json:"text" doc:"Written Japanese form"`
	IsPrimary    bool     `json:"isPrimary" doc:"Whether this is the primary written form"`
	IsCommon     bool     `json:"isCommon" doc:"Whether this form is common"`
	IsSearchOnly bool     `json:"isSearchOnly" doc:"Whether this form is search-only"`
	InfoTags     []string `json:"infoTags" nullable:"false" doc:"Form annotation codes"`
	PriorityTags []string `json:"priorityTags" nullable:"false" doc:"Frequency/priority source tags"`
	SortOrder    int      `json:"sortOrder" doc:"Display sort order"`
}

// VocabFormInputDTO is the write payload for a written word form.
type VocabFormInputDTO struct {
	Text         string   `json:"text" minLength:"1" maxLength:"128" doc:"Written Japanese form"`
	IsPrimary    bool     `json:"isPrimary,omitempty" doc:"Whether this is the primary written form"`
	IsCommon     bool     `json:"isCommon,omitempty" doc:"Whether this form is common"`
	IsSearchOnly bool     `json:"isSearchOnly,omitempty" doc:"Whether this form is search-only"`
	InfoTags     []string `json:"infoTags,omitempty" maxItems:"16" maxLength:"32" doc:"Optional form annotation codes"`
	PriorityTags []string `json:"priorityTags,omitempty" maxItems:"16" maxLength:"32" doc:"Optional priority source tags"`
}

// VocabReadingDTO is the public HTTP JSON representation of a kana reading.
type VocabReadingDTO struct {
	Text           string   `json:"text" doc:"Kana reading"`
	IsPrimary      bool     `json:"isPrimary" doc:"Whether this is the primary reading"`
	IsCommon       bool     `json:"isCommon" doc:"Whether this reading is common"`
	IsSearchOnly   bool     `json:"isSearchOnly" doc:"Whether this reading is search-only"`
	NoKanji        bool     `json:"noKanji" doc:"Whether this reading does not apply to written kanji forms"`
	InfoTags       []string `json:"infoTags" nullable:"false" doc:"Reading annotation codes"`
	PriorityTags   []string `json:"priorityTags" nullable:"false" doc:"Frequency/priority source tags"`
	AppliesToForms []string `json:"appliesToForms" nullable:"false" doc:"Written forms this reading is restricted to (empty means all)"`
	SortOrder      int      `json:"sortOrder" doc:"Display sort order"`
}

// VocabReadingInputDTO is the write payload for a kana reading.
type VocabReadingInputDTO struct {
	Text           string   `json:"text" minLength:"1" maxLength:"128" doc:"Kana reading"`
	IsPrimary      bool     `json:"isPrimary,omitempty" doc:"Whether this is the primary reading"`
	IsCommon       bool     `json:"isCommon,omitempty" doc:"Whether this reading is common"`
	IsSearchOnly   bool     `json:"isSearchOnly,omitempty" doc:"Whether this reading is search-only"`
	NoKanji        bool     `json:"noKanji,omitempty" doc:"Whether this reading does not apply to kanji forms"`
	InfoTags       []string `json:"infoTags,omitempty" maxItems:"16" maxLength:"32" doc:"Optional reading annotation codes"`
	PriorityTags   []string `json:"priorityTags,omitempty" maxItems:"16" maxLength:"32" doc:"Optional priority source tags"`
	AppliesToForms []string `json:"appliesToForms,omitempty" maxItems:"20" maxLength:"128" doc:"Optional written form restrictions"`
}

// VocabGlossDTO is the public HTTP JSON representation of a localized gloss.
type VocabGlossDTO struct {
	Text      string `json:"text" doc:"Localized gloss text"`
	IsExpl    bool   `json:"isExpl" doc:"Whether this gloss is explanatory"`
	SortOrder int    `json:"sortOrder" doc:"Display sort order"`
}

// VocabGlossInputDTO is the write payload for a localized gloss.
type VocabGlossInputDTO struct {
	Text   string `json:"text" minLength:"1" maxLength:"512" doc:"Localized gloss text"`
	IsExpl bool   `json:"isExpl,omitempty" doc:"Whether this gloss is explanatory"`
}

// VocabSenseDTO is the public HTTP JSON representation of a vocabulary sense.
type VocabSenseDTO struct {
	SortOrder         int                        `json:"sortOrder" doc:"Ordered sense index"`
	POS               []string                   `json:"pos" nullable:"false" doc:"Canonical part-of-speech codes"`
	Misc              []string                   `json:"misc" nullable:"false" doc:"Miscellaneous usage codes"`
	Field             []string                   `json:"field" nullable:"false" doc:"Domain/field codes"`
	Dialect           []string                   `json:"dialect" nullable:"false" doc:"Dialect codes"`
	AppliesToForms    []string                   `json:"appliesToForms" nullable:"false" doc:"Written forms this sense is restricted to"`
	AppliesToReadings []string                   `json:"appliesToReadings" nullable:"false" doc:"Readings this sense is restricted to"`
	ResolvedLocale    string                     `json:"resolvedLocale" doc:"Locale resolved for glosses"`
	Glosses           []VocabGlossDTO            `json:"glosses" nullable:"false" doc:"Locale-resolved glosses"`
	GlossesByLocale   map[string][]VocabGlossDTO `json:"glossesByLocale" nullable:"false" doc:"All available glosses keyed by locale"`
}

// VocabSenseInputDTO is the write payload for a vocabulary sense.
type VocabSenseInputDTO struct {
	POS               []string                        `json:"pos,omitempty" maxItems:"20" maxLength:"32" doc:"Canonical part-of-speech codes"`
	Misc              []string                        `json:"misc,omitempty" maxItems:"20" maxLength:"32" doc:"Miscellaneous usage codes"`
	Field             []string                        `json:"field,omitempty" maxItems:"20" maxLength:"32" doc:"Domain/field codes"`
	Dialect           []string                        `json:"dialect,omitempty" maxItems:"10" maxLength:"32" doc:"Dialect codes"`
	AppliesToForms    []string                        `json:"appliesToForms,omitempty" maxItems:"20" maxLength:"128" doc:"Optional form restrictions"`
	AppliesToReadings []string                        `json:"appliesToReadings,omitempty" maxItems:"20" maxLength:"128" doc:"Optional reading restrictions"`
	Glosses           map[string][]VocabGlossInputDTO `json:"glosses" nullable:"false" maxProperties:"16" doc:"Glosses keyed by locale (must include at least one 'en' gloss)"`
}

// VocabTranslationDTO holds localized mnemonics and usage notes.
type VocabTranslationDTO struct {
	Locale          string                      `json:"locale" doc:"Locale code"`
	MeaningMnemonic humarichtext.NullableDocDTO `json:"meaningMnemonic" doc:"Meaning mnemonic (RichDoc v1 or null)"`
	ReadingMnemonic humarichtext.NullableDocDTO `json:"readingMnemonic" doc:"Reading mnemonic (RichDoc v1 or null)"`
	UsageNote       humarichtext.NullableDocDTO `json:"usageNote" doc:"Usage note (RichDoc v1 or null)"`
}

// VocabTranslationInputDTO is the write payload for a locale's mnemonics and usage note.
type VocabTranslationInputDTO struct {
	MeaningMnemonic humarichtext.OptionalInput `json:"meaningMnemonic,omitzero" doc:"Optional meaning mnemonic (RichDoc v1, plain string, or null)"`
	ReadingMnemonic humarichtext.OptionalInput `json:"readingMnemonic,omitzero" doc:"Optional reading mnemonic (RichDoc v1, plain string, or null)"`
	UsageNote       humarichtext.OptionalInput `json:"usageNote,omitzero" doc:"Optional usage note (RichDoc v1, plain string, or null)"`
}

// VocabKanjiRefDTO summarizes a constituent canonical kanji linked to a vocabulary entry.
type VocabKanjiRefDTO struct {
	ID             string `json:"id" doc:"Public kanji identifier"`
	Character      string `json:"character" doc:"Kanji character"`
	StrokeCount    int    `json:"strokeCount" doc:"Total stroke count"`
	JLPTLevel      *int   `json:"jlptLevel,omitempty" nullable:"true" doc:"JLPT level (1-5)"`
	JoyoGrade      *int   `json:"joyoGrade,omitempty" nullable:"true" doc:"Joyo school grade (1-8)"`
	PrimaryMeaning string `json:"primaryMeaning" doc:"Locale-resolved primary meaning"`
	InPrimaryForm  bool   `json:"inPrimaryForm" doc:"Whether this kanji appears in the primary written form"`
	SortOrder      int    `json:"sortOrder" doc:"First-appearance order"`
}

// VocabListItemDTO is the public HTTP JSON summary of a vocabulary entry in list responses.
type VocabListItemDTO struct {
	ID             string        `json:"id" doc:"Public vocabulary identifier"`
	DisplayForm    string        `json:"displayForm" doc:"Display headword (kana-first for usually-kana words)"`
	PrimaryReading string        `json:"primaryReading" doc:"Primary kana reading"`
	IsCommon       bool          `json:"isCommon" doc:"Whether this is a common word"`
	UsuallyKana    bool          `json:"usuallyKana" doc:"Whether this word is usually written in kana"`
	FrequencyRank  *int          `json:"frequencyRank,omitempty" nullable:"true" doc:"Optional frequency rank (lower is more common)"`
	JLPTLevel      *int          `json:"jlptLevel,omitempty" nullable:"true" doc:"JLPT level (1=N1 to 5=N5)"`
	ResolvedLocale string        `json:"resolvedLocale" doc:"Locale resolved for primaryGlosses"`
	PrimaryGlosses []string      `json:"primaryGlosses" nullable:"false" doc:"Locale-resolved primary sense glosses"`
	POS            []string      `json:"pos" nullable:"false" doc:"Canonical part-of-speech codes"`
	KanjiForms     []string      `json:"kanjiForms" nullable:"false" doc:"Non-search-only written kanji forms"`
	Tags           []VocabTagDTO `json:"tags" nullable:"false" doc:"Key-value metadata tags"`
	CreatedAt      time.Time     `json:"createdAt" doc:"Creation timestamp in UTC ISO-8601 format"`
	UpdatedAt      time.Time     `json:"updatedAt" doc:"Last update timestamp in UTC ISO-8601 format"`
}

// VocabDetailDTO is the full public HTTP JSON monograph of a vocabulary entry.
type VocabDetailDTO struct {
	ID              string                         `json:"id" doc:"Public vocabulary identifier"`
	DisplayForm     string                         `json:"displayForm" doc:"Display headword (kana-first for usually-kana words)"`
	PrimaryReading  string                         `json:"primaryReading" doc:"Primary kana reading"`
	IsCommon        bool                           `json:"isCommon" doc:"Whether this is a common word"`
	UsuallyKana     bool                           `json:"usuallyKana" doc:"Whether this word is usually written in kana"`
	FrequencyRank   *int                           `json:"frequencyRank,omitempty" nullable:"true" doc:"Optional frequency rank"`
	JLPTLevel       *int                           `json:"jlptLevel,omitempty" nullable:"true" doc:"JLPT level (1-5)"`
	Forms           []VocabFormDTO                 `json:"forms" nullable:"false" doc:"Written forms"`
	Readings        []VocabReadingDTO              `json:"readings" nullable:"false" doc:"Kana readings"`
	Senses          []VocabSenseDTO                `json:"senses" nullable:"false" doc:"Ordered senses with grammar tags and glosses"`
	Kanji           []VocabKanjiRefDTO             `json:"kanji" nullable:"false" doc:"Constituent canonical kanji"`
	ResolvedLocale  string                         `json:"resolvedLocale" doc:"Locale resolved for top-level mnemonics and usageNote"`
	MeaningMnemonic humarichtext.NullableDocDTO    `json:"meaningMnemonic" doc:"Locale-resolved meaning mnemonic (RichDoc v1 or null)"`
	ReadingMnemonic humarichtext.NullableDocDTO    `json:"readingMnemonic" doc:"Locale-resolved reading mnemonic (RichDoc v1 or null)"`
	UsageNote       humarichtext.NullableDocDTO    `json:"usageNote" doc:"Locale-resolved usage note (RichDoc v1 or null)"`
	Translations    map[string]VocabTranslationDTO `json:"translations" nullable:"false" doc:"All translations (mnemonics and usage notes) keyed by locale"`
	Tags            []VocabTagDTO                  `json:"tags" nullable:"false" doc:"Key-value metadata tags"`
	CreatedAt       time.Time                      `json:"createdAt" doc:"Creation timestamp in UTC ISO-8601 format"`
	UpdatedAt       time.Time                      `json:"updatedAt" doc:"Last update timestamp in UTC ISO-8601 format"`
}

// VocabListDTO wraps a cursor-paginated collection of vocabulary entries.
type VocabListDTO struct {
	Items      []VocabListItemDTO `json:"items" nullable:"false" doc:"Matching vocabulary entries"`
	Total      int                `json:"total" doc:"Total matching vocabulary entries"`
	NextCursor string             `json:"nextCursor,omitempty" doc:"Opaque pagination cursor"`
}

// ListVocabInput is the Huma request wrapper for GET /api/v1/vocab.
type ListVocabInput struct {
	Locale     string                       `query:"locale" default:"en" enum:"en,de" doc:"Display locale (de falls back to en)"`
	Query      string                       `query:"q" maxLength:"128" doc:"Search across written forms, kana readings, romaji, and glosses"`
	CommonOnly bool                         `query:"commonOnly" doc:"Return only common vocabulary entries"`
	POS        []string                     `query:"pos,explode" nullable:"false" maxItems:"20" enum:"noun,verb,i_adjective,na_adjective,adverb,particle,conjunction,interjection,expression,counter,pronoun,prefix,suffix,auxiliary" doc:"Filter by coarse part-of-speech category"`
	JLPT       []int                        `query:"jlpt,explode" nullable:"false" maxItems:"5" minimum:"1" maximum:"5" doc:"Filter by JLPT levels (1-5)"`
	KanjiID    string                       `query:"kanjiId" maxLength:"32" doc:"Filter to vocabulary containing this canonical kanji public ID"`
	TagKey     server.OptionalParam[string] `query:"tagKey" maxLength:"64" doc:"Filter by tag key"`
	TagValue   server.OptionalParam[string] `query:"tagValue" maxLength:"128" doc:"Filter by tag value (requires tagKey)"`
	Sort       string                       `query:"sort" enum:"relevance,frequency,jlpt,id" doc:"Sort order"`
	Order      string                       `query:"order" enum:"asc,desc" doc:"Sort direction (ignored for relevance)"`
	Limit      int                          `query:"limit" default:"50" minimum:"1" maximum:"100" doc:"Page size (1-100)"`
	Cursor     string                       `query:"cursor" maxLength:"128" doc:"Opaque pagination cursor"`
}

// ListVocabOutput is the Huma response for GET /api/v1/vocab.
type ListVocabOutput struct {
	Body VocabListDTO
}

// GetVocabInput is the Huma request wrapper for GET /api/v1/vocab/{vocabId}.
type GetVocabInput struct {
	VocabID string `path:"vocabId" minLength:"1" maxLength:"64" doc:"Public vocabulary identifier"`
	Locale  string `query:"locale" default:"en" enum:"en,de" doc:"Display locale (de falls back to en)"`
}

// GetVocabOutput is the Huma response for GET /api/v1/vocab/{vocabId}.
type GetVocabOutput struct {
	Body VocabDetailDTO
}

// CreateVocabBody is the JSON payload for POST /api/v1/vocab.
type CreateVocabBody struct {
	Forms         []VocabFormInputDTO                 `json:"forms,omitempty" nullable:"false" maxItems:"20" doc:"Optional written forms (omit or empty for kana-only words)"`
	Readings      []VocabReadingInputDTO              `json:"readings" nullable:"false" minItems:"1" maxItems:"20" doc:"Kana readings (at least one required)"`
	Senses        []VocabSenseInputDTO                `json:"senses" nullable:"false" minItems:"1" maxItems:"40" doc:"Ordered senses (at least one required)"`
	Translations  map[string]VocabTranslationInputDTO `json:"translations,omitempty" maxProperties:"16" doc:"Optional locale-keyed mnemonics and usage notes"`
	Tags          []VocabTagDTO                       `json:"tags,omitempty" nullable:"false" maxItems:"50" doc:"Optional key-value tags"`
	IsCommon      bool                                `json:"isCommon,omitempty" doc:"Whether this is a common word"`
	UsuallyKana   *bool                               `json:"usuallyKana,omitempty" doc:"Whether this word is usually written in kana"`
	FrequencyRank *int                                `json:"frequencyRank,omitempty" nullable:"true" minimum:"1" doc:"Optional frequency rank"`
	JLPTLevel     *int                                `json:"jlptLevel,omitempty" nullable:"true" minimum:"1" maximum:"5" doc:"Optional JLPT level (1-5)"`
}

// CreateVocabInput is the Huma request wrapper for POST /api/v1/vocab.
type CreateVocabInput struct {
	Body CreateVocabBody
}

// CreateVocabOutput is the Huma 201 Created response for POST /api/v1/vocab.
type CreateVocabOutput struct {
	Location string `header:"Location" doc:"Canonical URI of the created vocabulary entry"`
	Body     VocabDetailDTO
}

// PatchVocabBody is the JSON payload for PATCH /api/v1/vocab/{vocabId}.
type PatchVocabBody struct {
	Forms         server.PatchValue[[]VocabFormInputDTO]                 `json:"forms,omitzero" doc:"Replace written forms"`
	Readings      server.PatchValue[[]VocabReadingInputDTO]              `json:"readings,omitzero" doc:"Replace kana readings"`
	Senses        server.PatchValue[[]VocabSenseInputDTO]                `json:"senses,omitzero" doc:"Replace ordered senses"`
	Translations  server.PatchValue[map[string]VocabTranslationInputDTO] `json:"translations,omitzero" doc:"Replace translations"`
	Tags          server.PatchValue[[]VocabTagDTO]                       `json:"tags,omitzero" doc:"Replace tags"`
	IsCommon      server.PatchValue[bool]                                `json:"isCommon,omitzero" doc:"Update common flag"`
	UsuallyKana   server.PatchValue[bool]                                `json:"usuallyKana,omitzero" doc:"Update usually-kana flag"`
	FrequencyRank server.Optional[int]                                   `json:"frequencyRank,omitzero" doc:"Update or clear frequency rank"`
	JLPTLevel     server.Optional[int]                                   `json:"jlptLevel,omitzero" doc:"Update or clear JLPT level (1-5)"`
}

// PatchVocabInput is the Huma request wrapper for PATCH /api/v1/vocab/{vocabId}.
type PatchVocabInput struct {
	VocabID string `path:"vocabId" minLength:"1" maxLength:"64" doc:"Public vocabulary identifier"`
	Body    PatchVocabBody
}

// PatchVocabOutput is the Huma 200 OK response for PATCH /api/v1/vocab/{vocabId}.
type PatchVocabOutput struct {
	Body VocabDetailDTO
}

// DeleteVocabInput is the Huma request wrapper for DELETE /api/v1/vocab/{vocabId}.
type DeleteVocabInput struct {
	VocabID string `path:"vocabId" minLength:"1" maxLength:"64" doc:"Public vocabulary identifier"`
}

// DeleteVocabOutput is the Huma 204 No Content response for DELETE /api/v1/vocab/{vocabId}.
type DeleteVocabOutput struct{}

func toListFilter(in *ListVocabInput) ListFilter {
	f := ListFilter{
		Locale:     in.Locale,
		Query:      in.Query,
		CommonOnly: in.CommonOnly,
		POS:        in.POS,
		JLPTLevels: in.JLPT,
		KanjiID:    in.KanjiID,
		Sort:       SortBy(in.Sort),
		Order:      SortOrder(in.Order),
		Limit:      in.Limit,
		Cursor:     in.Cursor,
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

func toFormInputs(in []VocabFormInputDTO) []FormInput {
	out := make([]FormInput, 0, len(in))
	for _, f := range in {
		out = append(out, FormInput(f))
	}
	return out
}

func toReadingInputs(in []VocabReadingInputDTO) []ReadingInput {
	out := make([]ReadingInput, 0, len(in))
	for _, r := range in {
		out = append(out, ReadingInput(r))
	}
	return out
}

func toSenseInputs(in []VocabSenseInputDTO) []SenseInput {
	out := make([]SenseInput, 0, len(in))
	for _, s := range in {
		glosses := make(map[string][]GlossInput, len(s.Glosses))
		for loc, list := range s.Glosses {
			gOut := make([]GlossInput, 0, len(list))
			for _, g := range list {
				gOut = append(gOut, GlossInput(g))
			}
			glosses[loc] = gOut
		}
		out = append(out, SenseInput{
			POS:               s.POS,
			Misc:              s.Misc,
			Field:             s.Field,
			Dialect:           s.Dialect,
			AppliesToForms:    s.AppliesToForms,
			AppliesToReadings: s.AppliesToReadings,
			Glosses:           glosses,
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

func toTranslationInputs(in map[string]VocabTranslationInputDTO) (map[string]TranslationInput, []ValidationIssue) {
	out := make(map[string]TranslationInput, len(in))
	var issues []ValidationIssue
	for loc, tr := range in {
		mm, mmIssues := parseOptionalRichDoc("translations."+loc+".meaningMnemonic", tr.MeaningMnemonic, richtext.LimitsMnemonic)
		issues = append(issues, mmIssues...)
		rm, rmIssues := parseOptionalRichDoc("translations."+loc+".readingMnemonic", tr.ReadingMnemonic, richtext.LimitsMnemonic)
		issues = append(issues, rmIssues...)
		un, unIssues := parseOptionalRichDoc("translations."+loc+".usageNote", tr.UsageNote, richtext.LimitsNote)
		issues = append(issues, unIssues...)
		out[loc] = TranslationInput{
			MeaningMnemonic: mm,
			ReadingMnemonic: rm,
			UsageNote:       un,
		}
	}
	return out, issues
}

func toTagInputs(in []VocabTagDTO) []Tag {
	out := make([]Tag, 0, len(in))
	for _, t := range in {
		out = append(out, Tag(t))
	}
	return out
}

func toCreateInput(body CreateVocabBody) (CreateInput, []ValidationIssue) {
	translations, issues := toTranslationInputs(body.Translations)
	if len(issues) > 0 {
		return CreateInput{}, issues
	}
	return CreateInput{
		Forms:         toFormInputs(body.Forms),
		Readings:      toReadingInputs(body.Readings),
		Senses:        toSenseInputs(body.Senses),
		Translations:  translations,
		Tags:          toTagInputs(body.Tags),
		IsCommon:      body.IsCommon,
		UsuallyKana:   body.UsuallyKana,
		FrequencyRank: body.FrequencyRank,
		JLPTLevel:     body.JLPTLevel,
	}, nil
}

func toPatchInput(body PatchVocabBody) (PatchInput, []ValidationIssue) {
	var issues []ValidationIssue
	var p PatchInput
	if body.Forms.Set {
		if body.Forms.Null {
			issues = append(issues, ValidationIssue{Field: "forms", Code: "validation.not_null"})
		} else {
			v := toFormInputs(body.Forms.Value)
			p.Forms = &v
		}
	}
	if body.Readings.Set {
		if body.Readings.Null {
			issues = append(issues, ValidationIssue{Field: "readings", Code: "validation.not_null"})
		} else {
			v := toReadingInputs(body.Readings.Value)
			p.Readings = &v
		}
	}
	if body.Senses.Set {
		if body.Senses.Null {
			issues = append(issues, ValidationIssue{Field: "senses", Code: "validation.not_null"})
		} else {
			v := toSenseInputs(body.Senses.Value)
			p.Senses = &v
		}
	}
	if body.Translations.Set {
		if body.Translations.Null {
			issues = append(issues, ValidationIssue{Field: "translations", Code: "validation.not_null"})
		} else {
			v, trIssues := toTranslationInputs(body.Translations.Value)
			issues = append(issues, trIssues...)
			p.Translations = &v
		}
	}
	if body.Tags.Set {
		if body.Tags.Null {
			issues = append(issues, ValidationIssue{Field: "tags", Code: "validation.not_null"})
		} else {
			v := toTagInputs(body.Tags.Value)
			p.Tags = &v
		}
	}
	if body.IsCommon.Set {
		if body.IsCommon.Null {
			issues = append(issues, ValidationIssue{Field: "isCommon", Code: "validation.not_null"})
		} else {
			v := body.IsCommon.Value
			p.IsCommon = &v
		}
	}
	if body.UsuallyKana.Set {
		if body.UsuallyKana.Null {
			issues = append(issues, ValidationIssue{Field: "usuallyKana", Code: "validation.not_null"})
		} else {
			v := body.UsuallyKana.Value
			p.UsuallyKana = &v
		}
	}
	if body.FrequencyRank.Set {
		p.FrequencyRank = PatchField[int]{
			Set:   true,
			Null:  body.FrequencyRank.Null,
			Value: body.FrequencyRank.Value,
		}
	}
	if body.JLPTLevel.Set {
		p.JLPTLevel = PatchField[int]{
			Set:   true,
			Null:  body.JLPTLevel.Null,
			Value: body.JLPTLevel.Value,
		}
	}
	return p, issues
}

func toVocabListDTO(res ListResult) VocabListDTO {
	items := make([]VocabListItemDTO, 0, len(res.Items))
	for _, it := range res.Items {
		primaryGlosses := make([]string, 0, len(it.PrimaryGlosses))
		primaryGlosses = append(primaryGlosses, it.PrimaryGlosses...)
		pos := make([]string, 0, len(it.POS))
		pos = append(pos, it.POS...)
		kanjiForms := make([]string, 0, len(it.KanjiForms))
		kanjiForms = append(kanjiForms, it.KanjiForms...)
		tags := make([]VocabTagDTO, 0, len(it.Tags))
		for _, tg := range it.Tags {
			tags = append(tags, VocabTagDTO(tg))
		}
		items = append(items, VocabListItemDTO{
			ID:             it.ID,
			DisplayForm:    it.DisplayForm,
			PrimaryReading: it.PrimaryReading,
			IsCommon:       it.IsCommon,
			UsuallyKana:    it.UsuallyKana,
			FrequencyRank:  it.FrequencyRank,
			JLPTLevel:      it.JLPTLevel,
			ResolvedLocale: it.ResolvedLocale,
			PrimaryGlosses: primaryGlosses,
			POS:            pos,
			KanjiForms:     kanjiForms,
			Tags:           tags,
			CreatedAt:      it.CreatedAt.UTC(),
			UpdatedAt:      it.UpdatedAt.UTC(),
		})
	}
	return VocabListDTO{
		Items:      items,
		Total:      res.Total,
		NextCursor: res.NextCursor,
	}
}

func toVocabDetailDTO(v Vocab) VocabDetailDTO {
	forms := make([]VocabFormDTO, 0, len(v.Forms))
	for _, f := range v.Forms {
		info := make([]string, 0, len(f.InfoTags))
		info = append(info, f.InfoTags...)
		pri := make([]string, 0, len(f.PriorityTags))
		pri = append(pri, f.PriorityTags...)
		forms = append(forms, VocabFormDTO{
			Text:         f.Text,
			IsPrimary:    f.IsPrimary,
			IsCommon:     f.IsCommon,
			IsSearchOnly: f.IsSearchOnly,
			InfoTags:     info,
			PriorityTags: pri,
			SortOrder:    f.SortOrder,
		})
	}
	readings := make([]VocabReadingDTO, 0, len(v.Readings))
	for _, r := range v.Readings {
		info := make([]string, 0, len(r.InfoTags))
		info = append(info, r.InfoTags...)
		pri := make([]string, 0, len(r.PriorityTags))
		pri = append(pri, r.PriorityTags...)
		applies := make([]string, 0, len(r.AppliesToForms))
		applies = append(applies, r.AppliesToForms...)
		readings = append(readings, VocabReadingDTO{
			Text:           r.Text,
			IsPrimary:      r.IsPrimary,
			IsCommon:       r.IsCommon,
			IsSearchOnly:   r.IsSearchOnly,
			NoKanji:        r.NoKanji,
			InfoTags:       info,
			PriorityTags:   pri,
			AppliesToForms: applies,
			SortOrder:      r.SortOrder,
		})
	}
	senses := make([]VocabSenseDTO, 0, len(v.Senses))
	for _, s := range v.Senses {
		pos := make([]string, 0, len(s.POS))
		pos = append(pos, s.POS...)
		misc := make([]string, 0, len(s.Misc))
		misc = append(misc, s.Misc...)
		field := make([]string, 0, len(s.Field))
		field = append(field, s.Field...)
		dialect := make([]string, 0, len(s.Dialect))
		dialect = append(dialect, s.Dialect...)
		af := make([]string, 0, len(s.AppliesToForms))
		af = append(af, s.AppliesToForms...)
		ar := make([]string, 0, len(s.AppliesToReadings))
		ar = append(ar, s.AppliesToReadings...)
		glosses := make([]VocabGlossDTO, 0, len(s.Glosses))
		for _, g := range s.Glosses {
			glosses = append(glosses, VocabGlossDTO(g))
		}
		gByLoc := make(map[string][]VocabGlossDTO, len(s.GlossesByLocale))
		for loc, list := range s.GlossesByLocale {
			gOut := make([]VocabGlossDTO, 0, len(list))
			for _, g := range list {
				gOut = append(gOut, VocabGlossDTO(g))
			}
			gByLoc[loc] = gOut
		}
		senses = append(senses, VocabSenseDTO{
			SortOrder:         s.SortOrder,
			POS:               pos,
			Misc:              misc,
			Field:             field,
			Dialect:           dialect,
			AppliesToForms:    af,
			AppliesToReadings: ar,
			ResolvedLocale:    s.ResolvedLocale,
			Glosses:           glosses,
			GlossesByLocale:   gByLoc,
		})
	}
	kanjiRefs := make([]VocabKanjiRefDTO, 0, len(v.Kanji))
	for _, k := range v.Kanji {
		kanjiRefs = append(kanjiRefs, VocabKanjiRefDTO(k))
	}
	translations := make(map[string]VocabTranslationDTO, len(v.Translations))
	for loc, tr := range v.Translations {
		translations[loc] = VocabTranslationDTO{
			Locale:          tr.Locale,
			MeaningMnemonic: humarichtext.NewNullableDocDTO(tr.MeaningMnemonic),
			ReadingMnemonic: humarichtext.NewNullableDocDTO(tr.ReadingMnemonic),
			UsageNote:       humarichtext.NewNullableDocDTO(tr.UsageNote),
		}
	}
	tags := make([]VocabTagDTO, 0, len(v.Tags))
	for _, tg := range v.Tags {
		tags = append(tags, VocabTagDTO(tg))
	}
	return VocabDetailDTO{
		ID:              v.ID,
		DisplayForm:     v.DisplayForm,
		PrimaryReading:  v.PrimaryReading,
		IsCommon:        v.IsCommon,
		UsuallyKana:     v.UsuallyKana,
		FrequencyRank:   v.FrequencyRank,
		JLPTLevel:       v.JLPTLevel,
		Forms:           forms,
		Readings:        readings,
		Senses:          senses,
		Kanji:           kanjiRefs,
		ResolvedLocale:  v.ResolvedLocale,
		MeaningMnemonic: humarichtext.NewNullableDocDTO(v.MeaningMnemonic),
		ReadingMnemonic: humarichtext.NewNullableDocDTO(v.ReadingMnemonic),
		UsageNote:       humarichtext.NewNullableDocDTO(v.UsageNote),
		Translations:    translations,
		Tags:            tags,
		CreatedAt:       v.CreatedAt.UTC(),
		UpdatedAt:       v.UpdatedAt.UTC(),
	}
}
