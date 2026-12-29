package srs

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/internal/studycard"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
)

// TriageLessons marks requested entries or specific facets as known or suspended.
// By default (IncludeGraduated == false), graduated cards are preserved untouched
// and reported via SkippedGraduatedCount.
func (s *Service) TriageLessons(
	ctx context.Context,
	actor authz.Principal,
	input TriageLessonsInput,
) (TriageResult, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return TriageResult{}, err
	}

	var issues []ValidationIssue
	if !input.Action.Valid() {
		issues = append(issues, ValidationIssue{
			Field:  "action",
			Code:   "srs.triage.invalid_action",
			Params: map[string]any{"value": string(input.Action)},
		})
	}
	if len(input.Items) == 0 {
		issues = append(issues, ValidationIssue{
			Field: "items",
			Code:  "srs.triage.empty",
		})
	} else if len(input.Items) > MaxTriageItems {
		issues = append(issues, ValidationIssue{
			Field:  "items",
			Code:   "srs.triage.too_many",
			Params: map[string]any{"max": MaxTriageItems},
		})
	}

	cleanItems := make([]TriageItemInput, 0, len(input.Items))
	entryPubIDs := make([]string, 0, len(input.Items))
	seenPub := make(map[string]struct{}, len(input.Items))
	for i, item := range input.Items {
		entryID := strings.TrimSpace(item.EntryID)
		if !publicid.IsValid(entryID) {
			issues = append(issues, ValidationIssue{
				Field:  fmt.Sprintf("items[%d].entryId", i),
				Code:   "srs.triage.invalid_entry_id",
				Params: map[string]any{"value": item.EntryID},
			})
			continue
		}
		facetKeys := make([]string, 0, len(item.FacetKeys))
		for j, fk := range item.FacetKeys {
			trimmed := strings.TrimSpace(fk)
			if trimmed == "" {
				issues = append(issues, ValidationIssue{
					Field: fmt.Sprintf("items[%d].facetKeys[%d]", i, j),
					Code:  "srs.triage.invalid_facet_key",
				})
				continue
			}
			facetKeys = append(facetKeys, trimmed)
		}
		cleanItems = append(cleanItems, TriageItemInput{
			EntryID:   entryID,
			FacetKeys: facetKeys,
		})
		if _, dup := seenPub[entryID]; !dup {
			seenPub[entryID] = struct{}{}
			entryPubIDs = append(entryPubIDs, entryID)
		}
	}
	if len(issues) > 0 {
		return TriageResult{}, newValidationError(issues...)
	}

	targetStatus := CardKnown
	if input.Action == TriageSuspend {
		targetStatus = CardSuspended
	}
	userID := actor.UserID.Int64()
	nowUnix := s.now().Unix()
	var result TriageResult

	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		lexByPub := make(map[string]sqlcgen.LexiconEntry, len(entryPubIDs))
		for chunk := range slices.Chunk(entryPubIDs, sqlBatchChunkSize) {
			rows, err := q.ListLexiconEntriesByPublicIDs(ctx, chunk)
			if err != nil {
				return fmt.Errorf("srs: list lexicon entries for triage: %w", err)
			}
			for _, row := range rows {
				lexByPub[row.PublicID] = row
			}
		}

		// Validate explicit facet keys against entry kinds before writing any row.
		var kindIssues []ValidationIssue
		for i, item := range cleanItems {
			lex, ok := lexByPub[item.EntryID]
			if !ok {
				continue
			}
			kind := entryoverlay.EntryKind(lex.Kind)
			for j, fk := range item.FacetKeys {
				if _, valid := facetCardTypeForEntryKind(kind, fk); !valid {
					kindIssues = append(kindIssues, ValidationIssue{
						Field:  fmt.Sprintf("items[%d].facetKeys[%d]", i, j),
						Code:   "srs.triage.invalid_facet_key",
						Params: map[string]any{"entryKind": string(kind), "facetKey": fk},
					})
				}
			}
		}
		if len(kindIssues) > 0 {
			return newValidationError(kindIssues...)
		}

		settings, err := s.loadUserSettings(ctx, q, userID)
		if err != nil {
			return err
		}

		type resolvedTriageContext struct {
			originColID  sql.NullInt64
			originLocale string
			facets       []FacetDescriptor
		}
		ctxByEntryID := make(map[int64]resolvedTriageContext)

		if input.CollectionID != "" {
			colCtx, err := studycard.ResolveAccessibleCollection(ctx, q, actor, input.CollectionID)
			if err != nil {
				return err
			}
			rootColCtx, targetEntryIDSet, err := resolveRootDeckContextAndTargetFilter(ctx, q, colCtx)
			if err != nil {
				return err
			}
			overrideTypes, enrollmentTypes, enrLocale, err := loadOptionalEnrollmentConfig(ctx, q, userID, rootColCtx.TargetID)
			if err != nil {
				return err
			}
			activeLocale := entryoverlay.ResolveActiveDeckLocale(enrLocale, rootColCtx.EnabledLocales, rootColCtx.PrimaryLocale)
			effectiveTypes := resolveEffectiveCardTypes(settings, overrideTypes, enrollmentTypes)
			entries, err := loadDeckEligibleEntries(ctx, q, rootColCtx, activeLocale, effectiveTypes)
			if err != nil {
				return err
			}
			for _, e := range entries {
				if targetEntryIDSet != nil {
					if _, inTarget := targetEntryIDSet[e.EntryID]; !inTarget {
						continue
					}
				}
				ctxByEntryID[e.EntryID] = resolvedTriageContext{
					originColID:  sql.NullInt64{Int64: rootColCtx.TargetID, Valid: true},
					originLocale: activeLocale,
					facets:       e.Facets,
				}
			}
		} else {
			enrollments, err := loadActiveAccessibleDeckEntries(ctx, q, actor, settings, "")
			if err != nil {
				return err
			}
			for _, deck := range enrollments {
				for _, e := range deck.entries {
					if _, exists := ctxByEntryID[e.EntryID]; exists {
						continue
					}
					ctxByEntryID[e.EntryID] = resolvedTriageContext{
						originColID:  sql.NullInt64{Int64: deck.rootID, Valid: true},
						originLocale: deck.activeLocale,
						facets:       e.Facets,
					}
				}
			}

			var missingLex []sqlcgen.LexiconEntry
			for _, pub := range entryPubIDs {
				lex, ok := lexByPub[pub]
				if !ok {
					continue
				}
				if _, exists := ctxByEntryID[lex.ID]; exists {
					continue
				}
				missingLex = append(missingLex, lex)
			}
			if len(missingLex) > 0 {
				canonicalEntries, err := loadCanonicalEligibleEntries(ctx, q, missingLex, "en", settings.EnabledCardTypes)
				if err != nil {
					return err
				}
				for _, e := range canonicalEntries {
					ctxByEntryID[e.EntryID] = resolvedTriageContext{
						originColID:  sql.NullInt64{},
						originLocale: "en",
						facets:       e.Facets,
					}
				}
			}
		}

		seenPairs := make(map[entryFacetKey]struct{})
		for _, item := range cleanItems {
			lex, ok := lexByPub[item.EntryID]
			if !ok {
				result.SkippedMissingCount++
				continue
			}
			entryCtx, hasCtx := ctxByEntryID[lex.ID]
			if !hasCtx {
				result.SkippedMissingCount++
				continue
			}

			kind := entryoverlay.EntryKind(lex.Kind)
			var targetFacets []FacetDescriptor
			if len(item.FacetKeys) == 0 {
				targetFacets = entryCtx.facets
				if len(targetFacets) == 0 {
					result.SkippedMissingCount++
					continue
				}
			} else {
				targetFacets = make([]FacetDescriptor, 0, len(item.FacetKeys))
				for _, fk := range item.FacetKeys {
					ct, ok := facetCardTypeForEntryKind(kind, fk)
					if !ok {
						continue
					}
					targetFacets = append(targetFacets, FacetDescriptor{
						CardType: ct,
						FacetKey: fk,
					})
				}
			}

			for _, f := range targetFacets {
				pair := entryFacetKey{entryID: lex.ID, facetKey: f.FacetKey}
				if _, dup := seenPairs[pair]; dup {
					continue
				}
				seenPairs[pair] = struct{}{}

				pub, err := publicid.New()
				if err != nil {
					return fmt.Errorf("srs: generate triage card public id: %w", err)
				}
				var rows int64
				if input.IncludeGraduated {
					rows, err = q.UpsertOwnSRSCardOnTriageIncludingGraduated(ctx, sqlcgen.UpsertOwnSRSCardOnTriageIncludingGraduatedParams{
						PublicID:           pub,
						UserID:             userID,
						EntryID:            lex.ID,
						CardType:           string(f.CardType),
						FacetKey:           f.FacetKey,
						Status:             string(targetStatus),
						OriginCollectionID: entryCtx.originColID,
						OriginLocale:       entryCtx.originLocale,
						Now:                nowUnix,
					})
				} else {
					rows, err = q.UpsertOwnSRSCardOnTriage(ctx, sqlcgen.UpsertOwnSRSCardOnTriageParams{
						PublicID:           pub,
						UserID:             userID,
						EntryID:            lex.ID,
						CardType:           string(f.CardType),
						FacetKey:           f.FacetKey,
						Status:             string(targetStatus),
						OriginCollectionID: entryCtx.originColID,
						OriginLocale:       entryCtx.originLocale,
						Now:                nowUnix,
					})
				}
				if err != nil {
					return fmt.Errorf("srs: upsert card on triage: %w", err)
				}
				if rows == 1 {
					result.UpdatedCount++
				} else {
					result.SkippedGraduatedCount++
				}
			}
		}
		return nil
	})
	if err != nil {
		return TriageResult{}, err
	}

	s.log(ctx, slog.LevelInfo, "srs lessons triaged",
		slog.String("action", string(input.Action)),
		slog.Bool("include_graduated", input.IncludeGraduated),
		slog.Int("updated_count", result.UpdatedCount),
		slog.Int("skipped_graduated_count", result.SkippedGraduatedCount),
		slog.Int("skipped_missing_count", result.SkippedMissingCount),
	)
	return result, nil
}

// CreateLessonSession creates a persisted 3-table SRS lesson session in 'intro' phase
// using either whole-entry auto-batch selection (FacetBudget / default) or explicit
// picker mode (EntryIDs, bypassing prerequisite locks and Layer 2 skips).
func (s *Service) CreateLessonSession(
	ctx context.Context,
	actor authz.Principal,
	input CreateLessonSessionInput,
) (LessonSessionDetail, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return LessonSessionDetail{}, err
	}

	var issues []ValidationIssue
	if input.FacetBudget != nil && len(input.EntryIDs) > 0 {
		issues = append(issues, ValidationIssue{
			Field: "entryIds",
			Code:  "srs.lesson.mutually_exclusive",
		})
	}
	if input.FacetBudget != nil && (*input.FacetBudget < MinLessonFacetBudget || *input.FacetBudget > MaxLessonFacetBudget) {
		issues = append(issues, ValidationIssue{
			Field:  "facetBudget",
			Code:   "srs.lesson.out_of_range",
			Params: map[string]any{"min": MinLessonFacetBudget, "max": MaxLessonFacetBudget},
		})
	}
	if len(input.EntryIDs) > MaxPickerEntries {
		issues = append(issues, ValidationIssue{
			Field:  "entryIds",
			Code:   "srs.lesson.too_many_entries",
			Params: map[string]any{"max": MaxPickerEntries},
		})
	}

	dedupEntryIDs := make([]string, 0, len(input.EntryIDs))
	seenEntryPub := make(map[string]struct{}, len(input.EntryIDs))
	for i, rawID := range input.EntryIDs {
		id := strings.TrimSpace(rawID)
		if !publicid.IsValid(id) {
			issues = append(issues, ValidationIssue{
				Field:  fmt.Sprintf("entryIds[%d]", i),
				Code:   "srs.lesson.invalid_entry_id",
				Params: map[string]any{"value": rawID},
			})
			continue
		}
		if _, dup := seenEntryPub[id]; dup {
			continue
		}
		seenEntryPub[id] = struct{}{}
		dedupEntryIDs = append(dedupEntryIDs, id)
	}

	localeOverride, localeIssue := normalizeOptionalLessonLocale(input.Locale)
	if localeIssue != nil {
		issues = append(issues, *localeIssue)
	}
	if input.Settings != nil {
		issues = append(issues, validateLessonSettingsPatch(*input.Settings)...)
	}
	if len(issues) > 0 {
		return LessonSessionDetail{}, newValidationError(issues...)
	}

	userID := actor.UserID.Int64()
	pickerMode := len(dedupEntryIDs) > 0
	nowTime := s.now()
	nowUnix := nowTime.Unix()
	localRNG := s.nextLocalRand()

	var (
		sourceColID   sql.NullInt64
		facetBudget   int
		sessionLocale string
		built         builtLessonBatch
		plannedCards  []studycard.GeneratedCard
	)

	err := s.db.ReadTx(ctx, func(q *sqlcgen.Queries) error {
		settings, err := s.loadUserSettings(ctx, q, userID)
		if err != nil {
			return err
		}
		facetBudget = settings.DefaultLessonFacetBudget

		var selected []LessonCandidateEntry
		if pickerMode {
			var (
				deckEntriesByID map[int64]pickerResolvedEntry
				targetLocale    = localeOverride
			)
			if input.CollectionID != "" {
				colCtx, err := studycard.ResolveAccessibleCollection(ctx, q, actor, input.CollectionID)
				if err != nil {
					return err
				}
				sourceColID = sql.NullInt64{Int64: colCtx.TargetID, Valid: true}
				rootColCtx, targetEntryIDSet, err := resolveRootDeckContextAndTargetFilter(ctx, q, colCtx)
				if err != nil {
					return err
				}
				overrideTypes, enrollmentTypes, enrLocale, err := loadOptionalEnrollmentConfig(ctx, q, userID, rootColCtx.TargetID)
				if err != nil {
					return err
				}
				effectiveLocaleOverride := enrLocale
				if localeOverride != "" {
					effectiveLocaleOverride = localeOverride
				}
				activeLocale := entryoverlay.ResolveActiveDeckLocale(effectiveLocaleOverride, rootColCtx.EnabledLocales, rootColCtx.PrimaryLocale)
				targetLocale = activeLocale
				effectiveTypes := resolveEffectiveCardTypes(settings, overrideTypes, enrollmentTypes)
				entries, err := loadDeckEligibleEntries(ctx, q, rootColCtx, activeLocale, effectiveTypes)
				if err != nil {
					return err
				}
				deckEntriesByID = make(map[int64]pickerResolvedEntry, len(entries))
				for _, e := range entries {
					if targetEntryIDSet != nil {
						if _, ok := targetEntryIDSet[e.EntryID]; !ok {
							continue
						}
					}
					deckEntriesByID[e.EntryID] = pickerResolvedEntry{
						entry:      e,
						rootID:     rootColCtx.TargetID,
						rootPubID:  rootColCtx.TargetPublicID,
						originLoc:  activeLocale,
						hasDeckRef: true,
					}
				}
			} else {
				decks, err := loadActiveAccessibleDeckEntries(ctx, q, actor, settings, localeOverride)
				if err != nil {
					return err
				}
				deckEntriesByID = make(map[int64]pickerResolvedEntry)
				for _, d := range decks {
					for _, e := range d.entries {
						if _, exists := deckEntriesByID[e.EntryID]; exists {
							continue
						}
						deckEntriesByID[e.EntryID] = pickerResolvedEntry{
							entry:      e,
							rootID:     d.rootID,
							rootPubID:  d.rootPublicID,
							originLoc:  d.activeLocale,
							hasDeckRef: true,
						}
					}
				}
			}

			lexByPub := make(map[string]sqlcgen.LexiconEntry, len(dedupEntryIDs))
			for chunk := range slices.Chunk(dedupEntryIDs, sqlBatchChunkSize) {
				rows, err := q.ListLexiconEntriesByPublicIDs(ctx, chunk)
				if err != nil {
					return fmt.Errorf("srs: list picker entries: %w", err)
				}
				for _, row := range rows {
					lexByPub[row.PublicID] = row
				}
			}

			// Canonical fallback only when no CollectionID filter was specified.
			if input.CollectionID == "" {
				var missingLex []sqlcgen.LexiconEntry
				for _, pub := range dedupEntryIDs {
					lex, ok := lexByPub[pub]
					if !ok {
						continue
					}
					if _, exists := deckEntriesByID[lex.ID]; exists {
						continue
					}
					missingLex = append(missingLex, lex)
				}
				if len(missingLex) > 0 {
					fallbackLoc := "en"
					if localeOverride != "" {
						fallbackLoc = localeOverride
					}
					canonEntries, err := loadCanonicalEligibleEntries(ctx, q, missingLex, fallbackLoc, settings.EnabledCardTypes)
					if err != nil {
						return err
					}
					for _, e := range canonEntries {
						deckEntriesByID[e.EntryID] = pickerResolvedEntry{
							entry:     e,
							originLoc: fallbackLoc,
						}
					}
				}
			}

			allIDs := make([]int64, 0, len(dedupEntryIDs))
			for _, pub := range dedupEntryIDs {
				if lex, ok := lexByPub[pub]; ok {
					allIDs = append(allIDs, lex.ID)
				}
			}
			cardsByKey, _, err := loadSRSCardsByEntryIDs(ctx, q, userID, allIDs)
			if err != nil {
				return err
			}

			selected = make([]LessonCandidateEntry, 0, len(dedupEntryIDs))
			for _, pub := range dedupEntryIDs {
				lex, ok := lexByPub[pub]
				if !ok {
					continue
				}
				resolved, exists := deckEntriesByID[lex.ID]
				if !exists {
					continue
				}
				// Picker mode intentionally bypasses prerequisite locks and Layer 2 skips,
				// while still excluding already learned, known, or suspended facets.
				unlearned := collectUnlearnedActiveFacets(resolved.entry, cardsByKey)
				if len(unlearned) == 0 {
					continue
				}
				selected = append(selected, LessonCandidateEntry{
					EntryID:                    resolved.entry.EntryPublicID,
					EntryInternalID:            resolved.entry.EntryID,
					EntryKind:                  resolved.entry.EntryKind,
					PrimaryMeaning:             resolved.entry.PrimaryMeaning,
					OriginCollectionID:         resolved.rootPubID,
					OriginCollectionInternalID: resolved.rootID,
					OriginLocale:               resolved.originLoc,
					Facets:                     unlearned,
				})
			}
			sessionLocale = targetLocale
		} else {
			if input.CollectionID != "" {
				colCtx, err := studycard.ResolveAccessibleCollection(ctx, q, actor, input.CollectionID)
				if err != nil {
					return err
				}
				sourceColID = sql.NullInt64{Int64: colCtx.TargetID, Valid: true}
			}
			candRes, err := s.computeLessonCandidatesTx(ctx, q, actor, GetLessonCandidatesInput{
				CollectionID:  input.CollectionID,
				FacetBudget:   input.FacetBudget,
				IncludeLocked: false,
				Locale:        localeOverride,
			}, nowTime, false)
			if err != nil {
				return err
			}
			facetBudget = candRes.FacetBudget
			selected = candRes.RecommendedBatch
		}

		if len(selected) == 0 {
			return ErrLessonEmpty
		}

		built, err = buildLessonEntries(ctx, q, s.builders, selected)
		if err != nil {
			return err
		}
		if len(built.entries) == 0 || len(built.quizCards) == 0 {
			return ErrLessonEmpty
		}

		// Interleave quiz cards and run sibling repair so no two facets of the same
		// entry appear back-to-back whenever >= 2 entries exist.
		plannedCards = studycard.PlanQueue(built.quizCards, studycard.OrderDeckInterleaved, localRNG)
		plannedCards = studycard.SeparateSiblings(plannedCards, func(c studycard.GeneratedCard) string {
			return c.EntryPublicID
		})

		if sessionLocale == "" {
			switch {
			case localeOverride != "":
				sessionLocale = localeOverride
			case len(built.entries) > 0 && built.entries[0].originLocale != "":
				sessionLocale = built.entries[0].originLocale
			default:
				sessionLocale = "en"
			}
		}
		sessionLocale = strings.ToLower(strings.TrimSpace(sessionLocale))
		return nil
	})
	if err != nil {
		return LessonSessionDetail{}, err
	}

	lessonSettings := DefaultLessonSettings()
	if input.Settings != nil {
		applyLessonSettingsPatch(&lessonSettings, *input.Settings)
	}

	sessionPub, err := publicid.New()
	if err != nil {
		return LessonSessionDetail{}, fmt.Errorf("srs: generate lesson session public id: %w", err)
	}

	introJSONs := make([]string, len(built.entries))
	for i, entry := range built.entries {
		raw, err := encodeIntroPayload(entry.entryKind, entry.payload)
		if err != nil {
			return LessonSessionDetail{}, err
		}
		introJSONs[i] = raw
	}

	cardPubs := make([]string, len(plannedCards))
	cardJSONs := make([]string, len(plannedCards))
	for i, c := range plannedCards {
		pub, err := publicid.New()
		if err != nil {
			return LessonSessionDetail{}, fmt.Errorf("srs: generate lesson card public id: %w", err)
		}
		raw, err := studycard.EncodeCardPayload(c.CardType, c.Payload)
		if err != nil {
			return LessonSessionDetail{}, err
		}
		cardPubs[i] = pub
		cardJSONs[i] = raw
	}

	expiresUnix := activeLessonExpiresAt(nowUnix, nowTime)
	var (
		createdSess sqlcgen.SrsLessonSession
		prunedCount int64
		detail      LessonSessionDetail
	)

	err = s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		// Re-verify collection visibility inside WriteTx to close the ReadTx -> WriteTx TOCTOU window.
		if err := verifyCreateLessonCollectionsAccess(ctx, q, actor, sourceColID, built.entries); err != nil {
			return err
		}
		sess, err := q.CreateOwnSRSLessonSession(ctx, sqlcgen.CreateOwnSRSLessonSessionParams{
			PublicID:           sessionPub,
			UserID:             userID,
			Status:             string(LessonSessionActive),
			Phase:              string(LessonPhaseIntro),
			SourceCollectionID: sourceColID,
			FacetBudget:        int64(facetBudget),
			Locale:             sessionLocale,
			IntroIndex:         0,
			Modality:           string(lessonSettings.Modality),
			MeaningStrictness:  string(lessonSettings.MeaningStrictness),
			ReadingStrictness:  string(lessonSettings.ReadingStrictness),
			OkuriganaMode:      string(lessonSettings.OkuriganaMode),
			CreatedAt:          nowUnix,
			UpdatedAt:          nowUnix,
			LastActivityAt:     nowUnix,
			ExpiresAt:          expiresUnix,
		})
		if err != nil {
			return fmt.Errorf("srs: create lesson session: %w", err)
		}
		createdSess = sess

		lessonEntryIDByPub := make(map[string]int64, len(built.entries))
		for i, entry := range built.entries {
			var originCol sql.NullInt64
			if entry.originCollectionInternalID != nil && *entry.originCollectionInternalID > 0 {
				originCol = sql.NullInt64{Int64: *entry.originCollectionInternalID, Valid: true}
			}
			row, err := q.CreateOwnSRSLessonSessionEntry(ctx, sqlcgen.CreateOwnSRSLessonSessionEntryParams{
				SessionID:          sess.ID,
				UserID:             userID,
				Position:           int64(i),
				EntryID:            sql.NullInt64{Int64: entry.entryInternalID, Valid: entry.entryInternalID > 0},
				EntryPublicID:      entry.entryPublicID,
				EntryKind:          string(entry.entryKind),
				OriginCollectionID: originCol,
				OriginLocale:       entry.originLocale,
				PayloadVersion:     int64(entry.payloadVersion),
				IntroPayloadJson:   introJSONs[i],
			})
			if err != nil {
				return fmt.Errorf("srs: create lesson session entry: %w", err)
			}
			lessonEntryIDByPub[entry.entryPublicID] = row.ID
		}

		for i, c := range plannedCards {
			lessonEntryID, ok := lessonEntryIDByPub[c.EntryPublicID]
			if !ok {
				return fmt.Errorf("srs: missing lesson entry for card %s", c.EntryPublicID)
			}
			if err := q.CreateOwnSRSLessonSessionCard(ctx, sqlcgen.CreateOwnSRSLessonSessionCardParams{
				PublicID:       cardPubs[i],
				SessionID:      sess.ID,
				LessonEntryID:  lessonEntryID,
				UserID:         userID,
				QueuePosition:  int64(i),
				CardType:       string(c.CardType),
				FacetKey:       c.FacetKey,
				PayloadVersion: int64(c.PayloadVersion),
				PayloadJson:    cardJSONs[i],
			}); err != nil {
				return fmt.Errorf("srs: create lesson session card: %w", err)
			}
		}

		pruned, err := q.PruneExcessActiveSRSLessonSessionsForUser(ctx, sqlcgen.PruneExcessActiveSRSLessonSessionsForUserParams{
			UserID: userID,
			KeepID: sess.ID,
			Keep:   MaxActiveLessonSessionsPerUser,
		})
		if err != nil {
			return fmt.Errorf("srs: prune excess active lesson sessions: %w", err)
		}
		prunedCount = pruned

		detail, err = loadLessonSessionDetail(ctx, q, userID, createdSess, nil)
		return err
	})
	if err != nil {
		return LessonSessionDetail{}, err
	}

	s.log(ctx, slog.LevelInfo, "srs lesson session created",
		slog.String("session_id", createdSess.PublicID),
		slog.Int("entry_count", len(built.entries)),
		slog.Int("card_count", len(plannedCards)),
		slog.Bool("picker_mode", pickerMode),
		slog.Int64("pruned_sessions", prunedCount),
	)
	return detail, nil
}

// ListLessonSessions returns non-expired lesson session summaries owned by actor.
func (s *Service) ListLessonSessions(
	ctx context.Context,
	actor authz.Principal,
	input ListLessonSessionsInput,
) ([]LessonSessionSummary, int, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return nil, 0, err
	}

	statusFilter := strings.TrimSpace(input.Status)
	switch statusFilter {
	case "":
		statusFilter = string(LessonSessionActive)
	case "all":
		statusFilter = ""
	case string(LessonSessionActive), string(LessonSessionCompleted), string(LessonSessionAbandoned):
	default:
		return nil, 0, newValidationError(ValidationIssue{
			Field: "status",
			Code:  "srs.lesson.invalid_status",
		})
	}

	limit := input.Limit
	if limit <= 0 {
		limit = DefaultLessonListLimit
	}
	if limit > MaxLessonListLimit {
		return nil, 0, newValidationError(ValidationIssue{
			Field:  "limit",
			Code:   "srs.lesson.out_of_range",
			Params: map[string]any{"min": 1, "max": MaxLessonListLimit},
		})
	}

	userID := actor.UserID.Int64()
	nowUnix := s.now().Unix()
	items := make([]LessonSessionSummary, 0)
	total := 0

	err := s.db.ReadTx(ctx, func(q *sqlcgen.Queries) error {
		var sourceColFilter sql.NullInt64
		if input.CollectionID != "" {
			if !publicid.IsValid(input.CollectionID) {
				return authz.ErrNotFound
			}
			colCtx, err := studycard.ResolveAccessibleCollection(ctx, q, actor, input.CollectionID)
			if err != nil {
				return err
			}
			sourceColFilter = sql.NullInt64{Int64: colCtx.TargetID, Valid: true}
		}

		// Sessions per user are tightly bounded (active <= 5, terminal <= 20); fetch all
		// matching rows so access filtering yields an exact total without LIMIT displacement.
		rows, err := q.ListOwnSRSLessonSessions(ctx, sqlcgen.ListOwnSRSLessonSessionsParams{
			UserID:             userID,
			Now:                nowUnix,
			Status:             statusFilter,
			SourceCollectionID: sourceColFilter,
			Limit:              math.MaxInt32,
		})
		if err != nil {
			return fmt.Errorf("srs: list lesson sessions: %w", err)
		}

		colAccessCache := make(map[int64]bool)
		colPubCache := make(map[int64]*string)
		for _, row := range rows {
			if err := verifyLessonSourceCollectionAccessCached(ctx, q, actor, row.SourceCollectionID, colAccessCache); err != nil {
				if errors.Is(err, ErrLessonSessionNotFound) {
					continue
				}
				return err
			}
			entries, err := verifyLessonEntriesAccess(ctx, q, actor, row.ID, colAccessCache)
			if err != nil {
				if errors.Is(err, ErrLessonSessionNotFound) {
					continue
				}
				return err
			}
			total++
			if len(items) >= limit {
				continue
			}
			cards, err := q.ListOwnSRSLessonSessionCards(ctx, sqlcgen.ListOwnSRSLessonSessionCardsParams{
				SessionID: row.ID,
				UserID:    userID,
			})
			if err != nil {
				return fmt.Errorf("srs: list lesson session cards for summary: %w", err)
			}
			srcPub, err := resolveCachedCollectionPublicID(ctx, q, row.SourceCollectionID, colPubCache)
			if err != nil {
				return err
			}
			items = append(items, mapLessonSessionSummary(row, srcPub, len(entries), deriveLessonProgress(cards)))
		}
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

// GetLessonSession returns a non-expired lesson session with live-hydrated user overlays
// on both intro sheets and active quiz lookahead cards.
func (s *Service) GetLessonSession(
	ctx context.Context,
	actor authz.Principal,
	sessionPublicID string,
) (LessonSessionDetail, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return LessonSessionDetail{}, err
	}
	if !publicid.IsValid(sessionPublicID) {
		return LessonSessionDetail{}, ErrLessonSessionNotFound
	}

	userID := actor.UserID.Int64()
	nowUnix := s.now().Unix()
	var detail LessonSessionDetail

	err := s.db.ReadTx(ctx, func(q *sqlcgen.Queries) error {
		row, err := q.GetOwnSRSLessonSessionByPublicID(ctx, sqlcgen.GetOwnSRSLessonSessionByPublicIDParams{
			UserID:   userID,
			PublicID: sessionPublicID,
		})
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrLessonSessionNotFound
			}
			return fmt.Errorf("srs: get lesson session: %w", err)
		}
		if row.ExpiresAt <= nowUnix {
			return ErrLessonSessionNotFound
		}
		if err := verifyLessonSourceCollectionAccess(ctx, q, actor, row.SourceCollectionID); err != nil {
			return err
		}
		if _, err := verifyLessonEntriesAccess(ctx, q, actor, row.ID, nil); err != nil {
			return err
		}
		detail, err = loadLessonSessionDetail(ctx, q, userID, row, nil)
		return err
	})
	if err != nil {
		return LessonSessionDetail{}, err
	}
	return detail, nil
}

// UpdateLessonSession updates intro navigation index and/or scalar quiz settings on
// an active non-expired lesson session and slides expires_at.
func (s *Service) UpdateLessonSession(
	ctx context.Context,
	actor authz.Principal,
	sessionPublicID string,
	input UpdateLessonSessionInput,
) (LessonSessionDetail, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return LessonSessionDetail{}, err
	}
	if !publicid.IsValid(sessionPublicID) {
		return LessonSessionDetail{}, ErrLessonSessionNotFound
	}

	var issues []ValidationIssue
	if input.IntroIndex != nil && *input.IntroIndex < 0 {
		issues = append(issues, ValidationIssue{
			Field:  "introIndex",
			Code:   "srs.lesson.intro_index_out_of_range",
			Params: map[string]any{"min": 0},
		})
	}
	if input.Settings != nil {
		issues = append(issues, validateLessonSettingsPatch(*input.Settings)...)
	}
	if len(issues) > 0 {
		return LessonSessionDetail{}, newValidationError(issues...)
	}

	userID := actor.UserID.Int64()
	nowTime := s.now()
	nowUnix := nowTime.Unix()
	var detail LessonSessionDetail

	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		row, err := q.GetOwnSRSLessonSessionByPublicID(ctx, sqlcgen.GetOwnSRSLessonSessionByPublicIDParams{
			UserID:   userID,
			PublicID: sessionPublicID,
		})
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrLessonSessionNotFound
			}
			return fmt.Errorf("srs: get lesson session for update: %w", err)
		}
		if row.ExpiresAt <= nowUnix {
			return ErrLessonSessionNotFound
		}
		if err := verifyLessonSourceCollectionAccess(ctx, q, actor, row.SourceCollectionID); err != nil {
			return err
		}
		entries, err := verifyLessonEntriesAccess(ctx, q, actor, row.ID, nil)
		if err != nil {
			return err
		}
		if row.Status != string(LessonSessionActive) {
			return ErrLessonSessionNotActive
		}
		introIndex := int(row.IntroIndex)
		if input.IntroIndex != nil {
			if *input.IntroIndex >= len(entries) {
				return newValidationError(ValidationIssue{
					Field:  "introIndex",
					Code:   "srs.lesson.intro_index_out_of_range",
					Params: map[string]any{"min": 0, "max": max(0, len(entries)-1)},
				})
			}
			introIndex = *input.IntroIndex
		}

		settings := lessonSettingsFromRow(row)
		if input.Settings != nil {
			applyLessonSettingsPatch(&settings, *input.Settings)
		}
		expiresUnix := activeLessonExpiresAt(row.CreatedAt, nowTime)
		updated, err := q.UpdateOwnSRSLessonSession(ctx, sqlcgen.UpdateOwnSRSLessonSessionParams{
			IntroIndex:        int64(introIndex),
			Modality:          string(settings.Modality),
			MeaningStrictness: string(settings.MeaningStrictness),
			ReadingStrictness: string(settings.ReadingStrictness),
			OkuriganaMode:     string(settings.OkuriganaMode),
			UpdatedAt:         nowUnix,
			LastActivityAt:    nowUnix,
			ExpiresAt:         expiresUnix,
			ID:                row.ID,
			UserID:            userID,
			Now:               nowUnix,
		})
		if err != nil {
			return fmt.Errorf("srs: update lesson session: %w", err)
		}
		if updated == 0 {
			return ErrLessonSessionNotActive
		}

		row.IntroIndex = int64(introIndex)
		row.Modality = string(settings.Modality)
		row.MeaningStrictness = string(settings.MeaningStrictness)
		row.ReadingStrictness = string(settings.ReadingStrictness)
		row.OkuriganaMode = string(settings.OkuriganaMode)
		row.UpdatedAt = nowUnix
		row.LastActivityAt = nowUnix
		row.ExpiresAt = expiresUnix

		detail, err = loadLessonSessionDetail(ctx, q, userID, row, nil)
		return err
	})
	if err != nil {
		return LessonSessionDetail{}, err
	}

	s.log(ctx, slog.LevelDebug, "srs lesson session updated",
		slog.String("session_id", sessionPublicID),
	)
	return detail, nil
}

// StartLessonQuiz transitions an active lesson session from 'intro' to 'quiz'.
// Calling it when already in 'quiz' is idempotent and returns the current session.
func (s *Service) StartLessonQuiz(
	ctx context.Context,
	actor authz.Principal,
	sessionPublicID string,
) (LessonSessionDetail, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return LessonSessionDetail{}, err
	}
	if !publicid.IsValid(sessionPublicID) {
		return LessonSessionDetail{}, ErrLessonSessionNotFound
	}

	userID := actor.UserID.Int64()
	nowTime := s.now()
	nowUnix := nowTime.Unix()
	var detail LessonSessionDetail

	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		row, err := q.GetOwnSRSLessonSessionByPublicID(ctx, sqlcgen.GetOwnSRSLessonSessionByPublicIDParams{
			UserID:   userID,
			PublicID: sessionPublicID,
		})
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrLessonSessionNotFound
			}
			return fmt.Errorf("srs: get lesson session for start quiz: %w", err)
		}
		if row.ExpiresAt <= nowUnix {
			return ErrLessonSessionNotFound
		}
		if err := verifyLessonSourceCollectionAccess(ctx, q, actor, row.SourceCollectionID); err != nil {
			return err
		}
		if _, err := verifyLessonEntriesAccess(ctx, q, actor, row.ID, nil); err != nil {
			return err
		}
		if row.Status != string(LessonSessionActive) {
			return ErrLessonSessionNotActive
		}
		if row.Phase == string(LessonPhaseQuiz) {
			detail, err = loadLessonSessionDetail(ctx, q, userID, row, nil)
			return err
		}

		expiresUnix := activeLessonExpiresAt(row.CreatedAt, nowTime)
		updated, err := q.StartOwnSRSLessonQuiz(ctx, sqlcgen.StartOwnSRSLessonQuizParams{
			UpdatedAt:      nowUnix,
			LastActivityAt: nowUnix,
			ExpiresAt:      expiresUnix,
			ID:             row.ID,
			UserID:         userID,
			Now:            nowUnix,
		})
		if err != nil {
			return fmt.Errorf("srs: start lesson quiz: %w", err)
		}
		if updated == 0 {
			return ErrLessonSessionNotActive
		}
		row.Phase = string(LessonPhaseQuiz)
		row.UpdatedAt = nowUnix
		row.LastActivityAt = nowUnix
		row.ExpiresAt = expiresUnix

		detail, err = loadLessonSessionDetail(ctx, q, userID, row, nil)
		return err
	})
	if err != nil {
		return LessonSessionDetail{}, err
	}
	return detail, nil
}

// AbandonLessonSession marks an active lesson session abandoned with 24h retention
// without mutating any srs_cards rows.
func (s *Service) AbandonLessonSession(
	ctx context.Context,
	actor authz.Principal,
	sessionPublicID string,
) (LessonSessionDetail, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return LessonSessionDetail{}, err
	}
	if !publicid.IsValid(sessionPublicID) {
		return LessonSessionDetail{}, ErrLessonSessionNotFound
	}

	userID := actor.UserID.Int64()
	nowTime := s.now()
	nowUnix := nowTime.Unix()
	expiresUnix := nowTime.Add(LessonTerminalRetentionTTL).Unix()
	var detail LessonSessionDetail

	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		row, err := q.GetOwnSRSLessonSessionByPublicID(ctx, sqlcgen.GetOwnSRSLessonSessionByPublicIDParams{
			UserID:   userID,
			PublicID: sessionPublicID,
		})
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrLessonSessionNotFound
			}
			return fmt.Errorf("srs: get lesson session for abandon: %w", err)
		}
		if row.ExpiresAt <= nowUnix {
			return ErrLessonSessionNotFound
		}
		if err := verifyLessonSourceCollectionAccess(ctx, q, actor, row.SourceCollectionID); err != nil {
			return err
		}
		if _, err := verifyLessonEntriesAccess(ctx, q, actor, row.ID, nil); err != nil {
			return err
		}
		if row.Status != string(LessonSessionActive) {
			return ErrLessonSessionNotActive
		}

		updated, err := q.AbandonOwnSRSLessonSession(ctx, sqlcgen.AbandonOwnSRSLessonSessionParams{
			CompletedAt:    sql.NullInt64{Int64: nowUnix, Valid: true},
			UpdatedAt:      nowUnix,
			LastActivityAt: nowUnix,
			ExpiresAt:      expiresUnix,
			ID:             row.ID,
			UserID:         userID,
			Now:            nowUnix,
		})
		if err != nil {
			return fmt.Errorf("srs: abandon lesson session: %w", err)
		}
		if updated == 0 {
			return ErrLessonSessionNotActive
		}

		if _, err := q.PruneExcessTerminalSRSLessonSessionsForUser(ctx, sqlcgen.PruneExcessTerminalSRSLessonSessionsForUserParams{
			UserID: userID,
			KeepID: row.ID,
			Keep:   MaxTerminalLessonSessionsPerUser,
		}); err != nil {
			return fmt.Errorf("srs: prune excess terminal lesson sessions: %w", err)
		}

		row.Status = string(LessonSessionAbandoned)
		row.CompletedAt = sql.NullInt64{Int64: nowUnix, Valid: true}
		row.UpdatedAt = nowUnix
		row.LastActivityAt = nowUnix
		row.ExpiresAt = expiresUnix

		detail, err = loadLessonSessionDetail(ctx, q, userID, row, nil)
		return err
	})
	if err != nil {
		return LessonSessionDetail{}, err
	}

	s.log(ctx, slog.LevelInfo, "srs lesson session abandoned",
		slog.String("session_id", sessionPublicID),
	)
	return detail, nil
}

// DeleteLessonSession hard-deletes a lesson session, cascading its entries and cards.
func (s *Service) DeleteLessonSession(
	ctx context.Context,
	actor authz.Principal,
	sessionPublicID string,
) error {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return err
	}
	if !publicid.IsValid(sessionPublicID) {
		return ErrLessonSessionNotFound
	}

	userID := actor.UserID.Int64()
	var deleted int64
	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		n, err := q.DeleteOwnSRSLessonSessionByPublicID(ctx, sqlcgen.DeleteOwnSRSLessonSessionByPublicIDParams{
			PublicID: sessionPublicID,
			UserID:   userID,
		})
		if err != nil {
			return fmt.Errorf("srs: delete lesson session: %w", err)
		}
		deleted = n
		return nil
	})
	if err != nil {
		return err
	}
	if deleted == 0 {
		return ErrLessonSessionNotFound
	}

	s.log(ctx, slog.LevelInfo, "srs lesson session deleted",
		slog.String("session_id", sessionPublicID),
	)
	return nil
}

// RecordLessonCardResult records a retry-until-pass Learn-Check outcome on the current
// head card. AttemptKey idempotency is checked before status/phase/head checks so retrying
// a lost response on the graduating card returns cleanly without double-graduation or 409.
// When all cards are cleared, each facet graduates independently into srs_cards with zero
// synthetic srs_review_logs rows.
func (s *Service) RecordLessonCardResult(
	ctx context.Context,
	actor authz.Principal,
	sessionPublicID string,
	cardPublicID string,
	input RecordLessonCardResultInput,
) (LessonSessionDetail, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return LessonSessionDetail{}, err
	}
	if !publicid.IsValid(sessionPublicID) {
		return LessonSessionDetail{}, ErrLessonSessionNotFound
	}
	if !publicid.IsValid(cardPublicID) {
		return LessonSessionDetail{}, ErrLessonCardNotFound
	}
	attemptKey, err := validateLessonResultInput(input)
	if err != nil {
		return LessonSessionDetail{}, err
	}

	userID := actor.UserID.Int64()
	nowTime := s.now()
	nowUnix := nowTime.Unix()

	var (
		detail     LessonSessionDetail
		replayed   bool
		requeued   bool
		gradResult *LessonGraduationResult
	)

	err = s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		sess, err := q.GetOwnSRSLessonSessionByPublicID(ctx, sqlcgen.GetOwnSRSLessonSessionByPublicIDParams{
			UserID:   userID,
			PublicID: sessionPublicID,
		})
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrLessonSessionNotFound
			}
			return fmt.Errorf("srs: get lesson session for result: %w", err)
		}
		if sess.ExpiresAt <= nowUnix {
			return ErrLessonSessionNotFound
		}
		if err := verifyLessonSourceCollectionAccess(ctx, q, actor, sess.SourceCollectionID); err != nil {
			return err
		}
		if _, err := verifyLessonEntriesAccess(ctx, q, actor, sess.ID, nil); err != nil {
			return err
		}

		card, err := q.GetOwnSRSLessonSessionCardByPublicID(ctx, sqlcgen.GetOwnSRSLessonSessionCardByPublicIDParams{
			SessionID: sess.ID,
			UserID:    userID,
			PublicID:  cardPublicID,
		})
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrLessonCardNotFound
			}
			return fmt.Errorf("srs: get lesson card for result: %w", err)
		}

		// Idempotency check FIRST so retrying the graduating request returns 200 without 409.
		if attemptKey != "" && card.LastAttemptKey.Valid && card.LastAttemptKey.String == attemptKey {
			replayed = true
			detail, err = loadLessonSessionDetail(ctx, q, userID, sess, nil)
			return err
		}

		if sess.Status != string(LessonSessionActive) {
			return ErrLessonSessionNotActive
		}
		if sess.Phase != string(LessonPhaseQuiz) {
			return ErrLessonQuizNotStarted
		}
		if card.Status != string(LessonCardPending) {
			return ErrLessonCardAlreadyResolved
		}

		positions, err := q.ListOwnPendingSRSLessonSessionCardPositions(ctx, sqlcgen.ListOwnPendingSRSLessonSessionCardPositionsParams{
			SessionID: sess.ID,
			UserID:    userID,
		})
		if err != nil {
			return fmt.Errorf("srs: list pending lesson card positions: %w", err)
		}
		if len(positions) == 0 || positions[0].ID != card.ID {
			return ErrLessonCardNotCurrent
		}

		newStatus := LessonCardPending
		newAttemptCount := card.AttemptCount + 1
		newWrongCount := card.WrongCount
		newClearedAt := card.ClearedAt

		switch input.Outcome {
		case LessonOutcomeCorrect:
			newStatus = LessonCardCleared
			newClearedAt = sql.NullInt64{Int64: nowUnix, Valid: true}
		case LessonOutcomeIncorrect, LessonOutcomeDontKnow:
			newWrongCount++
			requeued = true
			pendingIDs := make([]int64, len(positions))
			for i, p := range positions {
				pendingIDs[i] = p.ID
			}
			updates := studycard.ComputeReinsertUpdates(pendingIDs, card.ID, LessonRetryReinsertOffset)
			for _, u := range updates {
				n, err := q.UpdateOwnSRSLessonSessionCardQueuePosition(ctx, sqlcgen.UpdateOwnSRSLessonSessionCardQueuePositionParams{
					QueuePosition: int64(u.QueuePosition),
					ID:            u.CardID,
					SessionID:     sess.ID,
					UserID:        userID,
				})
				if err != nil {
					return fmt.Errorf("srs: update lesson card queue position: %w", err)
				}
				if n != 1 {
					return fmt.Errorf("srs: update lesson card queue position affected %d rows, want 1", n)
				}
			}
		}

		var lastAttemptKey sql.NullString
		if attemptKey != "" {
			lastAttemptKey = sql.NullString{String: attemptKey, Valid: true}
		}
		updatedCard, err := q.UpdateOwnSRSLessonSessionCardResult(ctx, sqlcgen.UpdateOwnSRSLessonSessionCardResultParams{
			Status:         string(newStatus),
			AttemptCount:   newAttemptCount,
			WrongCount:     newWrongCount,
			LastOutcome:    sql.NullString{String: string(input.Outcome), Valid: true},
			LastOverridden: boolToInt64(input.Overridden),
			LastAttemptKey: lastAttemptKey,
			LastAnsweredAt: sql.NullInt64{Int64: nowUnix, Valid: true},
			ClearedAt:      newClearedAt,
			ID:             card.ID,
			SessionID:      sess.ID,
			UserID:         userID,
		})
		if err != nil {
			return fmt.Errorf("srs: update lesson card result: %w", err)
		}
		if updatedCard != 1 {
			return fmt.Errorf("srs: update lesson card result affected %d rows, want 1", updatedCard)
		}

		allCleared := len(positions) == 1 && newStatus == LessonCardCleared
		if !allCleared {
			expiresUnix := activeLessonExpiresAt(sess.CreatedAt, nowTime)
			n, err := q.UpdateOwnSRSLessonSession(ctx, sqlcgen.UpdateOwnSRSLessonSessionParams{
				IntroIndex:        sess.IntroIndex,
				Modality:          sess.Modality,
				MeaningStrictness: sess.MeaningStrictness,
				ReadingStrictness: sess.ReadingStrictness,
				OkuriganaMode:     sess.OkuriganaMode,
				UpdatedAt:         nowUnix,
				LastActivityAt:    nowUnix,
				ExpiresAt:         expiresUnix,
				ID:                sess.ID,
				UserID:            userID,
				Now:               nowUnix,
			})
			if err != nil {
				return fmt.Errorf("srs: touch lesson session activity: %w", err)
			}
			if n == 0 {
				return ErrLessonSessionNotActive
			}
			sess.UpdatedAt = nowUnix
			sess.LastActivityAt = nowUnix
			sess.ExpiresAt = expiresUnix
		} else {
			settings, err := s.loadUserSettings(ctx, q, userID)
			if err != nil {
				return err
			}
			sched, err := s.newScheduler(settings)
			if err != nil {
				return fmt.Errorf("srs: build fsrs scheduler for graduation: %w", err)
			}
			allCards, err := q.ListOwnSRSLessonSessionCards(ctx, sqlcgen.ListOwnSRSLessonSessionCardsParams{
				SessionID: sess.ID,
				UserID:    userID,
			})
			if err != nil {
				return fmt.Errorf("srs: list lesson cards for graduation: %w", err)
			}

			grad := &LessonGraduationResult{
				Cards: make([]GraduatedCardSummary, 0, len(allCards)),
			}
			for _, c := range allCards {
				ct := studycard.CardType(c.CardType)
				if !c.EntryID.Valid {
					grad.SkippedCount++
					grad.Cards = append(grad.Cards, GraduatedCardSummary{
						EntryID:               c.EntryPublicID,
						FacetKey:              c.FacetKey,
						CardType:              ct,
						SkippedAlreadyLearned: true,
					})
					continue
				}
				payload, err := studycard.DecodeCardPayload(ct, int(c.PayloadVersion), []byte(c.PayloadJson))
				if err != nil {
					return err
				}
				learnedTargetsJSON, err := BuildLearnedTargetsFromPayload(ct, payload)
				if err != nil {
					return err
				}
				state, err := sched.GraduateNew(nowTime)
				if err != nil {
					return fmt.Errorf("srs: graduate new card state: %w", err)
				}
				cardPub, err := publicid.New()
				if err != nil {
					return fmt.Errorf("srs: generate graduated card public id: %w", err)
				}
				var lastReview sql.NullInt64
				if state.LastReviewAt != nil {
					lastReview = sql.NullInt64{Int64: state.LastReviewAt.UTC().Unix(), Valid: true}
				}
				dueAt := state.DueAt.UTC()
				rows, err := q.UpsertOwnSRSCardOnGraduation(ctx, sqlcgen.UpsertOwnSRSCardOnGraduationParams{
					PublicID:           cardPub,
					UserID:             userID,
					EntryID:            c.EntryID.Int64,
					CardType:           string(ct),
					FacetKey:           c.FacetKey,
					FsrsState:          string(state.State),
					Stability:          state.Stability,
					Difficulty:         state.Difficulty,
					ElapsedDays:        state.ElapsedDays,
					ScheduledDays:      state.ScheduledDays,
					Reps:               int64(state.Reps),
					Lapses:             int64(state.Lapses),
					Step:               int64(state.Step),
					DueAt:              sql.NullInt64{Int64: dueAt.Unix(), Valid: true},
					LastReviewAt:       lastReview,
					GraduatedAt:        sql.NullInt64{Int64: nowUnix, Valid: true},
					OriginCollectionID: c.OriginCollectionID,
					OriginLocale:       c.OriginLocale,
					LearnedTargetsJson: learnedTargetsJSON,
					Now:                nowUnix,
				})
				if err != nil {
					return fmt.Errorf("srs: upsert graduated card: %w", err)
				}
				if rows == 0 {
					grad.SkippedCount++
					grad.Cards = append(grad.Cards, GraduatedCardSummary{
						EntryID:               c.EntryPublicID,
						FacetKey:              c.FacetKey,
						CardType:              ct,
						SkippedAlreadyLearned: true,
					})
					continue
				}

				persistedCard, err := q.GetOwnSRSCardByEntryFacet(ctx, sqlcgen.GetOwnSRSCardByEntryFacetParams{
					UserID:   userID,
					EntryID:  c.EntryID.Int64,
					FacetKey: c.FacetKey,
				})
				if err != nil {
					return fmt.Errorf("srs: read graduated card public id: %w", err)
				}
				dueCopy := dueAt
				grad.GraduatedCount++
				if grad.FirstDueAt == nil || dueCopy.Before(*grad.FirstDueAt) {
					t := dueCopy
					grad.FirstDueAt = &t
				}
				grad.Cards = append(grad.Cards, GraduatedCardSummary{
					CardID:   persistedCard.PublicID,
					EntryID:  c.EntryPublicID,
					FacetKey: c.FacetKey,
					CardType: ct,
					DueAt:    &dueCopy,
				})
			}

			terminalExpires := nowTime.Add(LessonTerminalRetentionTTL).Unix()
			completedRows, err := q.CompleteOwnSRSLessonSession(ctx, sqlcgen.CompleteOwnSRSLessonSessionParams{
				CompletedAt:    sql.NullInt64{Int64: nowUnix, Valid: true},
				UpdatedAt:      nowUnix,
				LastActivityAt: nowUnix,
				ExpiresAt:      terminalExpires,
				ID:             sess.ID,
				UserID:         userID,
				Now:            nowUnix,
			})
			if err != nil {
				return fmt.Errorf("srs: complete lesson session: %w", err)
			}
			if completedRows != 1 {
				return ErrLessonSessionNotActive
			}
			if _, err := q.PruneExcessTerminalSRSLessonSessionsForUser(ctx, sqlcgen.PruneExcessTerminalSRSLessonSessionsForUserParams{
				UserID: userID,
				KeepID: sess.ID,
				Keep:   MaxTerminalLessonSessionsPerUser,
			}); err != nil {
				return fmt.Errorf("srs: prune excess terminal lesson sessions: %w", err)
			}

			sess.Status = string(LessonSessionCompleted)
			sess.CompletedAt = sql.NullInt64{Int64: nowUnix, Valid: true}
			sess.UpdatedAt = nowUnix
			sess.LastActivityAt = nowUnix
			sess.ExpiresAt = terminalExpires
			gradResult = grad
		}

		detail, err = loadLessonSessionDetail(ctx, q, userID, sess, gradResult)
		return err
	})
	if err != nil {
		return LessonSessionDetail{}, err
	}

	if gradResult != nil {
		s.log(ctx, slog.LevelInfo, "srs lesson session graduated",
			slog.String("session_id", sessionPublicID),
			slog.Int("graduated_count", gradResult.GraduatedCount),
			slog.Int("skipped_count", gradResult.SkippedCount),
		)
	} else {
		s.log(ctx, slog.LevelDebug, "srs lesson card result recorded",
			slog.String("session_id", sessionPublicID),
			slog.String("card_id", cardPublicID),
			slog.String("outcome", string(input.Outcome)),
			slog.Bool("requeued", requeued),
			slog.Bool("replayed", replayed),
		)
	}
	return detail, nil
}

// =============================================================================
// Internal Helpers
// =============================================================================

type pickerResolvedEntry struct {
	entry      DeckEligibleEntry
	rootID     int64
	rootPubID  string
	originLoc  string
	hasDeckRef bool
}

func activeLessonExpiresAt(createdUnix int64, now time.Time) int64 {
	idle := now.Add(LessonActiveIdleTTL).Unix()
	hardCap := time.Unix(createdUnix, 0).UTC().Add(LessonMaxLifetime).Unix()
	return min(idle, hardCap)
}

func loadOptionalEnrollmentConfig(
	ctx context.Context,
	q *sqlcgen.Queries,
	userID int64,
	rootCollectionID int64,
) (overrideTypes bool, enrollmentTypes []studycard.CardType, localeOverride string, err error) {
	enr, err := q.GetOwnSRSEnrollment(ctx, sqlcgen.GetOwnSRSEnrollmentParams{
		UserID:           userID,
		RootCollectionID: rootCollectionID,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil, "", nil
		}
		return false, nil, "", fmt.Errorf("srs: get enrollment: %w", err)
	}
	overrideTypes = enr.OverrideCardTypes != 0
	localeOverride = enr.LocaleOverride.String
	if overrideTypes {
		rawTypes, err := q.ListOwnSRSEnrollmentCardTypes(ctx, sqlcgen.ListOwnSRSEnrollmentCardTypesParams{
			UserID:           userID,
			RootCollectionID: rootCollectionID,
		})
		if err != nil {
			return false, nil, "", fmt.Errorf("srs: list enrollment card types: %w", err)
		}
		for _, raw := range rawTypes {
			enrollmentTypes = append(enrollmentTypes, studycard.CardType(raw))
		}
	}
	return overrideTypes, enrollmentTypes, localeOverride, nil
}

func loadActiveAccessibleDeckEntries(
	ctx context.Context,
	q *sqlcgen.Queries,
	actor authz.Principal,
	settings UserSettings,
	localeOverride string,
) ([]activeLessonDeck, error) {
	userID := actor.UserID.Int64()
	enrollments, err := q.ListOwnSRSEnrollments(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("srs: list enrollments: %w", err)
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
	if len(activeEnrollments) == 0 {
		return nil, nil
	}
	cardTypesByRoot, err := loadEnrollmentCardTypesByRootIDs(ctx, q, userID, rootIDs)
	if err != nil {
		return nil, err
	}

	decks := make([]activeLessonDeck, 0, len(activeEnrollments))
	for _, enr := range activeEnrollments {
		accessible, meta, err := checkProjectedRootCollectionAccess(ctx, q, actor, projectedFromListEnrollment(enr))
		if err != nil {
			return nil, err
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
		if localeOverride != "" {
			effectiveLocaleOverride = localeOverride
		}
		activeLocale := entryoverlay.ResolveActiveDeckLocale(effectiveLocaleOverride, meta.EnabledLocales, meta.PrimaryLocale)
		effectiveTypes := resolveEffectiveCardTypes(settings, enr.OverrideCardTypes != 0, cardTypesByRoot[enr.RootCollectionID])

		entries, err := loadDeckEligibleEntries(ctx, q, colCtx, activeLocale, effectiveTypes)
		if err != nil {
			return nil, err
		}
		decks = append(decks, activeLessonDeck{
			rootID:         meta.ID,
			rootPublicID:   meta.PublicID,
			enabledLocales: meta.EnabledLocales,
			activeLocale:   activeLocale,
			entries:        entries,
		})
	}
	return decks, nil
}

func loadCanonicalEligibleEntries(
	ctx context.Context,
	q *sqlcgen.Queries,
	lexEntries []sqlcgen.LexiconEntry,
	activeLocale string,
	enabledCardTypes []studycard.CardType,
) ([]DeckEligibleEntry, error) {
	var radicalIDs, kanjiIDs, vocabIDs []int64
	for _, lex := range lexEntries {
		switch entryoverlay.EntryKind(lex.Kind) {
		case entryoverlay.EntryKindRadical:
			radicalIDs = append(radicalIDs, lex.ID)
		case entryoverlay.EntryKindKanji:
			kanjiIDs = append(kanjiIDs, lex.ID)
		case entryoverlay.EntryKindVocab:
			vocabIDs = append(vocabIDs, lex.ID)
		}
	}
	includeWriting := slices.Contains(enabledCardTypes, studycard.CardKanjiWriting)
	radicals, err := loadRadicalEligibility(ctx, q, radicalIDs)
	if err != nil {
		return nil, err
	}
	kanji, hasStrokes, err := loadKanjiEligibility(ctx, q, kanjiIDs, includeWriting)
	if err != nil {
		return nil, err
	}
	vocab, err := loadVocabEligibility(ctx, q, vocabIDs)
	if err != nil {
		return nil, err
	}

	enabledLocales := slices.Clone(entryoverlay.SupportedLocales)
	resolvedLocale := entryoverlay.ResolveActiveDeckLocale(activeLocale, enabledLocales, "en")

	out := make([]DeckEligibleEntry, 0, len(lexEntries))
	for _, lex := range lexEntries {
		kind := entryoverlay.EntryKind(lex.Kind)
		var (
			facets         []FacetDescriptor
			primaryMeaning string
		)
		switch kind {
		case entryoverlay.EntryKindRadical:
			if info, ok := radicals[lex.ID]; ok {
				resolved := entryoverlay.ResolveDeck(entryoverlay.CanonicalEntry{
					Kind:     entryoverlay.EntryKindRadical,
					Meanings: info.meanings,
				}, nil, resolvedLocale, "en", enabledLocales)
				facets = eligibleRadicalFacets(info.character, resolved.Meanings, enabledCardTypes)
				primaryMeaning = entryoverlay.PrimaryDisplayMeaning(resolved.Meanings)
			}
		case entryoverlay.EntryKindKanji:
			if info, ok := kanji[lex.ID]; ok {
				resolved := entryoverlay.ResolveDeck(entryoverlay.CanonicalEntry{
					Kind:     entryoverlay.EntryKindKanji,
					Meanings: info.meanings,
					Readings: info.readings,
				}, nil, resolvedLocale, "en", enabledLocales)
				facets = eligibleKanjiFacets(resolved, hasStrokes[lex.ID], enabledCardTypes)
				primaryMeaning = entryoverlay.PrimaryDisplayMeaning(resolved.Meanings)
			}
		case entryoverlay.EntryKindVocab:
			if info, ok := vocab[lex.ID]; ok {
				resolved := entryoverlay.ResolveDeck(entryoverlay.CanonicalEntry{
					Kind:     entryoverlay.EntryKindVocab,
					Meanings: info.meanings,
					Readings: info.readings,
				}, nil, resolvedLocale, "en", enabledLocales)
				facets = eligibleVocabFacets(info.displayForm, info.usuallyKana, resolved, enabledCardTypes)
				primaryMeaning = entryoverlay.PrimaryDisplayMeaning(resolved.Meanings)
			}
		default:
			continue
		}
		out = append(out, DeckEligibleEntry{
			EntryID:        lex.ID,
			EntryPublicID:  lex.PublicID,
			EntryKind:      kind,
			ActiveLocale:   resolvedLocale,
			PrimaryMeaning: primaryMeaning,
			Facets:         facets,
		})
	}
	return out, nil
}

func facetCardTypeForEntryKind(kind entryoverlay.EntryKind, facetKey string) (studycard.CardType, bool) {
	switch kind {
	case entryoverlay.EntryKindRadical:
		if facetKey == "name" {
			return studycard.CardRadicalNaming, true
		}
	case entryoverlay.EntryKindKanji:
		switch facetKey {
		case "meaning":
			return studycard.CardKanjiMeaning, true
		case "reading:on", "reading:kun", "reading:nanori":
			return studycard.CardKanjiReading, true
		case "writing":
			return studycard.CardKanjiWriting, true
		}
	case entryoverlay.EntryKindVocab:
		switch facetKey {
		case "meaning":
			return studycard.CardVocabMeaning, true
		case "reading:vocab":
			return studycard.CardVocabReading, true
		}
	}
	return "", false
}

func normalizeOptionalLessonLocale(raw string) (string, *ValidationIssue) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	loc := strings.ToLower(trimmed)
	if len(loc) < 2 || len(loc) > MaxLocaleOverrideLength || !entryoverlay.SupportedLocale(loc) {
		return "", &ValidationIssue{
			Field:  "locale",
			Code:   "srs.lesson.invalid_locale",
			Params: map[string]any{"value": raw},
		}
	}
	return loc, nil
}

func validateLessonSettingsPatch(patch UpdateLessonSettingsInput) []ValidationIssue {
	var issues []ValidationIssue
	if patch.Modality != nil && !patch.Modality.Valid() {
		issues = append(issues, ValidationIssue{
			Field:  "settings.modality",
			Code:   "srs.lesson.invalid_setting",
			Params: map[string]any{"value": string(*patch.Modality)},
		})
	}
	if patch.MeaningStrictness != nil && !patch.MeaningStrictness.Valid() {
		issues = append(issues, ValidationIssue{
			Field:  "settings.meaningStrictness",
			Code:   "srs.lesson.invalid_setting",
			Params: map[string]any{"value": string(*patch.MeaningStrictness)},
		})
	}
	if patch.ReadingStrictness != nil && !patch.ReadingStrictness.Valid() {
		issues = append(issues, ValidationIssue{
			Field:  "settings.readingStrictness",
			Code:   "srs.lesson.invalid_setting",
			Params: map[string]any{"value": string(*patch.ReadingStrictness)},
		})
	}
	if patch.OkuriganaMode != nil && !patch.OkuriganaMode.Valid() {
		issues = append(issues, ValidationIssue{
			Field:  "settings.okuriganaMode",
			Code:   "srs.lesson.invalid_setting",
			Params: map[string]any{"value": string(*patch.OkuriganaMode)},
		})
	}
	return issues
}

func applyLessonSettingsPatch(dst *LessonSettings, patch UpdateLessonSettingsInput) {
	if patch.Modality != nil {
		dst.Modality = *patch.Modality
	}
	if patch.MeaningStrictness != nil {
		dst.MeaningStrictness = *patch.MeaningStrictness
	}
	if patch.ReadingStrictness != nil {
		dst.ReadingStrictness = *patch.ReadingStrictness
	}
	if patch.OkuriganaMode != nil {
		dst.OkuriganaMode = *patch.OkuriganaMode
	}
}

func lessonSettingsFromRow(row sqlcgen.SrsLessonSession) LessonSettings {
	return LessonSettings{
		Modality:          LessonModality(row.Modality),
		MeaningStrictness: MeaningStrictness(row.MeaningStrictness),
		ReadingStrictness: ReadingStrictness(row.ReadingStrictness),
		OkuriganaMode:     OkuriganaMode(row.OkuriganaMode),
	}
}

func validateLessonResultInput(input RecordLessonCardResultInput) (string, error) {
	var issues []ValidationIssue
	if !input.Outcome.Valid() {
		issues = append(issues, ValidationIssue{
			Field:  "outcome",
			Code:   "srs.lesson.invalid_outcome",
			Params: map[string]any{"value": string(input.Outcome)},
		})
	}
	if input.DurationMs != nil && (*input.DurationMs < 0 || *input.DurationMs > MaxDurationMs) {
		issues = append(issues, ValidationIssue{
			Field:  "durationMs",
			Code:   "srs.lesson.out_of_range",
			Params: map[string]any{"min": 0, "max": MaxDurationMs},
		})
	}
	attemptKey := strings.TrimSpace(input.AttemptKey)
	if input.AttemptKey != "" && attemptKey == "" {
		issues = append(issues, ValidationIssue{
			Field: "attemptKey",
			Code:  "srs.lesson.invalid_attempt_key",
		})
	} else if len(attemptKey) > MaxAttemptKeyLength {
		issues = append(issues, ValidationIssue{
			Field:  "attemptKey",
			Code:   "srs.lesson.attempt_key_too_long",
			Params: map[string]any{"max": MaxAttemptKeyLength},
		})
	}
	if len(issues) > 0 {
		return "", newValidationError(issues...)
	}
	return attemptKey, nil
}

// verifyLessonSourceCollectionAccess re-checks CanViewCollection when the session's
// source collection still exists, concealing revoked private decks with ErrLessonSessionNotFound.
func verifyLessonSourceCollectionAccess(
	ctx context.Context,
	q *sqlcgen.Queries,
	actor authz.Principal,
	sourceColID sql.NullInt64,
) error {
	return verifyLessonSourceCollectionAccessCached(ctx, q, actor, sourceColID, nil)
}

func verifyLessonSourceCollectionAccessCached(
	ctx context.Context,
	q *sqlcgen.Queries,
	actor authz.Principal,
	colID sql.NullInt64,
	cache map[int64]bool,
) error {
	if !colID.Valid {
		return nil
	}
	if cache != nil {
		if ok, cached := cache[colID.Int64]; cached {
			if !ok {
				return ErrLessonSessionNotFound
			}
			return nil
		}
	}
	colRow, err := q.GetCollectionByID(ctx, colID.Int64)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			if cache != nil {
				cache[colID.Int64] = true
			}
			return nil
		}
		return fmt.Errorf("srs: verify lesson collection access: %w", err)
	}
	if _, err := studycard.ResolveAccessibleCollection(ctx, q, actor, colRow.PublicID); err != nil {
		if errors.Is(err, authz.ErrNotFound) {
			if cache != nil {
				cache[colID.Int64] = false
			}
			return ErrLessonSessionNotFound
		}
		return err
	}
	if cache != nil {
		cache[colID.Int64] = true
	}
	return nil
}

// verifyLessonEntriesAccess loads a lesson session's entries and verifies CanViewCollection
// on every distinct non-NULL origin_collection_id so global sessions cannot leak entries from
// a deck whose access has since been revoked.
func verifyLessonEntriesAccess(
	ctx context.Context,
	q *sqlcgen.Queries,
	actor authz.Principal,
	sessionID int64,
	cache map[int64]bool,
) ([]sqlcgen.SrsLessonSessionEntry, error) {
	entries, err := q.ListOwnSRSLessonSessionEntries(ctx, sqlcgen.ListOwnSRSLessonSessionEntriesParams{
		SessionID: sessionID,
		UserID:    actor.UserID.Int64(),
	})
	if err != nil {
		return nil, fmt.Errorf("srs: list lesson session entries for access check: %w", err)
	}
	checked := make(map[int64]struct{})
	for _, entry := range entries {
		if !entry.OriginCollectionID.Valid {
			continue
		}
		if _, dup := checked[entry.OriginCollectionID.Int64]; dup {
			continue
		}
		checked[entry.OriginCollectionID.Int64] = struct{}{}
		if err := verifyLessonSourceCollectionAccessCached(ctx, q, actor, entry.OriginCollectionID, cache); err != nil {
			return nil, err
		}
	}
	return entries, nil
}

// verifyCreateLessonCollectionsAccess re-checks CanViewCollection inside WriteTx for the
// session source collection and every distinct non-NULL entry origin_collection_id.
func verifyCreateLessonCollectionsAccess(
	ctx context.Context,
	q *sqlcgen.Queries,
	actor authz.Principal,
	sourceColID sql.NullInt64,
	entries []builtLessonEntry,
) error {
	checked := make(map[int64]struct{})
	check := func(colID int64) error {
		if _, dup := checked[colID]; dup {
			return nil
		}
		checked[colID] = struct{}{}
		colRow, err := q.GetCollectionByID(ctx, colID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return authz.ErrNotFound
			}
			return fmt.Errorf("srs: re-verify lesson collection access: %w", err)
		}
		if _, err := studycard.ResolveAccessibleCollection(ctx, q, actor, colRow.PublicID); err != nil {
			return err
		}
		return nil
	}
	if sourceColID.Valid {
		if err := check(sourceColID.Int64); err != nil {
			return err
		}
	}
	for _, entry := range entries {
		if entry.originCollectionInternalID != nil && *entry.originCollectionInternalID > 0 {
			if err := check(*entry.originCollectionInternalID); err != nil {
				return err
			}
		}
	}
	return nil
}

func resolveCachedCollectionPublicID(
	ctx context.Context,
	q *sqlcgen.Queries,
	id sql.NullInt64,
	cache map[int64]*string,
) (*string, error) {
	if !id.Valid {
		return nil, nil
	}
	if cached, ok := cache[id.Int64]; ok {
		return cached, nil
	}
	colRow, err := q.GetCollectionByID(ctx, id.Int64)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			cache[id.Int64] = nil
			return nil, nil
		}
		return nil, fmt.Errorf("srs: resolve collection public id: %w", err)
	}
	pub := colRow.PublicID
	cache[id.Int64] = &pub
	return &pub, nil
}

func deriveLessonProgress(cards []sqlcgen.ListOwnSRSLessonSessionCardsRow) LessonProgress {
	var prog LessonProgress
	prog.TotalCards = len(cards)
	for _, c := range cards {
		prog.TotalAttempts += int(c.AttemptCount)
		if LessonCardStatus(c.Status) == LessonCardCleared {
			prog.ClearedCards++
			if c.WrongCount == 0 {
				prog.FirstTryCorrectCards++
			}
		} else {
			prog.RemainingCards++
		}
	}
	return prog
}

func mapLessonSessionSummary(
	row sqlcgen.SrsLessonSession,
	sourceCollectionPubID *string,
	entryCount int,
	progress LessonProgress,
) LessonSessionSummary {
	var completedAt *time.Time
	if row.CompletedAt.Valid {
		t := time.Unix(row.CompletedAt.Int64, 0).UTC()
		completedAt = &t
	}
	return LessonSessionSummary{
		ID:                 row.PublicID,
		Status:             LessonSessionStatus(row.Status),
		Phase:              LessonPhase(row.Phase),
		SourceCollectionID: sourceCollectionPubID,
		FacetBudget:        int(row.FacetBudget),
		Locale:             row.Locale,
		IntroIndex:         int(row.IntroIndex),
		EntryCount:         entryCount,
		Settings:           lessonSettingsFromRow(row),
		Progress:           progress,
		CreatedAt:          time.Unix(row.CreatedAt, 0).UTC(),
		UpdatedAt:          time.Unix(row.UpdatedAt, 0).UTC(),
		LastActivityAt:     time.Unix(row.LastActivityAt, 0).UTC(),
		CompletedAt:        completedAt,
		ExpiresAt:          time.Unix(row.ExpiresAt, 0).UTC(),
	}
}

func lessonTargetFacetRank(ct studycard.CardType) int {
	switch ct {
	case studycard.CardRadicalNaming:
		return 0
	case studycard.CardKanjiMeaning:
		return 1
	case studycard.CardKanjiReading:
		return 2
	case studycard.CardKanjiWriting:
		return 3
	case studycard.CardVocabMeaning:
		return 4
	case studycard.CardVocabReading:
		return 5
	default:
		return 99
	}
}

func buildLessonTargetFacets(
	cardRows []sqlcgen.ListOwnSRSLessonSessionCardsRow,
	entryCount int,
) map[int64][]LessonTargetFacet {
	out := make(map[int64][]LessonTargetFacet, entryCount)
	seen := make(map[int64]map[LessonTargetFacet]struct{}, entryCount)
	for _, cr := range cardRows {
		tf := LessonTargetFacet{
			CardType: studycard.CardType(cr.CardType),
			FacetKey: cr.FacetKey,
		}
		es := seen[cr.LessonEntryID]
		if es == nil {
			es = make(map[LessonTargetFacet]struct{})
			seen[cr.LessonEntryID] = es
		}
		if _, dup := es[tf]; dup {
			continue
		}
		es[tf] = struct{}{}
		out[cr.LessonEntryID] = append(out[cr.LessonEntryID], tf)
	}
	for id, facets := range out {
		slices.SortFunc(facets, func(a, b LessonTargetFacet) int {
			if c := cmp.Compare(lessonTargetFacetRank(a.CardType), lessonTargetFacetRank(b.CardType)); c != 0 {
				return c
			}
			return cmp.Compare(a.FacetKey, b.FacetKey)
		})
		out[id] = facets
	}
	return out
}

func loadLessonSessionDetail(
	ctx context.Context,
	q *sqlcgen.Queries,
	userID int64,
	row sqlcgen.SrsLessonSession,
	graduation *LessonGraduationResult,
) (LessonSessionDetail, error) {
	entryRows, err := q.ListOwnSRSLessonSessionEntries(ctx, sqlcgen.ListOwnSRSLessonSessionEntriesParams{
		SessionID: row.ID,
		UserID:    userID,
	})
	if err != nil {
		return LessonSessionDetail{}, fmt.Errorf("srs: list lesson session entries: %w", err)
	}
	cardRows, err := q.ListOwnSRSLessonSessionCards(ctx, sqlcgen.ListOwnSRSLessonSessionCardsParams{
		SessionID: row.ID,
		UserID:    userID,
	})
	if err != nil {
		return LessonSessionDetail{}, fmt.Errorf("srs: list lesson session cards: %w", err)
	}

	colPubCache := make(map[int64]*string)
	srcColPub, err := resolveCachedCollectionPublicID(ctx, q, row.SourceCollectionID, colPubCache)
	if err != nil {
		return LessonSessionDetail{}, err
	}

	summary := mapLessonSessionSummary(row, srcColPub, len(entryRows), deriveLessonProgress(cardRows))

	targetFacetsByEntryID := buildLessonTargetFacets(cardRows, len(entryRows))

	intros := make([]LessonEntryIntro, 0, len(entryRows))
	introEntryIDs := make([]int64, 0, len(entryRows))
	for _, er := range entryRows {
		kind := entryoverlay.EntryKind(er.EntryKind)
		payload, err := decodeIntroPayload(kind, int(er.PayloadVersion), []byte(er.IntroPayloadJson))
		if err != nil {
			return LessonSessionDetail{}, err
		}
		originPub, err := resolveCachedCollectionPublicID(ctx, q, er.OriginCollectionID, colPubCache)
		if err != nil {
			return LessonSessionDetail{}, err
		}
		facets := targetFacetsByEntryID[er.ID]
		if facets == nil {
			facets = make([]LessonTargetFacet, 0)
		}
		intros = append(intros, LessonEntryIntro{
			Position:           int(er.Position),
			EntryID:            er.EntryPublicID,
			EntryKind:          kind,
			OriginCollectionID: originPub,
			OriginLocale:       er.OriginLocale,
			TargetFacets:       facets,
			PayloadVersion:     int(er.PayloadVersion),
			Payload:            payload,
		})
		if er.EntryID.Valid {
			introEntryIDs = append(introEntryIDs, er.EntryID.Int64)
		} else {
			introEntryIDs = append(introEntryIDs, 0)
		}
	}
	if err := hydrateIntroUserOverlays(ctx, q, userID, introEntryIDs, intros); err != nil {
		return LessonSessionDetail{}, err
	}

	detail := LessonSessionDetail{
		LessonSessionSummary: summary,
		IntroEntries:         intros,
		UpcomingCards:        make([]LessonCard, 0),
		Graduation:           graduation,
	}
	if summary.Status != LessonSessionActive {
		return detail, nil
	}

	// cardRows are already ordered by queue_position ASC, id ASC.
	windowLimit := DefaultLessonLookahead + 1
	windowRows := make([]sqlcgen.ListOwnSRSLessonSessionCardsRow, 0, windowLimit)
	for _, cr := range cardRows {
		if LessonCardStatus(cr.Status) != LessonCardPending {
			continue
		}
		windowRows = append(windowRows, cr)
		if len(windowRows) >= windowLimit {
			break
		}
	}
	if len(windowRows) == 0 {
		return detail, nil
	}

	cardEntryIDs := make([]int64, len(windowRows))
	rawPayloads := make([]any, len(windowRows))
	for i, cr := range windowRows {
		ct := studycard.CardType(cr.CardType)
		payload, err := studycard.DecodeCardPayload(ct, int(cr.PayloadVersion), []byte(cr.PayloadJson))
		if err != nil {
			return LessonSessionDetail{}, err
		}
		rawPayloads[i] = payload
		if cr.EntryID.Valid {
			cardEntryIDs[i] = cr.EntryID.Int64
		}
	}
	hydratedPayloads, err := studycard.HydrateCardUserOverlays(ctx, q, userID, cardEntryIDs, rawPayloads)
	if err != nil {
		return LessonSessionDetail{}, err
	}

	cards := make([]LessonCard, len(windowRows))
	for i, cr := range windowRows {
		originPub, err := resolveCachedCollectionPublicID(ctx, q, cr.OriginCollectionID, colPubCache)
		if err != nil {
			return LessonSessionDetail{}, err
		}
		var lastOutcome *LessonOutcome
		if cr.LastOutcome.Valid {
			lo := LessonOutcome(cr.LastOutcome.String)
			lastOutcome = &lo
		}
		cards[i] = LessonCard{
			ID:                 cr.PublicID,
			LessonEntryID:      cr.LessonEntryID,
			CardType:           studycard.CardType(cr.CardType),
			FacetKey:           cr.FacetKey,
			EntryID:            cr.EntryPublicID,
			EntryKind:          entryoverlay.EntryKind(cr.EntryKind),
			OriginCollectionID: originPub,
			PayloadVersion:     int(cr.PayloadVersion),
			Payload:            hydratedPayloads[i],
			Status:             LessonCardStatus(cr.Status),
			AttemptCount:       int(cr.AttemptCount),
			WrongCount:         int(cr.WrongCount),
			LastOutcome:        lastOutcome,
			LastOverridden:     cr.LastOverridden != 0,
		}
	}
	head := cards[0]
	detail.CurrentCard = &head
	if len(cards) > 1 {
		detail.UpcomingCards = cards[1:]
	}
	return detail, nil
}
