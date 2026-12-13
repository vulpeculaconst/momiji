package collections

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
)

// CreateUnit creates a new ordered unit inside an existing root course.
func (s *Service) CreateUnit(ctx context.Context, actor authz.Principal, courseID string, input CreateUnitInput) (CollectionDetail, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return CollectionDetail{}, err
	}
	if !publicid.IsValid(courseID) {
		return CollectionDetail{}, ErrInvalidID
	}

	var detail CollectionDetail
	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		parent, _, access, err := resolveCollectionAccess(ctx, q, actor, courseID)
		if err != nil {
			return err
		}
		if err := authz.CanEditCollection(actor, access); err != nil {
			return err
		}
		if parent.Kind != string(authz.CollectionKindCourse) || parent.ParentCollectionID.Valid {
			return ErrUnitsCourseOnly
		}

		var issues []ValidationIssue
		title, tIssues := validateTitle(input.Title)
		issues = append(issues, tIssues...)
		desc, dIssues := validateDescription(input.Description)
		issues = append(issues, dIssues...)
		if len(issues) > 0 {
			return &ValidationError{Issues: issues}
		}

		unitCount, err := q.CountCourseUnits(ctx, parent.ID)
		if err != nil {
			return fmt.Errorf("collections: count course units: %w", err)
		}
		if unitCount >= MaxUnitsPerCourse {
			return ErrUnitsLimitReached
		}

		maxSort, err := q.GetMaxCourseUnitSortOrder(ctx, parent.ID)
		if err != nil {
			return fmt.Errorf("collections: get max course unit sort_order: %w", err)
		}

		pubID, err := publicid.New()
		if err != nil {
			return fmt.Errorf("collections: generate unit public id: %w", err)
		}
		nowUnix := s.nowFn().UTC().Unix()

		created, err := q.CreateCollectionUnit(ctx, sqlcgen.CreateCollectionUnitParams{
			PublicID:           pubID,
			OwnerUserID:        parent.OwnerUserID,
			ParentCollectionID: parent.ID,
			SortOrder:          maxSort + 1,
			Title:              title,
			Description:        desc,
			CreatedAt:          nowUnix,
			UpdatedAt:          nowUnix,
		})
		if err != nil {
			return fmt.Errorf("collections: insert course unit: %w", err)
		}

		if _, err := q.TouchCollectionUpdatedAt(ctx, sqlcgen.TouchCollectionUpdatedAtParams{
			UpdatedAt: nowUnix, ID: parent.ID,
		}); err != nil {
			return fmt.Errorf("collections: touch course updated_at: %w", err)
		}

		target, root, unitAccess, err := resolveCollectionAccess(ctx, q, actor, created.PublicID)
		if err != nil {
			return err
		}
		detail, err = s.hydrateDetail(ctx, q, actor, target, root, unitAccess)
		return err
	})
	if err != nil {
		return CollectionDetail{}, err
	}

	s.logger.InfoContext(ctx, "course unit created",
		slog.String("course_id", courseID),
		slog.String("unit_id", detail.ID),
	)
	return detail, nil
}

// ReorderUnits atomically reorders all units of a course to match unitIDs.
func (s *Service) ReorderUnits(ctx context.Context, actor authz.Principal, courseID string, unitIDs []string) (int, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return 0, err
	}
	if !publicid.IsValid(courseID) {
		return 0, ErrInvalidID
	}

	var total int
	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		parent, _, access, err := resolveCollectionAccess(ctx, q, actor, courseID)
		if err != nil {
			return err
		}
		if err := authz.CanEditCollection(actor, access); err != nil {
			return err
		}
		if parent.Kind != string(authz.CollectionKindCourse) || parent.ParentCollectionID.Valid {
			return ErrUnitsCourseOnly
		}
		if len(unitIDs) > MaxUnitsPerCourse {
			return ErrUnitsReorderMismatch
		}

		nowUnix := s.nowFn().UTC().Unix()
		total, err = reorderSortOrders(unitSortOrderOps(ctx, q, parent.ID, nowUnix), unitIDs, ErrUnitsReorderMismatch)
		if err != nil {
			return err
		}

		if _, err := q.TouchCollectionUpdatedAt(ctx, sqlcgen.TouchCollectionUpdatedAtParams{
			UpdatedAt: nowUnix, ID: parent.ID,
		}); err != nil {
			return fmt.Errorf("collections: touch course updated_at: %w", err)
		}
		return nil
	})
	if err != nil {
		return 0, err
	}

	s.logger.InfoContext(ctx, "course units reordered",
		slog.String("course_id", courseID),
		slog.Int("unit_count", total),
	)
	return total, nil
}
