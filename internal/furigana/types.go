// Package furigana provides pure-Go kana normalization, furigana-to-kanji
// reading extraction (with rendaku, handakuon, sokuonbin, okurigana, and
// reduplication handling), and a bounded DP heuristic aligner.
package furigana

// Segment pairs a surface text run with its furigana reading.
// For literal kana segments, Rt is empty.
type Segment struct {
	Ruby string
	Rt   string
}

// KanjiReadingSpec describes a canonical reading belonging to a kanji character.
type KanjiReadingSpec struct {
	Type      string // "on", "kun", or "nanori"
	Reading   string
	Okurigana string
}

// AlignedKanjiReading represents a single kanji occurrence within a vocab
// (form, reading) pair resolved against canonical kanji readings.
type AlignedKanjiReading struct {
	KanjiID     int64
	CharIndex   int
	ReadingKana string
	ReadingNorm string
	Okurigana   string
	ReadingType string // "on", "kun", "nanori", or "" when irregular/unmatched
	IsIrregular bool
}
