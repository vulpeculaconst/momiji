package srs

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/internal/fsrs"
	"github.com/vulpeculaconst/momiji/internal/studycard"
)

type entryFacetKey struct {
	entryID  int64
	facetKey string
}

// GetDeckSummary returns accurate entry-level and facet-level SRS coverage for
// an accessible collection tree. Unauthorized private decks return authz.ErrNotFound.
func (s *Service) GetDeckSummary(ctx context.Context, actor authz.Principal, collectionPublicID string) (DeckCoverageSummary, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return DeckCoverageSummary{}, err
	}
	userID := actor.UserID.Int64()
	now := s.now()
	var summary DeckCoverageSummary

	err := s.db.ReadTx(ctx, func(q *sqlcgen.Queries) error {
		colCtx, err := studycard.ResolveAccessibleCollection(ctx, q, actor, collectionPublicID)
		if err != nil {
			return err
		}
		colRow, err := q.GetCollectionByID(ctx, colCtx.TargetID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return authz.ErrNotFound
			}
			return fmt.Errorf("srs: get collection: %w", err)
		}

		settings, err := s.loadUserSettings(ctx, q, userID)
		if err != nil {
			return err
		}
		loc, err := ValidateTimezone(settings.Timezone)
		if err != nil {
			loc = time.UTC
		}
		rolloverStart := CurrentRolloverStart(now, settings.RolloverHour, loc)

		var (
			enrolled         bool
			enrollmentStatus *EnrollmentStatus
			overrideTypes    bool
			enrollmentTypes  []studycard.CardType
			dailyLimit       *int
			localeOverride   string
		)
		if !colRow.ParentCollectionID.Valid {
			enr, err := q.GetOwnSRSEnrollment(ctx, sqlcgen.GetOwnSRSEnrollmentParams{
				UserID:           userID,
				RootCollectionID: colRow.ID,
			})
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("srs: get enrollment: %w", err)
			}
			if err == nil {
				enrolled = true
				st := EnrollmentStatus(enr.Status)
				enrollmentStatus = &st
				overrideTypes = enr.OverrideCardTypes != 0
				dailyLimit = studycard.NullInt64ToPtr(enr.DailyNewFacetsLimit)
				localeOverride = enr.LocaleOverride.String
				if overrideTypes {
					rawTypes, err := q.ListOwnSRSEnrollmentCardTypes(ctx, sqlcgen.ListOwnSRSEnrollmentCardTypesParams{
						UserID:           userID,
						RootCollectionID: colRow.ID,
					})
					if err != nil {
						return fmt.Errorf("srs: list enrollment card types: %w", err)
					}
					for _, raw := range rawTypes {
						enrollmentTypes = append(enrollmentTypes, studycard.CardType(raw))
					}
				}
			}
		}

		effectiveCardTypes := resolveEffectiveCardTypes(settings, overrideTypes, enrollmentTypes)
		activeLocale := entryoverlay.ResolveActiveDeckLocale(localeOverride, colCtx.EnabledLocales, colCtx.PrimaryLocale)

		entries, err := loadDeckEligibleEntries(ctx, q, colCtx, activeLocale, effectiveCardTypes)
		if err != nil {
			return err
		}

		entryIDs := make([]int64, len(entries))
		for i, e := range entries {
			entryIDs[i] = e.EntryID
		}
		cardsByKey, activeGradCounts, err := loadSRSCardsByEntryIDs(ctx, q, userID, entryIDs)
		if err != nil {
			return err
		}

		otherEntrySet, err := collectOtherActiveAccessibleEntryIDSet(ctx, q, actor, colCtx.TargetID)
		if err != nil {
			return err
		}
		uniqueActiveCardCount := countUniqueActiveCards(entries, activeGradCounts, otherEntrySet)

		var dailyUsed int
		if enrolled {
			gradCounts, err := loadDailyGraduatedByOrigin(ctx, q, userID, rolloverStart.Unix())
			if err != nil {
				return err
			}
			dailyUsed = gradCounts[colRow.ID]
		}

		summary = computeDeckCoverageSummary(
			colCtx,
			activeLocale,
			enrolled,
			enrollmentStatus,
			entries,
			cardsByKey,
			uniqueActiveCardCount,
			dailyLimit,
			dailyUsed,
			now.Unix(),
		)
		return nil
	})
	if err != nil {
		return DeckCoverageSummary{}, err
	}
	return summary, nil
}

// GetSummary returns global SRS dashboard counts plus per-deck coverage summaries
// for all accessible enrolled decks. Inaccessible/revoked enrollments are skipped
// gracefully so a revoked shared deck never breaks the learner dashboard.
func (s *Service) GetSummary(ctx context.Context, actor authz.Principal) (GlobalSummary, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return GlobalSummary{}, err
	}
	userID := actor.UserID.Int64()
	now := s.now()
	nowUnix := now.Unix()
	var out GlobalSummary

	err := s.db.ReadTx(ctx, func(q *sqlcgen.Queries) error {
		settings, err := s.loadUserSettings(ctx, q, userID)
		if err != nil {
			return err
		}
		loc, err := ValidateTimezone(settings.Timezone)
		if err != nil {
			loc = time.UTC
		}
		rolloverStart := CurrentRolloverStart(now, settings.RolloverHour, loc)
		sinceUnix := rolloverStart.Unix()

		totals, err := q.CountOwnSRSCardStatusTotals(ctx, userID)
		if err != nil {
			return fmt.Errorf("srs: count card status totals: %w", err)
		}

		dueTotal, err := q.CountOwnDueSRSCards(ctx, sqlcgen.CountOwnDueSRSCardsParams{
			UserID: userID,
			Now:    nowUnix,
		})
		if err != nil {
			return fmt.Errorf("srs: count due cards: %w", err)
		}
		buriedDue, err := q.CountOwnBuriedDueSRSCards(ctx, sqlcgen.CountOwnBuriedDueSRSCardsParams{
			UserID: userID,
			Now:    nowUnix,
		})
		if err != nil {
			return fmt.Errorf("srs: count buried due cards: %w", err)
		}

		var dueLearning, dueRelearning, dueReview int
		if dueTotal > 0 {
			dueRows, err := q.ListOwnDueSRSCards(ctx, sqlcgen.ListOwnDueSRSCardsParams{
				UserID: userID,
				Now:    nowUnix,
				Limit:  math.MaxInt32,
			})
			if err != nil {
				return fmt.Errorf("srs: list due cards for breakdown: %w", err)
			}
			for _, row := range dueRows {
				switch fsrs.State(row.FsrsState) {
				case fsrs.StateLearning:
					dueLearning++
				case fsrs.StateRelearning:
					dueRelearning++
				case fsrs.StateReview:
					dueReview++
				}
			}
		}

		nextDueNull, err := q.GetOwnNextDueSRSCardAt(ctx, sqlcgen.GetOwnNextDueSRSCardAtParams{
			UserID: userID,
			Now:    nowUnix,
		})
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("srs: get next due card at: %w", err)
		}
		var nextDueAt *time.Time
		if nextDueNull.Valid {
			t := time.Unix(nextDueNull.Int64, 0).UTC()
			nextDueAt = &t
		}

		reviewsToday, err := q.CountOwnReviewsSince(ctx, sqlcgen.CountOwnReviewsSinceParams{
			UserID: userID,
			Since:  sinceUnix,
		})
		if err != nil {
			return fmt.Errorf("srs: count reviews since rollover: %w", err)
		}
		lessonsToday, err := q.CountOwnGraduatedFacetsSince(ctx, sqlcgen.CountOwnGraduatedFacetsSinceParams{
			UserID: userID,
			Since:  sinceUnix,
		})
		if err != nil {
			return fmt.Errorf("srs: count graduated facets since rollover: %w", err)
		}
		activeLessonCount, err := q.CountOwnSRSLessonSessions(ctx, sqlcgen.CountOwnSRSLessonSessionsParams{
			UserID: userID,
			Now:    nowUnix,
			Status: string(LessonSessionActive),
		})
		if err != nil {
			return fmt.Errorf("srs: count active lesson sessions: %w", err)
		}

		enrollments, err := q.ListOwnSRSEnrollments(ctx, userID)
		if err != nil {
			return fmt.Errorf("srs: list enrollments: %w", err)
		}

		deckSummaries := make([]DeckCoverageSummary, 0, len(enrollments))
		availableLessonFacets := make(map[entryFacetKey]struct{})

		if len(enrollments) > 0 {
			rootIDs := make([]int64, len(enrollments))
			for i, e := range enrollments {
				rootIDs[i] = e.RootCollectionID
			}
			cardTypesByRoot, err := loadEnrollmentCardTypesByRootIDs(ctx, q, userID, rootIDs)
			if err != nil {
				return err
			}
			gradCounts, err := loadDailyGraduatedByOrigin(ctx, q, userID, sinceUnix)
			if err != nil {
				return err
			}

			type resolvedDeck struct {
				rootID     int64
				status     EnrollmentStatus
				colCtx     studycard.ResolvedCollectionContext
				locale     string
				dailyLimit *int
				dailyUsed  int
				entries    []DeckEligibleEntry
				entrySet   map[int64]struct{}
			}
			accessibleDecks := make([]resolvedDeck, 0, len(enrollments))
			allEntryIDSet := make(map[int64]struct{})

			for _, enr := range enrollments {
				accessible, meta, err := checkRootCollectionAccess(ctx, q, actor, enr.RootCollectionID)
				if err != nil {
					return err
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
				override := enr.OverrideCardTypes != 0
				effectiveTypes := resolveEffectiveCardTypes(settings, override, cardTypesByRoot[enr.RootCollectionID])
				activeLocale := entryoverlay.ResolveActiveDeckLocale(enr.LocaleOverride.String, meta.EnabledLocales, meta.PrimaryLocale)

				entries, err := loadDeckEligibleEntries(ctx, q, colCtx, activeLocale, effectiveTypes)
				if err != nil {
					return err
				}
				entrySet := make(map[int64]struct{}, len(entries))
				for _, e := range entries {
					entrySet[e.EntryID] = struct{}{}
					allEntryIDSet[e.EntryID] = struct{}{}
				}
				accessibleDecks = append(accessibleDecks, resolvedDeck{
					rootID:     enr.RootCollectionID,
					status:     EnrollmentStatus(enr.Status),
					colCtx:     colCtx,
					locale:     activeLocale,
					dailyLimit: studycard.NullInt64ToPtr(enr.DailyNewFacetsLimit),
					dailyUsed:  gradCounts[enr.RootCollectionID],
					entries:    entries,
					entrySet:   entrySet,
				})
			}

			allEntryIDs := make([]int64, 0, len(allEntryIDSet))
			for eid := range allEntryIDSet {
				allEntryIDs = append(allEntryIDs, eid)
			}
			cardsByKey, activeGradCounts, err := loadSRSCardsByEntryIDs(ctx, q, userID, allEntryIDs)
			if err != nil {
				return err
			}

			// Count how many active accessible enrolled decks contain each entry so
			// uniqueActiveCardCount is computed in O(N) without re-querying subtrees.
			activeDeckCountByEntry := make(map[int64]int, len(allEntryIDs))
			for _, d := range accessibleDecks {
				if d.status != EnrollmentActive {
					continue
				}
				for eid := range d.entrySet {
					activeDeckCountByEntry[eid]++
				}
			}

			for _, d := range accessibleDecks {
				uniqueActiveCards := 0
				for _, entry := range d.entries {
					cnt := activeDeckCountByEntry[entry.EntryID]
					isUnique := cnt == 0 || (d.status == EnrollmentActive && cnt == 1)
					if isUnique {
						uniqueActiveCards += activeGradCounts[entry.EntryID]
					}
				}
				st := d.status
				ds := computeDeckCoverageSummary(
					d.colCtx,
					d.locale,
					true,
					&st,
					d.entries,
					cardsByKey,
					uniqueActiveCards,
					d.dailyLimit,
					d.dailyUsed,
					nowUnix,
				)
				deckSummaries = append(deckSummaries, ds)

				// Preliminary unlearned facet count honoring daily new-facet caps;
				// Slice 5 refines this with full prerequisite eligibility.
				if d.status == EnrollmentActive {
					budget := math.MaxInt
					if ds.DailyNewFacetsRemaining != nil {
						budget = *ds.DailyNewFacetsRemaining
					}
					added := 0
					for _, entry := range d.entries {
						if added >= budget {
							break
						}
						for _, f := range entry.Facets {
							if added >= budget {
								break
							}
							k := entryFacetKey{entryID: entry.EntryID, facetKey: f.FacetKey}
							card, exists := cardsByKey[k]
							if exists && (CardStatus(card.Status) != CardActive || card.GraduatedAt.Valid) {
								continue
							}
							if _, seen := availableLessonFacets[k]; seen {
								continue
							}
							availableLessonFacets[k] = struct{}{}
							added++
						}
					}
				}
			}
		}

		out = GlobalSummary{
			AvailableLessonsCount:    len(availableLessonFacets),
			DueReviewsCount:          int(dueTotal),
			BuriedDueCount:           int(buriedDue),
			DueLearningCount:         dueLearning,
			DueRelearningCount:       dueRelearning,
			DueReviewCount:           dueReview,
			TotalLearnedCards:        int(totals.LearningCount + totals.ReviewCount + totals.RelearningCount),
			KnownCards:               int(totals.KnownCount),
			SuspendedCards:           int(totals.SuspendedCount),
			ReviewsTodayCount:        int(reviewsToday),
			LessonsTodayCount:        int(lessonsToday),
			NextReviewDueAt:          nextDueAt,
			ActiveLessonSessionCount: int(activeLessonCount),
			EnrolledDecks:            deckSummaries,
			AsOf:                     now,
		}
		return nil
	})
	if err != nil {
		return GlobalSummary{}, err
	}
	return out, nil
}

func loadSRSCardsByEntryIDs(
	ctx context.Context,
	q *sqlcgen.Queries,
	userID int64,
	entryIDs []int64,
) (map[entryFacetKey]sqlcgen.ListOwnSRSCardsByEntryIDsRow, map[int64]int, error) {
	byKey := make(map[entryFacetKey]sqlcgen.ListOwnSRSCardsByEntryIDsRow, len(entryIDs))
	activeGradCounts := make(map[int64]int, len(entryIDs))
	if len(entryIDs) == 0 {
		return byKey, activeGradCounts, nil
	}
	for chunk := range slices.Chunk(entryIDs, sqlBatchChunkSize) {
		rows, err := q.ListOwnSRSCardsByEntryIDs(ctx, sqlcgen.ListOwnSRSCardsByEntryIDsParams{
			UserID:   userID,
			EntryIds: chunk,
		})
		if err != nil {
			return nil, nil, fmt.Errorf("srs: list cards by entry ids: %w", err)
		}
		for _, row := range rows {
			byKey[entryFacetKey{entryID: row.EntryID, facetKey: row.FacetKey}] = row
			if CardStatus(row.Status) == CardActive && row.GraduatedAt.Valid {
				activeGradCounts[row.EntryID]++
			}
		}
	}
	return byKey, activeGradCounts, nil
}

func loadDailyGraduatedByOrigin(
	ctx context.Context,
	q *sqlcgen.Queries,
	userID int64,
	sinceUnix int64,
) (map[int64]int, error) {
	rows, err := q.CountOwnGraduatedFacetsSinceByOrigin(ctx, sqlcgen.CountOwnGraduatedFacetsSinceByOriginParams{
		UserID: userID,
		Since:  sinceUnix,
	})
	if err != nil {
		return nil, fmt.Errorf("srs: count graduated facets by origin: %w", err)
	}
	out := make(map[int64]int, len(rows))
	for _, row := range rows {
		if row.OriginCollectionID.Valid {
			out[row.OriginCollectionID.Int64] = int(row.Count)
		}
	}
	return out, nil
}

func countUniqueActiveCards(
	entries []DeckEligibleEntry,
	activeGradCounts map[int64]int,
	otherEntrySet map[int64]struct{},
) int {
	count := 0
	for _, entry := range entries {
		if _, shared := otherEntrySet[entry.EntryID]; shared {
			continue
		}
		count += activeGradCounts[entry.EntryID]
	}
	return count
}

func computeDeckCoverageSummary(
	colCtx studycard.ResolvedCollectionContext,
	activeLocale string,
	enrolled bool,
	enrollmentStatus *EnrollmentStatus,
	entries []DeckEligibleEntry,
	cardsByKey map[entryFacetKey]sqlcgen.ListOwnSRSCardsByEntryIDsRow,
	uniqueActiveCardCount int,
	dailyLimit *int,
	dailyUsed int,
	nowUnix int64,
) DeckCoverageSummary {
	summary := DeckCoverageSummary{
		CollectionID:          colCtx.TargetPublicID,
		CollectionTitle:       colCtx.TargetTitle,
		ActiveLocale:          activeLocale,
		Enrolled:              enrolled,
		EnrollmentStatus:      enrollmentStatus,
		UniqueActiveCardCount: uniqueActiveCardCount,
		DailyNewFacetsLimit:   dailyLimit,
		DailyNewFacetsUsed:    dailyUsed,
	}
	if dailyLimit != nil {
		rem := max(0, *dailyLimit-dailyUsed)
		summary.DailyNewFacetsRemaining = &rem
	}

	for _, entry := range entries {
		if len(entry.Facets) == 0 {
			continue
		}
		summary.TotalEntries++

		var newCount, activeGradCount, knownCount, suspendedCount int
		for _, f := range entry.Facets {
			summary.TotalActiveFacets++
			card, exists := cardsByKey[entryFacetKey{entryID: entry.EntryID, facetKey: f.FacetKey}]
			if !exists {
				summary.NewFacets++
				newCount++
				continue
			}
			switch CardStatus(card.Status) {
			case CardSuspended:
				summary.SuspendedFacets++
				suspendedCount++
			case CardKnown:
				summary.KnownFacets++
				knownCount++
			case CardActive:
				if !card.GraduatedAt.Valid {
					summary.NewFacets++
					newCount++
					continue
				}
				activeGradCount++
				switch fsrs.State(card.FsrsState) {
				case fsrs.StateLearning:
					summary.LearningFacets++
				case fsrs.StateReview:
					summary.ReviewFacets++
				case fsrs.StateRelearning:
					summary.RelearningFacets++
				}
				isDue := card.DueAt.Valid && card.DueAt.Int64 <= nowUnix
				isUnburied := !card.BuriedUntil.Valid || card.BuriedUntil.Int64 <= nowUnix
				if isDue && isUnburied {
					summary.DueReviewFacets++
				}
			}
		}

		total := len(entry.Facets)
		switch {
		case suspendedCount == total:
			summary.SuspendedEntries++
		case knownCount > 0 && knownCount+suspendedCount == total:
			summary.KnownEntries++
		case newCount == total:
			summary.NewEntries++
		case activeGradCount > 0 && activeGradCount+knownCount+suspendedCount == total:
			summary.LearnedEntries++
		default:
			summary.InProgressEntries++
		}
	}
	return summary
}
