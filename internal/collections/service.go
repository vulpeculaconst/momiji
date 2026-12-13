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
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/server"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
)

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
			if err := moveSortOrderPosition(
				unitSortOrderOps(ctx, q, root.ID, nowUnix),
				target.ID,
				input.Position,
				authz.ErrNotFound,
				"collection.unit.position_invalid",
			); err != nil {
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

	if input.HasTitle || input.HasDescription || input.HasVisibility || input.HasPosition {
		s.logger.InfoContext(ctx, "collection updated",
			slog.String("collection_id", detail.ID),
			slog.String("visibility", string(detail.Visibility)),
			slog.Int64("pruned_subscriptions", unpublishedPruned),
		)
	}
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
			if _, err := compactSortOrdersIfNeeded(unitSortOrderOps(ctx, q, root.ID, nowUnix)); err != nil {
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
