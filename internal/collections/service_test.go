package collections_test

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/collections"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/internal/overlays"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
)

type testFixture struct {
	database   *db.DB
	overlaySvc *overlays.Service
	svc        *collections.Service
	owner      testUser
	editor     testUser
	viewer     testUser
	stranger   testUser
	curator    testUser
	admin      testUser
	disabled   testUser
}

type testUser struct {
	row       sqlcgen.CreateUserRow
	principal authz.Principal
}

func setupFixture(t *testing.T) *testFixture {
	t.Helper()
	ctx := t.Context()

	database, err := db.Open(ctx, filepath.Join(t.TempDir(), "collections_svc_test.db"))
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := database.Migrate(ctx); err != nil {
		t.Fatalf("db.Migrate: %v", err)
	}

	wq := database.WriteQueries()
	owner := createUser(t, wq, "usrOwner00000001", "hana", authz.RoleUser, false)
	editor := createUser(t, wq, "usrEditor0000001", "kenji", authz.RoleUser, false)
	viewer := createUser(t, wq, "usrViewer0000001", "mika", authz.RoleUser, false)
	stranger := createUser(t, wq, "usrStranger00001", "taro", authz.RoleUser, false)
	curator := createUser(t, wq, "usrCurator000001", "yumi", authz.RoleCurator, false)
	admin := createUser(t, wq, "usrAdmin00000001", "akira", authz.RoleAdmin, false)
	disabled := createUser(t, wq, "usrDisabled00001", "ghost", authz.RoleUser, true)

	logger := slog.New(slog.DiscardHandler)
	overlaySvc := overlays.NewService(database, logger)
	return &testFixture{
		database:   database,
		overlaySvc: overlaySvc,
		svc:        collections.NewService(database, overlaySvc, logger),
		owner:      owner,
		editor:     editor,
		viewer:     viewer,
		stranger:   stranger,
		curator:    curator,
		admin:      admin,
		disabled:   disabled,
	}
}

func createUser(t *testing.T, q *sqlcgen.Queries, pubID, username string, role authz.GlobalRole, disabled bool) testUser {
	t.Helper()
	ctx := t.Context()
	row, err := q.CreateUser(ctx, sqlcgen.CreateUserParams{
		PublicID:           pubID,
		Username:           username,
		UsernameNorm:       strings.ToLower(username),
		DisplayName:        strings.ToUpper(username[:1]) + username[1:],
		GlobalRole:         string(role),
		PasswordHash:       sql.NullString{String: "$argon2id$v=19$m=65536,t=2,p=1$salt$hash", Valid: true},
		PasswordUpdatedAt:  sql.NullInt64{Int64: 1000, Valid: true},
		MustChangePassword: 0,
	})
	if err != nil {
		t.Fatalf("CreateUser(%s): %v", username, err)
	}
	if disabled {
		if _, err := q.AdminUpdateUser(ctx, sqlcgen.AdminUpdateUserParams{
			GlobalRole:  string(role),
			DisplayName: row.DisplayName,
			DisabledAt:  sql.NullInt64{Int64: 2000, Valid: true},
			UpdatedAt:   2000,
			ID:          row.ID,
		}); err != nil {
			t.Fatalf("disable user(%s): %v", username, err)
		}
	}
	uid, err := db.NewUserID(row.ID)
	if err != nil {
		t.Fatalf("NewUserID: %v", err)
	}
	p, err := authz.Authenticated(uid, row.PublicID, row.ID, "ses"+row.PublicID, "bearer", role, false)
	if err != nil {
		t.Fatalf("authz.Authenticated: %v", err)
	}
	return testUser{row: row, principal: p}
}

func seedRadical(t *testing.T, database *db.DB, slug, char, nameEn string) (int64, string) {
	t.Helper()
	ctx := t.Context()
	pubID, err := publicid.New()
	if err != nil {
		t.Fatalf("publicid.New: %v", err)
	}
	wq := database.WriteQueries()
	entry, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
		PublicID: pubID, Kind: "radical",
	})
	if err != nil {
		t.Fatalf("CreateLexiconEntry: %v", err)
	}
	if _, err := wq.CreateRadical(ctx, sqlcgen.CreateRadicalParams{
		ID:           entry.ID,
		Slug:         slug,
		Character:    sql.NullString{String: char, Valid: char != ""},
		StrokeCount:  3,
		JapaneseName: nameEn,
	}); err != nil {
		t.Fatalf("CreateRadical: %v", err)
	}
	if _, err := wq.UpsertRadicalTranslation(ctx, sqlcgen.UpsertRadicalTranslationParams{
		RadicalID: entry.ID, Locale: "en", Name: nameEn, Mnemonic: "",
	}); err != nil {
		t.Fatalf("UpsertRadicalTranslation: %v", err)
	}
	return entry.ID, pubID
}

func seedKanji(t *testing.T, database *db.DB, char, meaningEn string, kangxiID *int64) (int64, string) {
	t.Helper()
	ctx := t.Context()
	pubID, err := publicid.New()
	if err != nil {
		t.Fatalf("publicid.New: %v", err)
	}
	wq := database.WriteQueries()
	entry, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
		PublicID: pubID, Kind: "kanji",
	})
	if err != nil {
		t.Fatalf("CreateLexiconEntry: %v", err)
	}
	var kx sql.NullInt64
	if kangxiID != nil {
		kx = sql.NullInt64{Int64: *kangxiID, Valid: true}
	}
	if _, err := wq.CreateKanji(ctx, sqlcgen.CreateKanjiParams{
		ID:              entry.ID,
		Character:       char,
		StrokeCount:     6,
		KangxiRadicalID: kx,
	}); err != nil {
		t.Fatalf("CreateKanji: %v", err)
	}
	if _, err := wq.InsertKanjiMeaning(ctx, sqlcgen.InsertKanjiMeaningParams{
		KanjiID: entry.ID, Locale: "en", Meaning: meaningEn, IsPrimary: 1, SortOrder: 0,
	}); err != nil {
		t.Fatalf("InsertKanjiMeaning: %v", err)
	}
	return entry.ID, pubID
}

func seedKanjiReading(t *testing.T, database *db.DB, kanjiID int64, rType, reading, okurigana string, primary, joyo bool, sortOrder int64) {
	t.Helper()
	var pInt, jInt int64
	if primary {
		pInt = 1
	}
	if joyo {
		jInt = 1
	}
	if _, err := database.WriteQueries().InsertKanjiReading(t.Context(), sqlcgen.InsertKanjiReadingParams{
		KanjiID:     kanjiID,
		ReadingType: rType,
		Reading:     reading,
		Okurigana:   okurigana,
		IsPrimary:   pInt,
		IsJoyo:      jInt,
		SortOrder:   sortOrder,
	}); err != nil {
		t.Fatalf("InsertKanjiReading: %v", err)
	}
}

func linkKanjiComponent(t *testing.T, database *db.DB, kanjiID, componentID int64, sortOrder int64) {
	t.Helper()
	if err := database.WriteQueries().InsertKanjiComponent(t.Context(), sqlcgen.InsertKanjiComponentParams{
		KanjiID: kanjiID, ComponentID: componentID, Role: "component", SortOrder: sortOrder,
	}); err != nil {
		t.Fatalf("InsertKanjiComponent: %v", err)
	}
}

func TestReBACRolesConcealmentAndTreeInheritance(t *testing.T) {
	ctx := t.Context()
	f := setupFixture(t)

	// Regular user cannot create directly as published.
	if _, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{
		Title:      "Public Attempt",
		Visibility: authz.VisibilityPublished,
	}); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("regular user publish on create = %v, want authz.ErrForbidden", err)
	}

	// Owner creates a private root deck and nested child deck.
	root, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{
		Title:       "Core Kanji Deck",
		Description: "Multi-level deck",
		Visibility:  authz.VisibilityPrivate,
	})
	if err != nil {
		t.Fatalf("Create root: %v", err)
	}
	child1, err := f.svc.CreateChild(ctx, f.owner.principal, root.ID, collections.CreateChildInput{
		Title:       "Chapter 1",
		Description: "Foundations",
	})
	if err != nil {
		t.Fatalf("CreateChild 1: %v", err)
	}
	// Grandchild created via Create with ParentID works too.
	grandchild, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{
		ParentID: &child1.ID,
		Title:    "Lesson 1.1",
	})
	if err != nil {
		t.Fatalf("Create grandchild: %v", err)
	}
	if grandchild.Depth != 2 || len(grandchild.Ancestors) != 2 {
		t.Fatalf("unexpected grandchild depth/ancestors: depth=%d ancestors=%+v", grandchild.Depth, grandchild.Ancestors)
	}

	// Share root with editor & viewer.
	if _, err := f.svc.AddMember(ctx, f.owner.principal, root.ID, collections.AddMemberInput{
		Username: f.editor.row.Username, Role: "editor",
	}); err != nil {
		t.Fatalf("AddMember editor: %v", err)
	}
	if _, err := f.svc.AddMember(ctx, f.owner.principal, root.ID, collections.AddMemberInput{
		Username: f.viewer.row.Username, Role: "viewer",
	}); err != nil {
		t.Fatalf("AddMember viewer: %v", err)
	}

	// Non-member stranger AND admin get 404 concealment on private root, child, and grandchild.
	for _, actor := range []authz.Principal{f.stranger.principal, f.admin.principal} {
		if _, err := f.svc.Get(ctx, actor, root.ID, "en"); !errors.Is(err, authz.ErrNotFound) {
			t.Fatalf("Get private root as %s = %v, want ErrNotFound", actor.PublicID, err)
		}
		if _, err := f.svc.Get(ctx, actor, grandchild.ID, "en"); !errors.Is(err, authz.ErrNotFound) {
			t.Fatalf("Get private grandchild as %s = %v, want ErrNotFound", actor.PublicID, err)
		}
		if _, err := f.svc.Patch(ctx, actor, child1.ID, collections.PatchInput{
			HasVisibility: true, Visibility: "published",
		}); !errors.Is(err, authz.ErrNotFound) {
			t.Fatalf("Patch private child visibility as %s = %v, want ErrNotFound", actor.PublicID, err)
		}
		if _, err := f.svc.Subscribe(ctx, actor, child1.ID); !errors.Is(err, authz.ErrNotFound) {
			t.Fatalf("Subscribe private child as %s = %v, want ErrNotFound", actor.PublicID, err)
		}
	}

	// Viewer inherits read access on grandchild, can subscribe to root, cannot edit/delete/manage members.
	grandView, err := f.svc.Get(ctx, f.viewer.principal, grandchild.ID, "en")
	if err != nil {
		t.Fatalf("viewer Get grandchild: %v", err)
	}
	if grandView.Permissions.CanEdit || grandView.Permissions.CanDelete || grandView.Permissions.CanManageMembers || grandView.Permissions.CanSubscribe || !grandView.Permissions.CanClone {
		t.Fatalf("unexpected viewer permissions on grandchild: %+v", grandView.Permissions)
	}
	if _, err := f.svc.CreateChild(ctx, f.viewer.principal, root.ID, collections.CreateChildInput{Title: "Nope"}); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("viewer CreateChild = %v, want ErrForbidden", err)
	}
	if _, err := f.svc.Subscribe(ctx, f.viewer.principal, root.ID); err != nil {
		t.Fatalf("viewer Subscribe root: %v", err)
	}

	// Editor inherits edit access to root and children, can create/delete child decks, cannot delete root or manage members.
	child2, err := f.svc.CreateChild(ctx, f.editor.principal, root.ID, collections.CreateChildInput{Title: "Chapter 2"})
	if err != nil {
		t.Fatalf("editor CreateChild: %v", err)
	}
	if err := f.svc.Delete(ctx, f.editor.principal, root.ID); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("editor Delete root = %v, want ErrForbidden", err)
	}
	if _, err := f.svc.ListMembers(ctx, f.editor.principal, root.ID); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("editor ListMembers = %v, want ErrForbidden", err)
	}
	if err := f.svc.Delete(ctx, f.editor.principal, child2.ID); err != nil {
		t.Fatalf("editor Delete child2: %v", err)
	}

	// Child rejects root-only operations with ErrNotRootCollection; root rejects position with ErrPositionChildOnly.
	if _, err := f.svc.Patch(ctx, f.owner.principal, child1.ID, collections.PatchInput{
		HasVisibility: true, Visibility: "private",
	}); !errors.Is(err, authz.ErrNotRootCollection) {
		t.Fatalf("Patch visibility on child = %v, want ErrNotRootCollection", err)
	}
	if _, err := f.svc.Patch(ctx, f.owner.principal, root.ID, collections.PatchInput{
		HasPosition: true, Position: 0,
	}); !errors.Is(err, collections.ErrPositionChildOnly) {
		t.Fatalf("Patch position on root = %v, want ErrPositionChildOnly", err)
	}
	if _, err := f.svc.ListMembers(ctx, f.owner.principal, child1.ID); !errors.Is(err, authz.ErrNotRootCollection) {
		t.Fatalf("ListMembers on child = %v, want ErrNotRootCollection", err)
	}
	if _, err := f.svc.Subscribe(ctx, f.owner.principal, child1.ID); !errors.Is(err, authz.ErrNotRootCollection) {
		t.Fatalf("Subscribe on child = %v, want ErrNotRootCollection", err)
	}

	// Both root and nested decks can directly hold items.
	_, radPub := seedRadical(t, f.database, "water", "水", "water")
	if res, err := f.svc.AddItems(ctx, f.owner.principal, root.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{{EntryID: radPub}},
	}); err != nil || len(res.Added) != 1 {
		t.Fatalf("AddItems on root = (%+v, %v), want 1 added", res, err)
	}

	// Regular owner cannot publish via Patch; demoted curator cannot re-publish via Patch.
	if _, err := f.svc.Patch(ctx, f.owner.principal, root.ID, collections.PatchInput{
		HasVisibility: true, Visibility: "published",
	}); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("regular owner Patch visibility=published = %v, want authz.ErrForbidden", err)
	}

	// Curator creates published deck; admin can moderate (edit, unpublish, delete) on published.
	pubRoot, err := f.svc.Create(ctx, f.curator.principal, collections.CreateInput{
		Title:      "Curated Deck",
		Visibility: authz.VisibilityPublished,
	})
	if err != nil {
		t.Fatalf("curator Create published deck: %v", err)
	}
	if pubRoot.PublishedAt == nil {
		t.Fatal("expected PublishedAt to be non-nil on published deck")
	}

	// Stranger subscribes to published deck; owner cannot self-subscribe.
	if _, err := f.svc.Subscribe(ctx, f.curator.principal, pubRoot.ID); !errors.Is(err, collections.ErrCannotSubscribeOwn) {
		t.Fatalf("owner Subscribe = %v, want ErrCannotSubscribeOwn", err)
	}
	if _, err := f.svc.Subscribe(ctx, f.stranger.principal, pubRoot.ID); err != nil {
		t.Fatalf("stranger Subscribe published: %v", err)
	}
	if _, err := f.svc.AddMember(ctx, f.curator.principal, pubRoot.ID, collections.AddMemberInput{
		Username: f.viewer.row.Username, Role: "viewer",
	}); err != nil {
		t.Fatalf("curator AddMember viewer: %v", err)
	}
	if _, err := f.svc.Subscribe(ctx, f.viewer.principal, pubRoot.ID); err != nil {
		t.Fatalf("viewer Subscribe published: %v", err)
	}

	// Admin unpublishes pubRoot -> stranger's subscription is pruned, active member viewer's subscription is preserved.
	unpublished, err := f.svc.Patch(ctx, f.admin.principal, pubRoot.ID, collections.PatchInput{
		HasVisibility: true, Visibility: "private",
	})
	if err != nil {
		t.Fatalf("admin unpublish: %v", err)
	}
	if unpublished.Visibility != authz.VisibilityPrivate || unpublished.PublishedAt != nil {
		t.Fatalf("expected private visibility and nil publishedAt, got %+v", unpublished)
	}
	if err := f.svc.Unsubscribe(ctx, f.stranger.principal, pubRoot.ID); !errors.Is(err, authz.ErrNotFound) {
		t.Fatalf("stranger after unpublish = %v, want ErrNotFound", err)
	}
	subCount, err := f.database.ReadQueries().CountCollectionSubscribers(ctx, func() int64 {
		r, _ := f.database.ReadQueries().GetCollectionByPublicID(ctx, pubRoot.ID)
		return r.ID
	}())
	if err != nil || subCount != 1 {
		t.Fatalf("subscribers after unpublish = (%d, %v), want 1 (member preserved)", subCount, err)
	}

	// Demoted curator: owner who loses curator role still has CanChangeVisibility=true while published, false once private.
	demotedCurator := f.curator.principal
	demotedCurator.GlobalRole = authz.RoleUser
	pub2, err := f.svc.Create(ctx, f.curator.principal, collections.CreateInput{
		Title: "Demoted Test", Visibility: authz.VisibilityPublished,
	})
	if err != nil {
		t.Fatalf("create pub2: %v", err)
	}
	gotDemoted, err := f.svc.Get(ctx, demotedCurator, pub2.ID, "en")
	if err != nil {
		t.Fatalf("Get pub2 as demoted curator: %v", err)
	}
	if !gotDemoted.Permissions.CanChangeVisibility {
		t.Fatal("expected demoted curator on published collection to have CanChangeVisibility=true (can unpublish)")
	}
	if _, err := f.svc.Patch(ctx, demotedCurator, pub2.ID, collections.PatchInput{
		HasVisibility: true, Visibility: "private",
	}); err != nil {
		t.Fatalf("demoted curator unpublish: %v", err)
	}
	gotDemotedPriv, _ := f.svc.Get(ctx, demotedCurator, pub2.ID, "en")
	if gotDemotedPriv.Permissions.CanChangeVisibility {
		t.Fatal("expected demoted curator on private collection to have CanChangeVisibility=false")
	}
	if _, err := f.svc.Patch(ctx, demotedCurator, pub2.ID, collections.PatchInput{
		HasVisibility: true, Visibility: "published",
	}); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("demoted curator re-publish = %v, want authz.ErrForbidden", err)
	}
}

func TestComponentExpansionCycleSafetyAndEarlierTreeItems(t *testing.T) {
	ctx := t.Context()
	f := setupFixture(t)

	rad1ID, rad1Pub := seedRadical(t, f.database, "water", "水", "water")
	rad2ID, rad2Pub := seedRadical(t, f.database, "speech", "言", "speech")
	rad3ID, rad3Pub := seedRadical(t, f.database, "sun", "日", "sun")
	subKID, subKPub := seedKanji(t, f.database, "古", "old", &rad3ID)
	linkKanjiComponent(t, f.database, subKID, rad2ID, 0)
	topKID, topKPub := seedKanji(t, f.database, "語", "word", &rad2ID)
	linkKanjiComponent(t, f.database, topKID, subKID, 0)

	cycAID, cycAPub := seedKanji(t, f.database, "甲", "cycleA", nil)
	cycBID, _ := seedKanji(t, f.database, "乙", "cycleB", nil)
	linkKanjiComponent(t, f.database, cycAID, cycBID, 0)
	linkKanjiComponent(t, f.database, cycBID, cycAID, 0)
	_ = rad1ID

	recursiveMode := collections.IncludeComponentsRecursive
	directMode := collections.IncludeComponentsDirect
	skipTrue := true
	skipFalse := false

	// 1. Recursive component expansion on standalone deck puts components strictly before kanji,
	// and when a component is also explicitly submitted later in entries[], it gets AddedAsComponent=false and its Note.
	deck, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Expansion Deck"})
	if err != nil {
		t.Fatalf("Create deck: %v", err)
	}
	res, err := f.svc.AddItems(ctx, f.owner.principal, deck.ID, collections.AddItemsInput{
		Locale: "en",
		Entries: []collections.AddItemEntryInput{
			{EntryID: topKPub, Note: "main kanji"},
			{EntryID: subKPub, Note: "explicit sub-kanji"},
			{EntryID: cycAPub, Note: "cycle safe"},
		},
		IncludeComponents: &recursiveMode,
	})
	if err != nil {
		t.Fatalf("AddItems recursive: %v", err)
	}
	gotOrder := make([]string, 0, len(res.Added))
	byID := make(map[string]collections.AddedCollectionItem, len(res.Added))
	for _, a := range res.Added {
		gotOrder = append(gotOrder, a.EntryID)
		byID[a.EntryID] = a
	}
	wantOrder := []string{rad2Pub, rad3Pub, subKPub, topKPub, cycAPub}
	if len(gotOrder) != 6 {
		t.Fatalf("added len = %d, got %+v", len(gotOrder), res.Added)
	}
	if !byID[rad2Pub].AddedAsComponent || !byID[rad3Pub].AddedAsComponent {
		t.Fatalf("expected rad2 and rad3 AddedAsComponent=true: %+v", byID)
	}
	if byID[subKPub].AddedAsComponent || byID[topKPub].AddedAsComponent || byID[cycAPub].AddedAsComponent {
		t.Fatalf("expected explicit targets AddedAsComponent=false: %+v", byID)
	}
	for i := range wantOrder[:4] {
		if gotOrder[i] != wantOrder[i] {
			t.Fatalf("recursive order[%d] = %s, want %s (full=%v)", i, gotOrder[i], wantOrder[i], gotOrder)
		}
	}
	itemsPage, err := f.svc.ListItems(ctx, f.owner.principal, deck.ID, collections.ListItemsFilter{Locale: "en"})
	if err != nil {
		t.Fatalf("ListItems: %v", err)
	}
	for _, it := range itemsPage.Items {
		if it.Entry.ID == subKPub && it.Note != "explicit sub-kanji" {
			t.Fatalf("expected explicit subK note preserved, got %q", it.Note)
		}
		if it.Entry.ID == rad2Pub && it.Note != "" {
			t.Fatalf("expected component rad2 note empty, got %q", it.Note)
		}
	}

	// 2. Direct expansion only expands depth 1 (rad2 + subK, NOT rad3).
	deckDirect, _ := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Direct Deck"})
	resDirect, err := f.svc.AddItems(ctx, f.owner.principal, deckDirect.ID, collections.AddItemsInput{
		Entries:           []collections.AddItemEntryInput{{EntryID: topKPub}},
		IncludeComponents: &directMode,
	})
	if err != nil {
		t.Fatalf("AddItems direct: %v", err)
	}
	if len(resDirect.Added) != 3 {
		t.Fatalf("direct added len = %d, want 3 (rad2, subK, topK); got %+v", len(resDirect.Added), resDirect.Added)
	}

	// 2b. Regression: direct expansion with [topK, subK] where topK -> subK -> rad3 emits rad3 before subK.
	deckDirectPair, _ := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Direct Pair Deck"})
	resDirectPair, err := f.svc.AddItems(ctx, f.owner.principal, deckDirectPair.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{
			{EntryID: topKPub, Note: "outer"},
			{EntryID: subKPub, Note: "inner"},
		},
		IncludeComponents: &directMode,
	})
	if err != nil {
		t.Fatalf("AddItems direct pair: %v", err)
	}
	wantDirectPair := []string{rad2Pub, rad3Pub, subKPub, topKPub}
	if len(resDirectPair.Added) != len(wantDirectPair) {
		t.Fatalf("direct pair added len = %d, want %d; got %+v", len(resDirectPair.Added), len(wantDirectPair), resDirectPair.Added)
	}
	for i, wantID := range wantDirectPair {
		if resDirectPair.Added[i].EntryID != wantID {
			t.Fatalf("direct pair order[%d] = %s, want %s (full=%+v)", i, resDirectPair.Added[i].EntryID, wantID, resDirectPair.Added)
		}
	}

	// 3. skipEarlierItems across pre-order tree (root -> c1 -> gc1 -> c2 -> c3):
	// Put rad2 in gc1 (child under c1), rad1 in c3 (later sibling). Adding to c2 skips rad2 (covered by gc1) and keeps rad1!
	treeRoot, _ := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Tree Root"})
	c1, _ := f.svc.CreateChild(ctx, f.owner.principal, treeRoot.ID, collections.CreateChildInput{Title: "C1"})
	gc1, _ := f.svc.CreateChild(ctx, f.owner.principal, c1.ID, collections.CreateChildInput{Title: "GC1"})
	c2, _ := f.svc.CreateChild(ctx, f.owner.principal, treeRoot.ID, collections.CreateChildInput{Title: "C2"})
	c3, _ := f.svc.CreateChild(ctx, f.owner.principal, treeRoot.ID, collections.CreateChildInput{Title: "C3"})

	if _, err := f.svc.AddItems(ctx, f.owner.principal, gc1.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{{EntryID: rad2Pub}},
	}); err != nil {
		t.Fatalf("add to gc1: %v", err)
	}
	if _, err := f.svc.AddItems(ctx, f.owner.principal, c3.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{{EntryID: rad1Pub}},
	}); err != nil {
		t.Fatalf("add to c3: %v", err)
	}

	resC2, err := f.svc.AddItems(ctx, f.owner.principal, c2.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{
			{EntryID: topKPub},
			{EntryID: rad1Pub},
		},
		IncludeComponents: &recursiveMode,
		SkipEarlierItems:  &skipTrue,
	})
	if err != nil {
		t.Fatalf("add to c2: %v", err)
	}
	if len(resC2.SkippedCoveredByEarlierItems) != 1 ||
		resC2.SkippedCoveredByEarlierItems[0].EntryID != rad2Pub ||
		resC2.SkippedCoveredByEarlierItems[0].CoveredByCollection.ID != gc1.ID {
		t.Fatalf("expected rad2 skipped as covered by gc1, got %+v", resC2.SkippedCoveredByEarlierItems)
	}
	foundRad1 := false
	for _, a := range resC2.Added {
		if a.EntryID == rad1Pub {
			foundRad1 = true
		}
	}
	if !foundRad1 {
		t.Fatalf("expected rad1 from later sibling c3 to be added to c2, got %+v", resC2.Added)
	}

	// With SkipEarlierItems=false, rad2 is inserted into c2 too.
	resC2Force, err := f.svc.AddItems(ctx, f.owner.principal, c2.ID, collections.AddItemsInput{
		Entries:          []collections.AddItemEntryInput{{EntryID: rad2Pub}},
		SkipEarlierItems: &skipFalse,
	})
	if err != nil {
		t.Fatalf("add to c2 skipEarlierItems=false: %v", err)
	}
	if len(resC2Force.Added) != 1 || resC2Force.Added[0].EntryID != rad2Pub {
		t.Fatalf("expected rad2 added when skipEarlierItems=false, got %+v", resC2Force)
	}

	// 4. Parent direct items cover child/grandchild items, AND earliest pre-order tie-breaker (root before c1).
	// Seed rad1 into treeRoot AND into c1 (force skipEarlierItems=false), then check presence & add on gc1 and c4:
	// - On gc1: covered by treeRoot (parent/ancestor).
	// - On c4: treeRoot, c1, c2, c3 all have rad1; earliest pre-order attribution must pick treeRoot (before c1).
	c4, _ := f.svc.CreateChild(ctx, f.owner.principal, treeRoot.ID, collections.CreateChildInput{Title: "C4"})
	if _, err := f.svc.AddItems(ctx, f.owner.principal, treeRoot.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{{EntryID: rad1Pub}},
	}); err != nil {
		t.Fatalf("add rad1 to treeRoot: %v", err)
	}
	if _, err := f.svc.AddItems(ctx, f.owner.principal, c1.ID, collections.AddItemsInput{
		Entries:          []collections.AddItemEntryInput{{EntryID: rad1Pub}},
		SkipEarlierItems: &skipFalse,
	}); err != nil {
		t.Fatalf("add rad1 to c1: %v", err)
	}
	presGC1, err := f.svc.CheckItemPresence(ctx, f.owner.principal, gc1.ID, []string{rad1Pub})
	if err != nil {
		t.Fatalf("CheckItemPresence gc1: %v", err)
	}
	if presGC1.CoveredByEarlier[rad1Pub].ID != treeRoot.ID {
		t.Fatalf("expected gc1 rad1 covered by treeRoot (%s), got %+v", treeRoot.ID, presGC1.CoveredByEarlier)
	}
	presC4, err := f.svc.CheckItemPresence(ctx, f.owner.principal, c4.ID, []string{rad1Pub})
	if err != nil {
		t.Fatalf("CheckItemPresence c4: %v", err)
	}
	if presC4.CoveredByEarlier[rad1Pub].ID != treeRoot.ID {
		t.Fatalf("expected tie-breaker on c4 to attribute rad1 to earliest treeRoot (%s) before c1 (%s), got %+v",
			treeRoot.ID, c1.ID, presC4.CoveredByEarlier)
	}
	resC4, err := f.svc.AddItems(ctx, f.owner.principal, c4.ID, collections.AddItemsInput{
		Entries:          []collections.AddItemEntryInput{{EntryID: rad1Pub}},
		SkipEarlierItems: &skipTrue,
	})
	if err != nil {
		t.Fatalf("AddItems c4 skipEarlierItems=true: %v", err)
	}
	if len(resC4.SkippedCoveredByEarlierItems) != 1 || resC4.SkippedCoveredByEarlierItems[0].CoveredByCollection.ID != treeRoot.ID {
		t.Fatalf("expected AddItems c4 to attribute rad1 skip to treeRoot (%s), got %+v", treeRoot.ID, resC4.SkippedCoveredByEarlierItems)
	}

	// 5. Per-entry includeComponents: "recursive" overriding collection/request default "none".
	noneMode := collections.IncludeComponentsNone
	otherKID, otherKPub := seedKanji(t, f.database, "泳", "swim", &rad1ID)
	_ = otherKID
	noneDeck, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{
		Title: "None Default Deck",
		Settings: &collections.CreateSettingsInput{
			DefaultIncludeComponents: &noneMode,
		},
	})
	if err != nil {
		t.Fatalf("Create noneDeck: %v", err)
	}
	resOverride, err := f.svc.AddItems(ctx, f.owner.principal, noneDeck.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{
			{EntryID: topKPub, IncludeComponents: &recursiveMode},
			{EntryID: otherKPub},
		},
	})
	if err != nil {
		t.Fatalf("AddItems per-entry recursive override: %v", err)
	}
	// topK expands recursively -> rad2, rad3, subK, topK (4); otherK uses default "none" -> only otherK (1) without rad1!
	if len(resOverride.Added) != 5 {
		t.Fatalf("expected 5 added (4 from recursive topK + 1 from none otherK), got %d: %+v", len(resOverride.Added), resOverride.Added)
	}
	for _, a := range resOverride.Added {
		if a.EntryID == rad1Pub {
			t.Fatalf("rad1 should NOT have been expanded for otherK inheriting none: %+v", resOverride.Added)
		}
	}
}

func TestSelfRadicalExclusionInComponentExpansion(t *testing.T) {
	ctx := t.Context()
	f := setupFixture(t)

	radTreeID, radTreePub := seedRadical(t, f.database, "tree", "木", "tree")
	kanjiTreeID, kanjiTreePub := seedKanji(t, f.database, "木", "tree", &radTreeID)
	linkKanjiComponent(t, f.database, kanjiTreeID, radTreeID, 0)
	if _, err := f.database.WriteQueries().UpsertRadicalOriginKanji(ctx, sqlcgen.UpsertRadicalOriginKanjiParams{
		RadicalID: radTreeID, KanjiID: kanjiTreeID,
	}); err != nil {
		t.Fatalf("UpsertRadicalOriginKanji(tree): %v", err)
	}

	radWaterVarID, _ := seedRadical(t, f.database, "water-var", "", "water-variant")
	kanjiWaterID, kanjiWaterPub := seedKanji(t, f.database, "水", "water", &radWaterVarID)
	linkKanjiComponent(t, f.database, kanjiWaterID, radWaterVarID, 0)
	if _, err := f.database.WriteQueries().UpsertRadicalOriginKanji(ctx, sqlcgen.UpsertRadicalOriginKanjiParams{
		RadicalID: radWaterVarID, KanjiID: kanjiWaterID,
	}); err != nil {
		t.Fatalf("UpsertRadicalOriginKanji(water-var): %v", err)
	}

	radFireID, radFirePub := seedRadical(t, f.database, "fire", "火", "fire")
	kanjiFireID, kanjiFirePub := seedKanji(t, f.database, "火", "fire", &radFireID)
	linkKanjiComponent(t, f.database, kanjiFireID, radFireID, 0)

	_, kanjiSakuraPub := seedKanji(t, f.database, "桜", "cherry blossom", &radTreeID)
	kanjiFlameID, kanjiFlamePub := seedKanji(t, f.database, "炎", "flame", nil)
	linkKanjiComponent(t, f.database, kanjiFlameID, radFireID, 0)

	kanjiForestID, kanjiForestPub := seedKanji(t, f.database, "林", "grove", nil)
	linkKanjiComponent(t, f.database, kanjiForestID, kanjiTreeID, 0)

	for _, mode := range []collections.IncludeComponentsMode{
		collections.IncludeComponentsDirect,
		collections.IncludeComponentsRecursive,
	} {
		m := mode
		deck, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{
			Title: fmt.Sprintf("Self-Rad-%s", mode),
		})
		if err != nil {
			t.Fatalf("Create deck (%s): %v", mode, err)
		}
		res, err := f.svc.AddItems(ctx, f.owner.principal, deck.ID, collections.AddItemsInput{
			Entries: []collections.AddItemEntryInput{
				{EntryID: kanjiTreePub},
				{EntryID: kanjiWaterPub},
				{EntryID: kanjiFirePub},
			},
			IncludeComponents: &m,
		})
		if err != nil {
			t.Fatalf("AddItems self-rad (%s): %v", mode, err)
		}
		want := []string{kanjiTreePub, kanjiWaterPub, kanjiFirePub}
		if len(res.Added) != len(want) {
			t.Fatalf("mode %s added len = %d, want %d; got %+v", mode, len(res.Added), len(want), res.Added)
		}
		for i, wantID := range want {
			if res.Added[i].EntryID != wantID || res.Added[i].AddedAsComponent {
				t.Fatalf("mode %s added[%d] = %+v, want EntryID=%s AddedAsComponent=false", mode, i, res.Added[i], wantID)
			}
		}

		compDeck, _ := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: fmt.Sprintf("Composite-%s", mode)})
		compRes, err := f.svc.AddItems(ctx, f.owner.principal, compDeck.ID, collections.AddItemsInput{
			Entries: []collections.AddItemEntryInput{
				{EntryID: kanjiSakuraPub},
				{EntryID: kanjiFlamePub},
			},
			IncludeComponents: &m,
		})
		if err != nil {
			t.Fatalf("AddItems composite (%s): %v", mode, err)
		}
		wantComp := []struct {
			id   string
			comp bool
		}{
			{radTreePub, true},
			{kanjiSakuraPub, false},
			{radFirePub, true},
			{kanjiFlamePub, false},
		}
		if len(compRes.Added) != len(wantComp) {
			t.Fatalf("composite %s len = %d, want %d", mode, len(compRes.Added), len(wantComp))
		}
		for i, w := range wantComp {
			if compRes.Added[i].EntryID != w.id || compRes.Added[i].AddedAsComponent != w.comp {
				t.Fatalf("composite %s[%d] = %+v, want (%s, %v)", mode, i, compRes.Added[i], w.id, w.comp)
			}
		}
	}

	recMode := collections.IncludeComponentsRecursive
	forestDeck, _ := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Forest-Recursive"})
	resForest, err := f.svc.AddItems(ctx, f.owner.principal, forestDeck.ID, collections.AddItemsInput{
		Entries:           []collections.AddItemEntryInput{{EntryID: kanjiForestPub}},
		IncludeComponents: &recMode,
	})
	if err != nil {
		t.Fatalf("AddItems forest recursive: %v", err)
	}
	if len(resForest.Added) != 2 ||
		resForest.Added[0].EntryID != kanjiTreePub || !resForest.Added[0].AddedAsComponent ||
		resForest.Added[1].EntryID != kanjiForestPub || resForest.Added[1].AddedAsComponent {
		t.Fatalf("forest recursive added = %+v, want [kanjiTree(comp), kanjiForest(explicit)]", resForest.Added)
	}
}

func TestCapsDeepCloneReorderAndMembers(t *testing.T) {
	ctx := t.Context()
	f := setupFixture(t)

	// 1. Expansion cap 500 aborted during frontier loading.
	_, rootRadPub := seedRadical(t, f.database, "r0", "一", "one")
	parentK, parentKPub := seedKanji(t, f.database, "漢", "han", nil)
	for i := range 505 {
		rID, _ := seedRadical(t, f.database, fmt.Sprintf("cap-%d", i), "", fmt.Sprintf("cap %d", i))
		linkKanjiComponent(t, f.database, parentK, rID, int64(i))
	}
	capDeck, _ := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Cap Deck"})
	directMode := collections.IncludeComponentsDirect
	if _, err := f.svc.AddItems(ctx, f.owner.principal, capDeck.ID, collections.AddItemsInput{
		Entries:           []collections.AddItemEntryInput{{EntryID: parentKPub}},
		IncludeComponents: &directMode,
	}); !errors.Is(err, collections.ErrExpansionLimitExceeded) {
		t.Fatalf("expansion > 500 = %v, want ErrExpansionLimitExceeded", err)
	}

	// 2. MaxChildrenPerCollection = 100 cap and reorder permutation check.
	root, _ := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Big Deck"})
	var childIDs []string
	for i := range collections.MaxChildrenPerCollection {
		u, err := f.svc.CreateChild(ctx, f.owner.principal, root.ID, collections.CreateChildInput{
			Title: fmt.Sprintf("C%03d", i+1),
		})
		if err != nil {
			t.Fatalf("CreateChild %d: %v", i, err)
		}
		childIDs = append(childIDs, u.ID)
	}
	if _, err := f.svc.CreateChild(ctx, f.owner.principal, root.ID, collections.CreateChildInput{Title: "C101"}); !errors.Is(err, collections.ErrChildrenLimitReached) {
		t.Fatalf("CreateChild 101 = %v, want ErrChildrenLimitReached", err)
	}

	if _, err := f.svc.ReorderChildren(ctx, f.owner.principal, root.ID, childIDs[:len(childIDs)-1]); !errors.Is(err, collections.ErrChildrenReorderMismatch) {
		t.Fatalf("ReorderChildren missing = %v, want ErrChildrenReorderMismatch", err)
	}
	reversed := make([]string, len(childIDs))
	for i := range childIDs {
		reversed[i] = childIDs[len(childIDs)-1-i]
	}
	if total, err := f.svc.ReorderChildren(ctx, f.owner.principal, root.ID, reversed); err != nil || total != collections.MaxChildrenPerCollection {
		t.Fatalf("ReorderChildren = (%d, %v), want (%d, nil)", total, err, collections.MaxChildrenPerCollection)
	}

	// Patch child position (move last to index 0).
	moved, err := f.svc.Patch(ctx, f.owner.principal, reversed[len(reversed)-1], collections.PatchInput{
		HasPosition: true, Position: 0,
	})
	if err != nil || moved.Position == nil || *moved.Position != 0 {
		t.Fatalf("Patch child position = (%+v, %v), want pos 0", moved.Position, err)
	}

	// 3. DeepClone of root deck subtree -> private deck with all nested decks & items, respecting includeNotes=false.
	smallRoot, _ := f.svc.Create(ctx, f.curator.principal, collections.CreateInput{
		Title: "Orig Deck", Visibility: authz.VisibilityPublished,
	})
	su1, _ := f.svc.CreateChild(ctx, f.curator.principal, smallRoot.ID, collections.CreateChildInput{Title: "SU1"})
	sgc1, _ := f.svc.CreateChild(ctx, f.curator.principal, su1.ID, collections.CreateChildInput{Title: "SGC1"})
	_, _ = f.svc.AddItems(ctx, f.curator.principal, sgc1.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{{EntryID: rootRadPub, Note: "secret author note"}},
	})
	cloned, err := f.svc.Clone(ctx, f.stranger.principal, smallRoot.ID, collections.CloneInput{IncludeNotes: false})
	if err != nil {
		t.Fatalf("Clone root: %v", err)
	}
	if cloned.Visibility != authz.VisibilityPrivate || cloned.ChildCount != 1 || cloned.TotalChildCount != 2 || cloned.TotalItemCount != 1 || cloned.Owner.ID != f.stranger.row.PublicID {
		t.Fatalf("unexpected cloned root: %+v", cloned)
	}
	clonedChild, err := f.svc.Get(ctx, f.stranger.principal, cloned.Children[0].ID, "en")
	if err != nil || len(clonedChild.Children) != 1 {
		t.Fatalf("expected cloned grandchild under clonedChild, got %+v / %v", clonedChild, err)
	}
	clonedItems, _ := f.svc.ListItems(ctx, f.stranger.principal, clonedChild.Children[0].ID, collections.ListItemsFilter{})
	if len(clonedItems.Items) != 1 || clonedItems.Items[0].Note != "" {
		t.Fatalf("expected cloned item with stripped note, got %+v", clonedItems.Items)
	}

	// Cloning a single nested child node promotes it to a standalone private root deck, copying its subtree.
	clonedNode, err := f.svc.Clone(ctx, f.stranger.principal, su1.ID, collections.CloneInput{IncludeNotes: true})
	if err != nil {
		t.Fatalf("Clone child node: %v", err)
	}
	if clonedNode.ParentID != nil || clonedNode.Visibility != authz.VisibilityPrivate || clonedNode.ChildCount != 1 {
		t.Fatalf("unexpected cloned child promoted to root: %+v", clonedNode)
	}
	clonedNodeItems, _ := f.svc.ListItems(ctx, f.stranger.principal, clonedNode.Children[0].ID, collections.ListItemsFilter{})
	if len(clonedNodeItems.Items) != 1 || clonedNodeItems.Items[0].Note != "secret author note" {
		t.Fatalf("expected cloned node grandchild item note preserved, got %+v", clonedNodeItems.Items)
	}

	// 4. Member anti-enumeration & private subscription pruning on removal.
	privDeck, _ := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Priv"})
	for _, uname := range []string{"nonexistent_user", f.disabled.row.Username} {
		if _, err := f.svc.AddMember(ctx, f.owner.principal, privDeck.ID, collections.AddMemberInput{
			Username: uname, Role: "viewer",
		}); !errors.Is(err, collections.ErrMemberUserUnavailable) {
			t.Fatalf("AddMember(%s) = %v, want ErrMemberUserUnavailable", uname, err)
		}
	}
	if _, err := f.svc.AddMember(ctx, f.owner.principal, privDeck.ID, collections.AddMemberInput{
		Username: f.viewer.row.Username, Role: "viewer",
	}); err != nil {
		t.Fatalf("AddMember viewer: %v", err)
	}
	if _, err := f.svc.Subscribe(ctx, f.viewer.principal, privDeck.ID); err != nil {
		t.Fatalf("viewer subscribe privDeck: %v", err)
	}
	if err := f.svc.RemoveMember(ctx, f.owner.principal, privDeck.ID, f.viewer.row.PublicID); err != nil {
		t.Fatalf("RemoveMember viewer: %v", err)
	}
	if err := f.svc.Unsubscribe(ctx, f.viewer.principal, privDeck.ID); !errors.Is(err, authz.ErrNotFound) {
		t.Fatalf("removed viewer Unsubscribe = %v, want ErrNotFound", err)
	}
	listRes, err := f.svc.List(ctx, f.viewer.principal, collections.ListFilter{Scope: collections.ScopeSubscribed})
	if err != nil || listRes.Total != 0 {
		t.Fatalf("removed viewer subscribed list = (%d, %v), want 0", listRes.Total, err)
	}

	// 5. MaxOwnedRootCollectionsPerUser = 200 cap on Create and Clone.
	wq := f.database.WriteQueries()
	for i := range 200 {
		pID, _ := publicid.New()
		if _, err := wq.CreateCollection(ctx, sqlcgen.CreateCollectionParams{
			PublicID:                 pID,
			OwnerUserID:              f.stranger.row.ID,
			Title:                    fmt.Sprintf("Deck %d", i),
			Visibility:               sql.NullString{String: "private", Valid: true},
			DefaultIncludeComponents: sql.NullString{String: "none", Valid: true},
			DefaultSkipEarlierItems:  sql.NullInt64{Int64: 0, Valid: true},
			AllowLearnerOverlays:     sql.NullInt64{Int64: 1, Valid: true},
			AllowLearnerReadings:     sql.NullInt64{Int64: 1, Valid: true},
			AllowLearnerMeanings:     sql.NullInt64{Int64: 1, Valid: true},
			AllowLearnerMnemonics:    sql.NullInt64{Int64: 1, Valid: true},
			CreatedAt:                1000,
			UpdatedAt:                1000,
		}); err != nil {
			t.Fatalf("seed collection %d: %v", i, err)
		}
	}
	if _, err := f.svc.Create(ctx, f.stranger.principal, collections.CreateInput{Title: "Over Cap"}); !errors.Is(err, collections.ErrCollectionLimitReached) {
		t.Fatalf("Create over 200 = %v, want ErrCollectionLimitReached", err)
	}
	if _, err := f.svc.Clone(ctx, f.stranger.principal, smallRoot.ID, collections.CloneInput{}); !errors.Is(err, collections.ErrCollectionLimitReached) {
		t.Fatalf("Clone over 200 = %v, want ErrCollectionLimitReached", err)
	}
}

func TestItemReorderCompactionAndCaps(t *testing.T) {
	ctx := t.Context()
	f := setupFixture(t)
	wq := f.database.WriteQueries()

	deck, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Reorder Deck"})
	if err != nil {
		t.Fatalf("Create deck: %v", err)
	}

	var entryPubs []string
	for i := range 5 {
		_, pub := seedRadical(t, f.database, fmt.Sprintf("reord-%d", i), "", fmt.Sprintf("Rad %d", i))
		entryPubs = append(entryPubs, pub)
	}
	var addEntries []collections.AddItemEntryInput
	for _, pub := range entryPubs {
		addEntries = append(addEntries, collections.AddItemEntryInput{EntryID: pub})
	}
	if _, err := f.svc.AddItems(ctx, f.owner.principal, deck.ID, collections.AddItemsInput{Entries: addEntries}); err != nil {
		t.Fatalf("AddItems: %v", err)
	}

	// Simulate cascaded lexicon_entries deletion creating a sort_order gap.
	if _, err := wq.DeleteLexiconEntryByPublicID(ctx, sqlcgen.DeleteLexiconEntryByPublicIDParams{
		PublicID: entryPubs[1], Kind: "radical",
	}); err != nil {
		t.Fatalf("DeleteLexiconEntryByPublicID: %v", err)
	}

	// PatchItem moves index 2 -> position 0 cleanly (auto-compacts gap first).
	patched, err := f.svc.PatchItem(ctx, f.owner.principal, deck.ID, entryPubs[3], collections.PatchItemInput{
		HasNote: true, Note: "moved up",
		HasPosition: true, Position: 0,
	})
	if err != nil {
		t.Fatalf("PatchItem move up: %v", err)
	}
	if patched.Position != 0 || patched.Note != "moved up" {
		t.Fatalf("unexpected patched item: %+v", patched)
	}

	// Move down: 0 -> 3.
	movedDown, err := f.svc.PatchItem(ctx, f.owner.principal, deck.ID, entryPubs[3], collections.PatchItemInput{
		HasPosition: true, Position: 3,
	})
	if err != nil || movedDown.Position != 3 {
		t.Fatalf("PatchItem move down = (%+v, %v), want pos 3", movedDown, err)
	}

	// RemoveItem compacts remaining positions densely 0..2.
	if err := f.svc.RemoveItem(ctx, f.owner.principal, deck.ID, entryPubs[0]); err != nil {
		t.Fatalf("RemoveItem: %v", err)
	}
	remaining, err := f.svc.ListItems(ctx, f.owner.principal, deck.ID, collections.ListItemsFilter{})
	if err != nil || remaining.Total != 3 {
		t.Fatalf("ListItems after remove = (%d, %v), want 3", remaining.Total, err)
	}
	for i, it := range remaining.Items {
		if it.Position != i {
			t.Fatalf("expected dense position %d after remove, got %d", i, it.Position)
		}
	}

	// ReorderItems full permutation check.
	if _, err := f.svc.ReorderItems(ctx, f.owner.principal, deck.ID, []string{entryPubs[2]}); !errors.Is(err, collections.ErrReorderMismatch) {
		t.Fatalf("ReorderItems partial = %v, want ErrReorderMismatch", err)
	}
	reorderedIDs := []string{remaining.Items[2].Entry.ID, remaining.Items[0].Entry.ID, remaining.Items[1].Entry.ID}
	if total, err := f.svc.ReorderItems(ctx, f.owner.principal, deck.ID, reorderedIDs); err != nil || total != 3 {
		t.Fatalf("ReorderItems = (%d, %v), want (3, nil)", total, err)
	}

	// MaxCollectionItems = 2500 cap on a single deck.
	fullDeck, _ := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Full Deck"})
	fullRow, _ := wq.GetCollectionByPublicID(ctx, fullDeck.ID)
	if err := f.database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		for i := range 2500 {
			p, _ := publicid.New()
			le, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: p, Kind: "radical"})
			if err != nil {
				return err
			}
			if _, err := q.CreateRadical(ctx, sqlcgen.CreateRadicalParams{
				ID: le.ID, Slug: fmt.Sprintf("bulk-%d", i), StrokeCount: 1, JapaneseName: "x",
			}); err != nil {
				return err
			}
			if _, err := q.InsertCollectionItem(ctx, sqlcgen.InsertCollectionItemParams{
				CollectionID:         fullRow.ID,
				EntryID:              le.ID,
				SortOrder:            int64(i),
				Note:                 "",
				ReadingSelectionMode: "all_except_hidden",
				MeaningSelectionMode: "all_except_hidden",
				CreatedAt:            1000,
				UpdatedAt:            1000,
			}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("bulk seed 2500 items: %v", err)
	}

	_, extraPub := seedRadical(t, f.database, "extra-rad", "", "Extra")
	if _, err := f.svc.AddItems(ctx, f.owner.principal, fullDeck.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{{EntryID: extraPub}},
	}); !errors.Is(err, collections.ErrItemsLimitReached) {
		t.Fatalf("AddItems > 2500 = %v, want ErrItemsLimitReached", err)
	}
}

func TestListPaginationContainsEntryExcludeSubtreeAndWildcardSearch(t *testing.T) {
	ctx := t.Context()
	f := setupFixture(t)

	_, radPub := seedRadical(t, f.database, "fire", "火", "fire")

	var firstRootID string
	for i := range 30 {
		c, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{
			Title: fmt.Sprintf("Deck %02d%%_test", i),
		})
		if err != nil {
			t.Fatalf("Create deck %d: %v", i, err)
		}
		if i == 0 {
			firstRootID = c.ID
			child, err := f.svc.CreateChild(ctx, f.owner.principal, c.ID, collections.CreateChildInput{Title: "Child 1"})
			if err != nil {
				t.Fatalf("CreateChild: %v", err)
			}
			if _, err := f.svc.AddItems(ctx, f.owner.principal, child.ID, collections.AddItemsInput{
				Entries: []collections.AddItemEntryInput{{EntryID: radPub}},
			}); err != nil {
				t.Fatalf("AddItems: %v", err)
			}
		}
	}

	page1, err := f.svc.List(ctx, f.owner.principal, collections.ListFilter{
		Scope:           collections.ScopeMine,
		ContainsEntryID: radPub,
		Query:           "00%_test",
		Limit:           24,
	})
	if err != nil {
		t.Fatalf("List with q wildcard: %v", err)
	}
	if page1.Total != 1 || len(page1.Items) != 1 {
		t.Fatalf("expected exactly 1 wildcard-escaped match, got total=%d len=%d", page1.Total, len(page1.Items))
	}
	if page1.Items[0].ContainsEntry == nil || !*page1.Items[0].ContainsEntry {
		t.Fatalf("expected root containsEntry=true (propagated from child), got %+v", page1.Items[0].ContainsEntry)
	}
	if page1.Items[0].ChildCount != 1 || page1.Items[0].ItemCount != 1 {
		t.Fatalf("expected childCount=1 itemCount=1, got %+v", page1.Items[0])
	}

	// excludeSubtreeOf removes firstRootID from the root listing.
	excludedPage, err := f.svc.List(ctx, f.owner.principal, collections.ListFilter{
		Scope:            collections.ScopeMine,
		ExcludeSubtreeOf: firstRootID,
		Limit:            20,
	})
	if err != nil {
		t.Fatalf("List excludeSubtreeOf: %v", err)
	}
	if excludedPage.Total != 29 || len(excludedPage.Items) != 20 || excludedPage.NextCursor == "" {
		t.Fatalf("expected 29 total, 20 on page1, got total=%d len=%d cursor=%q", excludedPage.Total, len(excludedPage.Items), excludedPage.NextCursor)
	}
	for _, it := range excludedPage.Items {
		if it.ID == firstRootID {
			t.Fatalf("excluded root %s should not appear in List", firstRootID)
		}
	}
	page2, err := f.svc.List(ctx, f.owner.principal, collections.ListFilter{
		Scope:            collections.ScopeMine,
		ExcludeSubtreeOf: firstRootID,
		Limit:            20,
		Cursor:           excludedPage.NextCursor,
	})
	if err != nil || len(page2.Items) != 9 || page2.NextCursor != "" {
		t.Fatalf("page2 = (len=%d, cursor=%q, err=%v), want (9, '', nil)", len(page2.Items), page2.NextCursor, err)
	}

	// Validation: bidi override and newline in title rejected.
	if _, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{
		Title: "Bad\u202ETitle",
	}); err == nil {
		t.Fatal("expected bidi override in title to fail validation")
	}
	if _, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{
		Title: "Line1\nLine2",
	}); err == nil {
		t.Fatal("expected newline in title to fail validation")
	}

	// excludeSubtreeOf negative test against unviewable private collection produces identical output to nonexistent ID.
	strangerPriv, err := f.svc.Create(ctx, f.stranger.principal, collections.CreateInput{Title: "Stranger Secret"})
	if err != nil {
		t.Fatalf("Create strangerPriv: %v", err)
	}
	nonexistentID, _ := publicid.New()
	resUnviewable, err := f.svc.List(ctx, f.owner.principal, collections.ListFilter{
		Scope:            collections.ScopeMine,
		ExcludeSubtreeOf: strangerPriv.ID,
		Limit:            24,
	})
	if err != nil {
		t.Fatalf("List excludeSubtreeOf(unviewable): %v", err)
	}
	resMissing, err := f.svc.List(ctx, f.owner.principal, collections.ListFilter{
		Scope:            collections.ScopeMine,
		ExcludeSubtreeOf: nonexistentID,
		Limit:            24,
	})
	if err != nil {
		t.Fatalf("List excludeSubtreeOf(nonexistent): %v", err)
	}
	if resUnviewable.Total != resMissing.Total || len(resUnviewable.Items) != len(resMissing.Items) || resUnviewable.NextCursor != resMissing.NextCursor {
		t.Fatalf("unviewable excludeSubtreeOf diverged from nonexistent: unviewable=(%d,%d,%q) vs missing=(%d,%d,%q)",
			resUnviewable.Total, len(resUnviewable.Items), resUnviewable.NextCursor,
			resMissing.Total, len(resMissing.Items), resMissing.NextCursor)
	}
	for i := range resUnviewable.Items {
		if resUnviewable.Items[i].ID != resMissing.Items[i].ID {
			t.Fatalf("item[%d] mismatch: %s vs %s", i, resUnviewable.Items[i].ID, resMissing.Items[i].ID)
		}
	}
}

func TestTreeDepthCycleAttachMoveCloneAndSettingsInheritance(t *testing.T) {
	ctx := t.Context()
	f := setupFixture(t)

	// 1. MaxCollectionDepth = 5: root(0) -> L1(1) -> L2(2) -> L3(3) -> L4(4) -> L5(5) succeeds; L6 fails!
	direct := collections.IncludeComponentsDirect
	recursive := collections.IncludeComponentsRecursive
	boolTrue := true
	boolFalse := false

	root, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{
		Title: "Root(0)",
		Settings: &collections.CreateSettingsInput{
			DefaultIncludeComponents: &direct,
			DefaultSkipEarlierItems:  &boolTrue,
			AllowLearnerMnemonics:    &boolFalse,
		},
	})
	if err != nil {
		t.Fatalf("Create root: %v", err)
	}
	curr := root
	var nodes [6]collections.CollectionDetail
	nodes[0] = root
	for d := 1; d <= collections.MaxCollectionDepth; d++ {
		var settings *collections.CreateSettingsInput
		if d == 2 {
			// Override DefaultIncludeComponents to recursive on L2, while leaving others inherited.
			settings = &collections.CreateSettingsInput{
				DefaultIncludeComponents: &recursive,
			}
		}
		ch, err := f.svc.CreateChild(ctx, f.owner.principal, curr.ID, collections.CreateChildInput{
			Title:    fmt.Sprintf("Level(%d)", d),
			Settings: settings,
		})
		if err != nil {
			t.Fatalf("CreateChild depth %d: %v", d, err)
		}
		nodes[d] = ch
		curr = ch
	}
	if curr.Depth != collections.MaxCollectionDepth || len(curr.Ancestors) != collections.MaxCollectionDepth {
		t.Fatalf("expected depth %d and %d ancestors, got depth=%d len=%d",
			collections.MaxCollectionDepth, collections.MaxCollectionDepth, curr.Depth, len(curr.Ancestors))
	}
	if _, err := f.svc.CreateChild(ctx, f.owner.principal, curr.ID, collections.CreateChildInput{Title: "Level(6)"}); !errors.Is(err, collections.ErrMaxDepthExceeded) {
		t.Fatalf("CreateChild depth 6 = %v, want ErrMaxDepthExceeded", err)
	}

	// Verify effectiveSettings inheritance at L2 and L5, and clearing override on L2 back to nil.
	if nodes[1].EffectiveSettings.DefaultIncludeComponents != collections.IncludeComponentsDirect ||
		!nodes[1].EffectiveSettings.DefaultSkipEarlierItems ||
		nodes[1].EffectiveSettings.LearnerOverlayPolicy.AllowMnemonics {
		t.Fatalf("unexpected L1 effectiveSettings: %+v", nodes[1].EffectiveSettings)
	}
	if nodes[5].EffectiveSettings.DefaultIncludeComponents != collections.IncludeComponentsRecursive ||
		!nodes[5].EffectiveSettings.DefaultSkipEarlierItems ||
		nodes[5].EffectiveSettings.LearnerOverlayPolicy.AllowMnemonics {
		t.Fatalf("unexpected L5 effectiveSettings: %+v", nodes[5].EffectiveSettings)
	}
	// Clear L2 override back to nil -> L2 now inherits "direct" from root again.
	l2Cleared, err := f.svc.Patch(ctx, f.owner.principal, nodes[2].ID, collections.PatchInput{
		Settings: &collections.PatchSettingsInput{
			HasDefaultIncludeComponents:  true,
			DefaultIncludeComponentsNull: true,
		},
	})
	if err != nil {
		t.Fatalf("Patch clear L2 setting: %v", err)
	}
	if l2Cleared.Settings.DefaultIncludeComponents != nil || l2Cleared.EffectiveSettings.DefaultIncludeComponents != collections.IncludeComponentsDirect {
		t.Fatalf("expected L2 override cleared to nil and inherited direct, got %+v / %+v", l2Cleared.Settings, l2Cleared.EffectiveSettings)
	}

	// Root rejects clearing setting to nil with ValidationError.
	if _, err := f.svc.Patch(ctx, f.owner.principal, root.ID, collections.PatchInput{
		Settings: &collections.PatchSettingsInput{
			HasDefaultIncludeComponents:  true,
			DefaultIncludeComponentsNull: true,
		},
	}); err == nil {
		t.Fatal("expected ValidationError clearing setting on root")
	}

	// 2. Cycle detection on AttachChild (move root under L3 -> ErrCycleDetected; move L1 under L1 -> ErrCycleDetected).
	if _, err := f.svc.AttachChild(ctx, f.owner.principal, nodes[3].ID, collections.AttachChildInput{
		SourceCollectionID: root.ID, Mode: collections.AttachModeMove,
	}); !errors.Is(err, collections.ErrCycleDetected) {
		t.Fatalf("AttachChild ancestor cycle = %v, want ErrCycleDetected", err)
	}
	if _, err := f.svc.AttachChild(ctx, f.owner.principal, nodes[1].ID, collections.AttachChildInput{
		SourceCollectionID: nodes[1].ID, Mode: collections.AttachModeMove,
	}); !errors.Is(err, collections.ErrCycleDetected) {
		t.Fatalf("AttachChild self cycle = %v, want ErrCycleDetected", err)
	}

	// 3. AttachChild move depth check & cross-owner check.
	smallRoot, _ := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Small Subtree"})
	smallChild, _ := f.svc.CreateChild(ctx, f.owner.principal, smallRoot.ID, collections.CreateChildInput{Title: "SubChild"})
	// Moving smallRoot (subtree height 1) under nodes[5] (depth 5) -> 5 + 1 + 1 = 7 > 5 -> ErrMaxDepthExceeded.
	if _, err := f.svc.AttachChild(ctx, f.owner.principal, nodes[5].ID, collections.AttachChildInput{
		SourceCollectionID: smallRoot.ID, Mode: collections.AttachModeMove,
	}); !errors.Is(err, collections.ErrMaxDepthExceeded) {
		t.Fatalf("AttachChild depth overflow = %v, want ErrMaxDepthExceeded", err)
	}
	// Moving smallRoot under nodes[3] (depth 3) -> 3 + 1 + 1 = 5 <= 5 -> succeeds!
	_, radID := seedRadical(t, f.database, "hill", "丘", "hill")
	if _, err := f.svc.AddItems(ctx, f.owner.principal, smallChild.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{{EntryID: radID}},
	}); err != nil {
		t.Fatalf("AddItems to smallChild: %v", err)
	}
	attachedMove, err := f.svc.AttachChild(ctx, f.owner.principal, nodes[3].ID, collections.AttachChildInput{
		SourceCollectionID: smallRoot.ID, Mode: collections.AttachModeMove,
	})
	if err != nil {
		t.Fatalf("AttachChild move into L3: %v", err)
	}
	if attachedMove.Depth != 4 || attachedMove.TotalItemCount != 1 || attachedMove.ParentID == nil || *attachedMove.ParentID != nodes[3].ID {
		t.Fatalf("unexpected moved node: %+v", attachedMove)
	}

	// Cross-owner move requires same owner (ErrMoveRequiresSameOwner), whereas clone succeeds.
	curRoot, _ := f.svc.Create(ctx, f.curator.principal, collections.CreateInput{
		Title: "Curator Public Deck", Visibility: authz.VisibilityPublished,
	})
	curChild, _ := f.svc.CreateChild(ctx, f.curator.principal, curRoot.ID, collections.CreateChildInput{Title: "CurChild"})
	_, _ = f.svc.AddItems(ctx, f.curator.principal, curChild.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{{EntryID: radID, Note: "curator note"}},
	})
	// Grant owner editor role on curRoot so owner CAN edit curRoot, yet move still fails ErrMoveRequiresSameOwner.
	if _, err := f.svc.AddMember(ctx, f.curator.principal, curRoot.ID, collections.AddMemberInput{
		Username: f.owner.row.Username, Role: "editor",
	}); err != nil {
		t.Fatalf("AddMember owner on curRoot: %v", err)
	}
	// Moving a shared root as an editor requires root deletion rights (ErrForbidden);
	// moving a shared child node owned by another user fails ErrMoveRequiresSameOwner, whereas clone succeeds.
	if _, err := f.svc.AttachChild(ctx, f.owner.principal, nodes[1].ID, collections.AttachChildInput{
		SourceCollectionID: curRoot.ID, Mode: collections.AttachModeMove,
	}); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("editor AttachChild move shared root = %v, want authz.ErrForbidden", err)
	}
	if _, err := f.svc.AttachChild(ctx, f.owner.principal, nodes[1].ID, collections.AttachChildInput{
		SourceCollectionID: curChild.ID, Mode: collections.AttachModeMove,
	}); !errors.Is(err, collections.ErrMoveRequiresSameOwner) {
		t.Fatalf("cross-owner AttachChild move = %v, want ErrMoveRequiresSameOwner", err)
	}
	attachedClone, err := f.svc.AttachChild(ctx, f.owner.principal, nodes[1].ID, collections.AttachChildInput{
		SourceCollectionID: curRoot.ID, Mode: collections.AttachModeClone,
	})
	if err != nil {
		t.Fatalf("cross-owner AttachChild clone: %v", err)
	}
	if attachedClone.Owner.ID != f.owner.row.PublicID || attachedClone.TotalItemCount != 1 || attachedClone.TotalChildCount != 1 {
		t.Fatalf("unexpected attached clone node: %+v", attachedClone)
	}

	// AttachChild(clone) depth > 5 -> ErrMaxDepthExceeded (curRoot has height 1; attaching under nodes[5] -> 5+1+1=7 > 5, under nodes[4] -> 4+1+1=6 > 5).
	if _, err := f.svc.AttachChild(ctx, f.owner.principal, nodes[4].ID, collections.AttachChildInput{
		SourceCollectionID: curRoot.ID, Mode: collections.AttachModeClone,
	}); !errors.Is(err, collections.ErrMaxDepthExceeded) {
		t.Fatalf("AttachChild clone depth > 5 = %v, want ErrMaxDepthExceeded", err)
	}

	// AttachChild 404 concealment for unviewable private source and unviewable private target.
	strangerPriv, err := f.svc.Create(ctx, f.stranger.principal, collections.CreateInput{Title: "Stranger Hidden"})
	if err != nil {
		t.Fatalf("Create strangerPriv: %v", err)
	}
	if _, err := f.svc.AttachChild(ctx, f.owner.principal, nodes[0].ID, collections.AttachChildInput{
		SourceCollectionID: strangerPriv.ID, Mode: collections.AttachModeClone,
	}); !errors.Is(err, authz.ErrNotFound) {
		t.Fatalf("AttachChild private source = %v, want authz.ErrNotFound", err)
	}
	if _, err := f.svc.AttachChild(ctx, f.owner.principal, strangerPriv.ID, collections.AttachChildInput{
		SourceCollectionID: curRoot.ID, Mode: collections.AttachModeClone,
	}); !errors.Is(err, authz.ErrNotFound) {
		t.Fatalf("AttachChild private target = %v, want authz.ErrNotFound", err)
	}

	// AttachChild(move) root demotion deletes all collection_members and collection_subscriptions for the demoted root.
	demoteRoot, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Demote Root"})
	if err != nil {
		t.Fatalf("Create demoteRoot: %v", err)
	}
	if _, err := f.svc.AddMember(ctx, f.owner.principal, demoteRoot.ID, collections.AddMemberInput{
		Username: f.viewer.row.Username, Role: "viewer",
	}); err != nil {
		t.Fatalf("AddMember viewer on demoteRoot: %v", err)
	}
	if _, err := f.svc.Subscribe(ctx, f.viewer.principal, demoteRoot.ID); err != nil {
		t.Fatalf("Subscribe viewer on demoteRoot: %v", err)
	}
	demoteRow, err := f.database.ReadQueries().GetCollectionByPublicID(ctx, demoteRoot.ID)
	if err != nil {
		t.Fatalf("GetCollectionByPublicID(demoteRoot): %v", err)
	}
	if _, err := f.svc.AttachChild(ctx, f.owner.principal, nodes[0].ID, collections.AttachChildInput{
		SourceCollectionID: demoteRoot.ID, Mode: collections.AttachModeMove,
	}); err != nil {
		t.Fatalf("AttachChild(move) demoteRoot: %v", err)
	}
	if memCnt, err := f.database.ReadQueries().CountCollectionMembers(ctx, demoteRow.ID); err != nil || memCnt != 0 {
		t.Fatalf("demoted root members = (%d, %v), want 0", memCnt, err)
	}
	if subCnt, err := f.database.ReadQueries().CountCollectionSubscribers(ctx, demoteRow.ID); err != nil || subCnt != 0 {
		t.Fatalf("demoted root subscriptions = (%d, %v), want 0", subCnt, err)
	}
	if _, err := f.svc.Get(ctx, f.viewer.principal, demoteRoot.ID, "en"); !errors.Is(err, authz.ErrNotFound) {
		t.Fatalf("former member Get demoted root = %v, want authz.ErrNotFound", err)
	}
}

func TestItemDefaultsPerEntryOverridePresenceMoveOverlaysAndEffective(t *testing.T) {
	ctx := t.Context()
	f := setupFixture(t)

	rad1ID, rad1Pub := seedRadical(t, f.database, "water", "水", "water")
	rad2ID, rad2Pub := seedRadical(t, f.database, "person", "人", "person")
	kanji1ID, kanji1Pub := seedKanji(t, f.database, "休", "rest", &rad2ID)
	seedKanjiReading(t, f.database, kanji1ID, "on", "キュウ", "", true, true, 0)
	seedKanjiReading(t, f.database, kanji1ID, "kun", "やす", "む", true, true, 1)
	kanji2ID, kanji2Pub := seedKanji(t, f.database, "浴", "bathe", &rad1ID)
	seedKanjiReading(t, f.database, kanji2ID, "on", "ヨク", "", true, true, 0)
	_ = rad1ID

	// Root deck defaults: includeComponents=direct, skipEarlierItems=true, allowMnemonics=false.
	direct := collections.IncludeComponentsDirect
	noneMode := collections.IncludeComponentsNone
	boolTrue := true
	boolFalse := false

	root, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{
		Title: "Master Deck",
		Settings: &collections.CreateSettingsInput{
			DefaultIncludeComponents: &direct,
			DefaultSkipEarlierItems:  &boolTrue,
			AllowLearnerMnemonics:    &boolFalse,
		},
	})
	if err != nil {
		t.Fatalf("Create root: %v", err)
	}
	ch1, _ := f.svc.CreateChild(ctx, f.owner.principal, root.ID, collections.CreateChildInput{Title: "Ch 1"})
	ch2, _ := f.svc.CreateChild(ctx, f.owner.principal, root.ID, collections.CreateChildInput{Title: "Ch 2"})

	// Add rad2 to Ch 1.
	if _, err := f.svc.AddItems(ctx, f.owner.principal, ch1.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{{EntryID: rad2Pub}},
	}); err != nil {
		t.Fatalf("AddItems ch1: %v", err)
	}

	// Presence check on Ch 2 for [rad2Pub, rad1Pub, kanji1Pub]: rad2Pub is in coveredByEarlier (Ch 1).
	pres, err := f.svc.CheckItemPresence(ctx, f.owner.principal, ch2.ID, []string{rad2Pub, rad1Pub, kanji1Pub})
	if err != nil {
		t.Fatalf("CheckItemPresence: %v", err)
	}
	if len(pres.PresentIDs) != 0 || pres.CoveredByEarlier[rad2Pub].ID != ch1.ID {
		t.Fatalf("unexpected presence before add: %+v", pres)
	}

	// Add to Ch 2 relying on effectiveSettings defaults (direct + skipEarlierItems=true),
	// with per-entry override on kanji2Pub = none (so rad1 is NOT auto-added).
	addRes, err := f.svc.AddItems(ctx, f.owner.principal, ch2.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{
			{EntryID: kanji1Pub},
			{EntryID: kanji2Pub, IncludeComponents: &noneMode},
		},
	})
	if err != nil {
		t.Fatalf("AddItems ch2 with defaults + per-entry override: %v", err)
	}
	if len(addRes.Added) != 2 || len(addRes.SkippedCoveredByEarlierItems) != 1 || addRes.SkippedCoveredByEarlierItems[0].EntryID != rad2Pub {
		t.Fatalf("unexpected addRes with defaults & per-entry override: %+v", addRes)
	}

	// Put deck overlay on kanji1 in Ch 2: hide kun reading, add custom reading, synonym, mnemonic, note.
	deckOverlay, err := f.svc.PutItemOverlay(ctx, f.owner.principal, ch2.ID, kanji1Pub, entryoverlay.ContentOverlay{
		ReadingSelectionMode: entryoverlay.SelectionAllExceptHidden,
		ReadingRules:         []entryoverlay.ReadingKey{{ReadingType: "kun", Reading: "やす", Okurigana: "む"}},
		CustomReadings:       []entryoverlay.CustomReading{{ReadingType: "on", Reading: "きゅう", Okurigana: "", IsPrimary: false, SortOrder: 0}},
		Synonyms:             []string{"relax"},
		MeaningMnemonic:      "Lean against a tree",
		ReadingMnemonic:      "Q-time rest",
		Note:                 "Deck kanji note",
	})
	if err != nil {
		t.Fatalf("PutItemOverlay kanji1: %v", err)
	}
	if deckOverlay.Note != "Deck kanji note" || len(deckOverlay.CustomReadings) != 1 {
		t.Fatalf("unexpected saved deckOverlay: %+v", deckOverlay)
	}

	// Radical overlay rejects readingRules / customReadings / readingMnemonic.
	if _, err := f.svc.PutItemOverlay(ctx, f.owner.principal, ch1.ID, rad2Pub, entryoverlay.ContentOverlay{
		ReadingMnemonic: "Not allowed on radical",
	}); err == nil {
		t.Fatal("expected ValidationError for readingMnemonic on radical")
	}

	// ListItems returns enriched summary + overlaySummary!
	ch2Items, err := f.svc.ListItems(ctx, f.owner.principal, ch2.ID, collections.ListItemsFilter{Locale: "en"})
	if err != nil || len(ch2Items.Items) != 2 {
		t.Fatalf("ListItems ch2 = (%+v, %v)", ch2Items, err)
	}
	k1Item := ch2Items.Items[0]
	if !k1Item.OverlaySummary.HasOverlay ||
		k1Item.OverlaySummary.ActiveReadingCount != 2 || // canonical キュウ (1 active after hiding やすむ) + custom きゅう (1) = 2
		k1Item.OverlaySummary.TotalReadingCount != 3 || // 2 canonical + 1 custom = 3
		!k1Item.OverlaySummary.HasNote ||
		!k1Item.OverlaySummary.HasMnemonic ||
		len(k1Item.Entry.Meanings) != 1 ||
		len(k1Item.Entry.Readings) != 2 {
		t.Fatalf("unexpected enriched kanji item / overlaySummary: %+v", k1Item)
	}

	// Seed personal overlay for owner on kanji1, then check GetItemEffective:
	// - allowMnemonics=false on root locks mnemonics (lockedCategories=["mnemonics"], lockedByDeckTitle="Master Deck")
	// - synonyms/readings/notes from personal overlay still apply while ApplyPersonalOverlays=true!
	if _, err := f.overlaySvc.Put(ctx, f.owner.principal, kanji1Pub, overlays.PutInput{
		Content: entryoverlay.ContentOverlay{
			Synonyms:        []string{"nap"},
			MeaningMnemonic: "Personal override blocked",
			Note:            "Personal study note",
		},
	}); err != nil {
		t.Fatalf("PutKanjiOverlay personal: %v", err)
	}
	eff1, err := f.svc.GetItemEffective(ctx, f.owner.principal, ch2.ID, kanji1Pub, "en")
	if err != nil {
		t.Fatalf("GetItemEffective: %v", err)
	}
	if !eff1.ApplyPersonalOverlays ||
		eff1.Resolved.MeaningMnemonic != "Lean against a tree" ||
		eff1.Resolved.PersonalNote != "Personal study note" ||
		len(eff1.Resolved.LockedCategories) != 1 ||
		eff1.Resolved.LockedCategories[0] != "mnemonics" ||
		eff1.LockedByDeckTitle != "Master Deck" {
		t.Fatalf("unexpected GetItemEffective (apply=true): %+v", eff1)
	}
	// Verify personal synonym "nap" was layered in alongside deck synonym "relax".
	hasNap := false
	for _, m := range eff1.Resolved.Meanings {
		if m.Meaning == "nap" && m.Source == entryoverlay.SourceUser {
			hasNap = true
		}
	}
	if !hasNap {
		t.Fatalf("expected personal synonym 'nap' in effective meanings: %+v", eff1.Resolved.Meanings)
	}

	// Toggle applyPersonalOverlays = false via PatchPreferences -> personal synonym & note no longer resolved.
	pref, err := f.svc.PatchPreferences(ctx, f.owner.principal, ch2.ID, false)
	if err != nil || pref.ApplyPersonalOverlays {
		t.Fatalf("PatchPreferences = (%+v, %v)", pref, err)
	}
	eff2, err := f.svc.GetItemEffective(ctx, f.owner.principal, ch2.ID, kanji1Pub, "en")
	if err != nil {
		t.Fatalf("GetItemEffective after opt-out: %v", err)
	}
	if eff2.ApplyPersonalOverlays || eff2.Resolved.PersonalNote != "" {
		t.Fatalf("expected applyPersonalOverlays=false and empty personalNote, got %+v", eff2)
	}
	for _, m := range eff2.Resolved.Meanings {
		if m.Meaning == "nap" {
			t.Fatalf("personal synonym should not appear when applyPersonalOverlays=false: %+v", eff2.Resolved.Meanings)
		}
	}

	// MoveItem moves kanji1 + its overlay (rules, customReadings, synonyms, mnemonics, note) from Ch 2 to Ch 1 atomically!
	movedItem, err := f.svc.MoveItem(ctx, f.owner.principal, ch2.ID, kanji1Pub, ch1.ID, "en")
	if err != nil {
		t.Fatalf("MoveItem ch2 -> ch1: %v", err)
	}
	if !movedItem.OverlaySummary.HasOverlay || movedItem.Note != "Deck kanji note" || len(movedItem.OverlaySummary.CustomReadings) != 1 {
		t.Fatalf("expected deck overlay preserved after MoveItem: %+v", movedItem)
	}
	if _, err := f.svc.GetItemEffective(ctx, f.owner.principal, ch2.ID, kanji1Pub, "en"); !errors.Is(err, collections.ErrItemNotFound) {
		t.Fatalf("expected moved item absent from source deck ch2, got %v", err)
	}
	movedEff, err := f.svc.GetItemEffective(ctx, f.owner.principal, ch1.ID, kanji1Pub, "en")
	if err != nil || len(movedEff.DeckOverlay.ReadingRules) != 1 || len(movedEff.DeckOverlay.Synonyms) != 1 {
		t.Fatalf("expected moved item overlay intact in target ch1: %+v / %v", movedEff, err)
	}
	// Moving rad2 (already in ch1) to ch1 -> ErrItemAlreadyPresent (409).
	if _, err := f.svc.MoveItem(ctx, f.owner.principal, ch1.ID, rad2Pub, ch1.ID, "en"); !errors.Is(err, collections.ErrItemAlreadyPresent) {
		t.Fatalf("MoveItem duplicate = %v, want ErrItemAlreadyPresent", err)
	}
	// Moving to stranger's private deck -> ErrNotFound (404 concealment).
	strangerDeck, _ := f.svc.Create(ctx, f.stranger.principal, collections.CreateInput{Title: "Stranger"})
	if _, err := f.svc.MoveItem(ctx, f.owner.principal, ch1.ID, rad2Pub, strangerDeck.ID, "en"); !errors.Is(err, authz.ErrNotFound) {
		t.Fatalf("MoveItem unviewable target = %v, want ErrNotFound", err)
	}
	// Moving to another user's published deck -> ErrNotFound (404 concealment).
	curatorPub, err := f.svc.Create(ctx, f.curator.principal, collections.CreateInput{
		Title: "Curator Pub", Visibility: authz.VisibilityPublished,
	})
	if err != nil {
		t.Fatalf("Create curatorPub: %v", err)
	}
	if _, err := f.svc.MoveItem(ctx, f.owner.principal, ch1.ID, rad2Pub, curatorPub.ID, "en"); !errors.Is(err, authz.ErrNotFound) {
		t.Fatalf("MoveItem published-by-other target = %v, want ErrNotFound", err)
	}
	// Moving to a deck shared with caller as viewer -> ErrNotFound (404 concealment).
	if _, err := f.svc.AddMember(ctx, f.curator.principal, curatorPub.ID, collections.AddMemberInput{
		Username: f.owner.row.Username, Role: "viewer",
	}); err != nil {
		t.Fatalf("AddMember owner as viewer: %v", err)
	}
	if _, err := f.svc.MoveItem(ctx, f.owner.principal, ch1.ID, rad2Pub, curatorPub.ID, "en"); !errors.Is(err, authz.ErrNotFound) {
		t.Fatalf("MoveItem shared-as-viewer target = %v, want ErrNotFound", err)
	}
}
