package collections

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/identity"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
)

// ListMembers lists all explicit ReBAC members of a root collection (manager-only).
func (s *Service) ListMembers(ctx context.Context, actor authz.Principal, collectionID string) ([]CollectionMember, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return nil, err
	}
	if !publicid.IsValid(collectionID) {
		return nil, ErrInvalidID
	}

	rq := s.db.ReadQueries()
	res, err := resolveCollectionAccess(ctx, rq, actor, collectionID)
	if err != nil {
		return nil, err
	}
	if err := authz.CanManageCollectionMembers(actor, res.access); err != nil {
		return nil, err
	}

	rows, err := rq.ListCollectionMembers(ctx, res.target.ID)
	if err != nil {
		return nil, fmt.Errorf("collections: list members: %w", err)
	}
	out := make([]CollectionMember, 0, len(rows))
	for _, r := range rows {
		out = append(out, CollectionMember{
			UserID:      r.UserPublicID,
			Username:    r.Username,
			DisplayName: r.DisplayName,
			Role:        authz.CollectionMemberRole(r.Role),
			CreatedAt:   time.Unix(r.CreatedAt, 0).UTC(),
			UpdatedAt:   time.Unix(r.UpdatedAt, 0).UTC(),
		})
	}
	return out, nil
}

// AddMember grants viewer or editor access on a root collection by exact username.
func (s *Service) AddMember(ctx context.Context, actor authz.Principal, collectionID string, input AddMemberInput) (CollectionMember, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return CollectionMember{}, err
	}
	if !publicid.IsValid(collectionID) {
		return CollectionMember{}, ErrInvalidID
	}

	var out CollectionMember
	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		res, err := resolveCollectionAccess(ctx, q, actor, collectionID)
		if err != nil {
			return err
		}
		target := res.target
		if err := authz.CanManageCollectionMembers(actor, res.access); err != nil {
			return err
		}

		// Rate-limit share username lookups strictly after CanManageCollectionMembers and before DB lookup.
		if input.ShareRateLimitFn != nil {
			if err := input.ShareRateLimitFn(); err != nil {
				return err
			}
		}

		var issues []ValidationIssue
		role, rErr := authz.ParseCollectionMemberRole(strings.TrimSpace(input.Role))
		if rErr != nil {
			issues = append(issues, ValidationIssue{Field: "role", Code: "collection.member.invalid_role"})
		}
		_, usernameNorm, userIssue := identity.ValidateUsername(input.Username)
		if userIssue != nil {
			issues = append(issues, ValidationIssue{
				Field:  userIssue.Field,
				Code:   userIssue.Code,
				Params: userIssue.Params,
			})
		}
		if len(issues) > 0 {
			return &ValidationError{Issues: issues}
		}

		memberCount, err := q.CountCollectionMembers(ctx, target.ID)
		if err != nil {
			return fmt.Errorf("collections: count members: %w", err)
		}
		if memberCount >= MaxCollectionMembers {
			return ErrMembersLimitReached
		}

		userRow, err := q.GetUserSummaryByUsernameNorm(ctx, usernameNorm)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrMemberUserUnavailable
			}
			return fmt.Errorf("collections: lookup member by username: %w", err)
		}
		if userRow.DisabledAt.Valid {
			return ErrMemberUserUnavailable
		}
		if userRow.ID == target.OwnerUserID {
			return ErrCannotAddOwnerAsMember
		}

		if _, err := q.GetCollectionMemberRole(ctx, sqlcgen.GetCollectionMemberRoleParams{
			CollectionID: target.ID, UserID: userRow.ID,
		}); err == nil {
			return ErrMemberAlreadyExists
		} else if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("collections: check existing member: %w", err)
		}

		nowUnix := s.nowFn().UTC().Unix()
		var addedBy sql.NullInt64
		if actor.UserID.Valid() {
			addedBy = sql.NullInt64{Int64: actor.UserID.Int64(), Valid: true}
		}
		inserted, err := q.InsertCollectionMember(ctx, sqlcgen.InsertCollectionMemberParams{
			CollectionID:  target.ID,
			UserID:        userRow.ID,
			Role:          string(role),
			AddedByUserID: addedBy,
			CreatedAt:     nowUnix,
			UpdatedAt:     nowUnix,
		})
		if err != nil {
			return fmt.Errorf("collections: insert member: %w", err)
		}
		if _, err := q.TouchCollectionUpdatedAt(ctx, sqlcgen.TouchCollectionUpdatedAtParams{
			UpdatedAt: nowUnix, ID: target.ID,
		}); err != nil {
			return fmt.Errorf("collections: touch collection on member add: %w", err)
		}

		out = CollectionMember{
			UserID:      userRow.PublicID,
			Username:    userRow.Username,
			DisplayName: userRow.DisplayName,
			Role:        role,
			CreatedAt:   time.Unix(inserted.CreatedAt, 0).UTC(),
			UpdatedAt:   time.Unix(inserted.UpdatedAt, 0).UTC(),
		}
		return nil
	})
	if err != nil {
		return CollectionMember{}, err
	}

	s.logger.InfoContext(ctx, "collection member added",
		slog.String("collection_id", collectionID),
		slog.String("target_user_id", out.UserID),
		slog.String("role", string(out.Role)),
	)
	return out, nil
}

// PatchMemberRole updates an existing member's role on a root collection.
func (s *Service) PatchMemberRole(ctx context.Context, actor authz.Principal, collectionID, userPublicID, rawRole string) (CollectionMember, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return CollectionMember{}, err
	}
	if !publicid.IsValid(collectionID) || !publicid.IsValid(userPublicID) {
		return CollectionMember{}, ErrInvalidID
	}

	var out CollectionMember
	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		res, err := resolveCollectionAccess(ctx, q, actor, collectionID)
		if err != nil {
			return err
		}
		target := res.target
		if err := authz.CanManageCollectionMembers(actor, res.access); err != nil {
			return err
		}

		role, rErr := authz.ParseCollectionMemberRole(strings.TrimSpace(rawRole))
		if rErr != nil {
			return &ValidationError{
				Issues: []ValidationIssue{{Field: "role", Code: "collection.member.invalid_role"}},
			}
		}

		userRow, err := q.GetUserSummaryByPublicID(ctx, userPublicID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrMemberNotFound
			}
			return fmt.Errorf("collections: get user by public id: %w", err)
		}

		nowUnix := s.nowFn().UTC().Unix()
		affected, err := q.UpdateCollectionMemberRole(ctx, sqlcgen.UpdateCollectionMemberRoleParams{
			Role:         string(role),
			UpdatedAt:    nowUnix,
			CollectionID: target.ID,
			UserID:       userRow.ID,
		})
		if err != nil {
			return fmt.Errorf("collections: update member role: %w", err)
		}
		if affected == 0 {
			return ErrMemberNotFound
		}

		if _, err := q.TouchCollectionUpdatedAt(ctx, sqlcgen.TouchCollectionUpdatedAtParams{
			UpdatedAt: nowUnix, ID: target.ID,
		}); err != nil {
			return fmt.Errorf("collections: touch collection on member patch: %w", err)
		}

		members, err := q.ListCollectionMembers(ctx, target.ID)
		if err != nil {
			return fmt.Errorf("collections: reload member: %w", err)
		}
		for _, m := range members {
			if m.UserID == userRow.ID {
				out = CollectionMember{
					UserID:      m.UserPublicID,
					Username:    m.Username,
					DisplayName: m.DisplayName,
					Role:        authz.CollectionMemberRole(m.Role),
					CreatedAt:   time.Unix(m.CreatedAt, 0).UTC(),
					UpdatedAt:   time.Unix(m.UpdatedAt, 0).UTC(),
				}
				return nil
			}
		}
		return ErrMemberNotFound
	})
	if err != nil {
		return CollectionMember{}, err
	}

	s.logger.InfoContext(ctx, "collection member role updated",
		slog.String("collection_id", collectionID),
		slog.String("target_user_id", userPublicID),
		slog.String("role", string(out.Role)),
	)
	return out, nil
}

// RemoveMember removes a member (manager action or self-leave) and prunes private subscriptions.
func (s *Service) RemoveMember(ctx context.Context, actor authz.Principal, collectionID, userPublicID string) error {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return err
	}
	if !publicid.IsValid(collectionID) || !publicid.IsValid(userPublicID) {
		return ErrInvalidID
	}

	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		res, err := resolveCollectionAccess(ctx, q, actor, collectionID)
		if err != nil {
			return err
		}
		target := res.target
		access := res.access

		if !actor.IsSystem && actor.PublicID != "" && userPublicID == actor.PublicID {
			if err := authz.CanLeaveCollection(actor, access); err != nil {
				return err
			}
		} else {
			if err := authz.CanManageCollectionMembers(actor, access); err != nil {
				return err
			}
		}

		userRow, err := q.GetUserSummaryByPublicID(ctx, userPublicID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrMemberNotFound
			}
			return fmt.Errorf("collections: get user by public id: %w", err)
		}

		affected, err := q.DeleteCollectionMember(ctx, sqlcgen.DeleteCollectionMemberParams{
			CollectionID: target.ID, UserID: userRow.ID,
		})
		if err != nil {
			return fmt.Errorf("collections: delete member: %w", err)
		}
		if affected == 0 {
			return ErrMemberNotFound
		}

		if access.Visibility == authz.VisibilityPrivate {
			if _, err := q.DeleteCollectionSubscriptionForUser(ctx, sqlcgen.DeleteCollectionSubscriptionForUserParams{
				UserID: userRow.ID, CollectionID: target.ID,
			}); err != nil {
				return fmt.Errorf("collections: delete private member subscription: %w", err)
			}
		}

		nowUnix := s.nowFn().UTC().Unix()
		if _, err := q.TouchCollectionUpdatedAt(ctx, sqlcgen.TouchCollectionUpdatedAtParams{
			UpdatedAt: nowUnix, ID: target.ID,
		}); err != nil {
			return fmt.Errorf("collections: touch collection on member delete: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}

	s.logger.InfoContext(ctx, "collection member removed",
		slog.String("collection_id", collectionID),
		slog.String("target_user_id", userPublicID),
	)
	return nil
}
