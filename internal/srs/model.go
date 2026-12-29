package srs

import (
	"slices"
	"time"

	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/internal/fsrs"
	"github.com/vulpeculaconst/momiji/internal/studycard"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

const (
	DefaultFSRSVersion               = 6
	MinDesiredRetention              = 0.70
	MaxDesiredRetention              = 0.97
	MinMaxIntervalDays               = 1
	MaxMaxIntervalDays               = 36500
	MinLearningStepMinutes           = 0
	MaxLearningStepMinutes           = 30
	DefaultLessonFacetBudget         = 10
	MinLessonFacetBudget             = 4
	MaxLessonFacetBudget             = 30
	MinPrereqThresholdDays           = 0.0
	MaxPrereqThresholdDays           = 3650.0
	DefaultRolloverHour              = 4
	DefaultTimezone                  = "UTC"
	MaxDailyNewFacetsLimit           = 500
	MaxActiveLessonSessionsPerUser   = 5
	MaxTerminalLessonSessionsPerUser = 20
	LessonActiveIdleTTL              = 7 * 24 * time.Hour
	LessonMaxLifetime                = 14 * 24 * time.Hour
	LessonTerminalRetentionTTL       = 24 * time.Hour
	LessonCleanupInterval            = time.Hour
	DefaultLessonLookahead           = 3
	LessonRetryReinsertOffset        = 3
	MaxAttemptKeyLength              = 64
	MaxDurationMs                    = 86_400_000
	DefaultCardListLimit             = 20
	MaxCardListLimit                 = 50
	MaxCardCursorLength              = 128
	DefaultLessonListLimit           = 20
	MaxLessonListLimit               = 50
	PayloadVersionV1                 = studycard.PayloadVersionV1
	DefaultReviewQueueLimit          = 20
	MaxReviewQueueLimit              = 50
	MaxTriageItems                   = 100
	MaxPickerEntries                 = 30
	MaxTimezoneLength                = 64
	MaxLocaleOverrideLength          = 16
	MaxSubtreeCollections            = 500
	MaxEnrollmentPriority            = 1_000_000
	sqlBatchChunkSize                = studycard.SQLBatchChunkSize
)

// FieldPatch distinguishes omitted vs explicit null vs concrete value in pure-Go
// partial update inputs without coupling domain types to HTTP/Huma packages.
type FieldPatch[T any] struct {
	Set   bool
	Null  bool
	Value T
}

type EnrollmentStatus string

const (
	EnrollmentActive EnrollmentStatus = "active"
	EnrollmentPaused EnrollmentStatus = "paused"
)

func (s EnrollmentStatus) Valid() bool {
	switch s {
	case EnrollmentActive, EnrollmentPaused:
		return true
	default:
		return false
	}
}

type CardStatus string

const (
	CardActive    CardStatus = "active"
	CardSuspended CardStatus = "suspended"
	CardKnown     CardStatus = "known"
)

func (s CardStatus) Valid() bool {
	switch s {
	case CardActive, CardSuspended, CardKnown:
		return true
	default:
		return false
	}
}

type LessonPhase string

const (
	LessonPhaseIntro LessonPhase = "intro"
	LessonPhaseQuiz  LessonPhase = "quiz"
)

func (p LessonPhase) Valid() bool {
	switch p {
	case LessonPhaseIntro, LessonPhaseQuiz:
		return true
	default:
		return false
	}
}

type LessonSessionStatus string

const (
	LessonSessionActive    LessonSessionStatus = "active"
	LessonSessionCompleted LessonSessionStatus = "completed"
	LessonSessionAbandoned LessonSessionStatus = "abandoned"
)

func (s LessonSessionStatus) Valid() bool {
	switch s {
	case LessonSessionActive, LessonSessionCompleted, LessonSessionAbandoned:
		return true
	default:
		return false
	}
}

type ReviewModality string

const (
	ModalityTyped   ReviewModality = "typed"
	ModalityWriting ReviewModality = "writing"
	ModalityFlip    ReviewModality = "flip"
)

func (m ReviewModality) Valid() bool {
	switch m {
	case ModalityTyped, ModalityWriting, ModalityFlip:
		return true
	default:
		return false
	}
}

type CardAction string

const (
	CardActionSuspend   CardAction = "suspend"
	CardActionUnsuspend CardAction = "unsuspend"
	CardActionMarkKnown CardAction = "mark_known"
	CardActionReset     CardAction = "reset"
)

func (a CardAction) Valid() bool {
	switch a {
	case CardActionSuspend, CardActionUnsuspend, CardActionMarkKnown, CardActionReset:
		return true
	default:
		return false
	}
}

type UserSettings struct {
	FSRSVersion              int
	FSRSWeights              fsrs.Weights
	WeightsOptimizedAt       *time.Time
	DesiredRetention         float64
	MaxIntervalDays          int
	EnableFuzz               bool
	LearningStepMinutes      int
	DefaultLessonFacetBudget int
	PrereqThresholdDays      float64
	EnabledCardTypes         []studycard.CardType
	BurySiblings             bool
	ShowGradeTuning          bool
	FlipFourButtons          bool
	RolloverHour             int
	Timezone                 string
	CreatedAt                *time.Time
	UpdatedAt                *time.Time
	IsDefault                bool
}

func DefaultUserSettings() UserSettings {
	return UserSettings{
		FSRSVersion:              DefaultFSRSVersion,
		FSRSWeights:              fsrs.DefaultWeights(),
		DesiredRetention:         fsrs.DefaultDesiredRetention,
		MaxIntervalDays:          fsrs.DefaultMaxIntervalDays,
		EnableFuzz:               true,
		LearningStepMinutes:      fsrs.DefaultLearningStepMinutes,
		DefaultLessonFacetBudget: DefaultLessonFacetBudget,
		PrereqThresholdDays:      0.0,
		EnabledCardTypes:         studycard.CloneDefaultCardTypes(),
		BurySiblings:             false,
		ShowGradeTuning:          false,
		FlipFourButtons:          false,
		RolloverHour:             DefaultRolloverHour,
		Timezone:                 DefaultTimezone,
		IsDefault:                true,
	}
}

func cloneUserSettings(s UserSettings) UserSettings {
	cp := s
	cp.EnabledCardTypes = slices.Clone(s.EnabledCardTypes)
	if s.WeightsOptimizedAt != nil {
		t := *s.WeightsOptimizedAt
		cp.WeightsOptimizedAt = &t
	}
	if s.CreatedAt != nil {
		t := *s.CreatedAt
		cp.CreatedAt = &t
	}
	if s.UpdatedAt != nil {
		t := *s.UpdatedAt
		cp.UpdatedAt = &t
	}
	return cp
}

type UpdateSettingsInput struct {
	FSRSWeights              *fsrs.Weights
	DesiredRetention         *float64
	MaxIntervalDays          *int
	EnableFuzz               *bool
	LearningStepMinutes      *int
	DefaultLessonFacetBudget *int
	PrereqThresholdDays      *float64
	EnabledCardTypes         []studycard.CardType
	HasEnabledCardTypes      bool
	BurySiblings             *bool
	ShowGradeTuning          *bool
	FlipFourButtons          *bool
	RolloverHour             *int
	Timezone                 *string
}

type DeckEnrollment struct {
	RootCollectionID    string
	Title               string
	Accessible          bool
	PrimaryLocale       string
	EnabledLocales      []string
	Status              EnrollmentStatus
	Priority            int
	OverrideCardTypes   bool
	EnabledCardTypes    []studycard.CardType
	EffectiveCardTypes  []studycard.CardType
	DailyNewFacetsLimit *int
	LocaleOverride      *string
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

// UpsertEnrollmentInput performs an idempotent full-replace PUT of a deck enrollment.
type UpsertEnrollmentInput struct {
	Status              EnrollmentStatus
	Priority            *int
	OverrideCardTypes   bool
	EnabledCardTypes    []studycard.CardType
	DailyNewFacetsLimit *int
	LocaleOverride      *string
}

// PatchEnrollmentInput performs a partial PATCH update of an existing deck enrollment.
type PatchEnrollmentInput struct {
	Status              FieldPatch[EnrollmentStatus]
	Priority            FieldPatch[int]
	OverrideCardTypes   FieldPatch[bool]
	EnabledCardTypes    FieldPatch[[]studycard.CardType]
	DailyNewFacetsLimit FieldPatch[int]
	LocaleOverride      FieldPatch[string]
}

type FacetDescriptor struct {
	CardType studycard.CardType
	FacetKey string
}

type DeckEligibleEntry struct {
	EntryID                  int64
	EntryPublicID            string
	EntryKind                entryoverlay.EntryKind
	SourceCollectionID       int64
	SourceCollectionPublicID string
	ParentEntryID            *int64
	ParentRole               string
	ActiveLocale             string
	PrimaryMeaning           string
	Facets                   []FacetDescriptor
	HasDeckOverlayDivergence bool
	HasRadicalDeckDivergence bool
	radicalCanonicalMeanings []entryoverlay.CanonicalMeaning
}

// PrereqMissingReason explains why a prerequisite entry is not yet satisfied.
type PrereqMissingReason string

const (
	PrereqUnlearned      PrereqMissingReason = "unlearned"
	PrereqBelowStability PrereqMissingReason = "below_stability"
)

// MissingPrerequisite describes an unsatisfied prerequisite blocking a lesson candidate.
type MissingPrerequisite struct {
	EntryID           string
	EntryKind         entryoverlay.EntryKind
	Display           string
	Reason            PrereqMissingReason
	CurrentStability  *float64
	RequiredStability *float64
}

// LessonCandidateFacet describes a single active unlearned facet belonging to a lesson candidate.
type LessonCandidateFacet struct {
	CardType studycard.CardType
	FacetKey string
	Status   CardStatus
}

// LessonCandidateEntry represents an entry with one or more active unlearned facets
// evaluated against deck-present prerequisites and Layer 2 identical-glyph equivalence.
type LessonCandidateEntry struct {
	EntryID                    string
	EntryInternalID            int64
	EntryKind                  entryoverlay.EntryKind
	Display                    string
	PrimaryMeaning             string
	OriginCollectionID         string
	OriginCollectionInternalID int64
	OriginLocale               string
	Facets                     []LessonCandidateFacet
	Locked                     bool
	MissingPrerequisites       []MissingPrerequisite
	CoveredByIdenticalKanji    bool
}

// GetLessonCandidatesInput configures lesson candidate selection.
type GetLessonCandidatesInput struct {
	CollectionID  string
	FacetBudget   *int
	IncludeLocked bool
	Locale        string
}

// LessonCandidatesResult holds prerequisite-filtered, whole-entry facet-budgeted
// lesson candidates along with scope totals.
//
// DailyNewFacetsRemaining is nil when uncapped: in single-deck mode when the deck is
// unenrolled or has no daily_new_facets_limit; in global mode when there are zero active
// enrolled decks or when any active accessible enrolled deck is uncapped. When capped,
// it is the deck's remaining daily new facets (single-deck) or the sum of remaining daily
// new facets across all active accessible enrolled decks (global).
type LessonCandidatesResult struct {
	RecommendedBatch        []LessonCandidateEntry
	RecommendedFacetCount   int
	EligibleEntryCount      int
	EligibleFacetCount      int
	LockedEntryCount        int
	LockedEntries           []LessonCandidateEntry
	FacetBudget             int
	DailyNewFacetsRemaining *int
	AsOf                    time.Time
}

type DeckCoverageSummary struct {
	CollectionID            string
	CollectionTitle         string
	ActiveLocale            string
	Enrolled                bool
	EnrollmentStatus        *EnrollmentStatus
	TotalEntries            int
	NewEntries              int
	InProgressEntries       int
	LearnedEntries          int
	KnownEntries            int
	SuspendedEntries        int
	TotalActiveFacets       int
	NewFacets               int
	DueReviewFacets         int
	LearningFacets          int
	ReviewFacets            int
	RelearningFacets        int
	KnownFacets             int
	SuspendedFacets         int
	UniqueActiveCardCount   int
	DailyNewFacetsLimit     *int
	DailyNewFacetsUsed      int
	DailyNewFacetsRemaining *int
}

type GlobalSummary struct {
	AvailableLessonsCount    int
	DueReviewsCount          int
	BuriedDueCount           int
	DueLearningCount         int
	DueRelearningCount       int
	DueReviewCount           int
	TotalLearnedCards        int
	KnownCards               int
	SuspendedCards           int
	ReviewsTodayCount        int
	LessonsTodayCount        int
	NextReviewDueAt          *time.Time
	ActiveLessonSessionCount int
	EnrolledDecks            []DeckCoverageSummary
	AsOf                     time.Time
}

// =============================================================================
// Lesson Triage, Intro Sheets & Lesson Sessions
// =============================================================================

type TriageAction string

const (
	TriageMarkKnown TriageAction = "mark_known"
	TriageSuspend   TriageAction = "suspend"
)

func (a TriageAction) Valid() bool {
	switch a {
	case TriageMarkKnown, TriageSuspend:
		return true
	default:
		return false
	}
}

type TriageItemInput struct {
	EntryID   string
	FacetKeys []string
}

type TriageLessonsInput struct {
	CollectionID     string
	Items            []TriageItemInput
	Action           TriageAction
	IncludeGraduated bool
}

type TriageResult struct {
	UpdatedCount          int
	SkippedGraduatedCount int
	SkippedMissingCount   int
}

type VocabKanjiReadingHint struct {
	KanjiEntryID    string
	KanjiCharacter  string
	CharIndex       int
	ReadingKana     string
	ReadingType     *entryoverlay.ReadingType
	IsIrregular     bool
	ReusedFromKanji bool
	Source          string
}

type AttachedVocabPreview struct {
	EntryID        string
	DisplayForm    string
	PrimaryReading string
	PrimaryMeaning string
	Readings       []VocabKanjiReadingHint
}

type RadicalIntroPayload struct {
	Character             string
	Slug                  string
	JapaneseName          string
	StrokeCount           int
	KangxiNumber          *int
	Positions             []string
	OriginKanji           *studycard.RadicalOriginKanjiRef
	ActiveLocale          string
	ResolvedMeaningLocale string
	Meanings              []studycard.MeaningItem
	UserSynonyms          []string
	MeaningMnemonic       *richtext.Document
	MeaningMnemonicLocale string
	MeaningMnemonicSource entryoverlay.OverlaySource
	UserMeaningMnemonic   *richtext.Document
	DeckNote              *richtext.Document
	SourceCollectionID    string
	SourceCollectionTitle string
}

type KanjiIntroPayload struct {
	Character             string
	StrokeCount           int
	StrokePaths           []string
	JLPTLevel             *int
	JoyoGrade             *int
	Components            []studycard.CardComponentRef
	ActiveLocale          string
	ResolvedMeaningLocale string
	Meanings              []studycard.MeaningItem
	UserSynonyms          []string
	Readings              []studycard.ReadingItem
	MeaningMnemonic       *richtext.Document
	MeaningMnemonicLocale string
	MeaningMnemonicSource entryoverlay.OverlaySource
	UserMeaningMnemonic   *richtext.Document
	ReadingMnemonic       *richtext.Document
	ReadingMnemonicLocale string
	ReadingMnemonicSource entryoverlay.OverlaySource
	UserReadingMnemonic   *richtext.Document
	DeckNote              *richtext.Document
	AttachedVocab         []AttachedVocabPreview
	SourceCollectionID    string
	SourceCollectionTitle string
}

type VocabIntroPayload struct {
	DisplayForm           string
	PrimaryReading        string
	FuriganaSegments      []studycard.FuriganaSegment
	UsuallyKana           bool
	ActiveLocale          string
	ResolvedMeaningLocale string
	Meanings              []studycard.MeaningItem
	UserSynonyms          []string
	Senses                []studycard.VocabSenseRef
	Readings              []studycard.ReadingItem
	Kanji                 []studycard.VocabKanjiChipRef
	KanjiReadingHints     []VocabKanjiReadingHint
	MeaningMnemonic       *richtext.Document
	MeaningMnemonicLocale string
	MeaningMnemonicSource entryoverlay.OverlaySource
	UserMeaningMnemonic   *richtext.Document
	ReadingMnemonic       *richtext.Document
	ReadingMnemonicLocale string
	ReadingMnemonicSource entryoverlay.OverlaySource
	UserReadingMnemonic   *richtext.Document
	DeckNote              *richtext.Document
	ParentKanjiID         *string
	SourceCollectionID    string
	SourceCollectionTitle string
}

type LessonTargetFacet struct {
	CardType studycard.CardType
	FacetKey string
}

type LessonEntryIntro struct {
	Position           int
	EntryID            string
	EntryKind          entryoverlay.EntryKind
	OriginCollectionID *string
	OriginLocale       string
	TargetFacets       []LessonTargetFacet
	PayloadVersion     int
	Payload            any
}

type LessonModality string

const (
	LessonModalityTyped LessonModality = "typed"
	LessonModalityFlip  LessonModality = "flip"
)

func (m LessonModality) Valid() bool {
	switch m {
	case LessonModalityTyped, LessonModalityFlip:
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

type LessonCardStatus string

const (
	LessonCardPending LessonCardStatus = "pending"
	LessonCardCleared LessonCardStatus = "cleared"
)

func (s LessonCardStatus) Valid() bool {
	switch s {
	case LessonCardPending, LessonCardCleared:
		return true
	default:
		return false
	}
}

type LessonOutcome string

const (
	LessonOutcomeCorrect   LessonOutcome = "correct"
	LessonOutcomeIncorrect LessonOutcome = "incorrect"
	LessonOutcomeDontKnow  LessonOutcome = "dont_know"
)

func (o LessonOutcome) Valid() bool {
	switch o {
	case LessonOutcomeCorrect, LessonOutcomeIncorrect, LessonOutcomeDontKnow:
		return true
	default:
		return false
	}
}

type LessonSettings struct {
	Modality          LessonModality
	MeaningStrictness MeaningStrictness
	ReadingStrictness ReadingStrictness
	OkuriganaMode     OkuriganaMode
}

func DefaultLessonSettings() LessonSettings {
	return LessonSettings{
		Modality:          LessonModalityTyped,
		MeaningStrictness: MeaningAnyOne,
		ReadingStrictness: ReadingCountShown,
		OkuriganaMode:     OkuriganaGuided,
	}
}

type UpdateLessonSettingsInput struct {
	Modality          *LessonModality
	MeaningStrictness *MeaningStrictness
	ReadingStrictness *ReadingStrictness
	OkuriganaMode     *OkuriganaMode
}

type LessonProgress struct {
	TotalCards           int
	ClearedCards         int
	RemainingCards       int
	FirstTryCorrectCards int
	TotalAttempts        int
}

type LessonCard struct {
	ID                 string
	LessonEntryID      int64
	CardType           studycard.CardType
	FacetKey           string
	EntryID            string
	EntryKind          entryoverlay.EntryKind
	OriginCollectionID *string
	PayloadVersion     int
	Payload            any
	Status             LessonCardStatus
	AttemptCount       int
	WrongCount         int
	LastOutcome        *LessonOutcome
	LastOverridden     bool
}

type GraduatedCardSummary struct {
	CardID                string
	EntryID               string
	FacetKey              string
	CardType              studycard.CardType
	DueAt                 *time.Time
	SkippedAlreadyLearned bool
}

type LessonGraduationResult struct {
	GraduatedCount int
	SkippedCount   int
	FirstDueAt     *time.Time
	Cards          []GraduatedCardSummary
}

type LessonSessionSummary struct {
	ID                 string
	Status             LessonSessionStatus
	Phase              LessonPhase
	SourceCollectionID *string
	FacetBudget        int
	Locale             string
	IntroIndex         int
	EntryCount         int
	Settings           LessonSettings
	Progress           LessonProgress
	CreatedAt          time.Time
	UpdatedAt          time.Time
	LastActivityAt     time.Time
	CompletedAt        *time.Time
	ExpiresAt          time.Time
}

type LessonSessionDetail struct {
	LessonSessionSummary
	IntroEntries  []LessonEntryIntro
	CurrentCard   *LessonCard
	UpcomingCards []LessonCard
	Graduation    *LessonGraduationResult
}

type CreateLessonSessionInput struct {
	CollectionID string
	FacetBudget  *int
	EntryIDs     []string
	Locale       string
	Settings     *UpdateLessonSettingsInput
}

type ListLessonSessionsInput struct {
	Status       string
	CollectionID string
	Limit        int
}

type UpdateLessonSessionInput struct {
	IntroIndex *int
	Settings   *UpdateLessonSettingsInput
}

type RecordLessonCardResultInput struct {
	Outcome    LessonOutcome
	Overridden bool
	DurationMs *int
	AttemptKey string
}

// =============================================================================
// Review Queue, Grading & Card Management
// =============================================================================

// GetReviewQueueInput configures due SRS review queue retrieval.
type GetReviewQueueInput struct {
	CollectionID string
	Limit        int
	Locale       string
}

// ReviewCard represents a single due graduated SRS card hydrated with its
// resolved card payload, provenance metadata, and 4-rating FSRS-6 previews.
type ReviewCard struct {
	CardID                   string
	EntryID                  string
	EntryKind                entryoverlay.EntryKind
	CardType                 studycard.CardType
	FacetKey                 string
	PayloadVersion           int
	Payload                  any
	FSRSState                fsrs.State
	Stability                float64
	Difficulty               float64
	Reps                     int
	Lapses                   int
	Step                     int
	DueAt                    time.Time
	LastReviewAt             *time.Time
	BuriedUntil              *time.Time
	Version                  int
	OriginCollectionID       *string
	OriginLocale             string
	ResolvedFromCollectionID *string
	IntervalPreviews         fsrs.PreviewSet
}

// ReviewQueueResult holds a sibling-separated window of due review cards plus
// scope-accurate counts and the earliest future due timestamp.
type ReviewQueueResult struct {
	Items       []ReviewCard
	Total       int
	BuriedCount int
	NextDueAt   *time.Time
	AsOf        time.Time
}

// GradeReviewInput configures FSRS-6 grading of a graduated active review card.
type GradeReviewInput struct {
	Rating             fsrs.Rating
	Modality           ReviewModality
	Overridden         bool
	DurationMs         *int
	AttemptKey         string
	SourceCollectionID string
	ExpectedVersion    *int
}

// GradeReviewResult returns the updated FSRS-6 scheduling state, review log ID,
// sibling-burying count, and whether the response was replayed via AttemptKey.
type GradeReviewResult struct {
	CardID             string
	ReviewLogID        string
	FSRSState          fsrs.State
	Stability          float64
	Difficulty         float64
	ElapsedDays        float64
	ScheduledDays      float64
	Reps               int
	Lapses             int
	Step               int
	DueAt              time.Time
	LastReviewAt       time.Time
	Version            int
	BuriedSiblingCount int
	NextDueAt          *time.Time
	Replayed           bool
}

// ListCardsInput configures paginated listing of the caller's SRS cards.
type ListCardsInput struct {
	Status       string
	EntryID      string
	CardType     string
	CollectionID string
	Cursor       string
	Limit        int
}

// SRSCardSummary represents a compact SRS card record for management views.
type SRSCardSummary struct {
	CardID                string
	EntryID               string
	EntryKind             entryoverlay.EntryKind
	Display               string
	PrimaryMeaning        string
	CardType              studycard.CardType
	FacetKey              string
	Status                CardStatus
	Graduated             bool
	FSRSState             fsrs.State
	Stability             float64
	Difficulty            float64
	Reps                  int
	Lapses                int
	Step                  int
	DueAt                 *time.Time
	LastReviewAt          *time.Time
	BuriedUntil           *time.Time
	CardGeneration        int
	Version               int
	OriginCollectionID    *string
	OriginCollectionTitle *string
	OriginLocale          string
	CreatedAt             time.Time
	UpdatedAt             time.Time
}

// ListCardsResult holds a keyset-paginated slice of SRSCardSummary items.
type ListCardsResult struct {
	Items      []SRSCardSummary
	Total      int
	NextCursor string
}

// UpdateCardInput applies a lifecycle action to an SRS card.
type UpdateCardInput struct {
	Action CardAction
}
