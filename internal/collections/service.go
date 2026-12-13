package collections

import (
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/identity"
	"github.com/vulpeculaconst/momiji/internal/server"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
)

const cursorVersion = "v1"

// Service implements domain logic, effective-root ReBAC enforcement, and SQLite
// persistence for unified collections, courses, units, items, cloning, and sharing.
type Service struct {
	db     *db.DB
	logger *slog.Logger
	nowFn  func() time.Time
}

// NewService constructs a collections Service backed by database.
func NewService(database *db.DB, logger *slog.Logger) *Service {
	return &Service{
		db:     database,
		logger: server.EnsureContextLogger(logger),
		nowFn:  time.Now,
	}
}

type collectionRecord struct {
	ID                 int64
	PublicID           string
	OwnerUserID        int64
	OwnerPublicID      string
	OwnerUsername      string
	OwnerDisplayName   string
	Kind               string
	ParentCollectionID sql.NullInt64
	SortOrder          sql.NullInt64
	Title              string
	Description        string
	Visibility         sql.NullString
	PublishedAt        sql.NullInt64
	CreatedAt          int64
	UpdatedAt          int64
}

func recordFromPublicRow(r sqlcgen.GetCollectionByPublicIDRow) collectionRecord {
	return collectionRecord(r)
}

func recordFromIDRow(r sqlcgen.GetCollectionByIDRow) collectionRecord {
	return collectionRecord(r)
}

func (r collectionRecord) toAuthzNode() authz.CollectionNode {
	ownerID, _ := db.NewUserID(r.OwnerUserID)
	var parentPtr *int64
	if r.ParentCollectionID.Valid {
		v := r.ParentCollectionID.Int64
		parentPtr = &v
	}
	return authz.CollectionNode{
		OwnerUserID:        ownerID,
		Kind:               authz.CollectionKind(r.Kind),
		Visibility:         authz.CollectionVisibility(r.Visibility.String),
		ParentCollectionID: parentPtr,
	}
}

func resolveCollectionAccess(
	ctx context.Context,
	q *sqlcgen.Queries,
	actor authz.Principal,
	publicID string,
) (target, root collectionRecord, access authz.CollectionAccess, err error) {
	row, err := q.GetCollectionByPublicID(ctx, publicID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return collectionRecord{}, collectionRecord{}, authz.CollectionAccess{}, authz.ErrNotFound
		}
		return collectionRecord{}, collectionRecord{}, authz.CollectionAccess{}, fmt.Errorf("collections: get by public id: %w", err)
	}
	target = recordFromPublicRow(row)
	root = target

	var parentNodePtr *authz.CollectionNode
	if target.ParentCollectionID.Valid {
		parentRow, pErr := q.GetCollectionByID(ctx, target.ParentCollectionID.Int64)
		if pErr != nil {
			if errors.Is(pErr, sql.ErrNoRows) {
				return collectionRecord{}, collectionRecord{}, authz.CollectionAccess{}, authz.ErrNotFound
			}
			return collectionRecord{}, collectionRecord{}, authz.CollectionAccess{}, fmt.Errorf("collections: get parent by id: %w", pErr)
		}
		root = recordFromIDRow(parentRow)
		pn := root.toAuthzNode()
		parentNodePtr = &pn
	}

	memberRole := authz.CollectionRoleNone
	if actor.UserID.Valid() {
		roleStr, rErr := q.GetCollectionMemberRole(ctx, sqlcgen.GetCollectionMemberRoleParams{
			CollectionID: root.ID,
			UserID:       actor.UserID.Int64(),
		})
		if rErr == nil {
			memberRole = authz.CollectionMemberRole(roleStr)
		} else if !errors.Is(rErr, sql.ErrNoRows) {
			return collectionRecord{}, collectionRecord{}, authz.CollectionAccess{}, fmt.Errorf("collections: get member role: %w", rErr)
		}
	}

	access = authz.ResolveEffectiveRoot(target.toAuthzNode(), parentNodePtr, memberRole)
	return target, root, access, nil
}

// List returns a filtered, cursor-paginated page of root collections visible to actor.
func (s *Service) List(ctx context.Context, actor authz.Principal, filter ListFilter) (ListResult, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return ListResult{}, err
	}
	normFilter, issues := validateListFilter(filter)
	if len(issues) > 0 {
		return ListResult{}, &ValidationError{Issues: issues}
	}

	var cursorPub sql.NullString
	var cursorTS sql.NullInt64
	if normFilter.cursor != "" {
		pub, ts, err := decodeListCursor(normFilter.cursor, normFilter.scope)
		if err != nil {
			return ListResult{}, err
		}
		cursorPub = sql.NullString{String: pub, Valid: true}
		cursorTS = sql.NullInt64{Int64: ts, Valid: true}
	}

	rq := s.db.ReadQueries()

	var containsEntryInternalID sql.NullInt64
	hasContainsFilter := normFilter.containsEntryID != ""
	if hasContainsFilter {
		entry, err := rq.GetLexiconEntryByPublicID(ctx, normFilter.containsEntryID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return ListResult{}, fmt.Errorf("collections: resolve containsEntryId: %w", err)
		}
		if err == nil {
			containsEntryInternalID = sql.NullInt64{Int64: entry.ID, Valid: true}
		}
	}

	rows, total, err := queryRootCollectionPage(ctx, rq, actor, normFilter, cursorPub, cursorTS)
	if err != nil {
		return ListResult{}, err
	}
	if total == 0 || len(rows) == 0 {
		return ListResult{Items: make([]CollectionSummary, 0), Total: total}, nil
	}

	hasMore := len(rows) > normFilter.limit
	if hasMore {
		rows = rows[:normFilter.limit]
	}

	items, err := s.hydrateRootSummaries(ctx, rq, actor, rows, hasContainsFilter, containsEntryInternalID, normFilter.includeUnits)
	if err != nil {
		return ListResult{}, err
	}

	var nextCursor string
	if hasMore {
		last := rows[len(rows)-1]
		ts := last.UpdatedAt
		if normFilter.scope == ScopePublished && last.PublishedAt.Valid {
			ts = last.PublishedAt.Int64
		}
		nextCursor = encodeListCursor(normFilter.scope, ts, last.PublicID)
	}

	return ListResult{
		Items:      items,
		Total:      total,
		NextCursor: nextCursor,
	}, nil
}

type rootListRow struct {
	ID               int64
	PublicID         string
	OwnerUserID      int64
	OwnerPublicID    string
	OwnerUsername    string
	OwnerDisplayName string
	Kind             string
	Title            string
	Description      string
	Visibility       sql.NullString
	PublishedAt      sql.NullInt64
	CreatedAt        int64
	UpdatedAt        int64
}

func queryRootCollectionPage(
	ctx context.Context,
	rq *sqlcgen.Queries,
	actor authz.Principal,
	f normalizedListFilter,
	cursorPub sql.NullString,
	cursorTS sql.NullInt64,
) ([]rootListRow, int, error) {
	isAdminInt := int64(0)
	if actor.IsSystem || actor.GlobalRole == authz.RoleAdmin {
		isAdminInt = 1
	}
	var editableNull sql.NullInt64
	if f.editableOnly {
		editableNull = sql.NullInt64{Int64: 1, Valid: true}
	}
	userID := actor.UserID.Int64()
	fetchLimit := int64(f.limit + 1)

	switch f.scope {
	case ScopeMine:
		total, err := rq.CountOwnedCollections(ctx, sqlcgen.CountOwnedCollectionsParams{
			UserID: userID, Kind: f.kind, Q: f.query,
		})
		if err != nil {
			return nil, 0, fmt.Errorf("collections: count owned: %w", err)
		}
		if total == 0 {
			return nil, 0, nil
		}
		raw, err := rq.ListOwnedCollections(ctx, sqlcgen.ListOwnedCollectionsParams{
			UserID: userID, Kind: f.kind, Q: f.query,
			CursorPublicID: cursorPub, CursorUpdatedAt: cursorTS, Limit: fetchLimit,
		})
		if err != nil {
			return nil, 0, fmt.Errorf("collections: list owned: %w", err)
		}
		out := make([]rootListRow, 0, len(raw))
		for _, r := range raw {
			out = append(out, rootListRow(r))
		}
		return out, int(total), nil

	case ScopeShared:
		total, err := rq.CountSharedCollections(ctx, sqlcgen.CountSharedCollectionsParams{
			UserID: userID, Kind: f.kind, EditableOnly: editableNull, IsAdmin: isAdminInt, Q: f.query,
		})
		if err != nil {
			return nil, 0, fmt.Errorf("collections: count shared: %w", err)
		}
		if total == 0 {
			return nil, 0, nil
		}
		raw, err := rq.ListSharedCollections(ctx, sqlcgen.ListSharedCollectionsParams{
			UserID: userID, Kind: f.kind, EditableOnly: editableNull, IsAdmin: isAdminInt, Q: f.query,
			CursorPublicID: cursorPub, CursorUpdatedAt: cursorTS, Limit: fetchLimit,
		})
		if err != nil {
			return nil, 0, fmt.Errorf("collections: list shared: %w", err)
		}
		out := make([]rootListRow, 0, len(raw))
		for _, r := range raw {
			out = append(out, rootListRow(r))
		}
		return out, int(total), nil

	case ScopeSubscribed:
		total, err := rq.CountSubscribedCollections(ctx, sqlcgen.CountSubscribedCollectionsParams{
			UserID: userID, Kind: f.kind, EditableOnly: editableNull, IsAdmin: isAdminInt, Q: f.query,
		})
		if err != nil {
			return nil, 0, fmt.Errorf("collections: count subscribed: %w", err)
		}
		if total == 0 {
			return nil, 0, nil
		}
		raw, err := rq.ListSubscribedCollections(ctx, sqlcgen.ListSubscribedCollectionsParams{
			UserID: userID, Kind: f.kind, EditableOnly: editableNull, IsAdmin: isAdminInt, Q: f.query,
			CursorPublicID: cursorPub, CursorUpdatedAt: cursorTS, Limit: fetchLimit,
		})
		if err != nil {
			return nil, 0, fmt.Errorf("collections: list subscribed: %w", err)
		}
		out := make([]rootListRow, 0, len(raw))
		for _, r := range raw {
			out = append(out, rootListRow(r))
		}
		return out, int(total), nil

	case ScopePublished:
		total, err := rq.CountPublishedCollections(ctx, sqlcgen.CountPublishedCollectionsParams{
			UserID: userID, Kind: f.kind, EditableOnly: editableNull, IsAdmin: isAdminInt, Q: f.query,
		})
		if err != nil {
			return nil, 0, fmt.Errorf("collections: count published: %w", err)
		}
		if total == 0 {
			return nil, 0, nil
		}
		raw, err := rq.ListPublishedCollections(ctx, sqlcgen.ListPublishedCollectionsParams{
			UserID: userID, Kind: f.kind, EditableOnly: editableNull, IsAdmin: isAdminInt, Q: f.query,
			CursorPublicID: cursorPub, CursorPublishedAt: cursorTS, Limit: fetchLimit,
		})
		if err != nil {
			return nil, 0, fmt.Errorf("collections: list published: %w", err)
		}
		out := make([]rootListRow, 0, len(raw))
		for _, r := range raw {
			out = append(out, rootListRow(r))
		}
		return out, int(total), nil

	default:
		total, err := rq.CountAccessibleCollections(ctx, sqlcgen.CountAccessibleCollectionsParams{
			UserID: userID, Kind: f.kind, EditableOnly: editableNull, IsAdmin: isAdminInt, Q: f.query,
		})
		if err != nil {
			return nil, 0, fmt.Errorf("collections: count accessible: %w", err)
		}
		if total == 0 {
			return nil, 0, nil
		}
		raw, err := rq.ListAccessibleCollections(ctx, sqlcgen.ListAccessibleCollectionsParams{
			UserID: userID, Kind: f.kind, EditableOnly: editableNull, IsAdmin: isAdminInt, Q: f.query,
			CursorPublicID: cursorPub, CursorUpdatedAt: cursorTS, Limit: fetchLimit,
		})
		if err != nil {
			return nil, 0, fmt.Errorf("collections: list accessible: %w", err)
		}
		out := make([]rootListRow, 0, len(raw))
		for _, r := range raw {
			out = append(out, rootListRow(r))
		}
		return out, int(total), nil
	}
}

func (s *Service) hydrateRootSummaries(
	ctx context.Context,
	rq *sqlcgen.Queries,
	actor authz.Principal,
	rows []rootListRow,
	hasContainsFilter bool,
	containsEntryID sql.NullInt64,
	includeUnits bool,
) ([]CollectionSummary, error) {
	rootIDs := make([]int64, 0, len(rows))
	deckIDs := make([]int64, 0, len(rows))
	courseIDs := make([]int64, 0, len(rows))
	for _, r := range rows {
		rootIDs = append(rootIDs, r.ID)
		if r.Kind == string(authz.CollectionKindCourse) {
			courseIDs = append(courseIDs, r.ID)
		} else {
			deckIDs = append(deckIDs, r.ID)
		}
	}

	roleByID := make(map[int64]authz.CollectionMemberRole, len(rootIDs))
	subSet := make(map[int64]bool, len(rootIDs))
	if actor.UserID.Valid() {
		roleRows, err := rq.ListCollectionMemberRolesByCollectionIDs(ctx, sqlcgen.ListCollectionMemberRolesByCollectionIDsParams{
			UserID: actor.UserID.Int64(), CollectionIds: rootIDs,
		})
		if err != nil {
			return nil, fmt.Errorf("collections: batch list member roles: %w", err)
		}
		for _, rr := range roleRows {
			roleByID[rr.CollectionID] = authz.CollectionMemberRole(rr.Role)
		}

		subIDs, err := rq.ListSubscribedCollectionIDsByCollectionIDs(ctx, sqlcgen.ListSubscribedCollectionIDsByCollectionIDsParams{
			UserID: actor.UserID.Int64(), CollectionIds: rootIDs,
		})
		if err != nil {
			return nil, fmt.Errorf("collections: batch list subscriptions: %w", err)
		}
		for _, id := range subIDs {
			subSet[id] = true
		}
	}

	subCountRows, err := rq.CountCollectionSubscribersByCollectionIDs(ctx, rootIDs)
	if err != nil {
		return nil, fmt.Errorf("collections: batch count subscribers: %w", err)
	}
	subCountByID := make(map[int64]int, len(subCountRows))
	for _, sc := range subCountRows {
		subCountByID[sc.CollectionID] = int(sc.SubscriberCount)
	}

	deckItemCountByID := make(map[int64]int, len(deckIDs))
	if len(deckIDs) > 0 {
		itemRows, err := rq.CountCollectionItemsByCollectionIDs(ctx, deckIDs)
		if err != nil {
			return nil, fmt.Errorf("collections: batch count deck items: %w", err)
		}
		for _, ir := range itemRows {
			deckItemCountByID[ir.CollectionID] = int(ir.ItemCount)
		}
	}

	unitCountByID := make(map[int64]int, len(courseIDs))
	courseItemCountByID := make(map[int64]int, len(courseIDs))
	unitsByCourseID := make(map[int64][]sqlcgen.ListCourseUnitsByParentIDsRow, len(courseIDs))
	unitItemCountByID := make(map[int64]int)
	if len(courseIDs) > 0 {
		ucRows, err := rq.CountCourseUnitsByParentIDs(ctx, courseIDs)
		if err != nil {
			return nil, fmt.Errorf("collections: batch count course units: %w", err)
		}
		for _, uc := range ucRows {
			unitCountByID[uc.ParentCollectionID] = int(uc.UnitCount)
		}

		ciRows, err := rq.CountCourseTotalItemsByParentIDs(ctx, courseIDs)
		if err != nil {
			return nil, fmt.Errorf("collections: batch count course items: %w", err)
		}
		for _, ci := range ciRows {
			courseItemCountByID[ci.ParentCollectionID] = int(ci.TotalItems)
		}

		if includeUnits {
			uRows, err := rq.ListCourseUnitsByParentIDs(ctx, courseIDs)
			if err != nil {
				return nil, fmt.Errorf("collections: batch list course units: %w", err)
			}
			for _, u := range uRows {
				unitsByCourseID[u.ParentCollectionID] = append(unitsByCourseID[u.ParentCollectionID], u)
			}

			uiRows, err := rq.CountUnitItemsByParentIDs(ctx, courseIDs)
			if err != nil {
				return nil, fmt.Errorf("collections: batch count unit items: %w", err)
			}
			for _, ui := range uiRows {
				unitItemCountByID[ui.UnitID] = int(ui.ItemCount)
			}
		}
	}

	deckContainsSet := make(map[int64]bool)
	courseContainsSet := make(map[int64]bool)
	unitContainsSet := make(map[int64]bool)
	if hasContainsFilter && containsEntryID.Valid {
		if len(deckIDs) > 0 {
			ids, err := rq.ListCollectionIDsContainingEntry(ctx, sqlcgen.ListCollectionIDsContainingEntryParams{
				CollectionIds: deckIDs, EntryID: containsEntryID.Int64,
			})
			if err != nil {
				return nil, fmt.Errorf("collections: batch check deck contains entry: %w", err)
			}
			for _, id := range ids {
				deckContainsSet[id] = true
			}
		}
		if len(courseIDs) > 0 {
			cIDs, err := rq.ListCourseIDsContainingEntry(ctx, sqlcgen.ListCourseIDsContainingEntryParams{
				CourseIds: courseIDs, EntryID: containsEntryID.Int64,
			})
			if err != nil {
				return nil, fmt.Errorf("collections: batch check course contains entry: %w", err)
			}
			for _, id := range cIDs {
				courseContainsSet[id] = true
			}
			if includeUnits {
				uIDs, err := rq.ListUnitIDsContainingEntryByParentIDs(ctx, sqlcgen.ListUnitIDsContainingEntryByParentIDsParams{
					ParentIds: courseIDs, EntryID: containsEntryID.Int64,
				})
				if err != nil {
					return nil, fmt.Errorf("collections: batch check unit contains entry: %w", err)
				}
				for _, u := range uIDs {
					unitContainsSet[u.UnitID] = true
				}
			}
		}
	}

	out := make([]CollectionSummary, 0, len(rows))
	for _, r := range rows {
		ownerID, _ := db.NewUserID(r.OwnerUserID)
		kind := authz.CollectionKind(r.Kind)
		vis := authz.CollectionVisibility(r.Visibility.String)
		role := roleByID[r.ID]
		access := authz.CollectionAccess{
			OwnerUserID: ownerID,
			Visibility:  vis,
			MemberRole:  role,
			Kind:        kind,
			IsChildUnit: false,
		}

		itemCount := deckItemCountByID[r.ID]
		if kind == authz.CollectionKindCourse {
			itemCount = courseItemCountByID[r.ID]
		}

		var containsPtr *bool
		if hasContainsFilter {
			v := deckContainsSet[r.ID]
			if kind == authz.CollectionKindCourse {
				v = courseContainsSet[r.ID]
			}
			containsPtr = &v
		}

		units := make([]CourseUnitSummary, 0)
		if includeUnits && kind == authz.CollectionKindCourse {
			rawUnits := unitsByCourseID[r.ID]
			units = make([]CourseUnitSummary, 0, len(rawUnits))
			for _, u := range rawUnits {
				var uContains *bool
				if hasContainsFilter {
					uv := unitContainsSet[u.ID]
					uContains = &uv
				}
				units = append(units, CourseUnitSummary{
					ID:            u.PublicID,
					Title:         u.Title,
					Position:      int(u.SortOrder),
					ItemCount:     unitItemCountByID[u.ID],
					ContainsEntry: uContains,
					UpdatedAt:     time.Unix(u.UpdatedAt, 0).UTC(),
				})
			}
		}

		out = append(out, CollectionSummary{
			ID:              r.PublicID,
			Kind:            kind,
			Title:           r.Title,
			Description:     r.Description,
			Visibility:      vis,
			PublishedAt:     nullUnixPtr(r.PublishedAt),
			Owner:           OwnerSummary{ID: r.OwnerPublicID, Username: r.OwnerUsername, DisplayName: r.OwnerDisplayName},
			MyRole:          role,
			IsSubscribed:    subSet[r.ID],
			ItemCount:       itemCount,
			UnitCount:       unitCountByID[r.ID],
			SubscriberCount: subCountByID[r.ID],
			ContainsEntry:   containsPtr,
			Units:           units,
			Permissions:     authz.EffectiveCollectionPermissions(actor, access),
			CreatedAt:       time.Unix(r.CreatedAt, 0).UTC(),
			UpdatedAt:       time.Unix(r.UpdatedAt, 0).UTC(),
		})
	}
	return out, nil
}

// Create creates a new root deck or course owned by actor.
func (s *Service) Create(ctx context.Context, actor authz.Principal, input CreateInput) (CollectionDetail, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return CollectionDetail{}, err
	}

	kind := input.Kind
	if kind == "" {
		kind = authz.CollectionKindDeck
	}
	vis := input.Visibility
	if vis == "" {
		vis = authz.VisibilityPrivate
	}

	if vis.Valid() {
		if err := authz.CanCreateCollection(actor, vis); err != nil {
			return CollectionDetail{}, err
		}
	}

	var issues []ValidationIssue
	if !kind.Valid() {
		issues = append(issues, ValidationIssue{Field: "kind", Code: "collection.kind.invalid"})
	}
	if !vis.Valid() {
		issues = append(issues, ValidationIssue{Field: "visibility", Code: "collection.visibility.invalid"})
	}
	title, titleIssues := validateTitle(input.Title)
	issues = append(issues, titleIssues...)
	desc, descIssues := validateDescription(input.Description)
	issues = append(issues, descIssues...)
	if len(issues) > 0 {
		return CollectionDetail{}, &ValidationError{Issues: issues}
	}

	var detail CollectionDetail
	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		if err := authz.CanCreateCollection(actor, vis); err != nil {
			return err
		}
		ownedCount, err := q.CountOwnedRootCollections(ctx, actor.UserID.Int64())
		if err != nil {
			return fmt.Errorf("collections: count owned root collections: %w", err)
		}
		if ownedCount >= MaxOwnedRootCollectionsPerUser {
			return ErrCollectionLimitReached
		}

		pubID, err := publicid.New()
		if err != nil {
			return fmt.Errorf("collections: generate public id: %w", err)
		}
		nowUnix := s.nowFn().UTC().Unix()
		var publishedAt sql.NullInt64
		if vis == authz.VisibilityPublished {
			publishedAt = sql.NullInt64{Int64: nowUnix, Valid: true}
		}

		created, err := q.CreateCollection(ctx, sqlcgen.CreateCollectionParams{
			PublicID:    pubID,
			OwnerUserID: actor.UserID.Int64(),
			Kind:        string(kind),
			Title:       title,
			Description: desc,
			Visibility:  sql.NullString{String: string(vis), Valid: true},
			PublishedAt: publishedAt,
			CreatedAt:   nowUnix,
			UpdatedAt:   nowUnix,
		})
		if err != nil {
			return fmt.Errorf("collections: insert root collection: %w", err)
		}

		target, root, access, err := resolveCollectionAccess(ctx, q, actor, created.PublicID)
		if err != nil {
			return err
		}
		detail, err = s.hydrateDetail(ctx, q, actor, target, root, access)
		return err
	})
	if err != nil {
		return CollectionDetail{}, err
	}

	s.logger.InfoContext(ctx, "collection created",
		slog.String("collection_id", detail.ID),
		slog.String("kind", string(detail.Kind)),
		slog.String("visibility", string(detail.Visibility)),
	)
	return detail, nil
}

// Get returns full details for a root deck, root course, or child course unit.
func (s *Service) Get(ctx context.Context, actor authz.Principal, collectionID, locale string) (CollectionDetail, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return CollectionDetail{}, err
	}
	if !publicid.IsValid(collectionID) {
		return CollectionDetail{}, ErrInvalidID
	}
	if _, err := normalizeLocale(locale); err != nil {
		return CollectionDetail{}, err
	}

	rq := s.db.ReadQueries()
	target, root, access, err := resolveCollectionAccess(ctx, rq, actor, collectionID)
	if err != nil {
		return CollectionDetail{}, err
	}
	if err := authz.CanViewCollection(actor, access); err != nil {
		return CollectionDetail{}, err
	}
	return s.hydrateDetail(ctx, rq, actor, target, root, access)
}

func (s *Service) hydrateDetail(
	ctx context.Context,
	q *sqlcgen.Queries,
	actor authz.Principal,
	target, root collectionRecord,
	access authz.CollectionAccess,
) (CollectionDetail, error) {
	isSubscribed := false
	if actor.UserID.Valid() {
		if _, err := q.GetOwnCollectionSubscription(ctx, sqlcgen.GetOwnCollectionSubscriptionParams{
			UserID: actor.UserID.Int64(), CollectionID: root.ID,
		}); err == nil {
			isSubscribed = true
		} else if !errors.Is(err, sql.ErrNoRows) {
			return CollectionDetail{}, fmt.Errorf("collections: get subscription: %w", err)
		}
	}

	var subscriberCount int
	if !access.IsChildUnit {
		sc, err := q.CountCollectionSubscribers(ctx, root.ID)
		if err != nil {
			return CollectionDetail{}, fmt.Errorf("collections: count subscribers: %w", err)
		}
		subscriberCount = int(sc)
	}

	units := make([]CourseUnitSummary, 0)
	var itemCount int
	var unitCount int
	var parentRef *ParentCourseRef
	var position *int
	var prevUnit *UnitNavRef
	var nextUnit *UnitNavRef
	var earlierUnitCount int

	switch {
	case target.Kind == string(authz.CollectionKindCourse) && !access.IsChildUnit:
		rawUnits, err := q.ListCourseUnits(ctx, target.ID)
		if err != nil {
			return CollectionDetail{}, fmt.Errorf("collections: list course units: %w", err)
		}
		unitCount = len(rawUnits)

		uiRows, err := q.CountUnitItemsByParentIDs(ctx, []int64{target.ID})
		if err != nil {
			return CollectionDetail{}, fmt.Errorf("collections: count unit items: %w", err)
		}
		unitItemCounts := make(map[int64]int, len(uiRows))
		for _, ui := range uiRows {
			unitItemCounts[ui.UnitID] = int(ui.ItemCount)
			itemCount += int(ui.ItemCount)
		}

		units = make([]CourseUnitSummary, 0, len(rawUnits))
		for _, u := range rawUnits {
			units = append(units, CourseUnitSummary{
				ID:          u.PublicID,
				Title:       u.Title,
				Description: u.Description,
				Position:    int(u.SortOrder),
				ItemCount:   unitItemCounts[u.ID],
				UpdatedAt:   time.Unix(u.UpdatedAt, 0).UTC(),
			})
		}

	case access.IsChildUnit:
		cnt, err := q.CountCollectionItems(ctx, target.ID)
		if err != nil {
			return CollectionDetail{}, fmt.Errorf("collections: count unit items: %w", err)
		}
		itemCount = int(cnt)

		siblings, err := q.ListCourseUnits(ctx, root.ID)
		if err != nil {
			return CollectionDetail{}, fmt.Errorf("collections: list sibling units: %w", err)
		}
		parentRef = &ParentCourseRef{
			ID:         root.PublicID,
			Title:      root.Title,
			Visibility: access.Visibility,
			UnitCount:  len(siblings),
		}
		if target.SortOrder.Valid {
			pos := int(target.SortOrder.Int64)
			position = &pos
		}
		for i, sib := range siblings {
			if sib.ID == target.ID {
				earlierUnitCount = i
				if i > 0 {
					prevUnit = &UnitNavRef{
						ID:       siblings[i-1].PublicID,
						Title:    siblings[i-1].Title,
						Position: int(siblings[i-1].SortOrder),
					}
				}
				if i+1 < len(siblings) {
					nextUnit = &UnitNavRef{
						ID:       siblings[i+1].PublicID,
						Title:    siblings[i+1].Title,
						Position: int(siblings[i+1].SortOrder),
					}
				}
				break
			}
		}

	default:
		cnt, err := q.CountCollectionItems(ctx, target.ID)
		if err != nil {
			return CollectionDetail{}, fmt.Errorf("collections: count deck items: %w", err)
		}
		itemCount = int(cnt)
	}

	return CollectionDetail{
		ID:               target.PublicID,
		Kind:             authz.CollectionKind(target.Kind),
		Title:            target.Title,
		Description:      target.Description,
		Visibility:       access.Visibility,
		PublishedAt:      nullUnixPtr(root.PublishedAt),
		Owner:            OwnerSummary{ID: root.OwnerPublicID, Username: root.OwnerUsername, DisplayName: root.OwnerDisplayName},
		MyRole:           access.MemberRole,
		IsSubscribed:     isSubscribed,
		ItemCount:        itemCount,
		UnitCount:        unitCount,
		SubscriberCount:  subscriberCount,
		Units:            units,
		Parent:           parentRef,
		Position:         position,
		PrevUnit:         prevUnit,
		NextUnit:         nextUnit,
		EarlierUnitCount: earlierUnitCount,
		Permissions:      authz.EffectiveCollectionPermissions(actor, access),
		CreatedAt:        time.Unix(target.CreatedAt, 0).UTC(),
		UpdatedAt:        time.Unix(target.UpdatedAt, 0).UTC(),
	}, nil
}

// Patch updates metadata, visibility (root only), or position (child unit only).
func (s *Service) Patch(ctx context.Context, actor authz.Principal, collectionID string, input PatchInput) (CollectionDetail, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return CollectionDetail{}, err
	}
	if !publicid.IsValid(collectionID) {
		return CollectionDetail{}, ErrInvalidID
	}

	var detail CollectionDetail
	var unpublishedPruned int64
	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		target, root, access, err := resolveCollectionAccess(ctx, q, actor, collectionID)
		if err != nil {
			return err
		}
		if err := authz.CanViewCollection(actor, access); err != nil {
			return err
		}
		if access.IsChildUnit && input.HasVisibility {
			return authz.ErrNotRootCollection
		}
		if !access.IsChildUnit && input.HasPosition {
			if err := authz.CanEditCollection(actor, access); err != nil {
				return err
			}
			return ErrPositionUnitOnly
		}

		if input.HasTitle || input.HasDescription || input.HasPosition || !input.HasVisibility {
			if err := authz.CanEditCollection(actor, access); err != nil {
				return err
			}
		}

		var targetVis authz.CollectionVisibility
		var visInvalid bool
		if input.HasVisibility {
			if input.VisibilityNull {
				visInvalid = true
				targetVis = authz.VisibilityPrivate
			} else {
				parsed, pErr := authz.ParseCollectionVisibility(strings.TrimSpace(input.Visibility))
				if pErr != nil {
					visInvalid = true
					targetVis = authz.VisibilityPrivate
				} else {
					targetVis = parsed
				}
			}
			if err := authz.CanChangeCollectionVisibility(actor, access, targetVis); err != nil {
				return err
			}
		}

		var issues []ValidationIssue
		if visInvalid {
			issues = append(issues, ValidationIssue{Field: "visibility", Code: "collection.visibility.invalid"})
		}

		nextTitle := target.Title
		if input.HasTitle {
			if input.TitleNull {
				issues = append(issues, ValidationIssue{Field: "title", Code: "collection.title.required"})
			} else {
				cleanTitle, tIssues := validateTitle(input.Title)
				issues = append(issues, tIssues...)
				nextTitle = cleanTitle
			}
		}

		nextDesc := target.Description
		if input.HasDescription {
			if input.DescriptionNull {
				issues = append(issues, ValidationIssue{Field: "description", Code: "collection.description.invalid"})
			} else {
				cleanDesc, dIssues := validateDescription(input.Description)
				issues = append(issues, dIssues...)
				nextDesc = cleanDesc
			}
		}

		if input.HasPosition && input.PositionNull {
			issues = append(issues, ValidationIssue{Field: "position", Code: "collection.unit.position_invalid"})
		}
		if len(issues) > 0 {
			return &ValidationError{Issues: issues}
		}

		nowUnix := s.nowFn().UTC().Unix()

		if access.IsChildUnit && input.HasPosition {
			if err := moveCourseUnitPosition(ctx, q, root.ID, target.ID, input.Position, nowUnix); err != nil {
				return err
			}
		}

		nextVis := target.Visibility
		nextPublishedAt := target.PublishedAt
		if !access.IsChildUnit && input.HasVisibility {
			nextVis = sql.NullString{String: string(targetVis), Valid: true}
			if targetVis != access.Visibility {
				if targetVis == authz.VisibilityPublished {
					nextPublishedAt = sql.NullInt64{Int64: nowUnix, Valid: true}
				} else {
					nextPublishedAt = sql.NullInt64{}
					pruned, err := q.PruneInaccessibleSubscriptionsOnUnpublish(ctx, sqlcgen.PruneInaccessibleSubscriptionsOnUnpublishParams{
						CollectionID: target.ID,
						UserID:       target.OwnerUserID,
					})
					if err != nil {
						return fmt.Errorf("collections: prune subscriptions on unpublish: %w", err)
					}
					unpublishedPruned = pruned
				}
			}
		}

		if input.HasTitle || input.HasDescription || input.HasVisibility || input.HasPosition {
			if _, err := q.UpdateCollection(ctx, sqlcgen.UpdateCollectionParams{
				Title:       nextTitle,
				Description: nextDesc,
				Visibility:  nextVis,
				PublishedAt: nextPublishedAt,
				UpdatedAt:   nowUnix,
				ID:          target.ID,
			}); err != nil {
				return fmt.Errorf("collections: update collection: %w", err)
			}
			if access.IsChildUnit {
				if _, err := q.TouchCollectionUpdatedAt(ctx, sqlcgen.TouchCollectionUpdatedAtParams{
					UpdatedAt: nowUnix, ID: root.ID,
				}); err != nil {
					return fmt.Errorf("collections: touch course updated_at: %w", err)
				}
			}
		}

		updatedTarget, updatedRoot, updatedAccess, err := resolveCollectionAccess(ctx, q, actor, collectionID)
		if err != nil {
			return err
		}
		detail, err = s.hydrateDetail(ctx, q, actor, updatedTarget, updatedRoot, updatedAccess)
		return err
	})
	if err != nil {
		return CollectionDetail{}, err
	}

	s.logger.InfoContext(ctx, "collection updated",
		slog.String("collection_id", detail.ID),
		slog.String("visibility", string(detail.Visibility)),
		slog.Int64("pruned_subscriptions", unpublishedPruned),
	)
	return detail, nil
}

// Delete removes a root collection (cascading units/items/members/subscriptions) or a child unit.
func (s *Service) Delete(ctx context.Context, actor authz.Principal, collectionID string) error {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return err
	}
	if !publicid.IsValid(collectionID) {
		return ErrInvalidID
	}

	var isUnit bool
	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		target, root, access, err := resolveCollectionAccess(ctx, q, actor, collectionID)
		if err != nil {
			return err
		}
		if err := authz.CanDeleteCollection(actor, access); err != nil {
			return err
		}
		isUnit = access.IsChildUnit

		affected, err := q.DeleteCollectionByID(ctx, target.ID)
		if err != nil {
			return fmt.Errorf("collections: delete collection: %w", err)
		}
		if affected == 0 {
			return authz.ErrNotFound
		}

		if access.IsChildUnit {
			nowUnix := s.nowFn().UTC().Unix()
			if err := compactCourseUnitsIfNeeded(ctx, q, root.ID, nowUnix); err != nil {
				return err
			}
			if _, err := q.TouchCollectionUpdatedAt(ctx, sqlcgen.TouchCollectionUpdatedAtParams{
				UpdatedAt: nowUnix, ID: root.ID,
			}); err != nil {
				return fmt.Errorf("collections: touch course on unit delete: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}

	s.logger.InfoContext(ctx, "collection deleted",
		slog.String("collection_id", collectionID),
		slog.Bool("is_unit", isUnit),
	)
	return nil
}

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

		existing, err := q.ListCourseUnits(ctx, parent.ID)
		if err != nil {
			return fmt.Errorf("collections: list course units for reorder: %w", err)
		}
		if len(unitIDs) != len(existing) {
			return ErrUnitsReorderMismatch
		}

		byPubID := make(map[string]sqlcgen.ListCourseUnitsRow, len(existing))
		for _, u := range existing {
			byPubID[u.PublicID] = u
		}

		seen := make(map[string]struct{}, len(unitIDs))
		ordered := make([]sqlcgen.ListCourseUnitsRow, 0, len(unitIDs))
		alreadyOrdered := true
		for i, pubID := range unitIDs {
			if !publicid.IsValid(pubID) {
				return ErrUnitsReorderMismatch
			}
			if _, dup := seen[pubID]; dup {
				return ErrUnitsReorderMismatch
			}
			u, ok := byPubID[pubID]
			if !ok {
				return ErrUnitsReorderMismatch
			}
			seen[pubID] = struct{}{}
			ordered = append(ordered, u)
			if u.SortOrder != int64(i) {
				alreadyOrdered = false
			}
		}

		total = len(ordered)
		nowUnix := s.nowFn().UTC().Unix()
		if len(ordered) > 0 && !alreadyOrdered {
			maxSort, err := q.GetMaxCourseUnitSortOrder(ctx, parent.ID)
			if err != nil {
				return fmt.Errorf("collections: get max unit sort_order: %w", err)
			}
			if _, err := q.ShiftAllCourseUnitSortOrders(ctx, sqlcgen.ShiftAllCourseUnitSortOrdersParams{
				Delta: maxSort + 1, ParentCollectionID: parent.ID,
			}); err != nil {
				return fmt.Errorf("collections: shift unit sort_orders: %w", err)
			}
			for i, u := range ordered {
				if _, err := q.UpdateCourseUnitSortOrder(ctx, sqlcgen.UpdateCourseUnitSortOrderParams{
					SortOrder: int64(i), UpdatedAt: nowUnix, ID: u.ID, ParentCollectionID: parent.ID,
				}); err != nil {
					return fmt.Errorf("collections: set unit sort_order: %w", err)
				}
			}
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

// ListItems returns a filtered, cursor-paginated list of items inside a deck or course unit.
func (s *Service) ListItems(ctx context.Context, actor authz.Principal, collectionID string, filter ListItemsFilter) (ListItemsResult, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return ListItemsResult{}, err
	}
	if !publicid.IsValid(collectionID) {
		return ListItemsResult{}, ErrInvalidID
	}

	normFilter, issues := validateListItemsFilter(filter)
	if len(issues) > 0 {
		return ListItemsResult{}, &ValidationError{Issues: issues}
	}

	var cursorPub sql.NullString
	var cursorSort sql.NullInt64
	if normFilter.cursor != "" {
		pub, pos, err := decodeItemsCursor(normFilter.cursor)
		if err != nil {
			return ListItemsResult{}, err
		}
		cursorPub = sql.NullString{String: pub, Valid: true}
		cursorSort = sql.NullInt64{Int64: pos, Valid: true}
	}

	rq := s.db.ReadQueries()
	target, _, access, err := resolveCollectionAccess(ctx, rq, actor, collectionID)
	if err != nil {
		return ListItemsResult{}, err
	}
	if err := authz.CanViewCollection(actor, access); err != nil {
		return ListItemsResult{}, err
	}
	if target.Kind != string(authz.CollectionKindDeck) {
		return ListItemsResult{}, ErrItemsDeckOnly
	}

	total, err := rq.CountCollectionItemsFiltered(ctx, sqlcgen.CountCollectionItemsFilteredParams{
		CollectionID: target.ID,
		Kind:         normFilter.kind,
		Q:            normFilter.query,
	})
	if err != nil {
		return ListItemsResult{}, fmt.Errorf("collections: count items: %w", err)
	}
	if total == 0 {
		return ListItemsResult{Items: make([]CollectionItem, 0), Total: 0}, nil
	}

	rows, err := rq.ListCollectionItems(ctx, sqlcgen.ListCollectionItemsParams{
		CollectionID:    target.ID,
		Kind:            normFilter.kind,
		Q:               normFilter.query,
		CursorPublicID:  cursorPub,
		CursorSortOrder: cursorSort,
		Limit:           int64(normFilter.limit + 1),
	})
	if err != nil {
		return ListItemsResult{}, fmt.Errorf("collections: list items: %w", err)
	}

	hasMore := len(rows) > normFilter.limit
	if hasMore {
		rows = rows[:normFilter.limit]
	}

	entryIDs := make([]int64, 0, len(rows))
	for _, r := range rows {
		entryIDs = append(entryIDs, r.EntryID)
	}

	summariesByID, err := loadLexiconSummariesByID(ctx, rq, entryIDs, normFilter.locale)
	if err != nil {
		return ListItemsResult{}, err
	}

	items := make([]CollectionItem, 0, len(rows))
	for _, r := range rows {
		summary := summariesByID[r.EntryID]
		items = append(items, CollectionItem{
			Entry:     summary,
			Note:      r.Note,
			Position:  int(r.SortOrder),
			CreatedAt: time.Unix(r.CreatedAt, 0).UTC(),
			UpdatedAt: time.Unix(r.UpdatedAt, 0).UTC(),
		})
	}

	var nextCursor string
	if hasMore {
		last := rows[len(rows)-1]
		nextCursor = encodeItemsCursor(last.SortOrder, last.EntryPublicID)
	}

	return ListItemsResult{
		Items:      items,
		Total:      int(total),
		NextCursor: nextCursor,
	}, nil
}

// AddItems batch-adds entries (with optional direct/recursive component pre-insertion and earlier-unit coverage skipping).
func (s *Service) AddItems(ctx context.Context, actor authz.Principal, collectionID string, input AddItemsInput) (AddItemsResult, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return AddItemsResult{}, err
	}
	if !publicid.IsValid(collectionID) {
		return AddItemsResult{}, ErrInvalidID
	}

	var result AddItemsResult
	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		target, root, access, err := resolveCollectionAccess(ctx, q, actor, collectionID)
		if err != nil {
			return err
		}
		if err := authz.CanEditCollection(actor, access); err != nil {
			return err
		}
		if target.Kind != string(authz.CollectionKindDeck) {
			return ErrItemsDeckOnly
		}

		normIn, issues := validateAddItemsInput(input)
		if len(issues) > 0 {
			return &ValidationError{Issues: issues}
		}

		submitted, missingIssues, err := resolveSubmittedEntries(ctx, q, normIn.entries)
		if err != nil {
			return err
		}
		if len(missingIssues) > 0 {
			return &ValidationError{Issues: missingIssues}
		}

		ordered, err := expandComponentClosure(ctx, q, submitted, normIn.includeComponents)
		if err != nil {
			return err
		}

		existingRows, err := q.ListCollectionItemEntryIDs(ctx, target.ID)
		if err != nil {
			return fmt.Errorf("collections: list existing item ids: %w", err)
		}
		existingSet := make(map[int64]bool, len(existingRows))
		maxSort := int64(-1)
		for _, er := range existingRows {
			existingSet[er.EntryID] = true
			if er.SortOrder > maxSort {
				maxSort = er.SortOrder
			}
		}

		coveredBy, err := loadEarlierUnitCoverage(ctx, q, target, ordered, existingSet, normIn.skipEarlierUnits)
		if err != nil {
			return err
		}

		var toInsert []expandedCandidate
		var skippedPresentIDs []int64
		type coveredItemPair struct {
			entryID int64
			unit    UnitNavRef
		}
		var skippedCovered []coveredItemPair

		for _, cand := range ordered {
			if existingSet[cand.EntryID] {
				skippedPresentIDs = append(skippedPresentIDs, cand.EntryID)
				continue
			}
			if unitRef, covered := coveredBy[cand.EntryID]; covered {
				skippedCovered = append(skippedCovered, coveredItemPair{entryID: cand.EntryID, unit: unitRef})
				continue
			}
			toInsert = append(toInsert, cand)
		}

		totalAfter := len(existingRows) + len(toInsert)
		if totalAfter > MaxCollectionItems {
			return ErrItemsLimitReached
		}
		if target.ParentCollectionID.Valid {
			courseTotal, err := q.CountCourseTotalItems(ctx, root.ID)
			if err != nil {
				return fmt.Errorf("collections: count course total items: %w", err)
			}
			if int(courseTotal)+len(toInsert) > MaxTotalItemsPerCourse {
				return ErrCourseItemsLimitReached
			}
		}

		nowUnix := s.nowFn().UTC().Unix()
		var addedBy sql.NullInt64
		if actor.UserID.Valid() {
			addedBy = sql.NullInt64{Int64: actor.UserID.Int64(), Valid: true}
		}

		type insertedRecord struct {
			entryID          int64
			position         int
			addedAsComponent bool
		}
		inserted := make([]insertedRecord, 0, len(toInsert))
		nextSort := maxSort + 1
		for _, item := range toInsert {
			row, err := q.InsertCollectionItem(ctx, sqlcgen.InsertCollectionItemParams{
				CollectionID:  target.ID,
				EntryID:       item.EntryID,
				SortOrder:     nextSort,
				Note:          item.Note,
				AddedByUserID: addedBy,
				CreatedAt:     nowUnix,
				UpdatedAt:     nowUnix,
			})
			if err != nil {
				return fmt.Errorf("collections: insert collection item: %w", err)
			}
			inserted = append(inserted, insertedRecord{
				entryID:          item.EntryID,
				position:         int(row.SortOrder),
				addedAsComponent: item.AddedAsComponent,
			})
			nextSort++
		}

		if len(inserted) > 0 {
			if _, err := q.TouchCollectionUpdatedAt(ctx, sqlcgen.TouchCollectionUpdatedAtParams{
				UpdatedAt: nowUnix, ID: target.ID,
			}); err != nil {
				return fmt.Errorf("collections: touch collection updated_at: %w", err)
			}
			if target.ParentCollectionID.Valid {
				if _, err := q.TouchCollectionUpdatedAt(ctx, sqlcgen.TouchCollectionUpdatedAtParams{
					UpdatedAt: nowUnix, ID: root.ID,
				}); err != nil {
					return fmt.Errorf("collections: touch parent course updated_at: %w", err)
				}
			}
		}

		summaryIDs := make([]int64, 0, len(ordered))
		for _, c := range ordered {
			summaryIDs = append(summaryIDs, c.EntryID)
		}
		summariesByID, err := loadLexiconSummariesByID(ctx, q, summaryIDs, normIn.locale)
		if err != nil {
			return err
		}

		addedDTOs := make([]AddedCollectionItem, 0, len(inserted))
		for _, ins := range inserted {
			sm := summariesByID[ins.entryID]
			addedDTOs = append(addedDTOs, AddedCollectionItem{
				EntryID:          sm.ID,
				Kind:             sm.Kind,
				Character:        sm.Character,
				Slug:             sm.Slug,
				DisplayName:      sm.DisplayName,
				Position:         ins.position,
				AddedAsComponent: ins.addedAsComponent,
			})
		}

		presentDTOs := make([]SkippedCollectionItem, 0, len(skippedPresentIDs))
		for _, id := range skippedPresentIDs {
			sm := summariesByID[id]
			presentDTOs = append(presentDTOs, SkippedCollectionItem{
				EntryID:     sm.ID,
				Kind:        sm.Kind,
				Character:   sm.Character,
				Slug:        sm.Slug,
				DisplayName: sm.DisplayName,
			})
		}

		coveredDTOs := make([]CoveredCollectionItem, 0, len(skippedCovered))
		for _, cov := range skippedCovered {
			sm := summariesByID[cov.entryID]
			coveredDTOs = append(coveredDTOs, CoveredCollectionItem{
				EntryID:       sm.ID,
				Kind:          sm.Kind,
				Character:     sm.Character,
				Slug:          sm.Slug,
				DisplayName:   sm.DisplayName,
				CoveredByUnit: cov.unit,
			})
		}

		result = AddItemsResult{
			Added:                        addedDTOs,
			SkippedAlreadyPresent:        presentDTOs,
			SkippedCoveredByEarlierUnits: coveredDTOs,
			TotalItems:                   totalAfter,
		}
		return nil
	})
	if err != nil {
		return AddItemsResult{}, err
	}

	s.logger.InfoContext(ctx, "collection items added",
		slog.String("collection_id", collectionID),
		slog.Int("added_count", len(result.Added)),
		slog.Int("skipped_present_count", len(result.SkippedAlreadyPresent)),
		slog.Int("skipped_earlier_units_count", len(result.SkippedCoveredByEarlierUnits)),
	)
	return result, nil
}

// PatchItem updates a collection item's note and/or position inside its deck or unit.
func (s *Service) PatchItem(ctx context.Context, actor authz.Principal, collectionID, entryID string, input PatchItemInput) (CollectionItem, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return CollectionItem{}, err
	}
	if !publicid.IsValid(collectionID) || !publicid.IsValid(entryID) {
		return CollectionItem{}, ErrInvalidID
	}
	loc, err := normalizeLocale(input.Locale)
	if err != nil {
		return CollectionItem{}, err
	}

	var out CollectionItem
	err = s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		target, root, access, err := resolveCollectionAccess(ctx, q, actor, collectionID)
		if err != nil {
			return err
		}
		if err := authz.CanEditCollection(actor, access); err != nil {
			return err
		}
		if target.Kind != string(authz.CollectionKindDeck) {
			return ErrItemsDeckOnly
		}

		entryRow, err := q.GetLexiconEntryByPublicID(ctx, entryID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrItemNotFound
			}
			return fmt.Errorf("collections: get entry by public id: %w", err)
		}
		itemRow, err := q.GetCollectionItem(ctx, sqlcgen.GetCollectionItemParams{
			CollectionID: target.ID, EntryID: entryRow.ID,
		})
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrItemNotFound
			}
			return fmt.Errorf("collections: get collection item: %w", err)
		}

		var issues []ValidationIssue
		nextNote := itemRow.Note
		if input.HasNote {
			if input.NoteNull {
				issues = append(issues, ValidationIssue{Field: "note", Code: "collection.item.note_invalid"})
			} else {
				cleanNote, nIssues := validateItemNote("note", input.Note)
				issues = append(issues, nIssues...)
				nextNote = cleanNote
			}
		}
		if input.HasPosition && input.PositionNull {
			issues = append(issues, ValidationIssue{Field: "position", Code: "collection.item.position_invalid"})
		}
		if len(issues) > 0 {
			return &ValidationError{Issues: issues}
		}

		nowUnix := s.nowFn().UTC().Unix()

		if input.HasPosition {
			if err := moveCollectionItemPosition(ctx, q, target.ID, entryRow.ID, input.Position, nowUnix); err != nil {
				return err
			}
		}

		if input.HasNote {
			if _, err := q.UpdateCollectionItemNote(ctx, sqlcgen.UpdateCollectionItemNoteParams{
				Note: nextNote, UpdatedAt: nowUnix, CollectionID: target.ID, EntryID: entryRow.ID,
			}); err != nil {
				return fmt.Errorf("collections: update item note: %w", err)
			}
		}

		if input.HasNote || input.HasPosition {
			if _, err := q.TouchCollectionUpdatedAt(ctx, sqlcgen.TouchCollectionUpdatedAtParams{
				UpdatedAt: nowUnix, ID: target.ID,
			}); err != nil {
				return fmt.Errorf("collections: touch collection updated_at: %w", err)
			}
			if target.ParentCollectionID.Valid {
				if _, err := q.TouchCollectionUpdatedAt(ctx, sqlcgen.TouchCollectionUpdatedAtParams{
					UpdatedAt: nowUnix, ID: root.ID,
				}); err != nil {
					return fmt.Errorf("collections: touch parent course updated_at: %w", err)
				}
			}
		}

		updatedRow, err := q.GetCollectionItem(ctx, sqlcgen.GetCollectionItemParams{
			CollectionID: target.ID, EntryID: entryRow.ID,
		})
		if err != nil {
			return fmt.Errorf("collections: reload collection item: %w", err)
		}
		summaries, err := loadLexiconSummariesByID(ctx, q, []int64{entryRow.ID}, loc)
		if err != nil {
			return err
		}
		out = CollectionItem{
			Entry:     summaries[entryRow.ID],
			Note:      updatedRow.Note,
			Position:  int(updatedRow.SortOrder),
			CreatedAt: time.Unix(updatedRow.CreatedAt, 0).UTC(),
			UpdatedAt: time.Unix(updatedRow.UpdatedAt, 0).UTC(),
		}
		return nil
	})
	if err != nil {
		return CollectionItem{}, err
	}

	s.logger.InfoContext(ctx, "collection item updated",
		slog.String("collection_id", collectionID),
		slog.String("entry_id", entryID),
	)
	return out, nil
}

// RemoveItem removes an entry from a deck or course unit and compacts remaining sort orders.
func (s *Service) RemoveItem(ctx context.Context, actor authz.Principal, collectionID, entryID string) error {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return err
	}
	if !publicid.IsValid(collectionID) || !publicid.IsValid(entryID) {
		return ErrInvalidID
	}

	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		target, root, access, err := resolveCollectionAccess(ctx, q, actor, collectionID)
		if err != nil {
			return err
		}
		if err := authz.CanEditCollection(actor, access); err != nil {
			return err
		}
		if target.Kind != string(authz.CollectionKindDeck) {
			return ErrItemsDeckOnly
		}

		entryRow, err := q.GetLexiconEntryByPublicID(ctx, entryID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrItemNotFound
			}
			return fmt.Errorf("collections: get entry by public id: %w", err)
		}

		affected, err := q.DeleteCollectionItem(ctx, sqlcgen.DeleteCollectionItemParams{
			CollectionID: target.ID, EntryID: entryRow.ID,
		})
		if err != nil {
			return fmt.Errorf("collections: delete collection item: %w", err)
		}
		if affected == 0 {
			return ErrItemNotFound
		}

		nowUnix := s.nowFn().UTC().Unix()
		if err := compactCollectionItemsIfNeeded(ctx, q, target.ID, nowUnix); err != nil {
			return err
		}
		if _, err := q.TouchCollectionUpdatedAt(ctx, sqlcgen.TouchCollectionUpdatedAtParams{
			UpdatedAt: nowUnix, ID: target.ID,
		}); err != nil {
			return fmt.Errorf("collections: touch collection updated_at: %w", err)
		}
		if target.ParentCollectionID.Valid {
			if _, err := q.TouchCollectionUpdatedAt(ctx, sqlcgen.TouchCollectionUpdatedAtParams{
				UpdatedAt: nowUnix, ID: root.ID,
			}); err != nil {
				return fmt.Errorf("collections: touch parent course updated_at: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}

	s.logger.InfoContext(ctx, "collection item removed",
		slog.String("collection_id", collectionID),
		slog.String("entry_id", entryID),
	)
	return nil
}

// ReorderItems atomically reorders all items in a deck or course unit to match entryIDs.
func (s *Service) ReorderItems(ctx context.Context, actor authz.Principal, collectionID string, entryIDs []string) (int, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return 0, err
	}
	if !publicid.IsValid(collectionID) {
		return 0, ErrInvalidID
	}

	var total int
	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		target, root, access, err := resolveCollectionAccess(ctx, q, actor, collectionID)
		if err != nil {
			return err
		}
		if err := authz.CanEditCollection(actor, access); err != nil {
			return err
		}
		if target.Kind != string(authz.CollectionKindDeck) {
			return ErrItemsDeckOnly
		}
		if len(entryIDs) > MaxCollectionItems {
			return ErrReorderMismatch
		}

		existing, err := q.ListCollectionItemEntryIDs(ctx, target.ID)
		if err != nil {
			return fmt.Errorf("collections: list collection item ids: %w", err)
		}
		if len(entryIDs) != len(existing) {
			return ErrReorderMismatch
		}

		byPubID := make(map[string]sqlcgen.ListCollectionItemEntryIDsRow, len(existing))
		for _, it := range existing {
			byPubID[it.EntryPublicID] = it
		}

		seen := make(map[string]struct{}, len(entryIDs))
		ordered := make([]sqlcgen.ListCollectionItemEntryIDsRow, 0, len(entryIDs))
		alreadyOrdered := true
		for i, pubID := range entryIDs {
			if !publicid.IsValid(pubID) {
				return ErrReorderMismatch
			}
			if _, dup := seen[pubID]; dup {
				return ErrReorderMismatch
			}
			it, ok := byPubID[pubID]
			if !ok {
				return ErrReorderMismatch
			}
			seen[pubID] = struct{}{}
			ordered = append(ordered, it)
			if it.SortOrder != int64(i) {
				alreadyOrdered = false
			}
		}

		total = len(ordered)
		nowUnix := s.nowFn().UTC().Unix()
		if len(ordered) > 0 && !alreadyOrdered {
			maxSort, err := q.GetMaxCollectionItemSortOrder(ctx, target.ID)
			if err != nil {
				return fmt.Errorf("collections: get max item sort_order: %w", err)
			}
			if _, err := q.ShiftAllCollectionItemSortOrders(ctx, sqlcgen.ShiftAllCollectionItemSortOrdersParams{
				Delta: maxSort + 1, CollectionID: target.ID,
			}); err != nil {
				return fmt.Errorf("collections: shift item sort_orders: %w", err)
			}
			for i, it := range ordered {
				if _, err := q.UpdateCollectionItemSortOrder(ctx, sqlcgen.UpdateCollectionItemSortOrderParams{
					SortOrder: int64(i), UpdatedAt: nowUnix, CollectionID: target.ID, EntryID: it.EntryID,
				}); err != nil {
					return fmt.Errorf("collections: set item sort_order: %w", err)
				}
			}
		}

		if _, err := q.TouchCollectionUpdatedAt(ctx, sqlcgen.TouchCollectionUpdatedAtParams{
			UpdatedAt: nowUnix, ID: target.ID,
		}); err != nil {
			return fmt.Errorf("collections: touch collection updated_at: %w", err)
		}
		if target.ParentCollectionID.Valid {
			if _, err := q.TouchCollectionUpdatedAt(ctx, sqlcgen.TouchCollectionUpdatedAtParams{
				UpdatedAt: nowUnix, ID: root.ID,
			}); err != nil {
				return fmt.Errorf("collections: touch parent course updated_at: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}

	s.logger.InfoContext(ctx, "collection items reordered",
		slog.String("collection_id", collectionID),
		slog.Int("item_count", total),
	)
	return total, nil
}

// Clone deep-clones a deck, course (with all units and items), or single child unit into a new private root collection.
func (s *Service) Clone(ctx context.Context, actor authz.Principal, collectionID string, input CloneInput) (CollectionDetail, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return CollectionDetail{}, err
	}
	if !publicid.IsValid(collectionID) {
		return CollectionDetail{}, ErrInvalidID
	}

	var detail CollectionDetail
	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		source, _, access, err := resolveCollectionAccess(ctx, q, actor, collectionID)
		if err != nil {
			return err
		}
		if err := authz.CanCloneCollection(actor, access); err != nil {
			return err
		}

		ownedCount, err := q.CountOwnedRootCollections(ctx, actor.UserID.Int64())
		if err != nil {
			return fmt.Errorf("collections: count owned root collections: %w", err)
		}
		if ownedCount >= MaxOwnedRootCollectionsPerUser {
			return ErrCollectionLimitReached
		}

		var issues []ValidationIssue
		title := source.Title
		if input.Title != nil {
			cleanTitle, tIssues := validateTitle(*input.Title)
			issues = append(issues, tIssues...)
			title = cleanTitle
		}
		desc := source.Description
		if input.Description != nil {
			cleanDesc, dIssues := validateDescription(*input.Description)
			issues = append(issues, dIssues...)
			desc = cleanDesc
		}
		if len(issues) > 0 {
			return &ValidationError{Issues: issues}
		}

		newKind := authz.CollectionKindDeck
		if source.Kind == string(authz.CollectionKindCourse) && !source.ParentCollectionID.Valid {
			newKind = authz.CollectionKindCourse
		}

		newPubID, err := publicid.New()
		if err != nil {
			return fmt.Errorf("collections: generate clone public id: %w", err)
		}
		nowUnix := s.nowFn().UTC().Unix()

		clonedRoot, err := q.CreateCollection(ctx, sqlcgen.CreateCollectionParams{
			PublicID:    newPubID,
			OwnerUserID: actor.UserID.Int64(),
			Kind:        string(newKind),
			Title:       title,
			Description: desc,
			Visibility:  sql.NullString{String: string(authz.VisibilityPrivate), Valid: true},
			PublishedAt: sql.NullInt64{},
			CreatedAt:   nowUnix,
			UpdatedAt:   nowUnix,
		})
		if err != nil {
			return fmt.Errorf("collections: insert cloned root: %w", err)
		}

		var addedBy sql.NullInt64
		if actor.UserID.Valid() {
			addedBy = sql.NullInt64{Int64: actor.UserID.Int64(), Valid: true}
		}

		if newKind == authz.CollectionKindCourse {
			units, err := q.ListCourseUnits(ctx, source.ID)
			if err != nil {
				return fmt.Errorf("collections: list source course units: %w", err)
			}
			for unitIdx, su := range units {
				unitPubID, err := publicid.New()
				if err != nil {
					return fmt.Errorf("collections: generate cloned unit public id: %w", err)
				}
				clonedUnit, err := q.CreateCollectionUnit(ctx, sqlcgen.CreateCollectionUnitParams{
					PublicID:           unitPubID,
					OwnerUserID:        actor.UserID.Int64(),
					ParentCollectionID: clonedRoot.ID,
					SortOrder:          int64(unitIdx),
					Title:              su.Title,
					Description:        su.Description,
					CreatedAt:          nowUnix,
					UpdatedAt:          nowUnix,
				})
				if err != nil {
					return fmt.Errorf("collections: insert cloned unit: %w", err)
				}
				if err := cloneDeckItems(ctx, q, su.ID, clonedUnit.ID, addedBy, input.IncludeNotes, nowUnix); err != nil {
					return err
				}
			}
		} else {
			if err := cloneDeckItems(ctx, q, source.ID, clonedRoot.ID, addedBy, input.IncludeNotes, nowUnix); err != nil {
				return err
			}
		}

		target, root, clonedAccess, err := resolveCollectionAccess(ctx, q, actor, clonedRoot.PublicID)
		if err != nil {
			return err
		}
		detail, err = s.hydrateDetail(ctx, q, actor, target, root, clonedAccess)
		return err
	})
	if err != nil {
		return CollectionDetail{}, err
	}

	s.logger.InfoContext(ctx, "collection cloned",
		slog.String("source_id", collectionID),
		slog.String("collection_id", detail.ID),
		slog.String("kind", string(detail.Kind)),
	)
	return detail, nil
}

func cloneDeckItems(
	ctx context.Context,
	q *sqlcgen.Queries,
	srcCollectionID, dstCollectionID int64,
	addedBy sql.NullInt64,
	includeNotes bool,
	nowUnix int64,
) error {
	items, err := q.ListCollectionItemsForClone(ctx, srcCollectionID)
	if err != nil {
		return fmt.Errorf("collections: list items for clone: %w", err)
	}
	for i, it := range items {
		note := ""
		if includeNotes {
			note = it.Note
		}
		if _, err := q.InsertCollectionItem(ctx, sqlcgen.InsertCollectionItemParams{
			CollectionID:  dstCollectionID,
			EntryID:       it.EntryID,
			SortOrder:     int64(i),
			Note:          note,
			AddedByUserID: addedBy,
			CreatedAt:     nowUnix,
			UpdatedAt:     nowUnix,
		}); err != nil {
			return fmt.Errorf("collections: insert cloned item: %w", err)
		}
	}
	return nil
}

// Subscribe idempotently subscribes actor to a root collection.
func (s *Service) Subscribe(ctx context.Context, actor authz.Principal, collectionID string) (Subscription, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return Subscription{}, err
	}
	if !publicid.IsValid(collectionID) {
		return Subscription{}, ErrInvalidID
	}

	var out Subscription
	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		target, _, access, err := resolveCollectionAccess(ctx, q, actor, collectionID)
		if err != nil {
			return err
		}
		if err := authz.CanSubscribeCollection(actor, access); err != nil {
			return err
		}
		if access.OwnerUserID.Valid() && actor.UserID == access.OwnerUserID {
			return ErrCannotSubscribeOwn
		}

		sub, err := q.UpsertCollectionSubscription(ctx, sqlcgen.UpsertCollectionSubscriptionParams{
			UserID:       actor.UserID.Int64(),
			CollectionID: target.ID,
			CreatedAt:    s.nowFn().UTC().Unix(),
		})
		if err != nil {
			return fmt.Errorf("collections: upsert subscription: %w", err)
		}
		out = Subscription{
			CollectionID: target.PublicID,
			SubscribedAt: time.Unix(sub.CreatedAt, 0).UTC(),
		}
		return nil
	})
	if err != nil {
		return Subscription{}, err
	}

	s.logger.InfoContext(ctx, "collection subscribed",
		slog.String("collection_id", collectionID),
	)
	return out, nil
}

// Unsubscribe removes actor's subscription from a root collection.
func (s *Service) Unsubscribe(ctx context.Context, actor authz.Principal, collectionID string) error {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return err
	}
	if !publicid.IsValid(collectionID) {
		return ErrInvalidID
	}

	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		target, _, access, err := resolveCollectionAccess(ctx, q, actor, collectionID)
		if err != nil {
			return err
		}
		if err := authz.CanSubscribeCollection(actor, access); err != nil {
			return err
		}

		affected, err := q.DeleteOwnCollectionSubscription(ctx, sqlcgen.DeleteOwnCollectionSubscriptionParams{
			UserID: actor.UserID.Int64(), CollectionID: target.ID,
		})
		if err != nil {
			return fmt.Errorf("collections: delete subscription: %w", err)
		}
		if affected == 0 {
			return ErrSubscriptionNotFound
		}
		return nil
	})
	if err != nil {
		return err
	}

	s.logger.InfoContext(ctx, "collection unsubscribed",
		slog.String("collection_id", collectionID),
	)
	return nil
}

// ListMembers lists all explicit ReBAC members of a root collection (manager-only).
func (s *Service) ListMembers(ctx context.Context, actor authz.Principal, collectionID string) ([]CollectionMember, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return nil, err
	}
	if !publicid.IsValid(collectionID) {
		return nil, ErrInvalidID
	}

	rq := s.db.ReadQueries()
	target, _, access, err := resolveCollectionAccess(ctx, rq, actor, collectionID)
	if err != nil {
		return nil, err
	}
	if err := authz.CanManageCollectionMembers(actor, access); err != nil {
		return nil, err
	}

	rows, err := rq.ListCollectionMembers(ctx, target.ID)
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
		target, _, access, err := resolveCollectionAccess(ctx, q, actor, collectionID)
		if err != nil {
			return err
		}
		if err := authz.CanManageCollectionMembers(actor, access); err != nil {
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
		target, _, access, err := resolveCollectionAccess(ctx, q, actor, collectionID)
		if err != nil {
			return err
		}
		if err := authz.CanManageCollectionMembers(actor, access); err != nil {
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
		target, _, access, err := resolveCollectionAccess(ctx, q, actor, collectionID)
		if err != nil {
			return err
		}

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

// --- Positioning & Compaction Helpers ---

func compactCourseUnitsIfNeeded(ctx context.Context, q *sqlcgen.Queries, parentID, nowUnix int64) error {
	units, err := q.ListCourseUnits(ctx, parentID)
	if err != nil {
		return fmt.Errorf("collections: list units for compaction: %w", err)
	}
	needsCompact := false
	maxSort := int64(-1)
	for i, u := range units {
		if u.SortOrder != int64(i) {
			needsCompact = true
		}
		if u.SortOrder > maxSort {
			maxSort = u.SortOrder
		}
	}
	if !needsCompact || len(units) == 0 {
		return nil
	}
	if _, err := q.ShiftAllCourseUnitSortOrders(ctx, sqlcgen.ShiftAllCourseUnitSortOrdersParams{
		Delta: maxSort + 1, ParentCollectionID: parentID,
	}); err != nil {
		return fmt.Errorf("collections: shift units for compaction: %w", err)
	}
	for i, u := range units {
		if _, err := q.UpdateCourseUnitSortOrder(ctx, sqlcgen.UpdateCourseUnitSortOrderParams{
			SortOrder: int64(i), UpdatedAt: nowUnix, ID: u.ID, ParentCollectionID: parentID,
		}); err != nil {
			return fmt.Errorf("collections: compact unit sort_order: %w", err)
		}
	}
	return nil
}

func moveCourseUnitPosition(ctx context.Context, q *sqlcgen.Queries, parentID, unitID int64, newPos int, nowUnix int64) error {
	if err := compactCourseUnitsIfNeeded(ctx, q, parentID, nowUnix); err != nil {
		return err
	}
	units, err := q.ListCourseUnits(ctx, parentID)
	if err != nil {
		return fmt.Errorf("collections: list units for move: %w", err)
	}
	if newPos < 0 || newPos >= len(units) {
		return &ValidationError{
			Issues: []ValidationIssue{{
				Field:  "position",
				Code:   "collection.unit.position_invalid",
				Params: map[string]any{"min": 0, "max": max(0, len(units)-1)},
			}},
		}
	}
	oldPos := -1
	for i, u := range units {
		if u.ID == unitID {
			oldPos = i
			break
		}
	}
	if oldPos < 0 {
		return authz.ErrNotFound
	}
	if oldPos == newPos || len(units) <= 1 {
		return nil
	}

	tempSlot := int64(len(units))
	if _, err := q.UpdateCourseUnitSortOrder(ctx, sqlcgen.UpdateCourseUnitSortOrderParams{
		SortOrder: tempSlot, UpdatedAt: nowUnix, ID: unitID, ParentCollectionID: parentID,
	}); err != nil {
		return fmt.Errorf("collections: move unit to temp slot: %w", err)
	}

	delta1 := tempSlot + 1
	var minRange, maxRange, delta2 int64
	if newPos < oldPos {
		minRange = int64(newPos)
		maxRange = int64(oldPos - 1)
		delta2 = -delta1 + 1
	} else {
		minRange = int64(oldPos + 1)
		maxRange = int64(newPos)
		delta2 = -delta1 - 1
	}

	if _, err := q.ShiftCourseUnitSortOrderRange(ctx, sqlcgen.ShiftCourseUnitSortOrderRangeParams{
		Delta: delta1, ParentCollectionID: parentID, MinSortOrder: minRange, MaxSortOrder: maxRange,
	}); err != nil {
		return fmt.Errorf("collections: shift unit range phase 1: %w", err)
	}
	if _, err := q.ShiftCourseUnitSortOrderRange(ctx, sqlcgen.ShiftCourseUnitSortOrderRangeParams{
		Delta: delta2, ParentCollectionID: parentID, MinSortOrder: minRange + delta1, MaxSortOrder: maxRange + delta1,
	}); err != nil {
		return fmt.Errorf("collections: shift unit range phase 2: %w", err)
	}
	if _, err := q.UpdateCourseUnitSortOrder(ctx, sqlcgen.UpdateCourseUnitSortOrderParams{
		SortOrder: int64(newPos), UpdatedAt: nowUnix, ID: unitID, ParentCollectionID: parentID,
	}); err != nil {
		return fmt.Errorf("collections: move unit to final slot: %w", err)
	}
	return nil
}

func compactCollectionItemsIfNeeded(ctx context.Context, q *sqlcgen.Queries, collectionID, nowUnix int64) error {
	items, err := q.ListCollectionItemEntryIDs(ctx, collectionID)
	if err != nil {
		return fmt.Errorf("collections: list items for compaction: %w", err)
	}
	needsCompact := false
	maxSort := int64(-1)
	for i, it := range items {
		if it.SortOrder != int64(i) {
			needsCompact = true
		}
		if it.SortOrder > maxSort {
			maxSort = it.SortOrder
		}
	}
	if !needsCompact || len(items) == 0 {
		return nil
	}
	if _, err := q.ShiftAllCollectionItemSortOrders(ctx, sqlcgen.ShiftAllCollectionItemSortOrdersParams{
		Delta: maxSort + 1, CollectionID: collectionID,
	}); err != nil {
		return fmt.Errorf("collections: shift items for compaction: %w", err)
	}
	for i, it := range items {
		if _, err := q.UpdateCollectionItemSortOrder(ctx, sqlcgen.UpdateCollectionItemSortOrderParams{
			SortOrder: int64(i), UpdatedAt: nowUnix, CollectionID: collectionID, EntryID: it.EntryID,
		}); err != nil {
			return fmt.Errorf("collections: compact item sort_order: %w", err)
		}
	}
	return nil
}

func moveCollectionItemPosition(ctx context.Context, q *sqlcgen.Queries, collectionID, entryID int64, newPos int, nowUnix int64) error {
	if err := compactCollectionItemsIfNeeded(ctx, q, collectionID, nowUnix); err != nil {
		return err
	}
	items, err := q.ListCollectionItemEntryIDs(ctx, collectionID)
	if err != nil {
		return fmt.Errorf("collections: list items for move: %w", err)
	}
	if newPos < 0 || newPos >= len(items) {
		return &ValidationError{
			Issues: []ValidationIssue{{
				Field:  "position",
				Code:   "collection.item.position_invalid",
				Params: map[string]any{"min": 0, "max": max(0, len(items)-1)},
			}},
		}
	}
	oldPos := -1
	for i, it := range items {
		if it.EntryID == entryID {
			oldPos = i
			break
		}
	}
	if oldPos < 0 {
		return ErrItemNotFound
	}
	if oldPos == newPos || len(items) <= 1 {
		return nil
	}

	tempSlot := int64(len(items))
	if _, err := q.UpdateCollectionItemSortOrder(ctx, sqlcgen.UpdateCollectionItemSortOrderParams{
		SortOrder: tempSlot, UpdatedAt: nowUnix, CollectionID: collectionID, EntryID: entryID,
	}); err != nil {
		return fmt.Errorf("collections: move item to temp slot: %w", err)
	}

	delta1 := tempSlot + 1
	var minRange, maxRange, delta2 int64
	if newPos < oldPos {
		minRange = int64(newPos)
		maxRange = int64(oldPos - 1)
		delta2 = -delta1 + 1
	} else {
		minRange = int64(oldPos + 1)
		maxRange = int64(newPos)
		delta2 = -delta1 - 1
	}

	if _, err := q.ShiftCollectionItemSortOrderRange(ctx, sqlcgen.ShiftCollectionItemSortOrderRangeParams{
		Delta: delta1, CollectionID: collectionID, MinSortOrder: minRange, MaxSortOrder: maxRange,
	}); err != nil {
		return fmt.Errorf("collections: shift item range phase 1: %w", err)
	}
	if _, err := q.ShiftCollectionItemSortOrderRange(ctx, sqlcgen.ShiftCollectionItemSortOrderRangeParams{
		Delta: delta2, CollectionID: collectionID, MinSortOrder: minRange + delta1, MaxSortOrder: maxRange + delta1,
	}); err != nil {
		return fmt.Errorf("collections: shift item range phase 2: %w", err)
	}
	if _, err := q.UpdateCollectionItemSortOrder(ctx, sqlcgen.UpdateCollectionItemSortOrderParams{
		SortOrder: int64(newPos), UpdatedAt: nowUnix, CollectionID: collectionID, EntryID: entryID,
	}); err != nil {
		return fmt.Errorf("collections: move item to final slot: %w", err)
	}
	return nil
}

// --- Item Helpers ---

func resolveSubmittedEntries(
	ctx context.Context,
	q *sqlcgen.Queries,
	entries []normalizedAddItemEntry,
) ([]resolvedTarget, []ValidationIssue, error) {
	pubIDs := make([]string, 0, len(entries))
	seen := make(map[string]struct{}, len(entries))
	for _, e := range entries {
		if _, dup := seen[e.entryID]; dup {
			continue
		}
		seen[e.entryID] = struct{}{}
		pubIDs = append(pubIDs, e.entryID)
	}

	foundRows, err := q.ListLexiconEntriesByPublicIDs(ctx, pubIDs)
	if err != nil {
		return nil, nil, fmt.Errorf("collections: resolve lexicon entries: %w", err)
	}
	byPubID := make(map[string]sqlcgen.LexiconEntry, len(foundRows))
	for _, row := range foundRows {
		byPubID[row.PublicID] = row
	}

	var issues []ValidationIssue
	for _, e := range entries {
		if _, ok := byPubID[e.entryID]; !ok {
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("entries[%d].entryId", e.origIndex),
				Code:  "collection.item.entry_not_found",
			})
		}
	}
	if len(issues) > 0 {
		return nil, issues, nil
	}

	deduped := make([]resolvedTarget, 0, len(pubIDs))
	added := make(map[int64]int, len(pubIDs))
	for _, e := range entries {
		row := byPubID[e.entryID]
		if idx, exists := added[row.ID]; exists {
			if deduped[idx].Note == "" && e.note != "" {
				deduped[idx].Note = e.note
			}
			continue
		}
		added[row.ID] = len(deduped)
		deduped = append(deduped, resolvedTarget{
			EntryID: row.ID,
			Kind:    EntryKind(row.Kind),
			Note:    e.note,
		})
	}
	return deduped, nil, nil
}

func loadEarlierUnitCoverage(
	ctx context.Context,
	q *sqlcgen.Queries,
	target collectionRecord,
	ordered []expandedCandidate,
	existingSet map[int64]bool,
	skipEarlierUnits bool,
) (map[int64]UnitNavRef, error) {
	coveredBy := make(map[int64]UnitNavRef)
	if !skipEarlierUnits || !target.ParentCollectionID.Valid || !target.SortOrder.Valid {
		return coveredBy, nil
	}

	earlierUnits, err := q.ListEarlierCourseUnits(ctx, sqlcgen.ListEarlierCourseUnitsParams{
		ParentCollectionID: target.ParentCollectionID.Int64,
		SortOrder:          target.SortOrder.Int64,
	})
	if err != nil {
		return nil, fmt.Errorf("collections: list earlier course units: %w", err)
	}
	if len(earlierUnits) == 0 {
		return coveredBy, nil
	}

	candidateIDs := make([]int64, 0, len(ordered))
	for _, c := range ordered {
		if !existingSet[c.EntryID] {
			candidateIDs = append(candidateIDs, c.EntryID)
		}
	}
	if len(candidateIDs) == 0 {
		return coveredBy, nil
	}

	unitIDs := make([]int64, 0, len(earlierUnits))
	unitByID := make(map[int64]sqlcgen.ListEarlierCourseUnitsRow, len(earlierUnits))
	for _, u := range earlierUnits {
		unitIDs = append(unitIDs, u.ID)
		unitByID[u.ID] = u
	}

	covRows, err := q.ListCoveredEntriesInEarlierUnits(ctx, sqlcgen.ListCoveredEntriesInEarlierUnitsParams{
		EarlierUnitIds: unitIDs,
		EntryIds:       candidateIDs,
	})
	if err != nil {
		return nil, fmt.Errorf("collections: list covered entries in earlier units: %w", err)
	}
	for _, cr := range covRows {
		u := unitByID[cr.CollectionID]
		ref := UnitNavRef{ID: u.PublicID, Title: u.Title, Position: int(u.SortOrder)}
		prev, exists := coveredBy[cr.EntryID]
		if !exists || ref.Position < prev.Position || (ref.Position == prev.Position && ref.ID < prev.ID) {
			coveredBy[cr.EntryID] = ref
		}
	}
	return coveredBy, nil
}

func loadLexiconSummariesByID(ctx context.Context, q *sqlcgen.Queries, entryIDs []int64, locale string) (map[int64]LexiconEntrySummary, error) {
	if len(entryIDs) == 0 {
		return make(map[int64]LexiconEntrySummary), nil
	}
	rows, err := q.ListLexiconEntrySummariesByIDs(ctx, entryIDs)
	if err != nil {
		return nil, fmt.Errorf("collections: batch list lexicon summaries: %w", err)
	}
	out := make(map[int64]LexiconEntrySummary, len(rows))
	for _, r := range rows {
		kind := EntryKind(r.Kind)
		var character *string
		var slug *string
		var displayName string
		var strokeCount int
		var jlptLevel *int
		var joyoGrade *int

		if kind == EntryKindRadical {
			character = nullStringPtr(r.RadicalCharacter)
			slug = nullStringPtr(r.RadicalSlug)
			fallback := r.RadicalSlug.String
			if fallback == "" {
				fallback = r.RadicalCharacter.String
			}
			if fallback == "" {
				fallback = r.RadicalJapaneseName.String
			}
			displayName = resolvePairName(locale, r.RadicalNameDe, r.RadicalNameEn, fallback)
			if r.RadicalStrokeCount.Valid {
				strokeCount = int(r.RadicalStrokeCount.Int64)
			}
		} else {
			character = nullStringPtr(r.KanjiCharacter)
			deMeaning := sql.NullString{String: r.KanjiPrimaryMeaningDe, Valid: r.KanjiPrimaryMeaningDe != ""}
			enMeaning := sql.NullString{String: r.KanjiPrimaryMeaningEn, Valid: r.KanjiPrimaryMeaningEn != ""}
			displayName = resolvePairName(locale, deMeaning, enMeaning, r.KanjiCharacter.String)
			if r.KanjiStrokeCount.Valid {
				strokeCount = int(r.KanjiStrokeCount.Int64)
			}
			jlptLevel = nullIntPtr(r.KanjiJlptLevel)
			joyoGrade = nullIntPtr(r.KanjiJoyoGrade)
		}

		out[r.ID] = LexiconEntrySummary{
			ID:          r.PublicID,
			Kind:        kind,
			Character:   character,
			Slug:        slug,
			DisplayName: displayName,
			StrokeCount: strokeCount,
			JLPTLevel:   jlptLevel,
			JoyoGrade:   joyoGrade,
		}
	}
	return out, nil
}

// --- Validation & Normalization ---

type normalizedListFilter struct {
	scope           ListScope
	kind            sql.NullString
	query           sql.NullString
	containsEntryID string
	editableOnly    bool
	includeUnits    bool
	cursor          string
	limit           int
}

func validateListFilter(f ListFilter) (normalizedListFilter, []ValidationIssue) {
	var out normalizedListFilter
	var issues []ValidationIssue

	scope := f.Scope
	if scope == "" {
		scope = ScopeAccessible
	}
	if !scope.Valid() {
		issues = append(issues, ValidationIssue{Field: "scope", Code: "collection.scope.invalid"})
	}
	out.scope = scope

	if f.Kind != nil {
		if !f.Kind.Valid() {
			issues = append(issues, ValidationIssue{Field: "kind", Code: "collection.kind.invalid"})
		} else {
			out.kind = sql.NullString{String: string(*f.Kind), Valid: true}
		}
	}

	if f.Query != "" {
		q, qIssues := validateQueryString(f.Query)
		issues = append(issues, qIssues...)
		if q != "" {
			out.query = sql.NullString{String: q, Valid: true}
		}
	}

	if eid := strings.TrimSpace(f.ContainsEntryID); eid != "" {
		if !publicid.IsValid(eid) {
			issues = append(issues, ValidationIssue{Field: "containsEntryId", Code: "collection.invalid_id"})
		} else {
			out.containsEntryID = eid
		}
	}

	out.editableOnly = f.EditableOnly
	out.includeUnits = f.IncludeUnits
	out.cursor = strings.TrimSpace(f.Cursor)

	limit := f.Limit
	if limit == 0 {
		limit = DefaultCollectionsLimit
	}
	if limit < MinLimit || limit > MaxCollectionsLimit {
		issues = append(issues, ValidationIssue{
			Field:  "limit",
			Code:   "pagination.limit_out_of_range",
			Params: map[string]any{"min": MinLimit, "max": MaxCollectionsLimit},
		})
	} else {
		if out.includeUnits && limit > MaxCollectionsLimitWithUnits {
			limit = MaxCollectionsLimitWithUnits
		}
		out.limit = limit
	}

	return out, issues
}

type normalizedListItemsFilter struct {
	locale string
	kind   sql.NullString
	query  sql.NullString
	cursor string
	limit  int
}

func validateListItemsFilter(f ListItemsFilter) (normalizedListItemsFilter, []ValidationIssue) {
	var out normalizedListItemsFilter
	var issues []ValidationIssue

	loc, locErr := normalizeLocale(f.Locale)
	if locErr != nil {
		issues = append(issues, ValidationIssue{Field: "locale", Code: "collection.locale.invalid"})
	}
	out.locale = loc

	if f.Kind != nil {
		if !f.Kind.Valid() {
			issues = append(issues, ValidationIssue{Field: "kind", Code: "collection.items.kind_invalid"})
		} else {
			out.kind = sql.NullString{String: string(*f.Kind), Valid: true}
		}
	}

	if f.Query != "" {
		q, qIssues := validateQueryString(f.Query)
		issues = append(issues, qIssues...)
		if q != "" {
			out.query = sql.NullString{String: q, Valid: true}
		}
	}

	out.cursor = strings.TrimSpace(f.Cursor)
	limit := f.Limit
	if limit == 0 {
		limit = DefaultItemsLimit
	}
	if limit < MinLimit || limit > MaxItemsLimit {
		issues = append(issues, ValidationIssue{
			Field:  "limit",
			Code:   "pagination.limit_out_of_range",
			Params: map[string]any{"min": MinLimit, "max": MaxItemsLimit},
		})
	} else {
		out.limit = limit
	}

	return out, issues
}

type normalizedAddItemEntry struct {
	origIndex int
	entryID   string
	note      string
}

type normalizedAddItemsInput struct {
	locale            string
	entries           []normalizedAddItemEntry
	includeComponents IncludeComponentsMode
	skipEarlierUnits  bool
}

func validateAddItemsInput(in AddItemsInput) (normalizedAddItemsInput, []ValidationIssue) {
	var out normalizedAddItemsInput
	var issues []ValidationIssue

	loc, locErr := normalizeLocale(in.Locale)
	if locErr != nil {
		issues = append(issues, ValidationIssue{Field: "locale", Code: "collection.locale.invalid"})
	}
	out.locale = loc

	mode := in.IncludeComponents
	if mode == "" {
		mode = IncludeComponentsNone
	}
	if !mode.Valid() {
		issues = append(issues, ValidationIssue{Field: "includeComponents", Code: "collection.items.include_components_invalid"})
	}
	out.includeComponents = mode
	out.skipEarlierUnits = in.SkipEarlierUnits

	if len(in.Entries) == 0 {
		issues = append(issues, ValidationIssue{Field: "entries", Code: "collection.items.empty"})
		return out, issues
	}
	if len(in.Entries) > MaxBatchAddEntries {
		issues = append(issues, ValidationIssue{
			Field:  "entries",
			Code:   "collection.items.too_many",
			Params: map[string]any{"max": MaxBatchAddEntries},
		})
		return out, issues
	}

	out.entries = make([]normalizedAddItemEntry, 0, len(in.Entries))
	for i, e := range in.Entries {
		eid := strings.TrimSpace(e.EntryID)
		if !publicid.IsValid(eid) {
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("entries[%d].entryId", i),
				Code:  "collection.item.invalid_entry_id",
			})
		}
		note, nIssues := validateItemNote(fmt.Sprintf("entries[%d].note", i), e.Note)
		issues = append(issues, nIssues...)
		out.entries = append(out.entries, normalizedAddItemEntry{
			origIndex: i,
			entryID:   eid,
			note:      note,
		})
	}

	return out, issues
}

func validateTitle(raw string) (string, []ValidationIssue) {
	if !utf8.ValidString(raw) {
		return "", []ValidationIssue{{Field: "title", Code: "collection.text.invalid"}}
	}
	if hasUnsafeSingleLineRunes(raw) {
		return "", []ValidationIssue{{Field: "title", Code: "collection.text.invalid"}}
	}
	clean := norm.NFC.String(strings.TrimSpace(raw))
	if clean == "" {
		return "", []ValidationIssue{{Field: "title", Code: "collection.title.required"}}
	}
	if utf8.RuneCountInString(clean) > MaxTitleRunes {
		return "", []ValidationIssue{{
			Field:  "title",
			Code:   "collection.title.too_long",
			Params: map[string]any{"max": MaxTitleRunes},
		}}
	}
	return clean, nil
}

func validateDescription(raw string) (string, []ValidationIssue) {
	return validateMultilineText("description", "collection.description.too_long", MaxDescriptionRunes, raw)
}

func validateItemNote(field, raw string) (string, []ValidationIssue) {
	return validateMultilineText(field, "collection.item.note_too_long", MaxItemNoteRunes, raw)
}

func validateMultilineText(field, tooLongCode string, maxRunes int, raw string) (string, []ValidationIssue) {
	if !utf8.ValidString(raw) {
		return "", []ValidationIssue{{Field: field, Code: "collection.text.invalid"}}
	}
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	if hasUnsafeMultiLineRunes(normalized) {
		return "", []ValidationIssue{{Field: field, Code: "collection.text.invalid"}}
	}
	clean := norm.NFC.String(strings.TrimSpace(normalized))
	if utf8.RuneCountInString(clean) > maxRunes {
		return "", []ValidationIssue{{
			Field:  field,
			Code:   tooLongCode,
			Params: map[string]any{"max": maxRunes},
		}}
	}
	return clean, nil
}

func validateQueryString(raw string) (string, []ValidationIssue) {
	if !utf8.ValidString(raw) || hasUnsafeSingleLineRunes(raw) {
		return "", []ValidationIssue{{Field: "q", Code: "collection.text.invalid"}}
	}
	clean := norm.NFC.String(strings.TrimSpace(raw))
	if utf8.RuneCountInString(clean) > MaxQueryRunes {
		return "", []ValidationIssue{{
			Field:  "q",
			Code:   "collection.query.too_long",
			Params: map[string]any{"max": MaxQueryRunes},
		}}
	}
	return clean, nil
}

func hasUnsafeSingleLineRunes(s string) bool {
	for _, r := range s {
		if unicode.IsControl(r) || isBidiFormatRune(r) {
			return true
		}
	}
	return false
}

func hasUnsafeMultiLineRunes(s string) bool {
	for _, r := range s {
		if r == '\n' || r == '\t' {
			continue
		}
		if unicode.IsControl(r) || isBidiFormatRune(r) {
			return true
		}
	}
	return false
}

func isBidiFormatRune(r rune) bool {
	return (r >= 0x202A && r <= 0x202E) ||
		(r >= 0x2066 && r <= 0x2069) ||
		r == 0x200E || r == 0x200F || r == 0x061C
}

// --- Cursors & Mapping Helpers ---

func encodeListCursor(scope ListScope, ts int64, publicID string) string {
	payload := fmt.Sprintf("%s|%s|%d|%s", cursorVersion, scope, ts, publicID)
	return base64.RawURLEncoding.EncodeToString([]byte(payload))
}

func decodeListCursor(raw string, expectedScope ListScope) (string, int64, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return "", 0, ErrInvalidCursor
	}
	parts := strings.Split(string(decoded), "|")
	if len(parts) != 4 || parts[0] != cursorVersion || parts[1] != string(expectedScope) {
		return "", 0, ErrInvalidCursor
	}
	ts, parseErr := strconv.ParseInt(parts[2], 10, 64)
	if parseErr != nil || ts < 0 {
		return "", 0, ErrInvalidCursor
	}
	pubID := parts[3]
	if !publicid.IsValid(pubID) {
		return "", 0, ErrInvalidCursor
	}
	return pubID, ts, nil
}

func encodeItemsCursor(sortOrder int64, entryPublicID string) string {
	payload := fmt.Sprintf("%s|items|%d|%s", cursorVersion, sortOrder, entryPublicID)
	return base64.RawURLEncoding.EncodeToString([]byte(payload))
}

func decodeItemsCursor(raw string) (string, int64, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return "", 0, ErrInvalidCursor
	}
	parts := strings.Split(string(decoded), "|")
	if len(parts) != 4 || parts[0] != cursorVersion || parts[1] != "items" {
		return "", 0, ErrInvalidCursor
	}
	pos, parseErr := strconv.ParseInt(parts[2], 10, 64)
	if parseErr != nil || pos < 0 {
		return "", 0, ErrInvalidCursor
	}
	pubID := parts[3]
	if !publicid.IsValid(pubID) {
		return "", 0, ErrInvalidCursor
	}
	return pubID, pos, nil
}

func normalizeLocale(locale string) (string, error) {
	loc := strings.TrimSpace(locale)
	if loc == "" {
		return DefaultLocale, nil
	}
	if loc != "en" && loc != "de" {
		return "", &ValidationError{
			Issues: []ValidationIssue{{Field: "locale", Code: "collection.locale.invalid"}},
		}
	}
	return loc, nil
}

func resolvePairName(locale string, de, en sql.NullString, fallback string) string {
	if locale == "de" {
		if de.Valid && de.String != "" {
			return de.String
		}
		if en.Valid && en.String != "" {
			return en.String
		}
		return fallback
	}
	if en.Valid && en.String != "" {
		return en.String
	}
	if de.Valid && de.String != "" {
		return de.String
	}
	return fallback
}

func nullUnixPtr(ni sql.NullInt64) *time.Time {
	if !ni.Valid {
		return nil
	}
	t := time.Unix(ni.Int64, 0).UTC()
	return &t
}

func nullStringPtr(ns sql.NullString) *string {
	if !ns.Valid {
		return nil
	}
	v := ns.String
	return &v
}

func nullIntPtr(ni sql.NullInt64) *int {
	if !ni.Valid {
		return nil
	}
	v := int(ni.Int64)
	return &v
}
