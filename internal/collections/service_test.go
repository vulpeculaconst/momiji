package collections_test

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/collections"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/dbtest"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/internal/overlays"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

func testDoc(t *testing.T, s string) *richtext.Document {
	t.Helper()
	if s == "" {
		return nil
	}
	doc, err := richtext.FromPlainText(s, richtext.LimitsNote)
	if err != nil {
		t.Fatalf("richtext.FromPlainText(%q): %v", s, err)
	}
	return doc
}

func docText(d *richtext.Document) string {
	return richtext.PlainText(d)
}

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

	database := dbtest.Open(t)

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
		svc:        collections.NewService(database, logger),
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
	t.Parallel()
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
		Description: testDoc(t, "Multi-level deck"),
		Visibility:  authz.VisibilityPrivate,
	})
	if err != nil {
		t.Fatalf("Create root: %v", err)
	}
	child1, err := f.svc.CreateChild(ctx, f.owner.principal, root.ID, collections.CreateChildInput{
		Title:       "Chapter 1",
		Description: testDoc(t, "Foundations"),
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
	t.Parallel()
	ctx := t.Context()
	f := setupFixture(t)

	rad1ID, rad1Pub := seedRadical(t, f.database, "water", "水", "water")
	rad2ID, rad2Pub := seedRadical(t, f.database, "speech", "言", "speech")
	rad3ID, rad3Pub := seedRadical(t, f.database, "sun", "日", "sun")
	subKID, subKPub := seedKanji(t, f.database, "古", "old", &rad3ID)
	topKID, topKPub := seedKanji(t, f.database, "語", "word", &rad2ID)
	linkKanjiComponent(t, f.database, topKID, rad2ID, 0)
	linkKanjiComponent(t, f.database, topKID, subKID, 1)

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
			{EntryID: topKPub, Note: testDoc(t, "main kanji")},
			{EntryID: subKPub, Note: testDoc(t, "explicit sub-kanji")},
			{EntryID: cycAPub, Note: testDoc(t, "cycle safe")},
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
		if it.Entry.ID == subKPub && docText(it.Note) != "explicit sub-kanji" {
			t.Fatalf("expected explicit subK note preserved, got %q", docText(it.Note))
		}
		if it.Entry.ID == rad2Pub && it.Note != nil {
			t.Fatalf("expected component rad2 note empty, got %q", docText(it.Note))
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
			{EntryID: topKPub, Note: testDoc(t, "outer")},
			{EntryID: subKPub, Note: testDoc(t, "inner")},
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
	t.Parallel()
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
	t.Parallel()
	ctx := t.Context()
	f := setupFixture(t)

	// 1. Expansion cap aborted during frontier loading.
	_, rootRadPub := seedRadical(t, f.database, "r0", "一", "one")
	parentK, parentKPub := seedKanji(t, f.database, "漢", "han", nil)
	if err := f.database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		for i := range collections.MaxExpandedEntriesPerRequest + 5 {
			pubID, err := publicid.New()
			if err != nil {
				return err
			}
			slug := fmt.Sprintf("cap-%d", i)
			name := fmt.Sprintf("cap %d", i)
			entry, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
				PublicID: pubID, Kind: "radical",
			})
			if err != nil {
				return err
			}
			if _, err := q.CreateRadical(ctx, sqlcgen.CreateRadicalParams{
				ID:           entry.ID,
				Slug:         slug,
				StrokeCount:  3,
				JapaneseName: name,
			}); err != nil {
				return err
			}
			if _, err := q.UpsertRadicalTranslation(ctx, sqlcgen.UpsertRadicalTranslationParams{
				RadicalID: entry.ID, Locale: "en", Name: name, Mnemonic: "",
			}); err != nil {
				return err
			}
			if err := q.InsertKanjiComponent(ctx, sqlcgen.InsertKanjiComponentParams{
				KanjiID: parentK, ComponentID: entry.ID, Role: "component", SortOrder: int64(i),
			}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("seed expansion cap fixture: %v", err)
	}
	capDeck, _ := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Cap Deck"})
	directMode := collections.IncludeComponentsDirect
	if _, err := f.svc.AddItems(ctx, f.owner.principal, capDeck.ID, collections.AddItemsInput{
		Entries:           []collections.AddItemEntryInput{{EntryID: parentKPub}},
		IncludeComponents: &directMode,
	}); !errors.Is(err, collections.ErrExpansionLimitExceeded) {
		t.Fatalf("expansion > %d = %v, want ErrExpansionLimitExceeded", collections.MaxExpandedEntriesPerRequest, err)
	}

	// 2. MaxChildrenPerCollection = 100 cap and reorder permutation check.
	root, _ := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Big Deck"})
	rootRow, err := f.database.ReadQueries().GetCollectionByPublicID(ctx, root.ID)
	if err != nil {
		t.Fatalf("GetCollectionByPublicID(root): %v", err)
	}
	var childIDs []string
	if err := f.database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		for i := range collections.MaxChildrenPerCollection - 1 {
			pID, err := publicid.New()
			if err != nil {
				return err
			}
			if _, err := q.CreateChildCollection(ctx, sqlcgen.CreateChildCollectionParams{
				PublicID:                 pID,
				OwnerUserID:              f.owner.row.ID,
				ParentCollectionID:       rootRow.ID,
				SortOrder:                int64(i + 1),
				Title:                    fmt.Sprintf("C%03d", i+1),
				DefaultIncludeComponents: sql.NullString{String: "none", Valid: true},
				DefaultSkipEarlierItems:  sql.NullInt64{Int64: 0, Valid: true},
				CreatedAt:                1000,
				UpdatedAt:                1000,
			}); err != nil {
				return err
			}
			childIDs = append(childIDs, pID)
		}
		return nil
	}); err != nil {
		t.Fatalf("seed 99 children: %v", err)
	}
	lastChild, err := f.svc.CreateChild(ctx, f.owner.principal, root.ID, collections.CreateChildInput{
		Title: fmt.Sprintf("C%03d", collections.MaxChildrenPerCollection),
	})
	if err != nil {
		t.Fatalf("CreateChild 100: %v", err)
	}
	childIDs = append(childIDs, lastChild.ID)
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
		Entries: []collections.AddItemEntryInput{{EntryID: rootRadPub, Note: testDoc(t, "secret author note")}},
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
	if len(clonedItems.Items) != 1 || clonedItems.Items[0].Note != nil {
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
	if len(clonedNodeItems.Items) != 1 || docText(clonedNodeItems.Items[0].Note) != "secret author note" {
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
	if err := f.database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		for i := range 200 {
			pID, err := publicid.New()
			if err != nil {
				return err
			}
			if _, err := q.CreateCollection(ctx, sqlcgen.CreateCollectionParams{
				PublicID:                 pID,
				OwnerUserID:              f.stranger.row.ID,
				Title:                    fmt.Sprintf("Deck %d", i),
				Visibility:               sql.NullString{String: "private", Valid: true},
				DefaultIncludeComponents: sql.NullString{String: "none", Valid: true},
				DefaultSkipEarlierItems:  sql.NullInt64{Int64: 0, Valid: true},
				PrimaryLocale:            sql.NullString{String: "en", Valid: true},
				CreatedAt:                1000,
				UpdatedAt:                1000,
			}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("seed 200 collections: %v", err)
	}
	if _, err := f.svc.Create(ctx, f.stranger.principal, collections.CreateInput{Title: "Over Cap"}); !errors.Is(err, collections.ErrCollectionLimitReached) {
		t.Fatalf("Create over 200 = %v, want ErrCollectionLimitReached", err)
	}
	if _, err := f.svc.Clone(ctx, f.stranger.principal, smallRoot.ID, collections.CloneInput{}); !errors.Is(err, collections.ErrCollectionLimitReached) {
		t.Fatalf("Clone over 200 = %v, want ErrCollectionLimitReached", err)
	}
}

func TestItemReorderCompactionAndCaps(t *testing.T) {
	t.Parallel()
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
		HasNote: true, Note: testDoc(t, "moved up"),
		HasPosition: true, Position: 0,
	})
	if err != nil {
		t.Fatalf("PatchItem move up: %v", err)
	}
	if patched.Position != 0 || docText(patched.Note) != "moved up" {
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
	t.Parallel()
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
	t.Parallel()
	ctx := t.Context()
	f := setupFixture(t)

	// 1. MaxCollectionDepth = 5: root(0) -> L1(1) -> L2(2) -> L3(3) -> L4(4) -> L5(5) succeeds; L6 fails!
	direct := collections.IncludeComponentsDirect
	recursive := collections.IncludeComponentsRecursive
	boolTrue := true
	primaryDe := "de"

	root, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{
		Title: "Root(0)",
		Settings: &collections.CreateSettingsInput{
			DefaultIncludeComponents: &direct,
			DefaultSkipEarlierItems:  &boolTrue,
			EnabledLocales:           []string{"en", "de"},
			PrimaryLocale:            &primaryDe,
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

	// Verify effectiveSettings inheritance at L1 and L5, and clearing override on L2 back to nil.
	if nodes[1].EffectiveSettings.DefaultIncludeComponents != collections.IncludeComponentsDirect ||
		!nodes[1].EffectiveSettings.DefaultSkipEarlierItems ||
		nodes[1].EffectiveSettings.PrimaryLocale != "de" ||
		len(nodes[1].EffectiveSettings.EnabledLocales) != 2 {
		t.Fatalf("unexpected L1 effectiveSettings: %+v", nodes[1].EffectiveSettings)
	}
	if nodes[5].EffectiveSettings.DefaultIncludeComponents != collections.IncludeComponentsRecursive ||
		!nodes[5].EffectiveSettings.DefaultSkipEarlierItems ||
		nodes[5].EffectiveSettings.PrimaryLocale != "de" {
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
		Entries: []collections.AddItemEntryInput{{EntryID: radID, Note: testDoc(t, "curator note")}},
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
	t.Parallel()
	ctx := t.Context()
	f := setupFixture(t)

	rad1ID, rad1Pub := seedRadical(t, f.database, "water", "水", "water")
	rad2ID, rad2Pub := seedRadical(t, f.database, "person", "人", "person")
	kanji1ID, kanji1Pub := seedKanji(t, f.database, "休", "rest", &rad2ID)
	seedKanjiReading(t, f.database, kanji1ID, "on", "キュウ", "", true, true, 0)
	seedKanjiReading(t, f.database, kanji1ID, "kun", "やす", "む", true, true, 1)
	seedKanjiReading(t, f.database, kanji1ID, "nanori", "よし", "", false, false, 2)
	kanji2ID, kanji2Pub := seedKanji(t, f.database, "浴", "bathe", &rad1ID)
	seedKanjiReading(t, f.database, kanji2ID, "on", "ヨク", "", true, true, 0)
	seedKanjiReading(t, f.database, kanji2ID, "nanori", "みち", "", false, false, 1)
	_ = rad1ID

	// Root deck defaults: includeComponents=direct, skipEarlierItems=true, allowMnemonics=false.
	direct := collections.IncludeComponentsDirect
	noneMode := collections.IncludeComponentsNone
	boolTrue := true

	root, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{
		Title: "Master Deck",
		Settings: &collections.CreateSettingsInput{
			DefaultIncludeComponents: &direct,
			DefaultSkipEarlierItems:  &boolTrue,
			EnabledLocales:           []string{"en", "de"},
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
	deckOverlay, err := f.svc.PutItemOverlay(ctx, f.owner.principal, ch2.ID, kanji1Pub, entryoverlay.DeckOverlay{
		ReadingSelectionMode: entryoverlay.SelectionAllExceptHidden,
		ReadingRules:         []entryoverlay.ReadingKey{{ReadingType: "kun", Reading: "やす", Okurigana: "む"}},
		CustomReadings:       []entryoverlay.CustomReading{{ReadingType: "on", Reading: "きゅう", Okurigana: "", IsPrimary: false, SortOrder: 0}},
		Note:                 testDoc(t, "Deck kanji note"),
		Translations: map[string]entryoverlay.DeckLocaleOverlay{
			"en": {
				Synonyms:        []string{"relax"},
				MeaningMnemonic: testDoc(t, "Lean against a tree"),
				ReadingMnemonic: testDoc(t, "Q-time rest"),
			},
			"de": {
				Synonyms: []string{"ausruhen"},
			},
		},
	})
	if err != nil {
		t.Fatalf("PutItemOverlay kanji1: %v", err)
	}
	if docText(deckOverlay.Note) != "Deck kanji note" || len(deckOverlay.CustomReadings) != 1 {
		t.Fatalf("unexpected saved deckOverlay: %+v", deckOverlay)
	}

	// Radical overlay rejects readingRules / customReadings / readingMnemonic.
	if _, err := f.svc.PutItemOverlay(ctx, f.owner.principal, ch1.ID, rad2Pub, entryoverlay.DeckOverlay{
		Translations: map[string]entryoverlay.DeckLocaleOverlay{
			"en": {ReadingMnemonic: testDoc(t, "Not allowed on radical")},
		},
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
		k1Item.OverlaySummary.ActiveReadingCount != 2 || // canonical キュウ (1 active after hiding やすむ; nanori excluded) + custom きゅう (1) = 2
		k1Item.OverlaySummary.TotalReadingCount != 3 || // 2 non-nanori canonical + 1 custom = 3 (nanori よし excluded)
		len(k1Item.OverlaySummary.ActiveReadings) != 2 ||
		k1Item.OverlaySummary.ActiveReadings[0].Reading != "キュウ" ||
		k1Item.OverlaySummary.ActiveReadings[1].Reading != "きゅう" ||
		k1Item.OverlaySummary.ActiveReadings[1].Source != entryoverlay.SourceCollection ||
		!k1Item.OverlaySummary.HasNote ||
		!k1Item.OverlaySummary.HasMnemonic ||
		len(k1Item.Entry.Meanings) != 1 ||
		len(k1Item.Entry.Readings) != 3 {
		t.Fatalf("unexpected enriched kanji item / overlaySummary: %+v", k1Item)
	}
	// Kanji2 (1 on + 1 excluded nanori) defaults to selected_only with anchor reading ヨク (1/1 readings).
	k2Item := ch2Items.Items[1]
	if !k2Item.OverlaySummary.HasOverlay ||
		k2Item.OverlaySummary.ReadingSelectionMode != entryoverlay.SelectionSelectedOnly ||
		k2Item.OverlaySummary.ActiveReadingCount != 1 ||
		k2Item.OverlaySummary.TotalReadingCount != 1 ||
		len(k2Item.OverlaySummary.ActiveReadings) != 1 ||
		k2Item.OverlaySummary.ActiveReadings[0].Reading != "ヨク" {
		t.Fatalf("unexpected kanji2 anchor-defaulted overlaySummary (nanori should not inflate total): %+v", k2Item.OverlaySummary)
	}

	// Seed personal overlay for owner on kanji1, then verify GetItemEffective is strictly Deck-only
	// (personal synonyms, mnemonics, and notes never bleed into deck resolution).
	if _, err := f.overlaySvc.Put(ctx, f.owner.principal, kanji1Pub, overlays.PutInput{
		Content: entryoverlay.ContentOverlay{
			Synonyms:        []string{"nap"},
			MeaningMnemonic: testDoc(t, "Personal override ignored in deck"),
			Note:            testDoc(t, "Personal study note"),
		},
	}); err != nil {
		t.Fatalf("PutKanjiOverlay personal: %v", err)
	}
	eff1, err := f.svc.GetItemEffective(ctx, f.owner.principal, ch2.ID, kanji1Pub, "en")
	if err != nil {
		t.Fatalf("GetItemEffective: %v", err)
	}
	if eff1.Resolved.ActiveLocale != "en" ||
		docText(eff1.Resolved.MeaningMnemonic) != "Lean against a tree" ||
		eff1.Resolved.MeaningMnemonicSource != entryoverlay.SourceCollection ||
		eff1.Resolved.MeaningMnemonicLocale != "en" {
		t.Fatalf("unexpected GetItemEffective (en): %+v", eff1)
	}
	for _, m := range eff1.Resolved.Meanings {
		if m.Meaning == "nap" {
			t.Fatalf("personal synonym 'nap' must not appear in deck effective meanings: %+v", eff1.Resolved.Meanings)
		}
	}

	// Viewing the same bilingual deck in "de" resolves DE synonym and falls back Deck[de] -> Deck[en] for mnemonic.
	effDe, err := f.svc.GetItemEffective(ctx, f.owner.principal, ch2.ID, kanji1Pub, "de")
	if err != nil {
		t.Fatalf("GetItemEffective (de): %v", err)
	}
	if effDe.Resolved.ActiveLocale != "de" ||
		effDe.Resolved.ResolvedMeaningLocale != "de" ||
		docText(effDe.Resolved.MeaningMnemonic) != "Lean against a tree" ||
		effDe.Resolved.MeaningMnemonicLocale != "en" {
		t.Fatalf("unexpected GetItemEffective (de): %+v", effDe)
	}

	// Disable "de" on root -> dormant DE translation is hidden from DeckOverlay, ListItems ?q= search,
	// PutItemOverlay rejects writes to disabled "de", cross-user Clone omits dormant "de", and re-enabling restores it!
	if _, err := f.svc.Patch(ctx, f.owner.principal, root.ID, collections.PatchInput{
		Settings: &collections.PatchSettingsInput{
			HasEnabledLocales: true,
			EnabledLocales:    []string{"en"},
		},
	}); err != nil {
		t.Fatalf("Patch disable de: %v", err)
	}
	effDisabledDe, err := f.svc.GetItemEffective(ctx, f.owner.principal, ch2.ID, kanji1Pub, "de")
	if err != nil {
		t.Fatalf("GetItemEffective after disabling de: %v", err)
	}
	if effDisabledDe.Resolved.ActiveLocale != "en" {
		t.Fatalf("expected pinned activeLocale=en after disabling de, got %q", effDisabledDe.Resolved.ActiveLocale)
	}
	if _, exists := effDisabledDe.DeckOverlay.Translations["de"]; exists {
		t.Fatalf("expected dormant de translation excluded from active DeckOverlay: %+v", effDisabledDe.DeckOverlay)
	}
	// ListItems ?q= must NOT match dormant disabled-locale synonym "ausruhen".
	dormantSearch, err := f.svc.ListItems(ctx, f.owner.principal, ch2.ID, collections.ListItemsFilter{
		Locale: "en",
		Query:  "ausruhen",
	})
	if err != nil {
		t.Fatalf("ListItems dormant search: %v", err)
	}
	if dormantSearch.Total != 0 || len(dormantSearch.Items) != 0 {
		t.Fatalf("expected dormant disabled-locale synonym hidden from ?q= search, got %+v", dormantSearch)
	}
	// PutItemOverlay on child deck rejects disabled locale "de" with overlay.locale.not_enabled.
	if _, err := f.svc.PutItemOverlay(ctx, f.owner.principal, ch2.ID, kanji1Pub, entryoverlay.DeckOverlay{
		Translations: map[string]entryoverlay.DeckLocaleOverlay{
			"de": {Synonyms: []string{"verboten"}},
		},
	}); err == nil {
		t.Fatalf("expected PutItemOverlay to reject disabled locale de")
	}
	// Cross-user Clone of a published deck must NOT copy/expose dormant disabled-locale rows.
	if _, err := f.svc.Patch(ctx, f.owner.principal, root.ID, collections.PatchInput{
		HasVisibility: true,
		Visibility:    string(authz.VisibilityPublished),
	}); err == nil {
		clonedByStranger, cloneErr := f.svc.Clone(ctx, f.stranger.principal, ch2.ID, collections.CloneInput{
			IncludeNotes: true,
		})
		if cloneErr != nil {
			t.Fatalf("Clone published child with dormant de: %v", cloneErr)
		}
		if _, err := f.svc.Patch(ctx, f.stranger.principal, clonedByStranger.ID, collections.PatchInput{
			Settings: &collections.PatchSettingsInput{
				HasEnabledLocales: true,
				EnabledLocales:    []string{"en", "de"},
			},
		}); err != nil {
			t.Fatalf("Patch enable de on stranger clone: %v", err)
		}
		strangerEff, err := f.svc.GetItemEffective(ctx, f.stranger.principal, clonedByStranger.ID, kanji1Pub, "de")
		if err != nil {
			t.Fatalf("GetItemEffective on stranger clone: %v", err)
		}
		if len(strangerEff.DeckOverlay.Translations["de"].Synonyms) != 0 {
			t.Fatalf("cross-user clone leaked dormant disabled-locale synonyms: %+v", strangerEff.DeckOverlay.Translations)
		}
	}
	// Re-enable "de" -> dormant DE synonym "ausruhen" is intact!
	if _, err := f.svc.Patch(ctx, f.owner.principal, root.ID, collections.PatchInput{
		Settings: &collections.PatchSettingsInput{
			HasEnabledLocales: true,
			EnabledLocales:    []string{"en", "de"},
		},
	}); err != nil {
		t.Fatalf("Patch re-enable de: %v", err)
	}
	effRestoredDe, err := f.svc.GetItemEffective(ctx, f.owner.principal, ch2.ID, kanji1Pub, "de")
	if err != nil || len(effRestoredDe.DeckOverlay.Translations["de"].Synonyms) != 1 || effRestoredDe.DeckOverlay.Translations["de"].Synonyms[0] != "ausruhen" {
		t.Fatalf("expected dormant de translation restored intact: %+v / %v", effRestoredDe.DeckOverlay.Translations, err)
	}

	// MoveItem moves kanji1 + its overlay (rules, customReadings, translations, synonyms, note) from Ch 2 to Ch 1 atomically!
	movedItem, err := f.svc.MoveItem(ctx, f.owner.principal, ch2.ID, kanji1Pub, ch1.ID, "en")
	if err != nil {
		t.Fatalf("MoveItem ch2 -> ch1: %v", err)
	}
	if !movedItem.OverlaySummary.HasOverlay ||
		docText(movedItem.Note) != "Deck kanji note" ||
		len(movedItem.OverlaySummary.CustomReadings) != 1 ||
		movedItem.OverlaySummary.ActiveReadingCount != 2 ||
		movedItem.OverlaySummary.TotalReadingCount != 3 ||
		len(movedItem.OverlaySummary.ActiveReadings) != 2 ||
		movedItem.OverlaySummary.ActiveReadings[0].Reading != "キュウ" ||
		movedItem.OverlaySummary.ActiveReadings[1].Reading != "きゅう" {
		t.Fatalf("expected deck overlay preserved after MoveItem: %+v", movedItem)
	}
	if _, err := f.svc.GetItemEffective(ctx, f.owner.principal, ch2.ID, kanji1Pub, "en"); !errors.Is(err, collections.ErrItemNotFound) {
		t.Fatalf("expected moved item absent from source deck ch2, got %v", err)
	}
	movedEff, err := f.svc.GetItemEffective(ctx, f.owner.principal, ch1.ID, kanji1Pub, "en")
	if err != nil || len(movedEff.DeckOverlay.ReadingRules) != 1 || len(movedEff.DeckOverlay.Translations["en"].Synonyms) != 1 || len(movedEff.DeckOverlay.Translations["de"].Synonyms) != 1 {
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

func TestIdenticalGlyphRadicalEquivalenceInAddItems(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := setupFixture(t)

	// Seed identical-glyph tree pair (radTree 木 <-> kanjiTree 木) and compound kanji.
	radTreeID, radTreePub := seedRadical(t, f.database, "tree", "木", "Tree")
	kanjiTreeID, kanjiTreePub := seedKanji(t, f.database, "木", "tree", &radTreeID)
	linkKanjiComponent(t, f.database, kanjiTreeID, radTreeID, 0)
	if _, err := f.database.WriteQueries().UpsertRadicalOriginKanji(ctx, sqlcgen.UpsertRadicalOriginKanjiParams{
		RadicalID: radTreeID, KanjiID: kanjiTreeID,
	}); err != nil {
		t.Fatalf("UpsertRadicalOriginKanji(tree): %v", err)
	}

	kanjiSakuraID, kanjiSakuraPub := seedKanji(t, f.database, "桜", "cherry blossom", &radTreeID)
	linkKanjiComponent(t, f.database, kanjiSakuraID, radTreeID, 0)

	kanjiPineID, kanjiPinePub := seedKanji(t, f.database, "松", "pine", &radTreeID)
	linkKanjiComponent(t, f.database, kanjiPineID, radTreeID, 0)

	kanjiForestID, kanjiForestPub := seedKanji(t, f.database, "林", "grove", nil)
	linkKanjiComponent(t, f.database, kanjiForestID, kanjiTreeID, 0)

	// Seed positional/shape variants that MUST NEVER be suppressed:
	// 1) 氵 (sanzui) has originKanji 水, distinct character from 水.
	// 2) ⺼ (meat-moon) has originKanji 肉, distinct character from 肉 and 月.
	radSanzuiID, radSanzuiPub := seedRadical(t, f.database, "water-left", "氵", "Three-Dot Water")
	kanjiWaterID, kanjiWaterPub := seedKanji(t, f.database, "水", "water", nil)
	if _, err := f.database.WriteQueries().UpsertRadicalOriginKanji(ctx, sqlcgen.UpsertRadicalOriginKanjiParams{
		RadicalID: radSanzuiID, KanjiID: kanjiWaterID,
	}); err != nil {
		t.Fatalf("UpsertRadicalOriginKanji(sanzui): %v", err)
	}
	kanjiSeaID, kanjiSeaPub := seedKanji(t, f.database, "海", "sea", nil)
	linkKanjiComponent(t, f.database, kanjiSeaID, radSanzuiID, 0)

	radMeatMoonID, radMeatMoonPub := seedRadical(t, f.database, "meat-moon", "⺼", "Meat (Moon)")
	kanjiMeatID, kanjiMeatPub := seedKanji(t, f.database, "肉", "meat", nil)
	if _, err := f.database.WriteQueries().UpsertRadicalOriginKanji(ctx, sqlcgen.UpsertRadicalOriginKanjiParams{
		RadicalID: radMeatMoonID, KanjiID: kanjiMeatID,
	}); err != nil {
		t.Fatalf("UpsertRadicalOriginKanji(meat-moon): %v", err)
	}
	_, kanjiMoonPub := seedKanji(t, f.database, "月", "moon", nil)
	kanjiArmID, kanjiArmPub := seedKanji(t, f.database, "腕", "arm", &radMeatMoonID)
	linkKanjiComponent(t, f.database, kanjiArmID, radMeatMoonID, 0)

	direct := collections.IncludeComponentsDirect
	recursive := collections.IncludeComponentsRecursive
	skipTrue := true
	skipFalse := false

	// 1. Same-batch dedup + dependency ordering ([桜, 木] -> [木, 桜]; [木, 桜] -> [木, 桜]; note preserved; recursive [林, 桜]).
	batchReverseDeck, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Batch Reverse"})
	if err != nil {
		t.Fatalf("Create batchReverseDeck: %v", err)
	}
	resBatchRev, err := f.svc.AddItems(ctx, f.owner.principal, batchReverseDeck.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{
			{EntryID: kanjiSakuraPub, Note: testDoc(t, "a")},
			{EntryID: kanjiTreePub, Note: testDoc(t, "b")},
		},
		IncludeComponents: &direct,
	})
	if err != nil {
		t.Fatalf("AddItems [桜, 木]: %v", err)
	}
	if len(resBatchRev.Added) != 2 ||
		resBatchRev.Added[0].EntryID != kanjiTreePub || resBatchRev.Added[0].AddedAsComponent ||
		resBatchRev.Added[1].EntryID != kanjiSakuraPub || resBatchRev.Added[1].AddedAsComponent ||
		len(resBatchRev.SkippedAlreadyPresent) != 0 || len(resBatchRev.SkippedCoveredByEarlierItems) != 0 {
		t.Fatalf("AddItems [桜, 木] = %+v, want [木(explicit), 桜(explicit)] with empty skips", resBatchRev)
	}
	listedBatchRev, err := f.svc.ListItems(ctx, f.owner.principal, batchReverseDeck.ID, collections.ListItemsFilter{Locale: "en"})
	if err != nil || len(listedBatchRev.Items) != 2 ||
		listedBatchRev.Items[0].Entry.ID != kanjiTreePub || docText(listedBatchRev.Items[0].Note) != "b" ||
		listedBatchRev.Items[1].Entry.ID != kanjiSakuraPub || docText(listedBatchRev.Items[1].Note) != "a" {
		t.Fatalf("expected kanjiTree note \"b\" and sakura note \"a\" preserved in order, got %+v / %v", listedBatchRev.Items, err)
	}

	batchForwardDeck, _ := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Batch Forward"})
	resBatchFwd, err := f.svc.AddItems(ctx, f.owner.principal, batchForwardDeck.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{
			{EntryID: kanjiTreePub},
			{EntryID: kanjiSakuraPub},
		},
		IncludeComponents: &direct,
	})
	if err != nil {
		t.Fatalf("AddItems [木, 桜]: %v", err)
	}
	if len(resBatchFwd.Added) != 2 ||
		resBatchFwd.Added[0].EntryID != kanjiTreePub || resBatchFwd.Added[0].AddedAsComponent ||
		resBatchFwd.Added[1].EntryID != kanjiSakuraPub || resBatchFwd.Added[1].AddedAsComponent {
		t.Fatalf("AddItems [木, 桜] = %+v, want [木(explicit), 桜(explicit)]", resBatchFwd.Added)
	}

	recBatchDeck, _ := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Batch Recursive"})
	resRecBatch, err := f.svc.AddItems(ctx, f.owner.principal, recBatchDeck.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{
			{EntryID: kanjiForestPub},
			{EntryID: kanjiSakuraPub},
		},
		IncludeComponents: &recursive,
	})
	if err != nil {
		t.Fatalf("AddItems [林, 桜] recursive: %v", err)
	}
	if len(resRecBatch.Added) != 3 ||
		resRecBatch.Added[0].EntryID != kanjiTreePub || !resRecBatch.Added[0].AddedAsComponent ||
		resRecBatch.Added[1].EntryID != kanjiForestPub || resRecBatch.Added[1].AddedAsComponent ||
		resRecBatch.Added[2].EntryID != kanjiSakuraPub || resRecBatch.Added[2].AddedAsComponent {
		t.Fatalf("AddItems [林, 桜] recursive = %+v, want [木(comp), 林(explicit), 桜(explicit)]", resRecBatch.Added)
	}

	// 2. Explicit radical add is NEVER suppressed (same batch, existing deck, earlier tree).
	explicitBatchDeck, _ := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Explicit Batch"})
	resExpBatch, err := f.svc.AddItems(ctx, f.owner.principal, explicitBatchDeck.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{
			{EntryID: radTreePub},
			{EntryID: kanjiTreePub},
			{EntryID: kanjiSakuraPub},
		},
		IncludeComponents: &direct,
	})
	if err != nil || len(resExpBatch.Added) != 3 ||
		resExpBatch.Added[0].EntryID != radTreePub || resExpBatch.Added[0].AddedAsComponent ||
		resExpBatch.Added[1].EntryID != kanjiTreePub || resExpBatch.Added[1].AddedAsComponent ||
		resExpBatch.Added[2].EntryID != kanjiSakuraPub || resExpBatch.Added[2].AddedAsComponent {
		t.Fatalf("AddItems explicit [radTree, 木, 桜] = (%+v, %v), want all 3 explicit", resExpBatch.Added, err)
	}

	// 3. Target-deck already has identical-glyph kanji -> suppresses auto-added radical (and keeps explicit radical).
	targetDeck, _ := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Target Deck"})
	if _, err := f.svc.AddItems(ctx, f.owner.principal, targetDeck.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{{EntryID: kanjiTreePub}},
	}); err != nil {
		t.Fatalf("seed targetDeck with 木: %v", err)
	}
	resTargetAdd, err := f.svc.AddItems(ctx, f.owner.principal, targetDeck.ID, collections.AddItemsInput{
		Entries:           []collections.AddItemEntryInput{{EntryID: kanjiSakuraPub}},
		IncludeComponents: &direct,
	})
	if err != nil {
		t.Fatalf("AddItems 桜 to deck with 木: %v", err)
	}
	if len(resTargetAdd.Added) != 1 || resTargetAdd.Added[0].EntryID != kanjiSakuraPub ||
		resTargetAdd.Added[0].AddedAsComponent ||
		len(resTargetAdd.SkippedAlreadyPresent) != 0 ||
		len(resTargetAdd.SkippedCoveredByEarlierItems) != 0 ||
		resTargetAdd.TotalItems != 2 {
		t.Fatalf("targetDeck AddItems(桜) = %+v, want Added=[桜(explicit)], empty skips, TotalItems=2", resTargetAdd)
	}
	listedTargetAdd, err := f.svc.ListItems(ctx, f.owner.principal, targetDeck.ID, collections.ListItemsFilter{Locale: "en"})
	if err != nil || len(listedTargetAdd.Items) != 2 ||
		listedTargetAdd.Items[0].Entry.ID != kanjiTreePub || listedTargetAdd.Items[1].Entry.ID != kanjiSakuraPub {
		t.Fatalf("targetDeck DB items after suppression = %+v / %v, want [木, 桜]", listedTargetAdd.Items, err)
	}
	// Target-deck already contains 木 + same-batch [桜, 木] -> SkippedAlreadyPresent reports 木, radTree stays suppressed, 桜 added.
	resTargetBatch, err := f.svc.AddItems(ctx, f.owner.principal, targetDeck.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{
			{EntryID: kanjiPinePub},
			{EntryID: kanjiTreePub},
		},
		IncludeComponents: &direct,
	})
	if err != nil {
		t.Fatalf("targetDeck AddItems([松, 木]): %v", err)
	}
	if len(resTargetBatch.Added) != 1 || resTargetBatch.Added[0].EntryID != kanjiPinePub ||
		len(resTargetBatch.SkippedAlreadyPresent) != 1 || resTargetBatch.SkippedAlreadyPresent[0].EntryID != kanjiTreePub ||
		len(resTargetBatch.SkippedCoveredByEarlierItems) != 0 || resTargetBatch.TotalItems != 3 {
		t.Fatalf("targetDeck AddItems([松, 木]) = %+v, want Added=[松], SkippedAlreadyPresent=[木], TotalItems=3", resTargetBatch)
	}
	// Explicit add of radTree into targetDeck MUST succeed even though kanjiTree is present.
	resTargetExpRad, err := f.svc.AddItems(ctx, f.owner.principal, targetDeck.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{{EntryID: radTreePub}},
	})
	if err != nil || len(resTargetExpRad.Added) != 1 || resTargetExpRad.Added[0].EntryID != radTreePub || resTargetExpRad.TotalItems != 4 {
		t.Fatalf("explicit add radTree into deck with 木 = (%+v, %v), want radTree added", resTargetExpRad, err)
	}

	// 4. Earlier-tree collection has identical-glyph kanji (skip=true vs skip=false, explicit add, tie-break).
	course, _ := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Course"})
	lesson1, _ := f.svc.CreateChild(ctx, f.owner.principal, course.ID, collections.CreateChildInput{Title: "Lesson 1"})
	lesson2, _ := f.svc.CreateChild(ctx, f.owner.principal, course.ID, collections.CreateChildInput{Title: "Lesson 2"})
	lesson3, _ := f.svc.CreateChild(ctx, f.owner.principal, course.ID, collections.CreateChildInput{Title: "Lesson 3"})

	if _, err := f.svc.AddItems(ctx, f.owner.principal, lesson1.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{{EntryID: kanjiTreePub}},
	}); err != nil {
		t.Fatalf("seed lesson1 with 木: %v", err)
	}

	// 4a. skipEarlierItems=true -> radTree covered by Lesson 1.
	resL2SkipTrue, err := f.svc.AddItems(ctx, f.owner.principal, lesson2.ID, collections.AddItemsInput{
		Entries:           []collections.AddItemEntryInput{{EntryID: kanjiSakuraPub}},
		IncludeComponents: &direct,
		SkipEarlierItems:  &skipTrue,
	})
	if err != nil {
		t.Fatalf("lesson2 AddItems(桜, skip=true): %v", err)
	}
	if len(resL2SkipTrue.Added) != 1 || resL2SkipTrue.Added[0].EntryID != kanjiSakuraPub ||
		resL2SkipTrue.Added[0].AddedAsComponent ||
		len(resL2SkipTrue.SkippedAlreadyPresent) != 0 ||
		len(resL2SkipTrue.SkippedCoveredByEarlierItems) != 1 ||
		resL2SkipTrue.SkippedCoveredByEarlierItems[0].EntryID != radTreePub ||
		resL2SkipTrue.SkippedCoveredByEarlierItems[0].CoveredByCollection.ID != lesson1.ID ||
		resL2SkipTrue.TotalItems != 1 {
		t.Fatalf("lesson2 skip=true = %+v, want Added=[桜(explicit)] + Covered=[radTree by lesson1], TotalItems=1", resL2SkipTrue)
	}
	listedL2, err := f.svc.ListItems(ctx, f.owner.principal, lesson2.ID, collections.ListItemsFilter{Locale: "en"})
	if err != nil || len(listedL2.Items) != 1 || listedL2.Items[0].Entry.ID != kanjiSakuraPub {
		t.Fatalf("lesson2 DB items after earlier-tree suppression = %+v / %v, want [桜]", listedL2.Items, err)
	}

	// 4b. CheckItemPresence MUST remain unchanged (kanjiTree covered by lesson1, radTree NOT covered).
	presence, err := f.svc.CheckItemPresence(ctx, f.owner.principal, lesson2.ID, []string{radTreePub, kanjiTreePub})
	if err != nil {
		t.Fatalf("CheckItemPresence(lesson2): %v", err)
	}
	if len(presence.PresentIDs) != 0 {
		t.Fatalf("CheckItemPresence(lesson2) PresentIDs = %+v, want []", presence.PresentIDs)
	}
	if covKanji, ok := presence.CoveredByEarlier[kanjiTreePub]; !ok || covKanji.ID != lesson1.ID {
		t.Fatalf("CheckItemPresence expected kanjiTree covered by lesson1, got %+v", presence)
	}
	if _, ok := presence.CoveredByEarlier[radTreePub]; ok {
		t.Fatalf("CheckItemPresence must NOT mark radTree covered when only kanjiTree is earlier: %+v", presence)
	}

	// 4c. Explicit add of radTree in Lesson 2 with skipEarlierItems=true MUST still insert radTree.
	resL2ExpRad, err := f.svc.AddItems(ctx, f.owner.principal, lesson2.ID, collections.AddItemsInput{
		Entries:          []collections.AddItemEntryInput{{EntryID: radTreePub}},
		SkipEarlierItems: &skipTrue,
	})
	if err != nil || len(resL2ExpRad.Added) != 1 || resL2ExpRad.Added[0].EntryID != radTreePub {
		t.Fatalf("lesson2 explicit radTree with skip=true = (%+v, %v), want radTree added", resL2ExpRad, err)
	}

	// 4d. Earliest-collection tie-break: Lesson 1 has 木 (kanji), Lesson 2 now has radTree (radical).
	// Lesson 3 adding 松 with skip=true must attribute radTree coverage to Lesson 1 (pre-order earliest).
	resL3Tie, err := f.svc.AddItems(ctx, f.owner.principal, lesson3.ID, collections.AddItemsInput{
		Entries:           []collections.AddItemEntryInput{{EntryID: kanjiPinePub}},
		IncludeComponents: &direct,
		SkipEarlierItems:  &skipTrue,
	})
	if err != nil {
		t.Fatalf("lesson3 AddItems(松, skip=true): %v", err)
	}
	if len(resL3Tie.Added) != 1 || resL3Tie.Added[0].EntryID != kanjiPinePub ||
		len(resL3Tie.SkippedCoveredByEarlierItems) != 1 ||
		resL3Tie.SkippedCoveredByEarlierItems[0].EntryID != radTreePub ||
		resL3Tie.SkippedCoveredByEarlierItems[0].CoveredByCollection.ID != lesson1.ID {
		t.Fatalf("lesson3 tie-break = %+v, want Added=[松] and radTree coverage attributed to lesson1 (%s)", resL3Tie, lesson1.ID)
	}

	// 4e. skipEarlierItems=false -> radTree IS added as component in a fresh lesson after Lesson 1.
	lesson4, _ := f.svc.CreateChild(ctx, f.owner.principal, course.ID, collections.CreateChildInput{Title: "Lesson 4"})
	resL4NoSkip, err := f.svc.AddItems(ctx, f.owner.principal, lesson4.ID, collections.AddItemsInput{
		Entries:           []collections.AddItemEntryInput{{EntryID: kanjiSakuraPub}},
		IncludeComponents: &direct,
		SkipEarlierItems:  &skipFalse,
	})
	if err != nil {
		t.Fatalf("lesson4 AddItems(桜, skip=false): %v", err)
	}
	if len(resL4NoSkip.Added) != 2 ||
		resL4NoSkip.Added[0].EntryID != radTreePub || !resL4NoSkip.Added[0].AddedAsComponent ||
		resL4NoSkip.Added[1].EntryID != kanjiSakuraPub || resL4NoSkip.Added[1].AddedAsComponent {
		t.Fatalf("lesson4 skip=false = %+v, want [radTree(comp), 桜(explicit)]", resL4NoSkip.Added)
	}

	// 5. One-way kanji -> radical invariant (radical in Lesson 1 NEVER suppresses kanji in Lesson 2).
	radFirstCourse, _ := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Rad First Course"})
	rfL1, _ := f.svc.CreateChild(ctx, f.owner.principal, radFirstCourse.ID, collections.CreateChildInput{Title: "RF Lesson 1"})
	rfL2, _ := f.svc.CreateChild(ctx, f.owner.principal, radFirstCourse.ID, collections.CreateChildInput{Title: "RF Lesson 2"})
	if _, err := f.svc.AddItems(ctx, f.owner.principal, rfL1.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{{EntryID: radTreePub}},
	}); err != nil {
		t.Fatalf("seed rfL1 with radTree: %v", err)
	}
	resRFL2, err := f.svc.AddItems(ctx, f.owner.principal, rfL2.ID, collections.AddItemsInput{
		Entries:          []collections.AddItemEntryInput{{EntryID: kanjiTreePub}},
		SkipEarlierItems: &skipTrue,
	})
	if err != nil {
		t.Fatalf("rfL2 AddItems(木, skip=true): %v", err)
	}
	if len(resRFL2.Added) != 1 || resRFL2.Added[0].EntryID != kanjiTreePub || len(resRFL2.SkippedCoveredByEarlierItems) != 0 {
		t.Fatalf("rfL2 = %+v, want kanjiTree added (one-way invariant)", resRFL2)
	}

	// 6. Positional/shape variants (氵 vs 水, ⺼ vs 肉/月) MUST NEVER be suppressed across batch, target, or earlier tree.
	varBatchDeck, _ := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Variants Batch"})
	resVarBatch, err := f.svc.AddItems(ctx, f.owner.principal, varBatchDeck.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{
			{EntryID: kanjiSeaPub},
			{EntryID: kanjiWaterPub},
			{EntryID: kanjiArmPub},
			{EntryID: kanjiMeatPub},
			{EntryID: kanjiMoonPub},
		},
		IncludeComponents: &direct,
	})
	if err != nil {
		t.Fatalf("variants same-batch AddItems: %v", err)
	}
	wantVarBatch := []struct {
		id   string
		comp bool
	}{
		{radSanzuiPub, true},
		{kanjiSeaPub, false},
		{kanjiWaterPub, false},
		{radMeatMoonPub, true},
		{kanjiArmPub, false},
		{kanjiMeatPub, false},
		{kanjiMoonPub, false},
	}
	if len(resVarBatch.Added) != len(wantVarBatch) {
		t.Fatalf("variants batch added len = %d, want %d; got %+v", len(resVarBatch.Added), len(wantVarBatch), resVarBatch.Added)
	}
	for i, w := range wantVarBatch {
		if resVarBatch.Added[i].EntryID != w.id || resVarBatch.Added[i].AddedAsComponent != w.comp {
			t.Fatalf("variants batch[%d] = %+v, want (%s, comp=%v)", i, resVarBatch.Added[i], w.id, w.comp)
		}
	}

	varTargetDeck, _ := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Variants Target"})
	if _, err := f.svc.AddItems(ctx, f.owner.principal, varTargetDeck.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{
			{EntryID: kanjiWaterPub},
			{EntryID: kanjiMeatPub},
			{EntryID: kanjiMoonPub},
		},
	}); err != nil {
		t.Fatalf("seed varTargetDeck: %v", err)
	}
	resVarTarget, err := f.svc.AddItems(ctx, f.owner.principal, varTargetDeck.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{
			{EntryID: kanjiSeaPub},
			{EntryID: kanjiArmPub},
		},
		IncludeComponents: &direct,
	})
	if err != nil {
		t.Fatalf("variants target AddItems: %v", err)
	}
	if len(resVarTarget.Added) != 4 ||
		resVarTarget.Added[0].EntryID != radSanzuiPub || !resVarTarget.Added[0].AddedAsComponent ||
		resVarTarget.Added[1].EntryID != kanjiSeaPub ||
		resVarTarget.Added[2].EntryID != radMeatMoonPub || !resVarTarget.Added[2].AddedAsComponent ||
		resVarTarget.Added[3].EntryID != kanjiArmPub {
		t.Fatalf("variants target = %+v, want [氵(comp), 海, ⺼(comp), 腕]", resVarTarget.Added)
	}

	varCourse, _ := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Variants Course"})
	varL1, _ := f.svc.CreateChild(ctx, f.owner.principal, varCourse.ID, collections.CreateChildInput{Title: "Var L1"})
	varL2, _ := f.svc.CreateChild(ctx, f.owner.principal, varCourse.ID, collections.CreateChildInput{Title: "Var L2"})
	if _, err := f.svc.AddItems(ctx, f.owner.principal, varL1.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{
			{EntryID: kanjiWaterPub},
			{EntryID: kanjiMeatPub},
			{EntryID: kanjiMoonPub},
		},
	}); err != nil {
		t.Fatalf("seed varL1: %v", err)
	}
	resVarL2, err := f.svc.AddItems(ctx, f.owner.principal, varL2.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{
			{EntryID: kanjiSeaPub},
			{EntryID: kanjiArmPub},
		},
		IncludeComponents: &direct,
		SkipEarlierItems:  &skipTrue,
	})
	if err != nil {
		t.Fatalf("variants earlier-tree AddItems: %v", err)
	}
	if len(resVarL2.Added) != 4 ||
		resVarL2.Added[0].EntryID != radSanzuiPub || !resVarL2.Added[0].AddedAsComponent ||
		resVarL2.Added[1].EntryID != kanjiSeaPub ||
		resVarL2.Added[2].EntryID != radMeatMoonPub || !resVarL2.Added[2].AddedAsComponent ||
		resVarL2.Added[3].EntryID != kanjiArmPub ||
		len(resVarL2.SkippedCoveredByEarlierItems) != 0 {
		t.Fatalf("variants earlier-tree = %+v, want [氵(comp), 海, ⺼(comp), 腕] with 0 skipped", resVarL2)
	}

	// 7. Mixed per-entry IncludeComponents overrides, symmetric earlier-tree tie-break, and cycle across rewritten edge.
	noneMode := collections.IncludeComponentsNone
	mixedDeck, _ := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Mixed Overrides"})
	resMixed, err := f.svc.AddItems(ctx, f.owner.principal, mixedDeck.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{
			{EntryID: kanjiSakuraPub, IncludeComponents: &direct},
			{EntryID: kanjiTreePub, IncludeComponents: &noneMode},
		},
	})
	if err != nil {
		t.Fatalf("mixed [桜(direct), 木(none)]: %v", err)
	}
	if len(resMixed.Added) != 2 ||
		resMixed.Added[0].EntryID != kanjiTreePub || resMixed.Added[0].AddedAsComponent ||
		resMixed.Added[1].EntryID != kanjiSakuraPub || resMixed.Added[1].AddedAsComponent {
		t.Fatalf("mixed [桜(direct), 木(none)] = %+v, want [木(explicit), 桜(explicit)]", resMixed.Added)
	}

	mixedExplicitRadDeck, _ := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Mixed Explicit Rad"})
	resMixedExp, err := f.svc.AddItems(ctx, f.owner.principal, mixedExplicitRadDeck.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{
			{EntryID: kanjiSakuraPub, IncludeComponents: &direct},
			{EntryID: radTreePub, IncludeComponents: &noneMode},
			{EntryID: kanjiTreePub, IncludeComponents: &noneMode},
		},
	})
	if err != nil {
		t.Fatalf("mixed [桜(direct), radTree(none), 木(none)]: %v", err)
	}
	if len(resMixedExp.Added) != 3 ||
		resMixedExp.Added[0].EntryID != radTreePub || resMixedExp.Added[0].AddedAsComponent ||
		resMixedExp.Added[1].EntryID != kanjiSakuraPub || resMixedExp.Added[1].AddedAsComponent ||
		resMixedExp.Added[2].EntryID != kanjiTreePub || resMixedExp.Added[2].AddedAsComponent {
		t.Fatalf("mixed explicit rad = %+v, want [radTree(explicit), 桜(explicit), 木(explicit)]", resMixedExp.Added)
	}

	// Symmetric tie-break: L1 has radTree, L2 has kanjiTree -> L3 adding 桜 attributes coverage to L1.
	symCourse, _ := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Sym Course"})
	symL1, _ := f.svc.CreateChild(ctx, f.owner.principal, symCourse.ID, collections.CreateChildInput{Title: "Sym L1"})
	symL2, _ := f.svc.CreateChild(ctx, f.owner.principal, symCourse.ID, collections.CreateChildInput{Title: "Sym L2"})
	symL3, _ := f.svc.CreateChild(ctx, f.owner.principal, symCourse.ID, collections.CreateChildInput{Title: "Sym L3"})
	if _, err := f.svc.AddItems(ctx, f.owner.principal, symL1.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{{EntryID: radTreePub}},
	}); err != nil {
		t.Fatalf("seed symL1: %v", err)
	}
	if _, err := f.svc.AddItems(ctx, f.owner.principal, symL2.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{{EntryID: kanjiTreePub}},
	}); err != nil {
		t.Fatalf("seed symL2: %v", err)
	}
	resSymL3, err := f.svc.AddItems(ctx, f.owner.principal, symL3.ID, collections.AddItemsInput{
		Entries:           []collections.AddItemEntryInput{{EntryID: kanjiSakuraPub}},
		IncludeComponents: &direct,
		SkipEarlierItems:  &skipTrue,
	})
	if err != nil {
		t.Fatalf("symL3 AddItems(桜): %v", err)
	}
	if len(resSymL3.Added) != 1 || resSymL3.Added[0].EntryID != kanjiSakuraPub ||
		len(resSymL3.SkippedCoveredByEarlierItems) != 1 ||
		resSymL3.SkippedCoveredByEarlierItems[0].EntryID != radTreePub ||
		resSymL3.SkippedCoveredByEarlierItems[0].CoveredByCollection.ID != symL1.ID {
		t.Fatalf("symL3 tie-break = %+v, want radTree covered by symL1 (%s)", resSymL3, symL1.ID)
	}

	// Cycle across rewritten identical-glyph radical edges (A -> radB, B -> radA).
	radA, _ := seedRadical(t, f.database, "cyc-a", "甲", "Cycle A")
	radB, _ := seedRadical(t, f.database, "cyc-b", "乙", "Cycle B")
	kA, kAPub := seedKanji(t, f.database, "甲", "cycle a", nil)
	kB, kBPub := seedKanji(t, f.database, "乙", "cycle b", nil)
	linkKanjiComponent(t, f.database, kA, radB, 0)
	linkKanjiComponent(t, f.database, kB, radA, 0)

	cycDeck, _ := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Cycle Rewrite"})
	resCyc, err := f.svc.AddItems(ctx, f.owner.principal, cycDeck.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{
			{EntryID: kAPub},
			{EntryID: kBPub},
		},
		IncludeComponents: &recursive,
	})
	if err != nil {
		t.Fatalf("cycle rewrite AddItems: %v", err)
	}
	if len(resCyc.Added) != 2 ||
		resCyc.Added[0].EntryID != kBPub || resCyc.Added[0].AddedAsComponent ||
		resCyc.Added[1].EntryID != kAPub || resCyc.Added[1].AddedAsComponent {
		t.Fatalf("cycle rewrite = %+v, want [kB(explicit), kA(explicit)]", resCyc.Added)
	}
}

func TestDeckReadingSummaryAndUntouchedItemPersonalNanori(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := setupFixture(t)

	k1ID, k1Pub := seedKanji(t, f.database, "休", "rest", nil)
	seedKanjiReading(t, f.database, k1ID, "on", "キュウ", "", true, true, 0)
	seedKanjiReading(t, f.database, k1ID, "kun", "やす", "む", true, true, 1)
	seedKanjiReading(t, f.database, k1ID, "nanori", "よし", "", false, false, 2)

	k2ID, k2Pub := seedKanji(t, f.database, "浴", "bathe", nil)
	seedKanjiReading(t, f.database, k2ID, "on", "ヨク", "", true, true, 0)
	seedKanjiReading(t, f.database, k2ID, "kun", "あ", "びる", true, true, 1)
	seedKanjiReading(t, f.database, k2ID, "nanori", "みち", "", false, false, 2)

	k3ID, k3Pub := seedKanji(t, f.database, "明", "bright", nil)
	seedKanjiReading(t, f.database, k3ID, "on", "メイ", "", true, true, 0)
	seedKanjiReading(t, f.database, k3ID, "nanori", "あき", "", false, false, 1)

	deck, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Reading Summary Deck"})
	if err != nil {
		t.Fatalf("Create deck: %v", err)
	}
	if _, err := f.svc.AddItems(ctx, f.owner.principal, deck.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{
			{EntryID: k1Pub},
			{EntryID: k2Pub},
			{EntryID: k3Pub},
		},
	}); err != nil {
		t.Fatalf("AddItems: %v", err)
	}

	// 1. All non-nanori readings hidden (selected_only with no rules).
	if _, err := f.svc.PutItemOverlay(ctx, f.owner.principal, deck.ID, k1Pub, entryoverlay.DeckOverlay{
		ReadingSelectionMode: entryoverlay.SelectionSelectedOnly,
	}); err != nil {
		t.Fatalf("PutItemOverlay k1 hide all: %v", err)
	}

	// 2. Custom reading matching a hidden canonical reading must not double-count TotalReadingCount.
	if _, err := f.svc.PutItemOverlay(ctx, f.owner.principal, deck.ID, k2Pub, entryoverlay.DeckOverlay{
		ReadingSelectionMode: entryoverlay.SelectionAllExceptHidden,
		ReadingRules: []entryoverlay.ReadingKey{
			{ReadingType: entryoverlay.ReadingTypeKun, Reading: "あ", Okurigana: "びる"},
		},
		CustomReadings: []entryoverlay.CustomReading{
			{ReadingType: entryoverlay.ReadingTypeKun, Reading: "あ", Okurigana: "びる", SortOrder: 0},
		},
	}); err != nil {
		t.Fatalf("PutItemOverlay k2 re-add kun: %v", err)
	}

	listed, err := f.svc.ListItems(ctx, f.owner.principal, deck.ID, collections.ListItemsFilter{Locale: "en"})
	if err != nil || len(listed.Items) != 3 {
		t.Fatalf("ListItems = (%d, %v), want 3", len(listed.Items), err)
	}
	k1Sum := listed.Items[0].OverlaySummary
	if len(k1Sum.ActiveReadings) != 0 || k1Sum.ActiveReadingCount != 0 || k1Sum.TotalReadingCount != 2 {
		t.Fatalf("k1 hidden-all summary = (active=%d, len=%d, total=%d), want (0, 0, 2)",
			k1Sum.ActiveReadingCount, len(k1Sum.ActiveReadings), k1Sum.TotalReadingCount)
	}
	k2Sum := listed.Items[1].OverlaySummary
	if len(k2Sum.ActiveReadings) != 2 || k2Sum.ActiveReadingCount != 2 || k2Sum.TotalReadingCount != 2 {
		t.Fatalf("k2 custom-matches-hidden summary = (active=%d, len=%d, total=%d), want (2, 2, 2)",
			k2Sum.ActiveReadingCount, len(k2Sum.ActiveReadings), k2Sum.TotalReadingCount)
	}

	// Verify single-item reload path (loadCollectionItemByEntry) matches ListItems.
	k1Reloaded, err := f.svc.PatchItem(ctx, f.owner.principal, deck.ID, k1Pub, collections.PatchItemInput{
		HasNote: true, Note: testDoc(t, "check summary"),
	})
	if err != nil {
		t.Fatalf("PatchItem k1: %v", err)
	}
	if len(k1Reloaded.OverlaySummary.ActiveReadings) != 0 || k1Reloaded.OverlaySummary.ActiveReadingCount != 0 || k1Reloaded.OverlaySummary.TotalReadingCount != 2 {
		t.Fatalf("k1 reloaded summary = %+v, want active=0 total=2", k1Reloaded.OverlaySummary)
	}
	k2Reloaded, err := f.svc.PatchItem(ctx, f.owner.principal, deck.ID, k2Pub, collections.PatchItemInput{
		HasNote: true, Note: testDoc(t, "check summary"),
	})
	if err != nil {
		t.Fatalf("PatchItem k2: %v", err)
	}
	if len(k2Reloaded.OverlaySummary.ActiveReadings) != 2 || k2Reloaded.OverlaySummary.ActiveReadingCount != 2 || k2Reloaded.OverlaySummary.TotalReadingCount != 2 {
		t.Fatalf("k2 reloaded summary = %+v, want active=2 total=2", k2Reloaded.OverlaySummary)
	}

	// 3. Untouched deck item (k3) ignores learner personal nanori opt-in (strict deck-only resolution).
	if _, err := f.overlaySvc.Put(ctx, f.owner.principal, k3Pub, overlays.PutInput{
		Content: entryoverlay.ContentOverlay{
			ReadingSelectionMode: entryoverlay.SelectionAllExceptHidden,
			ReadingRules: []entryoverlay.ReadingKey{
				{ReadingType: entryoverlay.ReadingTypeNanori, Reading: "あき"},
			},
		},
	}); err != nil {
		t.Fatalf("overlaySvc.Put k3 nanori opt-in: %v", err)
	}
	eff, err := f.svc.GetItemEffective(ctx, f.owner.principal, deck.ID, k3Pub, "en")
	if err != nil {
		t.Fatalf("GetItemEffective k3: %v", err)
	}
	if len(eff.Resolved.Readings) != 1 || len(eff.Resolved.HiddenCanonicalReadings) != 1 || eff.Resolved.Readings[0].Reading != "メイ" {
		t.Fatalf("untouched deck item must ignore personal nanori opt-in: readings=%+v hidden=%+v",
			eff.Resolved.Readings, eff.Resolved.HiddenCanonicalReadings)
	}
}

func TestVocabDeckExpansionOverlaysAndEffectiveItem(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := setupFixture(t)

	radID, _ := seedRadical(t, f.database, "food-rad", "食", "Food")
	kanID, kanPub := seedKanji(t, f.database, "食", "eat", &radID)

	seedVocab := func(displayForm, reading string, usuallyKana bool, glossEN string, linkKanji int64) string {
		t.Helper()
		vPub, err := publicid.New()
		if err != nil {
			t.Fatalf("publicid.New: %v", err)
		}
		if err := f.database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
			le, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: vPub, Kind: "vocab"})
			if err != nil {
				return err
			}
			var uk int64
			if usuallyKana {
				uk = 1
			}
			if _, err := q.CreateVocab(ctx, sqlcgen.CreateVocabParams{
				ID: le.ID, DisplayForm: displayForm, PrimaryReading: reading, IsCommon: 1, UsuallyKana: uk, FrequencySortKey: 10,
			}); err != nil {
				return err
			}
			if _, err := q.InsertVocabReading(ctx, sqlcgen.InsertVocabReadingParams{
				VocabID: le.ID, Reading: reading, IsPrimary: 1, IsCommon: 1, IsSearchOnly: 0, NoKanji: 0, PriorityTags: "[]", InfoTags: "[]", SortOrder: 0,
			}); err != nil {
				return err
			}
			s, err := q.InsertVocabSense(ctx, sqlcgen.InsertVocabSenseParams{VocabID: le.ID, SortOrder: 0})
			if err != nil {
				return err
			}
			if err := q.InsertVocabSenseTag(ctx, sqlcgen.InsertVocabSenseTagParams{SenseID: s.ID, TagKind: "pos", Code: "v1"}); err != nil {
				return err
			}
			if err := q.InsertVocabSenseGloss(ctx, sqlcgen.InsertVocabSenseGlossParams{
				SenseID: s.ID, Locale: "en", Gloss: glossEN, GlossNorm: glossEN, IsExpl: 0, SortOrder: 0,
			}); err != nil {
				return err
			}
			if linkKanji != 0 {
				return q.InsertVocabKanji(ctx, sqlcgen.InsertVocabKanjiParams{
					VocabID: le.ID, KanjiID: linkKanji, InPrimaryForm: 1, SortOrder: 0,
				})
			}
			return nil
		}); err != nil {
			t.Fatalf("seedVocab(%s): %v", displayForm, err)
		}
		return vPub
	}

	taberuPub := seedVocab("食べる", "たべる", false, "to eat", kanID)
	ukPub := seedVocab("おいしい", "おいしい", true, "delicious", kanID)

	// 1. direct expansion on non-uk vocab adds primary kanji + vocab.
	directDeck, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Vocab Direct"})
	if err != nil {
		t.Fatalf("Create directDeck: %v", err)
	}
	directMode := collections.IncludeComponentsDirect
	resDirect, err := f.svc.AddItems(ctx, f.owner.principal, directDeck.ID, collections.AddItemsInput{
		IncludeComponents: &directMode,
		Entries:           []collections.AddItemEntryInput{{EntryID: taberuPub}},
	})
	if err != nil {
		t.Fatalf("AddItems direct vocab: %v", err)
	}
	if len(resDirect.Added) != 2 || resDirect.Added[0].EntryID != kanPub || !resDirect.Added[0].AddedAsComponent || resDirect.Added[1].EntryID != taberuPub || resDirect.Added[1].DisplayForm != "食べる" {
		t.Fatalf("direct vocab expansion = %+v, want [kanji(auto), taberu]", resDirect.Added)
	}

	// 2. usually_kana vocab skips auto-expanding constituent kanji even on recursive.
	recDeck, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Vocab UK"})
	if err != nil {
		t.Fatalf("Create recDeck: %v", err)
	}
	recMode := collections.IncludeComponentsRecursive
	resUK, err := f.svc.AddItems(ctx, f.owner.principal, recDeck.ID, collections.AddItemsInput{
		IncludeComponents: &recMode,
		Entries:           []collections.AddItemEntryInput{{EntryID: ukPub}},
	})
	if err != nil {
		t.Fatalf("AddItems uk vocab: %v", err)
	}
	if len(resUK.Added) != 1 || resUK.Added[0].EntryID != ukPub {
		t.Fatalf("usually_kana vocab should skip auto kanji, got %+v", resUK.Added)
	}

	// 3. Put deck overlay on vocab and resolve effective item + VocabSenses.
	if _, err := f.svc.PutItemOverlay(ctx, f.owner.principal, directDeck.ID, taberuPub, entryoverlay.DeckOverlay{
		Translations: map[string]entryoverlay.DeckLocaleOverlay{
			"en": {Synonyms: []string{"to consume"}, MeaningMnemonic: testDoc(t, "Custom eat story")},
		},
	}); err != nil {
		t.Fatalf("PutItemOverlay vocab: %v", err)
	}
	eff, err := f.svc.GetItemEffective(ctx, f.owner.principal, directDeck.ID, taberuPub, "en")
	if err != nil {
		t.Fatalf("GetItemEffective vocab: %v", err)
	}
	if eff.Entry.Kind != collections.EntryKindVocab || eff.Entry.StrokeCount != nil || eff.Entry.Vocab == nil || len(eff.VocabSenses) != 1 || eff.VocabSenses[0].Glosses[0] != "to eat" {
		t.Fatalf("unexpected effective vocab item: %+v", eff)
	}
}

func TestKangxiFallbackOnlyWhenNoVisualComponents(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := setupFixture(t)

	radSanzuiID, radSanzuiPub := seedRadical(t, f.database, "water-left", "氵", "Three-Dot Water")
	radMotherID, radMotherPub := seedRadical(t, f.database, "mother", "母", "Mother")
	radDoNotID, radDoNotPub := seedRadical(t, f.database, "do-not", "毋", "Do Not")
	radCliffID, radCliffPub := seedRadical(t, f.database, "cliff", "厂", "Cliff")

	// (a) Kanji with visual kanji_components AND a distinct kangxi_radical_id:
	// visual components win; Kangxi classifier must NOT be redundantly added.
	kanjiSeaID, kanjiSeaPub := seedKanji(t, f.database, "海", "sea", &radDoNotID)
	linkKanjiComponent(t, f.database, kanjiSeaID, radSanzuiID, 0)
	linkKanjiComponent(t, f.database, kanjiSeaID, radMotherID, 1)

	// (b) Kanji with zero kanji_components AND a kangxi_radical_id:
	// Kangxi classifier IS auto-added as fallback.
	_, kanjiFallbackPub := seedKanji(t, f.database, "厄", "misfortune", &radCliffID)

	// (c) Recursive parent with visual kanji child: parent suppresses its own Kangxi classifier,
	// while child (which has zero visual components) falls back to its Kangxi classifier.
	kanjiChildID, kanjiChildPub := seedKanji(t, f.database, "毎", "every", &radDoNotID)
	kanjiParentID, kanjiParentPub := seedKanji(t, f.database, "梅", "plum", &radCliffID)
	linkKanjiComponent(t, f.database, kanjiParentID, kanjiChildID, 0)

	direct := collections.IncludeComponentsDirect
	recursive := collections.IncludeComponentsRecursive

	deckDirect, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Kangxi Direct"})
	if err != nil {
		t.Fatalf("Create deckDirect: %v", err)
	}
	resDirect, err := f.svc.AddItems(ctx, f.owner.principal, deckDirect.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{
			{EntryID: kanjiSeaPub},
			{EntryID: kanjiFallbackPub},
		},
		IncludeComponents: &direct,
	})
	if err != nil {
		t.Fatalf("AddItems direct: %v", err)
	}
	wantDirect := []struct {
		id   string
		comp bool
	}{
		{radSanzuiPub, true},
		{radMotherPub, true},
		{kanjiSeaPub, false},
		{radCliffPub, true},
		{kanjiFallbackPub, false},
	}
	if len(resDirect.Added) != len(wantDirect) {
		t.Fatalf("direct added len = %d, want %d; got %+v", len(resDirect.Added), len(wantDirect), resDirect.Added)
	}
	for i, w := range wantDirect {
		if resDirect.Added[i].EntryID != w.id || resDirect.Added[i].AddedAsComponent != w.comp {
			t.Fatalf("direct[%d] = %+v, want (%s, comp=%v)", i, resDirect.Added[i], w.id, w.comp)
		}
	}

	deckRec, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Kangxi Recursive"})
	if err != nil {
		t.Fatalf("Create deckRec: %v", err)
	}
	resRec, err := f.svc.AddItems(ctx, f.owner.principal, deckRec.ID, collections.AddItemsInput{
		Entries:           []collections.AddItemEntryInput{{EntryID: kanjiParentPub}},
		IncludeComponents: &recursive,
	})
	if err != nil {
		t.Fatalf("AddItems recursive: %v", err)
	}
	wantRec := []struct {
		id   string
		comp bool
	}{
		{radDoNotPub, true},
		{kanjiChildPub, true},
		{kanjiParentPub, false},
	}
	if len(resRec.Added) != len(wantRec) {
		t.Fatalf("recursive added len = %d, want %d; got %+v", len(resRec.Added), len(wantRec), resRec.Added)
	}
	for i, w := range wantRec {
		if resRec.Added[i].EntryID != w.id || resRec.Added[i].AddedAsComponent != w.comp {
			t.Fatalf("recursive[%d] = %+v, want (%s, comp=%v)", i, resRec.Added[i], w.id, w.comp)
		}
	}
}

func TestPreviewComponentsAndExcludeComponentIDs(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := setupFixture(t)

	radWaterID, radWaterPub := seedRadical(t, f.database, "water-drops", "氵", "Water Drops")
	radMotherID, radMotherPub := seedRadical(t, f.database, "mother-rad", "毋", "Mother")
	kEveryID, kEveryPub := seedKanji(t, f.database, "毎", "every", &radMotherID)
	linkKanjiComponent(t, f.database, kEveryID, radMotherID, 0)
	kSeaID, kSeaPub := seedKanji(t, f.database, "海", "sea", nil)
	linkKanjiComponent(t, f.database, kSeaID, radWaterID, 0)
	linkKanjiComponent(t, f.database, kSeaID, kEveryID, 1)

	root, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Course Root"})
	if err != nil {
		t.Fatalf("Create root: %v", err)
	}
	l1, err := f.svc.CreateChild(ctx, f.owner.principal, root.ID, collections.CreateChildInput{Title: "Lesson 1"})
	if err != nil {
		t.Fatalf("CreateChild L1: %v", err)
	}
	l2, err := f.svc.CreateChild(ctx, f.owner.principal, root.ID, collections.CreateChildInput{Title: "Lesson 2"})
	if err != nil {
		t.Fatalf("CreateChild L2: %v", err)
	}

	// Put 毎 in L1 (earlier tree coverage) and 氵 in L2 (already present in target deck).
	none := collections.IncludeComponentsNone
	if _, err := f.svc.AddItems(ctx, f.owner.principal, l1.ID, collections.AddItemsInput{
		Entries:           []collections.AddItemEntryInput{{EntryID: kEveryPub}},
		IncludeComponents: &none,
	}); err != nil {
		t.Fatalf("seed L1: %v", err)
	}
	if _, err := f.svc.AddItems(ctx, f.owner.principal, l2.ID, collections.AddItemsInput{
		Entries:           []collections.AddItemEntryInput{{EntryID: radWaterPub}},
		IncludeComponents: &none,
	}); err != nil {
		t.Fatalf("seed L2: %v", err)
	}

	rec := collections.IncludeComponentsRecursive
	skipTrue := true
	skipFalse := false

	// 1. Preview on L2 with skipEarlierItems=true:
	// 氵 is already present (count=1), 毎 is covered by L1, 毋 would be newly added under 海.
	prev1, err := f.svc.PreviewComponents(ctx, f.owner.principal, l2.ID, collections.PreviewComponentsInput{
		Locale:            "en",
		Entries:           []collections.PreviewComponentsEntryInput{{EntryID: kSeaPub}},
		IncludeComponents: &rec,
		SkipEarlierItems:  &skipTrue,
	})
	if err != nil {
		t.Fatalf("PreviewComponents(skip=true): %v", err)
	}
	if prev1.SkippedAlreadyPresentCount != 1 {
		t.Fatalf("SkippedAlreadyPresentCount = %d, want 1", prev1.SkippedAlreadyPresentCount)
	}
	if len(prev1.SkippedCoveredByEarlierItems) != 1 || prev1.SkippedCoveredByEarlierItems[0].EntryID != kEveryPub || prev1.SkippedCoveredByEarlierItems[0].CoveredByCollection.ID != l1.ID {
		t.Fatalf("SkippedCoveredByEarlierItems = %+v, want [毎 in L1]", prev1.SkippedCoveredByEarlierItems)
	}
	if len(prev1.Components) != 1 || prev1.Components[0].EntryID != radMotherPub {
		t.Fatalf("Components = %+v, want [毋]", prev1.Components)
	}
	if prev1.Components[0].ParentEntryID == nil || *prev1.Components[0].ParentEntryID != kSeaPub {
		t.Fatalf("Components[0].ParentEntryID = %v, want %s", prev1.Components[0].ParentEntryID, kSeaPub)
	}

	// Verify PreviewComponents mutated zero DB rows.
	afterPreview, err := f.svc.ListItems(ctx, f.owner.principal, l2.ID, collections.ListItemsFilter{Limit: 50})
	if err != nil {
		t.Fatalf("ListItems after preview: %v", err)
	}
	if len(afterPreview.Items) != 1 || afterPreview.Items[0].Entry.ID != radWaterPub {
		t.Fatalf("PreviewComponents mutated deck: %+v", afterPreview.Items)
	}

	// 2. Preview with skipEarlierItems=false returns both 毋 and 毎 under 海.
	prev2, err := f.svc.PreviewComponents(ctx, f.owner.principal, l2.ID, collections.PreviewComponentsInput{
		Locale:            "en",
		Entries:           []collections.PreviewComponentsEntryInput{{EntryID: kSeaPub}},
		IncludeComponents: &rec,
		SkipEarlierItems:  &skipFalse,
	})
	if err != nil {
		t.Fatalf("PreviewComponents(skip=false): %v", err)
	}
	if len(prev2.Components) != 2 || prev2.Components[0].EntryID != radMotherPub || prev2.Components[1].EntryID != kEveryPub {
		t.Fatalf("prev2.Components = %+v, want [毋, 毎]", prev2.Components)
	}
	if len(prev2.SkippedCoveredByEarlierItems) != 0 {
		t.Fatalf("prev2 covered = %+v, want empty", prev2.SkippedCoveredByEarlierItems)
	}

	// 3. AddItems with excludeComponentIds excludes 毋 (auto-expanded) but NEVER excludes explicit 海!
	addRes, err := f.svc.AddItems(ctx, f.owner.principal, l2.ID, collections.AddItemsInput{
		Locale:              "en",
		Entries:             []collections.AddItemEntryInput{{EntryID: kSeaPub}},
		IncludeComponents:   &rec,
		SkipEarlierItems:    &skipFalse,
		ExcludeComponentIDs: []string{radMotherPub, kSeaPub},
	})
	if err != nil {
		t.Fatalf("AddItems with excludeComponentIds: %v", err)
	}
	// Expected added: 毎 (auto-nested component under 海) and 海 (explicit top-level); 毋 excluded, 氵 already present.
	if len(addRes.Added) != 2 || addRes.Added[0].EntryID != kEveryPub || addRes.Added[1].EntryID != kSeaPub {
		t.Fatalf("addRes.Added = %+v, want [毎, 海]", addRes.Added)
	}
	if addRes.Added[0].ParentEntryID == nil || *addRes.Added[0].ParentEntryID != kSeaPub ||
		addRes.Added[0].ParentRole == nil || *addRes.Added[0].ParentRole != collections.ParentRoleComponent {
		t.Fatalf("毎 expected parent=%s role=component, got %+v", kSeaPub, addRes.Added[0])
	}
	if addRes.Added[1].ParentEntryID != nil || addRes.Added[1].ParentRole != nil {
		t.Fatalf("海 expected top-level, got %+v", addRes.Added[1])
	}

	// 4. Invalid excludeComponentIds rejected with 422 validation error.
	_, err = f.svc.AddItems(ctx, f.owner.principal, l2.ID, collections.AddItemsInput{
		Entries:             []collections.AddItemEntryInput{{EntryID: kSeaPub}},
		ExcludeComponentIDs: []string{"bad id!"},
	})
	assertValidationCode(t, err, "collection.item.invalid_entry_id")
}

func TestComponentAutoNestingAndManualParentRoleLifecycle(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := setupFixture(t)

	radWaterID, radWaterPub := seedRadical(t, f.database, "water-sanzui", "氵", "Water")
	radMotherID, radMotherPub := seedRadical(t, f.database, "mother-comp", "母", "Mother")
	_, radTreePub := seedRadical(t, f.database, "tree-comp", "木", "Tree")
	radKangxiID, radKangxiPub := seedRadical(t, f.database, "kangxi-only", "⺡", "Water Kangxi")

	kEveryID, kEveryPub := seedKanji(t, f.database, "毎", "every", nil)
	linkKanjiComponent(t, f.database, kEveryID, radMotherID, 0)

	kSeaID, kSeaPub := seedKanji(t, f.database, "海", "sea", &radKangxiID)
	linkKanjiComponent(t, f.database, kSeaID, radWaterID, 0)
	linkKanjiComponent(t, f.database, kSeaID, kEveryID, 1)

	// Second kanji sharing 氵 with 海.
	kPondID, kPondPub := seedKanji(t, f.database, "池", "pond", nil)
	linkKanjiComponent(t, f.database, kPondID, radWaterID, 0)

	// Unrelated kanji for mismatch checks.
	_, kSunPub := seedKanji(t, f.database, "日", "sun", nil)

	// Vocab containing 海.
	_, vSeaPub := seedVocabRich(t, f.database, vocabSeed{
		displayForm:    "海外",
		primaryReading: "かいがい",
		glossEn:        "overseas",
		isCommon:       true,
		primaryKanji:   []int64{kSeaID},
	})

	deck, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Nesting Deck"})
	if err != nil {
		t.Fatalf("Create deck: %v", err)
	}

	// 1. Auto-nesting: submitting [海, 池] recursively nests 氵, 母, 毎 ALL directly under 海 (depth-1, first introducing kanji only!).
	rec := collections.IncludeComponentsRecursive
	addRes, err := f.svc.AddItems(ctx, f.owner.principal, deck.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{
			{EntryID: kSeaPub},
			{EntryID: kPondPub},
			{EntryID: vSeaPub, ParentEntryID: &kSeaPub},
		},
		IncludeComponents: &rec,
	})
	if err != nil {
		t.Fatalf("AddItems auto-nest: %v", err)
	}
	byID := make(map[string]collections.AddedCollectionItem, len(addRes.Added))
	for _, a := range addRes.Added {
		byID[a.EntryID] = a
	}
	for _, compPub := range []string{radWaterPub, radMotherPub, kEveryPub} {
		a, ok := byID[compPub]
		if !ok {
			t.Fatalf("missing auto-added component %s", compPub)
		}
		if a.ParentEntryID == nil || *a.ParentEntryID != kSeaPub || a.ParentRole == nil || *a.ParentRole != collections.ParentRoleComponent {
			t.Fatalf("component %s expected nested under 海 with role=component, got %+v", compPub, a)
		}
	}
	if a := byID[vSeaPub]; a.ParentEntryID == nil || *a.ParentEntryID != kSeaPub || a.ParentRole == nil || *a.ParentRole != collections.ParentRoleVocab {
		t.Fatalf("vocab 海外 expected nested under 海 with role=vocab, got %+v", a)
	}
	if a := byID[kSeaPub]; a.ParentEntryID != nil || a.ParentRole != nil {
		t.Fatalf("海 expected top-level, got %+v", a)
	}
	if a := byID[kPondPub]; a.ParentEntryID != nil || a.ParentRole != nil {
		t.Fatalf("池 expected top-level, got %+v", a)
	}

	// Verify ListItems keeps contiguous order beneath 海: [海, 氵, 母, 毎, 海外, 池]
	listPage, err := f.svc.ListItems(ctx, f.owner.principal, deck.ID, collections.ListItemsFilter{Limit: 50})
	if err != nil {
		t.Fatalf("ListItems: %v", err)
	}
	gotIDs := make([]string, 0, len(listPage.Items))
	for _, it := range listPage.Items {
		gotIDs = append(gotIDs, it.Entry.ID)
	}
	wantIDs := []string{kSeaPub, radWaterPub, radMotherPub, kEveryPub, vSeaPub, kPondPub}
	if strings.Join(gotIDs, ",") != strings.Join(wantIDs, ",") {
		t.Fatalf("ListItems order = %v, want %v", gotIDs, wantIDs)
	}

	// 2. Depth-1 cycle & nesting rejections:
	// (a) Cannot attach under an already-attached kanji (毎 is attached under 海).
	none := collections.IncludeComponentsNone
	_, err = f.svc.AddItems(ctx, f.owner.principal, deck.ID, collections.AddItemsInput{
		Entries:           []collections.AddItemEntryInput{{EntryID: radTreePub, ParentEntryID: &kEveryPub}},
		IncludeComponents: &none,
	})
	assertValidationCode(t, err, "collection.item.parent_must_be_top_level")

	// (b) Cannot attach unrelated component under 海 -> parent_component_mismatch.
	_, err = f.svc.AddItems(ctx, f.owner.principal, deck.ID, collections.AddItemsInput{
		Entries:           []collections.AddItemEntryInput{{EntryID: radTreePub, ParentEntryID: &kSeaPub}},
		IncludeComponents: &none,
	})
	assertValidationCode(t, err, "collection.item.parent_component_mismatch")

	// (c) Kangxi radical of 海 IS accepted as a manual component attachment!
	if _, err := f.svc.AddItems(ctx, f.owner.principal, deck.ID, collections.AddItemsInput{
		Entries:           []collections.AddItemEntryInput{{EntryID: radKangxiPub, ParentEntryID: &kSeaPub}},
		IncludeComponents: &none,
	}); err != nil {
		t.Fatalf("AddItems kangxi radical under 海: %v", err)
	}

	// (d) Add 日 top-level, then test PatchItem rejections:
	if _, err := f.svc.AddItems(ctx, f.owner.principal, deck.ID, collections.AddItemsInput{
		Entries:           []collections.AddItemEntryInput{{EntryID: kSunPub}, {EntryID: radTreePub}},
		IncludeComponents: &none,
	}); err != nil {
		t.Fatalf("AddItems 日, 木: %v", err)
	}
	// Cannot nest 海 (which already has children) under anything -> parent_has_children.
	_, err = f.svc.PatchItem(ctx, f.owner.principal, deck.ID, kSeaPub, collections.PatchItemInput{
		HasParentEntryID: true,
		ParentEntryID:    kSunPub,
	})
	assertValidationCode(t, err, "collection.item.parent_has_children")

	// Cannot attach 木 under 海 via PatchItem -> parent_component_mismatch.
	_, err = f.svc.PatchItem(ctx, f.owner.principal, deck.ID, radTreePub, collections.PatchItemInput{
		HasParentEntryID: true,
		ParentEntryID:    kSeaPub,
	})
	assertValidationCode(t, err, "collection.item.parent_component_mismatch")

	// Cannot attach 氵 under 毎 (not top-level) via PatchItem -> parent_must_be_top_level.
	_, err = f.svc.PatchItem(ctx, f.owner.principal, deck.ID, radWaterPub, collections.PatchItemInput{
		HasParentEntryID: true,
		ParentEntryID:    kEveryPub,
	})
	assertValidationCode(t, err, "collection.item.parent_must_be_top_level")

	// 3. Re-parent 氵 from 海 to 池 (valid component of 池), then detach 氵!
	reparented, err := f.svc.PatchItem(ctx, f.owner.principal, deck.ID, radWaterPub, collections.PatchItemInput{
		HasParentEntryID: true,
		ParentEntryID:    kPondPub,
	})
	if err != nil {
		t.Fatalf("PatchItem re-parent 氵 -> 池: %v", err)
	}
	if reparented.ParentEntryID == nil || *reparented.ParentEntryID != kPondPub ||
		reparented.ParentRole == nil || *reparented.ParentRole != collections.ParentRoleComponent {
		t.Fatalf("reparented 氵 unexpected: %+v", reparented)
	}

	detached, err := f.svc.PatchItem(ctx, f.owner.principal, deck.ID, radWaterPub, collections.PatchItemInput{
		HasParentEntryID:  true,
		ParentEntryIDNull: true,
	})
	if err != nil {
		t.Fatalf("PatchItem detach 氵: %v", err)
	}
	if detached.ParentEntryID != nil || detached.ParentRole != nil {
		t.Fatalf("detached 氵 expected nil parent & role, got %+v", detached)
	}

	// 4. Clone preserves both parentRole=component and parentRole=vocab!
	cloned, err := f.svc.Clone(ctx, f.owner.principal, deck.ID, collections.CloneInput{})
	if err != nil {
		t.Fatalf("Clone: %v", err)
	}
	clonedList, err := f.svc.ListItems(ctx, f.owner.principal, cloned.ID, collections.ListItemsFilter{Limit: 50})
	if err != nil {
		t.Fatalf("ListItems clone: %v", err)
	}
	clonedByID := make(map[string]collections.CollectionItem, len(clonedList.Items))
	for _, it := range clonedList.Items {
		clonedByID[it.Entry.ID] = it
	}
	if it := clonedByID[kEveryPub]; it.ParentEntryID == nil || *it.ParentEntryID != kSeaPub || it.ParentRole == nil || *it.ParentRole != collections.ParentRoleComponent {
		t.Fatalf("cloned 毎 lost component role: %+v", it)
	}
	if it := clonedByID[vSeaPub]; it.ParentEntryID == nil || *it.ParentEntryID != kSeaPub || it.ParentRole == nil || *it.ParentRole != collections.ParentRoleVocab {
		t.Fatalf("cloned 海外 lost vocab role: %+v", it)
	}

	// 5. RemoveItem(海) non-destructively detaches BOTH component children and vocab children (clearing parentRole too)!
	if err := f.svc.RemoveItem(ctx, f.owner.principal, deck.ID, kSeaPub); err != nil {
		t.Fatalf("RemoveItem(海): %v", err)
	}
	afterDel, err := f.svc.ListItems(ctx, f.owner.principal, deck.ID, collections.ListItemsFilter{Limit: 50})
	if err != nil {
		t.Fatalf("ListItems after delete: %v", err)
	}
	afterByID := make(map[string]collections.CollectionItem, len(afterDel.Items))
	for _, it := range afterDel.Items {
		afterByID[it.Entry.ID] = it
	}
	for _, survivor := range []string{radMotherPub, kEveryPub, radKangxiPub, vSeaPub} {
		it, ok := afterByID[survivor]
		if !ok {
			t.Fatalf("expected child %s to survive parent kanji delete", survivor)
		}
		if it.ParentEntryID != nil || it.ParentRole != nil {
			t.Fatalf("expected child %s detached with nil role, got parent=%v role=%v", survivor, it.ParentEntryID, it.ParentRole)
		}
	}

	// 6. Batch cycle [A->B, B->A] rejected with parent_must_be_top_level.
	cycA, cycAPub := seedKanji(t, f.database, "甲", "first", nil)
	cycB, cycBPub := seedKanji(t, f.database, "乙", "second", nil)
	linkKanjiComponent(t, f.database, cycA, cycB, 0)
	linkKanjiComponent(t, f.database, cycB, cycA, 0)
	_, err = f.svc.AddItems(ctx, f.owner.principal, deck.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{
			{EntryID: cycAPub, ParentEntryID: &cycBPub},
			{EntryID: cycBPub, ParentEntryID: &cycAPub},
		},
		IncludeComponents: &none,
	})
	assertValidationCode(t, err, "collection.item.parent_must_be_top_level")
}

func TestRadicalCanonicalMeaningsAndSelectedOnlyOverlay(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := setupFixture(t)

	radHandID, radHandPub := seedRadical(t, f.database, "hand-again", "又", "crouch")
	if _, err := f.database.WriteQueries().UpsertRadicalTranslation(ctx, sqlcgen.UpsertRadicalTranslationParams{
		RadicalID: radHandID,
		Locale:    "de",
		Name:      "Hand",
		Mnemonic:  "",
	}); err != nil {
		t.Fatalf("UpsertRadicalTranslation(de): %v", err)
	}
	_, radSunPub := seedRadical(t, f.database, "sun-rad", "日", "sun")

	deck, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{
		Title: "Bilingual Radicals",
		Settings: &collections.CreateSettingsInput{
			EnabledLocales: []string{"en", "de"},
		},
	})
	if err != nil {
		t.Fatalf("Create deck: %v", err)
	}
	noneMode := collections.IncludeComponentsNone
	if _, err := f.svc.AddItems(ctx, f.owner.principal, deck.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{
			{EntryID: radHandPub},
			{EntryID: radSunPub},
		},
		IncludeComponents: &noneMode,
	}); err != nil {
		t.Fatalf("AddItems: %v", err)
	}

	assertSingleMeaning := func(label string, got []collections.KanjiMeaning, wantText string) {
		t.Helper()
		if len(got) != 1 || got[0].Text != wantText || !got[0].IsPrimary || got[0].SortOrder != 0 {
			t.Fatalf("%s: Entry.Meanings = %+v, want [{Text:%q IsPrimary:true SortOrder:0}]", label, got, wantText)
		}
	}

	// ListItems returns canonical radical meanings in en, de, and de -> en fallback.
	listEn, err := f.svc.ListItems(ctx, f.owner.principal, deck.ID, collections.ListItemsFilter{Locale: "en"})
	if err != nil || len(listEn.Items) != 2 {
		t.Fatalf("ListItems(en) = (%+v, %v)", listEn, err)
	}
	assertSingleMeaning("ListItems(en) hand", listEn.Items[0].Entry.Meanings, "crouch")
	assertSingleMeaning("ListItems(en) sun", listEn.Items[1].Entry.Meanings, "sun")

	listDe, err := f.svc.ListItems(ctx, f.owner.principal, deck.ID, collections.ListItemsFilter{Locale: "de"})
	if err != nil || len(listDe.Items) != 2 {
		t.Fatalf("ListItems(de) = (%+v, %v)", listDe, err)
	}
	assertSingleMeaning("ListItems(de) hand", listDe.Items[0].Entry.Meanings, "Hand")
	assertSingleMeaning("ListItems(de) sun fallback", listDe.Items[1].Entry.Meanings, "sun")

	// GetItemEffective returns canonical radical meanings in en, de, and de -> en fallback.
	effHandEn, err := f.svc.GetItemEffective(ctx, f.owner.principal, deck.ID, radHandPub, "en")
	if err != nil {
		t.Fatalf("GetItemEffective(en) hand: %v", err)
	}
	assertSingleMeaning("GetItemEffective(en) hand", effHandEn.Entry.Meanings, "crouch")

	effSunDe, err := f.svc.GetItemEffective(ctx, f.owner.principal, deck.ID, radSunPub, "de")
	if err != nil {
		t.Fatalf("GetItemEffective(de) sun: %v", err)
	}
	assertSingleMeaning("GetItemEffective(de) sun fallback", effSunDe.Entry.Meanings, "sun")

	// selected_only with empty MeaningRules and synonym "rechte Hand" hides canonical meaning in Resolved
	// while keeping Entry.Meanings strictly canonical so the editor can toggle it.
	if _, err := f.svc.PutItemOverlay(ctx, f.owner.principal, deck.ID, radHandPub, entryoverlay.DeckOverlay{
		Translations: map[string]entryoverlay.DeckLocaleOverlay{
			"de": {
				MeaningSelectionMode: entryoverlay.SelectionSelectedOnly,
				MeaningRules:         []string{},
				Synonyms:             []string{"rechte Hand"},
			},
		},
	}); err != nil {
		t.Fatalf("PutItemOverlay hand: %v", err)
	}

	effHandDe, err := f.svc.GetItemEffective(ctx, f.owner.principal, deck.ID, radHandPub, "de")
	if err != nil {
		t.Fatalf("GetItemEffective(de) hand after overlay: %v", err)
	}
	assertSingleMeaning("GetItemEffective(de) hand after overlay", effHandDe.Entry.Meanings, "Hand")
	if len(effHandDe.Resolved.Meanings) != 1 ||
		effHandDe.Resolved.Meanings[0].Meaning != "rechte Hand" ||
		effHandDe.Resolved.Meanings[0].Source != entryoverlay.SourceCollection {
		t.Fatalf("Resolved.Meanings = %+v, want only collection synonym 'rechte Hand'", effHandDe.Resolved.Meanings)
	}

	listDeAfter, err := f.svc.ListItems(ctx, f.owner.principal, deck.ID, collections.ListItemsFilter{Locale: "de"})
	if err != nil || len(listDeAfter.Items) != 2 {
		t.Fatalf("ListItems(de) after overlay = (%+v, %v)", listDeAfter, err)
	}
	assertSingleMeaning("ListItems(de) hand after overlay", listDeAfter.Items[0].Entry.Meanings, "Hand")
}

func TestCollectionItemOverlayEffectiveMeanings(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := setupFixture(t)

	// 1. Kanji 自: EN-only canonical meaning + DE synonym on missing-DE entry.
	_, kSelfPub := seedKanji(t, f.database, "自", "oneself", nil)

	// 2. Kanji 刀: DE primary "Messer" + secondary "Klinge"; overlay hides both and adds "Schwert".
	kKnifeID, kKnifePub := seedKanji(t, f.database, "刀", "sword", nil)
	if _, err := f.database.WriteQueries().InsertKanjiMeaning(ctx, sqlcgen.InsertKanjiMeaningParams{
		KanjiID: kKnifeID, Locale: "de", Meaning: "Messer", IsPrimary: 1, SortOrder: 0,
	}); err != nil {
		t.Fatalf("InsertKanjiMeaning(de Messer): %v", err)
	}
	if _, err := f.database.WriteQueries().InsertKanjiMeaning(ctx, sqlcgen.InsertKanjiMeaningParams{
		KanjiID: kKnifeID, Locale: "de", Meaning: "Klinge", IsPrimary: 0, SortOrder: 1,
	}); err != nil {
		t.Fatalf("InsertKanjiMeaning(de Klinge): %v", err)
	}

	// 3. Radical 又: DE "Nochmals", EN "again"; overlay hides canonical and adds "rechte Hand".
	radAgainID, radAgainPub := seedRadical(t, f.database, "again-rad", "又", "again")
	if _, err := f.database.WriteQueries().UpsertRadicalTranslation(ctx, sqlcgen.UpsertRadicalTranslationParams{
		RadicalID: radAgainID,
		Locale:    "de",
		Name:      "Nochmals",
		Mnemonic:  "",
	}); err != nil {
		t.Fatalf("UpsertRadicalTranslation(de Nochmals): %v", err)
	}

	// 4. Vocab with primary sense glosses ["to eat", "to consume"] and secondary sense gloss ["to live on"].
	seedMultiSenseVocab := func(displayForm, reading string) string {
		t.Helper()
		vPub, err := publicid.New()
		if err != nil {
			t.Fatalf("publicid.New: %v", err)
		}
		if err := f.database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
			le, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: vPub, Kind: "vocab"})
			if err != nil {
				return err
			}
			if _, err := q.CreateVocab(ctx, sqlcgen.CreateVocabParams{
				ID: le.ID, DisplayForm: displayForm, PrimaryReading: reading, IsCommon: 1, UsuallyKana: 0, FrequencySortKey: 10,
			}); err != nil {
				return err
			}
			if _, err := q.InsertVocabReading(ctx, sqlcgen.InsertVocabReadingParams{
				VocabID: le.ID, Reading: reading, IsPrimary: 1, IsCommon: 1, IsSearchOnly: 0, NoKanji: 0, PriorityTags: "[]", InfoTags: "[]", SortOrder: 0,
			}); err != nil {
				return err
			}
			s0, err := q.InsertVocabSense(ctx, sqlcgen.InsertVocabSenseParams{VocabID: le.ID, SortOrder: 0})
			if err != nil {
				return err
			}
			if err := q.InsertVocabSenseGloss(ctx, sqlcgen.InsertVocabSenseGlossParams{
				SenseID: s0.ID, Locale: "en", Gloss: "to eat", GlossNorm: "to eat", IsExpl: 0, SortOrder: 0,
			}); err != nil {
				return err
			}
			if err := q.InsertVocabSenseGloss(ctx, sqlcgen.InsertVocabSenseGlossParams{
				SenseID: s0.ID, Locale: "en", Gloss: "to consume", GlossNorm: "to consume", IsExpl: 0, SortOrder: 1,
			}); err != nil {
				return err
			}
			s1, err := q.InsertVocabSense(ctx, sqlcgen.InsertVocabSenseParams{VocabID: le.ID, SortOrder: 1})
			if err != nil {
				return err
			}
			return q.InsertVocabSenseGloss(ctx, sqlcgen.InsertVocabSenseGlossParams{
				SenseID: s1.ID, Locale: "en", Gloss: "to live on", GlossNorm: "to live on", IsExpl: 0, SortOrder: 0,
			})
		}); err != nil {
			t.Fatalf("seedMultiSenseVocab(%s): %v", displayForm, err)
		}
		return vPub
	}

	vPlainPub := seedMultiSenseVocab("食べる", "たべる")
	vOverlayPub := seedMultiSenseVocab("頂く", "いただく")

	primaryEN := "en"
	deck, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{
		Title: "Effective Meanings Deck",
		Settings: &collections.CreateSettingsInput{
			EnabledLocales: []string{"en", "de"},
			PrimaryLocale:  &primaryEN,
		},
	})
	if err != nil {
		t.Fatalf("Create deck: %v", err)
	}
	targetDeck, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{
		Title: "Effective Meanings Target",
		Settings: &collections.CreateSettingsInput{
			EnabledLocales: []string{"en", "de"},
			PrimaryLocale:  &primaryEN,
		},
	})
	if err != nil {
		t.Fatalf("Create target deck: %v", err)
	}
	none := collections.IncludeComponentsNone
	if _, err := f.svc.AddItems(ctx, f.owner.principal, deck.ID, collections.AddItemsInput{
		IncludeComponents: &none,
		Entries: []collections.AddItemEntryInput{
			{EntryID: kSelfPub},
			{EntryID: kKnifePub},
			{EntryID: radAgainPub},
			{EntryID: vPlainPub},
			{EntryID: vOverlayPub},
		},
	}); err != nil {
		t.Fatalf("AddItems: %v", err)
	}

	// Overlays:
	if _, err := f.svc.PutItemOverlay(ctx, f.owner.principal, deck.ID, kSelfPub, entryoverlay.DeckOverlay{
		Translations: map[string]entryoverlay.DeckLocaleOverlay{
			"de": {Synonyms: []string{"selbst"}},
		},
	}); err != nil {
		t.Fatalf("PutItemOverlay kSelf: %v", err)
	}
	if _, err := f.svc.PutItemOverlay(ctx, f.owner.principal, deck.ID, kKnifePub, entryoverlay.DeckOverlay{
		Translations: map[string]entryoverlay.DeckLocaleOverlay{
			"de": {
				MeaningSelectionMode: entryoverlay.SelectionSelectedOnly,
				MeaningRules:         []string{},
				Synonyms:             []string{"Schwert"},
			},
		},
	}); err != nil {
		t.Fatalf("PutItemOverlay kKnife: %v", err)
	}
	if _, err := f.svc.PutItemOverlay(ctx, f.owner.principal, deck.ID, radAgainPub, entryoverlay.DeckOverlay{
		Translations: map[string]entryoverlay.DeckLocaleOverlay{
			"de": {
				MeaningSelectionMode: entryoverlay.SelectionSelectedOnly,
				MeaningRules:         []string{},
				Synonyms:             []string{"rechte Hand"},
			},
		},
	}); err != nil {
		t.Fatalf("PutItemOverlay radAgain: %v", err)
	}
	if _, err := f.svc.PutItemOverlay(ctx, f.owner.principal, deck.ID, vOverlayPub, entryoverlay.DeckOverlay{
		Translations: map[string]entryoverlay.DeckLocaleOverlay{
			"en": {
				MeaningSelectionMode: entryoverlay.SelectionSelectedOnly,
				MeaningRules:         []string{"to live on"},
				Synonyms:             []string{},
			},
		},
	}); err != nil {
		t.Fatalf("PutItemOverlay vOverlay: %v", err)
	}

	assertEqualSlice := func(label string, got, want []string) {
		t.Helper()
		if len(got) != len(want) {
			t.Fatalf("%s = %v, want %v", label, got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("%s = %v, want %v", label, got, want)
			}
		}
	}

	listDe, err := f.svc.ListItems(ctx, f.owner.principal, deck.ID, collections.ListItemsFilter{Locale: "de"})
	if err != nil || len(listDe.Items) != 5 {
		t.Fatalf("ListItems(de) = (%d, %v), want 5", len(listDe.Items), err)
	}
	byIDDe := make(map[string]collections.CollectionItem, len(listDe.Items))
	for _, it := range listDe.Items {
		byIDDe[it.Entry.ID] = it
	}

	// 自: DE synonym on missing-DE kanji.
	selfItem := byIDDe[kSelfPub]
	if selfItem.Entry.DisplayName != "oneself" || len(selfItem.Entry.Meanings) != 1 || selfItem.Entry.Meanings[0].Text != "oneself" {
		t.Fatalf("kSelf Entry must remain canonical, got DisplayName=%q Meanings=%+v", selfItem.Entry.DisplayName, selfItem.Entry.Meanings)
	}
	if selfItem.OverlaySummary.EffectiveDisplayName != "selbst" {
		t.Fatalf("kSelf EffectiveDisplayName = %q, want selbst", selfItem.OverlaySummary.EffectiveDisplayName)
	}
	assertEqualSlice("kSelf EffectiveMeanings", selfItem.OverlaySummary.EffectiveMeanings, []string{"selbst"})

	// 刀: selected_only hiding canonical "Messer"/"Klinge", adding "Schwert".
	knifeItem := byIDDe[kKnifePub]
	if knifeItem.Entry.DisplayName != "Messer" || len(knifeItem.Entry.Meanings) != 2 {
		t.Fatalf("kKnife Entry must remain canonical, got DisplayName=%q Meanings=%+v", knifeItem.Entry.DisplayName, knifeItem.Entry.Meanings)
	}
	if knifeItem.OverlaySummary.EffectiveDisplayName != "Schwert" {
		t.Fatalf("kKnife EffectiveDisplayName = %q, want Schwert", knifeItem.OverlaySummary.EffectiveDisplayName)
	}
	assertEqualSlice("kKnife EffectiveMeanings", knifeItem.OverlaySummary.EffectiveMeanings, []string{"Schwert"})

	// 又: radical selected_only hiding "Nochmals", adding "rechte Hand".
	radItem := byIDDe[radAgainPub]
	if radItem.Entry.DisplayName != "Nochmals" || len(radItem.Entry.Meanings) != 1 || radItem.Entry.Meanings[0].Text != "Nochmals" {
		t.Fatalf("radAgain Entry must remain canonical, got DisplayName=%q Meanings=%+v", radItem.Entry.DisplayName, radItem.Entry.Meanings)
	}
	if radItem.OverlaySummary.EffectiveDisplayName != "rechte Hand" {
		t.Fatalf("radAgain EffectiveDisplayName = %q, want rechte Hand", radItem.OverlaySummary.EffectiveDisplayName)
	}
	assertEqualSlice("radAgain EffectiveMeanings", radItem.OverlaySummary.EffectiveMeanings, []string{"rechte Hand"})

	// Vocab checks (EN locale).
	listEn, err := f.svc.ListItems(ctx, f.owner.principal, deck.ID, collections.ListItemsFilter{Locale: "en"})
	if err != nil || len(listEn.Items) != 5 {
		t.Fatalf("ListItems(en) = (%d, %v), want 5", len(listEn.Items), err)
	}
	byIDEn := make(map[string]collections.CollectionItem, len(listEn.Items))
	for _, it := range listEn.Items {
		byIDEn[it.Entry.ID] = it
	}

	vPlain := byIDEn[vPlainPub]
	if vPlain.OverlaySummary.EffectiveDisplayName != "to eat" {
		t.Fatalf("vPlain EffectiveDisplayName = %q, want 'to eat'", vPlain.OverlaySummary.EffectiveDisplayName)
	}
	assertEqualSlice("vPlain EffectiveMeanings", vPlain.OverlaySummary.EffectiveMeanings, []string{"to eat", "to consume"})

	vOverlay := byIDEn[vOverlayPub]
	if vOverlay.Entry.DisplayName != "to eat" {
		t.Fatalf("vOverlay Entry.DisplayName must remain canonical 'to eat', got %q", vOverlay.Entry.DisplayName)
	}
	assertEqualSlice("vOverlay Entry.Vocab.PrimaryGlosses", vOverlay.Entry.Vocab.PrimaryGlosses, []string{"to eat", "to consume"})
	if vOverlay.OverlaySummary.EffectiveDisplayName != "to live on" {
		t.Fatalf("vOverlay EffectiveDisplayName = %q, want 'to live on'", vOverlay.OverlaySummary.EffectiveDisplayName)
	}
	assertEqualSlice("vOverlay EffectiveMeanings", vOverlay.OverlaySummary.EffectiveMeanings, []string{"to live on"})

	// Add custom synonym to vPlain and verify it surfaces alongside primary glosses.
	if _, err := f.svc.PutItemOverlay(ctx, f.owner.principal, deck.ID, vPlainPub, entryoverlay.DeckOverlay{
		Translations: map[string]entryoverlay.DeckLocaleOverlay{
			"en": {Synonyms: []string{"to munch"}},
		},
	}); err != nil {
		t.Fatalf("PutItemOverlay vPlain synonym: %v", err)
	}
	patchedPlain, err := f.svc.PatchItem(ctx, f.owner.principal, deck.ID, vPlainPub, collections.PatchItemInput{
		HasNote: true, Note: testDoc(t, "syn check"), Locale: "en",
	})
	if err != nil {
		t.Fatalf("PatchItem vPlain: %v", err)
	}
	if patchedPlain.OverlaySummary.EffectiveDisplayName != "to eat" {
		t.Fatalf("PatchItem vPlain EffectiveDisplayName = %q, want 'to eat'", patchedPlain.OverlaySummary.EffectiveDisplayName)
	}
	assertEqualSlice("PatchItem vPlain EffectiveMeanings", patchedPlain.OverlaySummary.EffectiveMeanings, []string{"to eat", "to consume", "to munch"})

	// PatchItem (loadCollectionItemByEntry) matches ListItems for DE kanji and radical overlays.
	patchedSelf, err := f.svc.PatchItem(ctx, f.owner.principal, deck.ID, kSelfPub, collections.PatchItemInput{
		HasNote: true, Note: testDoc(t, "self note"), Locale: "de",
	})
	if err != nil {
		t.Fatalf("PatchItem kSelf: %v", err)
	}
	if patchedSelf.OverlaySummary.EffectiveDisplayName != "selbst" {
		t.Fatalf("PatchItem kSelf EffectiveDisplayName = %q, want selbst", patchedSelf.OverlaySummary.EffectiveDisplayName)
	}
	assertEqualSlice("PatchItem kSelf EffectiveMeanings", patchedSelf.OverlaySummary.EffectiveMeanings, []string{"selbst"})

	// MoveItem (loadCollectionItemByEntry) preserves target deck locale resolution and populates effective meanings.
	movedKnife, err := f.svc.MoveItem(ctx, f.owner.principal, deck.ID, kKnifePub, targetDeck.ID, "de")
	if err != nil {
		t.Fatalf("MoveItem kKnife: %v", err)
	}
	if movedKnife.OverlaySummary.EffectiveDisplayName != "Schwert" {
		t.Fatalf("MoveItem kKnife EffectiveDisplayName = %q, want Schwert", movedKnife.OverlaySummary.EffectiveDisplayName)
	}
	assertEqualSlice("MoveItem kKnife EffectiveMeanings", movedKnife.OverlaySummary.EffectiveMeanings, []string{"Schwert"})
}

func TestVocabCanonicalMeaningsAndSelectedOnlyOverlay(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := setupFixture(t)

	seedTestVocab := func(displayForm, reading string, withGerman bool) string {
		t.Helper()
		vPub, err := publicid.New()
		if err != nil {
			t.Fatalf("publicid.New: %v", err)
		}
		if err := f.database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
			le, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: vPub, Kind: "vocab"})
			if err != nil {
				return err
			}
			if _, err := q.CreateVocab(ctx, sqlcgen.CreateVocabParams{
				ID: le.ID, DisplayForm: displayForm, PrimaryReading: reading, IsCommon: 1, UsuallyKana: 0, FrequencySortKey: 10,
			}); err != nil {
				return err
			}
			if _, err := q.InsertVocabReading(ctx, sqlcgen.InsertVocabReadingParams{
				VocabID: le.ID, Reading: reading, IsPrimary: 1, IsCommon: 1, IsSearchOnly: 0, NoKanji: 0, PriorityTags: "[]", InfoTags: "[]", SortOrder: 0,
			}); err != nil {
				return err
			}
			s0, err := q.InsertVocabSense(ctx, sqlcgen.InsertVocabSenseParams{VocabID: le.ID, SortOrder: 0})
			if err != nil {
				return err
			}
			s1, err := q.InsertVocabSense(ctx, sqlcgen.InsertVocabSenseParams{VocabID: le.ID, SortOrder: 1})
			if err != nil {
				return err
			}

			if withGerman {
				for _, g := range []sqlcgen.InsertVocabSenseGlossParams{
					{SenseID: s0.ID, Locale: "en", Gloss: "to eat", GlossNorm: "to eat", IsExpl: 0, SortOrder: 0},
					{SenseID: s0.ID, Locale: "en", Gloss: "explanatory note", GlossNorm: "explanatory note", IsExpl: 1, SortOrder: 1},
					{SenseID: s0.ID, Locale: "en", Gloss: "café", GlossNorm: "café", IsExpl: 0, SortOrder: 2},
					{SenseID: s0.ID, Locale: "en", Gloss: "Cafe\u0301", GlossNorm: "cafe\u0301", IsExpl: 0, SortOrder: 3},
					{SenseID: s1.ID, Locale: "en", Gloss: "To Eat", GlossNorm: "to eat", IsExpl: 0, SortOrder: 0},
					{SenseID: s1.ID, Locale: "en", Gloss: "to live on", GlossNorm: "to live on", IsExpl: 0, SortOrder: 1},
					{SenseID: s0.ID, Locale: "de", Gloss: "essen", GlossNorm: "essen", IsExpl: 0, SortOrder: 0},
					{SenseID: s1.ID, Locale: "de", Gloss: "verzehren", GlossNorm: "verzehren", IsExpl: 0, SortOrder: 0},
				} {
					if err := q.InsertVocabSenseGloss(ctx, g); err != nil {
						return err
					}
				}
				return nil
			}

			for _, g := range []sqlcgen.InsertVocabSenseGlossParams{
				{SenseID: s0.ID, Locale: "en", Gloss: "to drink", GlossNorm: "to drink", IsExpl: 0, SortOrder: 0},
				{SenseID: s1.ID, Locale: "en", Gloss: "to swallow", GlossNorm: "to swallow", IsExpl: 0, SortOrder: 0},
			} {
				if err := q.InsertVocabSenseGloss(ctx, g); err != nil {
					return err
				}
			}
			return nil
		}); err != nil {
			t.Fatalf("seedTestVocab(%s): %v", displayForm, err)
		}
		return vPub
	}

	vBilingualPub := seedTestVocab("食べる", "たべる", true)
	vEnOnlyPub := seedTestVocab("飲む", "のむ", false)

	deck, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{
		Title: "Bilingual Vocab",
		Settings: &collections.CreateSettingsInput{
			EnabledLocales: []string{"en", "de"},
		},
	})
	if err != nil {
		t.Fatalf("Create deck: %v", err)
	}
	noneMode := collections.IncludeComponentsNone
	if _, err := f.svc.AddItems(ctx, f.owner.principal, deck.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{
			{EntryID: vBilingualPub},
			{EntryID: vEnOnlyPub},
		},
		IncludeComponents: &noneMode,
	}); err != nil {
		t.Fatalf("AddItems: %v", err)
	}

	assertMeanings := func(label string, got, want []collections.KanjiMeaning) {
		t.Helper()
		if got == nil {
			t.Fatalf("%s: Entry.Meanings is nil, want non-nil slice", label)
		}
		if len(got) != len(want) {
			t.Fatalf("%s: Entry.Meanings = %+v, want %+v", label, got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("%s: Entry.Meanings[%d] = %+v, want %+v", label, i, got[i], want[i])
			}
		}
	}
	assertStrings := func(label string, got, want []string) {
		t.Helper()
		if len(got) != len(want) {
			t.Fatalf("%s = %v, want %v", label, got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("%s = %v, want %v", label, got, want)
			}
		}
	}

	wantBilingualEn := []collections.KanjiMeaning{
		{Text: "to eat", IsPrimary: true, SortOrder: 0},
		{Text: "explanatory note", IsPrimary: false, SortOrder: 1},
		{Text: "café", IsPrimary: true, SortOrder: 2},
		{Text: "to live on", IsPrimary: false, SortOrder: 3},
	}
	wantBilingualDe := []collections.KanjiMeaning{
		{Text: "essen", IsPrimary: true, SortOrder: 0},
		{Text: "verzehren", IsPrimary: false, SortOrder: 1},
	}
	wantEnOnly := []collections.KanjiMeaning{
		{Text: "to drink", IsPrimary: true, SortOrder: 0},
		{Text: "to swallow", IsPrimary: false, SortOrder: 1},
	}

	// ListItems in en and de (including de -> en fallback).
	listEn, err := f.svc.ListItems(ctx, f.owner.principal, deck.ID, collections.ListItemsFilter{Locale: "en"})
	if err != nil || len(listEn.Items) != 2 {
		t.Fatalf("ListItems(en) = (%+v, %v)", listEn, err)
	}
	assertMeanings("ListItems(en) bilingual", listEn.Items[0].Entry.Meanings, wantBilingualEn)
	assertMeanings("ListItems(en) en-only", listEn.Items[1].Entry.Meanings, wantEnOnly)

	listDe, err := f.svc.ListItems(ctx, f.owner.principal, deck.ID, collections.ListItemsFilter{Locale: "de"})
	if err != nil || len(listDe.Items) != 2 {
		t.Fatalf("ListItems(de) = (%+v, %v)", listDe, err)
	}
	assertMeanings("ListItems(de) bilingual", listDe.Items[0].Entry.Meanings, wantBilingualDe)
	assertMeanings("ListItems(de) en-only fallback", listDe.Items[1].Entry.Meanings, wantEnOnly)

	// GetItemEffective in en, de, and de -> en fallback.
	effBilingualEn, err := f.svc.GetItemEffective(ctx, f.owner.principal, deck.ID, vBilingualPub, "en")
	if err != nil {
		t.Fatalf("GetItemEffective(en) bilingual: %v", err)
	}
	assertMeanings("GetItemEffective(en) bilingual", effBilingualEn.Entry.Meanings, wantBilingualEn)

	effBilingualDe, err := f.svc.GetItemEffective(ctx, f.owner.principal, deck.ID, vBilingualPub, "de")
	if err != nil {
		t.Fatalf("GetItemEffective(de) bilingual: %v", err)
	}
	assertMeanings("GetItemEffective(de) bilingual", effBilingualDe.Entry.Meanings, wantBilingualDe)

	effFallbackDe, err := f.svc.GetItemEffective(ctx, f.owner.principal, deck.ID, vEnOnlyPub, "de")
	if err != nil {
		t.Fatalf("GetItemEffective(de) fallback: %v", err)
	}
	assertMeanings("GetItemEffective(de) en-only fallback", effFallbackDe.Entry.Meanings, wantEnOnly)

	// PatchItem populates Entry.Meanings across en, de, and de -> en fallback.
	patchBilingualEn, err := f.svc.PatchItem(ctx, f.owner.principal, deck.ID, vBilingualPub, collections.PatchItemInput{
		HasNote: true, Note: testDoc(t, "en note"), Locale: "en",
	})
	if err != nil {
		t.Fatalf("PatchItem(en) bilingual: %v", err)
	}
	assertMeanings("PatchItem(en) bilingual", patchBilingualEn.Entry.Meanings, wantBilingualEn)

	patchFallbackDe, err := f.svc.PatchItem(ctx, f.owner.principal, deck.ID, vEnOnlyPub, collections.PatchItemInput{
		HasNote: true, Note: testDoc(t, "de fallback note"), Locale: "de",
	})
	if err != nil {
		t.Fatalf("PatchItem(de) fallback: %v", err)
	}
	assertMeanings("PatchItem(de) en-only fallback", patchFallbackDe.Entry.Meanings, wantEnOnly)

	// Save selected_only overlays:
	// - en: filter to secondary gloss "to live on"
	// - de: replace all canonical glosses with custom synonym "speisen"
	if _, err := f.svc.PutItemOverlay(ctx, f.owner.principal, deck.ID, vBilingualPub, entryoverlay.DeckOverlay{
		Translations: map[string]entryoverlay.DeckLocaleOverlay{
			"en": {
				MeaningSelectionMode: entryoverlay.SelectionSelectedOnly,
				MeaningRules:         []string{"to live on"},
				Synonyms:             []string{},
			},
			"de": {
				MeaningSelectionMode: entryoverlay.SelectionSelectedOnly,
				MeaningRules:         []string{},
				Synonyms:             []string{"speisen"},
			},
		},
	}); err != nil {
		t.Fatalf("PutItemOverlay bilingual: %v", err)
	}

	effEnAfter, err := f.svc.GetItemEffective(ctx, f.owner.principal, deck.ID, vBilingualPub, "en")
	if err != nil {
		t.Fatalf("GetItemEffective(en) after overlay: %v", err)
	}
	assertMeanings("GetItemEffective(en) after overlay Entry.Meanings", effEnAfter.Entry.Meanings, wantBilingualEn)
	if len(effEnAfter.Resolved.Meanings) != 1 ||
		effEnAfter.Resolved.Meanings[0].Meaning != "to live on" ||
		effEnAfter.Resolved.Meanings[0].Source != entryoverlay.SourceBase {
		t.Fatalf("Resolved.Meanings(en) = %+v, want only base 'to live on'", effEnAfter.Resolved.Meanings)
	}

	effDeAfter, err := f.svc.GetItemEffective(ctx, f.owner.principal, deck.ID, vBilingualPub, "de")
	if err != nil {
		t.Fatalf("GetItemEffective(de) after overlay: %v", err)
	}
	assertMeanings("GetItemEffective(de) after overlay Entry.Meanings", effDeAfter.Entry.Meanings, wantBilingualDe)
	if len(effDeAfter.Resolved.Meanings) != 1 ||
		effDeAfter.Resolved.Meanings[0].Meaning != "speisen" ||
		effDeAfter.Resolved.Meanings[0].Source != entryoverlay.SourceCollection {
		t.Fatalf("Resolved.Meanings(de) = %+v, want only collection synonym 'speisen'", effDeAfter.Resolved.Meanings)
	}

	listEnAfter, err := f.svc.ListItems(ctx, f.owner.principal, deck.ID, collections.ListItemsFilter{Locale: "en"})
	if err != nil || len(listEnAfter.Items) != 2 {
		t.Fatalf("ListItems(en) after overlay = (%+v, %v)", listEnAfter, err)
	}
	assertMeanings("ListItems(en) after overlay Entry.Meanings", listEnAfter.Items[0].Entry.Meanings, wantBilingualEn)
	assertStrings("ListItems(en) after overlay EffectiveMeanings", listEnAfter.Items[0].OverlaySummary.EffectiveMeanings, []string{"to live on"})

	listDeAfter, err := f.svc.ListItems(ctx, f.owner.principal, deck.ID, collections.ListItemsFilter{Locale: "de"})
	if err != nil || len(listDeAfter.Items) != 2 {
		t.Fatalf("ListItems(de) after overlay = (%+v, %v)", listDeAfter, err)
	}
	assertMeanings("ListItems(de) after overlay Entry.Meanings", listDeAfter.Items[0].Entry.Meanings, wantBilingualDe)
	assertStrings("ListItems(de) after overlay EffectiveMeanings", listDeAfter.Items[0].OverlaySummary.EffectiveMeanings, []string{"speisen"})

	patchDeAfter, err := f.svc.PatchItem(ctx, f.owner.principal, deck.ID, vBilingualPub, collections.PatchItemInput{
		HasNote: true, Note: testDoc(t, "de note"), Locale: "de",
	})
	if err != nil {
		t.Fatalf("PatchItem(de) after overlay: %v", err)
	}
	assertMeanings("PatchItem(de) after overlay Entry.Meanings", patchDeAfter.Entry.Meanings, wantBilingualDe)
	assertStrings("PatchItem(de) after overlay EffectiveMeanings", patchDeAfter.OverlaySummary.EffectiveMeanings, []string{"speisen"})
}

func TestListItemsSearchMatchesRubyAndCallout(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := setupFixture(t)

	_, kanjiPub := seedKanji(t, f.database, "桜", "cherry blossom", nil)
	deck, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{
		Title: "Ruby & Callout Search",
	})
	if err != nil {
		t.Fatalf("Create deck: %v", err)
	}
	if _, err := f.svc.AddItems(ctx, f.owner.principal, deck.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{{EntryID: kanjiPub}},
	}); err != nil {
		t.Fatalf("AddItems: %v", err)
	}

	raw := `{
		"version": 1,
		"type": "doc",
		"content": [
			{
				"type": "paragraph",
				"content": [
					{"type": "ruby", "attrs": {"base": "桜並木", "rt": "さくらなみき"}}
				]
			},
			{
				"type": "callout",
				"attrs": {"tone": "tip", "title": "Blossom mnemonic"},
				"content": [
					{"type": "paragraph", "content": [{"type": "text", "text": "Springtime avenue note"}]}
				]
			}
		]
	}`
	doc, err := richtext.ParseAndValidate([]byte(raw), richtext.LimitsNote)
	if err != nil {
		t.Fatalf("richtext.ParseAndValidate: %v", err)
	}
	if _, err := f.svc.PatchItem(ctx, f.owner.principal, deck.ID, kanjiPub, collections.PatchItemInput{
		HasNote: true,
		Note:    doc,
		Locale:  "en",
	}); err != nil {
		t.Fatalf("PatchItem: %v", err)
	}

	for _, q := range []string{"桜並木", "さくらなみき", "桜並木(さくらなみき)", "Blossom mnemonic", "Springtime avenue"} {
		res, err := f.svc.ListItems(ctx, f.owner.principal, deck.ID, collections.ListItemsFilter{
			Locale: "en",
			Query:  q,
		})
		if err != nil {
			t.Fatalf("ListItems(%q): %v", q, err)
		}
		if res.Total != 1 || len(res.Items) != 1 || res.Items[0].Entry.ID != kanjiPub {
			t.Fatalf("ListItems(%q) = total %d items %+v, want 1 match (%s)", q, res.Total, res.Items, kanjiPub)
		}
	}

	miss, err := f.svc.ListItems(ctx, f.owner.principal, deck.ID, collections.ListItemsFilter{
		Locale: "en",
		Query:  "nonexistent-token-xyz",
	})
	if err != nil {
		t.Fatalf("ListItems miss: %v", err)
	}
	if miss.Total != 0 || len(miss.Items) != 0 {
		t.Fatalf("ListItems miss = %+v, want 0 matches", miss)
	}
}
