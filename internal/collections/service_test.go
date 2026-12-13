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
	"github.com/vulpeculaconst/momiji/pkg/publicid"
)

type testFixture struct {
	database *db.DB
	svc      *collections.Service
	owner    testUser
	editor   testUser
	viewer   testUser
	stranger testUser
	curator  testUser
	admin    testUser
	disabled testUser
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

	return &testFixture{
		database: database,
		svc:      collections.NewService(database, slog.New(slog.DiscardHandler)),
		owner:    owner,
		editor:   editor,
		viewer:   viewer,
		stranger: stranger,
		curator:  curator,
		admin:    admin,
		disabled: disabled,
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

func linkKanjiComponent(t *testing.T, database *db.DB, kanjiID, componentID int64, sortOrder int64) {
	t.Helper()
	if err := database.WriteQueries().InsertKanjiComponent(t.Context(), sqlcgen.InsertKanjiComponentParams{
		KanjiID: kanjiID, ComponentID: componentID, Role: "component", SortOrder: sortOrder,
	}); err != nil {
		t.Fatalf("InsertKanjiComponent: %v", err)
	}
}

func TestReBACRolesConcealmentAndUnitInheritance(t *testing.T) {
	ctx := t.Context()
	f := setupFixture(t)

	// Regular user cannot create directly as published.
	if _, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{
		Kind:       authz.CollectionKindCourse,
		Title:      "Public Attempt",
		Visibility: authz.VisibilityPublished,
	}); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("regular user publish on create = %v, want authz.ErrForbidden", err)
	}

	// Owner creates a private course.
	course, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{
		Kind:        authz.CollectionKindCourse,
		Title:       "Core Kanji Course",
		Description: "Two-level course",
		Visibility:  authz.VisibilityPrivate,
	})
	if err != nil {
		t.Fatalf("Create course: %v", err)
	}
	unit1, err := f.svc.CreateUnit(ctx, f.owner.principal, course.ID, collections.CreateUnitInput{
		Title:       "Unit 1",
		Description: "Foundations",
	})
	if err != nil {
		t.Fatalf("CreateUnit 1: %v", err)
	}

	// Share course with editor & viewer.
	if _, err := f.svc.AddMember(ctx, f.owner.principal, course.ID, collections.AddMemberInput{
		Username: f.editor.row.Username, Role: "editor",
	}); err != nil {
		t.Fatalf("AddMember editor: %v", err)
	}
	if _, err := f.svc.AddMember(ctx, f.owner.principal, course.ID, collections.AddMemberInput{
		Username: f.viewer.row.Username, Role: "viewer",
	}); err != nil {
		t.Fatalf("AddMember viewer: %v", err)
	}

	// Non-member stranger AND admin get 404 concealment on private course & private unit.
	for _, actor := range []authz.Principal{f.stranger.principal, f.admin.principal} {
		if _, err := f.svc.Get(ctx, actor, course.ID, "en"); !errors.Is(err, authz.ErrNotFound) {
			t.Fatalf("Get private course as %s = %v, want ErrNotFound", actor.PublicID, err)
		}
		if _, err := f.svc.Get(ctx, actor, unit1.ID, "en"); !errors.Is(err, authz.ErrNotFound) {
			t.Fatalf("Get private unit as %s = %v, want ErrNotFound", actor.PublicID, err)
		}
		if _, err := f.svc.Patch(ctx, actor, unit1.ID, collections.PatchInput{
			HasVisibility: true, Visibility: "published",
		}); !errors.Is(err, authz.ErrNotFound) {
			t.Fatalf("Patch private unit visibility as %s = %v, want ErrNotFound", actor.PublicID, err)
		}
		if _, err := f.svc.Subscribe(ctx, actor, unit1.ID); !errors.Is(err, authz.ErrNotFound) {
			t.Fatalf("Subscribe private unit as %s = %v, want ErrNotFound", actor.PublicID, err)
		}
	}

	// Viewer inherits read access on child unit, can subscribe to root course, cannot edit/delete/manage members.
	unitView, err := f.svc.Get(ctx, f.viewer.principal, unit1.ID, "en")
	if err != nil {
		t.Fatalf("viewer Get unit: %v", err)
	}
	if unitView.Permissions.CanEdit || unitView.Permissions.CanDelete || unitView.Permissions.CanManageMembers || unitView.Permissions.CanSubscribe || !unitView.Permissions.CanClone {
		t.Fatalf("unexpected viewer permissions on child unit: %+v", unitView.Permissions)
	}
	if _, err := f.svc.CreateUnit(ctx, f.viewer.principal, course.ID, collections.CreateUnitInput{Title: "Nope"}); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("viewer CreateUnit = %v, want ErrForbidden", err)
	}
	if _, err := f.svc.Subscribe(ctx, f.viewer.principal, course.ID); err != nil {
		t.Fatalf("viewer Subscribe course: %v", err)
	}

	// Editor inherits edit access to course and units, can create/delete child units, cannot delete root or manage members.
	unit2, err := f.svc.CreateUnit(ctx, f.editor.principal, course.ID, collections.CreateUnitInput{Title: "Unit 2"})
	if err != nil {
		t.Fatalf("editor CreateUnit: %v", err)
	}
	if err := f.svc.Delete(ctx, f.editor.principal, course.ID); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("editor Delete root course = %v, want ErrForbidden", err)
	}
	if _, err := f.svc.ListMembers(ctx, f.editor.principal, course.ID); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("editor ListMembers = %v, want ErrForbidden", err)
	}
	if err := f.svc.Delete(ctx, f.editor.principal, unit2.ID); err != nil {
		t.Fatalf("editor Delete child unit: %v", err)
	}

	// Unit rejects root-only operations with ErrNotRootCollection; root rejects position with ErrPositionUnitOnly.
	if _, err := f.svc.Patch(ctx, f.owner.principal, unit1.ID, collections.PatchInput{
		HasVisibility: true, Visibility: "private",
	}); !errors.Is(err, authz.ErrNotRootCollection) {
		t.Fatalf("Patch visibility on child unit = %v, want ErrNotRootCollection", err)
	}
	if _, err := f.svc.Patch(ctx, f.owner.principal, course.ID, collections.PatchInput{
		HasPosition: true, Position: 0,
	}); !errors.Is(err, collections.ErrPositionUnitOnly) {
		t.Fatalf("Patch position on root = %v, want ErrPositionUnitOnly", err)
	}
	if _, err := f.svc.ListMembers(ctx, f.owner.principal, unit1.ID); !errors.Is(err, authz.ErrNotRootCollection) {
		t.Fatalf("ListMembers on unit = %v, want ErrNotRootCollection", err)
	}
	if _, err := f.svc.Subscribe(ctx, f.owner.principal, unit1.ID); !errors.Is(err, authz.ErrNotRootCollection) {
		t.Fatalf("Subscribe on unit = %v, want ErrNotRootCollection", err)
	}

	// Cannot add items directly to course container or units to a deck.
	_, radPub := seedRadical(t, f.database, "water", "水", "water")
	if _, err := f.svc.AddItems(ctx, f.owner.principal, course.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{{EntryID: radPub}},
	}); !errors.Is(err, collections.ErrItemsDeckOnly) {
		t.Fatalf("AddItems on course = %v, want ErrItemsDeckOnly", err)
	}
	if _, err := f.svc.CreateUnit(ctx, f.owner.principal, unit1.ID, collections.CreateUnitInput{Title: "Nested"}); !errors.Is(err, collections.ErrUnitsCourseOnly) {
		t.Fatalf("CreateUnit on child unit = %v, want ErrUnitsCourseOnly", err)
	}

	// Curator creates published course; admin can moderate (edit, unpublish, delete) on published.
	pubCourse, err := f.svc.Create(ctx, f.curator.principal, collections.CreateInput{
		Kind:       authz.CollectionKindCourse,
		Title:      "Curated Course",
		Visibility: authz.VisibilityPublished,
	})
	if err != nil {
		t.Fatalf("curator Create published course: %v", err)
	}
	if pubCourse.PublishedAt == nil {
		t.Fatal("expected PublishedAt to be non-nil on published course")
	}

	// Stranger subscribes to published course, viewer cannot self-subscribe as owner.
	if _, err := f.svc.Subscribe(ctx, f.curator.principal, pubCourse.ID); !errors.Is(err, collections.ErrCannotSubscribeOwn) {
		t.Fatalf("owner Subscribe = %v, want ErrCannotSubscribeOwn", err)
	}
	if _, err := f.svc.Subscribe(ctx, f.stranger.principal, pubCourse.ID); err != nil {
		t.Fatalf("stranger Subscribe published: %v", err)
	}
	if _, err := f.svc.AddMember(ctx, f.curator.principal, pubCourse.ID, collections.AddMemberInput{
		Username: f.viewer.row.Username, Role: "viewer",
	}); err != nil {
		t.Fatalf("curator AddMember viewer: %v", err)
	}
	if _, err := f.svc.Subscribe(ctx, f.viewer.principal, pubCourse.ID); err != nil {
		t.Fatalf("viewer Subscribe published: %v", err)
	}

	// Admin unpublishes pubCourse -> stranger's subscription is pruned, active member viewer's subscription is preserved!
	unpublished, err := f.svc.Patch(ctx, f.admin.principal, pubCourse.ID, collections.PatchInput{
		HasVisibility: true, Visibility: "private",
	})
	if err != nil {
		t.Fatalf("admin unpublish: %v", err)
	}
	if unpublished.Visibility != authz.VisibilityPrivate || unpublished.PublishedAt != nil {
		t.Fatalf("expected private visibility and nil publishedAt, got %+v", unpublished)
	}
	if err := f.svc.Unsubscribe(ctx, f.stranger.principal, pubCourse.ID); !errors.Is(err, authz.ErrNotFound) {
		t.Fatalf("stranger after unpublish = %v, want ErrNotFound", err)
	}
	subCount, err := f.database.ReadQueries().CountCollectionSubscribers(ctx, func() int64 {
		r, _ := f.database.ReadQueries().GetCollectionByPublicID(ctx, pubCourse.ID)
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
}

func TestComponentExpansionCycleSafetyAndEarlierUnits(t *testing.T) {
	ctx := t.Context()
	f := setupFixture(t)

	// Build DAG:
	// rad1 (水), rad2 (言), rad3 (日)
	// subK (古) has kangxi rad3, component rad2
	// topK (語) has kangxi rad2, component subK
	// cycleA <-> cycleB to verify cycle safety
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
		IncludeComponents: collections.IncludeComponentsRecursive,
	})
	if err != nil {
		t.Fatalf("AddItems recursive: %v", err)
	}
	// Expected post-order DFS for topK: rad2 -> rad3 -> subK -> topK, then cycA: cycB -> cycA.
	gotOrder := make([]string, 0, len(res.Added))
	byID := make(map[string]collections.AddedCollectionItem, len(res.Added))
	for _, a := range res.Added {
		gotOrder = append(gotOrder, a.EntryID)
		byID[a.EntryID] = a
	}
	wantOrder := []string{rad2Pub, rad3Pub, subKPub, topKPub, cycAPub}
	// Note: cycB is between topKPub and cycAPub.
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
		IncludeComponents: collections.IncludeComponentsDirect,
	})
	if err != nil {
		t.Fatalf("AddItems direct: %v", err)
	}
	if len(resDirect.Added) != 3 {
		t.Fatalf("direct added len = %d, want 3 (rad2, subK, topK); got %+v", len(resDirect.Added), resDirect.Added)
	}

	// 2b. Regression: direct expansion with [topK, subK] where topK -> subK -> rad3 must emit rad3 before subK.
	deckDirectPair, _ := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Direct Pair Deck"})
	resDirectPair, err := f.svc.AddItems(ctx, f.owner.principal, deckDirectPair.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{
			{EntryID: topKPub, Note: "outer"},
			{EntryID: subKPub, Note: "inner"},
		},
		IncludeComponents: collections.IncludeComponentsDirect,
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
	if !resDirectPair.Added[1].AddedAsComponent || resDirectPair.Added[2].AddedAsComponent || resDirectPair.Added[3].AddedAsComponent {
		t.Fatalf("direct pair AddedAsComponent flags unexpected: %+v", resDirectPair.Added)
	}

	// 3. skipEarlierUnits across 3 course units (skips earlier units, does NOT skip later units).
	course, _ := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Kind: authz.CollectionKindCourse, Title: "Course"})
	u1, _ := f.svc.CreateUnit(ctx, f.owner.principal, course.ID, collections.CreateUnitInput{Title: "Unit 1"})
	u2, _ := f.svc.CreateUnit(ctx, f.owner.principal, course.ID, collections.CreateUnitInput{Title: "Unit 2"})
	u3, _ := f.svc.CreateUnit(ctx, f.owner.principal, course.ID, collections.CreateUnitInput{Title: "Unit 3"})

	// Put rad2 in Unit 1, rad1 in Unit 3.
	if _, err := f.svc.AddItems(ctx, f.owner.principal, u1.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{{EntryID: rad2Pub}}, SkipEarlierUnits: true,
	}); err != nil {
		t.Fatalf("add to u1: %v", err)
	}
	if _, err := f.svc.AddItems(ctx, f.owner.principal, u3.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{{EntryID: rad1Pub}}, SkipEarlierUnits: true,
	}); err != nil {
		t.Fatalf("add to u3: %v", err)
	}

	// Add topK (recursive -> rad2, rad3, subK, topK) + rad1 to Unit 2 with skipEarlierUnits=true.
	resU2, err := f.svc.AddItems(ctx, f.owner.principal, u2.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{
			{EntryID: topKPub},
			{EntryID: rad1Pub},
		},
		IncludeComponents: collections.IncludeComponentsRecursive,
		SkipEarlierUnits:  true,
	})
	if err != nil {
		t.Fatalf("add to u2: %v", err)
	}
	if len(resU2.SkippedCoveredByEarlierUnits) != 1 ||
		resU2.SkippedCoveredByEarlierUnits[0].EntryID != rad2Pub ||
		resU2.SkippedCoveredByEarlierUnits[0].CoveredByUnit.ID != u1.ID {
		t.Fatalf("expected rad2 skipped as covered by u1, got %+v", resU2.SkippedCoveredByEarlierUnits)
	}
	// rad1 is in Unit 3 (LATER unit), so it MUST be added to Unit 2!
	foundRad1 := false
	for _, a := range resU2.Added {
		if a.EntryID == rad1Pub {
			foundRad1 = true
		}
	}
	if !foundRad1 {
		t.Fatalf("expected rad1 from later unit u3 to be added to u2, got %+v", resU2.Added)
	}

	// With skipEarlierUnits=false, rad2 is inserted into u2 too.
	resU2Force, err := f.svc.AddItems(ctx, f.owner.principal, u2.ID, collections.AddItemsInput{
		Entries:          []collections.AddItemEntryInput{{EntryID: rad2Pub}},
		SkipEarlierUnits: false,
	})
	if err != nil {
		t.Fatalf("add to u2 skipEarlierUnits=false: %v", err)
	}
	if len(resU2Force.Added) != 1 || resU2Force.Added[0].EntryID != rad2Pub {
		t.Fatalf("expected rad2 added when skipEarlierUnits=false, got %+v", resU2Force)
	}
}

func TestSelfRadicalExclusionInComponentExpansion(t *testing.T) {
	ctx := t.Context()
	f := setupFixture(t)

	// Case A: self-radical linked via radical_origin_kanji (both same-character 木 and NULL-character variant).
	radTreeID, radTreePub := seedRadical(t, f.database, "tree", "木", "tree")
	kanjiTreeID, kanjiTreePub := seedKanji(t, f.database, "木", "tree", &radTreeID)
	linkKanjiComponent(t, f.database, kanjiTreeID, radTreeID, 0)
	if _, err := f.database.WriteQueries().UpsertRadicalOriginKanji(ctx, sqlcgen.UpsertRadicalOriginKanjiParams{
		RadicalID: radTreeID,
		KanjiID:   kanjiTreeID,
	}); err != nil {
		t.Fatalf("UpsertRadicalOriginKanji(tree): %v", err)
	}

	radWaterVarID, _ := seedRadical(t, f.database, "water-var", "", "water-variant")
	kanjiWaterID, kanjiWaterPub := seedKanji(t, f.database, "水", "water", &radWaterVarID)
	linkKanjiComponent(t, f.database, kanjiWaterID, radWaterVarID, 0)
	if _, err := f.database.WriteQueries().UpsertRadicalOriginKanji(ctx, sqlcgen.UpsertRadicalOriginKanjiParams{
		RadicalID: radWaterVarID,
		KanjiID:   kanjiWaterID,
	}); err != nil {
		t.Fatalf("UpsertRadicalOriginKanji(water-var): %v", err)
	}

	// Case B: self-radical with matching character (火 == 火) and NO radical_origin_kanji row.
	radFireID, radFirePub := seedRadical(t, f.database, "fire", "火", "fire")
	kanjiFireID, kanjiFirePub := seedKanji(t, f.database, "火", "fire", &radFireID)
	linkKanjiComponent(t, f.database, kanjiFireID, radFireID, 0)

	// Composite kanji: 桜 uses radical 木 as kangxi radical; 炎 uses radical 火 as component.
	_, kanjiSakuraPub := seedKanji(t, f.database, "桜", "cherry blossom", &radTreeID)
	kanjiFlameID, kanjiFlamePub := seedKanji(t, f.database, "炎", "flame", nil)
	linkKanjiComponent(t, f.database, kanjiFlameID, radFireID, 0)

	// Composite kanji 林 uses sub-kanji 木 only; recursive expansion must add 木 without self-radical 木.
	kanjiForestID, kanjiForestPub := seedKanji(t, f.database, "林", "grove", nil)
	linkKanjiComponent(t, f.database, kanjiForestID, kanjiTreeID, 0)

	// Test 1: Adding standalone self-radical kanji (木, 水, 火) with direct & recursive adds ONLY the kanji.
	for _, mode := range []collections.IncludeComponentsMode{
		collections.IncludeComponentsDirect,
		collections.IncludeComponentsRecursive,
	} {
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
			IncludeComponents: mode,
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
	}

	// Test 2: Composite kanji 桜 (kangxi 木) and 炎 (component 火) still expand their proper radicals before the kanji,
	// while 林 (sub-kanji 木) expands sub-kanji 木 without self-expanding radical 木.
	for _, mode := range []collections.IncludeComponentsMode{
		collections.IncludeComponentsDirect,
		collections.IncludeComponentsRecursive,
	} {
		deck, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{
			Title: fmt.Sprintf("Composite-%s", mode),
		})
		if err != nil {
			t.Fatalf("Create composite deck (%s): %v", mode, err)
		}
		res, err := f.svc.AddItems(ctx, f.owner.principal, deck.ID, collections.AddItemsInput{
			Entries: []collections.AddItemEntryInput{
				{EntryID: kanjiSakuraPub},
				{EntryID: kanjiFlamePub},
			},
			IncludeComponents: mode,
		})
		if err != nil {
			t.Fatalf("AddItems composite (%s): %v", mode, err)
		}
		want := []struct {
			id   string
			comp bool
		}{
			{radTreePub, true},
			{kanjiSakuraPub, false},
			{radFirePub, true},
			{kanjiFlamePub, false},
		}
		if len(res.Added) != len(want) {
			t.Fatalf("composite %s added len = %d, want %d; got %+v", mode, len(res.Added), len(want), res.Added)
		}
		for i, w := range want {
			if res.Added[i].EntryID != w.id || res.Added[i].AddedAsComponent != w.comp {
				t.Fatalf("composite %s added[%d] = %+v, want EntryID=%s AddedAsComponent=%v",
					mode, i, res.Added[i], w.id, w.comp)
			}
		}
	}

	forestDeck, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Forest-Recursive"})
	if err != nil {
		t.Fatalf("Create forest deck: %v", err)
	}
	resForest, err := f.svc.AddItems(ctx, f.owner.principal, forestDeck.ID, collections.AddItemsInput{
		Entries:           []collections.AddItemEntryInput{{EntryID: kanjiForestPub}},
		IncludeComponents: collections.IncludeComponentsRecursive,
	})
	if err != nil {
		t.Fatalf("AddItems forest recursive: %v", err)
	}
	if len(resForest.Added) != 2 ||
		resForest.Added[0].EntryID != kanjiTreePub || !resForest.Added[0].AddedAsComponent ||
		resForest.Added[1].EntryID != kanjiForestPub || resForest.Added[1].AddedAsComponent {
		t.Fatalf("forest recursive added = %+v, want [kanjiTree(comp), kanjiForest(explicit)]", resForest.Added)
	}

	// Test 3: Explicitly submitting radical 木 directly in entries still adds radical 木.
	for _, mode := range []collections.IncludeComponentsMode{
		collections.IncludeComponentsDirect,
		collections.IncludeComponentsRecursive,
	} {
		deck, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{
			Title: fmt.Sprintf("Explicit-Rad-%s", mode),
		})
		if err != nil {
			t.Fatalf("Create explicit-rad deck (%s): %v", mode, err)
		}
		res, err := f.svc.AddItems(ctx, f.owner.principal, deck.ID, collections.AddItemsInput{
			Entries: []collections.AddItemEntryInput{
				{EntryID: radTreePub, Note: "explicit radical"},
				{EntryID: kanjiTreePub, Note: "explicit kanji"},
			},
			IncludeComponents: mode,
		})
		if err != nil {
			t.Fatalf("AddItems explicit rad (%s): %v", mode, err)
		}
		if len(res.Added) != 2 ||
			res.Added[0].EntryID != radTreePub || res.Added[0].AddedAsComponent ||
			res.Added[1].EntryID != kanjiTreePub || res.Added[1].AddedAsComponent {
			t.Fatalf("explicit rad %s added = %+v, want [radTree(explicit), kanjiTree(explicit)]", mode, res.Added)
		}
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
	if _, err := f.svc.AddItems(ctx, f.owner.principal, capDeck.ID, collections.AddItemsInput{
		Entries:           []collections.AddItemEntryInput{{EntryID: parentKPub}},
		IncludeComponents: collections.IncludeComponentsDirect,
	}); !errors.Is(err, collections.ErrExpansionLimitExceeded) {
		t.Fatalf("expansion > 500 = %v, want ErrExpansionLimitExceeded", err)
	}

	// 2. MaxUnitsPerCourse = 50 cap and reorder permutation check.
	course, _ := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Kind: authz.CollectionKindCourse, Title: "Big Course"})
	var unitIDs []string
	for i := range collections.MaxUnitsPerCourse {
		u, err := f.svc.CreateUnit(ctx, f.owner.principal, course.ID, collections.CreateUnitInput{
			Title: fmt.Sprintf("U%02d", i+1),
		})
		if err != nil {
			t.Fatalf("CreateUnit %d: %v", i, err)
		}
		unitIDs = append(unitIDs, u.ID)
	}
	if _, err := f.svc.CreateUnit(ctx, f.owner.principal, course.ID, collections.CreateUnitInput{Title: "U51"}); !errors.Is(err, collections.ErrUnitsLimitReached) {
		t.Fatalf("CreateUnit 51 = %v, want ErrUnitsLimitReached", err)
	}

	// ReorderUnits mismatch on missing/duplicate.
	if _, err := f.svc.ReorderUnits(ctx, f.owner.principal, course.ID, unitIDs[:len(unitIDs)-1]); !errors.Is(err, collections.ErrUnitsReorderMismatch) {
		t.Fatalf("ReorderUnits missing = %v, want ErrUnitsReorderMismatch", err)
	}
	// Reverse unitIDs and reorder cleanly.
	reversed := make([]string, len(unitIDs))
	for i := range unitIDs {
		reversed[i] = unitIDs[len(unitIDs)-1-i]
	}
	if total, err := f.svc.ReorderUnits(ctx, f.owner.principal, course.ID, reversed); err != nil || total != collections.MaxUnitsPerCourse {
		t.Fatalf("ReorderUnits = (%d, %v), want (%d, nil)", total, err, collections.MaxUnitsPerCourse)
	}

	// Patch unit position (move last to index 0).
	moved, err := f.svc.Patch(ctx, f.owner.principal, reversed[len(reversed)-1], collections.PatchInput{
		HasPosition: true, Position: 0,
	})
	if err != nil || moved.Position == nil || *moved.Position != 0 {
		t.Fatalf("Patch unit position = (%+v, %v), want pos 0", moved.Position, err)
	}

	// 3. DeepClone of Course -> private course with all units & items, respecting includeNotes=false, zero members/subs.
	smallCourse, _ := f.svc.Create(ctx, f.curator.principal, collections.CreateInput{
		Kind: authz.CollectionKindCourse, Title: "Orig Course", Visibility: authz.VisibilityPublished,
	})
	su1, _ := f.svc.CreateUnit(ctx, f.curator.principal, smallCourse.ID, collections.CreateUnitInput{Title: "SU1"})
	_, _ = f.svc.AddItems(ctx, f.curator.principal, su1.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{{EntryID: rootRadPub, Note: "secret author note"}},
	})
	cloned, err := f.svc.Clone(ctx, f.stranger.principal, smallCourse.ID, collections.CloneInput{IncludeNotes: false})
	if err != nil {
		t.Fatalf("Clone course: %v", err)
	}
	if cloned.Kind != authz.CollectionKindCourse || cloned.Visibility != authz.VisibilityPrivate || cloned.UnitCount != 1 || cloned.ItemCount != 1 || cloned.Owner.ID != f.stranger.row.PublicID {
		t.Fatalf("unexpected cloned course: %+v", cloned)
	}
	clonedItems, _ := f.svc.ListItems(ctx, f.stranger.principal, cloned.Units[0].ID, collections.ListItemsFilter{})
	if len(clonedItems.Items) != 1 || clonedItems.Items[0].Note != "" {
		t.Fatalf("expected cloned item with stripped note, got %+v", clonedItems.Items)
	}

	// Cloning a single child unit creates a standalone private deck.
	clonedUnit, err := f.svc.Clone(ctx, f.stranger.principal, su1.ID, collections.CloneInput{IncludeNotes: true})
	if err != nil {
		t.Fatalf("Clone unit: %v", err)
	}
	if clonedUnit.Kind != authz.CollectionKindDeck || clonedUnit.Parent != nil || clonedUnit.Visibility != authz.VisibilityPrivate {
		t.Fatalf("unexpected cloned unit: %+v", clonedUnit)
	}
	clonedUnitItems, _ := f.svc.ListItems(ctx, f.stranger.principal, clonedUnit.ID, collections.ListItemsFilter{})
	if len(clonedUnitItems.Items) != 1 || clonedUnitItems.Items[0].Note != "secret author note" {
		t.Fatalf("expected cloned unit item note preserved, got %+v", clonedUnitItems.Items)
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
	// After removal from private deck, viewer's subscription was deleted and deck is concealed (404).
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
			PublicID:    pID,
			OwnerUserID: f.stranger.row.ID,
			Kind:        "deck",
			Title:       fmt.Sprintf("Deck %d", i),
			Visibility:  sql.NullString{String: "private", Valid: true},
			CreatedAt:   1000,
			UpdatedAt:   1000,
		}); err != nil {
			t.Fatalf("seed collection %d: %v", i, err)
		}
	}
	// Stranger already cloned 2 above, so > 200.
	if _, err := f.svc.Create(ctx, f.stranger.principal, collections.CreateInput{Title: "Over Cap"}); !errors.Is(err, collections.ErrCollectionLimitReached) {
		t.Fatalf("Create over 200 = %v, want ErrCollectionLimitReached", err)
	}
	if _, err := f.svc.Clone(ctx, f.stranger.principal, smallCourse.ID, collections.CloneInput{}); !errors.Is(err, collections.ErrCollectionLimitReached) {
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
	var entryIDs []int64
	for i := range 5 {
		id, pub := seedRadical(t, f.database, fmt.Sprintf("reord-%d", i), "", fmt.Sprintf("Rad %d", i))
		entryIDs = append(entryIDs, id)
		entryPubs = append(entryPubs, pub)
	}
	var addEntries []collections.AddItemEntryInput
	for _, pub := range entryPubs {
		addEntries = append(addEntries, collections.AddItemEntryInput{EntryID: pub})
	}
	if _, err := f.svc.AddItems(ctx, f.owner.principal, deck.ID, collections.AddItemsInput{Entries: addEntries}); err != nil {
		t.Fatalf("AddItems: %v", err)
	}

	// Simulate cascaded lexicon_entries deletion creating a sort_order gap (delete item at index 1 directly via lexicon_entries).
	if _, err := wq.DeleteLexiconEntryByPublicID(ctx, sqlcgen.DeleteLexiconEntryByPublicIDParams{
		PublicID: entryPubs[1], Kind: "radical",
	}); err != nil {
		t.Fatalf("DeleteLexiconEntryByPublicID: %v", err)
	}

	// PatchItem moves index 2 (entryPubs[3], sort_order 3) -> position 0 cleanly (auto-compacts gap first!).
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

	// MaxCollectionItems = 2500 & MaxTotalItemsPerCourse = 5000 caps.
	course, _ := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Kind: authz.CollectionKindCourse, Title: "Course Cap"})
	u1, _ := f.svc.CreateUnit(ctx, f.owner.principal, course.ID, collections.CreateUnitInput{Title: "U1"})
	u2, _ := f.svc.CreateUnit(ctx, f.owner.principal, course.ID, collections.CreateUnitInput{Title: "U2"})
	u3, _ := f.svc.CreateUnit(ctx, f.owner.principal, course.ID, collections.CreateUnitInput{Title: "U3"})

	u1Row, _ := wq.GetCollectionByPublicID(ctx, u1.ID)
	u2Row, _ := wq.GetCollectionByPublicID(ctx, u2.ID)

	// Seed 2500 entries and fill u1 (2500) + u2 (2500) via WriteTx so total course items = 5000.
	var batchIDs []int64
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
			batchIDs = append(batchIDs, le.ID)
			if _, err := q.InsertCollectionItem(ctx, sqlcgen.InsertCollectionItemParams{
				CollectionID: u1Row.ID, EntryID: le.ID, SortOrder: int64(i), Note: "", CreatedAt: 1000, UpdatedAt: 1000,
			}); err != nil {
				return err
			}
			if _, err := q.InsertCollectionItem(ctx, sqlcgen.InsertCollectionItemParams{
				CollectionID: u2Row.ID, EntryID: le.ID, SortOrder: int64(i), Note: "", CreatedAt: 1000, UpdatedAt: 1000,
			}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("bulk seed 5000 items: %v", err)
	}

	// Adding 1 more item to u1 hits MaxCollectionItems = 2500.
	_, extraPub := seedRadical(t, f.database, "extra-rad", "", "Extra")
	if _, err := f.svc.AddItems(ctx, f.owner.principal, u1.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{{EntryID: extraPub}},
	}); !errors.Is(err, collections.ErrItemsLimitReached) {
		t.Fatalf("AddItems > 2500 = %v, want ErrItemsLimitReached", err)
	}

	// Adding 1 item to u3 (which has 0 items) hits MaxTotalItemsPerCourse = 5000!
	if _, err := f.svc.AddItems(ctx, f.owner.principal, u3.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{{EntryID: extraPub}}, SkipEarlierUnits: false,
	}); !errors.Is(err, collections.ErrCourseItemsLimitReached) {
		t.Fatalf("AddItems course > 5000 = %v, want ErrCourseItemsLimitReached", err)
	}
	_ = entryIDs
	_ = batchIDs
}

func TestListIncludeUnitsCapContainsEntryAndWildcardSearch(t *testing.T) {
	ctx := t.Context()
	f := setupFixture(t)

	_, radPub := seedRadical(t, f.database, "fire", "火", "fire")

	// Create 55 courses so includeUnits=true with limit=100 is capped at 50 per page.
	for i := range 55 {
		c, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{
			Kind:  authz.CollectionKindCourse,
			Title: fmt.Sprintf("Course %02d%%_test", i),
		})
		if err != nil {
			t.Fatalf("Create course %d: %v", i, err)
		}
		u, err := f.svc.CreateUnit(ctx, f.owner.principal, c.ID, collections.CreateUnitInput{Title: "Unit 1"})
		if err != nil {
			t.Fatalf("Create unit %d: %v", i, err)
		}
		if i == 0 {
			if _, err := f.svc.AddItems(ctx, f.owner.principal, u.ID, collections.AddItemsInput{
				Entries: []collections.AddItemEntryInput{{EntryID: radPub}},
			}); err != nil {
				t.Fatalf("AddItems: %v", err)
			}
		}
	}

	page1, err := f.svc.List(ctx, f.owner.principal, collections.ListFilter{
		Scope:           collections.ScopeMine,
		IncludeUnits:    true,
		ContainsEntryID: radPub,
		Query:           "00%_test",
		Limit:           100,
	})
	if err != nil {
		t.Fatalf("List with q wildcard: %v", err)
	}
	if page1.Total != 1 || len(page1.Items) != 1 {
		t.Fatalf("expected exactly 1 wildcard-escaped match, got total=%d len=%d", page1.Total, len(page1.Items))
	}
	if page1.Items[0].ContainsEntry == nil || !*page1.Items[0].ContainsEntry {
		t.Fatalf("expected course containsEntry=true, got %+v", page1.Items[0].ContainsEntry)
	}
	if len(page1.Items[0].Units) != 1 || page1.Items[0].Units[0].ContainsEntry == nil || !*page1.Items[0].Units[0].ContainsEntry {
		t.Fatalf("expected unit containsEntry=true, got %+v", page1.Items[0].Units)
	}

	// Verify limit <= 50 cap when includeUnits=true.
	cappedPage, err := f.svc.List(ctx, f.owner.principal, collections.ListFilter{
		Scope:        collections.ScopeMine,
		IncludeUnits: true,
		Limit:        100,
	})
	if err != nil {
		t.Fatalf("List capped: %v", err)
	}
	if len(cappedPage.Items) != 50 || cappedPage.Total != 55 || cappedPage.NextCursor == "" {
		t.Fatalf("expected 50 items, total=55, non-empty nextCursor; got len=%d total=%d cursor=%q",
			len(cappedPage.Items), cappedPage.Total, cappedPage.NextCursor)
	}
	page2, err := f.svc.List(ctx, f.owner.principal, collections.ListFilter{
		Scope:        collections.ScopeMine,
		IncludeUnits: true,
		Limit:        100,
		Cursor:       cappedPage.NextCursor,
	})
	if err != nil || len(page2.Items) != 5 || page2.NextCursor != "" {
		t.Fatalf("page2 = (len=%d, cursor=%q, err=%v), want (5, '', nil)", len(page2.Items), page2.NextCursor, err)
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
}
