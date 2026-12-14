package lexicon

import (
	"time"

	"github.com/vulpeculaconst/momiji/internal/server"
)

// LexiconTagDTO is the public HTTP JSON representation of a key-value lexicon tag.
type LexiconTagDTO struct {
	Key   string `json:"key" doc:"Tag key"`
	Value string `json:"value" doc:"Tag value (empty string for flag-style tags)"`
}

// LexiconKanjiReadingDTO is the public HTTP JSON representation of a kanji reading.
type LexiconKanjiReadingDTO struct {
	Type      string `json:"type" enum:"on,kun,nanori" doc:"Reading classification (on, kun, or nanori)"`
	Reading   string `json:"reading" doc:"Kana reading stem"`
	Okurigana string `json:"okurigana" doc:"Okurigana suffix (empty if none)"`
	IsPrimary bool   `json:"isPrimary" doc:"Whether this is a primary reading"`
	IsJoyo    bool   `json:"isJoyo" doc:"Whether this is an official Joyo reading"`
	SortOrder int    `json:"sortOrder" doc:"Display sort order"`
}

// LexiconKanjiMeaningDTO is the public HTTP JSON representation of a localized kanji meaning.
type LexiconKanjiMeaningDTO struct {
	Text      string `json:"text" doc:"Localized kanji meaning"`
	IsPrimary bool   `json:"isPrimary" doc:"Whether this is a primary meaning"`
	SortOrder int    `json:"sortOrder" doc:"Display sort order"`
}

// LexiconKanjiEntryDTO holds kanji-specific fields on a unified lexicon list item.
type LexiconKanjiEntryDTO struct {
	Codepoint       string                   `json:"codepoint" doc:"Unicode codepoint (e.g. U+6D77)"`
	KangxiRadicalID *string                  `json:"kangxiRadicalId,omitempty" nullable:"true" doc:"Public ID of traditional Kangxi radical"`
	JLPTLevel       *int                     `json:"jlptLevel,omitempty" nullable:"true" doc:"JLPT level (1=N1 to 5=N5)"`
	JoyoGrade       *int                     `json:"joyoGrade,omitempty" nullable:"true" doc:"Joyo school grade (1-8)"`
	FrequencyRank   *int                     `json:"frequencyRank,omitempty" nullable:"true" doc:"Corpus frequency rank"`
	CompositionType *string                  `json:"compositionType,omitempty" nullable:"true" enum:"pictograph,ideograph,compound_ideograph,phono_semantic,derivative,borrowing" doc:"Rikusho composition type"`
	Meanings        []LexiconKanjiMeaningDTO `json:"meanings" nullable:"false" doc:"Locale-resolved meanings"`
	Readings        []LexiconKanjiReadingDTO `json:"readings" nullable:"false" doc:"Kanji readings"`
}

// LexiconRadicalEntryDTO holds radical-specific fields on a unified lexicon list item.
type LexiconRadicalEntryDTO struct {
	Slug               string   `json:"slug" doc:"Unique ASCII kebab-case slug"`
	KangxiNumber       *int     `json:"kangxiNumber,omitempty" nullable:"true" doc:"Kangxi dictionary radical number (1-214), if applicable"`
	CanonicalRadicalID *string  `json:"canonicalRadicalId,omitempty" nullable:"true" doc:"Canonical radical public identifier for variants"`
	JapaneseName       string   `json:"japaneseName" doc:"Japanese name"`
	Positions          []string `json:"positions" nullable:"false" doc:"Applicable structural positions"`
	Name               string   `json:"name" doc:"Localized radical name"`
	Mnemonic           string   `json:"mnemonic" doc:"Localized mnemonic"`
}

// LexiconEntryListItemDTO is a single kanji or radical entry in unified list responses.
type LexiconEntryListItemDTO struct {
	ID             string                  `json:"id" doc:"Public lexicon entry identifier"`
	Kind           string                  `json:"kind" enum:"kanji,radical" doc:"Entry kind (kanji or radical)"`
	Character      *string                 `json:"character,omitempty" nullable:"true" doc:"Unicode character, if any"`
	StrokeCount    int                     `json:"strokeCount" doc:"Total stroke count"`
	ResolvedLocale string                  `json:"resolvedLocale" doc:"Locale resolved for localized text"`
	Tags           []LexiconTagDTO         `json:"tags" nullable:"false" doc:"Key-value metadata tags"`
	Kanji          *LexiconKanjiEntryDTO   `json:"kanji,omitempty" doc:"Kanji summary payload when kind is kanji"`
	Radical        *LexiconRadicalEntryDTO `json:"radical,omitempty" doc:"Radical summary payload when kind is radical"`
	CreatedAt      time.Time               `json:"createdAt" doc:"Creation timestamp in UTC ISO-8601 format"`
	UpdatedAt      time.Time               `json:"updatedAt" doc:"Last update timestamp in UTC ISO-8601 format"`
}

// LexiconEntryListDTO wraps a cursor-paginated collection of mixed kanji and radical entries.
type LexiconEntryListDTO struct {
	Items        []LexiconEntryListItemDTO `json:"items" nullable:"false" doc:"Matching kanji and radical entries"`
	Total        int                       `json:"total" doc:"Total matching entries across all pages"`
	KanjiTotal   int                       `json:"kanjiTotal" doc:"Total matching kanji across all pages"`
	RadicalTotal int                       `json:"radicalTotal" doc:"Total matching radicals across all pages"`
	NextCursor   string                    `json:"nextCursor,omitempty" doc:"Opaque cursor for fetching the next page"`
}

// ListLexiconEntriesInput is the Huma request wrapper for GET /api/v1/lexicon/entries.
type ListLexiconEntriesInput struct {
	Locale     string                    `query:"locale" default:"en" enum:"en,de" doc:"Display locale (de falls back to en)"`
	Kind       string                    `query:"kind" enum:"kanji,radical" doc:"Optional entry kind filter (kanji or radical)"`
	Query      string                    `query:"q" maxLength:"128" doc:"Search across kanji and radicals using shared or scoped search syntax"`
	MinStrokes server.OptionalParam[int] `query:"minStrokes" minimum:"1" maximum:"64" doc:"Minimum stroke count"`
	MaxStrokes server.OptionalParam[int] `query:"maxStrokes" minimum:"1" maximum:"64" doc:"Maximum stroke count"`
	Sort       string                    `query:"sort" enum:"relevance,strokes,id" doc:"Sort order"`
	Order      string                    `query:"order" enum:"asc,desc" doc:"Sort direction (asc or desc; defaults to asc; ignored for relevance)"`
	Limit      int                       `query:"limit" default:"50" minimum:"1" maximum:"100" doc:"Maximum items per page (1-100)"`
	Cursor     string                    `query:"cursor" maxLength:"128" doc:"Opaque keyset pagination cursor"`
}

// ListLexiconEntriesOutput is the Huma response for GET /api/v1/lexicon/entries.
type ListLexiconEntriesOutput struct {
	Body LexiconEntryListDTO
}

func toListFilter(in *ListLexiconEntriesInput) ListFilter {
	f := ListFilter{
		Locale: in.Locale,
		Kind:   EntryKind(in.Kind),
		Query:  in.Query,
		Sort:   SortBy(in.Sort),
		Order:  SortOrder(in.Order),
		Limit:  in.Limit,
		Cursor: in.Cursor,
	}
	if in.MinStrokes.IsSet {
		v := in.MinStrokes.Value
		f.MinStrokes = &v
	}
	if in.MaxStrokes.IsSet {
		v := in.MaxStrokes.Value
		f.MaxStrokes = &v
	}
	return f
}

func toLexiconEntryListDTO(res ListResult) LexiconEntryListDTO {
	items := make([]LexiconEntryListItemDTO, 0, len(res.Items))
	for _, item := range res.Items {
		items = append(items, toLexiconEntryListItemDTO(item))
	}
	return LexiconEntryListDTO{
		Items:        items,
		Total:        res.Total,
		KanjiTotal:   res.KanjiTotal,
		RadicalTotal: res.RadicalTotal,
		NextCursor:   res.NextCursor,
	}
}

func toLexiconEntryListItemDTO(item EntryListItem) LexiconEntryListItemDTO {
	tags := make([]LexiconTagDTO, 0, len(item.Tags))
	for _, tag := range item.Tags {
		tags = append(tags, LexiconTagDTO(tag))
	}

	var kanjiDTO *LexiconKanjiEntryDTO
	if item.Kanji != nil {
		meanings := make([]LexiconKanjiMeaningDTO, 0, len(item.Kanji.Meanings))
		for _, m := range item.Kanji.Meanings {
			meanings = append(meanings, LexiconKanjiMeaningDTO(m))
		}
		readings := make([]LexiconKanjiReadingDTO, 0, len(item.Kanji.Readings))
		for _, r := range item.Kanji.Readings {
			readings = append(readings, LexiconKanjiReadingDTO(r))
		}
		kanjiDTO = &LexiconKanjiEntryDTO{
			Codepoint:       item.Kanji.Codepoint,
			KangxiRadicalID: item.Kanji.KangxiRadicalID,
			JLPTLevel:       item.Kanji.JLPTLevel,
			JoyoGrade:       item.Kanji.JoyoGrade,
			FrequencyRank:   item.Kanji.FrequencyRank,
			CompositionType: item.Kanji.CompositionType,
			Meanings:        meanings,
			Readings:        readings,
		}
	}

	var radicalDTO *LexiconRadicalEntryDTO
	if item.Radical != nil {
		positions := make([]string, 0, len(item.Radical.Positions))
		positions = append(positions, item.Radical.Positions...)
		radicalDTO = &LexiconRadicalEntryDTO{
			Slug:               item.Radical.Slug,
			KangxiNumber:       item.Radical.KangxiNumber,
			CanonicalRadicalID: item.Radical.CanonicalRadicalID,
			JapaneseName:       item.Radical.JapaneseName,
			Positions:          positions,
			Name:               item.Radical.Name,
			Mnemonic:           item.Radical.Mnemonic,
		}
	}

	return LexiconEntryListItemDTO{
		ID:             item.ID,
		Kind:           string(item.Kind),
		Character:      item.Character,
		StrokeCount:    item.StrokeCount,
		ResolvedLocale: item.ResolvedLocale,
		Tags:           tags,
		Kanji:          kanjiDTO,
		Radical:        radicalDTO,
		CreatedAt:      item.CreatedAt.UTC(),
		UpdatedAt:      item.UpdatedAt.UTC(),
	}
}
