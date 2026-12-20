package study

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
)

const (
	MaxActiveSessionsPerUser = 5
	ActiveIdleTTL            = 7 * 24 * time.Hour
	TerminalRetentionTTL     = 24 * time.Hour
	CleanupInterval          = time.Hour
	DefaultLookahead         = 3
	RetryReinsertOffset      = 3
	MaxSessionCards          = 500
	MaxEntriesOption         = 250
	PayloadVersionV1         = 1
	DefaultListLimit         = 20
	MaxListLimit             = 50
	MaxAttemptKeyLength      = 64
	MaxDurationMs            = 86_400_000
	interleaveWindowSize     = 5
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
	CardKanjiMeaning CardType = "kanji_meaning"
	CardKanjiReading CardType = "kanji_reading"
)

func (t CardType) Valid() bool {
	switch t {
	case CardKanjiMeaning, CardKanjiReading:
		return true
	default:
		return false
	}
}

var DefaultCardTypes = []CardType{CardKanjiMeaning, CardKanjiReading}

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
	Modality          Modality          `json:"modality"`
	MeaningStrictness MeaningStrictness `json:"meaningStrictness"`
	ReadingStrictness ReadingStrictness `json:"readingStrictness"`
	OkuriganaMode     OkuriganaMode     `json:"okuriganaMode"`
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
	Order       QueueOrder      `json:"order"`
	RetryMissed bool            `json:"retryMissed"`
	CardTypes   []CardType      `json:"cardTypes"`
	Locale      string          `json:"locale,omitempty"`
	MaxEntries  *int            `json:"maxEntries,omitempty"`
	Settings    SessionSettings `json:"settings"`
}

type SourceMeta struct {
	Kind                  SourceKind `json:"kind"`
	CollectionID          string     `json:"collectionId,omitempty"`
	CollectionTitle       string     `json:"collectionTitle,omitempty"`
	IncludeSubcollections bool       `json:"includeSubcollections,omitempty"`
	ActiveLocale          string     `json:"activeLocale,omitempty"`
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
	Text      string                     `json:"text"`
	IsPrimary bool                       `json:"isPrimary"`
	Source    entryoverlay.OverlaySource `json:"source"`
}

type ReadingItem struct {
	Reading   string                     `json:"reading"`
	Okurigana string                     `json:"okurigana"`
	IsPrimary bool                       `json:"isPrimary"`
	IsJoyo    bool                       `json:"isJoyo"`
	Source    entryoverlay.OverlaySource `json:"source"`
}

type CardComponentRef struct {
	ComponentID string                 `json:"componentId"`
	Kind        entryoverlay.EntryKind `json:"kind"`
	Character   *string                `json:"character,omitempty"`
	Slug        *string                `json:"slug,omitempty"`
	DisplayName string                 `json:"displayName"`
	Role        string                 `json:"role"`
	Position    *string                `json:"position,omitempty"`
	SortOrder   int                    `json:"sortOrder"`
}

type KanjiMeaningPayload struct {
	Character             string                     `json:"character"`
	ActiveLocale          string                     `json:"activeLocale"`
	ResolvedMeaningLocale string                     `json:"resolvedMeaningLocale"`
	Meanings              []MeaningItem              `json:"meanings"`
	MeaningMnemonic       string                     `json:"meaningMnemonic"`
	MeaningMnemonicLocale string                     `json:"meaningMnemonicLocale"`
	MeaningMnemonicSource entryoverlay.OverlaySource `json:"meaningMnemonicSource"`
	DeckNote              string                     `json:"deckNote,omitempty"`
	Components            []CardComponentRef         `json:"components"`
	StrokeCount           int                        `json:"strokeCount"`
	JLPTLevel             *int                       `json:"jlptLevel,omitempty"`
	JoyoGrade             *int                       `json:"joyoGrade,omitempty"`
	SourceCollectionID    string                     `json:"sourceCollectionId,omitempty"`
	SourceCollectionTitle string                     `json:"sourceCollectionTitle,omitempty"`
}

type KanjiReadingPayload struct {
	Character             string                     `json:"character"`
	ReadingType           entryoverlay.ReadingType   `json:"readingType"`
	ActiveLocale          string                     `json:"activeLocale"`
	Readings              []ReadingItem              `json:"readings"`
	ReadingMnemonic       string                     `json:"readingMnemonic"`
	ReadingMnemonicLocale string                     `json:"readingMnemonicLocale"`
	ReadingMnemonicSource entryoverlay.OverlaySource `json:"readingMnemonicSource"`
	Meanings              []string                   `json:"meanings"`
	DeckNote              string                     `json:"deckNote,omitempty"`
	Components            []CardComponentRef         `json:"components"`
	SourceCollectionID    string                     `json:"sourceCollectionId,omitempty"`
	SourceCollectionTitle string                     `json:"sourceCollectionTitle,omitempty"`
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

// DecodeCardPayload deserializes a persisted card payload strictly by card type and version.
func DecodeCardPayload(cardType CardType, version int, raw []byte) (any, error) {
	if version != PayloadVersionV1 {
		return nil, fmt.Errorf("%w: unsupported payload version %d for %s", ErrIncompatibleCardPayload, version, cardType)
	}
	switch cardType {
	case CardKanjiMeaning:
		var p KanjiMeaningPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, fmt.Errorf("%w: decode kanji_meaning payload: %w", ErrIncompatibleCardPayload, err)
		}
		if p.Meanings == nil {
			p.Meanings = make([]MeaningItem, 0)
		}
		if p.Components == nil {
			p.Components = make([]CardComponentRef, 0)
		}
		return p, nil
	case CardKanjiReading:
		var p KanjiReadingPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, fmt.Errorf("%w: decode kanji_reading payload: %w", ErrIncompatibleCardPayload, err)
		}
		if p.Readings == nil {
			p.Readings = make([]ReadingItem, 0)
		}
		if p.Meanings == nil {
			p.Meanings = make([]string, 0)
		}
		if p.Components == nil {
			p.Components = make([]CardComponentRef, 0)
		}
		return p, nil
	default:
		return nil, fmt.Errorf("%w: unsupported card type %q", ErrIncompatibleCardPayload, cardType)
	}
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
