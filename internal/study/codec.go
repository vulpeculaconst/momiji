package study

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

// storedRichDoc encodes canonical RichDoc v1 JSON (or null) and decodes both
// legacy plain-text string snapshots and RichDoc v1 JSON objects/strings.
type storedRichDoc struct {
	doc *richtext.Document
}

func toStoredRichDoc(doc *richtext.Document) *storedRichDoc {
	if doc == nil {
		return nil
	}
	return &storedRichDoc{doc: doc}
}

func (s *storedRichDoc) toDoc() *richtext.Document {
	if s == nil {
		return nil
	}
	return s.doc
}

func (s *storedRichDoc) MarshalJSON() ([]byte, error) {
	if s == nil || s.doc == nil {
		return []byte("null"), nil
	}
	return []byte(s.doc.MarshalCanonical()), nil
}

func (s *storedRichDoc) UnmarshalJSON(data []byte) error {
	if len(data) == 0 || string(data) == "null" {
		s.doc = nil
		return nil
	}
	if data[0] == '"' {
		var raw string
		if err := json.Unmarshal(data, &raw); err != nil {
			return err
		}
		doc, err := richtext.ParseStoredLegacy(raw)
		if err != nil {
			if strings.HasPrefix(strings.TrimSpace(raw), "{") {
				doc, err = richtext.FromPlainText(raw, richtext.LimitsNote)
				if err != nil {
					return err
				}
			} else {
				return err
			}
		}
		s.doc = doc
		return nil
	}
	doc, err := richtext.ParseStored(string(data))
	if err != nil {
		return err
	}
	s.doc = doc
	return nil
}

type storedSessionSettings struct {
	Modality          Modality          `json:"modality"`
	MeaningStrictness MeaningStrictness `json:"meaningStrictness"`
	ReadingStrictness ReadingStrictness `json:"readingStrictness"`
	OkuriganaMode     OkuriganaMode     `json:"okuriganaMode"`
}

type storedSessionConfig struct {
	Order       QueueOrder            `json:"order"`
	RetryMissed bool                  `json:"retryMissed"`
	CardTypes   []CardType            `json:"cardTypes"`
	Locale      string                `json:"locale,omitempty"`
	MaxEntries  *int                  `json:"maxEntries,omitempty"`
	Settings    storedSessionSettings `json:"settings"`
}

type storedSourceMeta struct {
	Kind                  SourceKind `json:"kind"`
	CollectionID          string     `json:"collectionId,omitempty"`
	CollectionTitle       string     `json:"collectionTitle,omitempty"`
	IncludeSubcollections bool       `json:"includeSubcollections,omitempty"`
	ActiveLocale          string     `json:"activeLocale,omitempty"`
}

type storedMeaningItem struct {
	Text      string                     `json:"text"`
	IsPrimary bool                       `json:"isPrimary"`
	Source    entryoverlay.OverlaySource `json:"source"`
}

type storedReadingItem struct {
	Reading   string                     `json:"reading"`
	Okurigana string                     `json:"okurigana"`
	IsPrimary bool                       `json:"isPrimary"`
	IsJoyo    bool                       `json:"isJoyo"`
	Source    entryoverlay.OverlaySource `json:"source"`
}

type storedCardComponentRef struct {
	ComponentID string                 `json:"componentId"`
	Kind        entryoverlay.EntryKind `json:"kind"`
	Character   *string                `json:"character,omitempty"`
	Slug        *string                `json:"slug,omitempty"`
	DisplayName string                 `json:"displayName"`
	Role        string                 `json:"role"`
	Position    *string                `json:"position,omitempty"`
	SortOrder   int                    `json:"sortOrder"`
}

type storedRadicalOriginKanjiRef struct {
	EntryID        string `json:"entryId"`
	Character      string `json:"character"`
	PrimaryMeaning string `json:"primaryMeaning"`
}

type storedRadicalNamingPayload struct {
	Character             string                       `json:"character"`
	Slug                  string                       `json:"slug"`
	JapaneseName          string                       `json:"japaneseName,omitempty"`
	StrokeCount           int                          `json:"strokeCount"`
	KangxiNumber          *int                         `json:"kangxiNumber,omitempty"`
	Positions             []string                     `json:"positions"`
	OriginKanji           *storedRadicalOriginKanjiRef `json:"originKanji,omitempty"`
	ActiveLocale          string                       `json:"activeLocale"`
	ResolvedMeaningLocale string                       `json:"resolvedMeaningLocale"`
	Meanings              []storedMeaningItem          `json:"meanings"`
	MeaningMnemonic       *storedRichDoc               `json:"meaningMnemonic"`
	MeaningMnemonicLocale string                       `json:"meaningMnemonicLocale"`
	MeaningMnemonicSource entryoverlay.OverlaySource   `json:"meaningMnemonicSource"`
	DeckNote              *storedRichDoc               `json:"deckNote,omitempty"`
	SourceCollectionID    string                       `json:"sourceCollectionId,omitempty"`
	SourceCollectionTitle string                       `json:"sourceCollectionTitle,omitempty"`
}

type storedWritingReadingCue struct {
	ReadingType entryoverlay.ReadingType `json:"readingType"`
	Reading     string                   `json:"reading"`
	Okurigana   string                   `json:"okurigana"`
}

type storedKanjiWritingPayload struct {
	Character             string                     `json:"character"`
	StrokeCount           int                        `json:"strokeCount"`
	StrokePaths           []string                   `json:"strokePaths"`
	ActiveLocale          string                     `json:"activeLocale"`
	ResolvedMeaningLocale string                     `json:"resolvedMeaningLocale"`
	Meanings              []string                   `json:"meanings"`
	Readings              []storedWritingReadingCue  `json:"readings"`
	MeaningMnemonic       *storedRichDoc             `json:"meaningMnemonic"`
	MeaningMnemonicLocale string                     `json:"meaningMnemonicLocale"`
	MeaningMnemonicSource entryoverlay.OverlaySource `json:"meaningMnemonicSource"`
	DeckNote              *storedRichDoc             `json:"deckNote,omitempty"`
	Components            []storedCardComponentRef   `json:"components"`
	JLPTLevel             *int                       `json:"jlptLevel,omitempty"`
	JoyoGrade             *int                       `json:"joyoGrade,omitempty"`
	SourceCollectionID    string                     `json:"sourceCollectionId,omitempty"`
	SourceCollectionTitle string                     `json:"sourceCollectionTitle,omitempty"`
}

type storedKanjiMeaningPayload struct {
	Character             string                     `json:"character"`
	ActiveLocale          string                     `json:"activeLocale"`
	ResolvedMeaningLocale string                     `json:"resolvedMeaningLocale"`
	Meanings              []storedMeaningItem        `json:"meanings"`
	MeaningMnemonic       *storedRichDoc             `json:"meaningMnemonic"`
	MeaningMnemonicLocale string                     `json:"meaningMnemonicLocale"`
	MeaningMnemonicSource entryoverlay.OverlaySource `json:"meaningMnemonicSource"`
	DeckNote              *storedRichDoc             `json:"deckNote,omitempty"`
	Components            []storedCardComponentRef   `json:"components"`
	StrokeCount           int                        `json:"strokeCount"`
	JLPTLevel             *int                       `json:"jlptLevel,omitempty"`
	JoyoGrade             *int                       `json:"joyoGrade,omitempty"`
	SourceCollectionID    string                     `json:"sourceCollectionId,omitempty"`
	SourceCollectionTitle string                     `json:"sourceCollectionTitle,omitempty"`
}

type storedKanjiReadingPayload struct {
	Character             string                     `json:"character"`
	ReadingType           entryoverlay.ReadingType   `json:"readingType"`
	ActiveLocale          string                     `json:"activeLocale"`
	Readings              []storedReadingItem        `json:"readings"`
	ReadingMnemonic       *storedRichDoc             `json:"readingMnemonic"`
	ReadingMnemonicLocale string                     `json:"readingMnemonicLocale"`
	ReadingMnemonicSource entryoverlay.OverlaySource `json:"readingMnemonicSource"`
	Meanings              []string                   `json:"meanings"`
	DeckNote              *storedRichDoc             `json:"deckNote,omitempty"`
	Components            []storedCardComponentRef   `json:"components"`
	SourceCollectionID    string                     `json:"sourceCollectionId,omitempty"`
	SourceCollectionTitle string                     `json:"sourceCollectionTitle,omitempty"`
}

type storedFuriganaSegment struct {
	Text string `json:"text"`
	Ruby string `json:"ruby,omitempty"`
}

type storedVocabSenseRef struct {
	SortOrder int      `json:"sortOrder"`
	POS       []string `json:"pos"`
	Glosses   []string `json:"glosses"`
}

type storedVocabKanjiChipRef struct {
	EntryID        string `json:"entryId"`
	Character      string `json:"character"`
	PrimaryMeaning string `json:"primaryMeaning"`
}

type storedVocabMeaningPayload struct {
	DisplayForm           string                     `json:"displayForm"`
	PrimaryReading        string                     `json:"primaryReading"`
	FuriganaSegments      []storedFuriganaSegment    `json:"furiganaSegments"`
	UsuallyKana           bool                       `json:"usuallyKana"`
	ActiveLocale          string                     `json:"activeLocale"`
	ResolvedMeaningLocale string                     `json:"resolvedMeaningLocale"`
	Meanings              []storedMeaningItem        `json:"meanings"`
	Senses                []storedVocabSenseRef      `json:"senses"`
	MeaningMnemonic       *storedRichDoc             `json:"meaningMnemonic"`
	MeaningMnemonicLocale string                     `json:"meaningMnemonicLocale"`
	MeaningMnemonicSource entryoverlay.OverlaySource `json:"meaningMnemonicSource"`
	DeckNote              *storedRichDoc             `json:"deckNote,omitempty"`
	Kanji                 []storedVocabKanjiChipRef  `json:"kanji"`
	ParentKanjiID         *string                    `json:"parentKanjiId,omitempty"`
	SourceCollectionID    string                     `json:"sourceCollectionId,omitempty"`
	SourceCollectionTitle string                     `json:"sourceCollectionTitle,omitempty"`
}

type storedVocabReadingPayload struct {
	DisplayForm           string                     `json:"displayForm"`
	PrimaryReading        string                     `json:"primaryReading"`
	FuriganaSegments      []storedFuriganaSegment    `json:"furiganaSegments"`
	ActiveLocale          string                     `json:"activeLocale"`
	Readings              []storedReadingItem        `json:"readings"`
	ReadingMnemonic       *storedRichDoc             `json:"readingMnemonic"`
	ReadingMnemonicLocale string                     `json:"readingMnemonicLocale"`
	ReadingMnemonicSource entryoverlay.OverlaySource `json:"readingMnemonicSource"`
	Meanings              []string                   `json:"meanings"`
	Senses                []storedVocabSenseRef      `json:"senses"`
	DeckNote              *storedRichDoc             `json:"deckNote,omitempty"`
	Kanji                 []storedVocabKanjiChipRef  `json:"kanji"`
	ParentKanjiID         *string                    `json:"parentKanjiId,omitempty"`
	SourceCollectionID    string                     `json:"sourceCollectionId,omitempty"`
	SourceCollectionTitle string                     `json:"sourceCollectionTitle,omitempty"`
}

type vocabFuriganaWireSegment struct {
	Ruby string `json:"ruby"`
	Rt   string `json:"rt,omitempty"`
}

func decodeVocabFuriganaSegments(raw, fallbackDisplayForm string) []FuriganaSegment {
	if raw != "" {
		var wire []vocabFuriganaWireSegment
		if err := json.Unmarshal([]byte(raw), &wire); err == nil && len(wire) > 0 {
			out := make([]FuriganaSegment, 0, len(wire))
			for _, w := range wire {
				if w.Ruby == "" && w.Rt == "" {
					continue
				}
				out = append(out, FuriganaSegment{Text: w.Ruby, Ruby: w.Rt})
			}
			if len(out) > 0 {
				return out
			}
		}
	}
	if fallbackDisplayForm == "" {
		return make([]FuriganaSegment, 0)
	}
	return []FuriganaSegment{{Text: fallbackDisplayForm}}
}

func encodeSourceMeta(m SourceMeta) (string, error) {
	raw, err := json.Marshal(storedSourceMeta(m))
	if err != nil {
		return "", fmt.Errorf("study: marshal source meta: %w", err)
	}
	return string(raw), nil
}

func decodeSourceMeta(raw string) (SourceMeta, error) {
	var s storedSourceMeta
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return SourceMeta{}, fmt.Errorf("%w: decode source meta: %w", ErrIncompatibleCardPayload, err)
	}
	return SourceMeta(s), nil
}

func encodeSessionConfig(c SessionConfig) (string, error) {
	raw, err := json.Marshal(storedSessionConfig{
		Order:       c.Order,
		RetryMissed: c.RetryMissed,
		CardTypes:   c.CardTypes,
		Locale:      c.Locale,
		MaxEntries:  c.MaxEntries,
		Settings:    storedSessionSettings(c.Settings),
	})
	if err != nil {
		return "", fmt.Errorf("study: marshal session config: %w", err)
	}
	return string(raw), nil
}

func decodeSessionConfig(raw string) (SessionConfig, error) {
	var s storedSessionConfig
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return SessionConfig{}, fmt.Errorf("%w: decode session config: %w", ErrIncompatibleCardPayload, err)
	}
	return SessionConfig{
		Order:       s.Order,
		RetryMissed: s.RetryMissed,
		CardTypes:   s.CardTypes,
		Locale:      s.Locale,
		MaxEntries:  s.MaxEntries,
		Settings:    SessionSettings(s.Settings),
	}, nil
}

func encodeCardPayload(cardType CardType, payload any) (string, error) {
	switch cardType {
	case CardRadicalNaming:
		p, ok := payload.(RadicalNamingPayload)
		if !ok {
			return "", fmt.Errorf("%w: invalid radical_naming payload type %T", ErrIncompatibleCardPayload, payload)
		}
		meanings := make([]storedMeaningItem, 0, len(p.Meanings))
		for _, m := range p.Meanings {
			meanings = append(meanings, storedMeaningItem(m))
		}
		var origin *storedRadicalOriginKanjiRef
		if p.OriginKanji != nil {
			o := storedRadicalOriginKanjiRef(*p.OriginKanji)
			origin = &o
		}
		raw, err := json.Marshal(storedRadicalNamingPayload{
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
			MeaningMnemonic:       toStoredRichDoc(p.MeaningMnemonic),
			MeaningMnemonicLocale: p.MeaningMnemonicLocale,
			MeaningMnemonicSource: p.MeaningMnemonicSource,
			DeckNote:              toStoredRichDoc(p.DeckNote),
			SourceCollectionID:    p.SourceCollectionID,
			SourceCollectionTitle: p.SourceCollectionTitle,
		})
		if err != nil {
			return "", fmt.Errorf("study: marshal radical_naming payload: %w", err)
		}
		return string(raw), nil
	case CardKanjiWriting:
		p, ok := payload.(KanjiWritingPayload)
		if !ok {
			return "", fmt.Errorf("%w: invalid kanji_writing payload type %T", ErrIncompatibleCardPayload, payload)
		}
		readings := make([]storedWritingReadingCue, 0, len(p.Readings))
		for _, r := range p.Readings {
			readings = append(readings, storedWritingReadingCue(r))
		}
		raw, err := json.Marshal(storedKanjiWritingPayload{
			Character:             p.Character,
			StrokeCount:           p.StrokeCount,
			StrokePaths:           nonNilStrings(p.StrokePaths),
			ActiveLocale:          p.ActiveLocale,
			ResolvedMeaningLocale: p.ResolvedMeaningLocale,
			Meanings:              nonNilStrings(p.Meanings),
			Readings:              readings,
			MeaningMnemonic:       toStoredRichDoc(p.MeaningMnemonic),
			MeaningMnemonicLocale: p.MeaningMnemonicLocale,
			MeaningMnemonicSource: p.MeaningMnemonicSource,
			DeckNote:              toStoredRichDoc(p.DeckNote),
			Components:            toStoredComponents(p.Components),
			JLPTLevel:             p.JLPTLevel,
			JoyoGrade:             p.JoyoGrade,
			SourceCollectionID:    p.SourceCollectionID,
			SourceCollectionTitle: p.SourceCollectionTitle,
		})
		if err != nil {
			return "", fmt.Errorf("study: marshal kanji_writing payload: %w", err)
		}
		return string(raw), nil
	case CardKanjiMeaning:
		p, ok := payload.(KanjiMeaningPayload)
		if !ok {
			return "", fmt.Errorf("%w: invalid kanji_meaning payload type %T", ErrIncompatibleCardPayload, payload)
		}
		meanings := make([]storedMeaningItem, 0, len(p.Meanings))
		for _, m := range p.Meanings {
			meanings = append(meanings, storedMeaningItem(m))
		}
		raw, err := json.Marshal(storedKanjiMeaningPayload{
			Character:             p.Character,
			ActiveLocale:          p.ActiveLocale,
			ResolvedMeaningLocale: p.ResolvedMeaningLocale,
			Meanings:              meanings,
			MeaningMnemonic:       toStoredRichDoc(p.MeaningMnemonic),
			MeaningMnemonicLocale: p.MeaningMnemonicLocale,
			MeaningMnemonicSource: p.MeaningMnemonicSource,
			DeckNote:              toStoredRichDoc(p.DeckNote),
			Components:            toStoredComponents(p.Components),
			StrokeCount:           p.StrokeCount,
			JLPTLevel:             p.JLPTLevel,
			JoyoGrade:             p.JoyoGrade,
			SourceCollectionID:    p.SourceCollectionID,
			SourceCollectionTitle: p.SourceCollectionTitle,
		})
		if err != nil {
			return "", fmt.Errorf("study: marshal kanji_meaning payload: %w", err)
		}
		return string(raw), nil
	case CardKanjiReading:
		p, ok := payload.(KanjiReadingPayload)
		if !ok {
			return "", fmt.Errorf("%w: invalid kanji_reading payload type %T", ErrIncompatibleCardPayload, payload)
		}
		readings := make([]storedReadingItem, 0, len(p.Readings))
		for _, r := range p.Readings {
			readings = append(readings, storedReadingItem(r))
		}
		meanings := make([]string, len(p.Meanings))
		copy(meanings, p.Meanings)
		raw, err := json.Marshal(storedKanjiReadingPayload{
			Character:             p.Character,
			ReadingType:           p.ReadingType,
			ActiveLocale:          p.ActiveLocale,
			Readings:              readings,
			ReadingMnemonic:       toStoredRichDoc(p.ReadingMnemonic),
			ReadingMnemonicLocale: p.ReadingMnemonicLocale,
			ReadingMnemonicSource: p.ReadingMnemonicSource,
			Meanings:              meanings,
			DeckNote:              toStoredRichDoc(p.DeckNote),
			Components:            toStoredComponents(p.Components),
			SourceCollectionID:    p.SourceCollectionID,
			SourceCollectionTitle: p.SourceCollectionTitle,
		})
		if err != nil {
			return "", fmt.Errorf("study: marshal kanji_reading payload: %w", err)
		}
		return string(raw), nil
	case CardVocabMeaning:
		p, ok := payload.(VocabMeaningPayload)
		if !ok {
			return "", fmt.Errorf("%w: invalid vocab_meaning payload type %T", ErrIncompatibleCardPayload, payload)
		}
		meanings := make([]storedMeaningItem, 0, len(p.Meanings))
		for _, m := range p.Meanings {
			meanings = append(meanings, storedMeaningItem(m))
		}
		raw, err := json.Marshal(storedVocabMeaningPayload{
			DisplayForm:           p.DisplayForm,
			PrimaryReading:        p.PrimaryReading,
			FuriganaSegments:      toStoredFurigana(p.FuriganaSegments),
			UsuallyKana:           p.UsuallyKana,
			ActiveLocale:          p.ActiveLocale,
			ResolvedMeaningLocale: p.ResolvedMeaningLocale,
			Meanings:              meanings,
			Senses:                toStoredVocabSenses(p.Senses),
			MeaningMnemonic:       toStoredRichDoc(p.MeaningMnemonic),
			MeaningMnemonicLocale: p.MeaningMnemonicLocale,
			MeaningMnemonicSource: p.MeaningMnemonicSource,
			DeckNote:              toStoredRichDoc(p.DeckNote),
			Kanji:                 toStoredVocabKanji(p.Kanji),
			ParentKanjiID:         p.ParentKanjiID,
			SourceCollectionID:    p.SourceCollectionID,
			SourceCollectionTitle: p.SourceCollectionTitle,
		})
		if err != nil {
			return "", fmt.Errorf("study: marshal vocab_meaning payload: %w", err)
		}
		return string(raw), nil
	case CardVocabReading:
		p, ok := payload.(VocabReadingPayload)
		if !ok {
			return "", fmt.Errorf("%w: invalid vocab_reading payload type %T", ErrIncompatibleCardPayload, payload)
		}
		readings := make([]storedReadingItem, 0, len(p.Readings))
		for _, r := range p.Readings {
			readings = append(readings, storedReadingItem(r))
		}
		meanings := make([]string, len(p.Meanings))
		copy(meanings, p.Meanings)
		raw, err := json.Marshal(storedVocabReadingPayload{
			DisplayForm:           p.DisplayForm,
			PrimaryReading:        p.PrimaryReading,
			FuriganaSegments:      toStoredFurigana(p.FuriganaSegments),
			ActiveLocale:          p.ActiveLocale,
			Readings:              readings,
			ReadingMnemonic:       toStoredRichDoc(p.ReadingMnemonic),
			ReadingMnemonicLocale: p.ReadingMnemonicLocale,
			ReadingMnemonicSource: p.ReadingMnemonicSource,
			Meanings:              meanings,
			Senses:                toStoredVocabSenses(p.Senses),
			DeckNote:              toStoredRichDoc(p.DeckNote),
			Kanji:                 toStoredVocabKanji(p.Kanji),
			ParentKanjiID:         p.ParentKanjiID,
			SourceCollectionID:    p.SourceCollectionID,
			SourceCollectionTitle: p.SourceCollectionTitle,
		})
		if err != nil {
			return "", fmt.Errorf("study: marshal vocab_reading payload: %w", err)
		}
		return string(raw), nil
	default:
		return "", fmt.Errorf("%w: unsupported card type %q", ErrIncompatibleCardPayload, cardType)
	}
}

// DecodeCardPayload deserializes a persisted card payload strictly by card type and version.
func DecodeCardPayload(cardType CardType, version int, raw []byte) (any, error) {
	if version != PayloadVersionV1 {
		return nil, fmt.Errorf("%w: unsupported payload version %d for %s", ErrIncompatibleCardPayload, version, cardType)
	}
	switch cardType {
	case CardRadicalNaming:
		var s storedRadicalNamingPayload
		if err := json.Unmarshal(raw, &s); err != nil {
			return nil, fmt.Errorf("%w: decode radical_naming payload: %w", ErrIncompatibleCardPayload, err)
		}
		meanings := make([]MeaningItem, 0, len(s.Meanings))
		for _, m := range s.Meanings {
			meanings = append(meanings, MeaningItem(m))
		}
		var origin *RadicalOriginKanjiRef
		if s.OriginKanji != nil {
			o := RadicalOriginKanjiRef(*s.OriginKanji)
			origin = &o
		}
		return RadicalNamingPayload{
			Character:             s.Character,
			Slug:                  s.Slug,
			JapaneseName:          s.JapaneseName,
			StrokeCount:           s.StrokeCount,
			KangxiNumber:          s.KangxiNumber,
			Positions:             nonNilStrings(s.Positions),
			OriginKanji:           origin,
			ActiveLocale:          s.ActiveLocale,
			ResolvedMeaningLocale: s.ResolvedMeaningLocale,
			Meanings:              meanings,
			MeaningMnemonic:       s.MeaningMnemonic.toDoc(),
			MeaningMnemonicLocale: s.MeaningMnemonicLocale,
			MeaningMnemonicSource: s.MeaningMnemonicSource,
			DeckNote:              s.DeckNote.toDoc(),
			SourceCollectionID:    s.SourceCollectionID,
			SourceCollectionTitle: s.SourceCollectionTitle,
		}, nil
	case CardKanjiWriting:
		var s storedKanjiWritingPayload
		if err := json.Unmarshal(raw, &s); err != nil {
			return nil, fmt.Errorf("%w: decode kanji_writing payload: %w", ErrIncompatibleCardPayload, err)
		}
		readings := make([]WritingReadingCue, 0, len(s.Readings))
		for _, r := range s.Readings {
			readings = append(readings, WritingReadingCue(r))
		}
		return KanjiWritingPayload{
			Character:             s.Character,
			StrokeCount:           s.StrokeCount,
			StrokePaths:           nonNilStrings(s.StrokePaths),
			ActiveLocale:          s.ActiveLocale,
			ResolvedMeaningLocale: s.ResolvedMeaningLocale,
			Meanings:              nonNilStrings(s.Meanings),
			Readings:              readings,
			MeaningMnemonic:       s.MeaningMnemonic.toDoc(),
			MeaningMnemonicLocale: s.MeaningMnemonicLocale,
			MeaningMnemonicSource: s.MeaningMnemonicSource,
			DeckNote:              s.DeckNote.toDoc(),
			Components:            fromStoredComponents(s.Components),
			JLPTLevel:             s.JLPTLevel,
			JoyoGrade:             s.JoyoGrade,
			SourceCollectionID:    s.SourceCollectionID,
			SourceCollectionTitle: s.SourceCollectionTitle,
		}, nil
	case CardKanjiMeaning:
		var s storedKanjiMeaningPayload
		if err := json.Unmarshal(raw, &s); err != nil {
			return nil, fmt.Errorf("%w: decode kanji_meaning payload: %w", ErrIncompatibleCardPayload, err)
		}
		meanings := make([]MeaningItem, 0, len(s.Meanings))
		for _, m := range s.Meanings {
			meanings = append(meanings, MeaningItem(m))
		}
		return KanjiMeaningPayload{
			Character:             s.Character,
			ActiveLocale:          s.ActiveLocale,
			ResolvedMeaningLocale: s.ResolvedMeaningLocale,
			Meanings:              meanings,
			MeaningMnemonic:       s.MeaningMnemonic.toDoc(),
			MeaningMnemonicLocale: s.MeaningMnemonicLocale,
			MeaningMnemonicSource: s.MeaningMnemonicSource,
			DeckNote:              s.DeckNote.toDoc(),
			Components:            fromStoredComponents(s.Components),
			StrokeCount:           s.StrokeCount,
			JLPTLevel:             s.JLPTLevel,
			JoyoGrade:             s.JoyoGrade,
			SourceCollectionID:    s.SourceCollectionID,
			SourceCollectionTitle: s.SourceCollectionTitle,
		}, nil
	case CardKanjiReading:
		var s storedKanjiReadingPayload
		if err := json.Unmarshal(raw, &s); err != nil {
			return nil, fmt.Errorf("%w: decode kanji_reading payload: %w", ErrIncompatibleCardPayload, err)
		}
		readings := make([]ReadingItem, 0, len(s.Readings))
		for _, r := range s.Readings {
			readings = append(readings, ReadingItem(r))
		}
		meanings := make([]string, len(s.Meanings))
		copy(meanings, s.Meanings)
		return KanjiReadingPayload{
			Character:             s.Character,
			ReadingType:           s.ReadingType,
			ActiveLocale:          s.ActiveLocale,
			Readings:              readings,
			ReadingMnemonic:       s.ReadingMnemonic.toDoc(),
			ReadingMnemonicLocale: s.ReadingMnemonicLocale,
			ReadingMnemonicSource: s.ReadingMnemonicSource,
			Meanings:              meanings,
			DeckNote:              s.DeckNote.toDoc(),
			Components:            fromStoredComponents(s.Components),
			SourceCollectionID:    s.SourceCollectionID,
			SourceCollectionTitle: s.SourceCollectionTitle,
		}, nil
	case CardVocabMeaning:
		var s storedVocabMeaningPayload
		if err := json.Unmarshal(raw, &s); err != nil {
			return nil, fmt.Errorf("%w: decode vocab_meaning payload: %w", ErrIncompatibleCardPayload, err)
		}
		meanings := make([]MeaningItem, 0, len(s.Meanings))
		for _, m := range s.Meanings {
			meanings = append(meanings, MeaningItem(m))
		}
		return VocabMeaningPayload{
			DisplayForm:           s.DisplayForm,
			PrimaryReading:        s.PrimaryReading,
			FuriganaSegments:      fromStoredFurigana(s.FuriganaSegments),
			UsuallyKana:           s.UsuallyKana,
			ActiveLocale:          s.ActiveLocale,
			ResolvedMeaningLocale: s.ResolvedMeaningLocale,
			Meanings:              meanings,
			Senses:                fromStoredVocabSenses(s.Senses),
			MeaningMnemonic:       s.MeaningMnemonic.toDoc(),
			MeaningMnemonicLocale: s.MeaningMnemonicLocale,
			MeaningMnemonicSource: s.MeaningMnemonicSource,
			DeckNote:              s.DeckNote.toDoc(),
			Kanji:                 fromStoredVocabKanji(s.Kanji),
			ParentKanjiID:         s.ParentKanjiID,
			SourceCollectionID:    s.SourceCollectionID,
			SourceCollectionTitle: s.SourceCollectionTitle,
		}, nil
	case CardVocabReading:
		var s storedVocabReadingPayload
		if err := json.Unmarshal(raw, &s); err != nil {
			return nil, fmt.Errorf("%w: decode vocab_reading payload: %w", ErrIncompatibleCardPayload, err)
		}
		readings := make([]ReadingItem, 0, len(s.Readings))
		for _, r := range s.Readings {
			readings = append(readings, ReadingItem(r))
		}
		meanings := make([]string, len(s.Meanings))
		copy(meanings, s.Meanings)
		return VocabReadingPayload{
			DisplayForm:           s.DisplayForm,
			PrimaryReading:        s.PrimaryReading,
			FuriganaSegments:      fromStoredFurigana(s.FuriganaSegments),
			ActiveLocale:          s.ActiveLocale,
			Readings:              readings,
			ReadingMnemonic:       s.ReadingMnemonic.toDoc(),
			ReadingMnemonicLocale: s.ReadingMnemonicLocale,
			ReadingMnemonicSource: s.ReadingMnemonicSource,
			Meanings:              meanings,
			Senses:                fromStoredVocabSenses(s.Senses),
			DeckNote:              s.DeckNote.toDoc(),
			Kanji:                 fromStoredVocabKanji(s.Kanji),
			ParentKanjiID:         s.ParentKanjiID,
			SourceCollectionID:    s.SourceCollectionID,
			SourceCollectionTitle: s.SourceCollectionTitle,
		}, nil
	default:
		return nil, fmt.Errorf("%w: unsupported card type %q", ErrIncompatibleCardPayload, cardType)
	}
}

func toStoredComponents(refs []CardComponentRef) []storedCardComponentRef {
	out := make([]storedCardComponentRef, 0, len(refs))
	for _, r := range refs {
		out = append(out, storedCardComponentRef(r))
	}
	return out
}

func fromStoredComponents(refs []storedCardComponentRef) []CardComponentRef {
	out := make([]CardComponentRef, 0, len(refs))
	for _, r := range refs {
		out = append(out, CardComponentRef(r))
	}
	return out
}

func toStoredFurigana(in []FuriganaSegment) []storedFuriganaSegment {
	out := make([]storedFuriganaSegment, 0, len(in))
	for _, s := range in {
		out = append(out, storedFuriganaSegment(s))
	}
	return out
}

func fromStoredFurigana(in []storedFuriganaSegment) []FuriganaSegment {
	out := make([]FuriganaSegment, 0, len(in))
	for _, s := range in {
		out = append(out, FuriganaSegment(s))
	}
	return out
}

func toStoredVocabSenses(in []VocabSenseRef) []storedVocabSenseRef {
	out := make([]storedVocabSenseRef, 0, len(in))
	for _, s := range in {
		pos := make([]string, len(s.POS))
		copy(pos, s.POS)
		gl := make([]string, len(s.Glosses))
		copy(gl, s.Glosses)
		out = append(out, storedVocabSenseRef{
			SortOrder: s.SortOrder,
			POS:       pos,
			Glosses:   gl,
		})
	}
	return out
}

func fromStoredVocabSenses(in []storedVocabSenseRef) []VocabSenseRef {
	out := make([]VocabSenseRef, 0, len(in))
	for _, s := range in {
		pos := make([]string, len(s.POS))
		copy(pos, s.POS)
		gl := make([]string, len(s.Glosses))
		copy(gl, s.Glosses)
		out = append(out, VocabSenseRef{
			SortOrder: s.SortOrder,
			POS:       pos,
			Glosses:   gl,
		})
	}
	return out
}

func toStoredVocabKanji(in []VocabKanjiChipRef) []storedVocabKanjiChipRef {
	out := make([]storedVocabKanjiChipRef, 0, len(in))
	for _, k := range in {
		out = append(out, storedVocabKanjiChipRef(k))
	}
	return out
}

func fromStoredVocabKanji(in []storedVocabKanjiChipRef) []VocabKanjiChipRef {
	out := make([]VocabKanjiChipRef, 0, len(in))
	for _, k := range in {
		out = append(out, VocabKanjiChipRef(k))
	}
	return out
}
