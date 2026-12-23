import { describe, expect, it } from "vitest";
import type {
  AddCollectionItemsResultDTO,
  CollectionDetailDTO,
  CollectionItemDTO,
  EffectiveCollectionItemDTO,
  LexiconEntryListItem,
} from "../api/client.js";
import type { components } from "../api/schema.d.js";
import { createI18nInstance } from "../i18n/index.js";
import { plainTextToRichDoc } from "../richtext/index.js";
import {
  buildCloneCandidateTitle,
  COLLECTION_LIMITS,
  canPublishCollections,
  collectionKeys,
  countActiveCollectionFilters,
  effectiveReadingsToKanjiReadings,
  extractKanjiCharacters,
  formatAddItemsOutcome,
  formatAddItemsToast,
  formatCollectionEntryReadings,
  formatCollectionOverlayMicroSummary,
  formatDeckLocalesBadge,
  formatNavDeckLabel,
  getDeckItemDisplayName,
  getDeckVocabGloss,
  getEntryLexiconPath,
  getQuickAddEntryDisplayLabel,
  isDefaultsInherited,
  moveIdByOffset,
  parseCollectionFilters,
  reorderIdsByIndex,
  resolveDeckDisplayLocale,
  serializeCollectionFilters,
  sortQuickAddEntriesForSingleChar,
  toCollectionListParams,
} from "./index.js";

describe("@momiji/core/collections", () => {
  it("exposes collection limits aligned with backend", () => {
    expect(COLLECTION_LIMITS).toMatchObject({
      maxOwnedRootCollections: 200,
      maxDepth: 5,
      maxChildrenPerCollection: 100,
      maxCollectionItems: 2500,
      maxBatchAddEntries: 100,
      maxPresenceEntryIds: 500,
      maxExpandedEntriesPerRequest: 1500,
      maxCollectionMembers: 100,
      maxTitle: 120,
      maxDescription: 2000,
      maxItemNote: 8000,
    });
  });

  it("extracts unique kanji characters in order", () => {
    expect(extractKanjiCharacters("春夏秋冬")).toEqual(["春", "夏", "秋", "冬"]);
    expect(extractKanjiCharacters("海・海と山")).toEqual(["海", "山"]);
    expect(extractKanjiCharacters("sakura")).toEqual([]);
  });

  it("immutably reorders IDs by index and offset", () => {
    const ids = ["a", "b", "c", "d"];
    const snapshot = ids.slice();

    expect(reorderIdsByIndex(ids, 0, 2)).toEqual(["b", "c", "a", "d"]);
    expect(reorderIdsByIndex(ids, 3, 1)).toEqual(["a", "d", "b", "c"]);
    expect(reorderIdsByIndex(ids, 1, 1)).toEqual(["a", "b", "c", "d"]);
    expect(reorderIdsByIndex(ids, -1, 2)).toEqual(["a", "b", "c", "d"]);
    expect(reorderIdsByIndex(ids, 1, 9)).toEqual(["a", "b", "c", "d"]);
    expect(ids).toEqual(snapshot);

    expect(moveIdByOffset(ids, "b", -1)).toEqual(["b", "a", "c", "d"]);
    expect(moveIdByOffset(ids, "a", -1)).toEqual(["a", "b", "c", "d"]);
    expect(moveIdByOffset(ids, "b", 1)).toEqual(["a", "c", "b", "d"]);
    expect(moveIdByOffset(ids, "d", 1)).toEqual(["a", "b", "c", "d"]);
    expect(moveIdByOffset(ids, "missing", 1)).toEqual(["a", "b", "c", "d"]);
    expect(moveIdByOffset(ids, "c", 0)).toEqual(["a", "b", "c", "d"]);
    expect(ids).toEqual(snapshot);
  });

  it("parses, serializes, and counts collection filters", () => {
    const parsed = parseCollectionFilters([
      ["scope", "shared"],
      ["q", "  JLPT N4  "],
      ["unknown", "value"],
    ]);
    expect(parsed).toEqual({
      scope: "shared",
      q: "JLPT N4",
    });

    const serialized = serializeCollectionFilters(parsed);
    expect(serialized).toEqual([
      ["scope", "shared"],
      ["q", "JLPT N4"],
    ]);
    expect(parseCollectionFilters(serialized)).toEqual(parsed);
    expect(countActiveCollectionFilters(parsed)).toBe(1);
    expect(countActiveCollectionFilters({ scope: "mine" })).toBe(0);
    expect(countActiveCollectionFilters({ scope: "accessible" })).toBe(0);

    expect(serializeCollectionFilters({ scope: "accessible" })).toEqual([]);
    expect(serializeCollectionFilters({ scope: "accessible", q: "  water  " })).toEqual([
      ["q", "water"],
    ]);
    expect(serializeCollectionFilters({ scope: "mine" })).toEqual([["scope", "mine"]]);
    expect(parseCollectionFilters([["scope", "accessible"]])).toEqual({ scope: "accessible" });

    expect(
      parseCollectionFilters([
        ["scope", "invalid"],
        ["q", "   "],
      ]),
    ).toEqual({});

    expect(
      toCollectionListParams(parsed, {
        containsEntryId: "kanji_umi",
        excludeSubtreeOf: "col_parent",
        editableOnly: true,
        cursor: "cur_1",
        limit: 25,
      }),
    ).toEqual({
      scope: "shared",
      q: "JLPT N4",
      containsEntryId: "kanji_umi",
      excludeSubtreeOf: "col_parent",
      editableOnly: true,
      cursor: "cur_1",
      limit: 25,
    });
  });

  it("summarizes add-items outcomes including deduplicated earlier covering decks", () => {
    const result: AddCollectionItemsResultDTO = {
      added: [
        {
          entryId: "kanji_umi",
          kind: "kanji",
          character: "海",
          displayName: "sea",
          position: 0,
          addedAsComponent: false,
          parentRole: null,
        },
        {
          entryId: "rad_sanzui",
          kind: "radical",
          character: "氵",
          slug: "water-left",
          displayName: "Water",
          position: 1,
          addedAsComponent: true,
          parentRole: "component",
        },
      ],
      skippedAlreadyPresent: [
        {
          entryId: "kanji_mizu",
          kind: "kanji",
          character: "水",
          displayName: "water",
        },
      ],
      skippedCoveredByEarlierItems: [
        {
          entryId: "rad_ichi",
          kind: "radical",
          character: "一",
          displayName: "One",
          coveredByCollection: { id: "deck_2", title: "Deck 2", depth: 1, position: 1 },
        },
        {
          entryId: "rad_kuchi",
          kind: "radical",
          character: "口",
          displayName: "Mouth",
          coveredByCollection: { id: "deck_1", title: "Deck 1", depth: 1, position: 0 },
        },
        {
          entryId: "rad_ni",
          kind: "radical",
          character: "二",
          displayName: "Two",
          coveredByCollection: { id: "deck_2", title: "Deck 2", depth: 1, position: 1 },
        },
      ],
      totalItems: 12,
    };

    expect(formatAddItemsOutcome(result)).toEqual({
      addedCount: 2,
      directAddedCount: 1,
      componentAddedCount: 1,
      skippedAlreadyPresentCount: 1,
      skippedCoveredByEarlierItemsCount: 3,
      distinctCoveringCollections: [
        { id: "deck_1", title: "Deck 1", depth: 1, position: 0 },
        { id: "deck_2", title: "Deck 2", depth: 1, position: 1 },
      ],
      totalItems: 12,
      hasAdded: true,
      hasSkipped: true,
    });
  });

  it("builds stable TanStack query keys", () => {
    expect(collectionKeys.list({ scope: "mine" })).toEqual([
      "collections",
      "list",
      { scope: "mine" },
    ]);
    expect(collectionKeys.detail("col_1")).toEqual(["collections", "detail", "col_1"]);
    expect(collectionKeys.detail("col_1", "de")).toEqual(["collections", "detail", "col_1", "de"]);
    expect(collectionKeys.itemList("col_1", { locale: "en", kind: "kanji" })).toEqual([
      "collections",
      "items",
      "col_1",
      { locale: "en", kind: "kanji" },
    ]);
    expect(collectionKeys.effectiveItem("col_1", "kanji_umi", "en")).toEqual([
      "collections",
      "effectiveItem",
      "col_1",
      "kanji_umi",
      "en",
    ]);
    expect(collectionKeys.presence("col_1", ["b", "a"])).toEqual([
      "collections",
      "presence",
      "col_1",
      ["a", "b"],
    ]);
    expect(collectionKeys.presencePrefix("col_1")).toEqual(["collections", "presence", "col_1"]);
    expect(collectionKeys.members("col_1")).toEqual(["collections", "members", "col_1"]);
    expect(collectionKeys.editableTreePrefix()).toEqual(["collections", "list", "editableTree"]);
    expect(collectionKeys.editableTree("kanji_umi")).toEqual([
      "collections",
      "list",
      "editableTree",
      "kanji_umi",
    ]);
    expect(collectionKeys.quickAddEntries("en", "all", "海")).toEqual([
      "collections",
      "quickAdd",
      "entries",
      "en",
      "all",
      "海",
    ]);
    expect(collectionKeys.quickAddDecksPrefix("col_1")).toEqual([
      "collections",
      "quickAdd",
      "decks",
      "col_1",
    ]);
    expect(collectionKeys.quickAddDecks("col_1", "N5")).toEqual([
      "collections",
      "quickAdd",
      "decks",
      "col_1",
      "N5",
    ]);
    expect(collectionKeys.vocabSuggestionsPrefix("col_1")).toEqual([
      "collections",
      "vocabSuggestions",
      "col_1",
    ]);
    expect(collectionKeys.vocabSuggestions("col_1", "k_sei", { scope: "deck", limit: 25 })).toEqual(
      ["collections", "vocabSuggestions", "col_1", "k_sei", { scope: "deck", limit: 25 }],
    );
    expect(collectionKeys.externalKanjiPrefix("col_1")).toEqual([
      "collections",
      "externalKanji",
      "col_1",
    ]);
    expect(collectionKeys.externalKanji("col_1", { locale: "de" })).toEqual([
      "collections",
      "externalKanji",
      "col_1",
      { locale: "de" },
    ]);
  });

  it("checks publish permissions and child inheritance helpers", () => {
    expect(canPublishCollections(null)).toBe(false);
    expect(canPublishCollections({ capabilities: [] })).toBe(false);
    expect(canPublishCollections({ capabilities: ["collections.publish"] })).toBe(true);

    const inheritedCollection: Pick<CollectionDetailDTO, "settings"> = {
      settings: {
        defaultIncludeComponents: null,
        defaultSkipEarlierItems: null,
      },
    };
    expect(isDefaultsInherited(inheritedCollection)).toBe(true);

    expect(
      isDefaultsInherited({
        settings: {
          ...inheritedCollection.settings,
          defaultIncludeComponents: "direct",
        },
      }),
    ).toBe(false);

    expect(resolveDeckDisplayLocale("de", ["en", "de"], "en")).toBe("de");
    expect(resolveDeckDisplayLocale("en", ["de"], "de")).toBe("de");
    expect(resolveDeckDisplayLocale("fr", ["en", "de"], "de")).toBe("de");
    expect(formatDeckLocalesBadge(["en"])).toBe("EN");
    expect(formatDeckLocalesBadge(["en", "de"])).toBe("EN · DE");
    expect(formatDeckLocalesBadge([])).toBe("");
  });

  it("formats entry readings, overlay micro-summary, paths, nav labels, clone titles, and add-items toasts", async () => {
    const i18n = await createI18nInstance({ lng: "en" });
    const t = i18n.getFixedT("en", ["collections", "lexicon", "overlays", "common"]);

    const kanjiItem: CollectionItemDTO = {
      parentEntryId: null,
      parentRole: null,
      position: 0,
      note: plainTextToRichDoc("Spring tree") as components["schemas"]["RichDoc"] | null,
      createdAt: "2026-12-13T08:00:00Z",
      updatedAt: "2026-12-13T09:00:00Z",
      entry: {
        id: "k_sakura",
        kind: "kanji",
        character: "桜",
        slug: null,
        displayName: "cherry blossom",
        strokeCount: 10,
        jlptLevel: 2,
        positions: [],
        meanings: [{ text: "cherry blossom", isPrimary: true, sortOrder: 0 }],
        readings: [
          {
            type: "on",
            reading: "オウ",
            okurigana: "",
            isPrimary: true,
            isJoyo: true,
            sortOrder: 0,
          },
          {
            type: "kun",
            reading: "さくら",
            okurigana: "",
            isPrimary: true,
            isJoyo: true,
            sortOrder: 1,
          },
          {
            type: "nanori",
            reading: "さき",
            okurigana: "",
            isPrimary: false,
            isJoyo: false,
            sortOrder: 2,
          },
        ],
      },
      overlaySummary: {
        hasOverlay: true,
        readingSelectionMode: "all_except_hidden",
        activeReadingCount: 1,
        totalReadingCount: 2,
        activeReadings: [
          {
            readingType: "on",
            reading: "オウ",
            okurigana: "",
            isPrimary: true,
            isJoyo: true,
            sortOrder: 0,
            source: "base",
          },
          {
            readingType: "kun",
            reading: "はな",
            okurigana: "びら",
            isPrimary: false,
            isJoyo: false,
            sortOrder: 0,
            source: "collection",
          },
        ],
        customReadings: [
          {
            readingType: "kun",
            reading: "はな",
            okurigana: "びら",
            isPrimary: false,
            sortOrder: 0,
          },
        ],
        hasMnemonic: true,
        hasNote: true,
        effectiveMeanings: [],
      },
    };

    const radicalItem: CollectionItemDTO = {
      ...kanjiItem,
      note: null,
      entry: {
        id: "rad_sanzui",
        kind: "radical",
        character: "氵",
        slug: "water-left",
        displayName: "Water",
        japaneseName: "さんずい",
        strokeCount: 3,
        jlptLevel: null,
        positions: ["hen"],
        meanings: [],
        readings: [],
      },
      overlaySummary: {
        hasOverlay: false,
        readingSelectionMode: "all_except_hidden",
        activeReadingCount: 0,
        totalReadingCount: 0,
        activeReadings: [],
        customReadings: [],
        hasMnemonic: false,
        hasNote: false,
        effectiveMeanings: [],
      },
    };

    // Prefers activeReadings when populated.
    expect(formatCollectionEntryReadings(kanjiItem)).toBe("オウ · はな.びら");
    // Returns empty string when all readings are intentionally hidden.
    expect(
      formatCollectionEntryReadings({
        ...kanjiItem,
        overlaySummary: {
          ...kanjiItem.overlaySummary,
          activeReadingCount: 0,
          activeReadings: [],
          customReadings: [],
        },
      }),
    ).toBe("");
    // Falls back to non-nanori canonical + custom readings only when activeReadings is absent.
    expect(
      formatCollectionEntryReadings({
        ...kanjiItem,
        overlaySummary: {
          ...kanjiItem.overlaySummary,
          activeReadings:
            undefined as unknown as CollectionItemDTO["overlaySummary"]["activeReadings"],
        },
      }),
    ).toBe("オウ · さくら · はな.びら");
    expect(formatCollectionEntryReadings(radicalItem)).toBe("さんずい");
    // Omits redundant "Note" badge when item.note is already rendered inline.
    expect(formatCollectionOverlayMicroSummary(kanjiItem, t)).toBe(
      "1/2 readings · +はな.びら · Mnemonic",
    );
    // Keeps "Note" badge when hasNote is true and item.note is empty.
    expect(
      formatCollectionOverlayMicroSummary(
        {
          ...kanjiItem,
          note: plainTextToRichDoc("   ") as components["schemas"]["RichDoc"] | null,
        },
        t,
      ),
    ).toBe("1/2 readings · +はな.びら · Mnemonic · Note");
    expect(formatCollectionOverlayMicroSummary(radicalItem, t)).toBe("");

    expect(getEntryLexiconPath({ id: "k_sakura", kind: "kanji" })).toBe("/lexicon/kanji/k_sakura");
    expect(getEntryLexiconPath({ id: "rad_1", kind: "radical" }, "deck/1")).toBe(
      "/lexicon/radicals/rad_1?deck=deck%2F1",
    );
    expect(formatNavDeckLabel({ id: "d1", title: "Chapter 1", depth: 1, position: 0 })).toBe(
      "Chapter 1",
    );

    const longTitle = "A".repeat(130);
    expect(buildCloneCandidateTitle(longTitle, "Clone")).toHaveLength(COLLECTION_LIMITS.maxTitle);
    expect(buildCloneCandidateTitle("N5", "Clone")).toBe("N5 (Clone)");

    expect(
      formatAddItemsToast(
        {
          addedCount: 2,
          directAddedCount: 1,
          componentAddedCount: 1,
          skippedAlreadyPresentCount: 1,
          skippedCoveredByEarlierItemsCount: 0,
          distinctCoveringCollections: [],
          totalItems: 3,
          hasAdded: true,
          hasSkipped: true,
        },
        "桜",
        t,
      ),
    ).toEqual({
      message: "Added 桜 (+1 component, 1 skipped)",
      variant: "success",
    });

    expect(
      formatAddItemsToast(
        {
          addedCount: 0,
          directAddedCount: 0,
          componentAddedCount: 0,
          skippedAlreadyPresentCount: 0,
          skippedCoveredByEarlierItemsCount: 1,
          distinctCoveringCollections: [{ id: "d1", title: "Deck 1", depth: 1, position: 0 }],
          totalItems: 1,
          hasAdded: false,
          hasSkipped: true,
        },
        "桜",
        t,
      ),
    ).toEqual({
      message: "Skipped — covered in Deck 1.",
      variant: "info",
    });
  });

  it("sorts single-character quick-add entries and maps deck study context DTOs", () => {
    const entries: LexiconEntryListItem[] = [
      {
        id: "k_other",
        kind: "kanji",
        character: "海",
        strokeCount: 9,
        resolvedLocale: "en",
        tags: [],
        createdAt: "2026-12-13T00:00:00Z",
        updatedAt: "2026-12-13T00:00:00Z",
        kanji: {
          codepoint: "U+6D77",
          jlptLevel: 4,
          meanings: [{ text: "sea", isPrimary: true, sortOrder: 0 }],
          readings: [],
        },
      },
      {
        id: "rad_water",
        kind: "radical",
        character: "水",
        strokeCount: 4,
        resolvedLocale: "en",
        tags: [],
        createdAt: "2026-12-13T00:00:00Z",
        updatedAt: "2026-12-13T00:00:00Z",
        radical: {
          slug: "water",
          name: "Water",
          japaneseName: "みず",
          mnemonic: "Water radical",
          positions: [],
        },
      },
      {
        id: "k_water",
        kind: "kanji",
        character: "水",
        strokeCount: 4,
        resolvedLocale: "en",
        tags: [],
        createdAt: "2026-12-13T00:00:00Z",
        updatedAt: "2026-12-13T00:00:00Z",
        kanji: {
          codepoint: "U+6C34",
          jlptLevel: 5,
          meanings: [{ text: "water", isPrimary: true, sortOrder: 0 }],
          readings: [],
        },
      },
    ];
    expect(sortQuickAddEntriesForSingleChar(entries, "水").map((e) => e.id)).toEqual([
      "k_water",
      "rad_water",
      "k_other",
    ]);
    expect(getQuickAddEntryDisplayLabel(entries[2] as LexiconEntryListItem)).toBe("水");
    expect(getQuickAddEntryDisplayLabel(entries[1] as LexiconEntryListItem)).toBe("水");

    const effectiveReadings: EffectiveCollectionItemDTO["readings"] = [
      {
        readingType: "on",
        reading: "スイ",
        okurigana: "",
        isPrimary: true,
        isJoyo: true,
        sortOrder: 0,
        source: "base",
      },
    ];

    expect(effectiveReadingsToKanjiReadings(effectiveReadings)).toEqual([
      {
        type: "on",
        reading: "スイ",
        okurigana: "",
        isPrimary: true,
        isJoyo: true,
        sortOrder: 0,
      },
    ]);
  });

  it("resolves deck-aware display names and vocab glosses with trimming and fallbacks", () => {
    const baseOverlay: CollectionItemDTO["overlaySummary"] = {
      hasOverlay: false,
      readingSelectionMode: "all_except_hidden",
      activeReadingCount: 0,
      totalReadingCount: 0,
      activeReadings: [],
      customReadings: [],
      effectiveMeanings: [],
      hasMnemonic: false,
      hasNote: false,
    };
    const kanjiItem: CollectionItemDTO = {
      position: 0,
      note: null,
      parentEntryId: null,
      parentRole: null,
      createdAt: "2026-12-23T00:00:00Z",
      updatedAt: "2026-12-23T00:00:00Z",
      entry: {
        id: "k_mizu",
        kind: "kanji",
        character: "水",
        slug: null,
        displayName: "water",
        positions: [],
        meanings: [{ text: "water", isPrimary: true, sortOrder: 0 }],
        readings: [],
      },
      overlaySummary: baseOverlay,
    };

    expect(getDeckItemDisplayName(kanjiItem)).toBe("water");
    expect(
      getDeckItemDisplayName({
        ...kanjiItem,
        overlaySummary: { ...baseOverlay, effectiveDisplayName: "   " },
      }),
    ).toBe("water");
    expect(
      getDeckItemDisplayName({
        ...kanjiItem,
        overlaySummary: { ...baseOverlay, effectiveDisplayName: "  Wasser  " },
      }),
    ).toBe("Wasser");

    const vocabItem: CollectionItemDTO = {
      ...kanjiItem,
      entry: {
        id: "v_mizu",
        kind: "vocab",
        character: null,
        slug: null,
        displayName: "water (canonical)",
        positions: [],
        meanings: [],
        readings: [],
        vocab: {
          displayForm: "水",
          primaryReading: "みず",
          primaryGlosses: ["  water  ", " ", "cold water"],
          pos: ["n"],
          isCommon: true,
          usuallyKana: false,
          kanjiIds: ["k_mizu"],
        },
      },
      overlaySummary: baseOverlay,
    };

    // Uses trimmed effectiveMeanings first when non-empty.
    expect(
      getDeckVocabGloss({
        ...vocabItem,
        overlaySummary: {
          ...baseOverlay,
          effectiveDisplayName: "Aqua",
          effectiveMeanings: ["  Wasser ", "", "kaltes Wasser  "],
        },
      }),
    ).toBe("Wasser; kaltes Wasser");

    // Falls back to trimmed primaryGlosses when effectiveMeanings is empty or whitespace-only.
    expect(
      getDeckVocabGloss({
        ...vocabItem,
        overlaySummary: { ...baseOverlay, effectiveMeanings: ["   ", ""] },
      }),
    ).toBe("water; cold water");

    // Falls back to getDeckItemDisplayName when both effectiveMeanings and primaryGlosses are empty.
    expect(
      getDeckVocabGloss({
        ...vocabItem,
        entry: {
          ...vocabItem.entry,
          vocab: {
            displayForm: "水",
            primaryReading: "みず",
            primaryGlosses: ["  "],
            pos: ["n"],
            isCommon: true,
            usuallyKana: false,
            kanjiIds: ["k_mizu"],
          },
        },
        overlaySummary: { ...baseOverlay, effectiveDisplayName: "  Aqua  ", effectiveMeanings: [] },
      }),
    ).toBe("Aqua");
    expect(
      getDeckVocabGloss({
        ...vocabItem,
        entry: {
          ...vocabItem.entry,
          vocab: undefined,
        },
        overlaySummary: baseOverlay,
      }),
    ).toBe("water (canonical)");
  });
});
