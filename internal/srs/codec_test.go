package srs

import (
	"slices"
	"testing"

	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/internal/fsrs"
	"github.com/vulpeculaconst/momiji/internal/studycard"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

func TestCodecFSRSWeightsAndLearnedTargetsRoundTrip(t *testing.T) {
	t.Parallel()
	weights := fsrs.DefaultWeights()
	encoded, err := encodeFSRSWeights(weights)
	if err != nil {
		t.Fatalf("encodeFSRSWeights: %v", err)
	}
	decoded, err := decodeFSRSWeights(encoded)
	if err != nil {
		t.Fatalf("decodeFSRSWeights: %v", err)
	}
	if decoded != weights {
		t.Fatalf("decoded weights mismatch: got %v want %v", decoded, weights)
	}

	raw, err := BuildLearnedTargetsFromPayload(studycard.CardKanjiReading, studycard.KanjiReadingPayload{
		ReadingType: entryoverlay.ReadingTypeKun,
		Readings: []studycard.ReadingItem{
			{Reading: "た", Okurigana: "べる"},
		},
	})
	if err != nil {
		t.Fatalf("BuildLearnedTargetsFromPayload: %v", err)
	}
	parsed, err := decodeLearnedTargets(raw)
	if err != nil {
		t.Fatalf("decodeLearnedTargets: %v", err)
	}
	wantReadings := []LearnedReadingTarget{{
		ReadingType: entryoverlay.ReadingTypeKun,
		Reading:     "た",
		Okurigana:   "べる",
	}}
	if parsed.Version != learnedTargetsVersionV1 || !slices.Equal(parsed.Readings, wantReadings) {
		t.Fatalf("unexpected decoded targets: %+v", parsed)
	}

	doc, err := richtext.FromPlainText("Hello SRS", richtext.LimitsNote)
	if err != nil {
		t.Fatalf("FromPlainText: %v", err)
	}
	parsedDoc, err := parseStoredRichDoc(doc.MarshalCanonical())
	if err != nil {
		t.Fatalf("parseStoredRichDoc: %v", err)
	}
	if parsedDoc == nil {
		t.Fatal("expected non-nil parsed RichDoc")
	}
}
