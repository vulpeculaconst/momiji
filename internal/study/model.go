package study

import (
	"time"

	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

const (
	MaxActiveSessionsPerUser   = 5
	MaxTerminalSessionsPerUser = 20
	ActiveIdleTTL              = 7 * 24 * time.Hour
	MaxSessionLifetime         = 14 * 24 * time.Hour
	TerminalRetentionTTL       = 24 * time.Hour
	CleanupInterval            = time.Hour
	DefaultLookahead           = 3
	RetryReinsertOffset        = 3
	MaxSessionCards            = 500
	MaxEntriesOption           = 250
	MaxSubtreeCollections      = 500
	sqlBatchChunkSize          = 400
	PayloadVersionV1           = 1
	DefaultListLimit           = 20
	MaxListLimit               = 50
	MaxAttemptKeyLength        = 64
	MaxDurationMs              = 86_400_000
	interleaveWindowSize       = 5
)

type SessionKind string

const (
	KindAdHoc SessionKind = "adhoc"
)

func (k SessionKind) Valid() bool {
	return k == KindAdHoc
}

type SessionStatus string

const (
	StatusActive    SessionStatus = "active"
	StatusCompleted SessionStatus = "completed"
	StatusAbandoned SessionStatus = "abandoned"
)

func (s SessionStatus) Valid() bool {
	switch s {
	case StatusActive, StatusCompleted, StatusAbandoned:
		return true
	default:
		return false
	}
}

type SourceKind string

const (
	SourceCollection SourceKind = "collection"
)

func (k SourceKind) Valid() bool {
	return k == SourceCollection
}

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

type CardStatus string

const (
	CardPending CardStatus = "pending"
	CardCleared CardStatus = "cleared"
	CardFailed  CardStatus = "failed"
)

func (s CardStatus) Valid() bool {
	switch s {
	case CardPending, CardCleared, CardFailed:
		return true
	default:
		return false
	}
}

type Outcome string

const (
	OutcomeCorrect   Outcome = "correct"
	OutcomeIncorrect Outcome = "incorrect"
	OutcomeDontKnow  Outcome = "dont_know"
)

func (o Outcome) Valid() bool {
	switch o {
	case OutcomeCorrect, OutcomeIncorrect, OutcomeDontKnow:
		return true
	default:
		return false
	}
}

type QueueOrder string

const (
	OrderDeckInterleaved     QueueOrder = "deck_interleaved"
	OrderShuffledInterleaved QueueOrder = "shuffled_interleaved"
)

func (o QueueOrder) Valid() bool {
	switch o {
	case OrderDeckInterleaved, OrderShuffledInterleaved:
		return true
	default:
		return false
	}
}

type Modality string

const (
	ModalityTyped Modality = "typed"
	ModalityFlip  Modality = "flip"
)

func (m Modality) Valid() bool {
	switch m {
	case ModalityTyped, ModalityFlip:
		return true
	default:
		return false
	}
}

type MeaningStrictness string

const (
	MeaningAnyOne    MeaningStrictness = "any_one"
	MeaningAllShown  MeaningStrictness = "all_shown"
	MeaningAllHidden MeaningStrictness = "all_hidden"
)

func (s MeaningStrictness) Valid() bool {
	switch s {
	case MeaningAnyOne, MeaningAllShown, MeaningAllHidden:
		return true
	default:
		return false
	}
}

type ReadingStrictness string

const (
	ReadingCountShown  ReadingStrictness = "count_shown"
	ReadingCountHidden ReadingStrictness = "count_hidden"
)

func (s ReadingStrictness) Valid() bool {
	switch s {
	case ReadingCountShown, ReadingCountHidden:
		return true
	default:
		return false
	}
}

type OkuriganaMode string

const (
	OkuriganaGuided OkuriganaMode = "guided"
	OkuriganaStrict OkuriganaMode = "strict"
)

func (m OkuriganaMode) Valid() bool {
	switch m {
	case OkuriganaGuided, OkuriganaStrict:
		return true
	default:
		return false
	}
}

type SessionSettings struct {
	Modality          Modality
	MeaningStrictness MeaningStrictness
	ReadingStrictness ReadingStrictness
	OkuriganaMode     OkuriganaMode
}

func DefaultSessionSettings() SessionSettings {
	return SessionSettings{
		Modality:          ModalityTyped,
		MeaningStrictness: MeaningAnyOne,
		ReadingStrictness: ReadingCountShown,
		OkuriganaMode:     OkuriganaGuided,
	}
}

type SessionConfig struct {
	Order       QueueOrder
	RetryMissed bool
	CardTypes   []CardType
	Locale      string
	MaxEntries  *int
	Settings    SessionSettings
}

type SourceMeta struct {
	Kind                  SourceKind
	CollectionID          string
	CollectionTitle       string
	IncludeSubcollections bool
	ActiveLocale          string
}

type SessionProgress struct {
	TotalCards           int
	ClearedCards         int
	FailedCards          int
	RemainingCards       int
	FirstTryCorrectCards int
	TotalAttempts        int
	Accuracy             *float64
}

func computeProgress(total, cleared, failed, firstTryCorrect, totalAttempts int) SessionProgress {
	remaining := max(0, total-cleared-failed)
	answered := cleared + failed
	var accuracy *float64
	if answered > 0 {
		val := float64(firstTryCorrect) / float64(answered)
		accuracy = &val
	}
	return SessionProgress{
		TotalCards:           total,
		ClearedCards:         cleared,
		FailedCards:          failed,
		RemainingCards:       remaining,
		FirstTryCorrectCards: firstTryCorrect,
		TotalAttempts:        totalAttempts,
		Accuracy:             accuracy,
	}
}

type SessionSummary struct {
	ID             string
	Kind           SessionKind
	Status         SessionStatus
	Source         SourceMeta
	Order          QueueOrder
	RetryMissed    bool
	CardTypes      []CardType
	Settings       SessionSettings
	Progress       SessionProgress
	CreatedAt      time.Time
	UpdatedAt      time.Time
	LastActivityAt time.Time
	CompletedAt    *time.Time
	ExpiresAt      time.Time
}

type SessionDetail struct {
	SessionSummary
	CurrentCard   *Card
	UpcomingCards []Card
}

type Card struct {
	ID                 string
	CardType           CardType
	FacetKey           string
	EntryID            string
	EntryKind          entryoverlay.EntryKind
	SourceCollectionID *string
	PayloadVersion     int
	Payload            any
	Status             CardStatus
	AttemptCount       int
	WrongCount         int
	LastOutcome        *Outcome
	LastOverridden     bool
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

type CollectionSourceRequest struct {
	CollectionID          string
	IncludeSubcollections bool
}

type CreateSessionInput struct {
	SourceKind  SourceKind
	Collection  *CollectionSourceRequest
	CardTypes   []CardType
	Locale      string
	Order       QueueOrder
	RetryMissed *bool
	MaxEntries  *int
	Settings    *UpdateSettingsInput
}

type ListSessionsInput struct {
	Status             string
	SourceCollectionID string
	Limit              int
}

type UpdateSettingsInput struct {
	Modality          *Modality
	MeaningStrictness *MeaningStrictness
	ReadingStrictness *ReadingStrictness
	OkuriganaMode     *OkuriganaMode
}

type RecordResultInput struct {
	Outcome    Outcome
	Overridden bool
	DurationMs *int
	AttemptKey string
}
