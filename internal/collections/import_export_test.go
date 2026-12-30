package collections_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/collections"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/internal/server"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

func equalEntryRef(a, b collections.DeckExportEntryRef) bool {
	return a.Kind == b.Kind &&
		a.Slug == b.Slug &&
		a.Character == b.Character &&
		a.DisplayForm == b.DisplayForm &&
		a.PrimaryReading == b.PrimaryReading &&
		maps.Equal(a.Sources, b.Sources)
}

func testFormattedDoc(t *testing.T, text string) *richtext.Document {
	t.Helper()
	raw, err := json.Marshal(map[string]any{
		"version": 1,
		"type":    "doc",
		"content": []any{
			map[string]any{
				"type": "paragraph",
				"content": []any{
					map[string]any{
						"type":  "text",
						"text":  text,
						"marks": []any{map[string]any{"type": "bold"}},
					},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("marshal richdoc: %v", err)
	}
	doc, err := richtext.ParseAndValidate(raw, richtext.LimitsNote)
	if err != nil {
		t.Fatalf("ParseAndValidate: %v", err)
	}
	return doc
}

func TestServiceExportNestedTreeAndOverlays(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := setupFixture(t)
	wq := f.database.WriteQueries()

	// Seed radical (with character), radical (without character), kanji, and two vocab entries.
	radFireID, radFirePub := seedRadical(t, f.database, "fire", "火", "Fire")
	_, radNoCharPub := seedRadical(t, f.database, "cliff-custom", "", "Cliff")
	kanjiBurnID, kanjiBurnPub := seedKanji(t, f.database, "焼", "burn", &radFireID)
	seedKanjiReading(t, f.database, kanjiBurnID, "on", "ショウ", "", true, true, 0)
	seedKanjiReading(t, f.database, kanjiBurnID, "kun", "や", "く", false, true, 1)
	if err := wq.InsertKanjiMeaningIgnore(ctx, sqlcgen.InsertKanjiMeaningIgnoreParams{
		KanjiID:   kanjiBurnID,
		Locale:    "en",
		Meaning:   "roast",
		IsPrimary: 0,
		SortOrder: 1,
	}); err != nil {
		t.Fatalf("InsertKanjiMeaningIgnore en: %v", err)
	}
	if err := wq.InsertKanjiMeaningIgnore(ctx, sqlcgen.InsertKanjiMeaningIgnoreParams{
		KanjiID:   kanjiBurnID,
		Locale:    "de",
		Meaning:   "brennen",
		IsPrimary: 1,
		SortOrder: 0,
	}); err != nil {
		t.Fatalf("InsertKanjiMeaningIgnore de: %v", err)
	}

	vocabWithSeqID, vocabWithSeqPub := seedVocabRich(t, f.database, vocabSeed{
		displayForm:    "焼く",
		primaryReading: "やく",
		glossEn:        "to burn",
		glossDe:        "brennen",
		primaryKanji:   []int64{kanjiBurnID},
	})
	if err := wq.UpsertLexiconEntrySource(ctx, sqlcgen.UpsertLexiconEntrySourceParams{
		SourceKey:  "jmdict",
		ExternalID: "1352520",
		EntryID:    vocabWithSeqID,
	}); err != nil {
		t.Fatalf("UpsertLexiconEntrySource jmdict: %v", err)
	}
	if err := wq.UpsertLexiconEntrySource(ctx, sqlcgen.UpsertLexiconEntrySourceParams{
		SourceKey:  "wadoku",
		ExternalID: "w-42",
		EntryID:    vocabWithSeqID,
	}); err != nil {
		t.Fatalf("UpsertLexiconEntrySource wadoku: %v", err)
	}

	_, vocabNoSeqPub := seedVocabRich(t, f.database, vocabSeed{
		displayForm:    "火事",
		primaryReading: "かじ",
		glossEn:        "fire",
		glossDe:        "Brand",
	})

	// Create root deck with en + de locales (primary de) and explicit defaults.
	incDirect := collections.IncludeComponentsDirect
	skipTrue := true
	primaryDe := "de"
	rootDesc := testFormattedDoc(t, "Root deck description")
	root, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{
		Title:       "Core Kanji",
		Description: rootDesc,
		Visibility:  authz.VisibilityPrivate,
		Settings: &collections.CreateSettingsInput{
			DefaultIncludeComponents: &incDirect,
			DefaultSkipEarlierItems:  &skipTrue,
			EnabledLocales:           []string{"en", "de"},
			PrimaryLocale:            &primaryDe,
		},
	})
	if err != nil {
		t.Fatalf("Create root: %v", err)
	}

	// Add items to root:
	// 1. Kanji 焼 with attached component 火 (role component) and attached vocab 焼く (role vocab)
	// 2. Radical cliff-custom (note-only overlay)
	// 3. Vocab 火事 (no overlay, no JMdict seq)
	incNone := collections.IncludeComponentsNone
	skipFalse := false
	roleComponent := collections.ParentRoleComponent
	roleVocab := collections.ParentRoleVocab
	if _, err := f.svc.AddItems(ctx, f.owner.principal, root.ID, collections.AddItemsInput{
		IncludeComponents: &incNone,
		SkipEarlierItems:  &skipFalse,
		Entries: []collections.AddItemEntryInput{
			{EntryID: kanjiBurnPub},
			{EntryID: radFirePub, ParentEntryID: &kanjiBurnPub, ParentRole: &roleComponent},
			{EntryID: vocabWithSeqPub, ParentEntryID: &kanjiBurnPub, ParentRole: &roleVocab},
			{EntryID: radNoCharPub, Note: testDoc(t, "Note-only radical")},
			{EntryID: vocabNoSeqPub},
		},
	}); err != nil {
		t.Fatalf("AddItems root: %v", err)
	}

	// Populate rich multi-locale overlay across all 5 overlay tables on 焼.
	kanjiNote := testFormattedDoc(t, "Watch okurigana")
	enMeaningMnem := testFormattedDoc(t, "Fire burns brightly")
	enReadingMnem := testDoc(t, "Show the flame")
	deMeaningMnem := testDoc(t, "Feuer brennt hell")
	if _, err := f.svc.PutItemOverlay(ctx, f.owner.principal, root.ID, kanjiBurnPub, entryoverlay.DeckOverlay{
		ReadingSelectionMode: entryoverlay.SelectionSelectedOnly,
		ReadingRules: []entryoverlay.ReadingKey{
			{ReadingType: entryoverlay.ReadingTypeKun, Reading: "や", Okurigana: "く"},
		},
		CustomReadings: []entryoverlay.CustomReading{
			{ReadingType: entryoverlay.ReadingTypeKun, Reading: "や", Okurigana: "ける", IsPrimary: true, SortOrder: 0},
		},
		Note: kanjiNote,
		Translations: map[string]entryoverlay.DeckLocaleOverlay{
			"en": {
				MeaningSelectionMode: entryoverlay.SelectionAllExceptHidden,
				MeaningRules:         []string{"roast"},
				Synonyms:             []string{"bake", "grill"},
				MeaningMnemonic:      enMeaningMnem,
				ReadingMnemonic:      enReadingMnem,
			},
			"de": {
				MeaningSelectionMode: entryoverlay.SelectionSelectedOnly,
				MeaningRules:         []string{"brennen"},
				Synonyms:             []string{"backen"},
				MeaningMnemonic:      deMeaningMnem,
			},
		},
	}); err != nil {
		t.Fatalf("PutItemOverlay kanji: %v", err)
	}

	// Put a note on attached vocab 焼く as well.
	if _, err := f.svc.PutItemOverlay(ctx, f.owner.principal, root.ID, vocabWithSeqPub, entryoverlay.DeckOverlay{
		Note: testDoc(t, "Transitive verb"),
	}); err != nil {
		t.Fatalf("PutItemOverlay attached vocab: %v", err)
	}

	// Insert a stale disabled-locale translation ("fr") directly in DB to verify enabled-locale filtering.
	rootRow, err := wq.GetCollectionByPublicID(ctx, root.ID)
	if err != nil {
		t.Fatalf("GetCollectionByPublicID: %v", err)
	}
	if err := wq.UpsertCollectionItemOverlayTranslation(ctx, sqlcgen.UpsertCollectionItemOverlayTranslationParams{
		CollectionID:         rootRow.ID,
		EntryID:              kanjiBurnID,
		Locale:               "fr",
		MeaningSelectionMode: string(entryoverlay.SelectionAllExceptHidden),
		MeaningMnemonic:      testDoc(t, "French mnemonic should be filtered").MarshalCanonical(),
		ReadingMnemonic:      "",
		CreatedAt:            1000,
		UpdatedAt:            1000,
	}); err != nil {
		t.Fatalf("UpsertCollectionItemOverlayTranslation fr: %v", err)
	}

	// Create two child decks + a grandchild, then reorder children so Child B comes before Child A.
	childAInc := collections.IncludeComponentsNone
	childASkip := false
	childA, err := f.svc.CreateChild(ctx, f.owner.principal, root.ID, collections.CreateChildInput{
		Title:       "Chapter A",
		Description: testDoc(t, "Has explicit setting overrides"),
		Settings: &collections.CreateSettingsInput{
			DefaultIncludeComponents: &childAInc,
			DefaultSkipEarlierItems:  &childASkip,
		},
	})
	if err != nil {
		t.Fatalf("CreateChild A: %v", err)
	}
	childB, err := f.svc.CreateChild(ctx, f.owner.principal, root.ID, collections.CreateChildInput{
		Title: "Chapter B",
	})
	if err != nil {
		t.Fatalf("CreateChild B: %v", err)
	}
	grandchild, err := f.svc.CreateChild(ctx, f.owner.principal, childA.ID, collections.CreateChildInput{
		Title: "Section A.1",
	})
	if err != nil {
		t.Fatalf("CreateChild grandchild: %v", err)
	}
	if _, err := f.svc.AddItems(ctx, f.owner.principal, grandchild.ID, collections.AddItemsInput{
		IncludeComponents: &incNone,
		SkipEarlierItems:  &skipFalse,
		Entries:           []collections.AddItemEntryInput{{EntryID: radFirePub}},
	}); err != nil {
		t.Fatalf("AddItems grandchild: %v", err)
	}
	if _, err := f.svc.ReorderChildren(ctx, f.owner.principal, root.ID, []string{childB.ID, childA.ID}); err != nil {
		t.Fatalf("ReorderChildren: %v", err)
	}

	// --- Export with includeNotes=true ---
	exp, err := f.svc.Export(ctx, f.owner.principal, root.ID, true)
	if err != nil {
		t.Fatalf("Export(includeNotes=true): %v", err)
	}

	if exp.Format != collections.DeckExportFormatV1 {
		t.Fatalf("Format = %q, want %q", exp.Format, collections.DeckExportFormatV1)
	}
	if exp.ExportedAt.IsZero() {
		t.Fatalf("ExportedAt is zero")
	}
	if exp.Deck.Title != "Core Kanji" {
		t.Fatalf("Deck.Title = %q, want Core Kanji", exp.Deck.Title)
	}
	if docText(exp.Deck.Description) != "Root deck description" {
		t.Fatalf("Deck.Description = %q, want Root deck description", docText(exp.Deck.Description))
	}
	if exp.Deck.Settings == nil {
		t.Fatalf("expected non-nil root settings")
	}
	if !slices.Equal(exp.Deck.Settings.EnabledLocales, []string{"de", "en"}) {
		t.Fatalf("EnabledLocales = %v, want [de en]", exp.Deck.Settings.EnabledLocales)
	}
	if exp.Deck.Settings.PrimaryLocale == nil || *exp.Deck.Settings.PrimaryLocale != "de" {
		t.Fatalf("PrimaryLocale = %v, want de", exp.Deck.Settings.PrimaryLocale)
	}
	if exp.Deck.Settings.DefaultIncludeComponents == nil || *exp.Deck.Settings.DefaultIncludeComponents != collections.IncludeComponentsDirect {
		t.Fatalf("DefaultIncludeComponents = %v, want direct", exp.Deck.Settings.DefaultIncludeComponents)
	}
	if exp.Deck.Settings.DefaultSkipEarlierItems == nil || !*exp.Deck.Settings.DefaultSkipEarlierItems {
		t.Fatalf("DefaultSkipEarlierItems = %v, want true", exp.Deck.Settings.DefaultSkipEarlierItems)
	}

	// Root items: 3 top-level items in exact sort_order; 2 attached under 焼.
	if len(exp.Deck.Items) != 3 {
		t.Fatalf("len(root.Items) = %d, want 3", len(exp.Deck.Items))
	}

	// Item 0: Kanji 焼
	it0 := exp.Deck.Items[0]
	if !equalEntryRef(it0.Entry, collections.DeckExportEntryRef{Kind: collections.EntryKindKanji, Character: "焼"}) {
		t.Fatalf("item[0].Entry = %+v", it0.Entry)
	}
	if it0.Overlay == nil {
		t.Fatalf("item[0].Overlay is nil")
	}
	if it0.Overlay.ReadingSelectionMode != entryoverlay.SelectionSelectedOnly {
		t.Fatalf("item[0].Overlay.ReadingSelectionMode = %q", it0.Overlay.ReadingSelectionMode)
	}
	if len(it0.Overlay.ReadingRules) != 1 || it0.Overlay.ReadingRules[0].Reading != "や" || it0.Overlay.ReadingRules[0].Okurigana != "く" {
		t.Fatalf("item[0].Overlay.ReadingRules = %+v", it0.Overlay.ReadingRules)
	}
	if len(it0.Overlay.CustomReadings) != 1 || it0.Overlay.CustomReadings[0].Okurigana != "ける" || !it0.Overlay.CustomReadings[0].IsPrimary {
		t.Fatalf("item[0].Overlay.CustomReadings = %+v", it0.Overlay.CustomReadings)
	}
	if docText(it0.Overlay.Note) != "Watch okurigana" {
		t.Fatalf("item[0].Overlay.Note = %q", docText(it0.Overlay.Note))
	}
	if _, hasFr := it0.Overlay.Translations["fr"]; hasFr {
		t.Fatalf("disabled locale 'fr' should not be exported")
	}
	if enTr, ok := it0.Overlay.Translations["en"]; !ok {
		t.Fatalf("missing 'en' translation overlay")
	} else {
		if !slices.Equal(enTr.MeaningRules, []string{"roast"}) {
			t.Fatalf("en.MeaningRules = %v, want [roast]", enTr.MeaningRules)
		}
		if !slices.Equal(enTr.Synonyms, []string{"bake", "grill"}) {
			t.Fatalf("en.Synonyms = %v, want [bake grill]", enTr.Synonyms)
		}
		if docText(enTr.MeaningMnemonic) != "Fire burns brightly" || docText(enTr.ReadingMnemonic) != "Show the flame" {
			t.Fatalf("en mnemonics mismatch: meaning=%q reading=%q", docText(enTr.MeaningMnemonic), docText(enTr.ReadingMnemonic))
		}
	}
	if deTr, ok := it0.Overlay.Translations["de"]; !ok {
		t.Fatalf("missing 'de' translation overlay")
	} else {
		if deTr.MeaningSelectionMode != entryoverlay.SelectionSelectedOnly {
			t.Fatalf("de.MeaningSelectionMode = %q", deTr.MeaningSelectionMode)
		}
		if !slices.Equal(deTr.MeaningRules, []string{"brennen"}) || !slices.Equal(deTr.Synonyms, []string{"backen"}) {
			t.Fatalf("de rules/synonyms mismatch: %+v", deTr)
		}
		if docText(deTr.MeaningMnemonic) != "Feuer brennt hell" {
			t.Fatalf("de.MeaningMnemonic = %q", docText(deTr.MeaningMnemonic))
		}
	}

	// Attached items under 焼 in exact sort_order: component 火 then vocab 焼く.
	if len(it0.AttachedItems) != 2 {
		t.Fatalf("len(item[0].AttachedItems) = %d, want 2", len(it0.AttachedItems))
	}
	if it0.AttachedItems[0].Role != collections.ParentRoleComponent ||
		!equalEntryRef(it0.AttachedItems[0].Entry, collections.DeckExportEntryRef{Kind: collections.EntryKindRadical, Slug: "fire", Character: "火"}) ||
		it0.AttachedItems[0].Overlay != nil {
		t.Fatalf("attached[0] = %+v", it0.AttachedItems[0])
	}
	if it0.AttachedItems[1].Role != collections.ParentRoleVocab ||
		!equalEntryRef(it0.AttachedItems[1].Entry, collections.DeckExportEntryRef{
			Kind:           collections.EntryKindVocab,
			DisplayForm:    "焼く",
			PrimaryReading: "やく",
			Sources:        map[string]string{"jmdict": "1352520", "wadoku": "w-42"},
		}) ||
		it0.AttachedItems[1].Overlay == nil || docText(it0.AttachedItems[1].Overlay.Note) != "Transitive verb" {
		t.Fatalf("attached[1] = %+v", it0.AttachedItems[1])
	}

	// Item 1: Radical without character (note-only overlay)
	it1 := exp.Deck.Items[1]
	if !equalEntryRef(it1.Entry, collections.DeckExportEntryRef{Kind: collections.EntryKindRadical, Slug: "cliff-custom"}) {
		t.Fatalf("item[1].Entry = %+v", it1.Entry)
	}
	if it1.Overlay == nil || docText(it1.Overlay.Note) != "Note-only radical" {
		t.Fatalf("item[1].Overlay = %+v", it1.Overlay)
	}

	// Item 2: Vocab without sources and without overlay
	it2 := exp.Deck.Items[2]
	if !equalEntryRef(it2.Entry, collections.DeckExportEntryRef{Kind: collections.EntryKindVocab, DisplayForm: "火事", PrimaryReading: "かじ"}) {
		t.Fatalf("item[2].Entry = %+v", it2.Entry)
	}
	if it2.Entry.Sources != nil {
		t.Fatalf("expected nil Sources on vocab without source rows, got %+v", it2.Entry.Sources)
	}
	if it2.Overlay != nil {
		t.Fatalf("expected nil overlay on plain vocab item, got %+v", it2.Overlay)
	}

	// Children order: Chapter B (no settings override) then Chapter A (explicit overrides + grandchild).
	if len(exp.Deck.Children) != 2 {
		t.Fatalf("len(root.Children) = %d, want 2", len(exp.Deck.Children))
	}
	if exp.Deck.Children[0].Title != "Chapter B" || exp.Deck.Children[0].Settings != nil {
		t.Fatalf("children[0] = title:%q settings:%+v, want Chapter B with nil settings", exp.Deck.Children[0].Title, exp.Deck.Children[0].Settings)
	}
	chA := exp.Deck.Children[1]
	if chA.Title != "Chapter A" || docText(chA.Description) != "Has explicit setting overrides" {
		t.Fatalf("children[1] = title:%q desc:%q", chA.Title, docText(chA.Description))
	}
	if chA.Settings == nil ||
		chA.Settings.DefaultIncludeComponents == nil || *chA.Settings.DefaultIncludeComponents != collections.IncludeComponentsNone ||
		chA.Settings.DefaultSkipEarlierItems == nil || *chA.Settings.DefaultSkipEarlierItems != false ||
		len(chA.Settings.EnabledLocales) != 0 || chA.Settings.PrimaryLocale != nil {
		t.Fatalf("children[1].Settings = %+v", chA.Settings)
	}
	if len(chA.Children) != 1 || chA.Children[0].Title != "Section A.1" || chA.Children[0].Settings != nil || len(chA.Children[0].Items) != 1 {
		t.Fatalf("grandchild = %+v", chA.Children)
	}

	// --- Export with includeNotes=false ---
	expNoNotes, err := f.svc.Export(ctx, f.owner.principal, root.ID, false)
	if err != nil {
		t.Fatalf("Export(includeNotes=false): %v", err)
	}
	// Kanji 焼 keeps its non-note overlay, but Note is nil.
	if expNoNotes.Deck.Items[0].Overlay == nil || expNoNotes.Deck.Items[0].Overlay.Note != nil {
		t.Fatalf("expected kanji overlay without note, got %+v", expNoNotes.Deck.Items[0].Overlay)
	}
	// Attached vocab 焼く only had a note -> Overlay is omitted (nil).
	if expNoNotes.Deck.Items[0].AttachedItems[1].Overlay != nil {
		t.Fatalf("expected nil overlay on attached vocab when includeNotes=false, got %+v", expNoNotes.Deck.Items[0].AttachedItems[1].Overlay)
	}
	// Note-only radical -> Overlay is omitted (nil).
	if expNoNotes.Deck.Items[1].Overlay != nil {
		t.Fatalf("expected nil overlay on note-only radical when includeNotes=false, got %+v", expNoNotes.Deck.Items[1].Overlay)
	}

	// --- Export child sub-deck directly ---
	// Child B has no explicit overrides, yet exported root carries effective locales from Root!
	expChildB, err := f.svc.Export(ctx, f.owner.principal, childB.ID, true)
	if err != nil {
		t.Fatalf("Export(childB): %v", err)
	}
	if expChildB.Deck.Title != "Chapter B" {
		t.Fatalf("childB.Title = %q", expChildB.Deck.Title)
	}
	if expChildB.Deck.Settings == nil {
		t.Fatalf("expected exported child root to carry effective locales")
	}
	if !slices.Equal(expChildB.Deck.Settings.EnabledLocales, []string{"de", "en"}) {
		t.Fatalf("childB EnabledLocales = %v, want [de en]", expChildB.Deck.Settings.EnabledLocales)
	}
	if expChildB.Deck.Settings.PrimaryLocale == nil || *expChildB.Deck.Settings.PrimaryLocale != "de" {
		t.Fatalf("childB PrimaryLocale = %v, want de", expChildB.Deck.Settings.PrimaryLocale)
	}
	if expChildB.Deck.Settings.DefaultIncludeComponents != nil || expChildB.Deck.Settings.DefaultSkipEarlierItems != nil {
		t.Fatalf("expected nil explicit overrides on childB export, got %+v", expChildB.Deck.Settings)
	}

	// Child A carries effective locales AND its explicit overrides + grandchild subtree.
	expChildA, err := f.svc.Export(ctx, f.owner.principal, childA.ID, true)
	if err != nil {
		t.Fatalf("Export(childA): %v", err)
	}
	if expChildA.Deck.Settings == nil ||
		!slices.Equal(expChildA.Deck.Settings.EnabledLocales, []string{"de", "en"}) ||
		expChildA.Deck.Settings.PrimaryLocale == nil || *expChildA.Deck.Settings.PrimaryLocale != "de" ||
		expChildA.Deck.Settings.DefaultIncludeComponents == nil || *expChildA.Deck.Settings.DefaultIncludeComponents != collections.IncludeComponentsNone ||
		expChildA.Deck.Settings.DefaultSkipEarlierItems == nil || *expChildA.Deck.Settings.DefaultSkipEarlierItems != false {
		t.Fatalf("childA exported settings = %+v", expChildA.Deck.Settings)
	}
	if len(expChildA.Deck.Children) != 1 || expChildA.Deck.Children[0].Title != "Section A.1" {
		t.Fatalf("childA exported children = %+v", expChildA.Deck.Children)
	}
}

func TestServiceExportAuthorizationAndConcealment(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := setupFixture(t)

	privateDeck, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{
		Title:      "Private Deck",
		Visibility: authz.VisibilityPrivate,
	})
	if err != nil {
		t.Fatalf("Create privateDeck: %v", err)
	}
	if _, err := f.svc.AddMember(ctx, f.owner.principal, privateDeck.ID, collections.AddMemberInput{
		Username: f.viewer.row.Username,
		Role:     string(authz.CollectionRoleViewer),
	}); err != nil {
		t.Fatalf("AddMember viewer: %v", err)
	}
	if _, err := f.svc.AddMember(ctx, f.owner.principal, privateDeck.ID, collections.AddMemberInput{
		Username: f.editor.row.Username,
		Role:     string(authz.CollectionRoleEditor),
	}); err != nil {
		t.Fatalf("AddMember editor: %v", err)
	}

	publishedDeck, err := f.svc.Create(ctx, f.curator.principal, collections.CreateInput{
		Title:      "Published Deck",
		Visibility: authz.VisibilityPublished,
	})
	if err != nil {
		t.Fatalf("Create publishedDeck: %v", err)
	}

	// Unauthenticated rejected.
	if _, err := f.svc.Export(ctx, authz.Anonymous(), privateDeck.ID, true); !errors.Is(err, authz.ErrUnauthenticated) {
		t.Fatalf("anonymous Export err = %v, want ErrUnauthenticated", err)
	}

	// Invalid ID rejected.
	if _, err := f.svc.Export(ctx, f.owner.principal, "not-a-valid-id!", true); !errors.Is(err, collections.ErrInvalidID) {
		t.Fatalf("invalid ID Export err = %v, want ErrInvalidID", err)
	}

	// Stranger cannot export private deck -> strict 404 concealment.
	if _, err := f.svc.Export(ctx, f.stranger.principal, privateDeck.ID, true); !errors.Is(err, authz.ErrNotFound) {
		t.Fatalf("stranger Export private err = %v, want ErrNotFound", err)
	}

	// Shared viewer and editor can export private deck.
	if exp, err := f.svc.Export(ctx, f.viewer.principal, privateDeck.ID, true); err != nil || exp.Deck.Title != "Private Deck" {
		t.Fatalf("viewer Export private = (%q, %v)", exp.Deck.Title, err)
	}
	if exp, err := f.svc.Export(ctx, f.editor.principal, privateDeck.ID, true); err != nil || exp.Deck.Title != "Private Deck" {
		t.Fatalf("editor Export private = (%q, %v)", exp.Deck.Title, err)
	}

	// Stranger can export published deck.
	if exp, err := f.svc.Export(ctx, f.stranger.principal, publishedDeck.ID, true); err != nil || exp.Deck.Title != "Published Deck" {
		t.Fatalf("stranger Export published = (%q, %v)", exp.Deck.Title, err)
	}
}

func TestHTTPExportCollection(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	var logBuf bytes.Buffer
	h, f := newHTTPTestEnv(t, &logBuf)

	_, radPub := seedRadical(t, f.database, "sun", "日", "Sun")
	_, kanjiPub := seedKanji(t, f.database, "日", "sun", nil)

	// 1. Standard deck with note & empty children -> verify JSON shape, Cache-Control, Content-Disposition.
	deck, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{
		Title:      "JLPT N5 Core",
		Visibility: authz.VisibilityPrivate,
	})
	if err != nil {
		t.Fatalf("Create deck: %v", err)
	}
	incNone := collections.IncludeComponentsNone
	skipFalse := false
	if _, err := f.svc.AddItems(ctx, f.owner.principal, deck.ID, collections.AddItemsInput{
		IncludeComponents: &incNone,
		SkipEarlierItems:  &skipFalse,
		Entries: []collections.AddItemEntryInput{
			{EntryID: radPub, Note: testDoc(t, "Radical note")},
			{EntryID: kanjiPub, Note: testDoc(t, "Sun note")},
		},
	}); err != nil {
		t.Fatalf("AddItems: %v", err)
	}

	rec := doHTTP(t, h, http.MethodGet, "/api/v1/collections/"+deck.ID+"/export", "", "owner-tok", "127.0.0.1:1234")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET export status = %d, want 200 (body: %s)", rec.Code, rec.Body.String())
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "private, no-store" {
		t.Fatalf("Cache-Control = %q, want private, no-store", cc)
	}
	wantCD := `attachment; filename="JLPT-N5-Core.momiji-deck.json"; filename*=UTF-8''JLPT%20N5%20Core.momiji-deck.json`
	if cd := rec.Header().Get("Content-Disposition"); cd != wantCD {
		t.Fatalf("Content-Disposition = %q, want %q", cd, wantCD)
	}

	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("unmarshal export JSON: %v", err)
	}
	if payload["format"] != collections.DeckExportFormatV1 {
		t.Fatalf("format = %v, want %s", payload["format"], collections.DeckExportFormatV1)
	}
	if payload["exportedAt"] == "" {
		t.Fatalf("expected non-empty exportedAt")
	}
	deckObj, ok := payload["deck"].(map[string]any)
	if !ok {
		t.Fatalf("deck missing or not object: %v", payload["deck"])
	}
	if _, hasDesc := deckObj["description"]; hasDesc {
		t.Fatalf("expected empty description to be omitted from JSON")
	}
	children, ok := deckObj["children"].([]any)
	if !ok || len(children) != 0 {
		t.Fatalf("expected non-null empty children array, got %#v", deckObj["children"])
	}
	items, ok := deckObj["items"].([]any)
	if !ok || len(items) != 2 {
		t.Fatalf("expected 2 items, got %#v", deckObj["items"])
	}
	item0 := items[0].(map[string]any)
	if _, hasOverlay := item0["overlay"]; !hasOverlay {
		t.Fatalf("expected overlay on radical when includeNotes defaults to true")
	}

	// 2. includeNotes=false omits note-only overlay cleanly while keeping non-default readingSelectionMode on kanji.
	recNoNotes := doHTTP(t, h, http.MethodGet, "/api/v1/collections/"+deck.ID+"/export?includeNotes=false", "", "owner-tok", "127.0.0.1:1234")
	if recNoNotes.Code != http.StatusOK {
		t.Fatalf("GET export?includeNotes=false status = %d, want 200", recNoNotes.Code)
	}
	var payloadNoNotes map[string]any
	if err := json.Unmarshal(recNoNotes.Body.Bytes(), &payloadNoNotes); err != nil {
		t.Fatalf("unmarshal export no-notes JSON: %v", err)
	}
	itemsNoNotes := payloadNoNotes["deck"].(map[string]any)["items"].([]any)
	item0NoNotes := itemsNoNotes[0].(map[string]any)
	if _, hasOverlay := item0NoNotes["overlay"]; hasOverlay {
		t.Fatalf("expected note-only radical overlay to be omitted when includeNotes=false, got %#v", item0NoNotes["overlay"])
	}
	item1NoNotes := itemsNoNotes[1].(map[string]any)
	item1Overlay, ok := item1NoNotes["overlay"].(map[string]any)
	if !ok {
		t.Fatalf("expected kanji overlay with readingSelectionMode to remain, got %#v", item1NoNotes["overlay"])
	}
	if _, hasNote := item1Overlay["note"]; hasNote {
		t.Fatalf("expected kanji note to be omitted when includeNotes=false, got %#v", item1Overlay["note"])
	}

	// 3. Japanese title & special/dangerous characters sanitize Content-Disposition safely.
	jpDeck, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{
		Title:      "日本語デッキ",
		Visibility: authz.VisibilityPrivate,
	})
	if err != nil {
		t.Fatalf("Create jpDeck: %v", err)
	}
	recJP := doHTTP(t, h, http.MethodGet, "/api/v1/collections/"+jpDeck.ID+"/export", "", "owner-tok", "127.0.0.1:1234")
	if recJP.Code != http.StatusOK {
		t.Fatalf("GET jpDeck export status = %d, want 200", recJP.Code)
	}
	cdJP := recJP.Header().Get("Content-Disposition")
	if !strings.Contains(cdJP, `filename="deck.momiji-deck.json"`) {
		t.Fatalf("expected ASCII fallback filename=\"deck.momiji-deck.json\" in %q", cdJP)
	}
	wantJPStar := "filename*=UTF-8''" + url.PathEscape("日本語デッキ.momiji-deck.json")
	if !strings.Contains(cdJP, wantJPStar) {
		t.Fatalf("Content-Disposition = %q, want to contain %q", cdJP, wantJPStar)
	}

	specialDeck, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{
		Title:      `../../bad"dir/sub\name;:*?<>|`,
		Visibility: authz.VisibilityPrivate,
	})
	if err != nil {
		t.Fatalf("Create specialDeck: %v", err)
	}
	recSpecial := doHTTP(t, h, http.MethodGet, "/api/v1/collections/"+specialDeck.ID+"/export", "", "owner-tok", "127.0.0.1:1234")
	if recSpecial.Code != http.StatusOK {
		t.Fatalf("GET specialDeck export status = %d, want 200", recSpecial.Code)
	}
	cdSpecial := recSpecial.Header().Get("Content-Disposition")
	if strings.ContainsAny(cdSpecial, "\r\n/\\") {
		t.Fatalf("Content-Disposition contains forbidden chars: %q", cdSpecial)
	}
	if strings.Count(cdSpecial, `"`) != 2 {
		t.Fatalf("Content-Disposition has unexpected quote count (%d): %q", strings.Count(cdSpecial, `"`), cdSpecial)
	}
	if !strings.Contains(cdSpecial, `filename="bad-dir-sub-name.momiji-deck.json"`) {
		t.Fatalf("Content-Disposition ASCII fallback unexpected: %q", cdSpecial)
	}

	// 4. Unauthorized stranger receives strict 404 concealment.
	rec404 := doHTTP(t, h, http.MethodGet, "/api/v1/collections/"+deck.ID+"/export", "", "stranger-tok", "127.0.0.1:1234")
	if rec404.Code != http.StatusNotFound {
		t.Fatalf("stranger GET export status = %d, want 404 (body: %s)", rec404.Code, rec404.Body.String())
	}
	var errResp apiErrorResp
	if err := json.Unmarshal(rec404.Body.Bytes(), &errResp); err != nil {
		t.Fatalf("unmarshal 404: %v", err)
	}
	if errResp.Code != "collection.not_found" {
		t.Fatalf("404 code = %q, want collection.not_found", errResp.Code)
	}

	// 5. Unauthenticated receives 401.
	rec401 := doHTTP(t, h, http.MethodGet, "/api/v1/collections/"+deck.ID+"/export", "", "", "127.0.0.1:1234")
	if rec401.Code != http.StatusUnauthorized {
		t.Fatalf("unauth GET export status = %d, want 401", rec401.Code)
	}
}

type seededImportLexicon struct {
	radFireID       int64
	radFirePub      string
	radNoCharPub    string
	kanjiBurnID     int64
	kanjiBurnPub    string
	vocabWithSrcID  int64
	vocabWithSrcPub string
	vocabNoSrcPub   string
}

func seedImportLexicon(t *testing.T, database *db.DB) seededImportLexicon {
	t.Helper()
	ctx := t.Context()
	wq := database.WriteQueries()

	radFireID, radFirePub := seedRadical(t, database, "fire", "火", "Fire")
	_, radNoCharPub := seedRadical(t, database, "cliff-custom", "", "Cliff")
	kanjiBurnID, kanjiBurnPub := seedKanji(t, database, "焼", "burn", &radFireID)
	seedKanjiReading(t, database, kanjiBurnID, "on", "ショウ", "", true, true, 0)
	seedKanjiReading(t, database, kanjiBurnID, "kun", "や", "く", false, true, 1)
	if err := wq.InsertKanjiMeaningIgnore(ctx, sqlcgen.InsertKanjiMeaningIgnoreParams{
		KanjiID:   kanjiBurnID,
		Locale:    "en",
		Meaning:   "roast",
		IsPrimary: 0,
		SortOrder: 1,
	}); err != nil {
		t.Fatalf("InsertKanjiMeaningIgnore en: %v", err)
	}
	if err := wq.InsertKanjiMeaningIgnore(ctx, sqlcgen.InsertKanjiMeaningIgnoreParams{
		KanjiID:   kanjiBurnID,
		Locale:    "de",
		Meaning:   "brennen",
		IsPrimary: 1,
		SortOrder: 0,
	}); err != nil {
		t.Fatalf("InsertKanjiMeaningIgnore de: %v", err)
	}

	vocabWithSrcID, vocabWithSrcPub := seedVocabRich(t, database, vocabSeed{
		displayForm:    "焼く",
		primaryReading: "やく",
		glossEn:        "to burn",
		glossDe:        "brennen",
		primaryKanji:   []int64{kanjiBurnID},
	})
	if err := wq.UpsertLexiconEntrySource(ctx, sqlcgen.UpsertLexiconEntrySourceParams{
		SourceKey:  "dict_a",
		ExternalID: "1352520",
		EntryID:    vocabWithSrcID,
	}); err != nil {
		t.Fatalf("UpsertLexiconEntrySource dict_a: %v", err)
	}
	if err := wq.UpsertLexiconEntrySource(ctx, sqlcgen.UpsertLexiconEntrySourceParams{
		SourceKey:  "dict_b",
		ExternalID: "w-42",
		EntryID:    vocabWithSrcID,
	}); err != nil {
		t.Fatalf("UpsertLexiconEntrySource dict_b: %v", err)
	}

	_, vocabNoSrcPub := seedVocabRich(t, database, vocabSeed{
		displayForm:    "火事",
		primaryReading: "かじ",
		glossEn:        "fire",
		glossDe:        "Brand",
	})

	return seededImportLexicon{
		radFireID:       radFireID,
		radFirePub:      radFirePub,
		radNoCharPub:    radNoCharPub,
		kanjiBurnID:     kanjiBurnID,
		kanjiBurnPub:    kanjiBurnPub,
		vocabWithSrcID:  vocabWithSrcID,
		vocabWithSrcPub: vocabWithSrcPub,
		vocabNoSrcPub:   vocabNoSrcPub,
	}
}

func TestServiceExportImportCrossDBRoundTrip(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	// DB A: source instance
	fA := setupFixture(t)
	lexA := seedImportLexicon(t, fA.database)

	// DB B: completely separate destination instance with different random public_ids
	fB := setupFixture(t)
	_ = seedImportLexicon(t, fB.database)

	incDirect := collections.IncludeComponentsDirect
	skipTrue := true
	primaryDe := "de"
	rootA, err := fA.svc.Create(ctx, fA.owner.principal, collections.CreateInput{
		Title:       "Roundtrip Master Deck",
		Description: testFormattedDoc(t, "Rich formatted root description"),
		Visibility:  authz.VisibilityPrivate,
		Settings: &collections.CreateSettingsInput{
			DefaultIncludeComponents: &incDirect,
			DefaultSkipEarlierItems:  &skipTrue,
			EnabledLocales:           []string{"en", "de"},
			PrimaryLocale:            &primaryDe,
		},
	})
	if err != nil {
		t.Fatalf("Create rootA: %v", err)
	}

	incNone := collections.IncludeComponentsNone
	skipFalse := false
	roleComponent := collections.ParentRoleComponent
	roleVocab := collections.ParentRoleVocab
	if _, err := fA.svc.AddItems(ctx, fA.owner.principal, rootA.ID, collections.AddItemsInput{
		IncludeComponents: &incNone,
		SkipEarlierItems:  &skipFalse,
		Entries: []collections.AddItemEntryInput{
			{EntryID: lexA.kanjiBurnPub},
			{EntryID: lexA.radFirePub, ParentEntryID: &lexA.kanjiBurnPub, ParentRole: &roleComponent},
			{EntryID: lexA.vocabWithSrcPub, ParentEntryID: &lexA.kanjiBurnPub, ParentRole: &roleVocab},
			{EntryID: lexA.radNoCharPub, Note: testDoc(t, "Cliff radical note")},
			{EntryID: lexA.vocabNoSrcPub},
		},
	}); err != nil {
		t.Fatalf("AddItems rootA: %v", err)
	}

	if _, err := fA.svc.PutItemOverlay(ctx, fA.owner.principal, rootA.ID, lexA.kanjiBurnPub, entryoverlay.DeckOverlay{
		ReadingSelectionMode: entryoverlay.SelectionSelectedOnly,
		ReadingRules: []entryoverlay.ReadingKey{
			{ReadingType: entryoverlay.ReadingTypeKun, Reading: "や", Okurigana: "く"},
		},
		CustomReadings: []entryoverlay.CustomReading{
			{ReadingType: entryoverlay.ReadingTypeKun, Reading: "や", Okurigana: "ける", IsPrimary: true, SortOrder: 0},
		},
		Note: testFormattedDoc(t, "Watch okurigana"),
		Translations: map[string]entryoverlay.DeckLocaleOverlay{
			"en": {
				MeaningSelectionMode: entryoverlay.SelectionAllExceptHidden,
				MeaningRules:         []string{"roast"},
				Synonyms:             []string{"bake", "grill"},
				MeaningMnemonic:      testFormattedDoc(t, "Fire burns brightly"),
				ReadingMnemonic:      testDoc(t, "Show the flame"),
			},
			"de": {
				MeaningSelectionMode: entryoverlay.SelectionSelectedOnly,
				MeaningRules:         []string{"brennen"},
				Synonyms:             []string{"backen"},
				MeaningMnemonic:      testDoc(t, "Feuer brennt hell"),
			},
		},
	}); err != nil {
		t.Fatalf("PutItemOverlay kanjiBurn: %v", err)
	}
	if _, err := fA.svc.PutItemOverlay(ctx, fA.owner.principal, rootA.ID, lexA.vocabWithSrcPub, entryoverlay.DeckOverlay{
		Note: testDoc(t, "Transitive verb"),
	}); err != nil {
		t.Fatalf("PutItemOverlay vocabWithSrc: %v", err)
	}

	childA, err := fA.svc.CreateChild(ctx, fA.owner.principal, rootA.ID, collections.CreateChildInput{
		Title:       "Chapter 1",
		Description: testDoc(t, "Chapter 1 desc"),
		Settings: &collections.CreateSettingsInput{
			DefaultIncludeComponents: &incNone,
			DefaultSkipEarlierItems:  &skipFalse,
		},
	})
	if err != nil {
		t.Fatalf("CreateChild childA: %v", err)
	}
	grandA, err := fA.svc.CreateChild(ctx, fA.owner.principal, childA.ID, collections.CreateChildInput{
		Title: "Section 1.1",
	})
	if err != nil {
		t.Fatalf("CreateChild grandA: %v", err)
	}
	if _, err := fA.svc.AddItems(ctx, fA.owner.principal, grandA.ID, collections.AddItemsInput{
		IncludeComponents: &incNone,
		SkipEarlierItems:  &skipFalse,
		Entries:           []collections.AddItemEntryInput{{EntryID: lexA.radFirePub}},
	}); err != nil {
		t.Fatalf("AddItems grandA: %v", err)
	}

	// Export from DB A
	exportedA, err := fA.svc.Export(ctx, fA.owner.principal, rootA.ID, true)
	if err != nil {
		t.Fatalf("Export DB A: %v", err)
	}

	// Import into separate DB B
	importedB, err := fB.svc.Import(ctx, fB.owner.principal, collections.DeckImportInput{
		IncludeNotes:          true,
		UnresolvedEntryPolicy: collections.UnresolvedEntryPolicyFail,
		Payload:               exportedA,
	})
	if err != nil {
		t.Fatalf("Import DB B: %v", err)
	}
	if importedB.DeckCount != 3 || importedB.ImportedItemCount != 6 || importedB.SkippedDuplicateCount != 0 {
		t.Fatalf("unexpected import counts: decks=%d items=%d dups=%d", importedB.DeckCount, importedB.ImportedItemCount, importedB.SkippedDuplicateCount)
	}
	if len(importedB.UnresolvedItems) != 0 || len(importedB.Warnings) != 0 {
		t.Fatalf("expected clean round-trip, unresolved=%+v warnings=%+v", importedB.UnresolvedItems, importedB.Warnings)
	}

	// Re-export from DB B and verify exact structural and content equality with DB A's export.
	exportedB, err := fB.svc.Export(ctx, fB.owner.principal, importedB.Collection.ID, true)
	if err != nil {
		t.Fatalf("Export DB B: %v", err)
	}
	if !reflect.DeepEqual(exportedA.Deck, exportedB.Deck) {
		t.Fatalf("cross-DB round-trip mismatch:\nA: %#v\nB: %#v", exportedA.Deck, exportedB.Deck)
	}
}

func TestHTTPImportMinimalAndNaturalKeys(t *testing.T) {
	t.Parallel()
	h, f := newHTTPTestEnv(t, nil)
	wq := f.database.WriteQueries()
	ctx := t.Context()

	_, _ = seedRadical(t, f.database, "water", "水", "Water")
	kanjiGoID, _ := seedKanji(t, f.database, "行", "go", nil)
	v1ID, _ := seedVocabRich(t, f.database, vocabSeed{
		displayForm:    "行く",
		primaryReading: "いく",
		glossEn:        "to go",
		primaryKanji:   []int64{kanjiGoID},
	})
	v2ID, _ := seedVocabRich(t, f.database, vocabSeed{
		displayForm:    "行く",
		primaryReading: "ゆく",
		glossEn:        "to go (literary)",
	})
	// Attach conflicting dictionary sources to two different vocab entries.
	if err := wq.UpsertLexiconEntrySource(ctx, sqlcgen.UpsertLexiconEntrySourceParams{
		SourceKey:  "dict_one",
		ExternalID: "101",
		EntryID:    v1ID,
	}); err != nil {
		t.Fatalf("UpsertLexiconEntrySource dict_one: %v", err)
	}
	if err := wq.UpsertLexiconEntrySource(ctx, sqlcgen.UpsertLexiconEntrySourceParams{
		SourceKey:  "dict_two",
		ExternalID: "202",
		EntryID:    v2ID,
	}); err != nil {
		t.Fatalf("UpsertLexiconEntrySource dict_two: %v", err)
	}

	// Minimal hand-authored JSON: plain-string description/note, radical by character,
	// vocab by (displayForm, primaryReading), ambiguous vocab without reading, conflicting sources, unsupported kind.
	rawBody := `{
		"payload": {
			"format": "momiji.deck.v1",
			"deck": {
				"title": "Hand-Authored Deck",
				"description": "Plain string description",
				"items": [
					{
						"entry": { "kind": "radical", "character": "水" },
						"overlay": { "note": "Plain string note" }
					},
					{
						"entry": { "kind": "kanji", "character": "行" },
						"attachedItems": [
							{
								"entry": { "kind": "vocab", "displayForm": "行く", "primaryReading": "いく" }
							}
						]
					},
					{
						"entry": { "kind": "vocab", "displayForm": "行く" }
					},
					{
						"entry": { "kind": "vocab", "displayForm": "行く", "sources": { "dict_one": "101", "dict_two": "202" } }
					},
					{
						"entry": { "kind": "grammar", "slug": "te-form" }
					}
				]
			}
		}
	}`

	rec := doHTTP(t, h, http.MethodPost, "/api/v1/collections/import", rawBody, "owner-tok", "127.0.0.1:1234")
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /import status = %d, want 201 (body: %s)", rec.Code, rec.Body.String())
	}

	var resp struct {
		Collection struct {
			ID          string `json:"id"`
			Title       string `json:"title"`
			Description any    `json:"description"`
		} `json:"collection"`
		DeckCount             int `json:"deckCount"`
		ImportedItemCount     int `json:"importedItemCount"`
		SkippedDuplicateCount int `json:"skippedDuplicateCount"`
		UnresolvedItems       []struct {
			DeckPath string `json:"deckPath"`
			Kind     string `json:"kind"`
			Key      string `json:"key"`
			Reason   string `json:"reason"`
		} `json:"unresolvedItems"`
		Warnings []any `json:"warnings"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal import response: %v", err)
	}
	if loc := rec.Header().Get("Location"); loc != "/api/v1/collections/"+resp.Collection.ID {
		t.Fatalf("Location = %q, want /api/v1/collections/%s", loc, resp.Collection.ID)
	}
	if resp.DeckCount != 1 || resp.ImportedItemCount != 3 || resp.SkippedDuplicateCount != 0 {
		t.Fatalf("counts = decks:%d items:%d dups:%d, want 1/3/0", resp.DeckCount, resp.ImportedItemCount, resp.SkippedDuplicateCount)
	}
	if len(resp.UnresolvedItems) != 3 {
		t.Fatalf("len(UnresolvedItems) = %d, want 3 (%+v)", len(resp.UnresolvedItems), resp.UnresolvedItems)
	}
	if resp.UnresolvedItems[0].Reason != string(collections.UnresolvedReasonAmbiguous) || resp.UnresolvedItems[0].Key != "行く" {
		t.Fatalf("unresolved[0] = %+v, want ambiguous 行く", resp.UnresolvedItems[0])
	}
	if resp.UnresolvedItems[1].Reason != string(collections.UnresolvedReasonAmbiguous) {
		t.Fatalf("unresolved[1] = %+v, want ambiguous conflicting sources", resp.UnresolvedItems[1])
	}
	if resp.UnresolvedItems[2].Reason != string(collections.UnresolvedReasonUnsupportedKind) || resp.UnresolvedItems[2].Kind != "grammar" {
		t.Fatalf("unresolved[2] = %+v, want unsupported_kind grammar", resp.UnresolvedItems[2])
	}

	// Verify exported deck preserved plain-string description and note as RichDoc.
	exp, err := f.svc.Export(ctx, f.owner.principal, resp.Collection.ID, true)
	if err != nil {
		t.Fatalf("Export imported deck: %v", err)
	}
	if docText(exp.Deck.Description) != "Plain string description" {
		t.Fatalf("Description = %q", docText(exp.Deck.Description))
	}
	if len(exp.Deck.Items) != 2 || docText(exp.Deck.Items[0].Overlay.Note) != "Plain string note" {
		t.Fatalf("unexpected imported items: %+v", exp.Deck.Items)
	}
	if len(exp.Deck.Items[1].AttachedItems) != 1 || exp.Deck.Items[1].AttachedItems[0].Role != collections.ParentRoleVocab {
		t.Fatalf("expected attached vocab under 行, got %+v", exp.Deck.Items[1].AttachedItems)
	}
}

func TestServiceImportChildLocaleInheritance(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := setupFixture(t)
	_ = seedImportLexicon(t, f.database)

	// Parent deck only has "en" enabled.
	primaryEn := "en"
	parent, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{
		Title:      "English Parent",
		Visibility: authz.VisibilityPrivate,
		Settings: &collections.CreateSettingsInput{
			EnabledLocales: []string{"en"},
			PrimaryLocale:  &primaryEn,
		},
	})
	if err != nil {
		t.Fatalf("Create parent: %v", err)
	}

	skipFalse := false
	primaryDe := "de"
	res, err := f.svc.Import(ctx, f.owner.principal, collections.DeckImportInput{
		ParentID:              &parent.ID,
		IncludeNotes:          true,
		UnresolvedEntryPolicy: collections.UnresolvedEntryPolicySkip,
		Payload: collections.DeckExport{
			Format: collections.DeckExportFormatV1,
			Deck: collections.DeckExportNode{
				Title: "Bilingual Subdeck",
				Settings: &collections.CollectionSettings{
					DefaultSkipEarlierItems: &skipFalse,
					EnabledLocales:          []string{"en", "de"},
					PrimaryLocale:           &primaryDe,
				},
				Items: []collections.DeckExportItem{
					{
						Entry: collections.DeckExportEntryRef{Kind: collections.EntryKindKanji, Character: "焼"},
						Overlay: &entryoverlay.DeckOverlay{
							Translations: map[string]entryoverlay.DeckLocaleOverlay{
								"en": {Synonyms: []string{"scorch"}},
								"de": {Synonyms: []string{"verbrennen"}},
							},
						},
					},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("child Import: %v", err)
	}
	if res.Collection.ParentID == nil || *res.Collection.ParentID != parent.ID {
		t.Fatalf("ParentID = %v, want %s", res.Collection.ParentID, parent.ID)
	}
	if !slices.Equal(res.Collection.EffectiveSettings.EnabledLocales, []string{"en"}) {
		t.Fatalf("EffectiveSettings.EnabledLocales = %v, want [en]", res.Collection.EffectiveSettings.EnabledLocales)
	}
	if res.Collection.Settings.DefaultSkipEarlierItems == nil || *res.Collection.Settings.DefaultSkipEarlierItems != false {
		t.Fatalf("child explicit override DefaultSkipEarlierItems lost: %+v", res.Collection.Settings)
	}
	if len(res.Warnings) != 1 ||
		res.Warnings[0].Code != collections.ImportWarningOverlayLocaleDropped ||
		res.Warnings[0].Detail != "de" {
		t.Fatalf("Warnings = %+v, want single overlay_locale_dropped for de", res.Warnings)
	}
}

func TestServiceImportUnresolvedPolicies(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := setupFixture(t)
	_ = seedImportLexicon(t, f.database)

	payload := collections.DeckExport{
		Format: collections.DeckExportFormatV1,
		Deck: collections.DeckExportNode{
			Title: "Partial Resolution Deck",
			Items: []collections.DeckExportItem{
				{
					Entry: collections.DeckExportEntryRef{Kind: collections.EntryKindKanji, Character: "龍"}, // missing
					AttachedItems: []collections.DeckExportAttachedItem{
						{
							Role:  collections.ParentRoleComponent,
							Entry: collections.DeckExportEntryRef{Kind: collections.EntryKindRadical, Slug: "fire"}, // exists
						},
						{
							Role:  collections.ParentRoleVocab,
							Entry: collections.DeckExportEntryRef{Kind: collections.EntryKindVocab, DisplayForm: "存在しない語"}, // missing
						},
					},
				},
			},
		},
	}

	// 1. "fail" mode rejects with ValidationError and rolls back completely.
	_, err := f.svc.Import(ctx, f.owner.principal, collections.DeckImportInput{
		IncludeNotes:          true,
		UnresolvedEntryPolicy: collections.UnresolvedEntryPolicyFail,
		Payload:               payload,
	})
	valErr, ok := errors.AsType[*collections.ValidationError](err)
	if !ok {
		t.Fatalf("fail mode err = %v, want *ValidationError", err)
	}
	if len(valErr.Issues) != 2 || valErr.Issues[0].Code != "collection.import.entry_unresolved" {
		t.Fatalf("fail mode issues = %+v", valErr.Issues)
	}
	listed, err := f.svc.List(ctx, f.owner.principal, collections.ListFilter{Scope: collections.ScopeMine})
	if err != nil {
		t.Fatalf("List mine after rollback: %v", err)
	}
	if listed.Total != 0 {
		t.Fatalf("expected 0 collections after fail-mode rollback, got %d", listed.Total)
	}

	// 2. "skip" mode skips missing parent & missing vocab, promotes resolved radical to top-level, and emits warning.
	res, err := f.svc.Import(ctx, f.owner.principal, collections.DeckImportInput{
		IncludeNotes:          true,
		UnresolvedEntryPolicy: collections.UnresolvedEntryPolicySkip,
		Payload:               payload,
	})
	if err != nil {
		t.Fatalf("skip mode Import: %v", err)
	}
	if res.ImportedItemCount != 1 {
		t.Fatalf("ImportedItemCount = %d, want 1", res.ImportedItemCount)
	}
	if len(res.UnresolvedItems) != 2 {
		t.Fatalf("UnresolvedItems = %+v, want 2", res.UnresolvedItems)
	}
	if len(res.Warnings) != 1 || res.Warnings[0].Code != collections.ImportWarningDetachedChildrenPromoted {
		t.Fatalf("Warnings = %+v, want detached_children_promoted", res.Warnings)
	}
	exp, err := f.svc.Export(ctx, f.owner.principal, res.Collection.ID, true)
	if err != nil {
		t.Fatalf("Export skipped deck: %v", err)
	}
	if len(exp.Deck.Items) != 1 || exp.Deck.Items[0].Entry.Slug != "fire" {
		t.Fatalf("expected promoted top-level radical 'fire', got %+v", exp.Deck.Items)
	}
}

func TestServiceImportStaleOverlayRulePruning(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := setupFixture(t)
	_ = seedImportLexicon(t, f.database)

	payload := collections.DeckExport{
		Format: collections.DeckExportFormatV1,
		Deck: collections.DeckExportNode{
			Title: "Dictionary Drift Deck",
			Items: []collections.DeckExportItem{
				{
					Entry: collections.DeckExportEntryRef{Kind: collections.EntryKindKanji, Character: "焼"},
					Overlay: &entryoverlay.DeckOverlay{
						ReadingSelectionMode: entryoverlay.SelectionSelectedOnly,
						ReadingRules: []entryoverlay.ReadingKey{
							{ReadingType: entryoverlay.ReadingTypeKun, Reading: "や", Okurigana: "く"}, // valid
							{ReadingType: entryoverlay.ReadingTypeOn, Reading: "ヤク", Okurigana: ""},  // stale!
						},
						Note: testDoc(t, "Preserve this note"),
						Translations: map[string]entryoverlay.DeckLocaleOverlay{
							"en": {
								MeaningRules:    []string{"roast", "obsolete meaning"},
								Synonyms:        []string{"char"},
								MeaningMnemonic: testDoc(t, "Preserve this mnemonic"),
							},
						},
					},
				},
			},
		},
	}

	// 1. "fail" mode rejects stale rules with ValidationError and rolls back.
	_, err := f.svc.Import(ctx, f.owner.principal, collections.DeckImportInput{
		IncludeNotes:          true,
		UnresolvedEntryPolicy: collections.UnresolvedEntryPolicyFail,
		Payload:               payload,
	})
	if _, ok := errors.AsType[*collections.ValidationError](err); !ok {
		t.Fatalf("fail mode stale rule err = %v, want *ValidationError", err)
	}

	// 2. "skip" mode prunes stale rules with warning while keeping valid rules, synonyms, mnemonics, and note.
	res, err := f.svc.Import(ctx, f.owner.principal, collections.DeckImportInput{
		IncludeNotes:          true,
		UnresolvedEntryPolicy: collections.UnresolvedEntryPolicySkip,
		Payload:               payload,
	})
	if err != nil {
		t.Fatalf("skip mode stale rule Import: %v", err)
	}
	if len(res.Warnings) != 1 || res.Warnings[0].Code != collections.ImportWarningOverlayRulePruned {
		t.Fatalf("Warnings = %+v, want overlay_rule_pruned", res.Warnings)
	}

	exp, err := f.svc.Export(ctx, f.owner.principal, res.Collection.ID, true)
	if err != nil {
		t.Fatalf("Export pruned deck: %v", err)
	}
	ov := exp.Deck.Items[0].Overlay
	if ov == nil {
		t.Fatalf("expected non-nil overlay")
	}
	if len(ov.ReadingRules) != 1 || ov.ReadingRules[0].Reading != "や" {
		t.Fatalf("ReadingRules = %+v, want only valid や.く", ov.ReadingRules)
	}
	if !slices.Equal(ov.Translations["en"].MeaningRules, []string{"roast"}) {
		t.Fatalf("MeaningRules = %v, want [roast]", ov.Translations["en"].MeaningRules)
	}
	if !slices.Equal(ov.Translations["en"].Synonyms, []string{"char"}) ||
		docText(ov.Translations["en"].MeaningMnemonic) != "Preserve this mnemonic" ||
		docText(ov.Note) != "Preserve this note" {
		t.Fatalf("expected synonyms, mnemonic, and note to survive pruning: %+v", ov)
	}
}

func TestServiceImportDuplicateDedupe(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := setupFixture(t)
	_ = seedImportLexicon(t, f.database)

	res, err := f.svc.Import(ctx, f.owner.principal, collections.DeckImportInput{
		IncludeNotes:          true,
		UnresolvedEntryPolicy: collections.UnresolvedEntryPolicySkip,
		Payload: collections.DeckExport{
			Format: collections.DeckExportFormatV1,
			Deck: collections.DeckExportNode{
				Title: "Dup Deck",
				Items: []collections.DeckExportItem{
					{
						Entry:   collections.DeckExportEntryRef{Kind: collections.EntryKindKanji, Character: "焼"},
						Overlay: &entryoverlay.DeckOverlay{Note: testDoc(t, "First note wins")},
						AttachedItems: []collections.DeckExportAttachedItem{
							{Role: collections.ParentRoleComponent, Entry: collections.DeckExportEntryRef{Kind: collections.EntryKindRadical, Slug: "fire"}},
							{Role: collections.ParentRoleComponent, Entry: collections.DeckExportEntryRef{Kind: collections.EntryKindRadical, Character: "火"}},
						},
					},
					{
						Entry:   collections.DeckExportEntryRef{Kind: collections.EntryKindKanji, Character: "焼"},
						Overlay: &entryoverlay.DeckOverlay{Note: testDoc(t, "Duplicate ignored")},
					},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("Import dup deck: %v", err)
	}
	if res.ImportedItemCount != 2 || res.SkippedDuplicateCount != 2 {
		t.Fatalf("counts = imported:%d dups:%d, want 2/2", res.ImportedItemCount, res.SkippedDuplicateCount)
	}
	exp, err := f.svc.Export(ctx, f.owner.principal, res.Collection.ID, true)
	if err != nil {
		t.Fatalf("Export dup deck: %v", err)
	}
	if len(exp.Deck.Items) != 1 || docText(exp.Deck.Items[0].Overlay.Note) != "First note wins" {
		t.Fatalf("first occurrence did not win: %+v", exp.Deck.Items)
	}
}

type denyAllWriteLimiter struct{}

func (denyAllWriteLimiter) ClientIP(remoteAddr, _ string) string { return remoteAddr }
func (denyAllWriteLimiter) CheckUserWrite(string) (time.Duration, bool) {
	return 3 * time.Second, false
}

func (denyAllWriteLimiter) CheckCollectionShare(string, string) (time.Duration, bool) {
	return 3 * time.Second, false
}

func TestHTTPImportSecurityBodyLimitsAndRateLimit(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	h, f := newHTTPTestEnv(t, nil)
	_ = seedImportLexicon(t, f.database)

	minimalPublished := `{
		"visibility": "published",
		"payload": {
			"format": "momiji.deck.v1",
			"deck": { "title": "Published Import", "items": [{ "entry": { "kind": "kanji", "character": "焼" } }] }
		}
	}`

	// 1. visibility: "published" -> 403 for regular learner, 201 for curator.
	rec403 := doHTTP(t, h, http.MethodPost, "/api/v1/collections/import", minimalPublished, "owner-tok", "127.0.0.1:1234")
	if rec403.Code != http.StatusForbidden {
		t.Fatalf("learner published import status = %d, want 403 (body: %s)", rec403.Code, rec403.Body.String())
	}
	recCurator := doHTTP(t, h, http.MethodPost, "/api/v1/collections/import", minimalPublished, "curator-tok", "127.0.0.1:1234")
	if recCurator.Code != http.StatusCreated {
		t.Fatalf("curator published import status = %d, want 201 (body: %s)", recCurator.Code, recCurator.Body.String())
	}

	// 2. parentId edit permissions & 404 concealment for unauthorized private parent.
	privateParent, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{
		Title:      "Private Parent",
		Visibility: authz.VisibilityPrivate,
	})
	if err != nil {
		t.Fatalf("Create privateParent: %v", err)
	}
	if _, err := f.svc.AddMember(ctx, f.owner.principal, privateParent.ID, collections.AddMemberInput{
		Username: f.viewer.row.Username, Role: string(authz.CollectionRoleViewer),
	}); err != nil {
		t.Fatalf("AddMember viewer: %v", err)
	}
	if _, err := f.svc.AddMember(ctx, f.owner.principal, privateParent.ID, collections.AddMemberInput{
		Username: f.editor.row.Username, Role: string(authz.CollectionRoleEditor),
	}); err != nil {
		t.Fatalf("AddMember editor: %v", err)
	}

	childImportBody := `{"parentId":"` + privateParent.ID + `","payload":{"format":"momiji.deck.v1","deck":{"title":"Imported Child"}}}`
	// Stranger -> strict 404 concealment
	recStranger := doHTTP(t, h, http.MethodPost, "/api/v1/collections/import", childImportBody, "stranger-tok", "127.0.0.1:1234")
	if recStranger.Code != http.StatusNotFound {
		t.Fatalf("stranger child import status = %d, want 404 (body: %s)", recStranger.Code, recStranger.Body.String())
	}
	// Viewer -> 403 forbidden
	recViewer := doHTTP(t, h, http.MethodPost, "/api/v1/collections/import", childImportBody, "viewer-tok", "127.0.0.1:1234")
	if recViewer.Code != http.StatusForbidden {
		t.Fatalf("viewer child import status = %d, want 403 (body: %s)", recViewer.Code, recViewer.Body.String())
	}
	// Editor -> 201 Created
	recEditor := doHTTP(t, h, http.MethodPost, "/api/v1/collections/import", childImportBody, "editor-tok", "127.0.0.1:1234")
	if recEditor.Code != http.StatusCreated {
		t.Fatalf("editor child import status = %d, want 201 (body: %s)", recEditor.Code, recEditor.Body.String())
	}

	// 3. Body size limits: > 1 MiB succeeds on /import, > 5 MiB returns 413 on /import, > 1 MiB returns 413 on /collections.
	over1MiBImport := `{"payload":{"format":"momiji.deck.v1","deck":{"title":"Large Import"}}` + strings.Repeat(" ", (1<<20)+1024) + `}`
	recLargeOK := doHTTP(t, h, http.MethodPost, "/api/v1/collections/import", over1MiBImport, "owner-tok", "127.0.0.1:1234")
	if recLargeOK.Code != http.StatusCreated {
		t.Fatalf(">1MiB POST /import status = %d, want 201 (body: %s)", recLargeOK.Code, recLargeOK.Body.String())
	}

	over5MiBImport := `{"payload":{"format":"momiji.deck.v1","deck":{"title":"Too Large"}}` + strings.Repeat(" ", int(collections.MaxImportBodyBytes)+1024) + `}`
	recTooLarge := doHTTP(t, h, http.MethodPost, "/api/v1/collections/import", over5MiBImport, "owner-tok", "127.0.0.1:1234")
	if recTooLarge.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf(">5MiB POST /import status = %d, want 413", recTooLarge.Code)
	}

	over1MiBCreate := `{"title":"Regular Create"` + strings.Repeat(" ", (1<<20)+1024) + `}`
	recCreate413 := doHTTP(t, h, http.MethodPost, "/api/v1/collections", over1MiBCreate, "owner-tok", "127.0.0.1:1234")
	if recCreate413.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf(">1MiB POST /collections status = %d, want 413", recCreate413.Code)
	}

	// 4. Rate limit returns 429 + Retry-After + rate_limited code.
	rlHandler := collections.NewHandler(f.svc, denyAllWriteLimiter{}, slog.New(slog.DiscardHandler))
	rlSrv, err := server.NewServer(server.Options{
		Health:            f.database,
		Logger:            slog.New(slog.DiscardHandler),
		Authenticator:     tokenAuth{"owner-tok": f.owner.principal},
		RouteMaxBodyBytes: collections.ImportRouteMaxBodyBytes(),
		RegisterAPI:       rlHandler.Register,
	})
	if err != nil {
		t.Fatalf("server.NewServer(rl): %v", err)
	}
	rec429 := doHTTP(t, rlSrv, http.MethodPost, "/api/v1/collections/import", `{"payload":{"format":"momiji.deck.v1","deck":{"title":"Throttled"}}}`, "owner-tok", "127.0.0.1:1234")
	if rec429.Code != http.StatusTooManyRequests {
		t.Fatalf("throttled import status = %d, want 429 (body: %s)", rec429.Code, rec429.Body.String())
	}
	if rec429.Header().Get("Retry-After") == "" {
		t.Fatalf("expected Retry-After header on 429")
	}
	var rlErr apiErrorResp
	if err := json.Unmarshal(rec429.Body.Bytes(), &rlErr); err != nil {
		t.Fatalf("unmarshal 429: %v", err)
	}
	if rlErr.Code != "rate_limited" {
		t.Fatalf("429 code = %q, want rate_limited", rlErr.Code)
	}

	// 5. Pre-body auth & rate-limit guard: unauthenticated request with malformed >5 MiB body
	// returns 401 auth.unauthorized BEFORE body decoding/413, and rate-limited malformed body returns 429.
	hugeMalformed := "not-valid-json{" + strings.Repeat("x", int(collections.MaxImportBodyBytes)+1024)
	recUnauthHuge := doHTTP(t, h, http.MethodPost, "/api/v1/collections/import", hugeMalformed, "", "127.0.0.1:1234")
	if recUnauthHuge.Code != http.StatusUnauthorized {
		t.Fatalf("unauth huge malformed POST /import status = %d, want 401 (body: %s)", recUnauthHuge.Code, recUnauthHuge.Body.String())
	}
	var unauthErr apiErrorResp
	if err := json.Unmarshal(recUnauthHuge.Body.Bytes(), &unauthErr); err != nil {
		t.Fatalf("unmarshal 401: %v", err)
	}
	if unauthErr.Code != "auth.unauthorized" {
		t.Fatalf("401 code = %q, want auth.unauthorized", unauthErr.Code)
	}

	recRLMalformed := doHTTP(t, rlSrv, http.MethodPost, "/api/v1/collections/import", hugeMalformed, "owner-tok", "127.0.0.1:1234")
	if recRLMalformed.Code != http.StatusTooManyRequests {
		t.Fatalf("rate-limited huge malformed POST /import status = %d, want 429 (body: %s)", recRLMalformed.Code, recRLMalformed.Body.String())
	}

	// 6. Pre-body 403 auth.password_change_required on oversized malformed /import.
	recRotate := doHTTP(t, h, http.MethodPost, "/api/v1/collections/import", hugeMalformed, "rotate-tok", "127.0.0.1:1234")
	if recRotate.Code != http.StatusForbidden {
		t.Fatalf("rotate-tok huge malformed POST /import status = %d, want 403 (body: %s)", recRotate.Code, recRotate.Body.String())
	}
	var rotErr apiErrorResp
	if err := json.Unmarshal(recRotate.Body.Bytes(), &rotErr); err != nil {
		t.Fatalf("unmarshal 403: %v", err)
	}
	if rotErr.Code != "auth.password_change_required" {
		t.Fatalf("403 code = %q, want auth.password_change_required", rotErr.Code)
	}

	// 7. 415 Unsupported Media Type on non-JSON Content-Type.
	req415 := httptest.NewRequest(http.MethodPost, "/api/v1/collections/import", strings.NewReader("plain text"))
	req415.Header.Set("Content-Type", "text/plain")
	req415.Header.Set("Sec-Fetch-Site", "same-origin")
	req415.Header.Set("Authorization", "Bearer owner-tok")
	rec415 := httptest.NewRecorder()
	h.ServeHTTP(rec415, req415)
	if rec415.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("text/plain POST /import status = %d, want 415 (body: %s)", rec415.Code, rec415.Body.String())
	}

	// 8. 422 APIError JSON shape with issues[].field, issues[].code, issues[].params (fail mode unresolved).
	failUnresolvedBody := `{
		"unresolvedEntryPolicy": "fail",
		"payload": {
			"format": "momiji.deck.v1",
			"deck": {
				"title": "Unresolved Fail Shape",
				"items": [{ "entry": { "kind": "kanji", "character": "龍" } }]
			}
		}
	}`
	rec422 := doHTTP(t, h, http.MethodPost, "/api/v1/collections/import", failUnresolvedBody, "owner-tok", "127.0.0.1:1234")
	if rec422.Code != http.StatusUnprocessableEntity {
		t.Fatalf("fail unresolved POST /import status = %d, want 422 (body: %s)", rec422.Code, rec422.Body.String())
	}
	var err422 apiErrorResp
	if err := json.Unmarshal(rec422.Body.Bytes(), &err422); err != nil {
		t.Fatalf("unmarshal 422: %v", err)
	}
	if err422.Code != "validation.failed" || len(err422.Issues) != 1 ||
		err422.Issues[0].Field != "payload.deck.items[0].entry" ||
		err422.Issues[0].Code != "collection.import.entry_unresolved" ||
		err422.Issues[0].Params["kind"] != "kanji" ||
		err422.Issues[0].Params["key"] != "龍" ||
		err422.Issues[0].Params["reason"] != "not_found" {
		t.Fatalf("unexpected 422 APIError shape: %+v", err422)
	}

	// 9. visibility: "published" + parentId -> 422 collection.visibility.root_only.
	pubChildBody := `{"parentId":"` + privateParent.ID + `","visibility":"published","payload":{"format":"momiji.deck.v1","deck":{"title":"Bad Child Vis"}}}`
	recPubChild := doHTTP(t, h, http.MethodPost, "/api/v1/collections/import", pubChildBody, "curator-tok", "127.0.0.1:1234")
	if recPubChild.Code != http.StatusUnprocessableEntity {
		t.Fatalf("published+parentId status = %d, want 422 (body: %s)", recPubChild.Code, recPubChild.Body.String())
	}
	var pubChildErr apiErrorResp
	if err := json.Unmarshal(recPubChild.Body.Bytes(), &pubChildErr); err != nil {
		t.Fatalf("unmarshal pubChildErr: %v", err)
	}
	if len(pubChildErr.Issues) != 1 || pubChildErr.Issues[0].Code != "collection.visibility.root_only" {
		t.Fatalf("published+parentId issues = %+v", pubChildErr.Issues)
	}

	// 10. Unsupported locale ("fr") skips RichDoc AST parsing (even >4000-char string that would fail LimitsMnemonic) and emits overlay_locale_dropped.
	unsupportedLocBody := `{
		"payload": {
			"format": "momiji.deck.v1",
			"deck": {
				"title": "Unsupported Locale Skip",
				"items": [{
					"entry": { "kind": "kanji", "character": "焼" },
					"overlay": {
						"translations": {
							"fr": { "meaningMnemonic": "` + strings.Repeat("x", 5000) + `" }
						}
					}
				}]
			}
		}
	}`
	recUnsupportedLoc := doHTTP(t, h, http.MethodPost, "/api/v1/collections/import", unsupportedLocBody, "owner-tok", "127.0.0.1:1234")
	if recUnsupportedLoc.Code != http.StatusCreated {
		t.Fatalf("unsupported locale POST /import status = %d, want 201 (body: %s)", recUnsupportedLoc.Code, recUnsupportedLoc.Body.String())
	}
	var unsupResp struct {
		Warnings []struct {
			Code   string `json:"code"`
			Detail string `json:"detail"`
		} `json:"warnings"`
	}
	if err := json.Unmarshal(recUnsupportedLoc.Body.Bytes(), &unsupResp); err != nil {
		t.Fatalf("unmarshal unsupResp: %v", err)
	}
	if len(unsupResp.Warnings) != 1 || unsupResp.Warnings[0].Code != string(collections.ImportWarningOverlayLocaleDropped) || unsupResp.Warnings[0].Detail != "fr" {
		t.Fatalf("expected overlay_locale_dropped for fr, got %+v", unsupResp.Warnings)
	}
}

func TestServiceImportReviewRegressions(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := setupFixture(t)
	wq := f.database.WriteQueries()
	lex := seedImportLexicon(t, f.database)
	kanjiOuterID, kanjiOuterPub := seedKanji(t, f.database, "熱", "heat", nil)
	if err := wq.InsertKanjiComponentIgnore(ctx, sqlcgen.InsertKanjiComponentIgnoreParams{
		KanjiID:     kanjiOuterID,
		ComponentID: lex.kanjiBurnID,
		Role:        "component",
		SortOrder:   0,
	}); err != nil {
		t.Fatalf("InsertKanjiComponentIgnore 熱->焼: %v", err)
	}
	_, vocabBurn2Pub := seedVocabRich(t, f.database, vocabSeed{
		displayForm:    "焼ける",
		primaryReading: "やける",
		glossEn:        "to be burned",
		primaryKanji:   []int64{lex.kanjiBurnID},
	})
	_, vocabEatPub := seedVocabRich(t, f.database, vocabSeed{
		displayForm:    "食べる",
		primaryReading: "たべる",
		glossEn:        "to eat",
	})
	_ = vocabEatPub

	// 1. Contiguous group order on duplicate top-level kanji [A(V1), X, A(V2)] -> [A(0), V1(1), V2(2), X(3)]
	// and ReorderItems succeeds afterward without ErrInvalidGroupOrder.
	resGroup, err := f.svc.Import(ctx, f.owner.principal, collections.DeckImportInput{
		IncludeNotes:          true,
		UnresolvedEntryPolicy: collections.UnresolvedEntryPolicySkip,
		Payload: collections.DeckExport{
			Format: collections.DeckExportFormatV1,
			Deck: collections.DeckExportNode{
				Title: "Contiguous Group Regression",
				Items: []collections.DeckExportItem{
					{
						Entry: collections.DeckExportEntryRef{Kind: collections.EntryKindKanji, Character: "焼"},
						AttachedItems: []collections.DeckExportAttachedItem{
							{Role: collections.ParentRoleVocab, Entry: collections.DeckExportEntryRef{Kind: collections.EntryKindVocab, DisplayForm: "焼く", PrimaryReading: "やく"}},
						},
					},
					{
						Entry: collections.DeckExportEntryRef{Kind: collections.EntryKindRadical, Slug: "cliff-custom"},
					},
					{
						Entry: collections.DeckExportEntryRef{Kind: collections.EntryKindKanji, Character: "焼"},
						AttachedItems: []collections.DeckExportAttachedItem{
							{Role: collections.ParentRoleVocab, Entry: collections.DeckExportEntryRef{Kind: collections.EntryKindVocab, DisplayForm: "焼ける", PrimaryReading: "やける"}},
						},
					},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("Import contiguous group: %v", err)
	}
	if resGroup.ImportedItemCount != 4 || resGroup.SkippedDuplicateCount != 1 {
		t.Fatalf("counts = imported:%d dups:%d, want 4/1", resGroup.ImportedItemCount, resGroup.SkippedDuplicateCount)
	}
	listedItems, err := f.svc.ListItems(ctx, f.owner.principal, resGroup.Collection.ID, collections.ListItemsFilter{Limit: 10})
	if err != nil {
		t.Fatalf("ListItems: %v", err)
	}
	wantOrder := []string{lex.kanjiBurnPub, lex.vocabWithSrcPub, vocabBurn2Pub, lex.radNoCharPub}
	if len(listedItems.Items) != len(wantOrder) {
		t.Fatalf("len(listedItems) = %d, want %d", len(listedItems.Items), len(wantOrder))
	}
	for i, wantID := range wantOrder {
		if listedItems.Items[i].Entry.ID != wantID || listedItems.Items[i].Position != i {
			t.Fatalf("item[%d] = (id:%s pos:%d), want (id:%s pos:%d)", i, listedItems.Items[i].Entry.ID, listedItems.Items[i].Position, wantID, i)
		}
	}
	// Reorder moving cliff-custom before the kanji group must pass checkLiveGroupOrder.
	if _, err := f.svc.ReorderItems(ctx, f.owner.principal, resGroup.Collection.ID, []string{
		lex.radNoCharPub, lex.kanjiBurnPub, lex.vocabWithSrcPub, vocabBurn2Pub,
	}); err != nil {
		t.Fatalf("ReorderItems after duplicate-kanji import failed: %v", err)
	}

	// 2. Duplicate kanji whose first occurrence was attached as a component promotes its own
	// children to top-level AND emits detached_children_promoted warning.
	resCompDup, err := f.svc.Import(ctx, f.owner.principal, collections.DeckImportInput{
		IncludeNotes:          true,
		UnresolvedEntryPolicy: collections.UnresolvedEntryPolicySkip,
		Payload: collections.DeckExport{
			Format: collections.DeckExportFormatV1,
			Deck: collections.DeckExportNode{
				Title: "Component Duplicate Promotion",
				Items: []collections.DeckExportItem{
					{
						Entry: collections.DeckExportEntryRef{Kind: collections.EntryKindKanji, Character: "熱"},
						AttachedItems: []collections.DeckExportAttachedItem{
							{Role: collections.ParentRoleComponent, Entry: collections.DeckExportEntryRef{Kind: collections.EntryKindKanji, Character: "焼"}},
						},
					},
					{
						Entry: collections.DeckExportEntryRef{Kind: collections.EntryKindKanji, Character: "焼"},
						AttachedItems: []collections.DeckExportAttachedItem{
							{Role: collections.ParentRoleVocab, Entry: collections.DeckExportEntryRef{Kind: collections.EntryKindVocab, DisplayForm: "焼く", PrimaryReading: "やく"}},
						},
					},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("Import component dup: %v", err)
	}
	if len(resCompDup.Warnings) != 1 || resCompDup.Warnings[0].Code != collections.ImportWarningDetachedChildrenPromoted {
		t.Fatalf("Warnings = %+v, want detached_children_promoted", resCompDup.Warnings)
	}
	compDupItems, err := f.svc.ListItems(ctx, f.owner.principal, resCompDup.Collection.ID, collections.ListItemsFilter{Limit: 10})
	if err != nil {
		t.Fatalf("ListItems compDup: %v", err)
	}
	if len(compDupItems.Items) != 3 ||
		compDupItems.Items[0].Entry.ID != kanjiOuterPub || compDupItems.Items[0].Position != 0 || compDupItems.Items[0].ParentEntryID != nil ||
		compDupItems.Items[1].Entry.ID != lex.kanjiBurnPub || compDupItems.Items[1].Position != 1 || compDupItems.Items[1].ParentEntryID == nil || *compDupItems.Items[1].ParentEntryID != kanjiOuterPub ||
		compDupItems.Items[2].Entry.ID != lex.vocabWithSrcPub || compDupItems.Items[2].Position != 2 || compDupItems.Items[2].ParentEntryID != nil {
		t.Fatalf("unexpected compDup items layout: %+v", compDupItems.Items)
	}

	// 3. Attachment invariants: mismatched vocab & component fail in "fail" mode and promote in "skip" mode.
	mismatchPayload := collections.DeckExport{
		Format: collections.DeckExportFormatV1,
		Deck: collections.DeckExportNode{
			Title: "Mismatched Attachments",
			Items: []collections.DeckExportItem{
				{
					Entry: collections.DeckExportEntryRef{Kind: collections.EntryKindKanji, Character: "焼"},
					AttachedItems: []collections.DeckExportAttachedItem{
						{Role: collections.ParentRoleVocab, Entry: collections.DeckExportEntryRef{Kind: collections.EntryKindVocab, DisplayForm: "火事", PrimaryReading: "かじ"}},
						{Role: collections.ParentRoleComponent, Entry: collections.DeckExportEntryRef{Kind: collections.EntryKindRadical, Slug: "cliff-custom"}},
					},
				},
			},
		},
	}
	_, err = f.svc.Import(ctx, f.owner.principal, collections.DeckImportInput{
		UnresolvedEntryPolicy: collections.UnresolvedEntryPolicyFail,
		Payload:               mismatchPayload,
	})
	if valErr, ok := errors.AsType[*collections.ValidationError](err); !ok || len(valErr.Issues) != 2 ||
		valErr.Issues[0].Code != "collection.item.parent_kanji_not_in_vocab" ||
		valErr.Issues[1].Code != "collection.item.parent_component_mismatch" {
		t.Fatalf("fail mode attachment mismatch err = %v", err)
	}
	resMismatchSkip, err := f.svc.Import(ctx, f.owner.principal, collections.DeckImportInput{
		UnresolvedEntryPolicy: collections.UnresolvedEntryPolicySkip,
		Payload:               mismatchPayload,
	})
	if err != nil {
		t.Fatalf("skip mode attachment mismatch err = %v", err)
	}
	if len(resMismatchSkip.Warnings) != 1 || resMismatchSkip.Warnings[0].Code != collections.ImportWarningDetachedChildrenPromoted {
		t.Fatalf("skip mode mismatch warnings = %+v", resMismatchSkip.Warnings)
	}
	mismatchItems, err := f.svc.ListItems(ctx, f.owner.principal, resMismatchSkip.Collection.ID, collections.ListItemsFilter{Limit: 10})
	if err != nil {
		t.Fatalf("ListItems mismatchSkip: %v", err)
	}
	if len(mismatchItems.Items) != 3 {
		t.Fatalf("expected 3 top-level items after promotion, got %d", len(mismatchItems.Items))
	}
	for i, it := range mismatchItems.Items {
		if it.ParentEntryID != nil {
			t.Fatalf("expected promoted item[%d] to be top-level, got parent %v", i, *it.ParentEntryID)
		}
	}

	// 4. Hardened pruneStaleOverlayRules in skip mode:
	//    - Radical with crafted readingSelectionMode/readingRules/customReadings resets cleanly
	//    - Kanji with selected_only where ALL readingRules and ALL meaningRules are stale falls back to all_except_hidden
	resPruneHarden, err := f.svc.Import(ctx, f.owner.principal, collections.DeckImportInput{
		IncludeNotes:          true,
		UnresolvedEntryPolicy: collections.UnresolvedEntryPolicySkip,
		Payload: collections.DeckExport{
			Format: collections.DeckExportFormatV1,
			Deck: collections.DeckExportNode{
				Title: "Prune Hardening",
				Items: []collections.DeckExportItem{
					{
						Entry: collections.DeckExportEntryRef{Kind: collections.EntryKindRadical, Slug: "fire"},
						Overlay: &entryoverlay.DeckOverlay{
							ReadingSelectionMode: entryoverlay.SelectionSelectedOnly,
							ReadingRules:         []entryoverlay.ReadingKey{{ReadingType: entryoverlay.ReadingTypeOn, Reading: "カ"}},
							CustomReadings:       []entryoverlay.CustomReading{{ReadingType: entryoverlay.ReadingTypeOn, Reading: "ヒ", SortOrder: 0}},
							Note:                 testDoc(t, "Radical note preserved"),
						},
					},
					{
						Entry: collections.DeckExportEntryRef{Kind: collections.EntryKindKanji, Character: "焼"},
						Overlay: &entryoverlay.DeckOverlay{
							ReadingSelectionMode: entryoverlay.SelectionSelectedOnly,
							ReadingRules:         []entryoverlay.ReadingKey{{ReadingType: entryoverlay.ReadingTypeOn, Reading: "ドク"}}, // all stale, 0 custom readings
							Note:                 testDoc(t, "Kanji note preserved"),
							Translations: map[string]entryoverlay.DeckLocaleOverlay{
								"en": {
									MeaningSelectionMode: entryoverlay.SelectionSelectedOnly,
									MeaningRules:         []string{"nonexistent meaning"}, // all stale, 0 synonyms
									MeaningMnemonic:      testDoc(t, "Kanji mnemonic preserved"),
								},
							},
						},
					},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("prune hardening import failed: %v", err)
	}
	if len(resPruneHarden.Warnings) != 2 {
		t.Fatalf("expected 2 overlay_rule_pruned warnings, got %+v", resPruneHarden.Warnings)
	}
	expPruned, err := f.svc.Export(ctx, f.owner.principal, resPruneHarden.Collection.ID, true)
	if err != nil {
		t.Fatalf("export prune hardening: %v", err)
	}
	radOv := expPruned.Deck.Items[0].Overlay
	if radOv == nil || radOv.ReadingSelectionMode != entryoverlay.SelectionAllExceptHidden || len(radOv.ReadingRules) != 0 || len(radOv.CustomReadings) != 0 || docText(radOv.Note) != "Radical note preserved" {
		t.Fatalf("unexpected pruned radical overlay: %+v", radOv)
	}
	kanjiOv := expPruned.Deck.Items[1].Overlay
	if kanjiOv == nil || kanjiOv.ReadingSelectionMode != entryoverlay.SelectionAllExceptHidden ||
		kanjiOv.Translations["en"].MeaningSelectionMode != entryoverlay.SelectionAllExceptHidden ||
		docText(kanjiOv.Translations["en"].MeaningMnemonic) != "Kanji mnemonic preserved" {
		t.Fatalf("expected selected_only fallback to all_except_hidden when all rules pruned: %+v", kanjiOv)
	}

	// 5. Child-deck export + standalone re-import preserves effective locales and explicit child overrides.
	primaryDe := "de"
	incDirect := collections.IncludeComponentsDirect
	skipFalse := false
	bilingualRoot, err := f.svc.Create(ctx, f.owner.principal, collections.CreateInput{
		Title:      "Bilingual Root",
		Visibility: authz.VisibilityPrivate,
		Settings: &collections.CreateSettingsInput{
			EnabledLocales: []string{"en", "de"},
			PrimaryLocale:  &primaryDe,
		},
	})
	if err != nil {
		t.Fatalf("Create bilingualRoot: %v", err)
	}
	bilingualChild, err := f.svc.CreateChild(ctx, f.owner.principal, bilingualRoot.ID, collections.CreateChildInput{
		Title: "Exported Child Subdeck",
		Settings: &collections.CreateSettingsInput{
			DefaultIncludeComponents: &incDirect,
			DefaultSkipEarlierItems:  &skipFalse,
		},
	})
	if err != nil {
		t.Fatalf("CreateChild bilingualChild: %v", err)
	}
	exportedChild, err := f.svc.Export(ctx, f.owner.principal, bilingualChild.ID, true)
	if err != nil {
		t.Fatalf("Export bilingualChild: %v", err)
	}
	reimportedStandalone, err := f.svc.Import(ctx, f.owner.principal, collections.DeckImportInput{
		IncludeNotes:          true,
		UnresolvedEntryPolicy: collections.UnresolvedEntryPolicyFail,
		Payload:               exportedChild,
	})
	if err != nil {
		t.Fatalf("standalone re-import of exported child failed: %v", err)
	}
	if !slices.Equal(reimportedStandalone.Collection.EffectiveSettings.EnabledLocales, []string{"de", "en"}) ||
		reimportedStandalone.Collection.EffectiveSettings.PrimaryLocale != "de" ||
		reimportedStandalone.Collection.EffectiveSettings.DefaultIncludeComponents != collections.IncludeComponentsDirect ||
		reimportedStandalone.Collection.EffectiveSettings.DefaultSkipEarlierItems != false {
		t.Fatalf("reimported standalone child settings mismatch: %+v", reimportedStandalone.Collection.EffectiveSettings)
	}

	// 6. MaxCollectionDepth enforcement when parentDepth + 1 + maxSubtreeDepth > MaxCollectionDepth (5).
	curParentID := bilingualRoot.ID
	for d := 1; d <= 4; d++ {
		ch, err := f.svc.CreateChild(ctx, f.owner.principal, curParentID, collections.CreateChildInput{
			Title: fmt.Sprintf("Depth %d", d),
		})
		if err != nil {
			t.Fatalf("CreateChild depth %d: %v", d, err)
		}
		curParentID = ch.ID
	}
	// curParentID is at depth 4; importing a 2-level tree (maxSubtreeDepth=1) -> 4+1+1 = 6 > 5 -> ErrMaxDepthExceeded.
	_, err = f.svc.Import(ctx, f.owner.principal, collections.DeckImportInput{
		ParentID: &curParentID,
		Payload: collections.DeckExport{
			Format: collections.DeckExportFormatV1,
			Deck: collections.DeckExportNode{
				Title:    "Level 5",
				Children: []collections.DeckExportNode{{Title: "Level 6 Too Deep"}},
			},
		},
	})
	if !errors.Is(err, collections.ErrMaxDepthExceeded) {
		t.Fatalf("parentDepth+1+maxSubtreeDepth>5 err = %v, want ErrMaxDepthExceeded", err)
	}

	// 7. Distinct source_key cap (> 64 distinct source keys across payload -> ErrImportLimitExceeded).
	tooManySourceItems := make([]collections.DeckExportItem, 0, 65)
	for i := range 65 {
		tooManySourceItems = append(tooManySourceItems, collections.DeckExportItem{
			Entry: collections.DeckExportEntryRef{
				Kind:      collections.EntryKindKanji,
				Character: "焼",
				Sources:   map[string]string{fmt.Sprintf("src_%02d", i): "1"},
			},
		})
	}
	_, err = f.svc.Import(ctx, f.owner.principal, collections.DeckImportInput{
		Payload: collections.DeckExport{
			Format: collections.DeckExportFormatV1,
			Deck: collections.DeckExportNode{
				Title: "Too Many Distinct Source Keys",
				Items: tooManySourceItems,
			},
		},
	})
	if !errors.Is(err, collections.ErrImportLimitExceeded) {
		t.Fatalf(">64 distinct source keys err = %v, want ErrImportLimitExceeded", err)
	}

	// 8. Unicode NFC normalization: NFD-encoded Japanese ("食へ\u3099る" / "たへ\u3099る") resolves "食べる" / "たべる".
	resNFC, err := f.svc.Import(ctx, f.owner.principal, collections.DeckImportInput{
		IncludeNotes:          true,
		UnresolvedEntryPolicy: collections.UnresolvedEntryPolicyFail,
		Payload: collections.DeckExport{
			Format: collections.DeckExportFormatV1,
			Deck: collections.DeckExportNode{
				Title: "NFD Vocab Resolution",
				Items: []collections.DeckExportItem{
					{
						Entry: collections.DeckExportEntryRef{
							Kind:           collections.EntryKindVocab,
							DisplayForm:    "食へ\u3099る",
							PrimaryReading: "たへ\u3099る",
						},
					},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("NFD Import failed: %v", err)
	}
	if resNFC.ImportedItemCount != 1 {
		t.Fatalf("NFD ImportedItemCount = %d, want 1", resNFC.ImportedItemCount)
	}

	// 4. Explicit empty/whitespace parentId is rejected with collection.invalid_id (never silently falls back to root).
	emptyParent := "   "
	_, err = f.svc.Import(ctx, f.owner.principal, collections.DeckImportInput{
		ParentID: &emptyParent,
		Payload: collections.DeckExport{
			Format: collections.DeckExportFormatV1,
			Deck:   collections.DeckExportNode{Title: "Bad Parent"},
		},
	})
	if valErr, ok := errors.AsType[*collections.ValidationError](err); !ok || len(valErr.Issues) == 0 || valErr.Issues[0].Field != "parentId" || valErr.Issues[0].Code != "collection.invalid_id" {
		t.Fatalf("whitespace parentId err = %v, want parentId collection.invalid_id", err)
	}

	// 5. Invalid source key/value and translation key rejected with collection.text.invalid.
	_, err = f.svc.Import(ctx, f.owner.principal, collections.DeckImportInput{
		Payload: collections.DeckExport{
			Format: collections.DeckExportFormatV1,
			Deck: collections.DeckExportNode{
				Title: "Bad Sources",
				Items: []collections.DeckExportItem{
					{
						Entry: collections.DeckExportEntryRef{
							Kind:      collections.EntryKindKanji,
							Character: "焼",
							Sources:   map[string]string{strings.Repeat("k", 65): "1"},
						},
						Overlay: &entryoverlay.DeckOverlay{
							Translations: map[string]entryoverlay.DeckLocaleOverlay{
								strings.Repeat("x", 20): {Synonyms: []string{"test"}},
							},
						},
					},
				},
			},
		},
	})
	if valErr, ok := errors.AsType[*collections.ValidationError](err); !ok || len(valErr.Issues) < 2 {
		t.Fatalf("bad sources/translations err = %v, want >=2 validation issues", err)
	}

	// 6. Duplicate sibling titles both emit their own overlay_locale_dropped warning (keyed by node index, not title).
	resSiblings, err := f.svc.Import(ctx, f.owner.principal, collections.DeckImportInput{
		IncludeNotes:          true,
		UnresolvedEntryPolicy: collections.UnresolvedEntryPolicySkip,
		Payload: collections.DeckExport{
			Format: collections.DeckExportFormatV1,
			Deck: collections.DeckExportNode{
				Title: "Root EN Only",
				Children: []collections.DeckExportNode{
					{
						Title: "Same Title",
						Items: []collections.DeckExportItem{{
							Entry: collections.DeckExportEntryRef{Kind: collections.EntryKindKanji, Character: "焼"},
							Overlay: &entryoverlay.DeckOverlay{
								Translations: map[string]entryoverlay.DeckLocaleOverlay{"de": {Synonyms: []string{"a"}}},
							},
						}},
					},
					{
						Title: "Same Title",
						Items: []collections.DeckExportItem{{
							Entry: collections.DeckExportEntryRef{Kind: collections.EntryKindKanji, Character: "焼"},
							Overlay: &entryoverlay.DeckOverlay{
								Translations: map[string]entryoverlay.DeckLocaleOverlay{"de": {Synonyms: []string{"b"}}},
							},
						}},
					},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("sibling dropped-locale import: %v", err)
	}
	if len(resSiblings.Warnings) != 2 {
		t.Fatalf("expected 2 overlay_locale_dropped warnings (one per sibling), got %+v", resSiblings.Warnings)
	}
}
