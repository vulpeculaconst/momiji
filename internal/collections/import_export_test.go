package collections_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/collections"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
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
