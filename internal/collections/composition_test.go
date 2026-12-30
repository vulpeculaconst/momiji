package collections_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/vulpeculaconst/momiji/internal/collections"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/internal/furigana"
	"github.com/vulpeculaconst/momiji/internal/search"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
)

type staticLearnedKanjiProvider struct {
	available bool
	ids       []int64
}

func (p staticLearnedKanjiProvider) Available() bool { return p.available }

func (p staticLearnedKanjiProvider) ListLearnedKanjiIDs(context.Context, db.UserID) ([]int64, error) {
	return p.ids, nil
}

type vocabSeed struct {
	displayForm    string
	primaryReading string
	isCommon       bool
	usuallyKana    bool
	freqRank       int64
	freqSortKey    int64
	glossEn        string
	glossDe        string
	pos            string
	primaryKanji   []int64
	altKanji       []int64
	furiganaJSON   string
	alignments     []vocabAlignSeed
}

type vocabAlignSeed struct {
	kanjiID       int64
	charIndex     int64
	readingKana   string
	readingNorm   string
	okurigana     string
	readingType   string
	isIrregular   bool
	inPrimaryPair bool
}

func seedVocabRich(t *testing.T, database *db.DB, spec vocabSeed) (int64, string) {
	t.Helper()
	ctx := t.Context()
	wq := database.WriteQueries()

	pubID, err := publicid.New()
	if err != nil {
		t.Fatalf("publicid.New: %v", err)
	}
	entry, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
		PublicID: pubID, Kind: "vocab",
	})
	if err != nil {
		t.Fatalf("CreateLexiconEntry(vocab %s): %v", spec.displayForm, err)
	}

	var commonInt, kanaInt int64
	if spec.isCommon {
		commonInt = 1
	}
	if spec.usuallyKana {
		kanaInt = 1
	}
	var freqRank sql.NullInt64
	if spec.freqRank > 0 {
		freqRank = sql.NullInt64{Int64: spec.freqRank, Valid: true}
	}
	freqKey := spec.freqSortKey
	if freqKey == 0 {
		if spec.freqRank > 0 {
			freqKey = spec.freqRank
		} else {
			freqKey = 999999
		}
	}
	if _, err := wq.CreateVocab(ctx, sqlcgen.CreateVocabParams{
		ID:               entry.ID,
		DisplayForm:      spec.displayForm,
		PrimaryReading:   spec.primaryReading,
		IsCommon:         commonInt,
		UsuallyKana:      kanaInt,
		FrequencyRank:    freqRank,
		FrequencySortKey: freqKey,
	}); err != nil {
		t.Fatalf("CreateVocab(%s): %v", spec.displayForm, err)
	}

	formRow, err := wq.InsertVocabForm(ctx, sqlcgen.InsertVocabFormParams{
		VocabID:      entry.ID,
		Form:         spec.displayForm,
		IsPrimary:    1,
		IsCommon:     commonInt,
		IsSearchOnly: 0,
		InfoTags:     "[]",
		PriorityTags: "[]",
		SortOrder:    0,
	})
	if err != nil {
		t.Fatalf("InsertVocabForm(%s): %v", spec.displayForm, err)
	}
	readRow, err := wq.InsertVocabReading(ctx, sqlcgen.InsertVocabReadingParams{
		VocabID:      entry.ID,
		Reading:      spec.primaryReading,
		IsPrimary:    1,
		IsCommon:     commonInt,
		IsSearchOnly: 0,
		NoKanji:      0,
		InfoTags:     "[]",
		PriorityTags: "[]",
		SortOrder:    0,
	})
	if err != nil {
		t.Fatalf("InsertVocabReading(%s): %v", spec.displayForm, err)
	}

	var sortOrder int64
	for _, kid := range spec.primaryKanji {
		if err := wq.InsertVocabKanji(ctx, sqlcgen.InsertVocabKanjiParams{
			VocabID:       entry.ID,
			KanjiID:       kid,
			InPrimaryForm: 1,
			SortOrder:     sortOrder,
		}); err != nil {
			t.Fatalf("InsertVocabKanji(primary): %v", err)
		}
		sortOrder++
	}
	for _, kid := range spec.altKanji {
		if err := wq.InsertVocabKanji(ctx, sqlcgen.InsertVocabKanjiParams{
			VocabID:       entry.ID,
			KanjiID:       kid,
			InPrimaryForm: 0,
			SortOrder:     sortOrder,
		}); err != nil {
			t.Fatalf("InsertVocabKanji(alt): %v", err)
		}
		sortOrder++
	}

	if spec.glossEn != "" || spec.glossDe != "" {
		sense, err := wq.InsertVocabSense(ctx, sqlcgen.InsertVocabSenseParams{
			VocabID: entry.ID, SortOrder: 0,
		})
		if err != nil {
			t.Fatalf("InsertVocabSense: %v", err)
		}
		if spec.glossEn != "" {
			if err := wq.InsertVocabSenseGloss(ctx, sqlcgen.InsertVocabSenseGlossParams{
				SenseID: sense.ID, Locale: "en", Gloss: spec.glossEn, GlossNorm: strings.ToLower(spec.glossEn), SortOrder: 0,
			}); err != nil {
				t.Fatalf("InsertVocabSenseGloss(en): %v", err)
			}
		}
		if spec.glossDe != "" {
			if err := wq.InsertVocabSenseGloss(ctx, sqlcgen.InsertVocabSenseGlossParams{
				SenseID: sense.ID, Locale: "de", Gloss: spec.glossDe, GlossNorm: strings.ToLower(spec.glossDe), SortOrder: 0,
			}); err != nil {
				t.Fatalf("InsertVocabSenseGloss(de): %v", err)
			}
		}
		if spec.pos != "" {
			if err := wq.InsertVocabSenseTag(ctx, sqlcgen.InsertVocabSenseTagParams{
				SenseID: sense.ID, TagKind: "pos", Code: spec.pos, SortOrder: 0,
			}); err != nil {
				t.Fatalf("InsertVocabSenseTag: %v", err)
			}
		}
	}

	fJSON := spec.furiganaJSON
	if fJSON == "" && len(spec.alignments) > 0 {
		fJSON = `[]`
	}
	if fJSON != "" {
		if err := wq.UpsertVocabFurigana(ctx, sqlcgen.UpsertVocabFuriganaParams{
			VocabID:      entry.ID,
			FormID:       formRow.ID,
			ReadingID:    readRow.ID,
			SegmentsJson: fJSON,
			Source:       "jmdict_furigana",
		}); err != nil {
			t.Fatalf("UpsertVocabFurigana: %v", err)
		}
	}

	var altFormID int64
	for _, al := range spec.alignments {
		var irrInt, primPair int64
		if al.isIrregular {
			irrInt = 1
		}
		targetFormID := formRow.ID
		if al.inPrimaryPair {
			primPair = 1
		} else {
			if altFormID == 0 {
				altFormRow, err := wq.InsertVocabForm(ctx, sqlcgen.InsertVocabFormParams{
					VocabID:      entry.ID,
					Form:         spec.displayForm + "・異",
					IsPrimary:    0,
					IsCommon:     0,
					IsSearchOnly: 0,
					InfoTags:     "[]",
					PriorityTags: "[]",
					SortOrder:    1,
				})
				if err != nil {
					t.Fatalf("InsertVocabForm(alt %s): %v", spec.displayForm, err)
				}
				altFormID = altFormRow.ID
				if err := wq.UpsertVocabFurigana(ctx, sqlcgen.UpsertVocabFuriganaParams{
					VocabID:      entry.ID,
					FormID:       altFormID,
					ReadingID:    readRow.ID,
					SegmentsJson: `[]`,
					Source:       "jmdict_furigana",
				}); err != nil {
					t.Fatalf("UpsertVocabFurigana(alt %s): %v", spec.displayForm, err)
				}
			}
			targetFormID = altFormID
		}
		var rType sql.NullString
		if al.readingType != "" {
			rType = sql.NullString{String: al.readingType, Valid: true}
		}
		rn := al.readingNorm
		if rn == "" {
			rn = furigana.NormalizeReadingKana(al.readingKana)
		}
		if err := wq.InsertVocabKanjiReading(ctx, sqlcgen.InsertVocabKanjiReadingParams{
			VocabID:       entry.ID,
			FormID:        targetFormID,
			ReadingID:     readRow.ID,
			KanjiID:       al.kanjiID,
			CharIndex:     al.charIndex,
			ReadingKana:   al.readingKana,
			ReadingNorm:   rn,
			Okurigana:     al.okurigana,
			ReadingType:   rType,
			IsIrregular:   irrInt,
			InPrimaryPair: primPair,
			Source:        "jmdict_furigana",
		}); err != nil {
			t.Fatalf("InsertVocabKanjiReading: %v", err)
		}
	}

	if err := search.SyncVocabFTS(ctx, wq, entry.ID); err != nil {
		t.Fatalf("SyncVocabFTS(%s): %v", spec.displayForm, err)
	}
	return entry.ID, pubID
}

func assertValidationCode(t *testing.T, err error, wantCode string) {
	t.Helper()
	var ve *collections.ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError(%q), got %v", wantCode, err)
	}
	for _, iss := range ve.Issues {
		if iss.Code == wantCode {
			return
		}
	}
	t.Fatalf("validation issues %+v do not contain code %q", ve.Issues, wantCode)
}

func TestKanjiAnchorReadingDefaultAndZeroReadingOverride(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := setupFixture(t)

	kOnID, kOnPub := seedKanji(t, f.database, "学", "study", nil)
	seedKanjiReading(t, f.database, kOnID, "on", "ガク", "", true, true, 0)
	seedKanjiReading(t, f.database, kOnID, "on", "ガッ", "", false, false, 1)
	seedKanjiReading(t, f.database, kOnID, "kun", "まな", "ぶ", true, true, 2)

	kKunID, kKunPub := seedKanji(t, f.database, "畑", "field", nil)
	seedKanjiReading(t, f.database, kKunID, "kun", "はた", "", false, false, 0)
	seedKanjiReading(t, f.database, kKunID, "kun", "はたけ", "", true, true, 1)

	kZeroID, kZeroPub := seedKanji(t, f.database, "生", "life", nil)
	seedKanjiReading(t, f.database, kZeroID, "nanori", "の", "", false, false, 0)

	kOverrideID, kOverridePub := seedKanji(t, f.database, "本", "book", nil)
	seedKanjiReading(t, f.database, kOverrideID, "on", "ホン", "", true, true, 0)

	deck, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Anchors"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if _, err := f.svc.AddItems(ctx, f.owner.principal, deck.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{
			{EntryID: kOnPub},
			{EntryID: kKunPub},
			{EntryID: kZeroPub},
			{
				EntryID:              kOverridePub,
				ReadingSelectionMode: new(entryoverlay.SelectionSelectedOnly),
				ReadingRules:         []entryoverlay.ReadingKey{},
			},
		},
	}); err != nil {
		t.Fatalf("AddItems: %v", err)
	}

	listed, err := f.svc.ListItems(ctx, f.owner.principal, deck.ID, collections.ListItemsFilter{Limit: 20})
	if err != nil {
		t.Fatalf("ListItems: %v", err)
	}
	if len(listed.Items) != 4 {
		t.Fatalf("got %d items, want 4", len(listed.Items))
	}

	// 学 defaults to selected_only with primary on'yomi ガク.
	itOn := listed.Items[0]
	if itOn.OverlaySummary.ReadingSelectionMode != entryoverlay.SelectionSelectedOnly {
		t.Fatalf("学 mode = %q, want selected_only", itOn.OverlaySummary.ReadingSelectionMode)
	}
	if itOn.OverlaySummary.ActiveReadingCount != 1 || itOn.OverlaySummary.ActiveReadings[0].Reading != "ガク" {
		t.Fatalf("学 active readings = %+v, want [ガク]", itOn.OverlaySummary.ActiveReadings)
	}

	// 畑 falls back to primary kun'yomi はたけ.
	itKun := listed.Items[1]
	if itKun.OverlaySummary.ReadingSelectionMode != entryoverlay.SelectionSelectedOnly {
		t.Fatalf("畑 mode = %q, want selected_only", itKun.OverlaySummary.ReadingSelectionMode)
	}
	if itKun.OverlaySummary.ActiveReadingCount != 1 || itKun.OverlaySummary.ActiveReadings[0].Reading != "はたけ" {
		t.Fatalf("畑 active readings = %+v, want [はたけ]", itKun.OverlaySummary.ActiveReadings)
	}

	// 生 (nanori-only) defaults to selected_only with 0 anchor readings.
	itZero := listed.Items[2]
	if itZero.OverlaySummary.ReadingSelectionMode != entryoverlay.SelectionSelectedOnly || itZero.OverlaySummary.ActiveReadingCount != 0 {
		t.Fatalf("生 nanori-only overlay = %+v, want selected_only with 0 readings", itZero.OverlaySummary)
	}

	// 本 explicitly set to "via vocab only" (0 active readings).
	itOverride := listed.Items[3]
	if itOverride.OverlaySummary.ReadingSelectionMode != entryoverlay.SelectionSelectedOnly || itOverride.OverlaySummary.ActiveReadingCount != 0 {
		t.Fatalf("本 overlay = %+v, want selected_only with 0 readings", itOverride.OverlaySummary)
	}
}

func TestVocabCompositionLifecycle(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := setupFixture(t)

	kGakuID, kGakuPub := seedKanji(t, f.database, "学", "study", nil)
	kSeiID, kSeiPub := seedKanji(t, f.database, "生", "life", nil)
	kKouID, kKouPub := seedKanji(t, f.database, "校", "school", nil)
	kOtherID, kOtherPub := seedKanji(t, f.database, "水", "water", nil)

	_, vGakuseiPub := seedVocabRich(t, f.database, vocabSeed{
		displayForm:    "学生",
		primaryReading: "がくせい",
		isCommon:       true,
		freqRank:       100,
		glossEn:        "student",
		primaryKanji:   []int64{kGakuID, kSeiID},
	})
	_, vGakkouPub := seedVocabRich(t, f.database, vocabSeed{
		displayForm:    "学校",
		primaryReading: "がっこう",
		isCommon:       true,
		freqRank:       120,
		glossEn:        "school",
		primaryKanji:   []int64{kGakuID},
		altKanji:       []int64{kKouID}, // non-primary form still permitted for attach!
	})
	_, vMizuPub := seedVocabRich(t, f.database, vocabSeed{
		displayForm:    "水",
		primaryReading: "みず",
		isCommon:       true,
		freqRank:       200,
		glossEn:        "water",
		primaryKanji:   []int64{kOtherID},
	})

	deck, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Comp"})
	if err != nil {
		t.Fatalf("Create deck: %v", err)
	}
	deck2, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Comp2"})
	if err != nil {
		t.Fatalf("Create deck2: %v", err)
	}

	// Seed 学 and 水.
	if _, err := f.svc.AddItems(ctx, f.owner.principal, deck.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{{EntryID: kGakuPub}, {EntryID: kOtherPub}},
	}); err != nil {
		t.Fatalf("AddItems seed: %v", err)
	}

	// Reject attaching 水 under 学 (kanji not in vocab_kanji).
	_, err = f.svc.AddItems(ctx, f.owner.principal, deck.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{{EntryID: vMizuPub, ParentEntryID: new(kGakuPub)}},
	})
	assertValidationCode(t, err, "collection.item.parent_kanji_not_in_vocab")

	// Reject attaching an unrelated kanji under a kanji (auto-infers parentRole=component -> component mismatch).
	_, err = f.svc.AddItems(ctx, f.owner.principal, deck.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{{EntryID: kSeiPub, ParentEntryID: new(kGakuPub)}},
	})
	assertValidationCode(t, err, "collection.item.parent_component_mismatch")

	// Reject attaching a kanji with explicit parentRole=vocab.
	vocabRole := collections.ParentRoleVocab
	_, err = f.svc.AddItems(ctx, f.owner.principal, deck.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{{EntryID: kSeiPub, ParentEntryID: new(kGakuPub), ParentRole: &vocabRole}},
	})
	assertValidationCode(t, err, "collection.item.parent_vocab_only")

	// Atomic rollback: invalid attached vocab rolls back co-submitted missing kanji 生.
	_, err = f.svc.AddItems(ctx, f.owner.principal, deck.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{
			{EntryID: kSeiPub, InsertBeforeEntryID: new(kOtherPub)},
			{EntryID: vMizuPub, ParentEntryID: new(kGakuPub)},
		},
	})
	assertValidationCode(t, err, "collection.item.parent_kanji_not_in_vocab")
	afterRollback, err := f.svc.ListItems(ctx, f.owner.principal, deck.ID, collections.ListItemsFilter{Limit: 50})
	if err != nil {
		t.Fatalf("ListItems after rollback: %v", err)
	}
	if len(afterRollback.Items) != 2 || afterRollback.Items[0].Entry.ID != kGakuPub || afterRollback.Items[1].Entry.ID != kOtherPub {
		t.Fatalf("expected atomic rollback leaving [学, 水], got %+v", afterRollback.Items)
	}

	// 1-click atomic "Add word + missing kanji" with insertBeforeEntryId.
	addRes, err := f.svc.AddItems(ctx, f.owner.principal, deck.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{
			{EntryID: kSeiPub, InsertBeforeEntryID: new(kOtherPub)},
			{EntryID: vGakuseiPub, ParentEntryID: new(kGakuPub)},
			{EntryID: vGakkouPub, ParentEntryID: new(kGakuPub)}, // allowed via altKanji/non-primary form too
		},
	})
	if err != nil {
		t.Fatalf("AddItems atomic compose: %v", err)
	}
	if len(addRes.Added) != 3 {
		t.Fatalf("added len = %d, want 3", len(addRes.Added))
	}

	// Expected order: [学, 学生(parent=学), 学校(parent=学), 生, 水]
	orderIDs := func(colID string) []string {
		t.Helper()
		res, err := f.svc.ListItems(ctx, f.owner.principal, colID, collections.ListItemsFilter{Limit: 50})
		if err != nil {
			t.Fatalf("ListItems: %v", err)
		}
		out := make([]string, 0, len(res.Items))
		for _, it := range res.Items {
			out = append(out, it.Entry.ID)
		}
		return out
	}
	got := orderIDs(deck.ID)
	want := []string{kGakuPub, vGakuseiPub, vGakkouPub, kSeiPub, kOtherPub}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("order = %v, want %v", got, want)
	}

	// Reject reorder splitting 学 and its children.
	_, err = f.svc.ReorderItems(ctx, f.owner.principal, deck.ID, []string{kGakuPub, kOtherPub, vGakuseiPub, vGakkouPub, kSeiPub})
	if !errors.Is(err, collections.ErrInvalidGroupOrder) {
		t.Fatalf("ReorderItems split group err = %v, want ErrInvalidGroupOrder", err)
	}

	// Non-destructive detach of 学生 places it right below 学's remaining child (学校).
	detached, err := f.svc.PatchItem(ctx, f.owner.principal, deck.ID, vGakuseiPub, collections.PatchItemInput{
		HasParentEntryID:  true,
		ParentEntryIDNull: true,
	})
	if err != nil {
		t.Fatalf("PatchItem detach: %v", err)
	}
	if detached.ParentEntryID != nil {
		t.Fatalf("detached ParentEntryID = %v, want nil", *detached.ParentEntryID)
	}
	got = orderIDs(deck.ID)
	want = []string{kGakuPub, vGakkouPub, vGakuseiPub, kSeiPub, kOtherPub}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("order after detach = %v, want %v", got, want)
	}

	// Atomic group move: move 学 (with child 学校) to position 3 (after 水).
	if _, err := f.svc.PatchItem(ctx, f.owner.principal, deck.ID, kGakuPub, collections.PatchItemInput{
		HasPosition: true,
		Position:    3,
	}); err != nil {
		t.Fatalf("PatchItem group move: %v", err)
	}
	got = orderIDs(deck.ID)
	want = []string{vGakuseiPub, kSeiPub, kOtherPub, kGakuPub, vGakkouPub}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("order after group move = %v, want %v", got, want)
	}

	// Clone preserves parent_entry_id and sort_order.
	cloned, err := f.svc.Clone(ctx, f.owner.principal, deck.ID, collections.CloneInput{IncludeNotes: true})
	if err != nil {
		t.Fatalf("Clone: %v", err)
	}
	clonedList, err := f.svc.ListItems(ctx, f.owner.principal, cloned.ID, collections.ListItemsFilter{Limit: 50})
	if err != nil {
		t.Fatalf("ListItems clone: %v", err)
	}
	if len(clonedList.Items) != 5 || clonedList.Items[4].Entry.ID != vGakkouPub {
		t.Fatalf("cloned items unexpected: %+v", clonedList.Items)
	}
	if clonedList.Items[4].ParentEntryID == nil || *clonedList.Items[4].ParentEntryID != kGakuPub {
		t.Fatalf("cloned parentEntryId = %v, want %s", clonedList.Items[4].ParentEntryID, kGakuPub)
	}

	// MoveItem clears parent_entry_id when moving an attached vocab to deck2.
	moved, err := f.svc.MoveItem(ctx, f.owner.principal, deck.ID, vGakkouPub, deck2.ID, "en")
	if err != nil {
		t.Fatalf("MoveItem: %v", err)
	}
	if moved.ParentEntryID != nil {
		t.Fatalf("moved ParentEntryID = %v, want nil", *moved.ParentEntryID)
	}

	// Re-attach 学生 under 学, then RemoveItem(学) detaches 学生 before deleting 学.
	if _, err := f.svc.PatchItem(ctx, f.owner.principal, deck.ID, vGakuseiPub, collections.PatchItemInput{
		HasParentEntryID: true,
		ParentEntryID:    kGakuPub,
	}); err != nil {
		t.Fatalf("PatchItem re-attach: %v", err)
	}
	if err := f.svc.RemoveItem(ctx, f.owner.principal, deck.ID, kGakuPub); err != nil {
		t.Fatalf("RemoveItem parent kanji: %v", err)
	}
	afterDel, err := f.svc.ListItems(ctx, f.owner.principal, deck.ID, collections.ListItemsFilter{Limit: 50})
	if err != nil {
		t.Fatalf("ListItems after delete: %v", err)
	}
	var foundGakusei bool
	for _, it := range afterDel.Items {
		if it.Entry.ID == vGakuseiPub {
			foundGakusei = true
			if it.ParentEntryID != nil {
				t.Fatalf("expected 学生 detached after parent delete, got parent=%s", *it.ParentEntryID)
			}
		}
	}
	if !foundGakusei {
		t.Fatalf("学生 should remain after parent kanji deletion")
	}
	_ = kKouPub
}

func TestPatchItemOverlayPreservesOmittedAndDormantFields(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := setupFixture(t)

	kID, kPub := seedKanji(t, f.database, "学", "study", nil)
	seedKanjiReading(t, f.database, kID, "on", "ガク", "", true, true, 0)
	seedKanjiReading(t, f.database, kID, "kun", "まな", "ぶ", true, true, 1)
	seedKanjiReading(t, f.database, kID, "nanori", "のり", "", false, false, 2)
	if _, err := f.database.WriteQueries().InsertKanjiMeaning(ctx, sqlcgen.InsertKanjiMeaningParams{
		KanjiID: kID, Locale: "de", Meaning: "lernen", IsPrimary: 1, SortOrder: 0,
	}); err != nil {
		t.Fatalf("InsertKanjiMeaning(de): %v", err)
	}

	deck, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{
		Title: "Overlay Patch",
		Settings: &collections.CreateSettingsInput{
			EnabledLocales: []string{"en", "de"},
			PrimaryLocale:  new("en"),
		},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := f.svc.AddItems(ctx, f.owner.principal, deck.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{{EntryID: kPub}},
	}); err != nil {
		t.Fatalf("AddItems: %v", err)
	}

	// Seed rich overlay with en + de translations, custom reading, nanori rule, and note.
	if _, err := f.svc.PutItemOverlay(ctx, f.owner.principal, deck.ID, kPub, entryoverlay.DeckOverlay{
		ReadingSelectionMode: entryoverlay.SelectionSelectedOnly,
		ReadingRules: []entryoverlay.ReadingKey{
			{ReadingType: entryoverlay.ReadingTypeOn, Reading: "ガク"},
			{ReadingType: entryoverlay.ReadingTypeNanori, Reading: "のり"},
		},
		CustomReadings: []entryoverlay.CustomReading{
			{ReadingType: entryoverlay.ReadingTypeKun, Reading: "さと", Okurigana: "る", IsPrimary: false, SortOrder: 0},
		},
		Note: testDoc(t, "Keep this note"),
		Translations: map[string]entryoverlay.DeckLocaleOverlay{
			"en": {
				MeaningSelectionMode: entryoverlay.SelectionAllExceptHidden,
				Synonyms:             []string{"learning"},
				MeaningMnemonic:      testDoc(t, "EN mnemonic"),
			},
			"de": {
				MeaningSelectionMode: entryoverlay.SelectionAllExceptHidden,
				Synonyms:             []string{"Studium"},
				MeaningMnemonic:      testDoc(t, "DE mnemonic"),
			},
		},
	}); err != nil {
		t.Fatalf("PutItemOverlay: %v", err)
	}

	// Disable "de" so its overlay row becomes dormant.
	if _, err := f.svc.Patch(ctx, f.owner.principal, deck.ID, collections.PatchInput{
		Settings: &collections.PatchSettingsInput{
			HasEnabledLocales: true,
			EnabledLocales:    []string{"en"},
		},
	}); err != nil {
		t.Fatalf("Patch settings disable de: %v", err)
	}

	// PATCH only readingSelectionMode — preserves rules, nanori, customReadings, note, en, and dormant de!
	patched, err := f.svc.PatchItemOverlay(ctx, f.owner.principal, deck.ID, kPub, collections.PatchItemOverlayInput{
		HasReadingSelectionMode: true,
		ReadingSelectionMode:    entryoverlay.SelectionAllExceptHidden,
	})
	if err != nil {
		t.Fatalf("PatchItemOverlay: %v", err)
	}
	if patched.ReadingSelectionMode != entryoverlay.SelectionAllExceptHidden {
		t.Fatalf("mode = %q, want all_except_hidden", patched.ReadingSelectionMode)
	}
	if docText(patched.Note) != "Keep this note" {
		t.Fatalf("note = %q, want preserved", docText(patched.Note))
	}
	if len(patched.CustomReadings) != 1 || patched.CustomReadings[0].Reading != "さと" {
		t.Fatalf("customReadings lost: %+v", patched.CustomReadings)
	}
	if docText(patched.Translations["en"].MeaningMnemonic) != "EN mnemonic" {
		t.Fatalf("en mnemonic lost: %+v", patched.Translations["en"])
	}

	// Re-enable "de" and verify dormant DE mnemonic survived.
	if _, err := f.svc.Patch(ctx, f.owner.principal, deck.ID, collections.PatchInput{
		Settings: &collections.PatchSettingsInput{
			HasEnabledLocales: true,
			EnabledLocales:    []string{"en", "de"},
		},
	}); err != nil {
		t.Fatalf("Patch settings re-enable de: %v", err)
	}
	eff, err := f.svc.GetItemEffective(ctx, f.owner.principal, deck.ID, kPub, "de")
	if err != nil {
		t.Fatalf("GetItemEffective(de): %v", err)
	}
	if docText(eff.DeckOverlay.Translations["de"].MeaningMnemonic) != "DE mnemonic" {
		t.Fatalf("dormant de mnemonic lost: %+v", eff.DeckOverlay.Translations)
	}
	if len(eff.DeckOverlay.ReadingRules) != 2 {
		t.Fatalf("readingRules (incl nanori) lost: %+v", eff.DeckOverlay.ReadingRules)
	}

	// HasReadingRules: true replaces all rules while preserving nanori when caller retains it.
	replaced, err := f.svc.PatchItemOverlay(ctx, f.owner.principal, deck.ID, kPub, collections.PatchItemOverlayInput{
		HasReadingRules: true,
		ReadingRules: []entryoverlay.ReadingKey{
			{ReadingType: entryoverlay.ReadingTypeKun, Reading: "まな", Okurigana: "ぶ"},
			{ReadingType: entryoverlay.ReadingTypeNanori, Reading: "のり"},
		},
	})
	if err != nil {
		t.Fatalf("PatchItemOverlay replace readingRules: %v", err)
	}
	if len(replaced.ReadingRules) != 2 {
		t.Fatalf("replaced readingRules len = %d, want 2: %+v", len(replaced.ReadingRules), replaced.ReadingRules)
	}
	var hasKun, hasNanori, hasOn bool
	for _, rr := range replaced.ReadingRules {
		switch {
		case rr.ReadingType == entryoverlay.ReadingTypeKun && rr.Reading == "まな" && rr.Okurigana == "ぶ":
			hasKun = true
		case rr.ReadingType == entryoverlay.ReadingTypeNanori && rr.Reading == "のり":
			hasNanori = true
		case rr.ReadingType == entryoverlay.ReadingTypeOn:
			hasOn = true
		}
	}
	if !hasKun || !hasNanori || hasOn {
		t.Fatalf("expected [kun:まな.ぶ, nanori:のり] without on, got %+v", replaced.ReadingRules)
	}

	// Clearing readingRules with an empty slice removes all rules including nanori.
	cleared, err := f.svc.PatchItemOverlay(ctx, f.owner.principal, deck.ID, kPub, collections.PatchItemOverlayInput{
		HasReadingRules: true,
		ReadingRules:    []entryoverlay.ReadingKey{},
	})
	if err != nil {
		t.Fatalf("PatchItemOverlay clear readingRules: %v", err)
	}
	if len(cleared.ReadingRules) != 0 {
		t.Fatalf("expected empty readingRules after replace with [], got %+v", cleared.ReadingRules)
	}

	// Explicit null note clears note under RichDoc v1.
	clearedNote, err := f.svc.PatchItemOverlay(ctx, f.owner.principal, deck.ID, kPub, collections.PatchItemOverlayInput{
		HasNote:  true,
		NoteNull: true,
	})
	if err != nil {
		t.Fatalf("PatchItemOverlay clear note: %v", err)
	}
	if clearedNote.Note != nil {
		t.Fatalf("expected cleared note nil, got %+v", clearedNote.Note)
	}

	// Non-nullable overlay fields still reject explicit null with 422 validation.not_null.
	_, err = f.svc.PatchItemOverlay(ctx, f.owner.principal, deck.ID, kPub, collections.PatchItemOverlayInput{
		HasReadingRules:  true,
		ReadingRulesNull: true,
	})
	assertValidationCode(t, err, "validation.not_null")
}

func TestSmartVocabSuggestionsAndExternalKanji(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := setupFixture(t)

	kGakuID, kGakuPub := seedKanji(t, f.database, "学", "study", nil)
	seedKanjiReading(t, f.database, kGakuID, "on", "ガク", "", true, true, 0)
	seedKanjiReading(t, f.database, kGakuID, "kun", "まな", "ぶ", true, true, 1)

	kSeiID, kSeiPub := seedKanji(t, f.database, "生", "life", nil)
	kKouID, _ := seedKanji(t, f.database, "校", "school", nil)
	kEnID, _ := seedKanji(t, f.database, "園", "garden", nil)

	// 1. 学生 (deck scope: 学 + 生 in deck)
	_, vGakuseiPub := seedVocabRich(t, f.database, vocabSeed{
		displayForm:    "学生",
		primaryReading: "がくせい",
		isCommon:       true,
		freqRank:       50,
		glossEn:        "student",
		pos:            "n",
		primaryKanji:   []int64{kGakuID, kSeiID},
		furiganaJSON:   `[{"ruby":"学","rt":"がく"},{"ruby":"生","rt":"せい"}]`,
		alignments: []vocabAlignSeed{
			{kanjiID: kGakuID, charIndex: 0, readingKana: "がく", readingType: "on", inPrimaryPair: true},
		},
	})
	// 2. 学ぶ (deck scope: 学 only)
	_, vManabuPub := seedVocabRich(t, f.database, vocabSeed{
		displayForm:    "学ぶ",
		primaryReading: "まなぶ",
		isCommon:       true,
		freqRank:       100,
		glossEn:        "to learn",
		primaryKanji:   []int64{kGakuID},
		furiganaJSON:   `[{"ruby":"学","rt":"まな"},{"ruby":"ぶ"}]`,
		alignments: []vocabAlignSeed{
			{kanjiID: kGakuID, charIndex: 0, readingKana: "まな", okurigana: "ぶ", readingType: "kun", inPrimaryPair: true},
			// Non-primary alignment must NOT leak into suggestions/facets.
			{kanjiID: kGakuID, charIndex: 0, readingKana: "がっ", readingType: "on", inPrimaryPair: false},
		},
	})
	// 3. 学校 (needs 校 — in learned set, not in deck!)
	_, vGakkouPub := seedVocabRich(t, f.database, vocabSeed{
		displayForm:    "学校",
		primaryReading: "がっこう",
		isCommon:       true,
		freqRank:       20,
		glossEn:        "school",
		primaryKanji:   []int64{kGakuID, kKouID},
		alignments: []vocabAlignSeed{
			{kanjiID: kGakuID, charIndex: 0, readingKana: "がっ", isIrregular: true, inPrimaryPair: true},
		},
	})
	// 4. 学園 (needs 園 — only in all scope)
	_, vGakuenPub := seedVocabRich(t, f.database, vocabSeed{
		displayForm:    "学園",
		primaryReading: "がくえん",
		isCommon:       false,
		freqRank:       5000,
		glossEn:        "academy",
		primaryKanji:   []int64{kGakuID, kEnID},
		alignments: []vocabAlignSeed{
			{kanjiID: kGakuID, charIndex: 0, readingKana: "がく", readingType: "on", inPrimaryPair: true},
		},
	})
	// 5. Usually kana entry
	_, vKanaPub := seedVocabRich(t, f.database, vocabSeed{
		displayForm:    "学する",
		primaryReading: "がくする",
		isCommon:       false,
		usuallyKana:    true,
		freqRank:       9000,
		glossEn:        "study kana",
		primaryKanji:   []int64{kGakuID},
		alignments: []vocabAlignSeed{
			{kanjiID: kGakuID, charIndex: 0, readingKana: "がく", readingType: "on", inPrimaryPair: true},
		},
	})

	root, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Root"})
	if err != nil {
		t.Fatalf("Create root: %v", err)
	}
	ch1, err := f.svc.CreateChild(ctx, f.owner.principal, root.ID, collections.CreateChildInput{Title: "L1"})
	if err != nil {
		t.Fatalf("CreateChild ch1: %v", err)
	}
	ch2, err := f.svc.CreateChild(ctx, f.owner.principal, root.ID, collections.CreateChildInput{Title: "L2"})
	if err != nil {
		t.Fatalf("CreateChild ch2: %v", err)
	}
	if _, err := f.svc.AddItems(ctx, f.owner.principal, ch1.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{{EntryID: kSeiPub}},
	}); err != nil {
		t.Fatalf("AddItems ch1: %v", err)
	}
	if _, err := f.svc.AddItems(ctx, f.owner.principal, ch2.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{
			{EntryID: kGakuPub},
			{EntryID: vGakuseiPub, ParentEntryID: new(kGakuPub)},
		},
	}); err != nil {
		t.Fatalf("AddItems ch2: %v", err)
	}

	// Default noop provider: scope=learned falls back cleanly to deck.
	fb, err := f.svc.ListVocabSuggestions(ctx, f.owner.principal, ch2.ID, kGakuPub, collections.VocabSuggestionsFilter{
		Scope: collections.VocabScopeLearned,
	})
	if err != nil {
		t.Fatalf("ListVocabSuggestions fallback: %v", err)
	}
	if fb.ScopeMeta.LearnedScopeAvailable || fb.ScopeMeta.EffectiveScope != collections.VocabScopeDeck {
		t.Fatalf("unexpected fallback scopeMeta: %+v", fb.ScopeMeta)
	}
	if fb.Total != 2 {
		t.Fatalf("deck scope total = %d, want 2 (学生, 学ぶ)", fb.Total)
	}
	// Verify furigana + alreadyInDeck + attachedUnderKanjiId.
	if fb.Items[0].EntryID != vGakuseiPub || !fb.Items[0].AlreadyInDeck || fb.Items[0].AttachedUnderKanjiID == nil || *fb.Items[0].AttachedUnderKanjiID != kGakuPub {
		t.Fatalf("unexpected first deck suggestion: %+v", fb.Items[0])
	}
	if len(fb.Items[0].FuriganaSegments) != 2 || fb.Items[0].FuriganaSegments[0].Ruby != "がく" {
		t.Fatalf("unexpected furiganaSegments: %+v", fb.Items[0].FuriganaSegments)
	}
	// Facets show active anchor reading (ガク) and kun reading (まな.ぶ).
	var foundGakuFacet, foundManaFacet bool
	for _, rf := range fb.ReadingFacets {
		if rf.FilterValue == "がく" && rf.IsActiveInDeck && rf.MatchCount == 1 {
			foundGakuFacet = true
		}
		if rf.FilterValue == "まな.ぶ" && !rf.IsActiveInDeck && rf.MatchCount == 1 {
			foundManaFacet = true
		}
	}
	if !foundGakuFacet || !foundManaFacet {
		t.Fatalf("unexpected readingFacets: %+v", fb.ReadingFacets)
	}

	// Plug in mock LearnedKanjiProvider containing 校.
	svcLearned := collections.NewService(f.database, nil, collections.WithLearnedKanjiProvider(staticLearnedKanjiProvider{
		available: true,
		ids:       []int64{kKouID},
	}))
	lr, err := svcLearned.ListVocabSuggestions(ctx, f.owner.principal, ch2.ID, kGakuPub, collections.VocabSuggestionsFilter{
		Scope: collections.VocabScopeLearned,
		Limit: 2,
	})
	if err != nil {
		t.Fatalf("ListVocabSuggestions learned: %v", err)
	}
	if !lr.ScopeMeta.LearnedScopeAvailable || lr.ScopeMeta.EffectiveScope != collections.VocabScopeLearned || lr.ScopeMeta.ExternalLearnedKanjiCount != 1 {
		t.Fatalf("unexpected learned scopeMeta: %+v", lr.ScopeMeta)
	}
	if lr.Total != 3 || lr.Items[0].EntryID != vGakkouPub || lr.NextCursor == "" {
		t.Fatalf("unexpected learned page 1: total=%d first=%+v cursor=%q", lr.Total, lr.Items[0].EntryID, lr.NextCursor)
	}
	if len(lr.Items[0].MissingKanji) != 1 || lr.Items[0].MissingKanji[0].Literal != "校" || !lr.Items[0].MissingKanji[0].InLearnedSet {
		t.Fatalf("expected missingKanji=[校(learned)], got %+v", lr.Items[0].MissingKanji)
	}
	// Cursor page 2 returns remaining item.
	lr2, err := svcLearned.ListVocabSuggestions(ctx, f.owner.principal, ch2.ID, kGakuPub, collections.VocabSuggestionsFilter{
		Scope:  collections.VocabScopeLearned,
		Cursor: lr.NextCursor,
		Limit:  2,
	})
	if err != nil {
		t.Fatalf("ListVocabSuggestions learned page 2: %v", err)
	}
	if len(lr2.Items) != 1 || lr2.Items[0].EntryID != vManabuPub || lr2.NextCursor != "" {
		t.Fatalf("unexpected learned page 2: %+v", lr2.Items)
	}

	// Irregular reading filter in scope=all returns 学校, while facets remain unfiltered!
	irr, err := svcLearned.ListVocabSuggestions(ctx, f.owner.principal, ch2.ID, kGakuPub, collections.VocabSuggestionsFilter{
		Scope:   collections.VocabScopeAll,
		Reading: "irregular",
	})
	if err != nil {
		t.Fatalf("ListVocabSuggestions irregular: %v", err)
	}
	if irr.Total != 1 || irr.Items[0].EntryID != vGakkouPub {
		t.Fatalf("irregular total=%d items=%+v, want [学校]", irr.Total, irr.Items)
	}
	var hasIrregFacet bool
	for _, rf := range irr.ReadingFacets {
		if rf.FilterValue == "irregular" && rf.MatchCount == 1 {
			hasIrregFacet = true
		}
	}
	if !hasIrregFacet {
		t.Fatalf("missing irregular facet: %+v", irr.ReadingFacets)
	}

	// includeUsuallyKana=true exposes 学する.
	withKana, err := svcLearned.ListVocabSuggestions(ctx, f.owner.principal, ch2.ID, kGakuPub, collections.VocabSuggestionsFilter{
		Scope:              collections.VocabScopeAll,
		IncludeUsuallyKana: true,
	})
	if err != nil {
		t.Fatalf("ListVocabSuggestions includeUsuallyKana: %v", err)
	}
	if withKana.Total != 5 {
		t.Fatalf("withKana total = %d, want 5", withKana.Total)
	}

	// FTS query narrows to 学園.
	searched, err := svcLearned.ListVocabSuggestions(ctx, f.owner.principal, ch2.ID, kGakuPub, collections.VocabSuggestionsFilter{
		Scope: collections.VocabScopeAll,
		Query: "academy",
	})
	if err != nil {
		t.Fatalf("ListVocabSuggestions search: %v", err)
	}
	if searched.Total != 1 || searched.Items[0].EntryID != vGakuenPub {
		t.Fatalf("search total=%d items=%+v, want [学園]", searched.Total, searched.Items)
	}

	// External-kanji report detects 校 when 学校 is added without 校 (ignores usually_kana word).
	if _, err := f.svc.AddItems(ctx, f.owner.principal, ch2.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{
			{EntryID: vGakkouPub, ParentEntryID: new(kGakuPub)},
			{EntryID: vKanaPub},
		},
	}); err != nil {
		t.Fatalf("AddItems for external kanji: %v", err)
	}
	report, err := f.svc.GetExternalKanji(ctx, f.owner.principal, root.ID, "en", true)
	if err != nil {
		t.Fatalf("GetExternalKanji(subtree): %v", err)
	}
	if report.ExternalKanjiCount != 1 || report.AffectedVocabCount != 1 || report.Items[0].Character != "校" {
		t.Fatalf("unexpected external kanji report: %+v", report)
	}
	rootOnly, err := f.svc.GetExternalKanji(ctx, f.owner.principal, root.ID, "en", false)
	if err != nil {
		t.Fatalf("GetExternalKanji(root only): %v", err)
	}
	if rootOnly.ExternalKanjiCount != 0 {
		t.Fatalf("root only external kanji = %d, want 0", rootOnly.ExternalKanjiCount)
	}
}

func TestSlice2HTTPContract(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	var logBuf bytes.Buffer
	h, f := newHTTPTestEnv(t, &logBuf)

	kGakuID, kGakuPub := seedKanji(t, f.database, "学", "study", nil)
	seedKanjiReading(t, f.database, kGakuID, "on", "ガク", "", true, true, 0)
	kSeiID, kSeiPub := seedKanji(t, f.database, "生", "life", nil)
	_, vGakuseiPub := seedVocabRich(t, f.database, vocabSeed{
		displayForm:    "学生",
		primaryReading: "がくせい",
		isCommon:       true,
		freqRank:       50,
		glossEn:        "student",
		primaryKanji:   []int64{kGakuID, kSeiID},
		furiganaJSON:   `[{"ruby":"学","rt":"がく"},{"ruby":"生","rt":"せい"}]`,
		alignments: []vocabAlignSeed{
			{kanjiID: kGakuID, charIndex: 0, readingKana: "がく", readingType: "on", inPrimaryPair: true},
		},
	})

	deck, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "HTTP Slice 2"})
	if err != nil {
		t.Fatalf("Create deck: %v", err)
	}
	if _, err := f.svc.AddItems(ctx, f.owner.principal, deck.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{{EntryID: kGakuPub}},
	}); err != nil {
		t.Fatalf("AddItems: %v", err)
	}

	doJSON := func(method, path, token, body string) *httptest.ResponseRecorder {
		t.Helper()
		var req *http.Request
		if body != "" {
			req = httptest.NewRequest(method, path, strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
		} else {
			req = httptest.NewRequest(method, path, nil)
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, req)
		return rr
	}

	// GET /items explicitly includes "parentEntryId": null and overlaySummary.readingSelectionMode.
	rr := doJSON(http.MethodGet, fmt.Sprintf("/api/v1/collections/%s/items", deck.ID), "owner-tok", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET items status = %d: %s", rr.Code, rr.Body.String())
	}
	var rawList map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &rawList); err != nil {
		t.Fatalf("unmarshal list: %v", err)
	}
	firstItem := rawList["items"].([]any)[0].(map[string]any)
	if val, hasKey := firstItem["parentEntryId"]; !hasKey || val != nil {
		t.Fatalf("expected explicit parentEntryId: null, got hasKey=%v val=%v", hasKey, val)
	}
	ovSum := firstItem["overlaySummary"].(map[string]any)
	if ovSum["readingSelectionMode"] != "selected_only" {
		t.Fatalf("readingSelectionMode = %v, want selected_only", ovSum["readingSelectionMode"])
	}

	// PATCH /overlay updates readingSelectionMode to all_except_hidden cleanly.
	rr = doJSON(http.MethodPatch, fmt.Sprintf("/api/v1/collections/%s/items/%s/overlay", deck.ID, kGakuPub), "owner-tok", `{"readingSelectionMode":"all_except_hidden"}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("PATCH overlay status = %d: %s", rr.Code, rr.Body.String())
	}

	// Explicit HTTP JSON nulls on non-nullable PATCH /overlay fields are rejected with 422.
	for _, body := range []string{
		`{"readingSelectionMode":null}`,
		`{"readingRules":null}`,
		`{"customReadings":null}`,
	} {
		rr = doJSON(http.MethodPatch, fmt.Sprintf("/api/v1/collections/%s/items/%s/overlay", deck.ID, kGakuPub), "owner-tok", body)
		if rr.Code != http.StatusUnprocessableEntity {
			t.Fatalf("PATCH overlay %s status = %d: %s, want 422", body, rr.Code, rr.Body.String())
		}
		var errResp apiErrorResp
		if err := json.Unmarshal(rr.Body.Bytes(), &errResp); err != nil {
			t.Fatalf("unmarshal null err: %v", err)
		}
		var foundNotNull bool
		for _, iss := range errResp.Issues {
			if iss.Code == "validation.not_null" {
				foundNotNull = true
				break
			}
		}
		if !foundNotNull {
			t.Fatalf("PATCH overlay %s issues = %+v, want validation.not_null", body, errResp.Issues)
		}
	}

	// Share deck with viewer and verify PATCH /overlay authz: stranger 404, viewer 403.
	rr = doJSON(http.MethodPost, fmt.Sprintf("/api/v1/collections/%s/members", deck.ID), "owner-tok", `{"username":"mika","role":"viewer"}`)
	if rr.Code != http.StatusCreated {
		t.Fatalf("add viewer member status = %d: %s", rr.Code, rr.Body.String())
	}
	rr = doJSON(http.MethodPatch, fmt.Sprintf("/api/v1/collections/%s/items/%s/overlay", deck.ID, kGakuPub), "stranger-tok", `{"note":"nope"}`)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("stranger PATCH overlay = %d, want 404 concealment", rr.Code)
	}
	rr = doJSON(http.MethodPatch, fmt.Sprintf("/api/v1/collections/%s/items/%s/overlay", deck.ID, kGakuPub), "viewer-tok", `{"note":"nope"}`)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("viewer PATCH overlay = %d, want 403", rr.Code)
	}

	// Cross-deck parentEntryId on POST /items returns HTTP 422 collection.item.parent_not_in_collection.
	deck2, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{Title: "Other Deck"})
	if err != nil {
		t.Fatalf("Create deck2: %v", err)
	}
	if _, err := f.svc.AddItems(ctx, f.owner.principal, deck2.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{{EntryID: kSeiPub}},
	}); err != nil {
		t.Fatalf("AddItems deck2: %v", err)
	}
	crossDeckBody := fmt.Sprintf(`{"entries":[{"entryId":%q,"parentEntryId":%q}]}`, vGakuseiPub, kSeiPub)
	rr = doJSON(http.MethodPost, fmt.Sprintf("/api/v1/collections/%s/items", deck.ID), "owner-tok", crossDeckBody)
	if rr.Code != http.StatusUnprocessableEntity {
		t.Fatalf("cross-deck parentEntryId POST items = %d: %s, want 422", rr.Code, rr.Body.String())
	}
	var crossErr apiErrorResp
	if err := json.Unmarshal(rr.Body.Bytes(), &crossErr); err != nil {
		t.Fatalf("unmarshal cross-deck err: %v", err)
	}
	var foundCrossDeck bool
	for _, iss := range crossErr.Issues {
		if iss.Code == "collection.item.parent_not_in_collection" {
			foundCrossDeck = true
			break
		}
	}
	if !foundCrossDeck {
		t.Fatalf("cross-deck parentEntryId issues = %+v, want collection.item.parent_not_in_collection", crossErr.Issues)
	}

	// PATCH /overlay write rate limit returns 429 with Retry-After after 10 bursts.
	curDeck, err := f.svc.Create(ctx, f.curator.principal, collections.CreateInput{Title: "RL Overlay Deck"})
	if err != nil {
		t.Fatalf("Create curator deck: %v", err)
	}
	if _, err := f.svc.AddItems(ctx, f.curator.principal, curDeck.ID, collections.AddItemsInput{
		Entries: []collections.AddItemEntryInput{{EntryID: kGakuPub}},
	}); err != nil {
		t.Fatalf("AddItems curator deck: %v", err)
	}
	rlPath := fmt.Sprintf("/api/v1/collections/%s/items/%s/overlay", curDeck.ID, kGakuPub)
	for i := range 10 {
		rlRec := doHTTP(t, h, http.MethodPatch, rlPath, fmt.Sprintf(`{"note":"n%d"}`, i), "curator-tok", "198.51.100.77:1234")
		if rlRec.Code != http.StatusOK {
			t.Fatalf("curator PATCH overlay %d = %d: %s", i+1, rlRec.Code, rlRec.Body.String())
		}
	}
	rlLimited := doHTTP(t, h, http.MethodPatch, rlPath, `{"note":"n11"}`, "curator-tok", "198.51.100.77:1234")
	if rlLimited.Code != http.StatusTooManyRequests || rlLimited.Header().Get("Retry-After") == "" {
		t.Fatalf("11th PATCH overlay = (%d, Retry-After=%q), want 429 + Retry-After", rlLimited.Code, rlLimited.Header().Get("Retry-After"))
	}
	var rlErr apiErrorResp
	if err := json.Unmarshal(rlLimited.Body.Bytes(), &rlErr); err != nil {
		t.Fatalf("unmarshal 429 err: %v", err)
	}
	if rlErr.Code != "rate_limited" {
		t.Fatalf("429 code = %q, want rate_limited", rlErr.Code)
	}

	// GET /vocab-suggestions works for owner, returns 404 concealment for stranger, and 404 kanji.not_found for unknown entry.
	rr = doJSON(http.MethodGet, fmt.Sprintf("/api/v1/collections/%s/kanji/%s/vocab-suggestions?scope=all", deck.ID, kGakuPub), "owner-tok", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET vocab-suggestions status = %d: %s", rr.Code, rr.Body.String())
	}
	var sugResp struct {
		Total int `json:"total"`
		Items []struct {
			EntryID string `json:"entryId"`
		} `json:"items"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &sugResp); err != nil {
		t.Fatalf("unmarshal suggestions: %v", err)
	}
	if sugResp.Total != 1 || sugResp.Items[0].EntryID != vGakuseiPub {
		t.Fatalf("unexpected suggestions response: %+v", sugResp)
	}

	rr = doJSON(http.MethodGet, fmt.Sprintf("/api/v1/collections/%s/kanji/%s/vocab-suggestions?scope=all", deck.ID, kGakuPub), "stranger-tok", "")
	if rr.Code != http.StatusNotFound {
		t.Fatalf("stranger GET vocab-suggestions = %d, want 404 concealment", rr.Code)
	}

	rr = doJSON(http.MethodGet, fmt.Sprintf("/api/v1/collections/%s/kanji/%s/vocab-suggestions?scope=all", deck.ID, vGakuseiPub), "owner-tok", "")
	if rr.Code != http.StatusNotFound {
		t.Fatalf("non-kanji GET vocab-suggestions = %d, want 404 kanji.not_found", rr.Code)
	}
	var errResp apiErrorResp
	if err := json.Unmarshal(rr.Body.Bytes(), &errResp); err != nil {
		t.Fatalf("unmarshal err: %v", err)
	}
	if errResp.Code != "kanji.not_found" {
		t.Fatalf("error code = %q, want kanji.not_found", errResp.Code)
	}

	// GET /external-kanji returns 200 for owner and 404 for stranger.
	rr = doJSON(http.MethodGet, fmt.Sprintf("/api/v1/collections/%s/external-kanji", deck.ID), "owner-tok", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET external-kanji = %d: %s", rr.Code, rr.Body.String())
	}
	rr = doJSON(http.MethodGet, fmt.Sprintf("/api/v1/collections/%s/external-kanji", deck.ID), "stranger-tok", "")
	if rr.Code != http.StatusNotFound {
		t.Fatalf("stranger GET external-kanji = %d, want 404 concealment", rr.Code)
	}
}
