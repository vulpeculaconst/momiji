package authz

import (
	"errors"
	"testing"

	"github.com/vulpeculaconst/momiji/internal/db"
)

func mustUserID(t *testing.T, id int64) db.UserID {
	t.Helper()
	uid, err := db.NewUserID(id)
	if err != nil {
		t.Fatalf("NewUserID(%d): %v", id, err)
	}
	return uid
}

func TestCollectionEnumParsers(t *testing.T) {
	for _, valid := range []string{"deck", "course"} {
		k, err := ParseCollectionKind(valid)
		if err != nil || string(k) != valid || !k.Valid() {
			t.Fatalf("ParseCollectionKind(%q) = (%q, %v)", valid, k, err)
		}
	}
	if _, err := ParseCollectionKind("unit"); err == nil {
		t.Fatal("ParseCollectionKind(unit) unexpectedly succeeded")
	}

	for _, valid := range []string{"private", "published"} {
		v, err := ParseCollectionVisibility(valid)
		if err != nil || string(v) != valid || !v.Valid() {
			t.Fatalf("ParseCollectionVisibility(%q) = (%q, %v)", valid, v, err)
		}
	}
	if _, err := ParseCollectionVisibility("public"); err == nil {
		t.Fatal("ParseCollectionVisibility(public) unexpectedly succeeded")
	}

	for _, valid := range []string{"viewer", "editor"} {
		r, err := ParseCollectionMemberRole(valid)
		if err != nil || string(r) != valid || !r.Valid() {
			t.Fatalf("ParseCollectionMemberRole(%q) = (%q, %v)", valid, r, err)
		}
	}
	for _, invalid := range []string{"", "owner", "admin"} {
		if _, err := ParseCollectionMemberRole(invalid); err == nil {
			t.Fatalf("ParseCollectionMemberRole(%q) unexpectedly succeeded", invalid)
		}
	}
	if CollectionRoleNone.Valid() {
		t.Fatal("CollectionRoleNone.Valid() = true, want false")
	}
}

func TestResolveEffectiveRoot(t *testing.T) {
	ownerID := mustUserID(t, 10)
	courseID := int64(100)

	rootCourse := CollectionNode{
		OwnerUserID: ownerID,
		Kind:        CollectionKindCourse,
		Visibility:  VisibilityPublished,
	}
	rootAccess := ResolveEffectiveRoot(rootCourse, nil, CollectionRoleEditor)
	if rootAccess.OwnerUserID != ownerID || rootAccess.Visibility != VisibilityPublished ||
		rootAccess.MemberRole != CollectionRoleEditor || rootAccess.Kind != CollectionKindCourse || rootAccess.IsChildUnit {
		t.Fatalf("root ResolveEffectiveRoot = %+v", rootAccess)
	}

	childUnit := CollectionNode{
		OwnerUserID:        ownerID,
		Kind:               CollectionKindDeck,
		Visibility:         "", // child units delegate visibility to parent course
		ParentCollectionID: &courseID,
	}
	unitAccess := ResolveEffectiveRoot(childUnit, &rootCourse, CollectionRoleViewer)
	if unitAccess.OwnerUserID != ownerID || unitAccess.Visibility != VisibilityPublished ||
		unitAccess.MemberRole != CollectionRoleViewer || unitAccess.Kind != CollectionKindDeck || !unitAccess.IsChildUnit {
		t.Fatalf("child ResolveEffectiveRoot = %+v", unitAccess)
	}

	// Missing parent fails closed (zero owner, empty visibility -> ErrNotFound).
	orphanAccess := ResolveEffectiveRoot(childUnit, nil, CollectionRoleNone)
	outsider := mustPrincipal(t, 99, RoleAdmin, false)
	if err := CanViewCollection(outsider, orphanAccess); !errors.Is(err, ErrNotFound) {
		t.Fatalf("orphan child unit CanViewCollection = %v, want ErrNotFound", err)
	}
}

func TestOverlayAndCollectionPublishCreatePredicates(t *testing.T) {
	anon := Anonymous()
	sys := System("cli")
	user := mustPrincipal(t, 1, RoleUser, false)
	userMustChange := mustPrincipal(t, 2, RoleUser, true)
	curator := mustPrincipal(t, 3, RoleCurator, false)
	admin := mustPrincipal(t, 4, RoleAdmin, false)

	// Overlays require authenticated non-rotation user (or system).
	if err := CanAccessOwnOverlays(anon); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("anon overlays = %v, want ErrUnauthenticated", err)
	}
	if err := CanAccessOwnOverlays(userMustChange); !errors.Is(err, ErrPasswordChangeRequired) {
		t.Fatalf("mustChange overlays = %v, want ErrPasswordChangeRequired", err)
	}
	if err := CanAccessOwnOverlays(user); err != nil {
		t.Fatalf("user overlays = %v, want nil", err)
	}
	if err := CanAccessOwnOverlays(sys); err != nil {
		t.Fatalf("sys overlays = %v, want nil", err)
	}

	// Publish capability.
	if err := CanPublishCollection(anon); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("anon publish = %v, want ErrUnauthenticated", err)
	}
	if err := CanPublishCollection(userMustChange); !errors.Is(err, ErrPasswordChangeRequired) {
		t.Fatalf("mustChange publish = %v, want ErrPasswordChangeRequired", err)
	}
	if err := CanPublishCollection(user); !errors.Is(err, ErrForbidden) {
		t.Fatalf("user publish = %v, want ErrForbidden", err)
	}
	if err := CanPublishCollection(curator); err != nil {
		t.Fatalf("curator publish = %v, want nil", err)
	}
	if err := CanPublishCollection(admin); err != nil {
		t.Fatalf("admin publish = %v, want nil", err)
	}
	if err := CanPublishCollection(sys); err != nil {
		t.Fatalf("sys publish = %v, want nil", err)
	}

	// Create collection.
	if err := CanCreateCollection(user, VisibilityPrivate); err != nil {
		t.Fatalf("user create private = %v, want nil", err)
	}
	if err := CanCreateCollection(user, VisibilityPublished); !errors.Is(err, ErrForbidden) {
		t.Fatalf("user create published = %v, want ErrForbidden", err)
	}
	if err := CanCreateCollection(curator, VisibilityPublished); err != nil {
		t.Fatalf("curator create published = %v, want nil", err)
	}
	if err := CanCreateCollection(admin, CollectionVisibility("invalid")); !errors.Is(err, ErrForbidden) {
		t.Fatalf("admin create invalid visibility = %v, want ErrForbidden", err)
	}
}

func TestCollectionReBACMatrixRootAndChildUnit(t *testing.T) {
	anon := Anonymous()
	sys := System("cli")
	ownerUser := mustPrincipal(t, 10, RoleUser, false)
	ownerCurator := mustPrincipal(t, 11, RoleCurator, false)
	editor := mustPrincipal(t, 20, RoleUser, false)
	viewer := mustPrincipal(t, 30, RoleUser, false)
	outsider := mustPrincipal(t, 40, RoleUser, false)
	admin := mustPrincipal(t, 50, RoleAdmin, false)
	mustChange := mustPrincipal(t, 10, RoleUser, true)

	privateRoot := CollectionAccess{
		OwnerUserID: ownerUser.UserID,
		Visibility:  VisibilityPrivate,
		Kind:        CollectionKindDeck,
	}
	publishedRoot := CollectionAccess{
		OwnerUserID: ownerCurator.UserID,
		Visibility:  VisibilityPublished,
		Kind:        CollectionKindCourse,
	}
	// Demoted curator: regular user who still owns a previously published collection.
	demotedPublishedRoot := CollectionAccess{
		OwnerUserID: ownerUser.UserID,
		Visibility:  VisibilityPublished,
		Kind:        CollectionKindDeck,
	}

	// Unauthenticated and mustChangePassword always take precedence over 404 concealment.
	if err := CanViewCollection(anon, privateRoot); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("anon view private = %v, want ErrUnauthenticated", err)
	}
	if err := CanViewCollection(anon, publishedRoot); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("anon view published = %v, want ErrUnauthenticated", err)
	}
	if err := CanViewCollection(mustChange, privateRoot); !errors.Is(err, ErrPasswordChangeRequired) {
		t.Fatalf("mustChange view own private = %v, want ErrPasswordChangeRequired", err)
	}

	// 404 concealment for non-members (including admin!) on private collections.
	for _, actor := range []Principal{outsider, admin} {
		if err := CanViewCollection(actor, privateRoot); !errors.Is(err, ErrNotFound) {
			t.Fatalf("role=%s view private = %v, want ErrNotFound", actor.GlobalRole, err)
		}
		if err := CanEditCollection(actor, privateRoot); !errors.Is(err, ErrNotFound) {
			t.Fatalf("role=%s edit private = %v, want ErrNotFound", actor.GlobalRole, err)
		}
		if err := CanDeleteCollection(actor, privateRoot); !errors.Is(err, ErrNotFound) {
			t.Fatalf("role=%s delete private = %v, want ErrNotFound", actor.GlobalRole, err)
		}
		if err := CanManageCollectionMembers(actor, privateRoot); !errors.Is(err, ErrNotFound) {
			t.Fatalf("role=%s manage private = %v, want ErrNotFound", actor.GlobalRole, err)
		}
		if err := CanChangeCollectionVisibility(actor, privateRoot, VisibilityPublished); !errors.Is(err, ErrNotFound) {
			t.Fatalf("role=%s change vis private = %v, want ErrNotFound", actor.GlobalRole, err)
		}
		if err := CanSubscribeCollection(actor, privateRoot); !errors.Is(err, ErrNotFound) {
			t.Fatalf("role=%s subscribe private = %v, want ErrNotFound", actor.GlobalRole, err)
		}
		if err := CanCloneCollection(actor, privateRoot); !errors.Is(err, ErrNotFound) {
			t.Fatalf("role=%s clone private = %v, want ErrNotFound", actor.GlobalRole, err)
		}
		if perms := EffectiveCollectionPermissions(actor, privateRoot); perms != (CollectionPermissions{}) {
			t.Fatalf("role=%s private perms = %+v, want zero", actor.GlobalRole, perms)
		}
	}

	// Owner on private root (regular user without collections.publish).
	ownerPerms := EffectiveCollectionPermissions(ownerUser, privateRoot)
	wantOwnerPrivate := CollectionPermissions{
		CanEdit:             true,
		CanDelete:           true,
		CanManageMembers:    true,
		CanChangeVisibility: false, // regular user cannot publish
		CanSubscribe:        false, // owners cannot subscribe to own collection
		CanClone:            true,
	}
	if ownerPerms != wantOwnerPrivate {
		t.Fatalf("ownerUser private perms = %+v, want %+v", ownerPerms, wantOwnerPrivate)
	}
	if err := CanLeaveCollection(ownerUser, privateRoot); !errors.Is(err, ErrForbidden) {
		t.Fatalf("owner leave = %v, want ErrForbidden", err)
	}

	// Demoted curator owner on published collection: CAN unpublish (CanChangeVisibility = true), CANNOT re-publish.
	if err := CanChangeCollectionVisibility(ownerUser, demotedPublishedRoot, VisibilityPrivate); err != nil {
		t.Fatalf("demoted owner unpublish = %v, want nil", err)
	}
	if err := CanChangeCollectionVisibility(ownerUser, demotedPublishedRoot, VisibilityPublished); !errors.Is(err, ErrForbidden) {
		t.Fatalf("demoted owner publish = %v, want ErrForbidden", err)
	}
	if perms := EffectiveCollectionPermissions(ownerUser, demotedPublishedRoot); !perms.CanChangeVisibility {
		t.Fatalf("demoted owner published perms.CanChangeVisibility = false, want true")
	}

	// Curator owner on private root CAN publish.
	curatorPrivate := CollectionAccess{
		OwnerUserID: ownerCurator.UserID,
		Visibility:  VisibilityPrivate,
		Kind:        CollectionKindDeck,
	}
	if perms := EffectiveCollectionPermissions(ownerCurator, curatorPrivate); !perms.CanChangeVisibility {
		t.Fatalf("curator owner private perms.CanChangeVisibility = false, want true")
	}

	// Editor on private root: can view/edit/clone/subscribe/leave, CANNOT delete/manage/changeVisibility.
	editorPrivate := privateRoot
	editorPrivate.MemberRole = CollectionRoleEditor
	if err := CanEditCollection(editor, editorPrivate); err != nil {
		t.Fatalf("editor edit private = %v, want nil", err)
	}
	if err := CanDeleteCollection(editor, editorPrivate); !errors.Is(err, ErrForbidden) {
		t.Fatalf("editor delete private root = %v, want ErrForbidden", err)
	}
	if err := CanManageCollectionMembers(editor, editorPrivate); !errors.Is(err, ErrForbidden) {
		t.Fatalf("editor manage private root = %v, want ErrForbidden", err)
	}
	if err := CanLeaveCollection(editor, editorPrivate); err != nil {
		t.Fatalf("editor leave private root = %v, want nil", err)
	}
	wantEditorRoot := CollectionPermissions{
		CanEdit:             true,
		CanDelete:           false,
		CanManageMembers:    false,
		CanChangeVisibility: false,
		CanSubscribe:        true,
		CanClone:            true,
	}
	if got := EffectiveCollectionPermissions(editor, editorPrivate); got != wantEditorRoot {
		t.Fatalf("editor root perms = %+v, want %+v", got, wantEditorRoot)
	}

	// Viewer on private root: can view/subscribe/clone/leave, CANNOT edit/delete/manage.
	viewerPrivate := privateRoot
	viewerPrivate.MemberRole = CollectionRoleViewer
	if err := CanViewCollection(viewer, viewerPrivate); err != nil {
		t.Fatalf("viewer view private = %v, want nil", err)
	}
	if err := CanEditCollection(viewer, viewerPrivate); !errors.Is(err, ErrForbidden) {
		t.Fatalf("viewer edit private = %v, want ErrForbidden", err)
	}
	if err := CanLeaveCollection(viewer, viewerPrivate); err != nil {
		t.Fatalf("viewer leave private = %v, want nil", err)
	}
	wantViewerRoot := CollectionPermissions{
		CanEdit:             false,
		CanDelete:           false,
		CanManageMembers:    false,
		CanChangeVisibility: false,
		CanSubscribe:        true,
		CanClone:            true,
	}
	if got := EffectiveCollectionPermissions(viewer, viewerPrivate); got != wantViewerRoot {
		t.Fatalf("viewer root perms = %+v, want %+v", got, wantViewerRoot)
	}

	// Outsider on published root: can view/subscribe/clone, CANNOT edit/delete/manage/leave/unpublish.
	if err := CanLeaveCollection(outsider, publishedRoot); !errors.Is(err, ErrForbidden) {
		t.Fatalf("non-member leave published = %v, want ErrForbidden", err)
	}
	if got := EffectiveCollectionPermissions(outsider, publishedRoot); got != wantViewerRoot {
		t.Fatalf("outsider published perms = %+v, want %+v", got, wantViewerRoot)
	}

	// Admin on another user's published root: full moderation (edit/delete/manage/unpublish/subscribe/clone).
	if err := CanChangeCollectionVisibility(admin, publishedRoot, VisibilityPrivate); err != nil {
		t.Fatalf("admin unpublish moderation = %v, want nil", err)
	}
	wantAdminPublished := CollectionPermissions{
		CanEdit:             true,
		CanDelete:           true,
		CanManageMembers:    true,
		CanChangeVisibility: true,
		CanSubscribe:        true,
		CanClone:            true,
	}
	if got := EffectiveCollectionPermissions(admin, publishedRoot); got != wantAdminPublished {
		t.Fatalf("admin published perms = %+v, want %+v", got, wantAdminPublished)
	}

	// System principal can access everything.
	if err := CanDeleteCollection(sys, privateRoot); err != nil {
		t.Fatalf("system delete private = %v, want nil", err)
	}

	// Child unit inheriting effective root:
	courseID := int64(42)
	parentPrivateCourse := CollectionNode{
		OwnerUserID: ownerUser.UserID,
		Kind:        CollectionKindCourse,
		Visibility:  VisibilityPrivate,
	}
	childUnitNode := CollectionNode{
		OwnerUserID:        ownerUser.UserID,
		Kind:               CollectionKindDeck,
		ParentCollectionID: &courseID,
	}

	// Unauthorized actor on private child unit gets 404 concealment BEFORE ErrNotRootCollection.
	outsiderPrivateUnit := ResolveEffectiveRoot(childUnitNode, &parentPrivateCourse, CollectionRoleNone)
	for name, err := range map[string]error{
		"manage":     CanManageCollectionMembers(outsider, outsiderPrivateUnit),
		"leave":      CanLeaveCollection(outsider, outsiderPrivateUnit),
		"visibility": CanChangeCollectionVisibility(outsider, outsiderPrivateUnit, VisibilityPublished),
		"subscribe":  CanSubscribeCollection(outsider, outsiderPrivateUnit),
		"delete":     CanDeleteCollection(outsider, outsiderPrivateUnit),
	} {
		if !errors.Is(err, ErrNotFound) {
			t.Fatalf("outsider private child unit %s = %v, want ErrNotFound", name, err)
		}
	}

	// Course editor on private child unit: CAN edit AND CAN delete unit, CANNOT run root-only ops.
	editorPrivateUnit := ResolveEffectiveRoot(childUnitNode, &parentPrivateCourse, CollectionRoleEditor)
	if err := CanEditCollection(editor, editorPrivateUnit); err != nil {
		t.Fatalf("editor edit private child unit = %v, want nil", err)
	}
	if err := CanDeleteCollection(editor, editorPrivateUnit); err != nil {
		t.Fatalf("editor delete private child unit = %v, want nil", err)
	}
	for name, err := range map[string]error{
		"manage":     CanManageCollectionMembers(editor, editorPrivateUnit),
		"leave":      CanLeaveCollection(editor, editorPrivateUnit),
		"visibility": CanChangeCollectionVisibility(editor, editorPrivateUnit, VisibilityPublished),
		"subscribe":  CanSubscribeCollection(editor, editorPrivateUnit),
	} {
		if !errors.Is(err, ErrNotRootCollection) {
			t.Fatalf("editor private child unit %s = %v, want ErrNotRootCollection", name, err)
		}
	}
	wantEditorUnit := CollectionPermissions{
		CanEdit:             true,
		CanDelete:           true,
		CanManageMembers:    false,
		CanChangeVisibility: false,
		CanSubscribe:        false,
		CanClone:            true,
	}
	if got := EffectiveCollectionPermissions(editor, editorPrivateUnit); got != wantEditorUnit {
		t.Fatalf("editor child unit perms = %+v, want %+v", got, wantEditorUnit)
	}

	// Owner on published course's child unit still gets root-only flags = false.
	parentPublishedCourse := CollectionNode{
		OwnerUserID: ownerCurator.UserID,
		Kind:        CollectionKindCourse,
		Visibility:  VisibilityPublished,
	}
	ownerPublishedUnit := ResolveEffectiveRoot(childUnitNode, &parentPublishedCourse, CollectionRoleNone)
	if got := EffectiveCollectionPermissions(ownerCurator, ownerPublishedUnit); got != wantEditorUnit {
		t.Fatalf("owner child unit perms = %+v, want %+v", got, wantEditorUnit)
	}
}
