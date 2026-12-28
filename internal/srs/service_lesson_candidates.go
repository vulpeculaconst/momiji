package srs

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/internal/studycard"
)

type activeLessonDeck struct {
	rootID            int64
	rootPublicID      string
	enabledLocales    []string
	activeLocale      string
	dailyNewFacetsRem *int
	entries           []DeckEligibleEntry
	targetEntryIDSet  map[int64]struct{} // nil = all entries in root deck tree
}

type evaluatedLessonCandidates struct {
	recommendedBatch      []LessonCandidateEntry
	recommendedFacetCount int
	eligibleEntryCount    int
	eligibleFacetCount    int
	availableLessonFacets int
	lockedEntryCount      int
	lockedEntries         []LessonCandidateEntry
	missingIDByEntry      map[int64]map[string]int64 // candidate entryID -> missing publicID -> missing internalID
}

// GetLessonCandidates returns prerequisite-filtered, Layer-2-aware, whole-entry
// facet-budgeted lesson candidates for either a single accessible collection
// (or child collection, scoped to its root deck tree for prerequisites) or
// globally across all active accessible enrolled decks in priority order.
// Unauthorized private decks return authz.ErrNotFound.
func (s *Service) GetLessonCandidates(
	ctx context.Context,
	actor authz.Principal,
	input GetLessonCandidatesInput,
) (LessonCandidatesResult, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return LessonCandidatesResult{}, err
	}

	var issues []ValidationIssue
	if input.FacetBudget != nil && (*input.FacetBudget < MinLessonFacetBudget || *input.FacetBudget > MaxLessonFacetBudget) {
		issues = append(issues, ValidationIssue{
			Field:  "facetBudget",
			Code:   "srs.lesson.out_of_range",
			Params: map[string]any{"min": MinLessonFacetBudget, "max": MaxLessonFacetBudget},
		})
	}
	var localeOverride string
	if strings.TrimSpace(input.Locale) != "" {
		loc := strings.ToLower(strings.TrimSpace(input.Locale))
		if len(loc) < 2 || len(loc) > MaxLocaleOverrideLength || !entryoverlay.SupportedLocale(loc) {
			issues = append(issues, ValidationIssue{
				Field:  "locale",
				Code:   "srs.lesson.invalid_locale",
				Params: map[string]any{"value": input.Locale},
			})
		} else {
			localeOverride = loc
		}
	}
	if len(issues) > 0 {
		return LessonCandidatesResult{}, newValidationError(issues...)
	}

	now := s.now()
	var result LessonCandidatesResult
	err := s.db.ReadTx(ctx, func(q *sqlcgen.Queries) error {
		res, err := s.computeLessonCandidatesTx(ctx, q, actor, GetLessonCandidatesInput{
			CollectionID:  input.CollectionID,
			FacetBudget:   input.FacetBudget,
			IncludeLocked: input.IncludeLocked,
			Locale:        localeOverride,
		}, now, true)
		if err != nil {
			return err
		}
		result = res
		return nil
	})
	if err != nil {
		return LessonCandidatesResult{}, err
	}
	return result, nil
}

// computeLessonCandidatesTx executes lesson candidate selection inside an existing
// database transaction so GetLessonCandidates and Slice 6 session creation share
// identical prerequisite, Layer 2, daily-cap, and whole-entry budget semantics.
func (s *Service) computeLessonCandidatesTx(
	ctx context.Context,
	q *sqlcgen.Queries,
	actor authz.Principal,
	input GetLessonCandidatesInput,
	now time.Time,
	populateDisplay bool,
) (LessonCandidatesResult, error) {
	userID := actor.UserID.Int64()
	settings, err := s.loadUserSettings(ctx, q, userID)
	if err != nil {
		return LessonCandidatesResult{}, err
	}
	loc, err := ValidateTimezone(settings.Timezone)
	if err != nil {
		loc = time.UTC
	}
	rolloverStart := CurrentRolloverStart(now, settings.RolloverHour, loc)
	sinceUnix := rolloverStart.Unix()

	facetBudget := settings.DefaultLessonFacetBudget
	if input.FacetBudget != nil {
		facetBudget = *input.FacetBudget
	}

	var (
		decks      []activeLessonDeck
		dailyRem   *int
		allIDSet   = make(map[int64]struct{})
		gradCounts map[int64]int
	)

	if input.CollectionID != "" {
		colCtx, err := studycard.ResolveAccessibleCollection(ctx, q, actor, input.CollectionID)
		if err != nil {
			return LessonCandidatesResult{}, err
		}
		rootColCtx, targetEntryIDSet, err := resolveRootDeckContextAndTargetFilter(ctx, q, colCtx)
		if err != nil {
			return LessonCandidatesResult{}, err
		}

		var (
			overrideTypes   bool
			enrollmentTypes []studycard.CardType
			dailyLimit      *int
			enrLocale       string
		)
		enr, err := q.GetOwnSRSEnrollment(ctx, sqlcgen.GetOwnSRSEnrollmentParams{
			UserID:           userID,
			RootCollectionID: rootColCtx.TargetID,
		})
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return LessonCandidatesResult{}, fmt.Errorf("srs: get enrollment: %w", err)
		}
		if err == nil {
			overrideTypes = enr.OverrideCardTypes != 0
			dailyLimit = studycard.NullInt64ToPtr(enr.DailyNewFacetsLimit)
			enrLocale = enr.LocaleOverride.String
			if overrideTypes {
				rawTypes, err := q.ListOwnSRSEnrollmentCardTypes(ctx, sqlcgen.ListOwnSRSEnrollmentCardTypesParams{
					UserID:           userID,
					RootCollectionID: rootColCtx.TargetID,
				})
				if err != nil {
					return LessonCandidatesResult{}, fmt.Errorf("srs: list enrollment card types: %w", err)
				}
				for _, raw := range rawTypes {
					enrollmentTypes = append(enrollmentTypes, studycard.CardType(raw))
				}
			}
			if dailyLimit != nil {
				gradCounts, err = loadDailyGraduatedByOrigin(ctx, q, userID, sinceUnix)
				if err != nil {
					return LessonCandidatesResult{}, err
				}
				rem := max(0, *dailyLimit-gradCounts[rootColCtx.TargetID])
				dailyRem = &rem
			}
		}

		effectiveLocaleOverride := enrLocale
		if input.Locale != "" {
			effectiveLocaleOverride = input.Locale
		}
		activeLocale := entryoverlay.ResolveActiveDeckLocale(effectiveLocaleOverride, rootColCtx.EnabledLocales, rootColCtx.PrimaryLocale)
		effectiveCardTypes := resolveEffectiveCardTypes(settings, overrideTypes, enrollmentTypes)

		entries, err := loadDeckEligibleEntries(ctx, q, rootColCtx, activeLocale, effectiveCardTypes)
		if err != nil {
			return LessonCandidatesResult{}, err
		}
		for _, e := range entries {
			allIDSet[e.EntryID] = struct{}{}
		}
		decks = []activeLessonDeck{{
			rootID:            rootColCtx.TargetID,
			rootPublicID:      rootColCtx.TargetPublicID,
			enabledLocales:    rootColCtx.EnabledLocales,
			activeLocale:      activeLocale,
			dailyNewFacetsRem: dailyRem,
			entries:           entries,
			targetEntryIDSet:  targetEntryIDSet,
		}}
	} else {
		enrollments, err := q.ListOwnSRSEnrollments(ctx, userID)
		if err != nil {
			return LessonCandidatesResult{}, fmt.Errorf("srs: list enrollments: %w", err)
		}
		activeEnrollments := make([]sqlcgen.ListOwnSRSEnrollmentsRow, 0, len(enrollments))
		rootIDs := make([]int64, 0, len(enrollments))
		for _, enr := range enrollments {
			if EnrollmentStatus(enr.Status) != EnrollmentActive {
				continue
			}
			activeEnrollments = append(activeEnrollments, enr)
			rootIDs = append(rootIDs, enr.RootCollectionID)
		}
		if len(activeEnrollments) > 0 {
			cardTypesByRoot, err := loadEnrollmentCardTypesByRootIDs(ctx, q, userID, rootIDs)
			if err != nil {
				return LessonCandidatesResult{}, err
			}
			gradCounts, err = loadDailyGraduatedByOrigin(ctx, q, userID, sinceUnix)
			if err != nil {
				return LessonCandidatesResult{}, err
			}
			for _, enr := range activeEnrollments {
				accessible, meta, err := checkProjectedRootCollectionAccess(ctx, q, actor, projectedFromListEnrollment(enr))
				if err != nil {
					return LessonCandidatesResult{}, err
				}
				if !accessible {
					continue
				}
				colCtx := studycard.ResolvedCollectionContext{
					TargetID:       meta.ID,
					TargetPublicID: meta.PublicID,
					TargetTitle:    meta.Title,
					PrimaryLocale:  meta.PrimaryLocale,
					EnabledLocales: meta.EnabledLocales,
				}
				effectiveLocaleOverride := enr.LocaleOverride.String
				if input.Locale != "" {
					effectiveLocaleOverride = input.Locale
				}
				activeLocale := entryoverlay.ResolveActiveDeckLocale(effectiveLocaleOverride, meta.EnabledLocales, meta.PrimaryLocale)
				effectiveTypes := resolveEffectiveCardTypes(settings, enr.OverrideCardTypes != 0, cardTypesByRoot[enr.RootCollectionID])

				entries, err := loadDeckEligibleEntries(ctx, q, colCtx, activeLocale, effectiveTypes)
				if err != nil {
					return LessonCandidatesResult{}, err
				}
				for _, e := range entries {
					allIDSet[e.EntryID] = struct{}{}
				}

				var deckRem *int
				if limit := studycard.NullInt64ToPtr(enr.DailyNewFacetsLimit); limit != nil {
					rem := max(0, *limit-gradCounts[enr.RootCollectionID])
					deckRem = &rem
				}
				decks = append(decks, activeLessonDeck{
					rootID:            meta.ID,
					rootPublicID:      meta.PublicID,
					enabledLocales:    meta.EnabledLocales,
					activeLocale:      activeLocale,
					dailyNewFacetsRem: deckRem,
					entries:           entries,
				})
			}
			dailyRem = sumDailyRemainingIfAllCapped(decks)
		}
	}

	allEntryIDs := make([]int64, 0, len(allIDSet))
	for eid := range allIDSet {
		allEntryIDs = append(allEntryIDs, eid)
	}
	cardsByKey, _, err := loadSRSCardsByEntryIDs(ctx, q, userID, allEntryIDs)
	if err != nil {
		return LessonCandidatesResult{}, err
	}

	eval, err := evaluateMultiDeckLessonCandidates(
		ctx,
		q,
		userID,
		decks,
		settings.PrereqThresholdDays,
		facetBudget,
		input.IncludeLocked,
		cardsByKey,
		allIDSet,
	)
	if err != nil {
		return LessonCandidatesResult{}, err
	}

	if populateDisplay {
		if err := populateCandidateDisplayMetadata(ctx, q, &eval); err != nil {
			return LessonCandidatesResult{}, err
		}
	}

	return LessonCandidatesResult{
		RecommendedBatch:        eval.recommendedBatch,
		RecommendedFacetCount:   eval.recommendedFacetCount,
		EligibleEntryCount:      eval.eligibleEntryCount,
		EligibleFacetCount:      eval.eligibleFacetCount,
		LockedEntryCount:        eval.lockedEntryCount,
		LockedEntries:           eval.lockedEntries,
		FacetBudget:             facetBudget,
		DailyNewFacetsRemaining: dailyRem,
		AsOf:                    now,
	}, nil
}

// evaluateMultiDeckLessonCandidates runs prerequisite and Layer 2 evaluation across
// active decks in priority order, deduplicates entries keeping the highest-priority
// encounter, enforces per-deck daily new-facet caps, and applies whole-entry facet budgeting.
func evaluateMultiDeckLessonCandidates(
	ctx context.Context,
	q *sqlcgen.Queries,
	userID int64,
	decks []activeLessonDeck,
	thresholdDays float64,
	facetBudget int,
	includeLocked bool,
	cardsByKey map[entryFacetKey]sqlcgen.ListOwnSRSCardsByEntryIDsRow,
	queriedCardEntryIDs map[int64]struct{},
) (evaluatedLessonCandidates, error) {
	out := evaluatedLessonCandidates{
		recommendedBatch: make([]LessonCandidateEntry, 0),
		missingIDByEntry: make(map[int64]map[string]int64),
	}
	if len(decks) == 0 {
		return out, nil
	}

	allRadicalIDs := make([]int64, 0)
	for _, d := range decks {
		for _, e := range d.entries {
			if e.EntryKind == entryoverlay.EntryKindRadical {
				allRadicalIDs = append(allRadicalIDs, e.EntryID)
			}
		}
	}
	sharedLayer2, err := loadLayer2PrereqContext(ctx, q, userID, allRadicalIDs, queriedCardEntryIDs)
	if err != nil {
		return evaluatedLessonCandidates{}, err
	}

	seenEntry := make(map[int64]struct{})
	availableByDeck := make([]int, len(decks))
	addedToBatchByDeck := make([]int, len(decks))
	deckBatchFull := make([]bool, len(decks))
	batchFull := facetBudget <= 0

	for deckIdx, d := range decks {
		if len(d.entries) == 0 {
			continue
		}
		ev, err := evaluateDeckPrerequisites(
			ctx,
			q,
			userID,
			d.entries,
			d.enabledLocales,
			thresholdDays,
			cardsByKey,
			queriedCardEntryIDs,
			sharedLayer2,
		)
		if err != nil {
			return evaluatedLessonCandidates{}, err
		}

		entryInternalByPublic := make(map[string]int64, len(ev.orderedEntries))
		for _, e := range ev.orderedEntries {
			entryInternalByPublic[e.EntryPublicID] = e.EntryID
		}

		for _, entry := range ev.orderedEntries {
			if d.targetEntryIDSet != nil {
				if _, inTarget := d.targetEntryIDSet[entry.EntryID]; !inTarget {
					continue
				}
			}
			if _, dup := seenEntry[entry.EntryID]; dup {
				continue
			}

			unlearnedFacets := collectUnlearnedActiveFacets(entry, cardsByKey)
			if len(unlearnedFacets) == 0 {
				continue
			}

			covered := entry.EntryKind == entryoverlay.EntryKindRadical && ev.coveredByIdenticalKanji[entry.EntryID]
			if covered {
				// Auto-satisfied identical-glyph radicals are skipped from auto-recommended lessons.
				// Mark seen only after this check so a non-divergent radical in one deck does not
				// suppress a divergent identical-glyph radical in a lower-priority deck.
				continue
			}
			seenEntry[entry.EntryID] = struct{}{}

			missing := ev.missingByEntry[entry.EntryID]
			cand := LessonCandidateEntry{
				EntryID:                    entry.EntryPublicID,
				EntryInternalID:            entry.EntryID,
				EntryKind:                  entry.EntryKind,
				PrimaryMeaning:             entry.PrimaryMeaning,
				OriginCollectionID:         d.rootPublicID,
				OriginCollectionInternalID: d.rootID,
				OriginLocale:               d.activeLocale,
				Facets:                     unlearnedFacets,
				Locked:                     len(missing) > 0,
				MissingPrerequisites:       missing,
				CoveredByIdenticalKanji:    covered,
			}

			if len(missing) > 0 {
				out.lockedEntryCount++
				if includeLocked {
					idMap := make(map[string]int64, len(missing))
					for _, mp := range missing {
						if iid, ok := entryInternalByPublic[mp.EntryID]; ok {
							idMap[mp.EntryID] = iid
						}
					}
					out.missingIDByEntry[entry.EntryID] = idMap
					out.lockedEntries = append(out.lockedEntries, cand)
				}
				continue
			}

			facetCount := len(unlearnedFacets)
			out.eligibleEntryCount++
			out.eligibleFacetCount += facetCount

			if d.dailyNewFacetsRem != nil {
				if *d.dailyNewFacetsRem <= 0 {
					continue
				}
				if availableByDeck[deckIdx] < *d.dailyNewFacetsRem {
					remaining := *d.dailyNewFacetsRem - availableByDeck[deckIdx]
					addAvail := min(facetCount, remaining)
					availableByDeck[deckIdx] += addAvail
					out.availableLessonFacets += addAvail
				}
			} else {
				availableByDeck[deckIdx] += facetCount
				out.availableLessonFacets += facetCount
			}

			if batchFull || deckBatchFull[deckIdx] {
				continue
			}
			// Respect per-deck daily_new_facets_limit; allow the first whole entry when
			// remaining > 0 so a tiny daily cap never deadlocks multi-facet kanji decks.
			if d.dailyNewFacetsRem != nil {
				if addedToBatchByDeck[deckIdx] > 0 && addedToBatchByDeck[deckIdx]+facetCount > *d.dailyNewFacetsRem {
					deckBatchFull[deckIdx] = true
					continue
				}
				if addedToBatchByDeck[deckIdx] >= *d.dailyNewFacetsRem {
					deckBatchFull[deckIdx] = true
					continue
				}
			}
			// Whole-entry facet budgeting: stop adding further entries once the next entry
			// would exceed facetBudget (never leapfrogging), except always include the very
			// first eligible entry even if it exceeds a tiny custom budget.
			if len(out.recommendedBatch) > 0 && out.recommendedFacetCount+facetCount > facetBudget {
				batchFull = true
				continue
			}
			out.recommendedBatch = append(out.recommendedBatch, cand)
			out.recommendedFacetCount += facetCount
			addedToBatchByDeck[deckIdx] += facetCount
		}
	}

	return out, nil
}

func collectUnlearnedActiveFacets(
	entry DeckEligibleEntry,
	cardsByKey map[entryFacetKey]sqlcgen.ListOwnSRSCardsByEntryIDsRow,
) []LessonCandidateFacet {
	var out []LessonCandidateFacet
	for _, f := range entry.Facets {
		card, exists := cardsByKey[entryFacetKey{entryID: entry.EntryID, facetKey: f.FacetKey}]
		if exists && (CardStatus(card.Status) != CardActive || card.GraduatedAt.Valid) {
			continue
		}
		out = append(out, LessonCandidateFacet{
			CardType: f.CardType,
			FacetKey: f.FacetKey,
			Status:   CardActive,
		})
	}
	return out
}

func sumDailyRemainingIfAllCapped(decks []activeLessonDeck) *int {
	if len(decks) == 0 {
		return nil
	}
	total := 0
	for _, d := range decks {
		if d.dailyNewFacetsRem == nil {
			return nil
		}
		total += *d.dailyNewFacetsRem
	}
	return &total
}

func resolveRootDeckContextAndTargetFilter(
	ctx context.Context,
	q *sqlcgen.Queries,
	colCtx studycard.ResolvedCollectionContext,
) (studycard.ResolvedCollectionContext, map[int64]struct{}, error) {
	targetRow, err := q.GetCollectionByID(ctx, colCtx.TargetID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return studycard.ResolvedCollectionContext{}, nil, authz.ErrNotFound
		}
		return studycard.ResolvedCollectionContext{}, nil, fmt.Errorf("srs: get collection: %w", err)
	}
	if !targetRow.ParentCollectionID.Valid {
		return colCtx, nil, nil
	}

	ancestors, err := q.ListCollectionAncestors(ctx, colCtx.TargetID)
	if err != nil {
		return studycard.ResolvedCollectionContext{}, nil, fmt.Errorf("srs: list collection ancestors: %w", err)
	}
	if len(ancestors) == 0 {
		return studycard.ResolvedCollectionContext{}, nil, authz.ErrNotFound
	}
	rootAnc := ancestors[len(ancestors)-1]
	rootRow, err := q.GetCollectionByID(ctx, rootAnc.ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return studycard.ResolvedCollectionContext{}, nil, authz.ErrNotFound
		}
		return studycard.ResolvedCollectionContext{}, nil, fmt.Errorf("srs: get root collection: %w", err)
	}
	rootColCtx := studycard.ResolvedCollectionContext{
		TargetID:       rootRow.ID,
		TargetPublicID: rootRow.PublicID,
		TargetTitle:    rootRow.Title,
		PrimaryLocale:  colCtx.PrimaryLocale,
		EnabledLocales: colCtx.EnabledLocales,
	}

	targetEntrySet, err := collectSubtreeEntryIDSet(ctx, q, colCtx.TargetID)
	if err != nil {
		return studycard.ResolvedCollectionContext{}, nil, err
	}
	return rootColCtx, targetEntrySet, nil
}

func populateCandidateDisplayMetadata(
	ctx context.Context,
	q *sqlcgen.Queries,
	eval *evaluatedLessonCandidates,
) error {
	idSet := make(map[int64]struct{}, len(eval.recommendedBatch)+len(eval.lockedEntries))
	for _, c := range eval.recommendedBatch {
		idSet[c.EntryInternalID] = struct{}{}
	}
	for _, c := range eval.lockedEntries {
		idSet[c.EntryInternalID] = struct{}{}
		for _, mid := range eval.missingIDByEntry[c.EntryInternalID] {
			idSet[mid] = struct{}{}
		}
	}
	if len(idSet) == 0 {
		return nil
	}

	ids := make([]int64, 0, len(idSet))
	for id := range idSet {
		ids = append(ids, id)
	}
	summaries := make(map[int64]sqlcgen.ListLexiconEntrySummariesByIDsRow, len(ids))
	for chunk := range slices.Chunk(ids, sqlBatchChunkSize) {
		rows, err := q.ListLexiconEntrySummariesByIDs(ctx, chunk)
		if err != nil {
			return fmt.Errorf("srs: list lexicon entry summaries: %w", err)
		}
		for _, row := range rows {
			summaries[row.ID] = row
		}
	}

	apply := func(c *LessonCandidateEntry) {
		if row, ok := summaries[c.EntryInternalID]; ok {
			c.Display = summaryDisplayForm(row)
			if c.PrimaryMeaning == "" {
				c.PrimaryMeaning = summaryPrimaryMeaning(row, c.OriginLocale)
			}
		}
		idMap := eval.missingIDByEntry[c.EntryInternalID]
		for i := range c.MissingPrerequisites {
			mp := &c.MissingPrerequisites[i]
			if mid, ok := idMap[mp.EntryID]; ok {
				if row, ok := summaries[mid]; ok {
					mp.Display = summaryDisplayForm(row)
				}
			}
		}
	}
	for i := range eval.recommendedBatch {
		apply(&eval.recommendedBatch[i])
	}
	for i := range eval.lockedEntries {
		apply(&eval.lockedEntries[i])
	}
	return nil
}

func summaryDisplayForm(row sqlcgen.ListLexiconEntrySummariesByIDsRow) string {
	switch entryoverlay.EntryKind(row.Kind) {
	case entryoverlay.EntryKindRadical:
		if row.RadicalCharacter.Valid && row.RadicalCharacter.String != "" {
			return row.RadicalCharacter.String
		}
		return row.RadicalSlug.String
	case entryoverlay.EntryKindKanji:
		return row.KanjiCharacter.String
	case entryoverlay.EntryKindVocab:
		return row.VocabDisplayForm.String
	default:
		return ""
	}
}

func summaryPrimaryMeaning(row sqlcgen.ListLexiconEntrySummariesByIDsRow, locale string) string {
	switch entryoverlay.EntryKind(row.Kind) {
	case entryoverlay.EntryKindRadical:
		if locale == "de" && row.RadicalNameDe.Valid && row.RadicalNameDe.String != "" {
			return row.RadicalNameDe.String
		}
		if row.RadicalNameEn.Valid && row.RadicalNameEn.String != "" {
			return row.RadicalNameEn.String
		}
		return row.RadicalNameDe.String
	case entryoverlay.EntryKindKanji:
		if locale == "de" && row.KanjiPrimaryMeaningDe != "" {
			return row.KanjiPrimaryMeaningDe
		}
		if row.KanjiPrimaryMeaningEn != "" {
			return row.KanjiPrimaryMeaningEn
		}
		return row.KanjiPrimaryMeaningDe
	case entryoverlay.EntryKindVocab:
		if locale == "de" && row.VocabPrimaryGlossDe != "" {
			return row.VocabPrimaryGlossDe
		}
		if row.VocabPrimaryGlossEn != "" {
			return row.VocabPrimaryGlossEn
		}
		return row.VocabPrimaryGlossDe
	default:
		return ""
	}
}
