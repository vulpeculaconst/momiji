package srs

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/internal/fsrs"
	"github.com/vulpeculaconst/momiji/internal/server"
	"github.com/vulpeculaconst/momiji/internal/studycard"
	"github.com/vulpeculaconst/momiji/internal/studycard/carddto"
	"github.com/vulpeculaconst/momiji/pkg/richtext/humarichtext"
)

// Shared card payload and leaf DTO aliases from internal/studycard/carddto.
// Preserving exact Go type names reuses Huma's existing OpenAPI component schemas.
type (
	MeaningItemDTO                = carddto.MeaningItemDTO
	ReadingItemDTO                = carddto.ReadingItemDTO
	CardComponentRefDTO           = carddto.CardComponentRefDTO
	StudyRadicalOriginKanjiRefDTO = carddto.StudyRadicalOriginKanjiRefDTO
	StudyFuriganaSegmentDTO       = carddto.StudyFuriganaSegmentDTO
	VocabSenseRefDTO              = carddto.VocabSenseRefDTO
	VocabKanjiChipRefDTO          = carddto.VocabKanjiChipRefDTO
	RadicalNamingPayloadDTO       = carddto.RadicalNamingPayloadDTO
	KanjiMeaningPayloadDTO        = carddto.KanjiMeaningPayloadDTO
	KanjiReadingPayloadDTO        = carddto.KanjiReadingPayloadDTO
	KanjiWritingPayloadDTO        = carddto.KanjiWritingPayloadDTO
	VocabMeaningPayloadDTO        = carddto.VocabMeaningPayloadDTO
	VocabReadingPayloadDTO        = carddto.VocabReadingPayloadDTO
)

// =============================================================================
// Settings DTOs
// =============================================================================

// SRSSettingsDTO represents a learner's persisted or default SRS scheduling settings.
type SRSSettingsDTO struct {
	FSRSVersion              int        `json:"fsrsVersion" doc:"FSRS algorithm version (currently 6)."`
	FSRSWeights              []float64  `json:"fsrsWeights" nullable:"false" doc:"21 FSRS-6 model parameters (w0..w20)."`
	WeightsOptimizedAt       *time.Time `json:"weightsOptimizedAt" nullable:"true" doc:"Timestamp when weights were last optimized (UTC ISO-8601), or null."`
	DesiredRetention         float64    `json:"desiredRetention" doc:"Target recall probability (0.70..0.97)."`
	MaxIntervalDays          int        `json:"maxIntervalDays" doc:"Maximum scheduled review interval in days (1..36500)."`
	EnableFuzz               bool       `json:"enableFuzz" doc:"Whether slight interval fuzzing is applied on review intervals."`
	LearningStepMinutes      int        `json:"learningStepMinutes" doc:"Intraday learning step length in minutes (0..30)."`
	DefaultLessonFacetBudget int        `json:"defaultLessonFacetBudget" doc:"Default whole-entry facet budget per lesson batch (4..30)."`
	PrereqThresholdDays      float64    `json:"prereqThresholdDays" doc:"Required prerequisite stability in days (0 disables stability gating)."`
	EnabledCardTypes         []string   `json:"enabledCardTypes" nullable:"false" enum:"radical_naming,kanji_meaning,kanji_reading,kanji_writing,vocab_meaning,vocab_reading" doc:"Default enabled card types across enrolled decks."`
	BurySiblings             bool       `json:"burySiblings" doc:"Whether sibling facets of a reviewed entry are buried until rollover."`
	ShowGradeTuning          bool       `json:"showGradeTuning" doc:"Whether optional Again/Hard/Good/Easy tuning controls are shown."`
	FlipFourButtons          bool       `json:"flipFourButtons" doc:"Whether flip mode exposes all four FSRS rating buttons."`
	RolloverHour             int        `json:"rolloverHour" doc:"Local hour when a new study day begins (0..23)."`
	Timezone                 string     `json:"timezone" doc:"IANA timezone identifier for daily rollover calculations."`
	CreatedAt                *time.Time `json:"createdAt" nullable:"true" doc:"Creation timestamp (UTC ISO-8601), or null when defaults have never been saved."`
	UpdatedAt                *time.Time `json:"updatedAt" nullable:"true" doc:"Last update timestamp (UTC ISO-8601), or null when defaults have never been saved."`
	IsDefault                bool       `json:"isDefault" doc:"True when returning unsaved default settings."`
}

// UpdateSRSSettingsRequestDTO supports partial updates to SRS user settings.
// All fields are non-nullable; explicit null values are rejected with 422.
// Because PatchValue drops sibling Huma schema tags, all bounds, lengths, enums,
// and duplicates are validated explicitly in Go.
type UpdateSRSSettingsRequestDTO struct {
	FSRSWeights              server.PatchValue[[]float64] `json:"fsrsWeights,omitzero" doc:"Exactly 21 FSRS-6 weight parameters (w0..w20)."`
	DesiredRetention         server.PatchValue[float64]   `json:"desiredRetention,omitzero" doc:"Target recall probability (0.70..0.97)."`
	MaxIntervalDays          server.PatchValue[int]       `json:"maxIntervalDays,omitzero" doc:"Maximum review interval in days (1..36500)."`
	EnableFuzz               server.PatchValue[bool]      `json:"enableFuzz,omitzero" doc:"Enable slight interval fuzzing."`
	LearningStepMinutes      server.PatchValue[int]       `json:"learningStepMinutes,omitzero" doc:"Intraday learning step in minutes (0..30)."`
	DefaultLessonFacetBudget server.PatchValue[int]       `json:"defaultLessonFacetBudget,omitzero" doc:"Default lesson facet budget (4..30)."`
	PrereqThresholdDays      server.PatchValue[float64]   `json:"prereqThresholdDays,omitzero" doc:"Prerequisite stability threshold in days (0..3650)."`
	EnabledCardTypes         server.PatchValue[[]string]  `json:"enabledCardTypes,omitzero" doc:"Non-empty unique list of enabled card types."`
	BurySiblings             server.PatchValue[bool]      `json:"burySiblings,omitzero" doc:"Bury sibling facets until the next local rollover."`
	ShowGradeTuning          server.PatchValue[bool]      `json:"showGradeTuning,omitzero" doc:"Show grade tuning controls in review UI."`
	FlipFourButtons          server.PatchValue[bool]      `json:"flipFourButtons,omitzero" doc:"Expose all four rating buttons in flip mode."`
	RolloverHour             server.PatchValue[int]       `json:"rolloverHour,omitzero" doc:"Local rollover hour (0..23)."`
	Timezone                 server.PatchValue[string]    `json:"timezone,omitzero" doc:"Valid IANA timezone name (max 64 characters)."`
}

// =============================================================================
// Enrollment DTOs
// =============================================================================

// SRSEnrollmentDTO describes a learner's enrollment in a root deck collection.
type SRSEnrollmentDTO struct {
	RootCollectionID    string    `json:"rootCollectionId" doc:"Opaque root collection public ID."`
	Title               string    `json:"title" doc:"Deck title (empty when access has been revoked)."`
	Accessible          bool      `json:"accessible" doc:"Whether the learner currently has read access to the deck."`
	PrimaryLocale       string    `json:"primaryLocale" doc:"Deck primary content locale (empty when inaccessible)."`
	EnabledLocales      []string  `json:"enabledLocales" nullable:"false" doc:"Deck enabled content locales."`
	Status              string    `json:"status" enum:"active,paused" doc:"Enrollment lifecycle status."`
	Priority            int       `json:"priority" doc:"Global lesson selection priority (lower is higher priority)."`
	OverrideCardTypes   bool      `json:"overrideCardTypes" doc:"Whether this deck overrides user default card types."`
	EnabledCardTypes    []string  `json:"enabledCardTypes" nullable:"false" enum:"radical_naming,kanji_meaning,kanji_reading,kanji_writing,vocab_meaning,vocab_reading" doc:"Per-deck card type overrides when overrideCardTypes is true."`
	EffectiveCardTypes  []string  `json:"effectiveCardTypes" nullable:"false" enum:"radical_naming,kanji_meaning,kanji_reading,kanji_writing,vocab_meaning,vocab_reading" doc:"Resolved effective card types used for this deck."`
	DailyNewFacetsLimit *int      `json:"dailyNewFacetsLimit" nullable:"true" doc:"Optional daily new-facet cap (0..500), or null when uncapped."`
	LocaleOverride      *string   `json:"localeOverride" nullable:"true" doc:"Optional content locale override, or null to use deck default."`
	CreatedAt           time.Time `json:"createdAt" doc:"Enrollment creation timestamp (UTC ISO-8601)."`
	UpdatedAt           time.Time `json:"updatedAt" doc:"Last enrollment update timestamp (UTC ISO-8601)."`
}

// ListSRSEnrollmentsResponseDTO wraps deck enrollments in the standard collection envelope.
type ListSRSEnrollmentsResponseDTO struct {
	Items []SRSEnrollmentDTO `json:"items" nullable:"false" doc:"Enrolled root decks in priority order."`
	Total int                `json:"total" doc:"Total number of enrollments."`
}

// UpsertSRSEnrollmentRequestDTO performs an idempotent full-replace PUT of a deck enrollment.
type UpsertSRSEnrollmentRequestDTO struct {
	Status              string   `json:"status,omitempty" enum:"active,paused" doc:"Enrollment status (defaults to active)."`
	Priority            *int     `json:"priority,omitempty" minimum:"0" maximum:"1000000" doc:"Non-negative priority (0..1000000). When omitted, preserves the existing priority on PUT or appends for a new enrollment."`
	OverrideCardTypes   bool     `json:"overrideCardTypes,omitempty" doc:"Enable per-deck card type overrides. Must be true when enabledCardTypes is non-empty."`
	EnabledCardTypes    []string `json:"enabledCardTypes,omitempty" nullable:"false" minItems:"1" maxItems:"6" uniqueItems:"true" enum:"radical_naming,kanji_meaning,kanji_reading,kanji_writing,vocab_meaning,vocab_reading" doc:"Required non-empty unique card types when overrideCardTypes is true; rejected when overrideCardTypes is false."`
	DailyNewFacetsLimit *int     `json:"dailyNewFacetsLimit,omitempty" nullable:"true" minimum:"0" maximum:"500" doc:"Optional daily new-facet cap (0..500), or null when uncapped."`
	LocaleOverride      *string  `json:"localeOverride,omitempty" nullable:"true" maxLength:"16" doc:"Optional locale override (e.g. en, de), or null to clear."`
}

// PatchSRSEnrollmentRequestDTO supports partial PATCH updates to an existing deck enrollment.
// Non-nullable fields use server.PatchValue[T]; nullable override fields use server.Optional[T].
// Because both wrappers drop sibling schema tags, all enums, bounds, lengths, and duplicates
// are validated explicitly in Go.
type PatchSRSEnrollmentRequestDTO struct {
	Status              server.PatchValue[string] `json:"status,omitzero" doc:"Enrollment status (active or paused)."`
	Priority            server.PatchValue[int]    `json:"priority,omitzero" doc:"Non-negative global lesson priority (0..1000000)."`
	OverrideCardTypes   server.PatchValue[bool]   `json:"overrideCardTypes,omitzero" doc:"Whether to override user default card types."`
	EnabledCardTypes    server.Optional[[]string] `json:"enabledCardTypes,omitzero" doc:"Non-empty unique per-deck card type override list, or null to clear the override (sets overrideCardTypes to false)."`
	DailyNewFacetsLimit server.Optional[int]      `json:"dailyNewFacetsLimit,omitzero" doc:"Daily new-facet cap (0..500), or null to clear."`
	LocaleOverride      server.Optional[string]   `json:"localeOverride,omitzero" doc:"Locale override (max 16 chars), or null to clear."`
}

// =============================================================================
// Summary DTOs
// =============================================================================

// SRSDeckCoverageSummaryDTO summarizes entry- and facet-level SRS coverage for a deck tree.
type SRSDeckCoverageSummaryDTO struct {
	CollectionID            string  `json:"collectionId" doc:"Opaque collection public ID."`
	CollectionTitle         string  `json:"collectionTitle" doc:"Collection title."`
	ActiveLocale            string  `json:"activeLocale" doc:"Resolved content locale for this deck."`
	Enrolled                bool    `json:"enrolled" doc:"Whether the learner is enrolled in this root deck."`
	EnrollmentStatus        *string `json:"enrollmentStatus" nullable:"true" enum:"active,paused" doc:"Enrollment status when enrolled, or null."`
	TotalEntries            int     `json:"totalEntries" doc:"Total eligible entries in the deck tree."`
	NewEntries              int     `json:"newEntries" doc:"Entries with all active facets unlearned."`
	InProgressEntries       int     `json:"inProgressEntries" doc:"Entries with a mix of unlearned and learned/known/suspended facets."`
	LearnedEntries          int     `json:"learnedEntries" doc:"Entries with all remaining active facets graduated."`
	KnownEntries            int     `json:"knownEntries" doc:"Entries marked known."`
	SuspendedEntries        int     `json:"suspendedEntries" doc:"Entries with all active facets suspended."`
	TotalActiveFacets       int     `json:"totalActiveFacets" doc:"Total active eligible facets across the deck tree."`
	NewFacets               int     `json:"newFacets" doc:"Unlearned active facets."`
	DueReviewFacets         int     `json:"dueReviewFacets" doc:"Unburied active graduated facets currently due."`
	LearningFacets          int     `json:"learningFacets" doc:"Graduated facets in learning state."`
	ReviewFacets            int     `json:"reviewFacets" doc:"Graduated facets in review state."`
	RelearningFacets        int     `json:"relearningFacets" doc:"Graduated facets in relearning state."`
	KnownFacets             int     `json:"knownFacets" doc:"Facets marked known."`
	SuspendedFacets         int     `json:"suspendedFacets" doc:"Facets suspended."`
	UniqueActiveCardCount   int     `json:"uniqueActiveCardCount" doc:"Active graduated cards unique to this deck tree."`
	DailyNewFacetsLimit     *int    `json:"dailyNewFacetsLimit" nullable:"true" doc:"Configured daily new-facet cap, or null when uncapped."`
	DailyNewFacetsUsed      int     `json:"dailyNewFacetsUsed" doc:"New facets graduated since the current local rollover."`
	DailyNewFacetsRemaining *int    `json:"dailyNewFacetsRemaining" nullable:"true" doc:"Remaining daily new facets before rollover, or null when uncapped."`
}

// SRSGlobalSummaryDTO summarizes dashboard SRS counts and enrolled deck coverages.
type SRSGlobalSummaryDTO struct {
	AvailableLessonsCount    int                         `json:"availableLessonsCount" doc:"Total currently available lesson facets across active enrolled decks."`
	DueReviewsCount          int                         `json:"dueReviewsCount" doc:"Total unburied due review cards."`
	BuriedDueCount           int                         `json:"buriedDueCount" doc:"Due cards currently buried until rollover."`
	DueLearningCount         int                         `json:"dueLearningCount" doc:"Unburied due cards in learning state."`
	DueRelearningCount       int                         `json:"dueRelearningCount" doc:"Unburied due cards in relearning state."`
	DueReviewCount           int                         `json:"dueReviewCount" doc:"Unburied due cards in review state."`
	TotalLearnedCards        int                         `json:"totalLearnedCards" doc:"Total graduated active cards across all states."`
	KnownCards               int                         `json:"knownCards" doc:"Total cards marked known."`
	SuspendedCards           int                         `json:"suspendedCards" doc:"Total suspended cards."`
	ReviewsTodayCount        int                         `json:"reviewsTodayCount" doc:"Reviews logged since the current local rollover."`
	LessonsTodayCount        int                         `json:"lessonsTodayCount" doc:"Facets graduated since the current local rollover."`
	NextReviewDueAt          *time.Time                  `json:"nextReviewDueAt" nullable:"true" doc:"Earliest upcoming review timestamp (UTC ISO-8601), or null."`
	ActiveLessonSessionCount int                         `json:"activeLessonSessionCount" doc:"Number of active non-expired lesson sessions."`
	EnrolledDecks            []SRSDeckCoverageSummaryDTO `json:"enrolledDecks" nullable:"false" doc:"Coverage summaries for accessible enrolled decks."`
	AsOf                     time.Time                   `json:"asOf" doc:"Server timestamp when the summary was computed (UTC ISO-8601)."`
}

// =============================================================================
// Lesson Candidates & Triage DTOs
// =============================================================================

// SRSMissingPrerequisiteDTO describes an unsatisfied prerequisite blocking a lesson candidate.
type SRSMissingPrerequisiteDTO struct {
	EntryID           string   `json:"entryId" doc:"Opaque prerequisite lexicon entry public ID."`
	EntryKind         string   `json:"entryKind" enum:"kanji,radical,vocab" doc:"Prerequisite entry kind."`
	Display           string   `json:"display" doc:"Glyph or display label for the prerequisite entry."`
	Reason            string   `json:"reason" enum:"unlearned,below_stability" doc:"Why the prerequisite is unsatisfied."`
	CurrentStability  *float64 `json:"currentStability" nullable:"true" doc:"Current FSRS stability in days when learned, or null."`
	RequiredStability *float64 `json:"requiredStability" nullable:"true" doc:"Configured stability threshold in days, or null."`
}

// SRSLessonCandidateFacetDTO describes a single active unlearned facet on a lesson candidate.
type SRSLessonCandidateFacetDTO struct {
	CardType string `json:"cardType" enum:"radical_naming,kanji_meaning,kanji_reading,kanji_writing,vocab_meaning,vocab_reading" doc:"Card type for this facet."`
	FacetKey string `json:"facetKey" doc:"Canonical facet identifier."`
	Status   string `json:"status" enum:"active,suspended,known" doc:"Current card status."`
}

// SRSLessonCandidateEntryDTO represents an entry eligible for lessons.
type SRSLessonCandidateEntryDTO struct {
	EntryID                 string                       `json:"entryId" doc:"Opaque canonical lexicon entry public ID."`
	EntryKind               string                       `json:"entryKind" enum:"kanji,radical,vocab" doc:"Canonical entry kind."`
	Display                 string                       `json:"display" doc:"Glyph or display headword."`
	PrimaryMeaning          string                       `json:"primaryMeaning" doc:"Locale-resolved primary meaning."`
	OriginCollectionID      string                       `json:"originCollectionId" doc:"Opaque root deck public ID where this candidate originated."`
	OriginLocale            string                       `json:"originLocale" doc:"Resolved content locale for this candidate."`
	Facets                  []SRSLessonCandidateFacetDTO `json:"facets" nullable:"false" doc:"Active unlearned facets belonging to this entry."`
	Locked                  bool                         `json:"locked" doc:"Whether unsatisfied prerequisites currently block this entry."`
	MissingPrerequisites    []SRSMissingPrerequisiteDTO  `json:"missingPrerequisites" nullable:"false" doc:"Unsatisfied prerequisites blocking this entry."`
	CoveredByIdenticalKanji bool                         `json:"coveredByIdenticalKanji" doc:"Whether this radical shares an identical glyph with a kanji already learned."`
}

// SRSLessonCandidatesResponseDTO returns the recommended lesson batch and scope counts.
type SRSLessonCandidatesResponseDTO struct {
	RecommendedBatch        []SRSLessonCandidateEntryDTO `json:"recommendedBatch" nullable:"false" doc:"Whole-entry facet-budgeted recommended lesson batch."`
	RecommendedFacetCount   int                          `json:"recommendedFacetCount" doc:"Total unlearned facets across recommendedBatch."`
	EligibleEntryCount      int                          `json:"eligibleEntryCount" doc:"Total unlocked eligible entries in scope."`
	EligibleFacetCount      int                          `json:"eligibleFacetCount" doc:"Total unlearned facets across unlocked eligible entries in scope."`
	LockedEntryCount        int                          `json:"lockedEntryCount" doc:"Total prerequisite-locked entries in scope."`
	LockedEntries           []SRSLessonCandidateEntryDTO `json:"lockedEntries" nullable:"false" doc:"Locked entries (populated when includeLocked=true)."`
	FacetBudget             int                          `json:"facetBudget" doc:"Effective whole-entry facet budget used for batch selection."`
	DailyNewFacetsRemaining *int                         `json:"dailyNewFacetsRemaining" nullable:"true" doc:"Remaining daily new-facet allowance, or null when uncapped."`
	AsOf                    time.Time                    `json:"asOf" doc:"Server timestamp when candidates were evaluated (UTC ISO-8601)."`
}

// SRSTriageItemRequestDTO identifies an entry and optional facet subset for triage.
type SRSTriageItemRequestDTO struct {
	EntryID   string   `json:"entryId" minLength:"8" maxLength:"32" doc:"Opaque lexicon entry public ID."`
	FacetKeys []string `json:"facetKeys,omitempty" nullable:"false" maxItems:"10" uniqueItems:"true" doc:"Optional specific facet keys to triage (omitted applies to all active facets)."`
}

// TriageSRSLessonsRequestDTO is the JSON body for POST /api/v1/srs/lessons/triage.
type TriageSRSLessonsRequestDTO struct {
	CollectionID     string                    `json:"collectionId,omitempty" maxLength:"32" doc:"Optional accessible collection public ID scoping facet resolution."`
	Items            []SRSTriageItemRequestDTO `json:"items" nullable:"false" minItems:"1" maxItems:"100" doc:"Entries and optional facets to triage (1..100)."`
	Action           string                    `json:"action" enum:"mark_known,suspend" doc:"Triage action to apply."`
	IncludeGraduated bool                      `json:"includeGraduated,omitempty" doc:"Also update already-graduated cards (default false)."`
}

// SRSTriageResultDTO reports how many cards were updated or skipped by lesson triage.
type SRSTriageResultDTO struct {
	UpdatedCount          int `json:"updatedCount" doc:"Cards updated to the target triage status."`
	SkippedGraduatedCount int `json:"skippedGraduatedCount" doc:"Graduated cards left untouched because includeGraduated was false."`
	SkippedMissingCount   int `json:"skippedMissingCount" doc:"Requested entries or facets not found in scope."`
}

// =============================================================================
// Discriminated Union: SRSIntroPayloadDTO
// =============================================================================

// SRSVocabKanjiReadingHintDTO provides constituent kanji reading breakdown inside lesson intros.
type SRSVocabKanjiReadingHintDTO struct {
	KanjiEntryID    string  `json:"kanjiEntryId" doc:"Opaque kanji entry public ID."`
	KanjiCharacter  string  `json:"kanjiCharacter" doc:"Kanji character glyph."`
	CharIndex       int     `json:"charIndex" doc:"Zero-based character index within the vocabulary form."`
	ReadingKana     string  `json:"readingKana" doc:"Kana reading segment associated with this kanji."`
	ReadingType     *string `json:"readingType,omitempty" nullable:"true" enum:"on,kun,nanori,vocab" doc:"Reading classification when matched."`
	IsIrregular     bool    `json:"isIrregular" doc:"Whether this reading is irregular in this compound."`
	ReusedFromKanji bool    `json:"reusedFromKanji" doc:"Whether the reading matches a canonical reading of the kanji."`
	Source          string  `json:"source" doc:"Provenance of the reading alignment."`
}

// SRSAttachedVocabPreviewDTO previews a vocabulary word attached to a kanji intro sheet.
type SRSAttachedVocabPreviewDTO struct {
	EntryID        string                        `json:"entryId" doc:"Opaque vocabulary entry public ID."`
	DisplayForm    string                        `json:"displayForm" doc:"Vocabulary display form."`
	PrimaryReading string                        `json:"primaryReading" doc:"Primary kana reading."`
	PrimaryMeaning string                        `json:"primaryMeaning" doc:"Locale-resolved primary meaning."`
	Readings       []SRSVocabKanjiReadingHintDTO `json:"readings" nullable:"false" doc:"Constituent kanji reading hints."`
}

// SRSRadicalIntroPayloadDTO is the radical variant of SRSIntroPayloadDTO.
type SRSRadicalIntroPayloadDTO struct {
	EntryKind             string                         `json:"entryKind" const:"radical" doc:"Entry kind discriminator."`
	Character             string                         `json:"character" doc:"Radical character glyph."`
	Slug                  string                         `json:"slug" doc:"Canonical radical slug."`
	JapaneseName          string                         `json:"japaneseName,omitempty" doc:"Traditional Japanese radical name."`
	StrokeCount           int                            `json:"strokeCount" doc:"Canonical stroke count."`
	KangxiNumber          *int                           `json:"kangxiNumber,omitempty" nullable:"true" doc:"Kangxi radical number (1..214) if applicable."`
	Positions             []string                       `json:"positions" nullable:"false" doc:"Typical structural positions inside kanji."`
	OriginKanji           *StudyRadicalOriginKanjiRefDTO `json:"originKanji,omitempty" doc:"Origin kanji from which this radical derives, if any."`
	ActiveLocale          string                         `json:"activeLocale" doc:"Active lesson locale."`
	ResolvedMeaningLocale string                         `json:"resolvedMeaningLocale" doc:"Locale that supplied active meanings."`
	Meanings              []MeaningItemDTO               `json:"meanings" nullable:"false" doc:"Active radical names and deck synonyms."`
	UserSynonyms          []string                       `json:"userSynonyms" nullable:"false" doc:"Learner's personal synonyms."`
	MeaningMnemonic       humarichtext.NullableDocDTO    `json:"meaningMnemonic" doc:"Resolved meaning mnemonic document, or null."`
	MeaningMnemonicLocale string                         `json:"meaningMnemonicLocale" doc:"Locale that supplied the meaning mnemonic."`
	MeaningMnemonicSource string                         `json:"meaningMnemonicSource" enum:"base,collection" doc:"Origin of the meaning mnemonic."`
	UserMeaningMnemonic   humarichtext.NullableDocDTO    `json:"userMeaningMnemonic" doc:"Learner's personal meaning mnemonic document, or null."`
	DeckNote              humarichtext.NullableDocDTO    `json:"deckNote" doc:"Deck item note document, or null."`
	SourceCollectionID    string                         `json:"sourceCollectionId,omitempty" doc:"Opaque source collection public ID."`
	SourceCollectionTitle string                         `json:"sourceCollectionTitle,omitempty" doc:"Source collection title snapshot."`
}

// SRSKanjiIntroPayloadDTO is the kanji variant of SRSIntroPayloadDTO.
type SRSKanjiIntroPayloadDTO struct {
	EntryKind             string                       `json:"entryKind" const:"kanji" doc:"Entry kind discriminator."`
	Character             string                       `json:"character" doc:"Kanji character glyph."`
	StrokeCount           int                          `json:"strokeCount" doc:"Canonical stroke count."`
	StrokePaths           []string                     `json:"strokePaths" nullable:"false" doc:"Ordered KanjiVG SVG path data strings."`
	JLPTLevel             *int                         `json:"jlptLevel,omitempty" nullable:"true" doc:"JLPT level (5..1) if assigned."`
	JoyoGrade             *int                         `json:"joyoGrade,omitempty" nullable:"true" doc:"Joyo grade (1..8) if assigned."`
	Components            []CardComponentRefDTO        `json:"components" nullable:"false" doc:"Constituent component chips."`
	ActiveLocale          string                       `json:"activeLocale" doc:"Active lesson locale."`
	ResolvedMeaningLocale string                       `json:"resolvedMeaningLocale" doc:"Locale that supplied active meanings."`
	Meanings              []MeaningItemDTO             `json:"meanings" nullable:"false" doc:"Active meanings and deck synonyms."`
	UserSynonyms          []string                     `json:"userSynonyms" nullable:"false" doc:"Learner's personal synonyms."`
	Readings              []ReadingItemDTO             `json:"readings" nullable:"false" doc:"Active readings ordered by on, kun, nanori."`
	MeaningMnemonic       humarichtext.NullableDocDTO  `json:"meaningMnemonic" doc:"Resolved meaning mnemonic document, or null."`
	MeaningMnemonicLocale string                       `json:"meaningMnemonicLocale" doc:"Locale that supplied the meaning mnemonic."`
	MeaningMnemonicSource string                       `json:"meaningMnemonicSource" enum:"base,collection" doc:"Origin of the meaning mnemonic."`
	UserMeaningMnemonic   humarichtext.NullableDocDTO  `json:"userMeaningMnemonic" doc:"Learner's personal meaning mnemonic document, or null."`
	ReadingMnemonic       humarichtext.NullableDocDTO  `json:"readingMnemonic" doc:"Resolved reading mnemonic document, or null."`
	ReadingMnemonicLocale string                       `json:"readingMnemonicLocale" doc:"Locale that supplied the reading mnemonic."`
	ReadingMnemonicSource string                       `json:"readingMnemonicSource" enum:"base,collection" doc:"Origin of the reading mnemonic."`
	UserReadingMnemonic   humarichtext.NullableDocDTO  `json:"userReadingMnemonic" doc:"Learner's personal reading mnemonic document, or null."`
	DeckNote              humarichtext.NullableDocDTO  `json:"deckNote" doc:"Deck item note document, or null."`
	AttachedVocab         []SRSAttachedVocabPreviewDTO `json:"attachedVocab" nullable:"false" doc:"Attached vocabulary previews."`
	SourceCollectionID    string                       `json:"sourceCollectionId,omitempty" doc:"Opaque source collection public ID."`
	SourceCollectionTitle string                       `json:"sourceCollectionTitle,omitempty" doc:"Source collection title snapshot."`
}

// SRSVocabIntroPayloadDTO is the vocab variant of SRSIntroPayloadDTO.
type SRSVocabIntroPayloadDTO struct {
	EntryKind             string                        `json:"entryKind" const:"vocab" doc:"Entry kind discriminator."`
	DisplayForm           string                        `json:"displayForm" doc:"Primary vocabulary headword."`
	PrimaryReading        string                        `json:"primaryReading" doc:"Primary kana reading."`
	FuriganaSegments      []StudyFuriganaSegmentDTO     `json:"furiganaSegments" nullable:"false" doc:"Furigana ruby segments."`
	UsuallyKana           bool                          `json:"usuallyKana" doc:"Whether the word is usually written in kana."`
	ActiveLocale          string                        `json:"activeLocale" doc:"Active lesson locale."`
	ResolvedMeaningLocale string                        `json:"resolvedMeaningLocale" doc:"Locale that supplied active meanings."`
	Meanings              []MeaningItemDTO              `json:"meanings" nullable:"false" doc:"Active meanings and deck synonyms."`
	UserSynonyms          []string                      `json:"userSynonyms" nullable:"false" doc:"Learner's personal synonyms."`
	Senses                []VocabSenseRefDTO            `json:"senses" nullable:"false" doc:"Ordered vocabulary sense previews."`
	Readings              []ReadingItemDTO              `json:"readings" nullable:"false" doc:"Active vocabulary readings."`
	Kanji                 []VocabKanjiChipRefDTO        `json:"kanji" nullable:"false" doc:"Constituent kanji chips."`
	KanjiReadingHints     []SRSVocabKanjiReadingHintDTO `json:"kanjiReadingHints" nullable:"false" doc:"Constituent kanji reading alignment hints."`
	MeaningMnemonic       humarichtext.NullableDocDTO   `json:"meaningMnemonic" doc:"Resolved meaning mnemonic document, or null."`
	MeaningMnemonicLocale string                        `json:"meaningMnemonicLocale" doc:"Locale that supplied the meaning mnemonic."`
	MeaningMnemonicSource string                        `json:"meaningMnemonicSource" enum:"base,collection" doc:"Origin of the meaning mnemonic."`
	UserMeaningMnemonic   humarichtext.NullableDocDTO   `json:"userMeaningMnemonic" doc:"Learner's personal meaning mnemonic document, or null."`
	ReadingMnemonic       humarichtext.NullableDocDTO   `json:"readingMnemonic" doc:"Resolved reading mnemonic document, or null."`
	ReadingMnemonicLocale string                        `json:"readingMnemonicLocale" doc:"Locale that supplied the reading mnemonic."`
	ReadingMnemonicSource string                        `json:"readingMnemonicSource" enum:"base,collection" doc:"Origin of the reading mnemonic."`
	UserReadingMnemonic   humarichtext.NullableDocDTO   `json:"userReadingMnemonic" doc:"Learner's personal reading mnemonic document, or null."`
	DeckNote              humarichtext.NullableDocDTO   `json:"deckNote" doc:"Deck item note document, or null."`
	ParentKanjiID         *string                       `json:"parentKanjiId,omitempty" nullable:"true" doc:"Parent kanji public ID when attached in the source deck."`
	SourceCollectionID    string                        `json:"sourceCollectionId,omitempty" doc:"Opaque source collection public ID."`
	SourceCollectionTitle string                        `json:"sourceCollectionTitle,omitempty" doc:"Source collection title snapshot."`
}

// SRSIntroPayloadDTO is a discriminated union (oneOf + discriminator.mapping on entryKind).
type SRSIntroPayloadDTO struct {
	EntryKind string
	Radical   *SRSRadicalIntroPayloadDTO
	Kanji     *SRSKanjiIntroPayloadDTO
	Vocab     *SRSVocabIntroPayloadDTO
	isNull    bool
}

// Schema exposes an OpenAPI 3.1 discriminated oneOf schema with fixed variant order.
func (SRSIntroPayloadDTO) Schema(r huma.Registry) *huma.Schema {
	radRef := r.Schema(reflect.TypeFor[SRSRadicalIntroPayloadDTO](), true, "")
	kanRef := r.Schema(reflect.TypeFor[SRSKanjiIntroPayloadDTO](), true, "")
	vocRef := r.Schema(reflect.TypeFor[SRSVocabIntroPayloadDTO](), true, "")
	return &huma.Schema{
		OneOf: []*huma.Schema{radRef, kanRef, vocRef},
		Discriminator: &huma.Discriminator{
			PropertyName: "entryKind",
			Mapping: map[string]string{
				string(entryoverlay.EntryKindRadical): radRef.Ref,
				string(entryoverlay.EntryKindKanji):   kanRef.Ref,
				string(entryoverlay.EntryKindVocab):   vocRef.Ref,
			},
		},
	}
}

// MarshalJSON encodes the active intro payload variant as a flat JSON object.
func (p SRSIntroPayloadDTO) MarshalJSON() ([]byte, error) {
	switch {
	case p.Radical != nil:
		return json.Marshal(p.Radical)
	case p.Kanji != nil:
		return json.Marshal(p.Kanji)
	case p.Vocab != nil:
		return json.Marshal(p.Vocab)
	case p.isNull:
		return []byte("null"), nil
	default:
		return nil, fmt.Errorf("srs: empty SRSIntroPayloadDTO variant %q", p.EntryKind)
	}
}

// UnmarshalJSON peeks entryKind and decodes into the matching variant.
func (p *SRSIntroPayloadDTO) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		*p = SRSIntroPayloadDTO{isNull: true}
		return nil
	}
	var peek struct {
		EntryKind *string `json:"entryKind"`
	}
	if err := json.Unmarshal(trimmed, &peek); err != nil {
		return err
	}
	if peek.EntryKind == nil {
		*p = SRSIntroPayloadDTO{}
		return nil
	}
	switch entryoverlay.EntryKind(*peek.EntryKind) {
	case entryoverlay.EntryKindRadical:
		var v SRSRadicalIntroPayloadDTO
		if err := json.Unmarshal(trimmed, &v); err != nil {
			return err
		}
		*p = SRSIntroPayloadDTO{EntryKind: *peek.EntryKind, Radical: &v}
		return nil
	case entryoverlay.EntryKindKanji:
		var v SRSKanjiIntroPayloadDTO
		if err := json.Unmarshal(trimmed, &v); err != nil {
			return err
		}
		*p = SRSIntroPayloadDTO{EntryKind: *peek.EntryKind, Kanji: &v}
		return nil
	case entryoverlay.EntryKindVocab:
		var v SRSVocabIntroPayloadDTO
		if err := json.Unmarshal(trimmed, &v); err != nil {
			return err
		}
		*p = SRSIntroPayloadDTO{EntryKind: *peek.EntryKind, Vocab: &v}
		return nil
	default:
		return fmt.Errorf("srs: unknown SRSIntroPayloadDTO entryKind %q", *peek.EntryKind)
	}
}

// SRSLessonTargetFacetDTO identifies an active unlearned facet taught for an intro entry.
type SRSLessonTargetFacetDTO struct {
	CardType string `json:"cardType" enum:"radical_naming,kanji_meaning,kanji_reading,kanji_writing,vocab_meaning,vocab_reading" doc:"Card type taught for this entry in the lesson session."`
	FacetKey string `json:"facetKey" doc:"Canonical facet identifier (e.g. name, meaning, reading:on, writing, reading:vocab)."`
}

// SRSLessonEntryIntroDTO pairs an entry's lesson intro metadata with its discriminated payload.
type SRSLessonEntryIntroDTO struct {
	Position           int                       `json:"position" doc:"Zero-based position in the lesson intro sequence."`
	EntryID            string                    `json:"entryId" doc:"Opaque canonical lexicon entry public ID."`
	EntryKind          string                    `json:"entryKind" enum:"kanji,radical,vocab" doc:"Canonical entry kind."`
	OriginCollectionID *string                   `json:"originCollectionId,omitempty" nullable:"true" doc:"Opaque origin root deck public ID, if any."`
	OriginLocale       string                    `json:"originLocale" doc:"Resolved content locale snapshot."`
	TargetFacets       []SRSLessonTargetFacetDTO `json:"targetFacets" nullable:"false" doc:"Active unlearned facets being taught for this entry in the current lesson session."`
	Payload            SRSIntroPayloadDTO        `json:"payload" doc:"Resolved intro sheet payload."`
}

// =============================================================================
// Discriminated Union: SRSLessonCardDTO & NullableSRSLessonCardDTO
// =============================================================================

// SRSLessonCardBaseDTO holds fields shared by every SRS lesson quiz card variant.
type SRSLessonCardBaseDTO struct {
	ID                 string  `json:"id" doc:"Opaque lesson card public ID."`
	FacetKey           string  `json:"facetKey" doc:"Facet identifier."`
	EntryID            string  `json:"entryId" doc:"Opaque canonical lexicon entry public ID."`
	EntryKind          string  `json:"entryKind" enum:"kanji,radical,vocab" doc:"Canonical entry kind."`
	OriginCollectionID *string `json:"originCollectionId,omitempty" nullable:"true" doc:"Opaque origin root deck public ID, if any."`
	Status             string  `json:"status" enum:"pending,cleared" doc:"Card status inside the lesson quiz."`
	AttemptCount       int     `json:"attemptCount" doc:"Submitted attempt count on this card."`
	WrongCount         int     `json:"wrongCount" doc:"Incorrect or dont_know attempt count on this card."`
	LastOutcome        *string `json:"lastOutcome,omitempty" nullable:"true" enum:"correct,incorrect,dont_know" doc:"Most recent outcome recorded on this card."`
	LastOverridden     bool    `json:"lastOverridden" doc:"Whether the most recent outcome used an escape-hatch override."`
}

// SRSLessonRadicalNamingCardDTO is the radical_naming variant of SRSLessonCardDTO.
type SRSLessonRadicalNamingCardDTO struct {
	SRSLessonCardBaseDTO
	CardType string                  `json:"cardType" const:"radical_naming" doc:"Card type discriminator."`
	Payload  RadicalNamingPayloadDTO `json:"payload" doc:"Resolved radical naming card payload."`
}

// SRSLessonKanjiMeaningCardDTO is the kanji_meaning variant of SRSLessonCardDTO.
type SRSLessonKanjiMeaningCardDTO struct {
	SRSLessonCardBaseDTO
	CardType string                 `json:"cardType" const:"kanji_meaning" doc:"Card type discriminator."`
	Payload  KanjiMeaningPayloadDTO `json:"payload" doc:"Resolved kanji meaning card payload."`
}

// SRSLessonKanjiReadingCardDTO is the kanji_reading variant of SRSLessonCardDTO.
type SRSLessonKanjiReadingCardDTO struct {
	SRSLessonCardBaseDTO
	CardType string                 `json:"cardType" const:"kanji_reading" doc:"Card type discriminator."`
	Payload  KanjiReadingPayloadDTO `json:"payload" doc:"Resolved kanji reading card payload."`
}

// SRSLessonKanjiWritingCardDTO is the kanji_writing variant of SRSLessonCardDTO.
type SRSLessonKanjiWritingCardDTO struct {
	SRSLessonCardBaseDTO
	CardType string                 `json:"cardType" const:"kanji_writing" doc:"Card type discriminator."`
	Payload  KanjiWritingPayloadDTO `json:"payload" doc:"Resolved kanji writing card payload."`
}

// SRSLessonVocabMeaningCardDTO is the vocab_meaning variant of SRSLessonCardDTO.
type SRSLessonVocabMeaningCardDTO struct {
	SRSLessonCardBaseDTO
	CardType string                 `json:"cardType" const:"vocab_meaning" doc:"Card type discriminator."`
	Payload  VocabMeaningPayloadDTO `json:"payload" doc:"Resolved vocab meaning card payload."`
}

// SRSLessonVocabReadingCardDTO is the vocab_reading variant of SRSLessonCardDTO.
type SRSLessonVocabReadingCardDTO struct {
	SRSLessonCardBaseDTO
	CardType string                 `json:"cardType" const:"vocab_reading" doc:"Card type discriminator."`
	Payload  VocabReadingPayloadDTO `json:"payload" doc:"Resolved vocab reading card payload."`
}

// SRSLessonCardDTO is a discriminated union (oneOf + discriminator.mapping on cardType).
type SRSLessonCardDTO struct {
	CardType      string
	RadicalNaming *SRSLessonRadicalNamingCardDTO
	KanjiMeaning  *SRSLessonKanjiMeaningCardDTO
	KanjiReading  *SRSLessonKanjiReadingCardDTO
	KanjiWriting  *SRSLessonKanjiWritingCardDTO
	VocabMeaning  *SRSLessonVocabMeaningCardDTO
	VocabReading  *SRSLessonVocabReadingCardDTO
}

// Schema exposes an OpenAPI 3.1 discriminated oneOf schema with fixed variant order.
func (SRSLessonCardDTO) Schema(r huma.Registry) *huma.Schema {
	radicalNamingRef := r.Schema(reflect.TypeFor[SRSLessonRadicalNamingCardDTO](), true, "")
	meaningRef := r.Schema(reflect.TypeFor[SRSLessonKanjiMeaningCardDTO](), true, "")
	readingRef := r.Schema(reflect.TypeFor[SRSLessonKanjiReadingCardDTO](), true, "")
	writingRef := r.Schema(reflect.TypeFor[SRSLessonKanjiWritingCardDTO](), true, "")
	vocabMeaningRef := r.Schema(reflect.TypeFor[SRSLessonVocabMeaningCardDTO](), true, "")
	vocabReadingRef := r.Schema(reflect.TypeFor[SRSLessonVocabReadingCardDTO](), true, "")
	return &huma.Schema{
		OneOf: []*huma.Schema{radicalNamingRef, meaningRef, readingRef, writingRef, vocabMeaningRef, vocabReadingRef},
		Discriminator: &huma.Discriminator{
			PropertyName: "cardType",
			Mapping: map[string]string{
				string(studycard.CardRadicalNaming): radicalNamingRef.Ref,
				string(studycard.CardKanjiMeaning):  meaningRef.Ref,
				string(studycard.CardKanjiReading):  readingRef.Ref,
				string(studycard.CardKanjiWriting):  writingRef.Ref,
				string(studycard.CardVocabMeaning):  vocabMeaningRef.Ref,
				string(studycard.CardVocabReading):  vocabReadingRef.Ref,
			},
		},
	}
}

// MarshalJSON encodes the active lesson card variant as a flat JSON object.
func (c SRSLessonCardDTO) MarshalJSON() ([]byte, error) {
	switch {
	case c.RadicalNaming != nil:
		return json.Marshal(c.RadicalNaming)
	case c.KanjiMeaning != nil:
		return json.Marshal(c.KanjiMeaning)
	case c.KanjiReading != nil:
		return json.Marshal(c.KanjiReading)
	case c.KanjiWriting != nil:
		return json.Marshal(c.KanjiWriting)
	case c.VocabMeaning != nil:
		return json.Marshal(c.VocabMeaning)
	case c.VocabReading != nil:
		return json.Marshal(c.VocabReading)
	default:
		return nil, fmt.Errorf("srs: empty SRSLessonCardDTO variant %q", c.CardType)
	}
}

// UnmarshalJSON decodes a flat lesson card JSON object by its cardType discriminator.
func (c *SRSLessonCardDTO) UnmarshalJSON(data []byte) error {
	var peek struct {
		CardType string `json:"cardType"`
	}
	if err := json.Unmarshal(data, &peek); err != nil {
		return err
	}
	switch studycard.CardType(peek.CardType) {
	case studycard.CardRadicalNaming:
		var v SRSLessonRadicalNamingCardDTO
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		*c = SRSLessonCardDTO{CardType: peek.CardType, RadicalNaming: &v}
		return nil
	case studycard.CardKanjiMeaning:
		var v SRSLessonKanjiMeaningCardDTO
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		*c = SRSLessonCardDTO{CardType: peek.CardType, KanjiMeaning: &v}
		return nil
	case studycard.CardKanjiReading:
		var v SRSLessonKanjiReadingCardDTO
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		*c = SRSLessonCardDTO{CardType: peek.CardType, KanjiReading: &v}
		return nil
	case studycard.CardKanjiWriting:
		var v SRSLessonKanjiWritingCardDTO
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		*c = SRSLessonCardDTO{CardType: peek.CardType, KanjiWriting: &v}
		return nil
	case studycard.CardVocabMeaning:
		var v SRSLessonVocabMeaningCardDTO
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		*c = SRSLessonCardDTO{CardType: peek.CardType, VocabMeaning: &v}
		return nil
	case studycard.CardVocabReading:
		var v SRSLessonVocabReadingCardDTO
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		*c = SRSLessonCardDTO{CardType: peek.CardType, VocabReading: &v}
		return nil
	default:
		return fmt.Errorf("srs: unknown SRSLessonCardDTO cardType %q", peek.CardType)
	}
}

// NullableSRSLessonCardDTO appends {type: "null"} to SRSLessonCardDTO's oneOf so
// OpenAPI 3.1 emits a flat 7-branch union instead of an intersection with null.
type NullableSRSLessonCardDTO struct {
	Card *SRSLessonCardDTO
}

// Schema exposes a nullable OpenAPI 3.1 discriminated oneOf schema reusing SRSLessonCardDTO.
func (NullableSRSLessonCardDTO) Schema(r huma.Registry) *huma.Schema {
	base := (SRSLessonCardDTO{}).Schema(r)
	base.OneOf = append(base.OneOf, &huma.Schema{Type: huma.TypeNull})
	return base
}

// MarshalJSON encodes null or the active lesson card variant.
func (n NullableSRSLessonCardDTO) MarshalJSON() ([]byte, error) {
	if n.Card == nil {
		return []byte("null"), nil
	}
	return json.Marshal(n.Card)
}

// UnmarshalJSON decodes null or a flat lesson card variant.
func (n *NullableSRSLessonCardDTO) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		n.Card = nil
		return nil
	}
	var card SRSLessonCardDTO
	if err := json.Unmarshal(trimmed, &card); err != nil {
		return err
	}
	n.Card = &card
	return nil
}

// =============================================================================
// Lesson Session DTOs
// =============================================================================

// SRSLessonSettingsDTO holds persisted lesson quiz UI settings.
type SRSLessonSettingsDTO struct {
	Modality          string `json:"modality" enum:"typed,flip" doc:"Primary answer modality."`
	MeaningStrictness string `json:"meaningStrictness" enum:"any_one,all_shown,all_hidden" doc:"Strictness mode for meaning cards."`
	ReadingStrictness string `json:"readingStrictness" enum:"count_shown,count_hidden" doc:"Strictness mode for reading cards."`
	OkuriganaMode     string `json:"okuriganaMode" enum:"guided,strict" doc:"Okurigana display mode for kun'yomi cards."`
}

// PatchSRSLessonSettingsDTO supports partial updates to lesson quiz UI settings.
// Explicit null values and unknown enums are validated in Go and rejected with 422.
type PatchSRSLessonSettingsDTO struct {
	Modality          server.PatchValue[string] `json:"modality,omitzero" doc:"Primary answer modality (typed or flip)."`
	MeaningStrictness server.PatchValue[string] `json:"meaningStrictness,omitzero" doc:"Strictness mode for meaning cards (any_one, all_shown, all_hidden)."`
	ReadingStrictness server.PatchValue[string] `json:"readingStrictness,omitzero" doc:"Strictness mode for reading cards (count_shown, count_hidden)."`
	OkuriganaMode     server.PatchValue[string] `json:"okuriganaMode,omitzero" doc:"Okurigana mode for kun'yomi cards (guided, strict)."`
}

// SRSLessonProgressDTO reports quiz progress counters for a lesson session.
type SRSLessonProgressDTO struct {
	TotalCards           int `json:"totalCards" doc:"Total quiz cards in this lesson session."`
	ClearedCards         int `json:"clearedCards" doc:"Cards cleared so far."`
	RemainingCards       int `json:"remainingCards" doc:"Cards still pending."`
	FirstTryCorrectCards int `json:"firstTryCorrectCards" doc:"Cards answered correctly on the first attempt."`
	TotalAttempts        int `json:"totalAttempts" doc:"Total submitted quiz attempts."`
}

// SRSGraduatedCardSummaryDTO describes one facet graduated into srs_cards at lesson completion.
type SRSGraduatedCardSummaryDTO struct {
	CardID                string     `json:"cardId" doc:"Opaque SRS card public ID."`
	EntryID               string     `json:"entryId" doc:"Opaque lexicon entry public ID."`
	FacetKey              string     `json:"facetKey" doc:"Facet identifier."`
	CardType              string     `json:"cardType" enum:"radical_naming,kanji_meaning,kanji_reading,kanji_writing,vocab_meaning,vocab_reading" doc:"Card type."`
	DueAt                 *time.Time `json:"dueAt" nullable:"true" doc:"Initial scheduled review timestamp (UTC ISO-8601), or null when skipped."`
	SkippedAlreadyLearned bool       `json:"skippedAlreadyLearned" doc:"True if this facet was already graduated before lesson completion."`
}

// SRSLessonGraduationResultDTO summarizes facet graduations when a lesson session completes.
type SRSLessonGraduationResultDTO struct {
	GraduatedCount int                          `json:"graduatedCount" doc:"Number of facets newly graduated into srs_cards."`
	SkippedCount   int                          `json:"skippedCount" doc:"Number of facets skipped because they were already graduated."`
	FirstDueAt     *time.Time                   `json:"firstDueAt" nullable:"true" doc:"Earliest due timestamp across graduated facets, or null."`
	Cards          []SRSGraduatedCardSummaryDTO `json:"cards" nullable:"false" doc:"Per-facet graduation outcomes."`
}

// SRSLessonSessionSummaryDTO summarizes an SRS lesson session without intro/card payloads.
type SRSLessonSessionSummaryDTO struct {
	ID                 string               `json:"id" doc:"Opaque lesson session public ID."`
	Status             string               `json:"status" enum:"active,completed,abandoned" doc:"Session lifecycle status."`
	Phase              string               `json:"phase" enum:"intro,quiz" doc:"Current lesson phase."`
	SourceCollectionID *string              `json:"sourceCollectionId" nullable:"true" doc:"Source collection public ID if scoped to one deck, or null."`
	FacetBudget        int                  `json:"facetBudget" doc:"Facet budget used when constructing this lesson."`
	Locale             string               `json:"locale" doc:"Resolved lesson content locale."`
	IntroIndex         int                  `json:"introIndex" doc:"Saved zero-based intro slide index for resume."`
	EntryCount         int                  `json:"entryCount" doc:"Number of entries introduced in this lesson."`
	Settings           SRSLessonSettingsDTO `json:"settings" doc:"Persisted quiz UI settings."`
	Progress           SRSLessonProgressDTO `json:"progress" doc:"Quiz progress counters."`
	CreatedAt          time.Time            `json:"createdAt" doc:"Creation timestamp (UTC ISO-8601)."`
	UpdatedAt          time.Time            `json:"updatedAt" doc:"Last update timestamp (UTC ISO-8601)."`
	LastActivityAt     time.Time            `json:"lastActivityAt" doc:"Last learner activity timestamp (UTC ISO-8601)."`
	CompletedAt        *time.Time           `json:"completedAt" nullable:"true" doc:"Completion or abandonment timestamp (UTC ISO-8601), or null."`
	ExpiresAt          time.Time            `json:"expiresAt" doc:"Expiry timestamp after which the session is pruned (UTC ISO-8601)."`
}

// SRSLessonSessionDetailDTO returns full lesson session state including intro sheets, quiz cards, and graduation summary.
type SRSLessonSessionDetailDTO struct {
	SRSLessonSessionSummaryDTO
	IntroEntries  []SRSLessonEntryIntroDTO      `json:"introEntries" nullable:"false" doc:"Ordered entry intro sheets."`
	CurrentCard   NullableSRSLessonCardDTO      `json:"currentCard" doc:"Current pending quiz card, or null when finished or abandoned."`
	UpcomingCards []SRSLessonCardDTO            `json:"upcomingCards" nullable:"false" doc:"Next up to 3 pending quiz cards for instant transitions."`
	Graduation    *SRSLessonGraduationResultDTO `json:"graduation,omitempty" doc:"Graduation result populated when the lesson completes."`
}

// ListSRSLessonSessionsResponseDTO wraps lesson session summaries in the standard collection envelope.
type ListSRSLessonSessionsResponseDTO struct {
	Items []SRSLessonSessionSummaryDTO `json:"items" nullable:"false" doc:"Matching non-expired lesson sessions."`
	Total int                          `json:"total" doc:"Total matching non-expired lesson sessions."`
}

// CreateSRSLessonSessionRequestDTO is the JSON body for POST /api/v1/srs/lessons/sessions.
type CreateSRSLessonSessionRequestDTO struct {
	CollectionID string                     `json:"collectionId,omitempty" maxLength:"32" doc:"Optional accessible collection public ID to scope lesson creation."`
	FacetBudget  *int                       `json:"facetBudget,omitempty" minimum:"4" maximum:"30" doc:"Optional facet budget for auto-batch mode (mutually exclusive with entryIds)."`
	EntryIDs     []string                   `json:"entryIds,omitempty" nullable:"false" minItems:"1" maxItems:"30" uniqueItems:"true" doc:"Explicit entry public IDs for picker mode (1..30, mutually exclusive with facetBudget)."`
	Locale       string                     `json:"locale,omitempty" maxLength:"16" doc:"Optional content locale override."`
	Settings     *PatchSRSLessonSettingsDTO `json:"settings,omitempty" doc:"Optional initial quiz UI settings."`
}

// UpdateSRSLessonSessionRequestDTO is the JSON body for PATCH /api/v1/srs/lessons/sessions/{sessionId}.
// Both fields are non-nullable; explicit null values are rejected with 422.
type UpdateSRSLessonSessionRequestDTO struct {
	IntroIndex server.PatchValue[int]                       `json:"introIndex,omitzero" doc:"Non-negative zero-based intro slide index."`
	Settings   server.PatchValue[PatchSRSLessonSettingsDTO] `json:"settings,omitzero" doc:"Partial update to mutable lesson quiz settings."`
}

// RecordSRSLessonCardResultRequestDTO is the JSON body for POST /api/v1/srs/lessons/sessions/{sessionId}/cards/{cardId}/result.
type RecordSRSLessonCardResultRequestDTO struct {
	Outcome    string `json:"outcome" enum:"correct,incorrect,dont_know" doc:"Settled quiz card outcome."`
	Overridden bool   `json:"overridden,omitempty" doc:"Whether an escape-hatch override changed the auto-graded outcome."`
	DurationMs *int   `json:"durationMs,omitempty" minimum:"0" maximum:"86400000" doc:"Optional elapsed answer time in milliseconds."`
	AttemptKey string `json:"attemptKey,omitempty" maxLength:"64" doc:"Optional idempotency key preventing duplicate commits on retry."`
}

// =============================================================================
// Discriminated Union: SRSReviewCardDTO
// =============================================================================

// SRSIntervalPreviewDTO describes the deterministic FSRS-6 outcome for one rating button.
type SRSIntervalPreviewDTO struct {
	Rating          string    `json:"rating" enum:"again,hard,good,easy" doc:"Recall rating."`
	NextState       string    `json:"nextState" enum:"new,learning,review,relearning" doc:"Resulting FSRS state."`
	DueAt           time.Time `json:"dueAt" doc:"Projected next due timestamp (UTC ISO-8601)."`
	IntervalSeconds int64     `json:"intervalSeconds" doc:"Projected interval length in seconds."`
}

// SRSIntervalPreviewSetDTO holds projected outcomes for all four ratings.
type SRSIntervalPreviewSetDTO struct {
	Again SRSIntervalPreviewDTO `json:"again" doc:"Preview when rated again."`
	Hard  SRSIntervalPreviewDTO `json:"hard" doc:"Preview when rated hard."`
	Good  SRSIntervalPreviewDTO `json:"good" doc:"Preview when rated good."`
	Easy  SRSIntervalPreviewDTO `json:"easy" doc:"Preview when rated easy."`
}

// SRSReviewCardBaseDTO holds scheduling snapshot and provenance fields shared by all review card variants.
type SRSReviewCardBaseDTO struct {
	CardID                   string                   `json:"cardId" doc:"Opaque SRS card public ID."`
	EntryID                  string                   `json:"entryId" doc:"Opaque canonical lexicon entry public ID."`
	EntryKind                string                   `json:"entryKind" enum:"kanji,radical,vocab" doc:"Canonical entry kind."`
	FacetKey                 string                   `json:"facetKey" doc:"Canonical facet identifier."`
	FSRSState                string                   `json:"fsrsState" enum:"new,learning,review,relearning" doc:"Current FSRS-6 state."`
	Stability                float64                  `json:"stability" doc:"Current FSRS stability in days."`
	Difficulty               float64                  `json:"difficulty" doc:"Current FSRS difficulty (1..10)."`
	Reps                     int                      `json:"reps" doc:"Total review repetitions."`
	Lapses                   int                      `json:"lapses" doc:"Total lapse count."`
	Step                     int                      `json:"step" doc:"Current intraday learning/relearning step."`
	DueAt                    time.Time                `json:"dueAt" doc:"Current due timestamp (UTC ISO-8601)."`
	LastReviewAt             *time.Time               `json:"lastReviewAt" nullable:"true" doc:"Previous review timestamp (UTC ISO-8601), or null."`
	BuriedUntil              *time.Time               `json:"buriedUntil" nullable:"true" doc:"Buried-until timestamp (UTC ISO-8601), or null."`
	Version                  int                      `json:"version" doc:"Monotonic optimistic-concurrency version."`
	OriginCollectionID       *string                  `json:"originCollectionId,omitempty" nullable:"true" doc:"Origin root deck public ID, if any."`
	OriginLocale             string                   `json:"originLocale" doc:"Origin content locale."`
	ResolvedFromCollectionID *string                  `json:"resolvedFromCollectionId,omitempty" nullable:"true" doc:"Collection public ID whose overlay supplied this card snapshot, if any."`
	IntervalPreviews         SRSIntervalPreviewSetDTO `json:"intervalPreviews" doc:"Deterministic 4-rating FSRS-6 interval previews."`
}

// SRSReviewRadicalNamingCardDTO is the radical_naming variant of SRSReviewCardDTO.
type SRSReviewRadicalNamingCardDTO struct {
	SRSReviewCardBaseDTO
	CardType string                  `json:"cardType" const:"radical_naming" doc:"Card type discriminator."`
	Payload  RadicalNamingPayloadDTO `json:"payload" doc:"Resolved radical naming card payload."`
}

// SRSReviewKanjiMeaningCardDTO is the kanji_meaning variant of SRSReviewCardDTO.
type SRSReviewKanjiMeaningCardDTO struct {
	SRSReviewCardBaseDTO
	CardType string                 `json:"cardType" const:"kanji_meaning" doc:"Card type discriminator."`
	Payload  KanjiMeaningPayloadDTO `json:"payload" doc:"Resolved kanji meaning card payload."`
}

// SRSReviewKanjiReadingCardDTO is the kanji_reading variant of SRSReviewCardDTO.
type SRSReviewKanjiReadingCardDTO struct {
	SRSReviewCardBaseDTO
	CardType string                 `json:"cardType" const:"kanji_reading" doc:"Card type discriminator."`
	Payload  KanjiReadingPayloadDTO `json:"payload" doc:"Resolved kanji reading card payload."`
}

// SRSReviewKanjiWritingCardDTO is the kanji_writing variant of SRSReviewCardDTO.
type SRSReviewKanjiWritingCardDTO struct {
	SRSReviewCardBaseDTO
	CardType string                 `json:"cardType" const:"kanji_writing" doc:"Card type discriminator."`
	Payload  KanjiWritingPayloadDTO `json:"payload" doc:"Resolved kanji writing card payload."`
}

// SRSReviewVocabMeaningCardDTO is the vocab_meaning variant of SRSReviewCardDTO.
type SRSReviewVocabMeaningCardDTO struct {
	SRSReviewCardBaseDTO
	CardType string                 `json:"cardType" const:"vocab_meaning" doc:"Card type discriminator."`
	Payload  VocabMeaningPayloadDTO `json:"payload" doc:"Resolved vocab meaning card payload."`
}

// SRSReviewVocabReadingCardDTO is the vocab_reading variant of SRSReviewCardDTO.
type SRSReviewVocabReadingCardDTO struct {
	SRSReviewCardBaseDTO
	CardType string                 `json:"cardType" const:"vocab_reading" doc:"Card type discriminator."`
	Payload  VocabReadingPayloadDTO `json:"payload" doc:"Resolved vocab reading card payload."`
}

// SRSReviewCardDTO is a discriminated union (oneOf + discriminator.mapping on cardType).
type SRSReviewCardDTO struct {
	CardType      string
	RadicalNaming *SRSReviewRadicalNamingCardDTO
	KanjiMeaning  *SRSReviewKanjiMeaningCardDTO
	KanjiReading  *SRSReviewKanjiReadingCardDTO
	KanjiWriting  *SRSReviewKanjiWritingCardDTO
	VocabMeaning  *SRSReviewVocabMeaningCardDTO
	VocabReading  *SRSReviewVocabReadingCardDTO
}

// Schema exposes an OpenAPI 3.1 discriminated oneOf schema with fixed variant order.
func (SRSReviewCardDTO) Schema(r huma.Registry) *huma.Schema {
	radicalNamingRef := r.Schema(reflect.TypeFor[SRSReviewRadicalNamingCardDTO](), true, "")
	meaningRef := r.Schema(reflect.TypeFor[SRSReviewKanjiMeaningCardDTO](), true, "")
	readingRef := r.Schema(reflect.TypeFor[SRSReviewKanjiReadingCardDTO](), true, "")
	writingRef := r.Schema(reflect.TypeFor[SRSReviewKanjiWritingCardDTO](), true, "")
	vocabMeaningRef := r.Schema(reflect.TypeFor[SRSReviewVocabMeaningCardDTO](), true, "")
	vocabReadingRef := r.Schema(reflect.TypeFor[SRSReviewVocabReadingCardDTO](), true, "")
	return &huma.Schema{
		OneOf: []*huma.Schema{radicalNamingRef, meaningRef, readingRef, writingRef, vocabMeaningRef, vocabReadingRef},
		Discriminator: &huma.Discriminator{
			PropertyName: "cardType",
			Mapping: map[string]string{
				string(studycard.CardRadicalNaming): radicalNamingRef.Ref,
				string(studycard.CardKanjiMeaning):  meaningRef.Ref,
				string(studycard.CardKanjiReading):  readingRef.Ref,
				string(studycard.CardKanjiWriting):  writingRef.Ref,
				string(studycard.CardVocabMeaning):  vocabMeaningRef.Ref,
				string(studycard.CardVocabReading):  vocabReadingRef.Ref,
			},
		},
	}
}

// MarshalJSON encodes the active review card variant as a flat JSON object.
func (c SRSReviewCardDTO) MarshalJSON() ([]byte, error) {
	switch {
	case c.RadicalNaming != nil:
		return json.Marshal(c.RadicalNaming)
	case c.KanjiMeaning != nil:
		return json.Marshal(c.KanjiMeaning)
	case c.KanjiReading != nil:
		return json.Marshal(c.KanjiReading)
	case c.KanjiWriting != nil:
		return json.Marshal(c.KanjiWriting)
	case c.VocabMeaning != nil:
		return json.Marshal(c.VocabMeaning)
	case c.VocabReading != nil:
		return json.Marshal(c.VocabReading)
	default:
		return nil, fmt.Errorf("srs: empty SRSReviewCardDTO variant %q", c.CardType)
	}
}

// UnmarshalJSON decodes a flat review card JSON object by its cardType discriminator.
func (c *SRSReviewCardDTO) UnmarshalJSON(data []byte) error {
	var peek struct {
		CardType string `json:"cardType"`
	}
	if err := json.Unmarshal(data, &peek); err != nil {
		return err
	}
	switch studycard.CardType(peek.CardType) {
	case studycard.CardRadicalNaming:
		var v SRSReviewRadicalNamingCardDTO
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		*c = SRSReviewCardDTO{CardType: peek.CardType, RadicalNaming: &v}
		return nil
	case studycard.CardKanjiMeaning:
		var v SRSReviewKanjiMeaningCardDTO
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		*c = SRSReviewCardDTO{CardType: peek.CardType, KanjiMeaning: &v}
		return nil
	case studycard.CardKanjiReading:
		var v SRSReviewKanjiReadingCardDTO
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		*c = SRSReviewCardDTO{CardType: peek.CardType, KanjiReading: &v}
		return nil
	case studycard.CardKanjiWriting:
		var v SRSReviewKanjiWritingCardDTO
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		*c = SRSReviewCardDTO{CardType: peek.CardType, KanjiWriting: &v}
		return nil
	case studycard.CardVocabMeaning:
		var v SRSReviewVocabMeaningCardDTO
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		*c = SRSReviewCardDTO{CardType: peek.CardType, VocabMeaning: &v}
		return nil
	case studycard.CardVocabReading:
		var v SRSReviewVocabReadingCardDTO
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		*c = SRSReviewCardDTO{CardType: peek.CardType, VocabReading: &v}
		return nil
	default:
		return fmt.Errorf("srs: unknown SRSReviewCardDTO cardType %q", peek.CardType)
	}
}

// =============================================================================
// Review Queue & Grading DTOs
// =============================================================================

// SRSReviewQueueResponseDTO returns a sibling-separated window of due review cards.
type SRSReviewQueueResponseDTO struct {
	Items       []SRSReviewCardDTO `json:"items" nullable:"false" doc:"Due unburied review cards in presentation order."`
	Total       int                `json:"total" doc:"Total unburied due cards matching the requested scope."`
	BuriedCount int                `json:"buriedCount" doc:"Due cards in scope currently buried until rollover."`
	NextDueAt   *time.Time         `json:"nextDueAt" nullable:"true" doc:"Earliest future due timestamp (UTC ISO-8601), or null."`
	AsOf        time.Time          `json:"asOf" doc:"Server timestamp when the queue was assembled (UTC ISO-8601)."`
}

// GradeSRSReviewRequestDTO is the JSON body for POST /api/v1/srs/reviews/{cardId}/grade.
type GradeSRSReviewRequestDTO struct {
	Rating             string `json:"rating" enum:"again,hard,good,easy" doc:"FSRS-6 recall rating."`
	Modality           string `json:"modality" enum:"typed,writing,flip" doc:"Review answer modality used."`
	Overridden         bool   `json:"overridden,omitempty" doc:"Whether an escape-hatch override was used."`
	DurationMs         *int   `json:"durationMs,omitempty" minimum:"0" maximum:"86400000" doc:"Optional elapsed answer time in milliseconds."`
	AttemptKey         string `json:"attemptKey,omitempty" maxLength:"64" doc:"Optional idempotency key preventing duplicate review commits."`
	SourceCollectionID string `json:"sourceCollectionId,omitempty" maxLength:"32" doc:"Optional accessible source collection public ID for review log provenance."`
	ExpectedVersion    *int   `json:"expectedVersion,omitempty" minimum:"1" doc:"Optional optimistic-concurrency card version guard."`
}

// GradeSRSReviewResponseDTO returns the FSRS-6 receipt after grading a review card.
// When replayed is true, fsrsState, stability, difficulty, elapsedDays, scheduledDays,
// step, lastReviewAt, and dueAt reflect the historical logged review receipt while reps,
// lapses, and version reflect the current card snapshot.
type GradeSRSReviewResponseDTO struct {
	CardID             string     `json:"cardId" doc:"Opaque SRS card public ID."`
	ReviewLogID        string     `json:"reviewLogId" doc:"Opaque review log public ID."`
	FSRSState          string     `json:"fsrsState" enum:"new,learning,review,relearning" doc:"Updated FSRS-6 state."`
	Stability          float64    `json:"stability" doc:"Updated FSRS stability in days."`
	Difficulty         float64    `json:"difficulty" doc:"Updated FSRS difficulty (1..10)."`
	ElapsedDays        float64    `json:"elapsedDays" doc:"Elapsed days since previous review."`
	ScheduledDays      float64    `json:"scheduledDays" doc:"Scheduled interval in days."`
	Reps               int        `json:"reps" doc:"Updated total repetitions."`
	Lapses             int        `json:"lapses" doc:"Updated total lapses."`
	Step               int        `json:"step" doc:"Updated learning/relearning step."`
	DueAt              time.Time  `json:"dueAt" doc:"Next due timestamp (UTC ISO-8601)."`
	LastReviewAt       time.Time  `json:"lastReviewAt" doc:"Committed review timestamp (UTC ISO-8601)."`
	Version            int        `json:"version" doc:"Updated monotonic card version."`
	BuriedSiblingCount int        `json:"buriedSiblingCount" doc:"Number of sibling cards buried until rollover."`
	NextDueAt          *time.Time `json:"nextDueAt" nullable:"true" doc:"Earliest upcoming due review timestamp across all cards (UTC ISO-8601), or null."`
	Replayed           bool       `json:"replayed" doc:"True when returned idempotently from an existing attemptKey."`
}

// =============================================================================
// Card Management DTOs
// =============================================================================

// SRSCardSummaryDTO describes an SRS card record in management list/update responses.
type SRSCardSummaryDTO struct {
	CardID                string     `json:"cardId" doc:"Opaque SRS card public ID."`
	EntryID               string     `json:"entryId" doc:"Opaque canonical lexicon entry public ID."`
	EntryKind             string     `json:"entryKind" enum:"kanji,radical,vocab" doc:"Canonical entry kind."`
	Display               string     `json:"display" doc:"Glyph or display headword."`
	PrimaryMeaning        string     `json:"primaryMeaning" doc:"Locale-resolved primary meaning."`
	CardType              string     `json:"cardType" enum:"radical_naming,kanji_meaning,kanji_reading,kanji_writing,vocab_meaning,vocab_reading" doc:"Card type."`
	FacetKey              string     `json:"facetKey" doc:"Canonical facet identifier."`
	Status                string     `json:"status" enum:"active,suspended,known" doc:"Card lifecycle status."`
	Graduated             bool       `json:"graduated" doc:"Whether this card has graduated from lessons."`
	FSRSState             string     `json:"fsrsState" enum:"new,learning,review,relearning" doc:"Current FSRS-6 state."`
	Stability             float64    `json:"stability" doc:"Current FSRS stability in days."`
	Difficulty            float64    `json:"difficulty" doc:"Current FSRS difficulty (1..10)."`
	Reps                  int        `json:"reps" doc:"Total review repetitions."`
	Lapses                int        `json:"lapses" doc:"Total lapses."`
	Step                  int        `json:"step" doc:"Current learning/relearning step."`
	DueAt                 *time.Time `json:"dueAt" nullable:"true" doc:"Due timestamp (UTC ISO-8601), or null when ungraduated."`
	LastReviewAt          *time.Time `json:"lastReviewAt" nullable:"true" doc:"Previous review timestamp (UTC ISO-8601), or null."`
	BuriedUntil           *time.Time `json:"buriedUntil" nullable:"true" doc:"Buried-until timestamp (UTC ISO-8601), or null."`
	CardGeneration        int        `json:"cardGeneration" doc:"Generation counter incremented on reset."`
	Version               int        `json:"version" doc:"Monotonic optimistic-concurrency version."`
	OriginCollectionID    *string    `json:"originCollectionId" nullable:"true" doc:"Opaque origin collection public ID, or null."`
	OriginCollectionTitle *string    `json:"originCollectionTitle" nullable:"true" doc:"Origin collection title (null when inaccessible or unset)."`
	OriginLocale          string     `json:"originLocale" doc:"Origin content locale."`
	CreatedAt             time.Time  `json:"createdAt" doc:"Creation timestamp (UTC ISO-8601)."`
	UpdatedAt             time.Time  `json:"updatedAt" doc:"Last update timestamp (UTC ISO-8601)."`
}

// ListSRSCardsResponseDTO wraps keyset-paginated SRS card summaries.
type ListSRSCardsResponseDTO struct {
	Items      []SRSCardSummaryDTO `json:"items" nullable:"false" doc:"Matching SRS cards."`
	Total      int                 `json:"total" doc:"Total matching SRS cards."`
	NextCursor string              `json:"nextCursor,omitempty" doc:"Opaque keyset pagination cursor for the next page."`
}

// UpdateSRSCardRequestDTO is the JSON body for PATCH /api/v1/srs/cards/{cardId}.
type UpdateSRSCardRequestDTO struct {
	Action string `json:"action" enum:"suspend,unsuspend,mark_known,reset" doc:"Card lifecycle action to apply."`
}

// =============================================================================
// Huma Input / Output Wrappers
// =============================================================================

type SRSSettingsOutput struct {
	Body SRSSettingsDTO
}

type UpdateSRSSettingsHTTPInput struct {
	Body UpdateSRSSettingsRequestDTO
}

type ListSRSEnrollmentsOutput struct {
	Body ListSRSEnrollmentsResponseDTO
}

type SRSEnrollmentOutput struct {
	Body SRSEnrollmentDTO
}

type UpsertSRSEnrollmentHTTPInput struct {
	CollectionID string `path:"collectionId" minLength:"8" maxLength:"32" doc:"Opaque root collection public ID."`
	Body         UpsertSRSEnrollmentRequestDTO
}

type UpdateSRSEnrollmentHTTPInput struct {
	CollectionID string `path:"collectionId" minLength:"8" maxLength:"32" doc:"Opaque root collection public ID."`
	Body         PatchSRSEnrollmentRequestDTO
}

type DeleteSRSEnrollmentHTTPInput struct {
	CollectionID  string `path:"collectionId" minLength:"8" maxLength:"32" doc:"Opaque root collection public ID."`
	SuspendUnique bool   `query:"suspendUnique" default:"false" doc:"Suspend active graduated cards unique to this deck tree."`
}

type SRSSummaryOutput struct {
	Body SRSGlobalSummaryDTO
}

type GetSRSDeckSummaryHTTPInput struct {
	CollectionID string `path:"collectionId" minLength:"8" maxLength:"32" doc:"Opaque accessible collection public ID."`
}

type SRSDeckSummaryOutput struct {
	Body SRSDeckCoverageSummaryDTO
}

type ListSRSLessonCandidatesHTTPInput struct {
	CollectionID  string                    `query:"collectionId" maxLength:"32" doc:"Optional accessible collection public ID."`
	FacetBudget   server.OptionalParam[int] `query:"facetBudget" minimum:"4" maximum:"30" doc:"Optional whole-entry facet budget override (4..30)."`
	IncludeLocked bool                      `query:"includeLocked" default:"false" doc:"Include prerequisite-locked entries in the response."`
	Locale        string                    `query:"locale" maxLength:"16" doc:"Optional study locale override."`
}

type SRSLessonCandidatesOutput struct {
	Body SRSLessonCandidatesResponseDTO
}

type TriageSRSLessonsHTTPInput struct {
	Body TriageSRSLessonsRequestDTO
}

type SRSTriageResultOutput struct {
	Body SRSTriageResultDTO
}

type ListSRSLessonSessionsHTTPInput struct {
	Status       string `query:"status" default:"active" enum:"active,completed,abandoned,all" doc:"Filter by lesson session status."`
	CollectionID string `query:"collectionId" maxLength:"32" doc:"Optional filter by source collection public ID."`
	Limit        int    `query:"limit" default:"20" minimum:"1" maximum:"50" doc:"Maximum number of sessions to return."`
}

type ListSRSLessonSessionsOutput struct {
	Body ListSRSLessonSessionsResponseDTO
}

type CreateSRSLessonSessionHTTPInput struct {
	Body CreateSRSLessonSessionRequestDTO
}

type CreateSRSLessonSessionOutput struct {
	Location string `header:"Location" doc:"URL of the newly created SRS lesson session."`
	Body     SRSLessonSessionDetailDTO
}

type SRSLessonSessionIDInput struct {
	SessionID string `path:"sessionId" minLength:"8" maxLength:"32" doc:"Opaque SRS lesson session public ID."`
}

type SRSLessonSessionDetailOutput struct {
	Body SRSLessonSessionDetailDTO
}

type UpdateSRSLessonSessionHTTPInput struct {
	SessionID string `path:"sessionId" minLength:"8" maxLength:"32" doc:"Opaque SRS lesson session public ID."`
	Body      UpdateSRSLessonSessionRequestDTO
}

type RecordSRSLessonCardResultHTTPInput struct {
	SessionID string `path:"sessionId" minLength:"8" maxLength:"32" doc:"Opaque SRS lesson session public ID."`
	CardID    string `path:"cardId" minLength:"8" maxLength:"32" doc:"Opaque SRS lesson card public ID."`
	Body      RecordSRSLessonCardResultRequestDTO
}

type GetSRSReviewQueueHTTPInput struct {
	CollectionID string `query:"collectionId" maxLength:"32" doc:"Optional accessible collection public ID filter."`
	Limit        int    `query:"limit" default:"20" minimum:"1" maximum:"50" doc:"Maximum number of due review cards to return."`
	Locale       string `query:"locale" maxLength:"16" doc:"Optional content locale override."`
}

type SRSReviewQueueOutput struct {
	Body SRSReviewQueueResponseDTO
}

type GradeSRSReviewHTTPInput struct {
	CardID string `path:"cardId" minLength:"8" maxLength:"32" doc:"Opaque SRS card public ID."`
	Body   GradeSRSReviewRequestDTO
}

type GradeSRSReviewOutput struct {
	Body GradeSRSReviewResponseDTO
}

type ListSRSCardsHTTPInput struct {
	Status       string `query:"status" default:"all" enum:"active,suspended,known,all" doc:"Filter by card status."`
	EntryID      string `query:"entryId" maxLength:"32" doc:"Optional lexicon entry public ID filter."`
	CardType     string `query:"cardType" enum:"radical_naming,kanji_meaning,kanji_reading,kanji_writing,vocab_meaning,vocab_reading" doc:"Optional card type filter."`
	CollectionID string `query:"collectionId" maxLength:"32" doc:"Optional accessible origin collection public ID filter."`
	Cursor       string `query:"cursor" maxLength:"128" doc:"Opaque keyset pagination cursor."`
	Limit        int    `query:"limit" default:"20" minimum:"1" maximum:"50" doc:"Maximum number of cards to return."`
}

type ListSRSCardsOutput struct {
	Body ListSRSCardsResponseDTO
}

type UpdateSRSCardHTTPInput struct {
	CardID string `path:"cardId" minLength:"8" maxLength:"32" doc:"Opaque SRS card public ID."`
	Body   UpdateSRSCardRequestDTO
}

type SRSCardSummaryOutput struct {
	Body SRSCardSummaryDTO
}

// =============================================================================
// Request Parsers & Explicit Go Validation (for PatchValue / Optional fields)
// =============================================================================

func parseUpdateSettingsRequest(dto UpdateSRSSettingsRequestDTO) (UpdateSettingsInput, []ValidationIssue) {
	var out UpdateSettingsInput
	var issues []ValidationIssue

	if dto.FSRSWeights.Set {
		switch {
		case dto.FSRSWeights.Null:
			issues = append(issues, ValidationIssue{Field: "fsrsWeights", Code: "validation.not_null"})
		case len(dto.FSRSWeights.Value) != fsrs.WeightsLen:
			issues = append(issues, ValidationIssue{
				Field:  "fsrsWeights",
				Code:   "srs.settings.invalid_weights",
				Params: map[string]any{"expectedLength": fsrs.WeightsLen, "actualLength": len(dto.FSRSWeights.Value)},
			})
		default:
			var w fsrs.Weights
			copy(w[:], dto.FSRSWeights.Value)
			out.FSRSWeights = &w
		}
	}
	if dto.DesiredRetention.Set {
		if dto.DesiredRetention.Null {
			issues = append(issues, ValidationIssue{Field: "desiredRetention", Code: "validation.not_null"})
		} else {
			v := dto.DesiredRetention.Value
			out.DesiredRetention = &v
		}
	}
	if dto.MaxIntervalDays.Set {
		if dto.MaxIntervalDays.Null {
			issues = append(issues, ValidationIssue{Field: "maxIntervalDays", Code: "validation.not_null"})
		} else {
			v := dto.MaxIntervalDays.Value
			out.MaxIntervalDays = &v
		}
	}
	if dto.EnableFuzz.Set {
		if dto.EnableFuzz.Null {
			issues = append(issues, ValidationIssue{Field: "enableFuzz", Code: "validation.not_null"})
		} else {
			v := dto.EnableFuzz.Value
			out.EnableFuzz = &v
		}
	}
	if dto.LearningStepMinutes.Set {
		if dto.LearningStepMinutes.Null {
			issues = append(issues, ValidationIssue{Field: "learningStepMinutes", Code: "validation.not_null"})
		} else {
			v := dto.LearningStepMinutes.Value
			out.LearningStepMinutes = &v
		}
	}
	if dto.DefaultLessonFacetBudget.Set {
		if dto.DefaultLessonFacetBudget.Null {
			issues = append(issues, ValidationIssue{Field: "defaultLessonFacetBudget", Code: "validation.not_null"})
		} else {
			v := dto.DefaultLessonFacetBudget.Value
			out.DefaultLessonFacetBudget = &v
		}
	}
	if dto.PrereqThresholdDays.Set {
		if dto.PrereqThresholdDays.Null {
			issues = append(issues, ValidationIssue{Field: "prereqThresholdDays", Code: "validation.not_null"})
		} else {
			v := dto.PrereqThresholdDays.Value
			out.PrereqThresholdDays = &v
		}
	}
	if dto.EnabledCardTypes.Set {
		if dto.EnabledCardTypes.Null {
			issues = append(issues, ValidationIssue{Field: "enabledCardTypes", Code: "validation.not_null"})
		} else {
			cts, ctIssues := parseStrictCardTypes(dto.EnabledCardTypes.Value, "enabledCardTypes")
			issues = append(issues, ctIssues...)
			out.EnabledCardTypes = cts
			out.HasEnabledCardTypes = true
		}
	}
	if dto.BurySiblings.Set {
		if dto.BurySiblings.Null {
			issues = append(issues, ValidationIssue{Field: "burySiblings", Code: "validation.not_null"})
		} else {
			v := dto.BurySiblings.Value
			out.BurySiblings = &v
		}
	}
	if dto.ShowGradeTuning.Set {
		if dto.ShowGradeTuning.Null {
			issues = append(issues, ValidationIssue{Field: "showGradeTuning", Code: "validation.not_null"})
		} else {
			v := dto.ShowGradeTuning.Value
			out.ShowGradeTuning = &v
		}
	}
	if dto.FlipFourButtons.Set {
		if dto.FlipFourButtons.Null {
			issues = append(issues, ValidationIssue{Field: "flipFourButtons", Code: "validation.not_null"})
		} else {
			v := dto.FlipFourButtons.Value
			out.FlipFourButtons = &v
		}
	}
	if dto.RolloverHour.Set {
		if dto.RolloverHour.Null {
			issues = append(issues, ValidationIssue{Field: "rolloverHour", Code: "validation.not_null"})
		} else {
			v := dto.RolloverHour.Value
			out.RolloverHour = &v
		}
	}
	if dto.Timezone.Set {
		switch {
		case dto.Timezone.Null:
			issues = append(issues, ValidationIssue{Field: "timezone", Code: "validation.not_null"})
		case len(dto.Timezone.Value) > MaxTimezoneLength:
			issues = append(issues, ValidationIssue{
				Field:  "timezone",
				Code:   "srs.settings.invalid_timezone",
				Params: map[string]any{"max": MaxTimezoneLength},
			})
		default:
			v := dto.Timezone.Value
			out.Timezone = &v
		}
	}

	return out, issues
}

func parseUpsertEnrollmentRequest(dto UpsertSRSEnrollmentRequestDTO) (UpsertEnrollmentInput, []ValidationIssue) {
	var issues []ValidationIssue
	var cts []studycard.CardType
	if !dto.OverrideCardTypes && len(dto.EnabledCardTypes) > 0 {
		issues = append(issues, ValidationIssue{
			Field: "enabledCardTypes",
			Code:  "srs.enrollment.override_required",
		})
	} else if dto.OverrideCardTypes {
		var ctIssues []ValidationIssue
		cts, ctIssues = parseStrictCardTypes(dto.EnabledCardTypes, "enabledCardTypes")
		issues = append(issues, ctIssues...)
	}
	return UpsertEnrollmentInput{
		Status:              EnrollmentStatus(dto.Status),
		Priority:            dto.Priority,
		OverrideCardTypes:   dto.OverrideCardTypes,
		EnabledCardTypes:    cts,
		DailyNewFacetsLimit: dto.DailyNewFacetsLimit,
		LocaleOverride:      dto.LocaleOverride,
	}, issues
}

func parsePatchEnrollmentRequest(dto PatchSRSEnrollmentRequestDTO) (PatchEnrollmentInput, []ValidationIssue) {
	var out PatchEnrollmentInput
	var issues []ValidationIssue

	if dto.Status.Set {
		if dto.Status.Null {
			issues = append(issues, ValidationIssue{Field: "status", Code: "validation.not_null"})
		} else {
			st := EnrollmentStatus(dto.Status.Value)
			if !st.Valid() {
				issues = append(issues, ValidationIssue{
					Field:  "status",
					Code:   "srs.enrollment.invalid_status",
					Params: map[string]any{"value": dto.Status.Value},
				})
			} else {
				out.Status = FieldPatch[EnrollmentStatus]{Set: true, Value: st}
			}
		}
	}
	if dto.Priority.Set {
		if dto.Priority.Null {
			issues = append(issues, ValidationIssue{Field: "priority", Code: "validation.not_null"})
		} else {
			out.Priority = FieldPatch[int]{Set: true, Value: dto.Priority.Value}
		}
	}
	if dto.OverrideCardTypes.Set {
		if dto.OverrideCardTypes.Null {
			issues = append(issues, ValidationIssue{Field: "overrideCardTypes", Code: "validation.not_null"})
		} else {
			out.OverrideCardTypes = FieldPatch[bool]{Set: true, Value: dto.OverrideCardTypes.Value}
		}
	}
	if dto.EnabledCardTypes.Set {
		if dto.EnabledCardTypes.Null {
			out.EnabledCardTypes = FieldPatch[[]studycard.CardType]{Set: true, Null: true}
		} else {
			cts, ctIssues := parseStrictCardTypes(dto.EnabledCardTypes.Value, "enabledCardTypes")
			issues = append(issues, ctIssues...)
			out.EnabledCardTypes = FieldPatch[[]studycard.CardType]{Set: true, Value: cts}
		}
	}
	if dto.DailyNewFacetsLimit.Set {
		if dto.DailyNewFacetsLimit.Null {
			out.DailyNewFacetsLimit = FieldPatch[int]{Set: true, Null: true}
		} else {
			out.DailyNewFacetsLimit = FieldPatch[int]{Set: true, Value: dto.DailyNewFacetsLimit.Value}
		}
	}
	if dto.LocaleOverride.Set {
		switch {
		case dto.LocaleOverride.Null:
			out.LocaleOverride = FieldPatch[string]{Set: true, Null: true}
		case len(dto.LocaleOverride.Value) > MaxLocaleOverrideLength:
			issues = append(issues, ValidationIssue{
				Field:  "localeOverride",
				Code:   "srs.enrollment.invalid_locale",
				Params: map[string]any{"max": MaxLocaleOverrideLength},
			})
		default:
			out.LocaleOverride = FieldPatch[string]{Set: true, Value: dto.LocaleOverride.Value}
		}
	}

	return out, issues
}

func parseStrictCardTypes(raw []string, field string) ([]studycard.CardType, []ValidationIssue) {
	maxCardTypes := len(studycard.DefaultCardTypes)
	if len(raw) == 0 {
		return nil, []ValidationIssue{{Field: field, Code: "srs.card_types.empty"}}
	}
	if len(raw) > maxCardTypes {
		return nil, []ValidationIssue{{
			Field:  field,
			Code:   "srs.card_types.too_many",
			Params: map[string]any{"max": maxCardTypes},
		}}
	}
	seen := make(map[studycard.CardType]struct{}, len(raw))
	out := make([]studycard.CardType, 0, len(raw))
	var issues []ValidationIssue
	for i, s := range raw {
		ct := studycard.CardType(s)
		if !ct.Valid() {
			issues = append(issues, ValidationIssue{
				Field:  fmt.Sprintf("%s[%d]", field, i),
				Code:   "srs.card_type.invalid",
				Params: map[string]any{"value": s},
			})
			continue
		}
		if _, dup := seen[ct]; dup {
			issues = append(issues, ValidationIssue{
				Field:  fmt.Sprintf("%s[%d]", field, i),
				Code:   "srs.card_types.duplicate",
				Params: map[string]any{"value": s},
			})
			continue
		}
		seen[ct] = struct{}{}
		out = append(out, ct)
	}
	return out, issues
}

func parsePatchLessonSettings(dto *PatchSRSLessonSettingsDTO) (*UpdateLessonSettingsInput, []ValidationIssue) {
	if dto == nil {
		return nil, nil
	}
	var out UpdateLessonSettingsInput
	var issues []ValidationIssue

	if dto.Modality.Set {
		if dto.Modality.Null {
			issues = append(issues, ValidationIssue{Field: "settings.modality", Code: "validation.not_null"})
		} else {
			v := LessonModality(dto.Modality.Value)
			if !v.Valid() {
				issues = append(issues, ValidationIssue{
					Field:  "settings.modality",
					Code:   "srs.lesson.invalid_setting",
					Params: map[string]any{"value": dto.Modality.Value},
				})
			} else {
				out.Modality = &v
			}
		}
	}
	if dto.MeaningStrictness.Set {
		if dto.MeaningStrictness.Null {
			issues = append(issues, ValidationIssue{Field: "settings.meaningStrictness", Code: "validation.not_null"})
		} else {
			v := MeaningStrictness(dto.MeaningStrictness.Value)
			if !v.Valid() {
				issues = append(issues, ValidationIssue{
					Field:  "settings.meaningStrictness",
					Code:   "srs.lesson.invalid_setting",
					Params: map[string]any{"value": dto.MeaningStrictness.Value},
				})
			} else {
				out.MeaningStrictness = &v
			}
		}
	}
	if dto.ReadingStrictness.Set {
		if dto.ReadingStrictness.Null {
			issues = append(issues, ValidationIssue{Field: "settings.readingStrictness", Code: "validation.not_null"})
		} else {
			v := ReadingStrictness(dto.ReadingStrictness.Value)
			if !v.Valid() {
				issues = append(issues, ValidationIssue{
					Field:  "settings.readingStrictness",
					Code:   "srs.lesson.invalid_setting",
					Params: map[string]any{"value": dto.ReadingStrictness.Value},
				})
			} else {
				out.ReadingStrictness = &v
			}
		}
	}
	if dto.OkuriganaMode.Set {
		if dto.OkuriganaMode.Null {
			issues = append(issues, ValidationIssue{Field: "settings.okuriganaMode", Code: "validation.not_null"})
		} else {
			v := OkuriganaMode(dto.OkuriganaMode.Value)
			if !v.Valid() {
				issues = append(issues, ValidationIssue{
					Field:  "settings.okuriganaMode",
					Code:   "srs.lesson.invalid_setting",
					Params: map[string]any{"value": dto.OkuriganaMode.Value},
				})
			} else {
				out.OkuriganaMode = &v
			}
		}
	}
	return &out, issues
}

func parseUpdateLessonSessionRequest(dto UpdateSRSLessonSessionRequestDTO) (UpdateLessonSessionInput, []ValidationIssue) {
	var out UpdateLessonSessionInput
	var issues []ValidationIssue

	if dto.IntroIndex.Set {
		if dto.IntroIndex.Null {
			issues = append(issues, ValidationIssue{Field: "introIndex", Code: "validation.not_null"})
		} else {
			v := dto.IntroIndex.Value
			out.IntroIndex = &v
		}
	}
	if dto.Settings.Set {
		if dto.Settings.Null {
			issues = append(issues, ValidationIssue{Field: "settings", Code: "validation.not_null"})
		} else {
			settingsPatch, sIssues := parsePatchLessonSettings(&dto.Settings.Value)
			issues = append(issues, sIssues...)
			out.Settings = settingsPatch
		}
	}
	return out, issues
}

// =============================================================================
// Domain -> DTO Mappers
// =============================================================================

func cardTypesToStrings(in []studycard.CardType) []string {
	out := make([]string, 0, len(in))
	for _, ct := range in {
		out = append(out, string(ct))
	}
	return out
}

func toSettingsDTO(s UserSettings) SRSSettingsDTO {
	weights := make([]float64, len(s.FSRSWeights))
	copy(weights, s.FSRSWeights[:])
	return SRSSettingsDTO{
		FSRSVersion:              s.FSRSVersion,
		FSRSWeights:              weights,
		WeightsOptimizedAt:       s.WeightsOptimizedAt,
		DesiredRetention:         s.DesiredRetention,
		MaxIntervalDays:          s.MaxIntervalDays,
		EnableFuzz:               s.EnableFuzz,
		LearningStepMinutes:      s.LearningStepMinutes,
		DefaultLessonFacetBudget: s.DefaultLessonFacetBudget,
		PrereqThresholdDays:      s.PrereqThresholdDays,
		EnabledCardTypes:         cardTypesToStrings(s.EnabledCardTypes),
		BurySiblings:             s.BurySiblings,
		ShowGradeTuning:          s.ShowGradeTuning,
		FlipFourButtons:          s.FlipFourButtons,
		RolloverHour:             s.RolloverHour,
		Timezone:                 s.Timezone,
		CreatedAt:                s.CreatedAt,
		UpdatedAt:                s.UpdatedAt,
		IsDefault:                s.IsDefault,
	}
}

func toEnrollmentDTO(e DeckEnrollment) SRSEnrollmentDTO {
	enabledLocales := slices.Clone(e.EnabledLocales)
	if enabledLocales == nil {
		enabledLocales = make([]string, 0)
	}
	return SRSEnrollmentDTO{
		RootCollectionID:    e.RootCollectionID,
		Title:               e.Title,
		Accessible:          e.Accessible,
		PrimaryLocale:       e.PrimaryLocale,
		EnabledLocales:      enabledLocales,
		Status:              string(e.Status),
		Priority:            e.Priority,
		OverrideCardTypes:   e.OverrideCardTypes,
		EnabledCardTypes:    cardTypesToStrings(e.EnabledCardTypes),
		EffectiveCardTypes:  cardTypesToStrings(e.EffectiveCardTypes),
		DailyNewFacetsLimit: e.DailyNewFacetsLimit,
		LocaleOverride:      e.LocaleOverride,
		CreatedAt:           e.CreatedAt,
		UpdatedAt:           e.UpdatedAt,
	}
}

func toDeckCoverageSummaryDTO(s DeckCoverageSummary) SRSDeckCoverageSummaryDTO {
	var enrStatus *string
	if s.EnrollmentStatus != nil {
		v := string(*s.EnrollmentStatus)
		enrStatus = &v
	}
	return SRSDeckCoverageSummaryDTO{
		CollectionID:            s.CollectionID,
		CollectionTitle:         s.CollectionTitle,
		ActiveLocale:            s.ActiveLocale,
		Enrolled:                s.Enrolled,
		EnrollmentStatus:        enrStatus,
		TotalEntries:            s.TotalEntries,
		NewEntries:              s.NewEntries,
		InProgressEntries:       s.InProgressEntries,
		LearnedEntries:          s.LearnedEntries,
		KnownEntries:            s.KnownEntries,
		SuspendedEntries:        s.SuspendedEntries,
		TotalActiveFacets:       s.TotalActiveFacets,
		NewFacets:               s.NewFacets,
		DueReviewFacets:         s.DueReviewFacets,
		LearningFacets:          s.LearningFacets,
		ReviewFacets:            s.ReviewFacets,
		RelearningFacets:        s.RelearningFacets,
		KnownFacets:             s.KnownFacets,
		SuspendedFacets:         s.SuspendedFacets,
		UniqueActiveCardCount:   s.UniqueActiveCardCount,
		DailyNewFacetsLimit:     s.DailyNewFacetsLimit,
		DailyNewFacetsUsed:      s.DailyNewFacetsUsed,
		DailyNewFacetsRemaining: s.DailyNewFacetsRemaining,
	}
}

func toGlobalSummaryDTO(s GlobalSummary) SRSGlobalSummaryDTO {
	decks := make([]SRSDeckCoverageSummaryDTO, 0, len(s.EnrolledDecks))
	for _, d := range s.EnrolledDecks {
		decks = append(decks, toDeckCoverageSummaryDTO(d))
	}
	return SRSGlobalSummaryDTO{
		AvailableLessonsCount:    s.AvailableLessonsCount,
		DueReviewsCount:          s.DueReviewsCount,
		BuriedDueCount:           s.BuriedDueCount,
		DueLearningCount:         s.DueLearningCount,
		DueRelearningCount:       s.DueRelearningCount,
		DueReviewCount:           s.DueReviewCount,
		TotalLearnedCards:        s.TotalLearnedCards,
		KnownCards:               s.KnownCards,
		SuspendedCards:           s.SuspendedCards,
		ReviewsTodayCount:        s.ReviewsTodayCount,
		LessonsTodayCount:        s.LessonsTodayCount,
		NextReviewDueAt:          s.NextReviewDueAt,
		ActiveLessonSessionCount: s.ActiveLessonSessionCount,
		EnrolledDecks:            decks,
		AsOf:                     s.AsOf,
	}
}

func toLessonCandidateEntryDTO(e LessonCandidateEntry) SRSLessonCandidateEntryDTO {
	facets := make([]SRSLessonCandidateFacetDTO, 0, len(e.Facets))
	for _, f := range e.Facets {
		facets = append(facets, SRSLessonCandidateFacetDTO{
			CardType: string(f.CardType),
			FacetKey: f.FacetKey,
			Status:   string(f.Status),
		})
	}
	missing := make([]SRSMissingPrerequisiteDTO, 0, len(e.MissingPrerequisites))
	for _, m := range e.MissingPrerequisites {
		missing = append(missing, SRSMissingPrerequisiteDTO{
			EntryID:           m.EntryID,
			EntryKind:         string(m.EntryKind),
			Display:           m.Display,
			Reason:            string(m.Reason),
			CurrentStability:  m.CurrentStability,
			RequiredStability: m.RequiredStability,
		})
	}
	return SRSLessonCandidateEntryDTO{
		EntryID:                 e.EntryID,
		EntryKind:               string(e.EntryKind),
		Display:                 e.Display,
		PrimaryMeaning:          e.PrimaryMeaning,
		OriginCollectionID:      e.OriginCollectionID,
		OriginLocale:            e.OriginLocale,
		Facets:                  facets,
		Locked:                  e.Locked,
		MissingPrerequisites:    missing,
		CoveredByIdenticalKanji: e.CoveredByIdenticalKanji,
	}
}

func toLessonCandidatesDTO(r LessonCandidatesResult) SRSLessonCandidatesResponseDTO {
	batch := make([]SRSLessonCandidateEntryDTO, 0, len(r.RecommendedBatch))
	for _, e := range r.RecommendedBatch {
		batch = append(batch, toLessonCandidateEntryDTO(e))
	}
	locked := make([]SRSLessonCandidateEntryDTO, 0, len(r.LockedEntries))
	for _, e := range r.LockedEntries {
		locked = append(locked, toLessonCandidateEntryDTO(e))
	}
	return SRSLessonCandidatesResponseDTO{
		RecommendedBatch:        batch,
		RecommendedFacetCount:   r.RecommendedFacetCount,
		EligibleEntryCount:      r.EligibleEntryCount,
		EligibleFacetCount:      r.EligibleFacetCount,
		LockedEntryCount:        r.LockedEntryCount,
		LockedEntries:           locked,
		FacetBudget:             r.FacetBudget,
		DailyNewFacetsRemaining: r.DailyNewFacetsRemaining,
		AsOf:                    r.AsOf,
	}
}

func toReadingHintDTOs(in []VocabKanjiReadingHint) []SRSVocabKanjiReadingHintDTO {
	out := make([]SRSVocabKanjiReadingHintDTO, 0, len(in))
	for _, h := range in {
		var rt *string
		if h.ReadingType != nil {
			v := string(*h.ReadingType)
			rt = &v
		}
		out = append(out, SRSVocabKanjiReadingHintDTO{
			KanjiEntryID:    h.KanjiEntryID,
			KanjiCharacter:  h.KanjiCharacter,
			CharIndex:       h.CharIndex,
			ReadingKana:     h.ReadingKana,
			ReadingType:     rt,
			IsIrregular:     h.IsIrregular,
			ReusedFromKanji: h.ReusedFromKanji,
			Source:          h.Source,
		})
	}
	return out
}

func toLessonEntryIntroDTO(in LessonEntryIntro) (SRSLessonEntryIntroDTO, error) {
	var payload SRSIntroPayloadDTO
	switch in.EntryKind {
	case entryoverlay.EntryKindRadical:
		p, ok := in.Payload.(RadicalIntroPayload)
		if !ok {
			return SRSLessonEntryIntroDTO{}, fmt.Errorf("%w: invalid radical intro payload type %T", ErrIncompatiblePayload, in.Payload)
		}
		var origin *StudyRadicalOriginKanjiRefDTO
		if p.OriginKanji != nil {
			o := StudyRadicalOriginKanjiRefDTO(*p.OriginKanji)
			origin = &o
		}
		payload = SRSIntroPayloadDTO{
			EntryKind: string(entryoverlay.EntryKindRadical),
			Radical: &SRSRadicalIntroPayloadDTO{
				EntryKind:             string(entryoverlay.EntryKindRadical),
				Character:             p.Character,
				Slug:                  p.Slug,
				JapaneseName:          p.JapaneseName,
				StrokeCount:           p.StrokeCount,
				KangxiNumber:          p.KangxiNumber,
				Positions:             studycard.NonNilStrings(p.Positions),
				OriginKanji:           origin,
				ActiveLocale:          p.ActiveLocale,
				ResolvedMeaningLocale: p.ResolvedMeaningLocale,
				Meanings:              carddto.ToMeaningItemDTOs(p.Meanings),
				UserSynonyms:          studycard.NonNilStrings(p.UserSynonyms),
				MeaningMnemonic:       humarichtext.NewNullableDocDTO(p.MeaningMnemonic),
				MeaningMnemonicLocale: p.MeaningMnemonicLocale,
				MeaningMnemonicSource: string(p.MeaningMnemonicSource),
				UserMeaningMnemonic:   humarichtext.NewNullableDocDTO(p.UserMeaningMnemonic),
				DeckNote:              humarichtext.NewNullableDocDTO(p.DeckNote),
				SourceCollectionID:    p.SourceCollectionID,
				SourceCollectionTitle: p.SourceCollectionTitle,
			},
		}
	case entryoverlay.EntryKindKanji:
		p, ok := in.Payload.(KanjiIntroPayload)
		if !ok {
			return SRSLessonEntryIntroDTO{}, fmt.Errorf("%w: invalid kanji intro payload type %T", ErrIncompatiblePayload, in.Payload)
		}
		attached := make([]SRSAttachedVocabPreviewDTO, 0, len(p.AttachedVocab))
		for _, av := range p.AttachedVocab {
			attached = append(attached, SRSAttachedVocabPreviewDTO{
				EntryID:        av.EntryID,
				DisplayForm:    av.DisplayForm,
				PrimaryReading: av.PrimaryReading,
				PrimaryMeaning: av.PrimaryMeaning,
				Readings:       toReadingHintDTOs(av.Readings),
			})
		}
		payload = SRSIntroPayloadDTO{
			EntryKind: string(entryoverlay.EntryKindKanji),
			Kanji: &SRSKanjiIntroPayloadDTO{
				EntryKind:             string(entryoverlay.EntryKindKanji),
				Character:             p.Character,
				StrokeCount:           p.StrokeCount,
				StrokePaths:           studycard.NonNilStrings(p.StrokePaths),
				JLPTLevel:             p.JLPTLevel,
				JoyoGrade:             p.JoyoGrade,
				Components:            carddto.ToComponentRefDTOs(p.Components),
				ActiveLocale:          p.ActiveLocale,
				ResolvedMeaningLocale: p.ResolvedMeaningLocale,
				Meanings:              carddto.ToMeaningItemDTOs(p.Meanings),
				UserSynonyms:          studycard.NonNilStrings(p.UserSynonyms),
				Readings:              carddto.ToReadingItemDTOs(p.Readings),
				MeaningMnemonic:       humarichtext.NewNullableDocDTO(p.MeaningMnemonic),
				MeaningMnemonicLocale: p.MeaningMnemonicLocale,
				MeaningMnemonicSource: string(p.MeaningMnemonicSource),
				UserMeaningMnemonic:   humarichtext.NewNullableDocDTO(p.UserMeaningMnemonic),
				ReadingMnemonic:       humarichtext.NewNullableDocDTO(p.ReadingMnemonic),
				ReadingMnemonicLocale: p.ReadingMnemonicLocale,
				ReadingMnemonicSource: string(p.ReadingMnemonicSource),
				UserReadingMnemonic:   humarichtext.NewNullableDocDTO(p.UserReadingMnemonic),
				DeckNote:              humarichtext.NewNullableDocDTO(p.DeckNote),
				AttachedVocab:         attached,
				SourceCollectionID:    p.SourceCollectionID,
				SourceCollectionTitle: p.SourceCollectionTitle,
			},
		}
	case entryoverlay.EntryKindVocab:
		p, ok := in.Payload.(VocabIntroPayload)
		if !ok {
			return SRSLessonEntryIntroDTO{}, fmt.Errorf("%w: invalid vocab intro payload type %T", ErrIncompatiblePayload, in.Payload)
		}
		payload = SRSIntroPayloadDTO{
			EntryKind: string(entryoverlay.EntryKindVocab),
			Vocab: &SRSVocabIntroPayloadDTO{
				EntryKind:             string(entryoverlay.EntryKindVocab),
				DisplayForm:           p.DisplayForm,
				PrimaryReading:        p.PrimaryReading,
				FuriganaSegments:      carddto.ToFuriganaSegmentDTOs(p.FuriganaSegments),
				UsuallyKana:           p.UsuallyKana,
				ActiveLocale:          p.ActiveLocale,
				ResolvedMeaningLocale: p.ResolvedMeaningLocale,
				Meanings:              carddto.ToMeaningItemDTOs(p.Meanings),
				UserSynonyms:          studycard.NonNilStrings(p.UserSynonyms),
				Senses:                carddto.ToVocabSenseRefDTOs(p.Senses),
				Readings:              carddto.ToReadingItemDTOs(p.Readings),
				Kanji:                 carddto.ToVocabKanjiChipRefDTOs(p.Kanji),
				KanjiReadingHints:     toReadingHintDTOs(p.KanjiReadingHints),
				MeaningMnemonic:       humarichtext.NewNullableDocDTO(p.MeaningMnemonic),
				MeaningMnemonicLocale: p.MeaningMnemonicLocale,
				MeaningMnemonicSource: string(p.MeaningMnemonicSource),
				UserMeaningMnemonic:   humarichtext.NewNullableDocDTO(p.UserMeaningMnemonic),
				ReadingMnemonic:       humarichtext.NewNullableDocDTO(p.ReadingMnemonic),
				ReadingMnemonicLocale: p.ReadingMnemonicLocale,
				ReadingMnemonicSource: string(p.ReadingMnemonicSource),
				UserReadingMnemonic:   humarichtext.NewNullableDocDTO(p.UserReadingMnemonic),
				DeckNote:              humarichtext.NewNullableDocDTO(p.DeckNote),
				ParentKanjiID:         p.ParentKanjiID,
				SourceCollectionID:    p.SourceCollectionID,
				SourceCollectionTitle: p.SourceCollectionTitle,
			},
		}
	default:
		return SRSLessonEntryIntroDTO{}, fmt.Errorf("%w: unsupported intro entry kind %q", ErrIncompatiblePayload, in.EntryKind)
	}
	targetFacets := make([]SRSLessonTargetFacetDTO, 0, len(in.TargetFacets))
	for _, tf := range in.TargetFacets {
		targetFacets = append(targetFacets, SRSLessonTargetFacetDTO{
			CardType: string(tf.CardType),
			FacetKey: tf.FacetKey,
		})
	}
	return SRSLessonEntryIntroDTO{
		Position:           in.Position,
		EntryID:            in.EntryID,
		EntryKind:          string(in.EntryKind),
		OriginCollectionID: in.OriginCollectionID,
		OriginLocale:       in.OriginLocale,
		TargetFacets:       targetFacets,
		Payload:            payload,
	}, nil
}

func toLessonCardDTO(c LessonCard) (SRSLessonCardDTO, error) {
	var lastOutcome *string
	if c.LastOutcome != nil {
		v := string(*c.LastOutcome)
		lastOutcome = &v
	}
	base := SRSLessonCardBaseDTO{
		ID:                 c.ID,
		FacetKey:           c.FacetKey,
		EntryID:            c.EntryID,
		EntryKind:          string(c.EntryKind),
		OriginCollectionID: c.OriginCollectionID,
		Status:             string(c.Status),
		AttemptCount:       c.AttemptCount,
		WrongCount:         c.WrongCount,
		LastOutcome:        lastOutcome,
		LastOverridden:     c.LastOverridden,
	}
	switch c.CardType {
	case studycard.CardRadicalNaming:
		p, err := carddto.ToRadicalNamingPayloadDTO(c.Payload)
		if err != nil {
			return SRSLessonCardDTO{}, err
		}
		return SRSLessonCardDTO{
			CardType:      string(studycard.CardRadicalNaming),
			RadicalNaming: &SRSLessonRadicalNamingCardDTO{SRSLessonCardBaseDTO: base, CardType: string(studycard.CardRadicalNaming), Payload: p},
		}, nil
	case studycard.CardKanjiMeaning:
		p, err := carddto.ToKanjiMeaningPayloadDTO(c.Payload)
		if err != nil {
			return SRSLessonCardDTO{}, err
		}
		return SRSLessonCardDTO{
			CardType:     string(studycard.CardKanjiMeaning),
			KanjiMeaning: &SRSLessonKanjiMeaningCardDTO{SRSLessonCardBaseDTO: base, CardType: string(studycard.CardKanjiMeaning), Payload: p},
		}, nil
	case studycard.CardKanjiReading:
		p, err := carddto.ToKanjiReadingPayloadDTO(c.Payload)
		if err != nil {
			return SRSLessonCardDTO{}, err
		}
		return SRSLessonCardDTO{
			CardType:     string(studycard.CardKanjiReading),
			KanjiReading: &SRSLessonKanjiReadingCardDTO{SRSLessonCardBaseDTO: base, CardType: string(studycard.CardKanjiReading), Payload: p},
		}, nil
	case studycard.CardKanjiWriting:
		p, err := carddto.ToKanjiWritingPayloadDTO(c.Payload)
		if err != nil {
			return SRSLessonCardDTO{}, err
		}
		return SRSLessonCardDTO{
			CardType:     string(studycard.CardKanjiWriting),
			KanjiWriting: &SRSLessonKanjiWritingCardDTO{SRSLessonCardBaseDTO: base, CardType: string(studycard.CardKanjiWriting), Payload: p},
		}, nil
	case studycard.CardVocabMeaning:
		p, err := carddto.ToVocabMeaningPayloadDTO(c.Payload)
		if err != nil {
			return SRSLessonCardDTO{}, err
		}
		return SRSLessonCardDTO{
			CardType:     string(studycard.CardVocabMeaning),
			VocabMeaning: &SRSLessonVocabMeaningCardDTO{SRSLessonCardBaseDTO: base, CardType: string(studycard.CardVocabMeaning), Payload: p},
		}, nil
	case studycard.CardVocabReading:
		p, err := carddto.ToVocabReadingPayloadDTO(c.Payload)
		if err != nil {
			return SRSLessonCardDTO{}, err
		}
		return SRSLessonCardDTO{
			CardType:     string(studycard.CardVocabReading),
			VocabReading: &SRSLessonVocabReadingCardDTO{SRSLessonCardBaseDTO: base, CardType: string(studycard.CardVocabReading), Payload: p},
		}, nil
	default:
		return SRSLessonCardDTO{}, fmt.Errorf("%w: unsupported lesson card type %q", ErrIncompatiblePayload, c.CardType)
	}
}

func toLessonSessionSummaryDTO(s LessonSessionSummary) SRSLessonSessionSummaryDTO {
	return SRSLessonSessionSummaryDTO{
		ID:                 s.ID,
		Status:             string(s.Status),
		Phase:              string(s.Phase),
		SourceCollectionID: s.SourceCollectionID,
		FacetBudget:        s.FacetBudget,
		Locale:             s.Locale,
		IntroIndex:         s.IntroIndex,
		EntryCount:         s.EntryCount,
		Settings: SRSLessonSettingsDTO{
			Modality:          string(s.Settings.Modality),
			MeaningStrictness: string(s.Settings.MeaningStrictness),
			ReadingStrictness: string(s.Settings.ReadingStrictness),
			OkuriganaMode:     string(s.Settings.OkuriganaMode),
		},
		Progress: SRSLessonProgressDTO{
			TotalCards:           s.Progress.TotalCards,
			ClearedCards:         s.Progress.ClearedCards,
			RemainingCards:       s.Progress.RemainingCards,
			FirstTryCorrectCards: s.Progress.FirstTryCorrectCards,
			TotalAttempts:        s.Progress.TotalAttempts,
		},
		CreatedAt:      s.CreatedAt,
		UpdatedAt:      s.UpdatedAt,
		LastActivityAt: s.LastActivityAt,
		CompletedAt:    s.CompletedAt,
		ExpiresAt:      s.ExpiresAt,
	}
}

func toLessonSessionDetailDTO(d LessonSessionDetail) (SRSLessonSessionDetailDTO, error) {
	intros := make([]SRSLessonEntryIntroDTO, 0, len(d.IntroEntries))
	for _, e := range d.IntroEntries {
		dto, err := toLessonEntryIntroDTO(e)
		if err != nil {
			return SRSLessonSessionDetailDTO{}, err
		}
		intros = append(intros, dto)
	}
	upcoming := make([]SRSLessonCardDTO, 0, len(d.UpcomingCards))
	for _, c := range d.UpcomingCards {
		dto, err := toLessonCardDTO(c)
		if err != nil {
			return SRSLessonSessionDetailDTO{}, err
		}
		upcoming = append(upcoming, dto)
	}
	var current *SRSLessonCardDTO
	if d.CurrentCard != nil {
		dto, err := toLessonCardDTO(*d.CurrentCard)
		if err != nil {
			return SRSLessonSessionDetailDTO{}, err
		}
		current = &dto
	}
	var grad *SRSLessonGraduationResultDTO
	if d.Graduation != nil {
		cards := make([]SRSGraduatedCardSummaryDTO, 0, len(d.Graduation.Cards))
		for _, gc := range d.Graduation.Cards {
			cards = append(cards, SRSGraduatedCardSummaryDTO{
				CardID:                gc.CardID,
				EntryID:               gc.EntryID,
				FacetKey:              gc.FacetKey,
				CardType:              string(gc.CardType),
				DueAt:                 gc.DueAt,
				SkippedAlreadyLearned: gc.SkippedAlreadyLearned,
			})
		}
		grad = &SRSLessonGraduationResultDTO{
			GraduatedCount: d.Graduation.GraduatedCount,
			SkippedCount:   d.Graduation.SkippedCount,
			FirstDueAt:     d.Graduation.FirstDueAt,
			Cards:          cards,
		}
	}
	return SRSLessonSessionDetailDTO{
		SRSLessonSessionSummaryDTO: toLessonSessionSummaryDTO(d.LessonSessionSummary),
		IntroEntries:               intros,
		CurrentCard:                NullableSRSLessonCardDTO{Card: current},
		UpcomingCards:              upcoming,
		Graduation:                 grad,
	}, nil
}

func toIntervalPreviewDTO(p fsrs.IntervalPreview) SRSIntervalPreviewDTO {
	return SRSIntervalPreviewDTO{
		Rating:          string(p.Rating),
		NextState:       string(p.NextState),
		DueAt:           p.DueAt,
		IntervalSeconds: p.IntervalSeconds,
	}
}

func toReviewCardDTO(c ReviewCard) (SRSReviewCardDTO, error) {
	base := SRSReviewCardBaseDTO{
		CardID:                   c.CardID,
		EntryID:                  c.EntryID,
		EntryKind:                string(c.EntryKind),
		FacetKey:                 c.FacetKey,
		FSRSState:                string(c.FSRSState),
		Stability:                c.Stability,
		Difficulty:               c.Difficulty,
		Reps:                     c.Reps,
		Lapses:                   c.Lapses,
		Step:                     c.Step,
		DueAt:                    c.DueAt,
		LastReviewAt:             c.LastReviewAt,
		BuriedUntil:              c.BuriedUntil,
		Version:                  c.Version,
		OriginCollectionID:       c.OriginCollectionID,
		OriginLocale:             c.OriginLocale,
		ResolvedFromCollectionID: c.ResolvedFromCollectionID,
		IntervalPreviews: SRSIntervalPreviewSetDTO{
			Again: toIntervalPreviewDTO(c.IntervalPreviews.Again),
			Hard:  toIntervalPreviewDTO(c.IntervalPreviews.Hard),
			Good:  toIntervalPreviewDTO(c.IntervalPreviews.Good),
			Easy:  toIntervalPreviewDTO(c.IntervalPreviews.Easy),
		},
	}
	switch c.CardType {
	case studycard.CardRadicalNaming:
		p, err := carddto.ToRadicalNamingPayloadDTO(c.Payload)
		if err != nil {
			return SRSReviewCardDTO{}, err
		}
		return SRSReviewCardDTO{
			CardType:      string(studycard.CardRadicalNaming),
			RadicalNaming: &SRSReviewRadicalNamingCardDTO{SRSReviewCardBaseDTO: base, CardType: string(studycard.CardRadicalNaming), Payload: p},
		}, nil
	case studycard.CardKanjiMeaning:
		p, err := carddto.ToKanjiMeaningPayloadDTO(c.Payload)
		if err != nil {
			return SRSReviewCardDTO{}, err
		}
		return SRSReviewCardDTO{
			CardType:     string(studycard.CardKanjiMeaning),
			KanjiMeaning: &SRSReviewKanjiMeaningCardDTO{SRSReviewCardBaseDTO: base, CardType: string(studycard.CardKanjiMeaning), Payload: p},
		}, nil
	case studycard.CardKanjiReading:
		p, err := carddto.ToKanjiReadingPayloadDTO(c.Payload)
		if err != nil {
			return SRSReviewCardDTO{}, err
		}
		return SRSReviewCardDTO{
			CardType:     string(studycard.CardKanjiReading),
			KanjiReading: &SRSReviewKanjiReadingCardDTO{SRSReviewCardBaseDTO: base, CardType: string(studycard.CardKanjiReading), Payload: p},
		}, nil
	case studycard.CardKanjiWriting:
		p, err := carddto.ToKanjiWritingPayloadDTO(c.Payload)
		if err != nil {
			return SRSReviewCardDTO{}, err
		}
		return SRSReviewCardDTO{
			CardType:     string(studycard.CardKanjiWriting),
			KanjiWriting: &SRSReviewKanjiWritingCardDTO{SRSReviewCardBaseDTO: base, CardType: string(studycard.CardKanjiWriting), Payload: p},
		}, nil
	case studycard.CardVocabMeaning:
		p, err := carddto.ToVocabMeaningPayloadDTO(c.Payload)
		if err != nil {
			return SRSReviewCardDTO{}, err
		}
		return SRSReviewCardDTO{
			CardType:     string(studycard.CardVocabMeaning),
			VocabMeaning: &SRSReviewVocabMeaningCardDTO{SRSReviewCardBaseDTO: base, CardType: string(studycard.CardVocabMeaning), Payload: p},
		}, nil
	case studycard.CardVocabReading:
		p, err := carddto.ToVocabReadingPayloadDTO(c.Payload)
		if err != nil {
			return SRSReviewCardDTO{}, err
		}
		return SRSReviewCardDTO{
			CardType:     string(studycard.CardVocabReading),
			VocabReading: &SRSReviewVocabReadingCardDTO{SRSReviewCardBaseDTO: base, CardType: string(studycard.CardVocabReading), Payload: p},
		}, nil
	default:
		return SRSReviewCardDTO{}, fmt.Errorf("%w: unsupported review card type %q", ErrIncompatiblePayload, c.CardType)
	}
}

func toReviewQueueDTO(r ReviewQueueResult) (SRSReviewQueueResponseDTO, error) {
	items := make([]SRSReviewCardDTO, 0, len(r.Items))
	for _, c := range r.Items {
		dto, err := toReviewCardDTO(c)
		if err != nil {
			return SRSReviewQueueResponseDTO{}, err
		}
		items = append(items, dto)
	}
	return SRSReviewQueueResponseDTO{
		Items:       items,
		Total:       r.Total,
		BuriedCount: r.BuriedCount,
		NextDueAt:   r.NextDueAt,
		AsOf:        r.AsOf,
	}, nil
}

func toGradeReviewDTO(r GradeReviewResult) GradeSRSReviewResponseDTO {
	return GradeSRSReviewResponseDTO{
		CardID:             r.CardID,
		ReviewLogID:        r.ReviewLogID,
		FSRSState:          string(r.FSRSState),
		Stability:          r.Stability,
		Difficulty:         r.Difficulty,
		ElapsedDays:        r.ElapsedDays,
		ScheduledDays:      r.ScheduledDays,
		Reps:               r.Reps,
		Lapses:             r.Lapses,
		Step:               r.Step,
		DueAt:              r.DueAt,
		LastReviewAt:       r.LastReviewAt,
		Version:            r.Version,
		BuriedSiblingCount: r.BuriedSiblingCount,
		NextDueAt:          r.NextDueAt,
		Replayed:           r.Replayed,
	}
}

func toCardSummaryDTO(c SRSCardSummary) SRSCardSummaryDTO {
	return SRSCardSummaryDTO{
		CardID:                c.CardID,
		EntryID:               c.EntryID,
		EntryKind:             string(c.EntryKind),
		Display:               c.Display,
		PrimaryMeaning:        c.PrimaryMeaning,
		CardType:              string(c.CardType),
		FacetKey:              c.FacetKey,
		Status:                string(c.Status),
		Graduated:             c.Graduated,
		FSRSState:             string(c.FSRSState),
		Stability:             c.Stability,
		Difficulty:            c.Difficulty,
		Reps:                  c.Reps,
		Lapses:                c.Lapses,
		Step:                  c.Step,
		DueAt:                 c.DueAt,
		LastReviewAt:          c.LastReviewAt,
		BuriedUntil:           c.BuriedUntil,
		CardGeneration:        c.CardGeneration,
		Version:               c.Version,
		OriginCollectionID:    c.OriginCollectionID,
		OriginCollectionTitle: c.OriginCollectionTitle,
		OriginLocale:          c.OriginLocale,
		CreatedAt:             c.CreatedAt,
		UpdatedAt:             c.UpdatedAt,
	}
}
