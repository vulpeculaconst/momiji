import { describe, expect, it } from "vitest";
import type { CollectionItemDTO } from "../api/client.js";
import {
  buildUnifiedDeckEntries,
  computeAttachOrderIds,
  computeDeckKindCounts,
  computeDetachOrderIds,
  computeKanjiGroupReorderIds,
  flattenDeckEntryIds,
  flattenDeckRadicalsWithParent,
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
    parentRole?: "vocab" | "component" | null;
    displayForm?: string;
    kanjiIds?: string[];
  } = {},
): CollectionItemDTO {
  const parentEntryId = opts.parentEntryId ?? null;
  const parentRole =
    opts.parentRole !== undefined
      ? opts.parentRole
      : parentEntryId !== null
        ? kind === "vocab"
          ? "vocab"
          : "component"
        : null;
  return {
    position: opts.position ?? 0,
    note: null,
    parentEntryId,
    parentRole,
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
      effectiveMeanings: [],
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

  it("nests attached component radicals and kanji separately from attached vocab and preserves contiguous flatten order", () => {
    const kSea = makeItem("k_umi", "kanji", { position: 1, character: "海" });
    const rWaterLeft = makeItem("r_sanzui", "radical", {
      position: 2,
      character: "氵",
      parentEntryId: "k_umi",
      parentRole: "component",
    });
    const kEvery = makeItem("k_mai", "kanji", {
      position: 3,
      character: "毎",
      parentEntryId: "k_umi",
      parentRole: "component",
    });
    const vOverseas = makeItem("v_kaigai", "vocab", {
      position: 4,
      parentEntryId: "k_umi",
      parentRole: "vocab",
      displayForm: "海外",
      kanjiIds: ["k_umi", "k_soto"],
    });
    const vEveryday = makeItem("v_mainichi", "vocab", {
      position: 5,
      displayForm: "毎日",
      kanjiIds: ["k_mai", "k_nichi"],
    });

    const items = [rTree, kSea, rWaterLeft, kEvery, vOverseas, vEveryday];
    const nodes = buildUnifiedDeckEntries(items);

    expect(nodes.map((n) => `${n.kind}:${n.id}`)).toEqual([
      "radical:r_ki",
      "kanji:k_umi",
      "vocab:v_mainichi",
    ]);

    const seaNode = nodes[1];
    expect(seaNode?.kind).toBe("kanji");
    if (seaNode?.kind === "kanji") {
      expect(seaNode.attachedComponents.map((c) => c.entry.id)).toEqual(["r_sanzui", "k_mai"]);
      expect(seaNode.attachedVocab.map((v) => v.entry.id)).toEqual(["v_kaigai"]);
    }

    // Counts include nested radical + nested kanji components accurately.
    expect(computeDeckKindCounts(nodes)).toEqual({ radicals: 2, kanji: 2, vocab: 2 });

    // Flatten order emits [kanji, ...attachedComponents, ...attachedVocab] contiguously.
    expect(flattenDeckEntryIds(nodes)).toEqual([
      "r_ki",
      "k_umi",
      "r_sanzui",
      "k_mai",
      "v_kaigai",
      "v_mainichi",
    ]);

    // Group reorder moves [kanji, ...attachedComponents, ...attachedVocab] atomically.
    expect(computeKanjiGroupReorderIds(nodes, 1, 0)).toEqual([
      "k_umi",
      "r_sanzui",
      "k_mai",
      "v_kaigai",
      "r_ki",
      "v_mainichi",
    ]);

    // Nested component kanji cannot act as a vocab parent (strict depth-1).
    expect(getValidKanjiParentsForVocab(vEveryday, [kSea, kEvery])).toEqual([]);
    expect(isValidVocabDropTarget(vEveryday, kEvery)).toBe(false);

    // Flatten radicals includes standalone and nested radical components (excluding nested kanji components).
    expect(
      flattenDeckRadicalsWithParent(nodes).map((entry) => ({
        id: entry.item.entry.id,
        parentEntryId: entry.parentEntryId,
        parentKanjiChar: entry.parentKanjiChar,
      })),
    ).toEqual([
      { id: "r_ki", parentEntryId: null, parentKanjiChar: null },
      { id: "r_sanzui", parentEntryId: "k_umi", parentKanjiChar: "海" },
    ]);

    // Detaching an attached radical or kanji component places it immediately before its former parent kanji,
    // while detaching attached vocab places it immediately after its former parent kanji's remaining children.
    expect(computeDetachOrderIds(items, "r_sanzui")).toEqual([
      "r_ki",
      "r_sanzui",
      "k_umi",
      "k_mai",
      "v_kaigai",
      "v_mainichi",
    ]);
    expect(computeDetachOrderIds(items, "k_mai")).toEqual([
      "r_ki",
      "k_mai",
      "k_umi",
      "r_sanzui",
      "v_kaigai",
      "v_mainichi",
    ]);
    expect(computeDetachOrderIds(items, "v_kaigai")).toEqual([
      "r_ki",
      "k_umi",
      "r_sanzui",
      "k_mai",
      "v_kaigai",
      "v_mainichi",
    ]);
  });

  it("falls back orphan attached radical and kanji components to top-level when parent is missing", () => {
    const orphanRad = makeItem("r_orphan", "radical", {
      position: 0,
      character: "氵",
      parentEntryId: "k_missing",
      parentRole: "component",
    });
    const orphanKanji = makeItem("k_orphan", "kanji", {
      position: 1,
      character: "毎",
      parentEntryId: "k_missing",
      parentRole: "component",
    });
    const nodes = buildUnifiedDeckEntries([orphanRad, orphanKanji, kSchool]);
    expect(nodes.map((n) => `${n.kind}:${n.id}`)).toEqual([
      "radical:r_orphan",
      "kanji:k_orphan",
      "kanji:k_kou",
    ]);
    expect(computeDeckKindCounts(nodes)).toEqual({ radicals: 1, kanji: 2, vocab: 0 });
    expect(flattenDeckRadicalsWithParent(nodes)).toEqual([
      { item: orphanRad, parentEntryId: null, parentKanjiChar: null },
    ]);
    expect(computeDetachOrderIds([orphanRad, orphanKanji, kSchool], "r_orphan")).toEqual([
      "r_orphan",
      "k_orphan",
      "k_kou",
    ]);
  });
});
