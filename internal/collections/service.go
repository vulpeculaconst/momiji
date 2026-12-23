package collections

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
	"github.com/vulpeculaconst/momiji/internal/server"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

// LearnedKanjiProvider reports canonical kanji IDs already learned by a user.
// Pre-SRS deployments default to noopLearnedKanjiProvider (Available() == false).
type LearnedKanjiProvider interface {
	Available() bool
	ListLearnedKanjiIDs(ctx context.Context, userID db.UserID) ([]int64, error)
}

type noopLearnedKanjiProvider struct{}

func (noopLearnedKanjiProvider) Available() bool { return false }

func (noopLearnedKanjiProvider) ListLearnedKanjiIDs(context.Context, db.UserID) ([]int64, error) {
	return nil, nil
}

// Option configures optional dependencies on Service.
type Option func(*Service)

// WithLearnedKanjiProvider plugs a user learned-kanji lookup into smart vocab discovery.
func WithLearnedKanjiProvider(p LearnedKanjiProvider) Option {
	return func(s *Service) {
		if p != nil {
			s.learnedProvider = p
		}
	}
}

// Service implements domain logic, effective-root ReBAC enforcement, recursive tree
// management, inherited settings, deck-only multi-language overlays, cloning, and sharing.
type Service struct {
	db              *db.DB
	logger          *slog.Logger
	nowFn           func() time.Time
	learnedProvider LearnedKanjiProvider
}

// NewService constructs a collections Service backed by database.
func NewService(database *db.DB, logger *slog.Logger, opts ...Option) *Service {
	s := &Service{
		db:              database,
		logger:          server.EnsureContextLogger(logger),
		nowFn:           time.Now,
		learnedProvider: noopLearnedKanjiProvider{},
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

type collectionRecord struct {
	ID                       int64
	PublicID                 string
	OwnerUserID              int64
	OwnerPublicID            string
	OwnerUsername            string
	OwnerDisplayName         string
	ParentCollectionID       sql.NullInt64
	SortOrder                sql.NullInt64
	Title                    string
	Description              string
	Visibility               sql.NullString
	PublishedAt              sql.NullInt64
	DefaultIncludeComponents sql.NullString
	DefaultSkipEarlierItems  sql.NullInt64
	PrimaryLocale            sql.NullString
	CreatedAt                int64
	UpdatedAt                int64
}

func recordFromPublicRow(r sqlcgen.GetCollectionByPublicIDRow) collectionRecord {
	return collectionRecord(r)
}

func recordFromIDRow(r sqlcgen.GetCollectionByIDRow) collectionRecord {
	return collectionRecord(r)
}

func recordFromAncestorRow(r sqlcgen.ListCollectionAncestorsRow) collectionRecord {
	return collectionRecord{
		ID:                       r.ID,
		PublicID:                 r.PublicID,
		OwnerUserID:              r.OwnerUserID,
		ParentCollectionID:       r.ParentCollectionID,
		SortOrder:                r.SortOrder,
		Title:                    r.Title,
		Description:              r.Description,
		Visibility:               r.Visibility,
		PublishedAt:              r.PublishedAt,
		DefaultIncludeComponents: r.DefaultIncludeComponents,
		DefaultSkipEarlierItems:  r.DefaultSkipEarlierItems,
		PrimaryLocale:            r.PrimaryLocale,
		CreatedAt:                r.CreatedAt,
		UpdatedAt:                r.UpdatedAt,
	}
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
		Visibility:         authz.CollectionVisibility(r.Visibility.String),
		ParentCollectionID: parentPtr,
	}
}

func (r collectionRecord) toSettings(enabledLocales []string) CollectionSettings {
	var incPtr *IncludeComponentsMode
	if r.DefaultIncludeComponents.Valid {
		m := IncludeComponentsMode(r.DefaultIncludeComponents.String)
		incPtr = &m
	}
	var primaryPtr *string
	if r.PrimaryLocale.Valid {
		v := r.PrimaryLocale.String
		primaryPtr = &v
	}
	var locs []string
	if !r.ParentCollectionID.Valid && len(enabledLocales) > 0 {
		locs = slices.Clone(enabledLocales)
	}
	return CollectionSettings{
		DefaultIncludeComponents: incPtr,
		DefaultSkipEarlierItems:  nullBoolPtr(r.DefaultSkipEarlierItems),
		EnabledLocales:           locs,
		PrimaryLocale:            primaryPtr,
	}
}

type resolvedCollection struct {
	target         collectionRecord
	root           collectionRecord
	chain          []collectionRecord // root [0] .. target [len-1]
	depth          int
	enabledLocales []string
	effective      EffectiveCollectionSettings
	access         authz.CollectionAccess
}

func resolveCollectionAccess(
	ctx context.Context,
	q *sqlcgen.Queries,
	actor authz.Principal,
	publicID string,
) (resolvedCollection, error) {
	row, err := q.GetCollectionByPublicID(ctx, publicID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return resolvedCollection{}, authz.ErrNotFound
		}
		return resolvedCollection{}, fmt.Errorf("collections: get by public id: %w", err)
	}
	target := recordFromPublicRow(row)

	var chain []collectionRecord
	var root collectionRecord
	var rootNodePtr *authz.CollectionNode

	if !target.ParentCollectionID.Valid {
		root = target
		chain = []collectionRecord{target}
	} else {
		ancRows, aErr := q.ListCollectionAncestors(ctx, target.ID)
		if aErr != nil {
			return resolvedCollection{}, fmt.Errorf("collections: list ancestors: %w", aErr)
		}
		if len(ancRows) == 0 {
			return resolvedCollection{}, authz.ErrNotFound
		}
		rootAnc := ancRows[len(ancRows)-1]
		if rootAnc.ParentCollectionID.Valid {
			// Tree exceeded recursion cap or has an orphan ancestor; fail closed.
			return resolvedCollection{}, authz.ErrNotFound
		}
		rootRow, rErr := q.GetCollectionByID(ctx, rootAnc.ID)
		if rErr != nil {
			if errors.Is(rErr, sql.ErrNoRows) {
				return resolvedCollection{}, authz.ErrNotFound
			}
			return resolvedCollection{}, fmt.Errorf("collections: get root by id: %w", rErr)
		}
		root = recordFromIDRow(rootRow)
		rn := root.toAuthzNode()
		rootNodePtr = &rn

		chain = make([]collectionRecord, 0, len(ancRows))
		chain = append(chain, root)
		for i := len(ancRows) - 2; i >= 1; i-- {
			chain = append(chain, recordFromAncestorRow(ancRows[i]))
		}
		chain = append(chain, target)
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
			return resolvedCollection{}, fmt.Errorf("collections: get member role: %w", rErr)
		}
	}

	rootLocales, lErr := q.ListCollectionLocales(ctx, root.ID)
	if lErr != nil {
		return resolvedCollection{}, fmt.Errorf("collections: list root locales: %w", lErr)
	}
	if len(rootLocales) == 0 {
		if root.PrimaryLocale.Valid && root.PrimaryLocale.String != "" {
			rootLocales = []string{root.PrimaryLocale.String}
		} else {
			rootLocales = []string{DefaultLocale}
		}
	}

	access := authz.ResolveEffectiveRoot(target.toAuthzNode(), rootNodePtr, memberRole)
	eff := resolveEffectiveSettings(chain, rootLocales)

	return resolvedCollection{
		target:         target,
		root:           root,
		chain:          chain,
		depth:          len(chain) - 1,
		enabledLocales: rootLocales,
		effective:      eff,
		access:         access,
	}, nil
}

func resolveEffectiveSettings(chain []collectionRecord, rootLocales []string) EffectiveCollectionSettings {
	primary := DefaultLocale
	if len(chain) > 0 && chain[0].PrimaryLocale.Valid && chain[0].PrimaryLocale.String != "" {
		primary = chain[0].PrimaryLocale.String
	}
	enabled := slices.Clone(rootLocales)
	if len(enabled) == 0 {
		enabled = []string{primary}
	}
	eff := EffectiveCollectionSettings{
		DefaultIncludeComponents: IncludeComponentsNone,
		DefaultSkipEarlierItems:  true,
		EnabledLocales:           enabled,
		PrimaryLocale:            primary,
	}

	for _, node := range chain {
		if node.DefaultIncludeComponents.Valid {
			eff.DefaultIncludeComponents = IncludeComponentsMode(node.DefaultIncludeComponents.String)
		}
		if node.DefaultSkipEarlierItems.Valid {
			eff.DefaultSkipEarlierItems = node.DefaultSkipEarlierItems.Int64 != 0
		}
	}

	return eff
}

func applyNodeSettings(base EffectiveCollectionSettings, s CollectionSettings) EffectiveCollectionSettings {
	out := base
	if s.DefaultIncludeComponents != nil {
		out.DefaultIncludeComponents = *s.DefaultIncludeComponents
	}
	if s.DefaultSkipEarlierItems != nil {
		out.DefaultSkipEarlierItems = *s.DefaultSkipEarlierItems
	}
	return out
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

	var excludedRootID int64
	var excludedMatchesFilter bool
	if normFilter.excludeSubtreeOf != "" {
		exRes, exErr := resolveCollectionAccess(ctx, rq, actor, normFilter.excludeSubtreeOf)
		if exErr != nil && !errors.Is(exErr, authz.ErrNotFound) {
			return ListResult{}, exErr
		}
		if exErr == nil && authz.CanViewCollection(actor, exRes.access) == nil && !exRes.target.ParentCollectionID.Valid {
			excludedRootID = exRes.target.ID
			excludedMatchesFilter, exErr = rootMatchesListFilter(ctx, rq, actor, exRes.target, exRes.access, normFilter)
			if exErr != nil {
				return ListResult{}, exErr
			}
		}
	}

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

	fetchExtra := 1
	if excludedRootID != 0 {
		fetchExtra = 2
	}
	rows, total, err := queryRootCollectionPage(ctx, rq, actor, normFilter, cursorPub, cursorTS, normFilter.limit+fetchExtra)
	if err != nil {
		return ListResult{}, err
	}

	if excludedRootID != 0 {
		filtered := make([]rootListRow, 0, len(rows))
		for _, r := range rows {
			if r.ID == excludedRootID {
				continue
			}
			filtered = append(filtered, r)
		}
		rows = filtered
		if excludedMatchesFilter && total > 0 {
			total--
		}
	}

	if total == 0 || len(rows) == 0 {
		return ListResult{Items: make([]CollectionSummary, 0), Total: total}, nil
	}

	hasMore := len(rows) > normFilter.limit
	if hasMore {
		rows = rows[:normFilter.limit]
	}

	items, err := s.hydrateRootSummaries(ctx, rq, actor, rows, hasContainsFilter, containsEntryInternalID)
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

func rootMatchesListFilter(
	ctx context.Context,
	rq *sqlcgen.Queries,
	actor authz.Principal,
	root collectionRecord,
	access authz.CollectionAccess,
	f normalizedListFilter,
) (bool, error) {
	if f.editableOnly && authz.CanEditCollection(actor, access) != nil {
		return false, nil //nolint:nilerr // Filter excludes uneditable roots instead of failing the list query.
	}
	if f.query.Valid && f.query.String != "" {
		needle := strings.ToLower(f.query.String)
		if !strings.Contains(strings.ToLower(root.Title), needle) &&
			!strings.Contains(strings.ToLower(richtext.PlainTextFromStored(root.Description)), needle) {
			return false, nil
		}
	}

	switch f.scope {
	case ScopeMine:
		return actor.UserID.Valid() && root.OwnerUserID == actor.UserID.Int64(), nil
	case ScopeShared:
		return access.MemberRole.Valid(), nil
	case ScopeSubscribed:
		if !actor.UserID.Valid() {
			return false, nil
		}
		_, err := rq.GetOwnCollectionSubscription(ctx, sqlcgen.GetOwnCollectionSubscriptionParams{
			UserID: actor.UserID.Int64(), CollectionID: root.ID,
		})
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return false, nil
			}
			return false, fmt.Errorf("collections: check excluded root subscription: %w", err)
		}
		return true, nil
	case ScopePublished:
		return access.Visibility == authz.VisibilityPublished, nil
	default:
		return authz.CanViewCollection(actor, access) == nil, nil
	}
}

type rootListRow struct {
	ID                       int64
	PublicID                 string
	OwnerUserID              int64
	OwnerPublicID            string
	OwnerUsername            string
	OwnerDisplayName         string
	Title                    string
	Description              string
	Visibility               sql.NullString
	PublishedAt              sql.NullInt64
	DefaultIncludeComponents sql.NullString
	DefaultSkipEarlierItems  sql.NullInt64
	PrimaryLocale            sql.NullString
	CreatedAt                int64
	UpdatedAt                int64
}

func queryRootCollectionPage(
	ctx context.Context,
	rq *sqlcgen.Queries,
	actor authz.Principal,
	f normalizedListFilter,
	cursorPub sql.NullString,
	cursorTS sql.NullInt64,
	fetchLimit int,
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
	limit64 := int64(fetchLimit)

	switch f.scope {
	case ScopeMine:
		total, err := rq.CountOwnedCollections(ctx, sqlcgen.CountOwnedCollectionsParams{
			UserID: userID, Q: f.query,
		})
		if err != nil {
			return nil, 0, fmt.Errorf("collections: count owned: %w", err)
		}
		if total == 0 {
			return nil, 0, nil
		}
		raw, err := rq.ListOwnedCollections(ctx, sqlcgen.ListOwnedCollectionsParams{
			UserID: userID, Q: f.query,
			CursorPublicID: cursorPub, CursorUpdatedAt: cursorTS, Limit: limit64,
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
			UserID: userID, EditableOnly: editableNull, IsAdmin: isAdminInt, Q: f.query,
		})
		if err != nil {
			return nil, 0, fmt.Errorf("collections: count shared: %w", err)
		}
		if total == 0 {
			return nil, 0, nil
		}
		raw, err := rq.ListSharedCollections(ctx, sqlcgen.ListSharedCollectionsParams{
			UserID: userID, EditableOnly: editableNull, IsAdmin: isAdminInt, Q: f.query,
			CursorPublicID: cursorPub, CursorUpdatedAt: cursorTS, Limit: limit64,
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
			UserID: userID, EditableOnly: editableNull, IsAdmin: isAdminInt, Q: f.query,
		})
		if err != nil {
			return nil, 0, fmt.Errorf("collections: count subscribed: %w", err)
		}
		if total == 0 {
			return nil, 0, nil
		}
		raw, err := rq.ListSubscribedCollections(ctx, sqlcgen.ListSubscribedCollectionsParams{
			UserID: userID, EditableOnly: editableNull, IsAdmin: isAdminInt, Q: f.query,
			CursorPublicID: cursorPub, CursorUpdatedAt: cursorTS, Limit: limit64,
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
			UserID: userID, EditableOnly: editableNull, IsAdmin: isAdminInt, Q: f.query,
		})
		if err != nil {
			return nil, 0, fmt.Errorf("collections: count published: %w", err)
		}
		if total == 0 {
			return nil, 0, nil
		}
		raw, err := rq.ListPublishedCollections(ctx, sqlcgen.ListPublishedCollectionsParams{
			UserID: userID, EditableOnly: editableNull, IsAdmin: isAdminInt, Q: f.query,
			CursorPublicID: cursorPub, CursorPublishedAt: cursorTS, Limit: limit64,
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
			UserID: userID, EditableOnly: editableNull, IsAdmin: isAdminInt, Q: f.query,
		})
		if err != nil {
			return nil, 0, fmt.Errorf("collections: count accessible: %w", err)
		}
		if total == 0 {
			return nil, 0, nil
		}
		raw, err := rq.ListAccessibleCollections(ctx, sqlcgen.ListAccessibleCollectionsParams{
			UserID: userID, EditableOnly: editableNull, IsAdmin: isAdminInt, Q: f.query,
			CursorPublicID: cursorPub, CursorUpdatedAt: cursorTS, Limit: limit64,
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
) ([]CollectionSummary, error) {
	rootIDs := make([]int64, 0, len(rows))
	for _, r := range rows {
		rootIDs = append(rootIDs, r.ID)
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

	itemCountRows, err := rq.CountCollectionSubtreeItemsByRootIDs(ctx, rootIDs)
	if err != nil {
		return nil, fmt.Errorf("collections: batch count subtree items: %w", err)
	}
	itemCountByID := make(map[int64]int, len(itemCountRows))
	for _, ir := range itemCountRows {
		itemCountByID[ir.CollectionID] = int(ir.TotalItems)
	}

	childCountRows, err := rq.CountChildCollectionsByParentIDs(ctx, rootIDs)
	if err != nil {
		return nil, fmt.Errorf("collections: batch count direct children: %w", err)
	}
	childCountByID := make(map[int64]int, len(childCountRows))
	for _, cc := range childCountRows {
		childCountByID[cc.ParentCollectionID] = int(cc.ChildCount)
	}

	containsSet := make(map[int64]bool)
	if hasContainsFilter && containsEntryID.Valid {
		ids, err := rq.ListRootIDsContainingEntry(ctx, sqlcgen.ListRootIDsContainingEntryParams{
			RootIds: rootIDs, EntryID: containsEntryID.Int64,
		})
		if err != nil {
			return nil, fmt.Errorf("collections: batch check subtree contains entry: %w", err)
		}
		for _, id := range ids {
			containsSet[id] = true
		}
	}

	localeRows, err := rq.ListCollectionLocalesByCollectionIDs(ctx, rootIDs)
	if err != nil {
		return nil, fmt.Errorf("collections: batch list locales: %w", err)
	}
	localesByID := make(map[int64][]string, len(rootIDs))
	for _, lr := range localeRows {
		localesByID[lr.CollectionID] = append(localesByID[lr.CollectionID], lr.Locale)
	}

	out := make([]CollectionSummary, 0, len(rows))
	for _, r := range rows {
		ownerID, _ := db.NewUserID(r.OwnerUserID)
		vis := authz.CollectionVisibility(r.Visibility.String)
		role := roleByID[r.ID]
		access := authz.CollectionAccess{
			OwnerUserID: ownerID,
			Visibility:  vis,
			MemberRole:  role,
			IsChildUnit: false,
		}

		var containsPtr *bool
		if hasContainsFilter {
			v := containsSet[r.ID]
			containsPtr = &v
		}

		rec := collectionRecord{
			Title:                    r.Title,
			DefaultIncludeComponents: r.DefaultIncludeComponents,
			DefaultSkipEarlierItems:  r.DefaultSkipEarlierItems,
			PrimaryLocale:            r.PrimaryLocale,
		}
		rootLocs := localesByID[r.ID]
		if len(rootLocs) == 0 {
			if r.PrimaryLocale.Valid && r.PrimaryLocale.String != "" {
				rootLocs = []string{r.PrimaryLocale.String}
			} else {
				rootLocs = []string{DefaultLocale}
			}
		}
		settings := rec.toSettings(rootLocs)
		effective := resolveEffectiveSettings([]collectionRecord{rec}, rootLocs)

		descDoc, parseErr := richtext.ParseStored(r.Description)
		if parseErr != nil {
			return nil, fmt.Errorf("collections: parse stored description: %w", parseErr)
		}

		out = append(out, CollectionSummary{
			ID:                r.PublicID,
			Title:             r.Title,
			Description:       descDoc,
			Visibility:        vis,
			PublishedAt:       nullUnixPtr(r.PublishedAt),
			Owner:             OwnerSummary{ID: r.OwnerPublicID, Username: r.OwnerUsername, DisplayName: r.OwnerDisplayName},
			MyRole:            role,
			IsSubscribed:      subSet[r.ID],
			ItemCount:         itemCountByID[r.ID],
			ChildCount:        childCountByID[r.ID],
			SubscriberCount:   subCountByID[r.ID],
			ContainsEntry:     containsPtr,
			Settings:          settings,
			EffectiveSettings: effective,
			Permissions:       authz.EffectiveCollectionPermissions(actor, access),
			CreatedAt:         time.Unix(r.CreatedAt, 0).UTC(),
			UpdatedAt:         time.Unix(r.UpdatedAt, 0).UTC(),
		})
	}
	return out, nil
}

// Create creates a new root collection or, when input.ParentID is set, a child collection.
func (s *Service) Create(ctx context.Context, actor authz.Principal, input CreateInput) (CollectionDetail, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return CollectionDetail{}, err
	}

	if input.ParentID != nil && strings.TrimSpace(*input.ParentID) != "" {
		parentPubID := strings.TrimSpace(*input.ParentID)
		if !publicid.IsValid(parentPubID) {
			return CollectionDetail{}, &ValidationError{
				Issues: []ValidationIssue{{Field: "parentId", Code: "collection.invalid_id"}},
			}
		}
		if input.Visibility != "" {
			return CollectionDetail{}, &ValidationError{
				Issues: []ValidationIssue{{Field: "visibility", Code: "collection.visibility.root_only"}},
			}
		}
		return s.CreateChild(ctx, actor, parentPubID, CreateChildInput{
			Title:       input.Title,
			Description: input.Description,
			Settings:    input.Settings,
		})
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
	if !vis.Valid() {
		issues = append(issues, ValidationIssue{Field: "visibility", Code: "collection.visibility.invalid"})
	}
	title, titleIssues := validateTitle(input.Title)
	issues = append(issues, titleIssues...)
	desc, descIssues := validateDescription(input.Description)
	issues = append(issues, descIssues...)

	rootSettings, settingsIssues := resolveRootCreateSettings(input.Settings)
	issues = append(issues, settingsIssues...)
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
			PublicID:                 pubID,
			OwnerUserID:              actor.UserID.Int64(),
			Title:                    title,
			Description:              desc.MarshalCanonical(),
			Visibility:               sql.NullString{String: string(vis), Valid: true},
			PublishedAt:              publishedAt,
			DefaultIncludeComponents: rootSettings.defaultIncludeComponents,
			DefaultSkipEarlierItems:  rootSettings.defaultSkipEarlierItems,
			PrimaryLocale:            rootSettings.primaryLocale,
			CreatedAt:                nowUnix,
			UpdatedAt:                nowUnix,
		})
		if err != nil {
			return fmt.Errorf("collections: insert root collection: %w", err)
		}
		for _, loc := range rootSettings.enabledLocales {
			if err := q.InsertCollectionLocale(ctx, sqlcgen.InsertCollectionLocaleParams{
				CollectionID: created.ID,
				Locale:       loc,
				CreatedAt:    nowUnix,
			}); err != nil {
				return fmt.Errorf("collections: insert collection locale: %w", err)
			}
		}

		res, err := resolveCollectionAccess(ctx, q, actor, created.PublicID)
		if err != nil {
			return err
		}
		detail, err = s.hydrateDetail(ctx, q, actor, res)
		return err
	})
	if err != nil {
		return CollectionDetail{}, err
	}

	s.logger.InfoContext(ctx, "collection created",
		slog.String("collection_id", detail.ID),
		slog.String("visibility", string(detail.Visibility)),
	)
	return detail, nil
}

type sqlSettingsValues struct {
	defaultIncludeComponents sql.NullString
	defaultSkipEarlierItems  sql.NullInt64
	primaryLocale            sql.NullString
	enabledLocales           []string
	localesChanged           bool
}

func normalizeEnabledLocales(raw []string, field string) ([]string, []ValidationIssue) {
	var issues []ValidationIssue
	out := make([]string, 0, len(raw))
	for i, loc := range raw {
		clean := strings.ToLower(strings.TrimSpace(loc))
		if !entryoverlay.SupportedLocale(clean) {
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("%s[%d]", field, i),
				Code:  "collection.settings.locale_invalid",
			})
			continue
		}
		if !slices.Contains(out, clean) {
			out = append(out, clean)
		}
	}
	slices.Sort(out)
	return out, issues
}

func resolveRootCreateSettings(in *CreateSettingsInput) (sqlSettingsValues, []ValidationIssue) {
	out := sqlSettingsValues{
		defaultIncludeComponents: sql.NullString{String: string(IncludeComponentsNone), Valid: true},
		defaultSkipEarlierItems:  sql.NullInt64{Int64: 1, Valid: true},
		primaryLocale:            sql.NullString{String: DefaultLocale, Valid: true},
		enabledLocales:           []string{DefaultLocale},
	}
	if in == nil {
		return out, nil
	}
	var issues []ValidationIssue
	if in.DefaultIncludeComponents != nil {
		if !in.DefaultIncludeComponents.Valid() {
			issues = append(issues, ValidationIssue{
				Field: "settings.defaultIncludeComponents",
				Code:  "collection.settings.include_components_invalid",
			})
		} else {
			out.defaultIncludeComponents = sql.NullString{String: string(*in.DefaultIncludeComponents), Valid: true}
		}
	}
	if in.DefaultSkipEarlierItems != nil {
		out.defaultSkipEarlierItems = sql.NullInt64{Int64: boolToInt64(*in.DefaultSkipEarlierItems), Valid: true}
	}
	if in.EnabledLocales != nil {
		if len(in.EnabledLocales) == 0 {
			issues = append(issues, ValidationIssue{
				Field: "settings.enabledLocales",
				Code:  "collection.settings.locales_required",
			})
		} else {
			locs, locIssues := normalizeEnabledLocales(in.EnabledLocales, "settings.enabledLocales")
			issues = append(issues, locIssues...)
			if len(locs) > 0 {
				out.enabledLocales = locs
			}
		}
	}
	if in.PrimaryLocale != nil {
		pLoc := strings.ToLower(strings.TrimSpace(*in.PrimaryLocale))
		if !entryoverlay.SupportedLocale(pLoc) {
			issues = append(issues, ValidationIssue{
				Field: "settings.primaryLocale",
				Code:  "collection.settings.locale_invalid",
			})
		} else {
			if len(in.EnabledLocales) == 0 {
				out.enabledLocales = []string{pLoc}
			} else if len(out.enabledLocales) > 0 && !slices.Contains(out.enabledLocales, pLoc) {
				issues = append(issues, ValidationIssue{
					Field: "settings.primaryLocale",
					Code:  "collection.settings.primary_locale_not_enabled",
				})
			}
			out.primaryLocale = sql.NullString{String: pLoc, Valid: true}
		}
	} else if len(out.enabledLocales) > 0 && !slices.Contains(out.enabledLocales, out.primaryLocale.String) {
		out.primaryLocale = sql.NullString{String: out.enabledLocales[0], Valid: true}
	}
	return out, issues
}

func resolveChildCreateSettings(in *CreateSettingsInput) (sqlSettingsValues, []ValidationIssue) {
	var out sqlSettingsValues
	if in == nil {
		return out, nil
	}
	var issues []ValidationIssue
	if in.DefaultIncludeComponents != nil {
		if !in.DefaultIncludeComponents.Valid() {
			issues = append(issues, ValidationIssue{
				Field: "settings.defaultIncludeComponents",
				Code:  "collection.settings.include_components_invalid",
			})
		} else {
			out.defaultIncludeComponents = sql.NullString{String: string(*in.DefaultIncludeComponents), Valid: true}
		}
	}
	if in.DefaultSkipEarlierItems != nil {
		out.defaultSkipEarlierItems = sql.NullInt64{Int64: boolToInt64(*in.DefaultSkipEarlierItems), Valid: true}
	}
	if in.EnabledLocales != nil {
		issues = append(issues, ValidationIssue{
			Field: "settings.enabledLocales",
			Code:  "collection.settings.locales_root_only",
		})
	}
	if in.PrimaryLocale != nil {
		issues = append(issues, ValidationIssue{
			Field: "settings.primaryLocale",
			Code:  "collection.settings.locales_root_only",
		})
	}
	return out, issues
}

// Get returns full details for any collection node in the tree.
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
	res, err := resolveCollectionAccess(ctx, rq, actor, collectionID)
	if err != nil {
		return CollectionDetail{}, err
	}
	if err := authz.CanViewCollection(actor, res.access); err != nil {
		return CollectionDetail{}, err
	}
	return s.hydrateDetail(ctx, rq, actor, res)
}

func (s *Service) hydrateDetail(
	ctx context.Context,
	q *sqlcgen.Queries,
	actor authz.Principal,
	res resolvedCollection,
) (CollectionDetail, error) {
	target := res.target
	root := res.root
	access := res.access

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

	itemCount64, err := q.CountCollectionItems(ctx, target.ID)
	if err != nil {
		return CollectionDetail{}, fmt.Errorf("collections: count items: %w", err)
	}
	totalItemCount64, err := q.CountCollectionSubtreeItems(ctx, target.ID)
	if err != nil {
		return CollectionDetail{}, fmt.Errorf("collections: count subtree items: %w", err)
	}
	subtreeRows, err := q.ListCollectionSubtree(ctx, target.ID)
	if err != nil {
		return CollectionDetail{}, fmt.Errorf("collections: list subtree: %w", err)
	}
	totalChildCount := max(0, len(subtreeRows)-1)

	rawChildren, err := q.ListChildCollections(ctx, target.ID)
	if err != nil {
		return CollectionDetail{}, fmt.Errorf("collections: list direct children: %w", err)
	}
	children := make([]ChildCollectionSummary, 0, len(rawChildren))
	if len(rawChildren) > 0 {
		childIDs := make([]int64, 0, len(rawChildren))
		for _, ch := range rawChildren {
			childIDs = append(childIDs, ch.ID)
		}

		directItemRows, err := q.CountCollectionItemsByCollectionIDs(ctx, childIDs)
		if err != nil {
			return CollectionDetail{}, fmt.Errorf("collections: batch count child items: %w", err)
		}
		directItemCounts := make(map[int64]int, len(directItemRows))
		for _, r := range directItemRows {
			directItemCounts[r.CollectionID] = int(r.ItemCount)
		}

		subtreeItemRows, err := q.CountCollectionSubtreeItemsByRootIDs(ctx, childIDs)
		if err != nil {
			return CollectionDetail{}, fmt.Errorf("collections: batch count child subtree items: %w", err)
		}
		subtreeItemCounts := make(map[int64]int, len(subtreeItemRows))
		for _, r := range subtreeItemRows {
			subtreeItemCounts[r.CollectionID] = int(r.TotalItems)
		}

		grandchildRows, err := q.CountChildCollectionsByParentIDs(ctx, childIDs)
		if err != nil {
			return CollectionDetail{}, fmt.Errorf("collections: batch count grandchildren: %w", err)
		}
		grandchildCounts := make(map[int64]int, len(grandchildRows))
		for _, r := range grandchildRows {
			grandchildCounts[r.ParentCollectionID] = int(r.ChildCount)
		}

		for _, ch := range rawChildren {
			chRec := collectionRecord{
				Title:                    ch.Title,
				ParentCollectionID:       sql.NullInt64{Int64: target.ID, Valid: true},
				DefaultIncludeComponents: ch.DefaultIncludeComponents,
				DefaultSkipEarlierItems:  ch.DefaultSkipEarlierItems,
			}
			chSettings := chRec.toSettings(nil)
			chEffective := applyNodeSettings(res.effective, chSettings)
			chDesc, parseErr := richtext.ParseStored(ch.Description)
			if parseErr != nil {
				return CollectionDetail{}, fmt.Errorf("collections: parse stored child description: %w", parseErr)
			}
			children = append(children, ChildCollectionSummary{
				ID:                ch.PublicID,
				Title:             ch.Title,
				Description:       chDesc,
				Position:          int(ch.SortOrder),
				ItemCount:         directItemCounts[ch.ID],
				TotalItemCount:    subtreeItemCounts[ch.ID],
				ChildCount:        grandchildCounts[ch.ID],
				Settings:          chSettings,
				EffectiveSettings: chEffective,
				UpdatedAt:         time.Unix(ch.UpdatedAt, 0).UTC(),
			})
		}
	}

	ancestors := make([]CollectionAncestorRef, 0, max(0, len(res.chain)-1))
	for i := 0; i+1 < len(res.chain); i++ {
		anc := res.chain[i]
		ancestors = append(ancestors, CollectionAncestorRef{
			ID:    anc.PublicID,
			Title: anc.Title,
			Depth: i,
		})
	}

	var parentID *string
	var position *int
	var prevSibling *CollectionNavRef
	var nextSibling *CollectionNavRef
	var earlierCount int

	if target.ParentCollectionID.Valid && len(res.chain) >= 2 {
		pid := res.chain[len(res.chain)-2].PublicID
		parentID = &pid
		if target.SortOrder.Valid {
			pos := int(target.SortOrder.Int64)
			position = &pos
		}

		siblings, err := q.ListChildCollections(ctx, target.ParentCollectionID.Int64)
		if err != nil {
			return CollectionDetail{}, fmt.Errorf("collections: list sibling collections: %w", err)
		}
		for i, sib := range siblings {
			if sib.ID == target.ID {
				if i > 0 {
					pos := int(siblings[i-1].SortOrder)
					prevSibling = &CollectionNavRef{
						ID:       siblings[i-1].PublicID,
						Title:    siblings[i-1].Title,
						Depth:    res.depth,
						Position: &pos,
					}
				}
				if i+1 < len(siblings) {
					pos := int(siblings[i+1].SortOrder)
					nextSibling = &CollectionNavRef{
						ID:       siblings[i+1].PublicID,
						Title:    siblings[i+1].Title,
						Depth:    res.depth,
						Position: &pos,
					}
				}
				break
			}
		}

		earlierRows, err := q.ListEarlierTreeCollections(ctx, target.ID)
		if err != nil {
			return CollectionDetail{}, fmt.Errorf("collections: list earlier tree collections: %w", err)
		}
		earlierCount = len(earlierRows)
	}

	targetDesc, parseErr := richtext.ParseStored(target.Description)
	if parseErr != nil {
		return CollectionDetail{}, fmt.Errorf("collections: parse stored description: %w", parseErr)
	}

	return CollectionDetail{
		ID:                     target.PublicID,
		ParentID:               parentID,
		Title:                  target.Title,
		Description:            targetDesc,
		Visibility:             access.Visibility,
		PublishedAt:            nullUnixPtr(root.PublishedAt),
		Owner:                  OwnerSummary{ID: root.OwnerPublicID, Username: root.OwnerUsername, DisplayName: root.OwnerDisplayName},
		MyRole:                 access.MemberRole,
		IsSubscribed:           isSubscribed,
		Depth:                  res.depth,
		Position:               position,
		ItemCount:              int(itemCount64),
		TotalItemCount:         int(totalItemCount64),
		ChildCount:             len(children),
		TotalChildCount:        totalChildCount,
		SubscriberCount:        subscriberCount,
		EarlierCollectionCount: earlierCount,
		Ancestors:              ancestors,
		Children:               children,
		PrevSibling:            prevSibling,
		NextSibling:            nextSibling,
		Settings:               target.toSettings(res.enabledLocales),
		EffectiveSettings:      res.effective,
		Permissions:            authz.EffectiveCollectionPermissions(actor, access),
		CreatedAt:              time.Unix(target.CreatedAt, 0).UTC(),
		UpdatedAt:              time.Unix(target.UpdatedAt, 0).UTC(),
	}, nil
}

// Patch updates metadata, visibility (root only), position (child only), or settings overrides.
func (s *Service) Patch(ctx context.Context, actor authz.Principal, collectionID string, input PatchInput) (CollectionDetail, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return CollectionDetail{}, err
	}
	if !publicid.IsValid(collectionID) {
		return CollectionDetail{}, ErrInvalidID
	}

	var detail CollectionDetail
	var unpublishedPruned int64
	var mutated bool
	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		res, err := resolveCollectionAccess(ctx, q, actor, collectionID)
		if err != nil {
			return err
		}
		target := res.target
		access := res.access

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
			return ErrPositionChildOnly
		}

		hasSettingsChange := input.Settings != nil && hasAnySettingPatch(input.Settings)
		if input.HasTitle || input.HasDescription || input.HasPosition || hasSettingsChange || !input.HasVisibility {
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
				nextDesc = ""
			} else {
				cleanDesc, dIssues := validateDescription(input.Description)
				issues = append(issues, dIssues...)
				nextDesc = cleanDesc.MarshalCanonical()
			}
		}

		if input.HasPosition && input.PositionNull {
			issues = append(issues, ValidationIssue{Field: "position", Code: "collection.child.position_invalid"})
		}

		nextSettings, sIssues := patchSQLSettings(target, !access.IsChildUnit, res.enabledLocales, input.Settings)
		issues = append(issues, sIssues...)

		if len(issues) > 0 {
			return &ValidationError{Issues: issues}
		}

		nowUnix := s.nowFn().UTC().Unix()

		if access.IsChildUnit && input.HasPosition {
			if err := moveSortOrderPosition(
				childSortOrderOps(ctx, q, target.ParentCollectionID.Int64, nowUnix),
				target.ID,
				input.Position,
				authz.ErrNotFound,
				"collection.child.position_invalid",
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

		mutated = input.HasTitle || input.HasDescription || input.HasVisibility || input.HasPosition || hasSettingsChange
		if mutated {
			if _, err := q.UpdateCollection(ctx, sqlcgen.UpdateCollectionParams{
				Title:                    nextTitle,
				Description:              nextDesc,
				Visibility:               nextVis,
				PublishedAt:              nextPublishedAt,
				DefaultIncludeComponents: nextSettings.defaultIncludeComponents,
				DefaultSkipEarlierItems:  nextSettings.defaultSkipEarlierItems,
				PrimaryLocale:            nextSettings.primaryLocale,
				UpdatedAt:                nowUnix,
				ID:                       target.ID,
			}); err != nil {
				return fmt.Errorf("collections: update collection: %w", err)
			}
			if !access.IsChildUnit && nextSettings.localesChanged {
				if _, err := q.DeleteCollectionLocales(ctx, target.ID); err != nil {
					return fmt.Errorf("collections: delete collection locales: %w", err)
				}
				for _, loc := range nextSettings.enabledLocales {
					if err := q.InsertCollectionLocale(ctx, sqlcgen.InsertCollectionLocaleParams{
						CollectionID: target.ID,
						Locale:       loc,
						CreatedAt:    nowUnix,
					}); err != nil {
						return fmt.Errorf("collections: insert collection locale: %w", err)
					}
				}
			}
			if err := touchAncestorsUpdatedAt(ctx, q, res.chain[:len(res.chain)-1], nowUnix); err != nil {
				return err
			}
		}

		updatedRes, err := resolveCollectionAccess(ctx, q, actor, collectionID)
		if err != nil {
			return err
		}
		detail, err = s.hydrateDetail(ctx, q, actor, updatedRes)
		return err
	})
	if err != nil {
		return CollectionDetail{}, err
	}

	if mutated {
		s.logger.InfoContext(ctx, "collection updated",
			slog.String("collection_id", detail.ID),
			slog.String("visibility", string(detail.Visibility)),
			slog.Int64("pruned_subscriptions", unpublishedPruned),
		)
	}
	return detail, nil
}

func hasAnySettingPatch(s *PatchSettingsInput) bool {
	if s == nil {
		return false
	}
	return s.HasDefaultIncludeComponents ||
		s.HasDefaultSkipEarlierItems ||
		s.HasEnabledLocales ||
		s.HasPrimaryLocale
}

func patchSQLSettings(target collectionRecord, isRoot bool, currentLocales []string, s *PatchSettingsInput) (sqlSettingsValues, []ValidationIssue) {
	out := sqlSettingsValues{
		defaultIncludeComponents: target.DefaultIncludeComponents,
		defaultSkipEarlierItems:  target.DefaultSkipEarlierItems,
		primaryLocale:            target.PrimaryLocale,
		enabledLocales:           slices.Clone(currentLocales),
	}
	if s == nil {
		return out, nil
	}

	var issues []ValidationIssue
	if s.HasDefaultIncludeComponents {
		switch {
		case s.DefaultIncludeComponentsNull:
			if isRoot {
				issues = append(issues, ValidationIssue{
					Field: "settings.defaultIncludeComponents",
					Code:  "collection.settings.root_cannot_inherit",
				})
			} else {
				out.defaultIncludeComponents = sql.NullString{}
			}
		case !s.DefaultIncludeComponents.Valid():
			issues = append(issues, ValidationIssue{
				Field: "settings.defaultIncludeComponents",
				Code:  "collection.settings.include_components_invalid",
			})
		default:
			out.defaultIncludeComponents = sql.NullString{String: string(s.DefaultIncludeComponents), Valid: true}
		}
	}

	applyBoolPatch := func(has, isNull, val bool, field string, dst *sql.NullInt64) {
		if !has {
			return
		}
		if isNull {
			if isRoot {
				issues = append(issues, ValidationIssue{
					Field: field,
					Code:  "collection.settings.root_cannot_inherit",
				})
			} else {
				*dst = sql.NullInt64{}
			}
			return
		}
		*dst = sql.NullInt64{Int64: boolToInt64(val), Valid: true}
	}

	applyBoolPatch(s.HasDefaultSkipEarlierItems, s.DefaultSkipEarlierItemsNull, s.DefaultSkipEarlierItems,
		"settings.defaultSkipEarlierItems", &out.defaultSkipEarlierItems)

	if s.HasEnabledLocales {
		switch {
		case !isRoot:
			issues = append(issues, ValidationIssue{
				Field: "settings.enabledLocales",
				Code:  "collection.settings.locales_root_only",
			})
		case s.EnabledLocalesNull:
			issues = append(issues, ValidationIssue{
				Field: "settings.enabledLocales",
				Code:  "collection.settings.root_cannot_inherit",
			})
		case len(s.EnabledLocales) == 0:
			issues = append(issues, ValidationIssue{
				Field: "settings.enabledLocales",
				Code:  "collection.settings.locales_required",
			})
		default:
			locs, locIssues := normalizeEnabledLocales(s.EnabledLocales, "settings.enabledLocales")
			issues = append(issues, locIssues...)
			if len(locs) > 0 {
				out.enabledLocales = locs
				out.localesChanged = true
			}
		}
	}

	if s.HasPrimaryLocale {
		switch {
		case !isRoot:
			issues = append(issues, ValidationIssue{
				Field: "settings.primaryLocale",
				Code:  "collection.settings.locales_root_only",
			})
		case s.PrimaryLocaleNull:
			issues = append(issues, ValidationIssue{
				Field: "settings.primaryLocale",
				Code:  "collection.settings.root_cannot_inherit",
			})
		default:
			pLoc := strings.ToLower(strings.TrimSpace(s.PrimaryLocale))
			switch {
			case !entryoverlay.SupportedLocale(pLoc):
				issues = append(issues, ValidationIssue{
					Field: "settings.primaryLocale",
					Code:  "collection.settings.locale_invalid",
				})
			case len(out.enabledLocales) > 0 && !slices.Contains(out.enabledLocales, pLoc):
				issues = append(issues, ValidationIssue{
					Field: "settings.primaryLocale",
					Code:  "collection.settings.primary_locale_not_enabled",
				})
			default:
				out.primaryLocale = sql.NullString{String: pLoc, Valid: true}
			}
		}
	} else if isRoot && out.localesChanged && len(out.enabledLocales) > 0 && !slices.Contains(out.enabledLocales, out.primaryLocale.String) {
		out.primaryLocale = sql.NullString{String: out.enabledLocales[0], Valid: true}
	}

	return out, issues
}

// Delete removes a root or child collection (cascading descendants/items/overlays/members/subscriptions).
func (s *Service) Delete(ctx context.Context, actor authz.Principal, collectionID string) error {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return err
	}
	if !publicid.IsValid(collectionID) {
		return ErrInvalidID
	}

	var isChild bool
	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		res, err := resolveCollectionAccess(ctx, q, actor, collectionID)
		if err != nil {
			return err
		}
		if err := authz.CanDeleteCollection(actor, res.access); err != nil {
			return err
		}
		isChild = res.access.IsChildUnit

		affected, err := q.DeleteCollectionByID(ctx, res.target.ID)
		if err != nil {
			return fmt.Errorf("collections: delete collection: %w", err)
		}
		if affected == 0 {
			return authz.ErrNotFound
		}

		if res.target.ParentCollectionID.Valid {
			nowUnix := s.nowFn().UTC().Unix()
			if _, err := compactSortOrdersIfNeeded(childSortOrderOps(ctx, q, res.target.ParentCollectionID.Int64, nowUnix)); err != nil {
				return err
			}
			if err := touchAncestorsUpdatedAt(ctx, q, res.chain[:len(res.chain)-1], nowUnix); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}

	s.logger.InfoContext(ctx, "collection deleted",
		slog.String("collection_id", collectionID),
		slog.Bool("is_child", isChild),
	)
	return nil
}

// Clone deep-clones a collection subtree (and all items + item overlays) into a new private root collection.
func (s *Service) Clone(ctx context.Context, actor authz.Principal, collectionID string, input CloneInput) (CollectionDetail, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return CollectionDetail{}, err
	}
	if !publicid.IsValid(collectionID) {
		return CollectionDetail{}, ErrInvalidID
	}

	var detail CollectionDetail
	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		res, err := resolveCollectionAccess(ctx, q, actor, collectionID)
		if err != nil {
			return err
		}
		if err := authz.CanCloneCollection(actor, res.access); err != nil {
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
		title := res.target.Title
		if input.Title != nil {
			cleanTitle, tIssues := validateTitle(*input.Title)
			issues = append(issues, tIssues...)
			title = cleanTitle
		}
		desc := res.target.Description
		if input.HasDescription {
			cleanDesc, dIssues := validateDescription(input.Description)
			issues = append(issues, dIssues...)
			desc = cleanDesc.MarshalCanonical()
		}
		if len(issues) > 0 {
			return &ValidationError{Issues: issues}
		}

		nowUnix := s.nowFn().UTC().Unix()
		var addedBy sql.NullInt64
		if actor.UserID.Valid() {
			addedBy = sql.NullInt64{Int64: actor.UserID.Int64(), Valid: true}
		}

		var allowedCloneLocales []string
		if res.target.OwnerUserID != actor.UserID.Int64() {
			allowedCloneLocales = res.effective.EnabledLocales
		}
		clonedRootPubID, err := cloneSubtree(ctx, q, res.target.ID, nil, actor.UserID.Int64(), 0,
			&title, &desc, &res.effective, allowedCloneLocales, addedBy, input.IncludeNotes, nowUnix)
		if err != nil {
			return err
		}

		clonedRes, err := resolveCollectionAccess(ctx, q, actor, clonedRootPubID)
		if err != nil {
			return err
		}
		detail, err = s.hydrateDetail(ctx, q, actor, clonedRes)
		return err
	})
	if err != nil {
		return CollectionDetail{}, err
	}

	s.logger.InfoContext(ctx, "collection cloned",
		slog.String("source_id", collectionID),
		slog.String("collection_id", detail.ID),
	)
	return detail, nil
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
		res, err := resolveCollectionAccess(ctx, q, actor, collectionID)
		if err != nil {
			return err
		}
		if err := authz.CanSubscribeCollection(actor, res.access); err != nil {
			return err
		}
		if res.access.OwnerUserID.Valid() && actor.UserID == res.access.OwnerUserID {
			return ErrCannotSubscribeOwn
		}

		sub, err := q.UpsertCollectionSubscription(ctx, sqlcgen.UpsertCollectionSubscriptionParams{
			UserID:       actor.UserID.Int64(),
			CollectionID: res.target.ID,
			CreatedAt:    s.nowFn().UTC().Unix(),
		})
		if err != nil {
			return fmt.Errorf("collections: upsert subscription: %w", err)
		}
		out = Subscription{
			CollectionID: res.target.PublicID,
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
		res, err := resolveCollectionAccess(ctx, q, actor, collectionID)
		if err != nil {
			return err
		}
		if err := authz.CanSubscribeCollection(actor, res.access); err != nil {
			return err
		}

		affected, err := q.DeleteOwnCollectionSubscription(ctx, sqlcgen.DeleteOwnCollectionSubscriptionParams{
			UserID: actor.UserID.Int64(), CollectionID: res.target.ID,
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

func touchAncestorsUpdatedAt(ctx context.Context, q *sqlcgen.Queries, nodes []collectionRecord, nowUnix int64) error {
	seen := make(map[int64]struct{}, len(nodes))
	for _, n := range slices.Backward(nodes) {
		if _, dup := seen[n.ID]; dup {
			continue
		}
		seen[n.ID] = struct{}{}
		if _, err := q.TouchCollectionUpdatedAt(ctx, sqlcgen.TouchCollectionUpdatedAtParams{
			UpdatedAt: nowUnix, ID: n.ID,
		}); err != nil {
			return fmt.Errorf("collections: touch updated_at: %w", err)
		}
	}
	return nil
}
