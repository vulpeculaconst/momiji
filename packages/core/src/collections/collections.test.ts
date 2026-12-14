import { describe, expect, it } from "vitest";
import type { AddCollectionItemsResultDTO } from "../api/client.js";
import {
  COLLECTION_LIMITS,
  collectionKeys,
  countActiveCollectionFilters,
  extractKanjiCharacters,
  formatAddItemsOutcome,
  moveIdByOffset,
  parseCollectionFilters,
  reorderIdsByIndex,
  serializeCollectionFilters,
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
      maxExpandedEntriesPerRequest: 500,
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
        },
        {
          entryId: "rad_sanzui",
          kind: "radical",
          character: "氵",
          slug: "water-left",
          displayName: "Water",
          position: 1,
          addedAsComponent: true,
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
    expect(collectionKeys.members("col_1")).toEqual(["collections", "members", "col_1"]);
  });
});
