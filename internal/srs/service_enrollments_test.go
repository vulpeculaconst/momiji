package srs

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/studycard"
)

func TestEnrollmentsLifecycleOverrideAndConcealment(t *testing.T) {
	t.Parallel()
	f := newSRSFixture(t)
	ctx := t.Context()
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	svc := NewService(f.database, nil, WithClock(func() time.Time { return now }))

	rootID := f.seedRootCollection(t, f.alice, "col_root0000001", "Core Kanji", "private", "en", []string{"en", "de"})
	f.seedChildCollection(t, f.alice, rootID, 0, "col_child000001", "Chapter 1")

	// Unauthorized private deck concealed with authz.ErrNotFound.
	if _, err := svc.UpsertEnrollment(ctx, f.bob, "col_root0000001", UpsertEnrollmentInput{Status: EnrollmentActive}); !errors.Is(err, authz.ErrNotFound) {
		t.Fatalf("bob UpsertEnrollment private deck = %v, want authz.ErrNotFound", err)
	}
	if _, err := svc.PatchEnrollment(ctx, f.bob, "col_root0000001", PatchEnrollmentInput{Status: FieldPatch[EnrollmentStatus]{Set: true, Value: EnrollmentPaused}}); !errors.Is(err, authz.ErrNotFound) {
		t.Fatalf("bob PatchEnrollment private deck = %v, want authz.ErrNotFound", err)
	}

	// Non-root collection rejected with ErrDeckNotRoot.
	if _, err := svc.UpsertEnrollment(ctx, f.alice, "col_child000001", UpsertEnrollmentInput{Status: EnrollmentActive}); !errors.Is(err, ErrDeckNotRoot) {
		t.Fatalf("alice UpsertEnrollment child = %v, want ErrDeckNotRoot", err)
	}

	// PATCH returns ErrEnrollmentNotFound when not yet enrolled.
	if _, err := svc.PatchEnrollment(ctx, f.alice, "col_root0000001", PatchEnrollmentInput{
		Status: FieldPatch[EnrollmentStatus]{Set: true, Value: EnrollmentPaused},
	}); !errors.Is(err, ErrEnrollmentNotFound) {
		t.Fatalf("PATCH unenrolled = %v, want ErrEnrollmentNotFound", err)
	}

	// PUT (override 0 -> 1 -> 0) and idempotent full replace.
	limit := 15
	loc := "DE"
	enr1, err := svc.UpsertEnrollment(ctx, f.alice, "col_root0000001", UpsertEnrollmentInput{
		Status:              EnrollmentActive,
		OverrideCardTypes:   false,
		DailyNewFacetsLimit: &limit,
		LocaleOverride:      &loc,
	})
	if err != nil {
		t.Fatalf("UpsertEnrollment(initial): %v", err)
	}
	if !enr1.Accessible || enr1.Priority != 0 || enr1.OverrideCardTypes || enr1.LocaleOverride == nil || *enr1.LocaleOverride != "de" {
		t.Fatalf("unexpected initial enrollment: %+v", enr1)
	}

	// Flip 0 -> 1 with custom card types.
	enr2, err := svc.UpsertEnrollment(ctx, f.alice, "col_root0000001", UpsertEnrollmentInput{
		Status:            EnrollmentActive,
		OverrideCardTypes: true,
		EnabledCardTypes:  []studycard.CardType{studycard.CardKanjiMeaning, studycard.CardKanjiReading},
	})
	if err != nil {
		t.Fatalf("UpsertEnrollment(0->1): %v", err)
	}
	wantOverride := []studycard.CardType{studycard.CardKanjiMeaning, studycard.CardKanjiReading}
	if !enr2.OverrideCardTypes || !slices.Equal(enr2.EnabledCardTypes, wantOverride) || !slices.Equal(enr2.EffectiveCardTypes, wantOverride) {
		t.Fatalf("unexpected 0->1 enrollment: %+v", enr2)
	}
	// Full replace cleared omitted nullable fields.
	if enr2.DailyNewFacetsLimit != nil || enr2.LocaleOverride != nil {
		t.Fatalf("PUT did not replace nullable fields with nil: limit=%v locale=%v", enr2.DailyNewFacetsLimit, enr2.LocaleOverride)
	}

	// Flip 1 -> 0 cleanly deletes child rows BEFORE updating parent override flag.
	enr3, err := svc.UpsertEnrollment(ctx, f.alice, "col_root0000001", UpsertEnrollmentInput{
		Status:            EnrollmentPaused,
		OverrideCardTypes: false,
	})
	if err != nil {
		t.Fatalf("UpsertEnrollment(1->0): %v", err)
	}
	if enr3.OverrideCardTypes || len(enr3.EnabledCardTypes) != 0 || enr3.Status != EnrollmentPaused {
		t.Fatalf("unexpected 1->0 enrollment: %+v", enr3)
	}
	childTypes, err := f.database.ReadQueries().ListOwnSRSEnrollmentCardTypes(ctx, sqlcgen.ListOwnSRSEnrollmentCardTypesParams{
		UserID:           f.alice.UserID.Int64(),
		RootCollectionID: rootID,
	})
	if err != nil {
		t.Fatalf("count child card types: %v", err)
	}
	if len(childTypes) != 0 {
		t.Fatalf("expected 0 child card type rows after 1->0, got %d", len(childTypes))
	}

	// PATCH 0 -> 1 then 1 -> 0 also works cleanly.
	patched, err := svc.PatchEnrollment(ctx, f.alice, "col_root0000001", PatchEnrollmentInput{
		Status:            FieldPatch[EnrollmentStatus]{Set: true, Value: EnrollmentActive},
		OverrideCardTypes: FieldPatch[bool]{Set: true, Value: true},
		EnabledCardTypes:  FieldPatch[[]studycard.CardType]{Set: true, Value: []studycard.CardType{studycard.CardRadicalNaming}},
	})
	if err != nil {
		t.Fatalf("PatchEnrollment(0->1): %v", err)
	}
	if !patched.OverrideCardTypes || !slices.Equal(patched.EnabledCardTypes, []studycard.CardType{studycard.CardRadicalNaming}) {
		t.Fatalf("unexpected patched 0->1 enrollment: %+v", patched)
	}
	patchedOff, err := svc.PatchEnrollment(ctx, f.alice, "col_root0000001", PatchEnrollmentInput{
		OverrideCardTypes: FieldPatch[bool]{Set: true, Value: false},
	})
	if err != nil {
		t.Fatalf("PatchEnrollment(1->0): %v", err)
	}
	if patchedOff.OverrideCardTypes || len(patchedOff.EnabledCardTypes) != 0 {
		t.Fatalf("unexpected patched 1->0 enrollment: %+v", patchedOff)
	}
}

func TestEnrollmentsRevokedDeckRedactionAndDelete(t *testing.T) {
	t.Parallel()
	f := newSRSFixture(t)
	ctx := t.Context()
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	svc := NewService(f.database, nil, WithClock(func() time.Time { return now }))

	sharedCol := f.seedRootCollection(t, f.alice, "col_shared00001", "Alice Secret Deck", "private", "en", []string{"en"})
	f.addMember(t, sharedCol, f.bob, "viewer")

	if _, err := svc.UpsertEnrollment(ctx, f.bob, "col_shared00001", UpsertEnrollmentInput{Status: EnrollmentActive}); err != nil {
		t.Fatalf("bob enroll: %v", err)
	}

	// Revoke bob's access.
	f.removeMember(t, sharedCol, f.bob)

	list, err := svc.ListEnrollments(ctx, f.bob)
	if err != nil {
		t.Fatalf("bob ListEnrollments: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 enrollment, got %d", len(list))
	}
	if list[0].Accessible || list[0].Title != "" || len(list[0].EnabledLocales) != 0 {
		t.Fatalf("revoked deck was not redacted: %+v", list[0])
	}

	// Bob can still un-enroll cleanly after access is revoked.
	if err := svc.DeleteEnrollment(ctx, f.bob, "col_shared00001", false); err != nil {
		t.Fatalf("bob DeleteEnrollment revoked deck: %v", err)
	}
	listAfter, err := svc.ListEnrollments(ctx, f.bob)
	if err != nil {
		t.Fatalf("bob ListEnrollments after delete: %v", err)
	}
	if len(listAfter) != 0 {
		t.Fatalf("expected 0 enrollments after delete, got %d", len(listAfter))
	}
}

func TestDeleteEnrollmentSuspendUniqueOnly(t *testing.T) {
	t.Parallel()
	f := newSRSFixture(t)
	ctx := t.Context()
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	svc := NewService(f.database, nil, WithClock(func() time.Time { return now }))

	kUnique := f.seedKanji(t, seedKanjiSpec{pub: "kan_unique00001", char: "日", meaningEn: "sun", on: "ニチ"})
	kShared := f.seedKanji(t, seedKanjiSpec{pub: "kan_shared00001", char: "月", meaningEn: "moon", on: "ゲツ"})

	colA := f.seedRootCollection(t, f.alice, "col_decka000001", "Deck A", "private", "en", []string{"en"})
	colB := f.seedRootCollection(t, f.alice, "col_deckb000001", "Deck B", "private", "en", []string{"en"})
	f.addItem(t, colA, kUnique, 0, f.alice)
	f.addItem(t, colA, kShared, 1, f.alice)
	f.addItem(t, colB, kShared, 0, f.alice)

	if _, err := svc.UpsertEnrollment(ctx, f.alice, "col_decka000001", UpsertEnrollmentInput{Status: EnrollmentActive}); err != nil {
		t.Fatalf("enroll Deck A: %v", err)
	}
	if _, err := svc.UpsertEnrollment(ctx, f.alice, "col_deckb000001", UpsertEnrollmentInput{Status: EnrollmentActive}); err != nil {
		t.Fatalf("enroll Deck B: %v", err)
	}

	due := now.Add(24 * time.Hour)
	f.seedGraduatedCard(t, f.alice, kUnique, studycard.CardKanjiMeaning, "meaning", "review", due, now, nil, &colA)
	f.seedGraduatedCard(t, f.alice, kShared, studycard.CardKanjiMeaning, "meaning", "review", due, now, nil, &colA)

	// Confirm UniqueActiveCardCount matches suspendUnique behavior before deletion.
	sumA, err := svc.GetDeckSummary(ctx, f.alice, "col_decka000001")
	if err != nil {
		t.Fatalf("GetDeckSummary(Deck A): %v", err)
	}
	if sumA.UniqueActiveCardCount != 1 {
		t.Fatalf("UniqueActiveCardCount(Deck A) = %d, want 1", sumA.UniqueActiveCardCount)
	}

	if err := svc.DeleteEnrollment(ctx, f.alice, "col_decka000001", true); err != nil {
		t.Fatalf("DeleteEnrollment(suspendUnique=true): %v", err)
	}

	uniqueCard, err := f.database.ReadQueries().GetOwnSRSCardByEntryFacet(ctx, sqlcgen.GetOwnSRSCardByEntryFacetParams{
		UserID:   f.alice.UserID.Int64(),
		EntryID:  kUnique,
		FacetKey: "meaning",
	})
	if err != nil {
		t.Fatalf("query unique card status: %v", err)
	}
	sharedCard, err := f.database.ReadQueries().GetOwnSRSCardByEntryFacet(ctx, sqlcgen.GetOwnSRSCardByEntryFacetParams{
		UserID:   f.alice.UserID.Int64(),
		EntryID:  kShared,
		FacetKey: "meaning",
	})
	if err != nil {
		t.Fatalf("query shared card status: %v", err)
	}
	if uniqueCard.Status != string(CardSuspended) {
		t.Fatalf("unique card status = %q, want suspended", uniqueCard.Status)
	}
	if sharedCard.Status != string(CardActive) {
		t.Fatalf("shared card status = %q, want active", sharedCard.Status)
	}
}

func TestDeleteEnrollmentSuspendUniqueRevokedForbidden(t *testing.T) {
	t.Parallel()
	f := newSRSFixture(t)
	ctx := t.Context()
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	svc := NewService(f.database, nil, WithClock(func() time.Time { return now }))

	k1 := f.seedKanji(t, seedKanjiSpec{pub: "kan_revdel00001", char: "林", meaningEn: "grove", on: "リン"})
	sharedCol := f.seedRootCollection(t, f.alice, "col_revdel00001", "Alice Private Shared", "private", "en", []string{"en"})
	f.addItem(t, sharedCol, k1, 0, f.alice)
	f.addMember(t, sharedCol, f.bob, "viewer")

	if _, err := svc.UpsertEnrollment(ctx, f.bob, "col_revdel00001", UpsertEnrollmentInput{Status: EnrollmentActive}); err != nil {
		t.Fatalf("bob enroll: %v", err)
	}
	due := now.Add(24 * time.Hour)
	f.seedGraduatedCard(t, f.bob, k1, studycard.CardKanjiMeaning, "meaning", "review", due, now, nil, &sharedCol)

	f.removeMember(t, sharedCol, f.bob)

	// suspendUnique=true must fail with authz.ErrForbidden without touching bob's cards or enrollment.
	if err := svc.DeleteEnrollment(ctx, f.bob, "col_revdel00001", true); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("DeleteEnrollment(revoked, suspendUnique=true) = %v, want authz.ErrForbidden", err)
	}
	cardRow := f.mustGetCard(t, f.bob, k1, "meaning")
	if cardRow.Status != string(CardActive) {
		t.Fatalf("bob card status = %q, want active after forbidden suspendUnique", cardRow.Status)
	}
	// suspendUnique=false must still succeed so learners can un-enroll.
	if err := svc.DeleteEnrollment(ctx, f.bob, "col_revdel00001", false); err != nil {
		t.Fatalf("DeleteEnrollment(revoked, suspendUnique=false) = %v, want nil", err)
	}
}

func TestEnrollmentValidationPriorityCapAndOverrideMismatch(t *testing.T) {
	t.Parallel()
	f := newSRSFixture(t)
	ctx := t.Context()
	svc := NewService(f.database, nil)
	f.seedRootCollection(t, f.alice, "col_enrval00001", "Val Deck", "private", "en", []string{"en"})

	// overrideCardTypes=false with non-empty enabledCardTypes rejected.
	_, err := svc.UpsertEnrollment(ctx, f.alice, "col_enrval00001", UpsertEnrollmentInput{
		Status:            EnrollmentActive,
		OverrideCardTypes: false,
		EnabledCardTypes:  []studycard.CardType{studycard.CardKanjiMeaning},
	})
	var vErr *ValidationError
	if !errors.As(err, &vErr) || len(vErr.Issues) == 0 || vErr.Issues[0].Code != "srs.enrollment.override_required" {
		t.Fatalf("UpsertEnrollment override=false with card types = %v, want srs.enrollment.override_required", err)
	}

	// priority > MaxEnrollmentPriority rejected on PUT.
	tooHigh := MaxEnrollmentPriority + 1
	_, err = svc.UpsertEnrollment(ctx, f.alice, "col_enrval00001", UpsertEnrollmentInput{
		Status:   EnrollmentActive,
		Priority: &tooHigh,
	})
	if !errors.As(err, &vErr) || len(vErr.Issues) == 0 || vErr.Issues[0].Field != "priority" {
		t.Fatalf("UpsertEnrollment priority too high = %v, want priority validation error", err)
	}

	// Valid enroll at MaxEnrollmentPriority succeeds; PATCH above cap rejected.
	maxP := MaxEnrollmentPriority
	if _, err := svc.UpsertEnrollment(ctx, f.alice, "col_enrval00001", UpsertEnrollmentInput{
		Status:   EnrollmentActive,
		Priority: &maxP,
	}); err != nil {
		t.Fatalf("UpsertEnrollment at MaxEnrollmentPriority: %v", err)
	}
	_, err = svc.PatchEnrollment(ctx, f.alice, "col_enrval00001", PatchEnrollmentInput{
		Priority: FieldPatch[int]{Set: true, Value: tooHigh},
	})
	if !errors.As(err, &vErr) || len(vErr.Issues) == 0 || vErr.Issues[0].Field != "priority" {
		t.Fatalf("PatchEnrollment priority too high = %v, want priority validation error", err)
	}
}
