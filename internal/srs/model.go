package srs

import (
	"slices"
	"time"

	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/internal/fsrs"
	"github.com/vulpeculaconst/momiji/internal/studycard"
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
	DefaultReviewQueueLimit          = 20
	MaxReviewQueueLimit              = 50
	MaxTriageItems                   = 100
	MaxPickerEntries                 = 30
	MaxTimezoneLength                = 64
	MaxLocaleOverrideLength          = 16
	MaxSubtreeCollections            = 500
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
