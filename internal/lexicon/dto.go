package lexicon

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"time"

	"github.com/danielgtaylor/huma/v2"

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

// LexiconVocabEntryDTO holds vocab-specific fields on a unified lexicon list item.
type LexiconVocabEntryDTO struct {
	DisplayForm    string   `json:"displayForm" doc:"Display headword (kana-first for usually-kana words)"`
	PrimaryReading string   `json:"primaryReading" doc:"Primary kana reading"`
	IsCommon       bool     `json:"isCommon" doc:"Whether this is a common word"`
	UsuallyKana    bool     `json:"usuallyKana" doc:"Whether this word is usually written in kana"`
	FrequencyRank  *int     `json:"frequencyRank,omitempty" nullable:"true" doc:"Optional frequency rank"`
	JLPTLevel      *int     `json:"jlptLevel,omitempty" nullable:"true" doc:"JLPT level (1-5)"`
	PrimaryGlosses []string `json:"primaryGlosses" nullable:"false" doc:"Locale-resolved primary sense glosses"`
	POS            []string `json:"pos" nullable:"false" doc:"Canonical part-of-speech codes"`
	KanjiForms     []string `json:"kanjiForms" nullable:"false" doc:"Non-search-only written kanji forms"`
}

// LexiconKanjiListItemDTO represents a kanji variant of LexiconEntryListItemDTO.
type LexiconKanjiListItemDTO struct {
	ID             string               `json:"id" doc:"Public lexicon entry identifier"`
	Kind           string               `json:"kind" const:"kanji" doc:"Entry discriminator"`
	Character      *string              `json:"character,omitempty" nullable:"true" doc:"Unicode character"`
	StrokeCount    int                  `json:"strokeCount" doc:"Total stroke count"`
	ResolvedLocale string               `json:"resolvedLocale" doc:"Locale resolved for localized text"`
	Tags           []LexiconTagDTO      `json:"tags" nullable:"false" doc:"Key-value metadata tags"`
	Kanji          LexiconKanjiEntryDTO `json:"kanji" doc:"Kanji summary payload"`
	CreatedAt      time.Time            `json:"createdAt" doc:"Creation timestamp in UTC ISO-8601 format"`
	UpdatedAt      time.Time            `json:"updatedAt" doc:"Last update timestamp in UTC ISO-8601 format"`
}

// LexiconRadicalListItemDTO represents a radical variant of LexiconEntryListItemDTO.
type LexiconRadicalListItemDTO struct {
	ID             string                 `json:"id" doc:"Public lexicon entry identifier"`
	Kind           string                 `json:"kind" const:"radical" doc:"Entry discriminator"`
	Character      *string                `json:"character,omitempty" nullable:"true" doc:"Unicode character, if any"`
	StrokeCount    int                    `json:"strokeCount" doc:"Total stroke count"`
	ResolvedLocale string                 `json:"resolvedLocale" doc:"Locale resolved for localized text"`
	Tags           []LexiconTagDTO        `json:"tags" nullable:"false" doc:"Key-value metadata tags"`
	Radical        LexiconRadicalEntryDTO `json:"radical" doc:"Radical summary payload"`
	CreatedAt      time.Time              `json:"createdAt" doc:"Creation timestamp in UTC ISO-8601 format"`
	UpdatedAt      time.Time              `json:"updatedAt" doc:"Last update timestamp in UTC ISO-8601 format"`
}

// LexiconVocabListItemDTO represents a vocab variant of LexiconEntryListItemDTO.
type LexiconVocabListItemDTO struct {
	ID             string               `json:"id" doc:"Public lexicon entry identifier"`
	Kind           string               `json:"kind" const:"vocab" doc:"Entry discriminator"`
	ResolvedLocale string               `json:"resolvedLocale" doc:"Locale resolved for localized text"`
	Tags           []LexiconTagDTO      `json:"tags" nullable:"false" doc:"Key-value metadata tags"`
	Vocab          LexiconVocabEntryDTO `json:"vocab" doc:"Vocabulary summary payload"`
	CreatedAt      time.Time            `json:"createdAt" doc:"Creation timestamp in UTC ISO-8601 format"`
	UpdatedAt      time.Time            `json:"updatedAt" doc:"Last update timestamp in UTC ISO-8601 format"`
}

// LexiconEntryListItemDTO is a discriminated union (oneOf + discriminator.mapping)
// of kanji, radical, and vocab items in unified lexicon list responses.
type LexiconEntryListItemDTO struct {
	Kind    string
	Kanji   *LexiconKanjiListItemDTO
	Radical *LexiconRadicalListItemDTO
	Vocab   *LexiconVocabListItemDTO
}

// Schema exposes an OpenAPI 3.1 discriminated oneOf schema with full $ref mappings
// so openapi-typescript emits a clean TypeScript discriminated union.
func (LexiconEntryListItemDTO) Schema(r huma.Registry) *huma.Schema {
	kRef := r.Schema(reflect.TypeFor[LexiconKanjiListItemDTO](), true, "")
	rRef := r.Schema(reflect.TypeFor[LexiconRadicalListItemDTO](), true, "")
	vRef := r.Schema(reflect.TypeFor[LexiconVocabListItemDTO](), true, "")
	return &huma.Schema{
		OneOf: []*huma.Schema{kRef, rRef, vRef},
		Discriminator: &huma.Discriminator{
			PropertyName: "kind",
			Mapping: map[string]string{
				string(EntryKindKanji):   kRef.Ref,
				string(EntryKindRadical): rRef.Ref,
				string(EntryKindVocab):   vRef.Ref,
			},
		},
	}
}

// MarshalJSON serializes the active lexicon entry variant.
func (d LexiconEntryListItemDTO) MarshalJSON() ([]byte, error) {
	switch {
	case d.Kanji != nil:
		return json.Marshal(d.Kanji)
	case d.Radical != nil:
		return json.Marshal(d.Radical)
	case d.Vocab != nil:
		return json.Marshal(d.Vocab)
	default:
		return nil, fmt.Errorf("lexicon: empty LexiconEntryListItemDTO variant %q", d.Kind)
	}
}

// UnmarshalJSON peeks the discriminator and decodes into the matching variant.
func (d *LexiconEntryListItemDTO) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	var peek struct {
		Kind string `json:"kind"`
	}
	if err := json.Unmarshal(trimmed, &peek); err != nil {
		return err
	}
	switch EntryKind(peek.Kind) {
	case EntryKindKanji:
		var k LexiconKanjiListItemDTO
		if err := json.Unmarshal(trimmed, &k); err != nil {
			return err
		}
		*d = LexiconEntryListItemDTO{Kind: peek.Kind, Kanji: &k}
		return nil
	case EntryKindRadical:
		var r LexiconRadicalListItemDTO
		if err := json.Unmarshal(trimmed, &r); err != nil {
			return err
		}
		*d = LexiconEntryListItemDTO{Kind: peek.Kind, Radical: &r}
		return nil
	case EntryKindVocab:
		var v LexiconVocabListItemDTO
		if err := json.Unmarshal(trimmed, &v); err != nil {
			return err
		}
		*d = LexiconEntryListItemDTO{Kind: peek.Kind, Vocab: &v}
		return nil
	default:
		return fmt.Errorf("lexicon: unknown LexiconEntryListItemDTO kind %q", peek.Kind)
	}
}

// LexiconEntryListDTO wraps a cursor-paginated collection of mixed kanji, radical, and vocab entries.
type LexiconEntryListDTO struct {
	Items        []LexiconEntryListItemDTO `json:"items" nullable:"false" doc:"Matching kanji, radical, and vocab entries"`
	Total        int                       `json:"total" doc:"Total matching entries across all pages"`
	KanjiTotal   int                       `json:"kanjiTotal" doc:"Total matching kanji across all pages"`
	RadicalTotal int                       `json:"radicalTotal" doc:"Total matching radicals across all pages"`
	VocabTotal   int                       `json:"vocabTotal" doc:"Total matching vocabulary entries across all pages"`
	NextCursor   string                    `json:"nextCursor,omitempty" doc:"Opaque cursor for fetching the next page"`
}

// ListLexiconEntriesInput is the Huma request wrapper for GET /api/v1/lexicon/entries.
type ListLexiconEntriesInput struct {
	Locale     string                    `query:"locale" default:"en" enum:"en,de" doc:"Display locale (de falls back to en)"`
	Kind       string                    `query:"kind" enum:"kanji,radical,vocab" doc:"Optional entry kind filter (kanji, radical, or vocab)"`
	Query      string                    `query:"q" maxLength:"128" doc:"Search across kanji, radicals, and vocabulary"`
	MinStrokes server.OptionalParam[int] `query:"minStrokes" minimum:"1" maximum:"64" doc:"Minimum stroke count (excludes vocab)"`
	MaxStrokes server.OptionalParam[int] `query:"maxStrokes" minimum:"1" maximum:"64" doc:"Maximum stroke count (excludes vocab)"`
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
		VocabTotal:   res.VocabTotal,
		NextCursor:   res.NextCursor,
	}
}

func toLexiconEntryListItemDTO(item EntryListItem) LexiconEntryListItemDTO {
	tags := make([]LexiconTagDTO, 0, len(item.Tags))
	for _, tag := range item.Tags {
		tags = append(tags, LexiconTagDTO(tag))
	}

	switch item.Kind {
	case EntryKindKanji:
		var kDTO LexiconKanjiEntryDTO
		if item.Kanji != nil {
			meanings := make([]LexiconKanjiMeaningDTO, 0, len(item.Kanji.Meanings))
			for _, m := range item.Kanji.Meanings {
				meanings = append(meanings, LexiconKanjiMeaningDTO(m))
			}
			readings := make([]LexiconKanjiReadingDTO, 0, len(item.Kanji.Readings))
			for _, r := range item.Kanji.Readings {
				readings = append(readings, LexiconKanjiReadingDTO(r))
			}
			kDTO = LexiconKanjiEntryDTO{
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
		return LexiconEntryListItemDTO{
			Kind: string(EntryKindKanji),
			Kanji: &LexiconKanjiListItemDTO{
				ID:             item.ID,
				Kind:           string(EntryKindKanji),
				Character:      item.Character,
				StrokeCount:    item.StrokeCount,
				ResolvedLocale: item.ResolvedLocale,
				Tags:           tags,
				Kanji:          kDTO,
				CreatedAt:      item.CreatedAt.UTC(),
				UpdatedAt:      item.UpdatedAt.UTC(),
			},
		}
	case EntryKindRadical:
		var rDTO LexiconRadicalEntryDTO
		if item.Radical != nil {
			positions := make([]string, 0, len(item.Radical.Positions))
			positions = append(positions, item.Radical.Positions...)
			rDTO = LexiconRadicalEntryDTO{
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
			Kind: string(EntryKindRadical),
			Radical: &LexiconRadicalListItemDTO{
				ID:             item.ID,
				Kind:           string(EntryKindRadical),
				Character:      item.Character,
				StrokeCount:    item.StrokeCount,
				ResolvedLocale: item.ResolvedLocale,
				Tags:           tags,
				Radical:        rDTO,
				CreatedAt:      item.CreatedAt.UTC(),
				UpdatedAt:      item.UpdatedAt.UTC(),
			},
		}
	default:
		var vDTO LexiconVocabEntryDTO
		if item.Vocab != nil {
			pg := make([]string, 0, len(item.Vocab.PrimaryGlosses))
			pg = append(pg, item.Vocab.PrimaryGlosses...)
			pos := make([]string, 0, len(item.Vocab.POS))
			pos = append(pos, item.Vocab.POS...)
			kf := make([]string, 0, len(item.Vocab.KanjiForms))
			kf = append(kf, item.Vocab.KanjiForms...)
			vDTO = LexiconVocabEntryDTO{
				DisplayForm:    item.Vocab.DisplayForm,
				PrimaryReading: item.Vocab.PrimaryReading,
				IsCommon:       item.Vocab.IsCommon,
				UsuallyKana:    item.Vocab.UsuallyKana,
				FrequencyRank:  item.Vocab.FrequencyRank,
				JLPTLevel:      item.Vocab.JLPTLevel,
				PrimaryGlosses: pg,
				POS:            pos,
				KanjiForms:     kf,
			}
		}
		return LexiconEntryListItemDTO{
			Kind: string(EntryKindVocab),
			Vocab: &LexiconVocabListItemDTO{
				ID:             item.ID,
				Kind:           string(EntryKindVocab),
				ResolvedLocale: item.ResolvedLocale,
				Tags:           tags,
				Vocab:          vDTO,
				CreatedAt:      item.CreatedAt.UTC(),
				UpdatedAt:      item.UpdatedAt.UTC(),
			},
		}
	}
}
