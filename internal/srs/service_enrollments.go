package srs

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/internal/studycard"
)

// ListEnrollments returns all of actor's enrolled root decks. If access to a
// deck has been revoked, its Title is redacted and Accessible is set to false
// so learners can still inspect and remove the enrollment cleanly.
func (s *Service) ListEnrollments(ctx context.Context, actor authz.Principal) ([]DeckEnrollment, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return nil, err
	}
	userID := actor.UserID.Int64()
	var out []DeckEnrollment

	err := s.db.ReadTx(ctx, func(q *sqlcgen.Queries) error {
		settings, err := s.loadUserSettings(ctx, q, userID)
		if err != nil {
			return err
		}
		rows, err := q.ListOwnSRSEnrollments(ctx, userID)
		if err != nil {
			return fmt.Errorf("srs: list enrollments: %w", err)
		}
		out = make([]DeckEnrollment, 0, len(rows))
		if len(rows) == 0 {
			return nil
		}

		rootIDs := make([]int64, len(rows))
		for i, r := range rows {
			rootIDs[i] = r.RootCollectionID
		}
		cardTypesByRoot, err := loadEnrollmentCardTypesByRootIDs(ctx, q, userID, rootIDs)
		if err != nil {
			return err
		}

		for _, row := range rows {
			accessible, colMeta, err := checkProjectedRootCollectionAccess(ctx, q, actor, projectedFromListEnrollment(row))
			if err != nil {
				return err
			}

			var title, primaryLocale string
			var enabledLocales []string
			if accessible {
				title = colMeta.Title
				primaryLocale = colMeta.PrimaryLocale
				enabledLocales = colMeta.EnabledLocales
			} else {
				enabledLocales = make([]string, 0)
			}

			override := row.OverrideCardTypes != 0
			var overrideTypes []studycard.CardType
			if override {
				overrideTypes = cardTypesByRoot[row.RootCollectionID]
			}

			out = append(out, DeckEnrollment{
				RootCollectionID:    row.RootCollectionPublicID,
				Title:               title,
				Accessible:          accessible,
				PrimaryLocale:       primaryLocale,
				EnabledLocales:      enabledLocales,
				Status:              EnrollmentStatus(row.Status),
				Priority:            int(row.Priority),
				OverrideCardTypes:   override,
				EnabledCardTypes:    overrideTypes,
				EffectiveCardTypes:  resolveEffectiveCardTypes(settings, override, overrideTypes),
				DailyNewFacetsLimit: studycard.NullInt64ToPtr(row.DailyNewFacetsLimit),
				LocaleOverride:      studycard.NullStringToPtr(row.LocaleOverride),
				CreatedAt:           time.Unix(row.CreatedAt, 0).UTC(),
				UpdatedAt:           time.Unix(row.UpdatedAt, 0).UTC(),
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// UpsertEnrollment performs an idempotent full-replace PUT of an enrollment for
// an accessible root collection. Non-root collections return ErrDeckNotRoot;
// unauthorized private collections return authz.ErrNotFound.
func (s *Service) UpsertEnrollment(
	ctx context.Context,
	actor authz.Principal,
	collectionPublicID string,
	input UpsertEnrollmentInput,
) (DeckEnrollment, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return DeckEnrollment{}, err
	}

	var issues []ValidationIssue
	status := input.Status
	if status == "" {
		status = EnrollmentActive
	} else if !status.Valid() {
		issues = append(issues, ValidationIssue{
			Field:  "status",
			Code:   "srs.enrollment.invalid_status",
			Params: map[string]any{"value": string(status)},
		})
	}
	if input.Priority != nil && (*input.Priority < 0 || *input.Priority > MaxEnrollmentPriority) {
		issues = append(issues, ValidationIssue{
			Field:  "priority",
			Code:   "srs.enrollment.out_of_range",
			Params: map[string]any{"min": 0, "max": MaxEnrollmentPriority},
		})
	}
	if input.DailyNewFacetsLimit != nil && (*input.DailyNewFacetsLimit < 0 || *input.DailyNewFacetsLimit > MaxDailyNewFacetsLimit) {
		issues = append(issues, ValidationIssue{
			Field:  "dailyNewFacetsLimit",
			Code:   "srs.enrollment.out_of_range",
			Params: map[string]any{"min": 0, "max": MaxDailyNewFacetsLimit},
		})
	}
	var normalizedLocale *string
	if input.LocaleOverride != nil {
		loc, locIssue := normalizeAndValidateLocaleOverride(*input.LocaleOverride)
		if locIssue != nil {
			issues = append(issues, *locIssue)
		} else {
			normalizedLocale = &loc
		}
	}
	var normalizedCardTypes []studycard.CardType
	if input.OverrideCardTypes {
		ct, ctIssues := normalizeAndValidateCardTypes(input.EnabledCardTypes, "enabledCardTypes")
		issues = append(issues, ctIssues...)
		normalizedCardTypes = ct
	} else if len(input.EnabledCardTypes) > 0 {
		issues = append(issues, ValidationIssue{
			Field: "enabledCardTypes",
			Code:  "srs.enrollment.override_required",
		})
	}
	if len(issues) > 0 {
		return DeckEnrollment{}, newValidationError(issues...)
	}

	userID := actor.UserID.Int64()
	nowUnix := s.now().Unix()
	var result DeckEnrollment

	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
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
		if colRow.ParentCollectionID.Valid {
			return ErrDeckNotRoot
		}

		existing, err := q.GetOwnSRSEnrollment(ctx, sqlcgen.GetOwnSRSEnrollmentParams{
			UserID:           userID,
			RootCollectionID: colRow.ID,
		})
		hasExisting := err == nil
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("srs: get enrollment: %w", err)
		}

		var priority int64
		switch {
		case input.Priority != nil:
			priority = int64(*input.Priority)
		case hasExisting:
			priority = existing.Priority
		default:
			maxP, err := q.GetMaxOwnSRSEnrollmentPriority(ctx, userID)
			if err != nil {
				return fmt.Errorf("srs: get max enrollment priority: %w", err)
			}
			if maxP < MaxEnrollmentPriority {
				priority = maxP + 1
			} else {
				priority = MaxEnrollmentPriority
			}
		}

		createdAt := nowUnix
		if hasExisting {
			createdAt = existing.CreatedAt
		}

		// Delete child card-type rows BEFORE flipping override_card_types from 1 -> 0
		// so the composite foreign key constraint is never violated.
		if !input.OverrideCardTypes {
			if _, err := q.DeleteOwnSRSEnrollmentCardTypes(ctx, sqlcgen.DeleteOwnSRSEnrollmentCardTypesParams{
				UserID:           userID,
				RootCollectionID: colRow.ID,
			}); err != nil {
				return fmt.Errorf("srs: delete enrollment card types: %w", err)
			}
		}

		saved, err := q.UpsertOwnSRSEnrollment(ctx, sqlcgen.UpsertOwnSRSEnrollmentParams{
			UserID:              userID,
			RootCollectionID:    colRow.ID,
			Status:              string(status),
			Priority:            priority,
			OverrideCardTypes:   boolToInt64(input.OverrideCardTypes),
			DailyNewFacetsLimit: ptrIntToNullInt64(input.DailyNewFacetsLimit),
			LocaleOverride:      ptrStringToNullString(normalizedLocale),
			CreatedAt:           createdAt,
			UpdatedAt:           nowUnix,
		})
		if err != nil {
			return fmt.Errorf("srs: upsert enrollment: %w", err)
		}

		if input.OverrideCardTypes {
			if _, err := q.DeleteOwnSRSEnrollmentCardTypes(ctx, sqlcgen.DeleteOwnSRSEnrollmentCardTypesParams{
				UserID:           userID,
				RootCollectionID: colRow.ID,
			}); err != nil {
				return fmt.Errorf("srs: clear enrollment card types: %w", err)
			}
			for _, ct := range normalizedCardTypes {
				if err := q.InsertOwnSRSEnrollmentCardType(ctx, sqlcgen.InsertOwnSRSEnrollmentCardTypeParams{
					UserID:           userID,
					RootCollectionID: colRow.ID,
					CardType:         string(ct),
				}); err != nil {
					return fmt.Errorf("srs: insert enrollment card type: %w", err)
				}
			}
		}

		settings, err := s.loadUserSettings(ctx, q, userID)
		if err != nil {
			return err
		}

		var overrideTypes []studycard.CardType
		if input.OverrideCardTypes {
			overrideTypes = slices.Clone(normalizedCardTypes)
			slices.Sort(overrideTypes)
		}

		result = DeckEnrollment{
			RootCollectionID:    colCtx.TargetPublicID,
			Title:               colCtx.TargetTitle,
			Accessible:          true,
			PrimaryLocale:       colCtx.PrimaryLocale,
			EnabledLocales:      slices.Clone(colCtx.EnabledLocales),
			Status:              EnrollmentStatus(saved.Status),
			Priority:            int(saved.Priority),
			OverrideCardTypes:   saved.OverrideCardTypes != 0,
			EnabledCardTypes:    overrideTypes,
			EffectiveCardTypes:  resolveEffectiveCardTypes(settings, saved.OverrideCardTypes != 0, overrideTypes),
			DailyNewFacetsLimit: studycard.NullInt64ToPtr(saved.DailyNewFacetsLimit),
			LocaleOverride:      studycard.NullStringToPtr(saved.LocaleOverride),
			CreatedAt:           time.Unix(saved.CreatedAt, 0).UTC(),
			UpdatedAt:           time.Unix(saved.UpdatedAt, 0).UTC(),
		}
		return nil
	})
	if err != nil {
		return DeckEnrollment{}, err
	}

	s.log(ctx, slog.LevelInfo, "upserted srs deck enrollment",
		slog.String("collection_id", result.RootCollectionID),
		slog.String("status", string(result.Status)),
	)
	return result, nil
}

// PatchEnrollment applies a partial update to an existing deck enrollment.
// Returns ErrEnrollmentNotFound when the user is not enrolled in the deck.
func (s *Service) PatchEnrollment(
	ctx context.Context,
	actor authz.Principal,
	collectionPublicID string,
	input PatchEnrollmentInput,
) (DeckEnrollment, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return DeckEnrollment{}, err
	}

	var issues []ValidationIssue
	if input.Status.Set {
		if input.Status.Null || !input.Status.Value.Valid() {
			issues = append(issues, ValidationIssue{
				Field: "status",
				Code:  "srs.enrollment.invalid_status",
			})
		}
	}
	if input.Priority.Set {
		if input.Priority.Null || input.Priority.Value < 0 || input.Priority.Value > MaxEnrollmentPriority {
			issues = append(issues, ValidationIssue{
				Field:  "priority",
				Code:   "srs.enrollment.out_of_range",
				Params: map[string]any{"min": 0, "max": MaxEnrollmentPriority},
			})
		}
	}
	if input.OverrideCardTypes.Set && input.OverrideCardTypes.Null {
		issues = append(issues, ValidationIssue{
			Field: "overrideCardTypes",
			Code:  "validation.not_null",
		})
	}
	var normalizedCardTypes []studycard.CardType
	if input.EnabledCardTypes.Set {
		if input.EnabledCardTypes.Null {
			if input.OverrideCardTypes.Set && !input.OverrideCardTypes.Null && input.OverrideCardTypes.Value {
				issues = append(issues, ValidationIssue{
					Field: "enabledCardTypes",
					Code:  "validation.not_null",
				})
			}
		} else {
			ct, ctIssues := normalizeAndValidateCardTypes(input.EnabledCardTypes.Value, "enabledCardTypes")
			issues = append(issues, ctIssues...)
			normalizedCardTypes = ct
		}
	}
	if input.DailyNewFacetsLimit.Set && !input.DailyNewFacetsLimit.Null {
		v := input.DailyNewFacetsLimit.Value
		if v < 0 || v > MaxDailyNewFacetsLimit {
			issues = append(issues, ValidationIssue{
				Field:  "dailyNewFacetsLimit",
				Code:   "srs.enrollment.out_of_range",
				Params: map[string]any{"min": 0, "max": MaxDailyNewFacetsLimit},
			})
		}
	}
	var normalizedLocale *string
	if input.LocaleOverride.Set && !input.LocaleOverride.Null {
		loc, locIssue := normalizeAndValidateLocaleOverride(input.LocaleOverride.Value)
		if locIssue != nil {
			issues = append(issues, *locIssue)
		} else {
			normalizedLocale = &loc
		}
	}
	if len(issues) > 0 {
		return DeckEnrollment{}, newValidationError(issues...)
	}

	userID := actor.UserID.Int64()
	nowUnix := s.now().Unix()
	var result DeckEnrollment

	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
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
		if colRow.ParentCollectionID.Valid {
			return ErrDeckNotRoot
		}

		existing, err := q.GetOwnSRSEnrollment(ctx, sqlcgen.GetOwnSRSEnrollmentParams{
			UserID:           userID,
			RootCollectionID: colRow.ID,
		})
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrEnrollmentNotFound
			}
			return fmt.Errorf("srs: get enrollment: %w", err)
		}

		existingRawTypes, err := q.ListOwnSRSEnrollmentCardTypes(ctx, sqlcgen.ListOwnSRSEnrollmentCardTypesParams{
			UserID:           userID,
			RootCollectionID: colRow.ID,
		})
		if err != nil {
			return fmt.Errorf("srs: list enrollment card types: %w", err)
		}
		mergedCardTypes := make([]studycard.CardType, 0, len(existingRawTypes))
		for _, raw := range existingRawTypes {
			mergedCardTypes = append(mergedCardTypes, studycard.CardType(raw))
		}

		mergedStatus := EnrollmentStatus(existing.Status)
		if input.Status.Set {
			mergedStatus = input.Status.Value
		}
		mergedPriority := existing.Priority
		if input.Priority.Set {
			mergedPriority = int64(input.Priority.Value)
		}
		mergedOverride := existing.OverrideCardTypes != 0
		if input.OverrideCardTypes.Set {
			mergedOverride = input.OverrideCardTypes.Value
		}
		if input.EnabledCardTypes.Set {
			if input.EnabledCardTypes.Null {
				mergedOverride = false
				mergedCardTypes = nil
			} else {
				mergedCardTypes = normalizedCardTypes
			}
		}
		if mergedOverride && len(mergedCardTypes) == 0 {
			return newValidationError(ValidationIssue{
				Field: "enabledCardTypes",
				Code:  "srs.card_types.empty",
			})
		}
		if !mergedOverride {
			mergedCardTypes = nil
		}

		mergedDailyLimit := existing.DailyNewFacetsLimit
		if input.DailyNewFacetsLimit.Set {
			if input.DailyNewFacetsLimit.Null {
				mergedDailyLimit = sql.NullInt64{}
			} else {
				mergedDailyLimit = sql.NullInt64{Int64: int64(input.DailyNewFacetsLimit.Value), Valid: true}
			}
		}

		mergedLocale := existing.LocaleOverride
		if input.LocaleOverride.Set {
			if input.LocaleOverride.Null {
				mergedLocale = sql.NullString{}
			} else {
				mergedLocale = sql.NullString{String: *normalizedLocale, Valid: true}
			}
		}

		// Delete child rows BEFORE flipping override_card_types 1 -> 0 to satisfy composite FK.
		if !mergedOverride {
			if _, err := q.DeleteOwnSRSEnrollmentCardTypes(ctx, sqlcgen.DeleteOwnSRSEnrollmentCardTypesParams{
				UserID:           userID,
				RootCollectionID: colRow.ID,
			}); err != nil {
				return fmt.Errorf("srs: delete enrollment card types: %w", err)
			}
		}

		if _, err := q.UpdateOwnSRSEnrollment(ctx, sqlcgen.UpdateOwnSRSEnrollmentParams{
			Status:              string(mergedStatus),
			Priority:            mergedPriority,
			OverrideCardTypes:   boolToInt64(mergedOverride),
			DailyNewFacetsLimit: mergedDailyLimit,
			LocaleOverride:      mergedLocale,
			UpdatedAt:           nowUnix,
			UserID:              userID,
			RootCollectionID:    colRow.ID,
		}); err != nil {
			return fmt.Errorf("srs: update enrollment: %w", err)
		}

		if mergedOverride && input.EnabledCardTypes.Set {
			if _, err := q.DeleteOwnSRSEnrollmentCardTypes(ctx, sqlcgen.DeleteOwnSRSEnrollmentCardTypesParams{
				UserID:           userID,
				RootCollectionID: colRow.ID,
			}); err != nil {
				return fmt.Errorf("srs: clear enrollment card types: %w", err)
			}
			for _, ct := range mergedCardTypes {
				if err := q.InsertOwnSRSEnrollmentCardType(ctx, sqlcgen.InsertOwnSRSEnrollmentCardTypeParams{
					UserID:           userID,
					RootCollectionID: colRow.ID,
					CardType:         string(ct),
				}); err != nil {
					return fmt.Errorf("srs: insert enrollment card type: %w", err)
				}
			}
		}

		settings, err := s.loadUserSettings(ctx, q, userID)
		if err != nil {
			return err
		}

		var overrideTypes []studycard.CardType
		if mergedOverride {
			overrideTypes = slices.Clone(mergedCardTypes)
			slices.Sort(overrideTypes)
		}

		result = DeckEnrollment{
			RootCollectionID:    colCtx.TargetPublicID,
			Title:               colCtx.TargetTitle,
			Accessible:          true,
			PrimaryLocale:       colCtx.PrimaryLocale,
			EnabledLocales:      slices.Clone(colCtx.EnabledLocales),
			Status:              mergedStatus,
			Priority:            int(mergedPriority),
			OverrideCardTypes:   mergedOverride,
			EnabledCardTypes:    overrideTypes,
			EffectiveCardTypes:  resolveEffectiveCardTypes(settings, mergedOverride, overrideTypes),
			DailyNewFacetsLimit: studycard.NullInt64ToPtr(mergedDailyLimit),
			LocaleOverride:      studycard.NullStringToPtr(mergedLocale),
			CreatedAt:           time.Unix(existing.CreatedAt, 0).UTC(),
			UpdatedAt:           time.Unix(nowUnix, 0).UTC(),
		}
		return nil
	})
	if err != nil {
		return DeckEnrollment{}, err
	}

	s.log(ctx, slog.LevelInfo, "patched srs deck enrollment",
		slog.String("collection_id", result.RootCollectionID),
		slog.String("status", string(result.Status)),
	)
	return result, nil
}

// DeleteEnrollment removes actor's enrollment for collectionPublicID (even if
// deck access has since been revoked). When suspendUnique is true, active
// graduated cards whose entries appear in this deck tree and in no other active
// accessible enrolled deck tree are suspended atomically.
func (s *Service) DeleteEnrollment(ctx context.Context, actor authz.Principal, collectionPublicID string, suspendUnique bool) error {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return err
	}
	userID := actor.UserID.Int64()
	nowUnix := s.now().Unix()
	var suspendedCount int64

	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		colRow, err := q.GetCollectionByPublicID(ctx, collectionPublicID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrEnrollmentNotFound
			}
			return fmt.Errorf("srs: get collection by public id: %w", err)
		}
		enr, err := q.GetOwnSRSEnrollment(ctx, sqlcgen.GetOwnSRSEnrollmentParams{
			UserID:           userID,
			RootCollectionID: colRow.ID,
		})
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrEnrollmentNotFound
			}
			return fmt.Errorf("srs: get enrollment: %w", err)
		}

		if suspendUnique {
			// Guard against probing a revoked private deck's live subtree membership.
			accessible, err := canViewProjectedRootCollection(actor, projectedFromGetEnrollment(enr))
			if err != nil {
				return err
			}
			if !accessible {
				return authz.ErrForbidden
			}
			targetEntryIDs, err := collectSubtreeEntryIDSet(ctx, q, colRow.ID)
			if err != nil {
				return err
			}
			if len(targetEntryIDs) > 0 {
				otherEntryIDs, err := collectOtherActiveAccessibleEntryIDSet(ctx, q, actor, colRow.ID)
				if err != nil {
					return err
				}
				uniqueIDs := make([]int64, 0, len(targetEntryIDs))
				for eid := range targetEntryIDs {
					if _, shared := otherEntryIDs[eid]; !shared {
						uniqueIDs = append(uniqueIDs, eid)
					}
				}
				for chunk := range slices.Chunk(uniqueIDs, sqlBatchChunkSize) {
					n, err := q.SuspendOwnUniqueSRSCardsByEntryIDs(ctx, sqlcgen.SuspendOwnUniqueSRSCardsByEntryIDsParams{
						UpdatedAt: nowUnix,
						UserID:    userID,
						EntryIds:  chunk,
					})
					if err != nil {
						return fmt.Errorf("srs: suspend unique cards: %w", err)
					}
					suspendedCount += n
				}
			}
		}

		if _, err := q.DeleteOwnSRSEnrollment(ctx, sqlcgen.DeleteOwnSRSEnrollmentParams{
			UserID:           userID,
			RootCollectionID: colRow.ID,
		}); err != nil {
			return fmt.Errorf("srs: delete enrollment: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}

	s.log(ctx, slog.LevelInfo, "deleted srs deck enrollment",
		slog.String("collection_id", collectionPublicID),
		slog.Bool("suspend_unique", suspendUnique),
		slog.Int64("suspended_cards", suspendedCount),
	)
	return nil
}

type rootCollectionMeta struct {
	ID             int64
	PublicID       string
	Title          string
	PrimaryLocale  string
	EnabledLocales []string
}

type projectedRootCollection struct {
	ID                 int64
	PublicID           string
	Title              string
	PrimaryLocale      sql.NullString
	Visibility         sql.NullString
	OwnerUserID        int64
	ParentCollectionID sql.NullInt64
	MemberRole         string
}

func projectedFromListEnrollment(row sqlcgen.ListOwnSRSEnrollmentsRow) projectedRootCollection {
	return projectedRootCollection{
		ID:                 row.RootCollectionID,
		PublicID:           row.RootCollectionPublicID,
		Title:              row.RootCollectionTitle,
		PrimaryLocale:      row.RootCollectionPrimaryLocale,
		Visibility:         row.RootCollectionVisibility,
		OwnerUserID:        row.OwnerUserID,
		ParentCollectionID: row.ParentCollectionID,
		MemberRole:         row.MemberRole,
	}
}

func projectedFromGetEnrollment(row sqlcgen.GetOwnSRSEnrollmentRow) projectedRootCollection {
	return projectedRootCollection{
		ID:                 row.RootCollectionID,
		PublicID:           row.RootCollectionPublicID,
		Title:              row.RootCollectionTitle,
		PrimaryLocale:      row.RootCollectionPrimaryLocale,
		Visibility:         row.RootCollectionVisibility,
		OwnerUserID:        row.OwnerUserID,
		ParentCollectionID: row.ParentCollectionID,
		MemberRole:         row.MemberRole,
	}
}

func canViewProjectedRootCollection(actor authz.Principal, proj projectedRootCollection) (bool, error) {
	if proj.ParentCollectionID.Valid {
		return false, nil
	}
	ownerUID, err := db.NewUserID(proj.OwnerUserID)
	if err != nil {
		return false, fmt.Errorf("srs: invalid collection owner user id: %w", err)
	}
	memberRole := authz.CollectionRoleNone
	if proj.MemberRole != "" {
		memberRole = authz.CollectionMemberRole(proj.MemberRole)
	}
	access := authz.ResolveEffectiveRoot(authz.CollectionNode{
		OwnerUserID: ownerUID,
		Kind:        authz.CollectionKindDeck,
		Visibility:  authz.CollectionVisibility(proj.Visibility.String),
	}, nil, memberRole)
	return authz.CanViewCollection(actor, access) == nil, nil
}

func checkProjectedRootCollectionAccess(
	ctx context.Context,
	q *sqlcgen.Queries,
	actor authz.Principal,
	proj projectedRootCollection,
) (bool, rootCollectionMeta, error) {
	accessible, err := canViewProjectedRootCollection(actor, proj)
	if err != nil || !accessible {
		return false, rootCollectionMeta{}, err
	}
	locales, err := q.ListCollectionLocales(ctx, proj.ID)
	if err != nil {
		return false, rootCollectionMeta{}, fmt.Errorf("srs: list collection locales: %w", err)
	}
	primaryLocale := proj.PrimaryLocale.String
	if primaryLocale == "" {
		primaryLocale = "en"
	}
	if len(locales) == 0 {
		locales = []string{primaryLocale}
	}
	return true, rootCollectionMeta{
		ID:             proj.ID,
		PublicID:       proj.PublicID,
		Title:          proj.Title,
		PrimaryLocale:  primaryLocale,
		EnabledLocales: locales,
	}, nil
}

func checkRootCollectionAccess(
	ctx context.Context,
	q *sqlcgen.Queries,
	actor authz.Principal,
	rootID int64,
) (bool, rootCollectionMeta, error) {
	colRow, err := q.GetCollectionByID(ctx, rootID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, rootCollectionMeta{}, nil
		}
		return false, rootCollectionMeta{}, fmt.Errorf("srs: get root collection: %w", err)
	}
	if colRow.ParentCollectionID.Valid {
		return false, rootCollectionMeta{}, nil
	}
	ownerUID, err := db.NewUserID(colRow.OwnerUserID)
	if err != nil {
		return false, rootCollectionMeta{}, fmt.Errorf("srs: invalid collection owner user id: %w", err)
	}
	memberRole := authz.CollectionRoleNone
	if actor.UserID.Valid() {
		roleStr, err := q.GetCollectionMemberRole(ctx, sqlcgen.GetCollectionMemberRoleParams{
			CollectionID: rootID,
			UserID:       actor.UserID.Int64(),
		})
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return false, rootCollectionMeta{}, fmt.Errorf("srs: get collection member role: %w", err)
		}
		if err == nil {
			memberRole = authz.CollectionMemberRole(roleStr)
		}
	}
	access := authz.ResolveEffectiveRoot(authz.CollectionNode{
		OwnerUserID: ownerUID,
		Kind:        authz.CollectionKindDeck,
		Visibility:  authz.CollectionVisibility(colRow.Visibility.String),
	}, nil, memberRole)
	if canView := authz.CanViewCollection(actor, access) == nil; !canView {
		return false, rootCollectionMeta{}, nil
	}

	locales, err := q.ListCollectionLocales(ctx, rootID)
	if err != nil {
		return false, rootCollectionMeta{}, fmt.Errorf("srs: list collection locales: %w", err)
	}
	primaryLocale := colRow.PrimaryLocale.String
	if primaryLocale == "" {
		primaryLocale = "en"
	}
	if len(locales) == 0 {
		locales = []string{primaryLocale}
	}
	return true, rootCollectionMeta{
		ID:             colRow.ID,
		PublicID:       colRow.PublicID,
		Title:          colRow.Title,
		PrimaryLocale:  primaryLocale,
		EnabledLocales: locales,
	}, nil
}

func loadEnrollmentCardTypesByRootIDs(
	ctx context.Context,
	q *sqlcgen.Queries,
	userID int64,
	rootIDs []int64,
) (map[int64][]studycard.CardType, error) {
	out := make(map[int64][]studycard.CardType, len(rootIDs))
	for chunk := range slices.Chunk(rootIDs, sqlBatchChunkSize) {
		rows, err := q.ListOwnSRSEnrollmentCardTypesByRootIDs(ctx, sqlcgen.ListOwnSRSEnrollmentCardTypesByRootIDsParams{
			UserID:            userID,
			RootCollectionIds: chunk,
		})
		if err != nil {
			return nil, fmt.Errorf("srs: list enrollment card types: %w", err)
		}
		for _, row := range rows {
			out[row.RootCollectionID] = append(out[row.RootCollectionID], studycard.CardType(row.CardType))
		}
	}
	return out, nil
}

func collectSubtreeEntryIDSet(ctx context.Context, q *sqlcgen.Queries, rootID int64) (map[int64]struct{}, error) {
	rows, err := q.ListCollectionSubtree(ctx, rootID)
	if err != nil {
		return nil, fmt.Errorf("srs: list collection subtree: %w", err)
	}
	colIDs := make([]int64, 0, max(1, len(rows)))
	if len(rows) == 0 {
		colIDs = append(colIDs, rootID)
	} else {
		for _, r := range rows {
			colIDs = append(colIDs, r.ID)
		}
	}
	out := make(map[int64]struct{})
	for chunk := range slices.Chunk(colIDs, sqlBatchChunkSize) {
		items, err := q.ListCollectionItemsByCollectionIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("srs: list subtree collection items: %w", err)
		}
		for _, item := range items {
			out[item.EntryID] = struct{}{}
		}
	}
	return out, nil
}

func collectOtherActiveAccessibleEntryIDSet(
	ctx context.Context,
	q *sqlcgen.Queries,
	actor authz.Principal,
	excludeRootID int64,
) (map[int64]struct{}, error) {
	enrollments, err := q.ListOwnSRSEnrollments(ctx, actor.UserID.Int64())
	if err != nil {
		return nil, fmt.Errorf("srs: list enrollments: %w", err)
	}
	otherEntryIDs := make(map[int64]struct{})
	for _, enr := range enrollments {
		if enr.RootCollectionID == excludeRootID || EnrollmentStatus(enr.Status) != EnrollmentActive {
			continue
		}
		accessible, err := canViewProjectedRootCollection(actor, projectedFromListEnrollment(enr))
		if err != nil {
			return nil, err
		}
		if !accessible {
			continue
		}
		entrySet, err := collectSubtreeEntryIDSet(ctx, q, enr.RootCollectionID)
		if err != nil {
			return nil, err
		}
		for eid := range entrySet {
			otherEntryIDs[eid] = struct{}{}
		}
	}
	return otherEntryIDs, nil
}

func normalizeAndValidateLocaleOverride(raw string) (string, *ValidationIssue) {
	loc := strings.ToLower(strings.TrimSpace(raw))
	if loc == "" || len(loc) < 2 || len(loc) > MaxLocaleOverrideLength || !entryoverlay.SupportedLocale(loc) {
		return "", &ValidationIssue{
			Field:  "localeOverride",
			Code:   "srs.enrollment.invalid_locale",
			Params: map[string]any{"value": raw},
		}
	}
	return loc, nil
}

func ptrIntToNullInt64(p *int) sql.NullInt64 {
	if p == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: int64(*p), Valid: true}
}

func ptrStringToNullString(p *string) sql.NullString {
	if p == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *p, Valid: true}
}
