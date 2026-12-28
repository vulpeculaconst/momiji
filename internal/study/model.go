package study

import (
	"time"

	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/internal/studycard"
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
	sqlBatchChunkSize          = studycard.SQLBatchChunkSize
	PayloadVersionV1           = studycard.PayloadVersionV1
	DefaultListLimit           = 20
	MaxListLimit               = 50
	MaxAttemptKeyLength        = 64
	MaxDurationMs              = 86_400_000
	interleaveWindowSize       = studycard.InterleaveWindowSize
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

type CardType = studycard.CardType

const (
	CardRadicalNaming = studycard.CardRadicalNaming
	CardKanjiMeaning  = studycard.CardKanjiMeaning
	CardKanjiReading  = studycard.CardKanjiReading
	CardKanjiWriting  = studycard.CardKanjiWriting
	CardVocabMeaning  = studycard.CardVocabMeaning
	CardVocabReading  = studycard.CardVocabReading
)

var DefaultCardTypes = studycard.DefaultCardTypes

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

type QueueOrder = studycard.QueueOrder

const (
	OrderDeckInterleaved     = studycard.OrderDeckInterleaved
	OrderShuffledInterleaved = studycard.OrderShuffledInterleaved
)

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

type (
	MeaningItem           = studycard.MeaningItem
	ReadingItem           = studycard.ReadingItem
	CardComponentRef      = studycard.CardComponentRef
	RadicalOriginKanjiRef = studycard.RadicalOriginKanjiRef
	RadicalNamingPayload  = studycard.RadicalNamingPayload
	WritingReadingCue     = studycard.WritingReadingCue
	KanjiWritingPayload   = studycard.KanjiWritingPayload
	KanjiMeaningPayload   = studycard.KanjiMeaningPayload
	KanjiReadingPayload   = studycard.KanjiReadingPayload
	FuriganaSegment       = studycard.FuriganaSegment
	VocabSenseRef         = studycard.VocabSenseRef
	VocabKanjiChipRef     = studycard.VocabKanjiChipRef
	VocabMeaningPayload   = studycard.VocabMeaningPayload
	VocabReadingPayload   = studycard.VocabReadingPayload
	GeneratedCard         = studycard.GeneratedCard
)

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
