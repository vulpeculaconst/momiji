import { describe, expect, it } from "vitest";
import type { AddCollectionItemsResultDTO } from "../api/client.js";
import {
  COLLECTION_KINDS,
  COLLECTION_LIMITS,
  collectionKeys,
  countActiveCollectionFilters,
  formatAddItemsOutcome,
  moveIdByOffset,
  parseCollectionFilters,
  reorderIdsByIndex,
  serializeCollectionFilters,
  toCollectionListParams,
} from "./index.js";

describe("@momiji/core/collections", () => {
  it("exposes collection kinds and limits aligned with backend", () => {
    expect(COLLECTION_KINDS).toEqual(["deck", "course"]);
    expect(COLLECTION_LIMITS).toMatchObject({
      maxOwnedRootCollections: 200,
      maxUnitsPerCourse: 50,
      maxCollectionItems: 2500,
      maxTotalItemsPerCourse: 5000,
      maxBatchAddEntries: 100,
      maxExpandedEntriesPerRequest: 500,
      maxCollectionMembers: 100,
      maxTitle: 120,
      maxDescription: 2000,
      maxItemNote: 2000,
    });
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
      ["kind", "course"],
      ["q", "  JLPT N4  "],
      ["unknown", "value"],
    ]);
    expect(parsed).toEqual({
      scope: "shared",
      kind: "course",
      q: "JLPT N4",
    });

    const serialized = serializeCollectionFilters(parsed);
    expect(serialized).toEqual([
      ["scope", "shared"],
      ["kind", "course"],
      ["q", "JLPT N4"],
    ]);
    expect(parseCollectionFilters(serialized)).toEqual(parsed);
    expect(countActiveCollectionFilters(parsed)).toBe(2);
    expect(countActiveCollectionFilters({ scope: "mine" })).toBe(0);
    expect(countActiveCollectionFilters({ scope: "accessible" })).toBe(0);

    expect(serializeCollectionFilters({ scope: "accessible" })).toEqual([]);
    expect(
      serializeCollectionFilters({ scope: "accessible", kind: "deck", q: "  water  " }),
    ).toEqual([
      ["kind", "deck"],
      ["q", "water"],
    ]);
    expect(serializeCollectionFilters({ scope: "mine" })).toEqual([["scope", "mine"]]);
    expect(parseCollectionFilters([["scope", "accessible"]])).toEqual({ scope: "accessible" });

    expect(
      parseCollectionFilters([
        ["scope", "invalid"],
        ["kind", "invalid"],
        ["q", "   "],
      ]),
    ).toEqual({});

    expect(
      toCollectionListParams(parsed, {
        containsEntryId: "kanji_umi",
        editableOnly: true,
        includeUnits: true,
        cursor: "cur_1",
        limit: 25,
      }),
    ).toEqual({
      scope: "shared",
      kind: "course",
      q: "JLPT N4",
      containsEntryId: "kanji_umi",
      editableOnly: true,
      includeUnits: true,
      cursor: "cur_1",
      limit: 25,
    });
  });

  it("summarizes add-items outcomes including deduplicated earlier covering units", () => {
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
      skippedCoveredByEarlierUnits: [
        {
          entryId: "rad_ichi",
          kind: "radical",
          character: "一",
          displayName: "One",
          coveredByUnit: { id: "unit_2", title: "Unit 2", position: 1 },
        },
        {
          entryId: "rad_kuchi",
          kind: "radical",
          character: "口",
          displayName: "Mouth",
          coveredByUnit: { id: "unit_1", title: "Unit 1", position: 0 },
        },
        {
          entryId: "rad_ni",
          kind: "radical",
          character: "二",
          displayName: "Two",
          coveredByUnit: { id: "unit_2", title: "Unit 2", position: 1 },
        },
      ],
      totalItems: 12,
    };

    expect(formatAddItemsOutcome(result)).toEqual({
      addedCount: 2,
      directAddedCount: 1,
      componentAddedCount: 1,
      skippedAlreadyPresentCount: 1,
      skippedCoveredByEarlierUnitsCount: 3,
      distinctCoveringUnits: [
        { id: "unit_1", title: "Unit 1", position: 0 },
        { id: "unit_2", title: "Unit 2", position: 1 },
      ],
      totalItems: 12,
      hasAdded: true,
      hasSkipped: true,
    });
  });

  it("builds stable TanStack query keys", () => {
    expect(collectionKeys.list({ scope: "mine", kind: "deck" })).toEqual([
      "collections",
      "list",
      { scope: "mine", kind: "deck" },
    ]);
    expect(collectionKeys.detail("col_1")).toEqual(["collections", "detail", "col_1"]);
    expect(collectionKeys.detail("col_1", "de")).toEqual(["collections", "detail", "col_1", "de"]);
    expect(collectionKeys.itemList("col_1", { locale: "en", kind: "kanji" })).toEqual([
      "collections",
      "items",
      "col_1",
      { locale: "en", kind: "kanji" },
    ]);
    expect(collectionKeys.members("col_1")).toEqual(["collections", "members", "col_1"]);
  });
});
