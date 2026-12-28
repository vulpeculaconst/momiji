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
