import { describe, expect, it } from "vitest";
import type { CollectionItemDTO } from "../api/client.js";
import {
  buildUnifiedDeckEntries,
  computeAttachOrderIds,
  computeDeckKindCounts,
  computeDetachOrderIds,
  computeKanjiGroupReorderIds,
  flattenDeckEntryIds,
  flattenDeckVocabWithParent,
  getValidKanjiParentsForVocab,
  isValidVocabDropTarget,
} from "./deckTree.js";

function makeItem(
  id: string,
  kind: "radical" | "kanji" | "vocab",
  opts: {
    position?: number;
    character?: string | null;
    parentEntryId?: string | null;
    displayForm?: string;
    kanjiIds?: string[];
  } = {},
): CollectionItemDTO {
  return {
    position: opts.position ?? 0,
    note: "",
    parentEntryId: opts.parentEntryId ?? null,
    createdAt: "2026-12-21T00:00:00Z",
    updatedAt: "2026-12-21T00:00:00Z",
    entry: {
      id,
      kind,
      character: opts.character ?? null,
      slug: null,
      displayName: id,
      positions: [],
      meanings: [],
      readings: [],
      ...(kind === "vocab"
        ? {
            vocab: {
              displayForm: opts.displayForm ?? id,
              primaryReading: "",
              primaryGlosses: [id],
              pos: ["n"],
              isCommon: true,
              usuallyKana: false,
              kanjiIds: opts.kanjiIds ?? [],
            },
          }
        : {}),
    },
    overlaySummary: {
      hasOverlay: false,
      activeReadingCount: 0,
      totalReadingCount: 0,
      activeReadings: [],
      customReadings: [],
      hasMnemonic: false,
      hasNote: false,
      readingSelectionMode: "all_except_hidden",
    },
  };
}

describe("@momiji/core/collections/deckTree", () => {
  const rTree = makeItem("r_ki", "radical", { position: 0, character: "木" });
  const kSchool = makeItem("k_kou", "kanji", { position: 1, character: "校" });
  const kLife = makeItem("k_sei", "kanji", { position: 2, character: "生" });
  const vStudent = makeItem("v_gakusei", "vocab", {
    position: 3,
    parentEntryId: "k_sei",
    displayForm: "学生",
    kanjiIds: ["k_gaku", "k_sei"],
  });
  const vLive = makeItem("v_ikiru", "vocab", {
    position: 4,
    parentEntryId: "k_sei",
    displayForm: "生きる",
    kanjiIds: ["k_sei"],
  });
  const vSchool = makeItem("v_gakkou", "vocab", {
    position: 5,
    displayForm: "学校",
    kanjiIds: ["k_gaku", "k_kou"],
  });
  const vThanks = makeItem("v_arigatou", "vocab", {
    position: 6,
    displayForm: "ありがとう",
    kanjiIds: [],
  });

  const sampleItems = [rTree, kSchool, kLife, vStudent, vLive, vSchool, vThanks];

  it("groups unified items into an ordered tree preserving relative order", () => {
    const nodes = buildUnifiedDeckEntries(sampleItems);
    expect(nodes.map((n) => `${n.kind}:${n.id}`)).toEqual([
      "radical:r_ki",
      "kanji:k_kou",
      "kanji:k_sei",
      "vocab:v_gakkou",
      "vocab:v_arigatou",
    ]);
    const seiNode = nodes[2];
    expect(seiNode?.kind).toBe("kanji");
    if (seiNode?.kind === "kanji") {
      expect(seiNode.attachedVocab.map((v) => v.entry.id)).toEqual(["v_gakusei", "v_ikiru"]);
    }
    expect(flattenDeckEntryIds(nodes)).toEqual(sampleItems.map((i) => i.entry.id));
  });

  it("falls back orphan attached vocab to top-level when parent kanji is missing", () => {
    const orphan = makeItem("v_orphan", "vocab", {
      position: 1,
      parentEntryId: "k_missing",
      displayForm: "先生",
    });
    const nodes = buildUnifiedDeckEntries([rTree, orphan, kSchool]);
    expect(nodes.map((n) => `${n.kind}:${n.id}`)).toEqual([
      "radical:r_ki",
      "vocab:v_orphan",
      "kanji:k_kou",
    ]);
  });

  it("computes counts and flattens vocab with parent metadata", () => {
    const nodes = buildUnifiedDeckEntries(sampleItems);
    expect(computeDeckKindCounts(nodes)).toEqual({ radicals: 1, kanji: 2, vocab: 4 });
    expect(
      flattenDeckVocabWithParent(nodes).map((entry) => ({
        id: entry.item.entry.id,
        parentEntryId: entry.parentEntryId,
        parentKanjiChar: entry.parentKanjiChar,
      })),
    ).toEqual([
      { id: "v_gakusei", parentEntryId: "k_sei", parentKanjiChar: "生" },
      { id: "v_ikiru", parentEntryId: "k_sei", parentKanjiChar: "生" },
      { id: "v_gakkou", parentEntryId: null, parentKanjiChar: null },
      { id: "v_arigatou", parentEntryId: null, parentKanjiChar: null },
    ]);
  });

  it("computes valid kanji parents via kanjiIds and displayForm fallback", () => {
    const kanjiItems = [kSchool, kLife];
    expect(getValidKanjiParentsForVocab(vSchool, kanjiItems).map((k) => k.entry.id)).toEqual([
      "k_kou",
    ]);
    expect(getValidKanjiParentsForVocab(vThanks, kanjiItems)).toEqual([]);
    expect(getValidKanjiParentsForVocab(kSchool, kanjiItems)).toEqual([]);

    const withoutIds = makeItem("v_no_ids", "vocab", { displayForm: "校生", kanjiIds: [] });
    expect(getValidKanjiParentsForVocab(withoutIds, kanjiItems).map((k) => k.entry.id)).toEqual([
      "k_kou",
      "k_sei",
    ]);

    expect(isValidVocabDropTarget(vSchool, kSchool)).toBe(true);
    expect(isValidVocabDropTarget(vSchool, kLife)).toBe(false);
    expect(isValidVocabDropTarget(vThanks, kSchool)).toBe(false);
    expect(isValidVocabDropTarget(kLife, kSchool)).toBe(false);
  });

  it("reorders kanji groups atomically with attached children", () => {
    const nodes = buildUnifiedDeckEntries(sampleItems);
    expect(computeKanjiGroupReorderIds(nodes, 2, 0)).toEqual([
      "k_sei",
      "v_gakusei",
      "v_ikiru",
      "r_ki",
      "k_kou",
      "v_gakkou",
      "v_arigatou",
    ]);
  });

  it("computes non-destructive detach directly below former parent children", () => {
    expect(computeDetachOrderIds(sampleItems, "v_gakusei")).toEqual([
      "r_ki",
      "k_kou",
      "k_sei",
      "v_ikiru",
      "v_gakusei",
      "v_gakkou",
      "v_arigatou",
    ]);
    expect(computeDetachOrderIds(sampleItems, "v_gakkou")).toEqual(
      sampleItems.map((i) => i.entry.id),
    );
  });

  it("computes attach and re-parent order to the end of target kanji children", () => {
    expect(computeAttachOrderIds(sampleItems, "v_gakkou", "k_kou")).toEqual([
      "r_ki",
      "k_kou",
      "v_gakkou",
      "k_sei",
      "v_gakusei",
      "v_ikiru",
      "v_arigatou",
    ]);

    const reparentSource = [
      rTree,
      kSchool,
      kLife,
      makeItem("v_combo", "vocab", {
        position: 3,
        parentEntryId: "k_sei",
        displayForm: "校生",
        kanjiIds: ["k_kou", "k_sei"],
      }),
    ];
    expect(computeAttachOrderIds(reparentSource, "v_combo", "k_kou")).toEqual([
      "r_ki",
      "k_kou",
      "v_combo",
      "k_sei",
    ]);
  });
});
