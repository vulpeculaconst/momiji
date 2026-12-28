package studycard

import (
	"errors"
	"slices"

	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

const (
	PayloadVersionV1  = 1
	SQLBatchChunkSize = 400
)

var (
	ErrCollectionNotFound      = errors.New("collection not found")
	ErrIncompatibleCardPayload = errors.New("incompatible card payload")
	ErrUnsupportedCardType     = errors.New("unsupported card type")
)

type CardType string

const (
	CardRadicalNaming CardType = "radical_naming"
	CardKanjiMeaning  CardType = "kanji_meaning"
	CardKanjiReading  CardType = "kanji_reading"
	CardKanjiWriting  CardType = "kanji_writing"
	CardVocabMeaning  CardType = "vocab_meaning"
	CardVocabReading  CardType = "vocab_reading"
)

func (t CardType) Valid() bool {
	switch t {
	case CardRadicalNaming, CardKanjiMeaning, CardKanjiReading, CardKanjiWriting, CardVocabMeaning, CardVocabReading:
		return true
	default:
		return false
	}
}

var DefaultCardTypes = []CardType{
	CardRadicalNaming,
	CardKanjiMeaning,
	CardKanjiReading,
	CardKanjiWriting,
	CardVocabMeaning,
	CardVocabReading,
}

type MeaningItem struct {
	Text      string
	IsPrimary bool
	Source    entryoverlay.OverlaySource
}

type ReadingItem struct {
	Reading   string
	Okurigana string
	IsPrimary bool
	IsJoyo    bool
	Source    entryoverlay.OverlaySource
}

type CardComponentRef struct {
	ComponentID string
	Kind        entryoverlay.EntryKind
	Character   *string
	Slug        *string
	DisplayName string
	Role        string
	Position    *string
	SortOrder   int
}

type RadicalOriginKanjiRef struct {
	EntryID        string
	Character      string
	PrimaryMeaning string
}

type RadicalNamingPayload struct {
	Character             string
	Slug                  string
	JapaneseName          string
	StrokeCount           int
	KangxiNumber          *int
	Positions             []string
	OriginKanji           *RadicalOriginKanjiRef
	ActiveLocale          string
	ResolvedMeaningLocale string
	Meanings              []MeaningItem
	UserSynonyms          []string
	MeaningMnemonic       *richtext.Document
	MeaningMnemonicLocale string
	MeaningMnemonicSource entryoverlay.OverlaySource
	UserMeaningMnemonic   *richtext.Document
	DeckNote              *richtext.Document
	SourceCollectionID    string
	SourceCollectionTitle string
}

type WritingReadingCue struct {
	ReadingType entryoverlay.ReadingType
	Reading     string
	Okurigana   string
}

type KanjiWritingPayload struct {
	Character             string
	StrokeCount           int
	StrokePaths           []string
	ActiveLocale          string
	ResolvedMeaningLocale string
	Meanings              []string
	Readings              []WritingReadingCue
	MeaningMnemonic       *richtext.Document
	MeaningMnemonicLocale string
	MeaningMnemonicSource entryoverlay.OverlaySource
	UserMeaningMnemonic   *richtext.Document
	DeckNote              *richtext.Document
	Components            []CardComponentRef
	JLPTLevel             *int
	JoyoGrade             *int
	SourceCollectionID    string
	SourceCollectionTitle string
}

type KanjiMeaningPayload struct {
	Character             string
	ActiveLocale          string
	ResolvedMeaningLocale string
	Meanings              []MeaningItem
	UserSynonyms          []string
	MeaningMnemonic       *richtext.Document
	MeaningMnemonicLocale string
	MeaningMnemonicSource entryoverlay.OverlaySource
	UserMeaningMnemonic   *richtext.Document
	DeckNote              *richtext.Document
	Components            []CardComponentRef
	StrokeCount           int
	JLPTLevel             *int
	JoyoGrade             *int
	SourceCollectionID    string
	SourceCollectionTitle string
}

type KanjiReadingPayload struct {
	Character             string
	ReadingType           entryoverlay.ReadingType
	ActiveLocale          string
	Readings              []ReadingItem
	ReadingMnemonic       *richtext.Document
	ReadingMnemonicLocale string
	ReadingMnemonicSource entryoverlay.OverlaySource
	UserReadingMnemonic   *richtext.Document
	Meanings              []string
	DeckNote              *richtext.Document
	Components            []CardComponentRef
	SourceCollectionID    string
	SourceCollectionTitle string
}

type FuriganaSegment struct {
	Text string
	Ruby string
}

type VocabSenseRef struct {
	SortOrder int
	POS       []string
	Glosses   []string
}

type VocabKanjiChipRef struct {
	EntryID        string
	Character      string
	PrimaryMeaning string
}

type VocabMeaningPayload struct {
	DisplayForm           string
	PrimaryReading        string
	FuriganaSegments      []FuriganaSegment
	UsuallyKana           bool
	ActiveLocale          string
	ResolvedMeaningLocale string
	Meanings              []MeaningItem
	UserSynonyms          []string
	Senses                []VocabSenseRef
	MeaningMnemonic       *richtext.Document
	MeaningMnemonicLocale string
	MeaningMnemonicSource entryoverlay.OverlaySource
	UserMeaningMnemonic   *richtext.Document
	DeckNote              *richtext.Document
	Kanji                 []VocabKanjiChipRef
	ParentKanjiID         *string
	SourceCollectionID    string
	SourceCollectionTitle string
}

type VocabReadingPayload struct {
	DisplayForm           string
	PrimaryReading        string
	FuriganaSegments      []FuriganaSegment
	ActiveLocale          string
	Readings              []ReadingItem
	ReadingMnemonic       *richtext.Document
	ReadingMnemonicLocale string
	ReadingMnemonicSource entryoverlay.OverlaySource
	UserReadingMnemonic   *richtext.Document
	Meanings              []string
	Senses                []VocabSenseRef
	DeckNote              *richtext.Document
	Kanji                 []VocabKanjiChipRef
	ParentKanjiID         *string
	SourceCollectionID    string
	SourceCollectionTitle string
}

type GeneratedCard struct {
	CardType                 CardType
	FacetKey                 string
	EntryID                  int64
	EntryPublicID            string
	EntryKind                entryoverlay.EntryKind
	SourceCollectionID       *int64
	SourceCollectionPublicID string
	PayloadVersion           int
	Payload                  any
}

// SubjectContext carries everything a CardBuilder needs for a resolved entry.
type SubjectContext struct {
	EntryID                  int64
	EntryPublicID            string
	EntryKind                entryoverlay.EntryKind
	Character                string
	StrokeCount              int
	StrokePaths              []string
	JLPTLevel                *int
	JoyoGrade                *int
	Slug                     string
	JapaneseName             string
	KangxiNumber             *int
	Positions                []string
	OriginKanji              *RadicalOriginKanjiRef
	DisplayForm              string
	PrimaryReading           string
	UsuallyKana              bool
	FuriganaSegments         []FuriganaSegment
	VocabSenses              []VocabSenseRef
	VocabKanji               []VocabKanjiChipRef
	ParentKanjiID            *string
	SourceCollectionID       *int64
	SourceCollectionPublicID string
	SourceCollectionTitle    string
	Effective                entryoverlay.EffectiveDeckResult
	Components               []CardComponentRef
}

// CloneCardTypes returns a shallow copy of DefaultCardTypes safe for mutation.
func CloneDefaultCardTypes() []CardType {
	return slices.Clone(DefaultCardTypes)
}
