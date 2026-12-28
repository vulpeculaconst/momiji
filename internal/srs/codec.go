package srs

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strings"

	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/internal/fsrs"
	"github.com/vulpeculaconst/momiji/internal/studycard"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

const learnedTargetsVersionV1 = 1

type LearnedReadingTarget struct {
	ReadingType entryoverlay.ReadingType
	Reading     string
	Okurigana   string
}

type LearnedTargets struct {
	Version     int
	Meanings    []string
	Readings    []LearnedReadingTarget
	StrokeCount int
}

type storedLearnedReadingTarget struct {
	ReadingType string `json:"readingType"`
	Reading     string `json:"reading"`
	Okurigana   string `json:"okurigana,omitempty"`
}

type storedLearnedTargets struct {
	Version     int                          `json:"version"`
	Meanings    []string                     `json:"meanings,omitempty"`
	Readings    []storedLearnedReadingTarget `json:"readings,omitempty"`
	StrokeCount int                          `json:"strokeCount,omitempty"`
}

func encodeFSRSWeights(w fsrs.Weights) (string, error) {
	arr := make([]float64, fsrs.WeightsLen)
	for i, val := range w {
		if math.IsNaN(val) || math.IsInf(val, 0) {
			return "", fmt.Errorf("%w: w[%d] must be finite", fsrs.ErrInvalidWeights, i)
		}
		arr[i] = val
	}
	b, err := json.Marshal(arr)
	if err != nil {
		return "", fmt.Errorf("srs: encode fsrs weights: %w", err)
	}
	return string(b), nil
}

func decodeFSRSWeights(raw string) (fsrs.Weights, error) {
	var zero fsrs.Weights
	dec := json.NewDecoder(bytes.NewBufferString(raw))
	dec.DisallowUnknownFields()

	var arr []float64
	if err := dec.Decode(&arr); err != nil {
		return zero, fmt.Errorf("%w: decode weights json: %w", fsrs.ErrInvalidWeights, err)
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return zero, fmt.Errorf("%w: trailing data in weights json", fsrs.ErrInvalidWeights)
	}
	if len(arr) != fsrs.WeightsLen {
		return zero, fmt.Errorf("%w: expected %d weights, got %d", fsrs.ErrInvalidWeights, fsrs.WeightsLen, len(arr))
	}
	var w fsrs.Weights
	for i, val := range arr {
		if math.IsNaN(val) || math.IsInf(val, 0) {
			return zero, fmt.Errorf("%w: w[%d] must be finite", fsrs.ErrInvalidWeights, i)
		}
		w[i] = val
	}
	return w, nil
}

// BuildLearnedTargetsFromPayload captures a compact snapshot of the meanings, readings,
// and/or stroke count taught when a facet graduated so future overlay drift can be detected.
func BuildLearnedTargetsFromPayload(cardType studycard.CardType, payload any) (string, error) {
	wire := storedLearnedTargets{Version: learnedTargetsVersionV1}

	switch cardType {
	case studycard.CardRadicalNaming:
		p, ok := payload.(studycard.RadicalNamingPayload)
		if !ok {
			if ptr, okPtr := payload.(*studycard.RadicalNamingPayload); okPtr && ptr != nil {
				p = *ptr
			} else {
				return "", fmt.Errorf("%w: expected radical_naming payload", ErrIncompatiblePayload)
			}
		}
		wire.Meanings = meaningItemTexts(p.Meanings)

	case studycard.CardKanjiMeaning:
		p, ok := payload.(studycard.KanjiMeaningPayload)
		if !ok {
			if ptr, okPtr := payload.(*studycard.KanjiMeaningPayload); okPtr && ptr != nil {
				p = *ptr
			} else {
				return "", fmt.Errorf("%w: expected kanji_meaning payload", ErrIncompatiblePayload)
			}
		}
		wire.Meanings = meaningItemTexts(p.Meanings)

	case studycard.CardKanjiReading:
		p, ok := payload.(studycard.KanjiReadingPayload)
		if !ok {
			if ptr, okPtr := payload.(*studycard.KanjiReadingPayload); okPtr && ptr != nil {
				p = *ptr
			} else {
				return "", fmt.Errorf("%w: expected kanji_reading payload", ErrIncompatiblePayload)
			}
		}
		wire.Readings = readingItemTargets(p.ReadingType, p.Readings)

	case studycard.CardKanjiWriting:
		p, ok := payload.(studycard.KanjiWritingPayload)
		if !ok {
			if ptr, okPtr := payload.(*studycard.KanjiWritingPayload); okPtr && ptr != nil {
				p = *ptr
			} else {
				return "", fmt.Errorf("%w: expected kanji_writing payload", ErrIncompatiblePayload)
			}
		}
		wire.StrokeCount = p.StrokeCount
		wire.Meanings = nonEmptyTrimmed(p.Meanings)

	case studycard.CardVocabMeaning:
		p, ok := payload.(studycard.VocabMeaningPayload)
		if !ok {
			if ptr, okPtr := payload.(*studycard.VocabMeaningPayload); okPtr && ptr != nil {
				p = *ptr
			} else {
				return "", fmt.Errorf("%w: expected vocab_meaning payload", ErrIncompatiblePayload)
			}
		}
		wire.Meanings = meaningItemTexts(p.Meanings)

	case studycard.CardVocabReading:
		p, ok := payload.(studycard.VocabReadingPayload)
		if !ok {
			if ptr, okPtr := payload.(*studycard.VocabReadingPayload); okPtr && ptr != nil {
				p = *ptr
			} else {
				return "", fmt.Errorf("%w: expected vocab_reading payload", ErrIncompatiblePayload)
			}
		}
		wire.Readings = readingItemTargets(entryoverlay.ReadingTypeVocab, p.Readings)

	default:
		return "", fmt.Errorf("%w: unsupported card type %q", studycard.ErrUnsupportedCardType, cardType)
	}

	b, err := json.Marshal(wire)
	if err != nil {
		return "", fmt.Errorf("srs: encode learned targets: %w", err)
	}
	return string(b), nil
}

func decodeLearnedTargets(raw string) (LearnedTargets, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "{}" {
		return LearnedTargets{}, nil
	}
	dec := json.NewDecoder(bytes.NewBufferString(trimmed))
	dec.DisallowUnknownFields()

	var wire storedLearnedTargets
	if err := dec.Decode(&wire); err != nil {
		return LearnedTargets{}, fmt.Errorf("srs: decode learned targets: %w", err)
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return LearnedTargets{}, fmt.Errorf("srs: trailing data in learned targets")
	}

	out := LearnedTargets{
		Version:     wire.Version,
		Meanings:    wire.Meanings,
		StrokeCount: wire.StrokeCount,
	}
	if len(wire.Readings) > 0 {
		out.Readings = make([]LearnedReadingTarget, len(wire.Readings))
		for i, r := range wire.Readings {
			out.Readings[i] = LearnedReadingTarget{
				ReadingType: entryoverlay.ReadingType(r.ReadingType),
				Reading:     r.Reading,
				Okurigana:   r.Okurigana,
			}
		}
	}
	return out, nil
}

// parseStoredRichDoc strictly parses persisted RichDoc v1 JSON strings for lesson payloads.
func parseStoredRichDoc(raw string) (*richtext.Document, error) {
	doc, err := richtext.ParseStored(raw)
	if err != nil {
		return nil, fmt.Errorf("srs: parse stored rich doc: %w", err)
	}
	return doc, nil
}

func meaningItemTexts(items []studycard.MeaningItem) []string {
	if len(items) == 0 {
		return nil
	}
	out := make([]string, 0, len(items))
	for _, m := range items {
		t := strings.TrimSpace(m.Text)
		if t != "" {
			out = append(out, t)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func nonEmptyTrimmed(items []string) []string {
	if len(items) == 0 {
		return nil
	}
	out := make([]string, 0, len(items))
	for _, s := range items {
		t := strings.TrimSpace(s)
		if t != "" {
			out = append(out, t)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func readingItemTargets(rt entryoverlay.ReadingType, items []studycard.ReadingItem) []storedLearnedReadingTarget {
	if len(items) == 0 {
		return nil
	}
	out := make([]storedLearnedReadingTarget, 0, len(items))
	for _, r := range items {
		if strings.TrimSpace(r.Reading) == "" {
			continue
		}
		out = append(out, storedLearnedReadingTarget{
			ReadingType: string(rt),
			Reading:     r.Reading,
			Okurigana:   r.Okurigana,
		})
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// =============================================================================
// Lesson Intro Payload Codecs (strict RichDoc v1 JSON)
// =============================================================================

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
	doc, err := parseStoredRichDoc(string(data))
	if err != nil {
		return err
	}
	s.doc = doc
	return nil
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

type storedVocabKanjiReadingHint struct {
	KanjiEntryID    string                    `json:"kanjiEntryId"`
	KanjiCharacter  string                    `json:"kanjiCharacter"`
	CharIndex       int                       `json:"charIndex"`
	ReadingKana     string                    `json:"readingKana"`
	ReadingType     *entryoverlay.ReadingType `json:"readingType,omitempty"`
	IsIrregular     bool                      `json:"isIrregular"`
	ReusedFromKanji bool                      `json:"reusedFromKanji"`
	Source          string                    `json:"source"`
}

type storedAttachedVocabPreview struct {
	EntryID        string                        `json:"entryId"`
	DisplayForm    string                        `json:"displayForm"`
	PrimaryReading string                        `json:"primaryReading"`
	PrimaryMeaning string                        `json:"primaryMeaning"`
	Readings       []storedVocabKanjiReadingHint `json:"readings"`
}

type storedRadicalIntroPayload struct {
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

type storedKanjiIntroPayload struct {
	Character             string                       `json:"character"`
	StrokeCount           int                          `json:"strokeCount"`
	StrokePaths           []string                     `json:"strokePaths"`
	JLPTLevel             *int                         `json:"jlptLevel,omitempty"`
	JoyoGrade             *int                         `json:"joyoGrade,omitempty"`
	Components            []storedCardComponentRef     `json:"components"`
	ActiveLocale          string                       `json:"activeLocale"`
	ResolvedMeaningLocale string                       `json:"resolvedMeaningLocale"`
	Meanings              []storedMeaningItem          `json:"meanings"`
	Readings              []storedReadingItem          `json:"readings"`
	MeaningMnemonic       *storedRichDoc               `json:"meaningMnemonic"`
	MeaningMnemonicLocale string                       `json:"meaningMnemonicLocale"`
	MeaningMnemonicSource entryoverlay.OverlaySource   `json:"meaningMnemonicSource"`
	ReadingMnemonic       *storedRichDoc               `json:"readingMnemonic"`
	ReadingMnemonicLocale string                       `json:"readingMnemonicLocale"`
	ReadingMnemonicSource entryoverlay.OverlaySource   `json:"readingMnemonicSource"`
	DeckNote              *storedRichDoc               `json:"deckNote,omitempty"`
	AttachedVocab         []storedAttachedVocabPreview `json:"attachedVocab"`
	SourceCollectionID    string                       `json:"sourceCollectionId,omitempty"`
	SourceCollectionTitle string                       `json:"sourceCollectionTitle,omitempty"`
}

type storedVocabIntroPayload struct {
	DisplayForm           string                        `json:"displayForm"`
	PrimaryReading        string                        `json:"primaryReading"`
	FuriganaSegments      []storedFuriganaSegment       `json:"furiganaSegments"`
	UsuallyKana           bool                          `json:"usuallyKana"`
	ActiveLocale          string                        `json:"activeLocale"`
	ResolvedMeaningLocale string                        `json:"resolvedMeaningLocale"`
	Meanings              []storedMeaningItem           `json:"meanings"`
	Senses                []storedVocabSenseRef         `json:"senses"`
	Readings              []storedReadingItem           `json:"readings"`
	Kanji                 []storedVocabKanjiChipRef     `json:"kanji"`
	KanjiReadingHints     []storedVocabKanjiReadingHint `json:"kanjiReadingHints"`
	MeaningMnemonic       *storedRichDoc                `json:"meaningMnemonic"`
	MeaningMnemonicLocale string                        `json:"meaningMnemonicLocale"`
	MeaningMnemonicSource entryoverlay.OverlaySource    `json:"meaningMnemonicSource"`
	ReadingMnemonic       *storedRichDoc                `json:"readingMnemonic"`
	ReadingMnemonicLocale string                        `json:"readingMnemonicLocale"`
	ReadingMnemonicSource entryoverlay.OverlaySource    `json:"readingMnemonicSource"`
	DeckNote              *storedRichDoc                `json:"deckNote,omitempty"`
	ParentKanjiID         *string                       `json:"parentKanjiId,omitempty"`
	SourceCollectionID    string                        `json:"sourceCollectionId,omitempty"`
	SourceCollectionTitle string                        `json:"sourceCollectionTitle,omitempty"`
}

func encodeIntroPayload(kind entryoverlay.EntryKind, payload any) (string, error) {
	switch kind {
	case entryoverlay.EntryKindRadical:
		p, ok := payload.(RadicalIntroPayload)
		if !ok {
			return "", fmt.Errorf("%w: invalid radical intro payload type %T", ErrIncompatiblePayload, payload)
		}
		var origin *storedRadicalOriginKanjiRef
		if p.OriginKanji != nil {
			o := storedRadicalOriginKanjiRef(*p.OriginKanji)
			origin = &o
		}
		b, err := json.Marshal(storedRadicalIntroPayload{
			Character:             p.Character,
			Slug:                  p.Slug,
			JapaneseName:          p.JapaneseName,
			StrokeCount:           p.StrokeCount,
			KangxiNumber:          p.KangxiNumber,
			Positions:             studycard.NonNilStrings(p.Positions),
			OriginKanji:           origin,
			ActiveLocale:          p.ActiveLocale,
			ResolvedMeaningLocale: p.ResolvedMeaningLocale,
			Meanings:              toStoredMeaningItems(p.Meanings),
			MeaningMnemonic:       toStoredRichDoc(p.MeaningMnemonic),
			MeaningMnemonicLocale: p.MeaningMnemonicLocale,
			MeaningMnemonicSource: p.MeaningMnemonicSource,
			DeckNote:              toStoredRichDoc(p.DeckNote),
			SourceCollectionID:    p.SourceCollectionID,
			SourceCollectionTitle: p.SourceCollectionTitle,
		})
		if err != nil {
			return "", fmt.Errorf("srs: encode radical intro payload: %w", err)
		}
		return string(b), nil

	case entryoverlay.EntryKindKanji:
		p, ok := payload.(KanjiIntroPayload)
		if !ok {
			return "", fmt.Errorf("%w: invalid kanji intro payload type %T", ErrIncompatiblePayload, payload)
		}
		attached := make([]storedAttachedVocabPreview, 0, len(p.AttachedVocab))
		for _, av := range p.AttachedVocab {
			attached = append(attached, storedAttachedVocabPreview{
				EntryID:        av.EntryID,
				DisplayForm:    av.DisplayForm,
				PrimaryReading: av.PrimaryReading,
				PrimaryMeaning: av.PrimaryMeaning,
				Readings:       toStoredKanjiReadingHints(av.Readings),
			})
		}
		b, err := json.Marshal(storedKanjiIntroPayload{
			Character:             p.Character,
			StrokeCount:           p.StrokeCount,
			StrokePaths:           studycard.NonNilStrings(p.StrokePaths),
			JLPTLevel:             p.JLPTLevel,
			JoyoGrade:             p.JoyoGrade,
			Components:            toStoredComponents(p.Components),
			ActiveLocale:          p.ActiveLocale,
			ResolvedMeaningLocale: p.ResolvedMeaningLocale,
			Meanings:              toStoredMeaningItems(p.Meanings),
			Readings:              toStoredReadingItems(p.Readings),
			MeaningMnemonic:       toStoredRichDoc(p.MeaningMnemonic),
			MeaningMnemonicLocale: p.MeaningMnemonicLocale,
			MeaningMnemonicSource: p.MeaningMnemonicSource,
			ReadingMnemonic:       toStoredRichDoc(p.ReadingMnemonic),
			ReadingMnemonicLocale: p.ReadingMnemonicLocale,
			ReadingMnemonicSource: p.ReadingMnemonicSource,
			DeckNote:              toStoredRichDoc(p.DeckNote),
			AttachedVocab:         attached,
			SourceCollectionID:    p.SourceCollectionID,
			SourceCollectionTitle: p.SourceCollectionTitle,
		})
		if err != nil {
			return "", fmt.Errorf("srs: encode kanji intro payload: %w", err)
		}
		return string(b), nil

	case entryoverlay.EntryKindVocab:
		p, ok := payload.(VocabIntroPayload)
		if !ok {
			return "", fmt.Errorf("%w: invalid vocab intro payload type %T", ErrIncompatiblePayload, payload)
		}
		b, err := json.Marshal(storedVocabIntroPayload{
			DisplayForm:           p.DisplayForm,
			PrimaryReading:        p.PrimaryReading,
			FuriganaSegments:      toStoredFuriganaSegments(p.FuriganaSegments),
			UsuallyKana:           p.UsuallyKana,
			ActiveLocale:          p.ActiveLocale,
			ResolvedMeaningLocale: p.ResolvedMeaningLocale,
			Meanings:              toStoredMeaningItems(p.Meanings),
			Senses:                toStoredVocabSenses(p.Senses),
			Readings:              toStoredReadingItems(p.Readings),
			Kanji:                 toStoredVocabKanjiChips(p.Kanji),
			KanjiReadingHints:     toStoredKanjiReadingHints(p.KanjiReadingHints),
			MeaningMnemonic:       toStoredRichDoc(p.MeaningMnemonic),
			MeaningMnemonicLocale: p.MeaningMnemonicLocale,
			MeaningMnemonicSource: p.MeaningMnemonicSource,
			ReadingMnemonic:       toStoredRichDoc(p.ReadingMnemonic),
			ReadingMnemonicLocale: p.ReadingMnemonicLocale,
			ReadingMnemonicSource: p.ReadingMnemonicSource,
			DeckNote:              toStoredRichDoc(p.DeckNote),
			ParentKanjiID:         p.ParentKanjiID,
			SourceCollectionID:    p.SourceCollectionID,
			SourceCollectionTitle: p.SourceCollectionTitle,
		})
		if err != nil {
			return "", fmt.Errorf("srs: encode vocab intro payload: %w", err)
		}
		return string(b), nil

	default:
		return "", fmt.Errorf("%w: unsupported intro entry kind %q", ErrIncompatiblePayload, kind)
	}
}

func decodeIntroPayload(kind entryoverlay.EntryKind, version int, raw []byte) (any, error) {
	if version != PayloadVersionV1 {
		return nil, fmt.Errorf("%w: unsupported intro payload version %d for %s", ErrIncompatiblePayload, version, kind)
	}
	switch kind {
	case entryoverlay.EntryKindRadical:
		var s storedRadicalIntroPayload
		if err := decodeStrictJSON(raw, &s); err != nil {
			return nil, fmt.Errorf("%w: decode radical intro payload: %w", ErrIncompatiblePayload, err)
		}
		var origin *studycard.RadicalOriginKanjiRef
		if s.OriginKanji != nil {
			o := studycard.RadicalOriginKanjiRef(*s.OriginKanji)
			origin = &o
		}
		return RadicalIntroPayload{
			Character:             s.Character,
			Slug:                  s.Slug,
			JapaneseName:          s.JapaneseName,
			StrokeCount:           s.StrokeCount,
			KangxiNumber:          s.KangxiNumber,
			Positions:             studycard.NonNilStrings(s.Positions),
			OriginKanji:           origin,
			ActiveLocale:          s.ActiveLocale,
			ResolvedMeaningLocale: s.ResolvedMeaningLocale,
			Meanings:              fromStoredMeaningItems(s.Meanings),
			MeaningMnemonic:       s.MeaningMnemonic.toDoc(),
			MeaningMnemonicLocale: s.MeaningMnemonicLocale,
			MeaningMnemonicSource: s.MeaningMnemonicSource,
			DeckNote:              s.DeckNote.toDoc(),
			SourceCollectionID:    s.SourceCollectionID,
			SourceCollectionTitle: s.SourceCollectionTitle,
		}, nil

	case entryoverlay.EntryKindKanji:
		var s storedKanjiIntroPayload
		if err := decodeStrictJSON(raw, &s); err != nil {
			return nil, fmt.Errorf("%w: decode kanji intro payload: %w", ErrIncompatiblePayload, err)
		}
		attached := make([]AttachedVocabPreview, 0, len(s.AttachedVocab))
		for _, av := range s.AttachedVocab {
			attached = append(attached, AttachedVocabPreview{
				EntryID:        av.EntryID,
				DisplayForm:    av.DisplayForm,
				PrimaryReading: av.PrimaryReading,
				PrimaryMeaning: av.PrimaryMeaning,
				Readings:       fromStoredKanjiReadingHints(av.Readings),
			})
		}
		return KanjiIntroPayload{
			Character:             s.Character,
			StrokeCount:           s.StrokeCount,
			StrokePaths:           studycard.NonNilStrings(s.StrokePaths),
			JLPTLevel:             s.JLPTLevel,
			JoyoGrade:             s.JoyoGrade,
			Components:            fromStoredComponents(s.Components),
			ActiveLocale:          s.ActiveLocale,
			ResolvedMeaningLocale: s.ResolvedMeaningLocale,
			Meanings:              fromStoredMeaningItems(s.Meanings),
			Readings:              fromStoredReadingItems(s.Readings),
			MeaningMnemonic:       s.MeaningMnemonic.toDoc(),
			MeaningMnemonicLocale: s.MeaningMnemonicLocale,
			MeaningMnemonicSource: s.MeaningMnemonicSource,
			ReadingMnemonic:       s.ReadingMnemonic.toDoc(),
			ReadingMnemonicLocale: s.ReadingMnemonicLocale,
			ReadingMnemonicSource: s.ReadingMnemonicSource,
			DeckNote:              s.DeckNote.toDoc(),
			AttachedVocab:         attached,
			SourceCollectionID:    s.SourceCollectionID,
			SourceCollectionTitle: s.SourceCollectionTitle,
		}, nil

	case entryoverlay.EntryKindVocab:
		var s storedVocabIntroPayload
		if err := decodeStrictJSON(raw, &s); err != nil {
			return nil, fmt.Errorf("%w: decode vocab intro payload: %w", ErrIncompatiblePayload, err)
		}
		return VocabIntroPayload{
			DisplayForm:           s.DisplayForm,
			PrimaryReading:        s.PrimaryReading,
			FuriganaSegments:      fromStoredFuriganaSegments(s.FuriganaSegments),
			UsuallyKana:           s.UsuallyKana,
			ActiveLocale:          s.ActiveLocale,
			ResolvedMeaningLocale: s.ResolvedMeaningLocale,
			Meanings:              fromStoredMeaningItems(s.Meanings),
			Senses:                fromStoredVocabSenses(s.Senses),
			Readings:              fromStoredReadingItems(s.Readings),
			Kanji:                 fromStoredVocabKanjiChips(s.Kanji),
			KanjiReadingHints:     fromStoredKanjiReadingHints(s.KanjiReadingHints),
			MeaningMnemonic:       s.MeaningMnemonic.toDoc(),
			MeaningMnemonicLocale: s.MeaningMnemonicLocale,
			MeaningMnemonicSource: s.MeaningMnemonicSource,
			ReadingMnemonic:       s.ReadingMnemonic.toDoc(),
			ReadingMnemonicLocale: s.ReadingMnemonicLocale,
			ReadingMnemonicSource: s.ReadingMnemonicSource,
			DeckNote:              s.DeckNote.toDoc(),
			ParentKanjiID:         s.ParentKanjiID,
			SourceCollectionID:    s.SourceCollectionID,
			SourceCollectionTitle: s.SourceCollectionTitle,
		}, nil

	default:
		return nil, fmt.Errorf("%w: unsupported intro entry kind %q", ErrIncompatiblePayload, kind)
	}
}

func decodeStrictJSON(raw []byte, dst any) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return fmt.Errorf("trailing data in json payload")
	}
	return nil
}

func toStoredMeaningItems(in []studycard.MeaningItem) []storedMeaningItem {
	out := make([]storedMeaningItem, 0, len(in))
	for _, m := range in {
		out = append(out, storedMeaningItem(m))
	}
	return out
}

func fromStoredMeaningItems(in []storedMeaningItem) []studycard.MeaningItem {
	out := make([]studycard.MeaningItem, 0, len(in))
	for _, m := range in {
		out = append(out, studycard.MeaningItem(m))
	}
	return out
}

func toStoredReadingItems(in []studycard.ReadingItem) []storedReadingItem {
	out := make([]storedReadingItem, 0, len(in))
	for _, r := range in {
		out = append(out, storedReadingItem(r))
	}
	return out
}

func fromStoredReadingItems(in []storedReadingItem) []studycard.ReadingItem {
	out := make([]studycard.ReadingItem, 0, len(in))
	for _, r := range in {
		out = append(out, studycard.ReadingItem(r))
	}
	return out
}

func toStoredComponents(in []studycard.CardComponentRef) []storedCardComponentRef {
	out := make([]storedCardComponentRef, 0, len(in))
	for _, c := range in {
		out = append(out, storedCardComponentRef(c))
	}
	return out
}

func fromStoredComponents(in []storedCardComponentRef) []studycard.CardComponentRef {
	out := make([]studycard.CardComponentRef, 0, len(in))
	for _, c := range in {
		out = append(out, studycard.CardComponentRef(c))
	}
	return out
}

func toStoredFuriganaSegments(in []studycard.FuriganaSegment) []storedFuriganaSegment {
	out := make([]storedFuriganaSegment, 0, len(in))
	for _, s := range in {
		out = append(out, storedFuriganaSegment(s))
	}
	return out
}

func fromStoredFuriganaSegments(in []storedFuriganaSegment) []studycard.FuriganaSegment {
	out := make([]studycard.FuriganaSegment, 0, len(in))
	for _, s := range in {
		out = append(out, studycard.FuriganaSegment(s))
	}
	return out
}

func toStoredVocabSenses(in []studycard.VocabSenseRef) []storedVocabSenseRef {
	out := make([]storedVocabSenseRef, 0, len(in))
	for _, s := range in {
		out = append(out, storedVocabSenseRef{
			SortOrder: s.SortOrder,
			POS:       studycard.NonNilStrings(s.POS),
			Glosses:   studycard.NonNilStrings(s.Glosses),
		})
	}
	return out
}

func fromStoredVocabSenses(in []storedVocabSenseRef) []studycard.VocabSenseRef {
	out := make([]studycard.VocabSenseRef, 0, len(in))
	for _, s := range in {
		out = append(out, studycard.VocabSenseRef{
			SortOrder: s.SortOrder,
			POS:       studycard.NonNilStrings(s.POS),
			Glosses:   studycard.NonNilStrings(s.Glosses),
		})
	}
	return out
}

func toStoredVocabKanjiChips(in []studycard.VocabKanjiChipRef) []storedVocabKanjiChipRef {
	out := make([]storedVocabKanjiChipRef, 0, len(in))
	for _, k := range in {
		out = append(out, storedVocabKanjiChipRef(k))
	}
	return out
}

func fromStoredVocabKanjiChips(in []storedVocabKanjiChipRef) []studycard.VocabKanjiChipRef {
	out := make([]studycard.VocabKanjiChipRef, 0, len(in))
	for _, k := range in {
		out = append(out, studycard.VocabKanjiChipRef(k))
	}
	return out
}

func toStoredKanjiReadingHints(in []VocabKanjiReadingHint) []storedVocabKanjiReadingHint {
	out := make([]storedVocabKanjiReadingHint, 0, len(in))
	for _, h := range in {
		out = append(out, storedVocabKanjiReadingHint(h))
	}
	return out
}

func fromStoredKanjiReadingHints(in []storedVocabKanjiReadingHint) []VocabKanjiReadingHint {
	out := make([]VocabKanjiReadingHint, 0, len(in))
	for _, h := range in {
		out = append(out, VocabKanjiReadingHint(h))
	}
	return out
}
