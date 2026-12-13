package authz

import (
	"errors"
	"slices"
	"testing"

	"github.com/vulpeculaconst/momiji/internal/db"
)

func mustPrincipal(t *testing.T, id int64, role GlobalRole, mustChange bool) Principal {
	t.Helper()
	uid, err := db.NewUserID(id)
	if err != nil {
		t.Fatalf("NewUserID(%d): %v", id, err)
	}
	p, err := Authenticated(uid, "usrTest000000001", 10, "sesTest000000001", "web", role, mustChange)
	if err != nil {
		t.Fatalf("Authenticated: %v", err)
	}
	return p
}

func TestParseGlobalRole(t *testing.T) {
	for _, valid := range []string{"user", "curator", "admin"} {
		r, err := ParseGlobalRole(valid)
		if err != nil || string(r) != valid {
			t.Fatalf("ParseGlobalRole(%q) = (%q, %v)", valid, r, err)
		}
	}
	if _, err := ParseGlobalRole("owner"); err == nil {
		t.Fatal("ParseGlobalRole(owner) unexpectedly succeeded")
	}
}

func TestPolicyMatrix(t *testing.T) {
	anon := Anonymous()
	sys := System("cli-sync")
	user := mustPrincipal(t, 1, RoleUser, false)
	userMustChange := mustPrincipal(t, 2, RoleUser, true)
	curator := mustPrincipal(t, 3, RoleCurator, false)
	admin := mustPrincipal(t, 4, RoleAdmin, false)
	adminMustChange := mustPrincipal(t, 5, RoleAdmin, true)

	// Read canonical lexicon.
	if err := CanReadCanonicalLexicon(anon, false); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("anon read (public=false) = %v, want ErrUnauthenticated", err)
	}
	if err := CanReadCanonicalLexicon(anon, true); err != nil {
		t.Fatalf("anon read (public=true) = %v, want nil", err)
	}
	if err := CanReadCanonicalLexicon(userMustChange, true); !errors.Is(err, ErrPasswordChangeRequired) {
		t.Fatalf("mustChange read (public=true) = %v, want ErrPasswordChangeRequired", err)
	}
	if err := CanReadCanonicalLexicon(user, false); err != nil {
		t.Fatalf("user read = %v, want nil", err)
	}
	if err := CanReadCanonicalLexicon(sys, false); err != nil {
		t.Fatalf("sys read = %v, want nil", err)
	}

	// Write canonical lexicon.
	if err := CanWriteCanonicalLexicon(anon); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("anon write = %v, want ErrUnauthenticated", err)
	}
	if err := CanWriteCanonicalLexicon(user); !errors.Is(err, ErrForbidden) {
		t.Fatalf("user write = %v, want ErrForbidden", err)
	}
	if err := CanWriteCanonicalLexicon(curator); err != nil {
		t.Fatalf("curator write = %v, want nil", err)
	}
	if err := CanWriteCanonicalLexicon(admin); err != nil {
		t.Fatalf("admin write = %v, want nil", err)
	}
	if err := CanWriteCanonicalLexicon(adminMustChange); !errors.Is(err, ErrPasswordChangeRequired) {
		t.Fatalf("adminMustChange write = %v, want ErrPasswordChangeRequired", err)
	}
	if err := CanWriteCanonicalLexicon(sys); err != nil {
		t.Fatalf("sys write = %v, want nil", err)
	}

	// Lexicon sync (authz before enableJobsAPI).
	if err := CanTriggerLexiconSync(anon, false); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("anon sync (disabled) = %v, want ErrUnauthenticated", err)
	}
	if err := CanTriggerLexiconSync(curator, true); !errors.Is(err, ErrForbidden) {
		t.Fatalf("curator sync = %v, want ErrForbidden", err)
	}
	if err := CanTriggerLexiconSync(admin, false); !errors.Is(err, ErrForbidden) {
		t.Fatalf("admin sync (disabled) = %v, want ErrForbidden", err)
	}
	if err := CanTriggerLexiconSync(admin, true); err != nil {
		t.Fatalf("admin sync (enabled) = %v, want nil", err)
	}
	if err := CanTriggerLexiconSync(sys, false); err != nil {
		t.Fatalf("sys sync (disabled) = %v, want nil", err)
	}

	// Jobs read / cancel.
	ownerID := int64(1)
	otherID := int64(99)
	if err := CanReadJob(user, nil); !errors.Is(err, ErrForbidden) {
		t.Fatalf("user read system job = %v, want ErrForbidden", err)
	}
	if err := CanReadJob(user, &otherID); !errors.Is(err, ErrForbidden) {
		t.Fatalf("user read other job = %v, want ErrForbidden", err)
	}
	if err := CanReadJob(user, &ownerID); err != nil {
		t.Fatalf("user read own job = %v, want nil", err)
	}
	if err := CanReadJob(admin, nil); err != nil {
		t.Fatalf("admin read system job = %v, want nil", err)
	}
	if err := CanCancelJob(user, &ownerID, false); !errors.Is(err, ErrForbidden) {
		t.Fatalf("user cancel own job (disabled) = %v, want ErrForbidden", err)
	}
	if err := CanCancelJob(user, &ownerID, true); err != nil {
		t.Fatalf("user cancel own job (enabled) = %v, want nil", err)
	}

	// Admin users / invites.
	if err := CanManageUsers(curator); !errors.Is(err, ErrForbidden) {
		t.Fatalf("curator manage users = %v, want ErrForbidden", err)
	}
	if err := CanManageInvites(admin); err != nil {
		t.Fatalf("admin manage invites = %v, want nil", err)
	}

	// AllowPasswordChange helper.
	if err := RequireAuthenticatedAllowPasswordChange(userMustChange); err != nil {
		t.Fatalf("RequireAuthenticatedAllowPasswordChange = %v, want nil", err)
	}

	// EffectiveCapabilities.
	if got := EffectiveCapabilities(userMustChange, true); len(got) != 0 {
		t.Fatalf("mustChange capabilities = %v, want empty", got)
	}
	if got := EffectiveCapabilities(curator, true); !slices.Equal(got, []Capability{CapLexiconRead, CapLexiconWrite, CapCollectionsPublish}) {
		t.Fatalf("curator capabilities = %v", got)
	}
	adminCaps := EffectiveCapabilities(admin, false)
	if slices.Contains(adminCaps, CapLexiconSync) || !slices.Contains(adminCaps, CapAdminUsers) || !slices.Contains(adminCaps, CapCollectionsPublish) {
		t.Fatalf("admin (jobs=false) capabilities = %v", adminCaps)
	}
	userCaps := EffectiveCapabilities(user, true)
	if slices.Contains(userCaps, CapCollectionsPublish) {
		t.Fatalf("user capabilities unexpectedly contains collections.publish: %v", userCaps)
	}
}

func TestPrincipalContext(t *testing.T) {
	if p := PrincipalFromContext(nil); p.IsAuthenticated || p.IsSystem { //nolint:staticcheck // testing nil ctx fallback
		t.Fatalf("nil ctx principal = %+v, want anonymous", p)
	}
	user := mustPrincipal(t, 7, RoleUser, false)
	ctx := WithPrincipal(t.Context(), user)
	got := PrincipalFromContext(ctx)
	if got.UserID.Int64() != 7 || got.PublicID != user.PublicID {
		t.Fatalf("PrincipalFromContext = %+v, want %+v", got, user)
	}
}
