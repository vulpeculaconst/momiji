import { describe, expect, it } from "vitest";
import { entryKindSupportsReadings, OVERLAY_LIMITS, parseVocabReading } from "../overlays/index.js";
import {
  buildVocabPreviewCopy,
  formatVocabListPOS,
  getDefaultVocabSortOrder,
  getEffectiveVocabSort,
  getEffectiveVocabSortOrder,
  getVocabPOSCodeI18nKey,
  parseVocabFilters,
  serializeVocabFilters,
  toVocabListParams,
} from "./vocab.js";

describe("vocab domain helpers", () => {
  it("omits duplicate reading on kana-first words and surfaces alternate kanji inline", () => {
    const preview = buildVocabPreviewCopy({
      displayForm: "おいしい",
      primaryReading: "おいしい",
      usuallyKana: true,
      kanjiForms: ["美味しい"],
      primaryGlosses: ["delicious", "tasty"],
      pos: ["adj-i"],
    });
    expect(preview.readingText).toBe("");
    expect(preview.altKanjiText).toBe("美味しい");
    expect(preview.glossText).toBe("delicious; tasty");
    expect(preview.posCategories).toEqual(["i_adjective"]);
  });

  it("shows reading on kanji headwords and suppresses redundant transitivity tags", () => {
    const preview = buildVocabPreviewCopy({
      displayForm: "食べる",
      primaryReading: "たべる",
      usuallyKana: false,
      kanjiForms: ["食べる"],
      primaryGlosses: ["to eat"],
      pos: ["v1", "vt", "n"],
    });
    expect(preview.readingText).toBe("たべる");
    expect(preview.altKanjiText).toBe("");
    expect(preview.posCategories).toEqual(["verb", "noun"]);
    expect(formatVocabListPOS(["vt", "vi", "v5r", "vs", "n"])).toEqual(["verb", "noun"]);
  });

  it("maps JMdict POS codes to approachable i18n keys with category fallback", () => {
    expect(getVocabPOSCodeI18nKey("v1")).toEqual({ type: "code", key: "vocab.pos_code.v1" });
    expect(getVocabPOSCodeI18nKey("v5r")).toEqual({ type: "code", key: "vocab.pos_code.v5" });
    expect(getVocabPOSCodeI18nKey("adj-i")).toEqual({ type: "code", key: "vocab.pos_code.adj_i" });
    expect(getVocabPOSCodeI18nKey("obscure-tag")).toBeNull();
  });

  it("round-trips vocab filters and defaults commonOnly=true in API params", () => {
    const parsed = parseVocabFilters([
      ["q", "eat"],
      ["pos", "verb"],
      ["jlpt", "5"],
      ["sort", "frequency"],
    ]);
    expect(toVocabListParams(parsed, "en", undefined, 24)).toEqual({
      locale: "en",
      q: "eat",
      commonOnly: true,
      pos: ["verb"],
      jlpt: [5],
      sort: "frequency",
      limit: 24,
    });
    expect(serializeVocabFilters({ ...parsed, commonOnly: false, sort: "jlpt" })).toEqual([
      ["q", "eat"],
      ["commonOnly", "false"],
      ["pos", "verb"],
      ["jlpt", "5"],
      ["sort", "jlpt"],
    ]);
  });

  it("validates flat kana vocab readings and bumps maxMeaningRules to 200", () => {
    expect(OVERLAY_LIMITS.maxMeaningRules).toBe(200);
    expect(entryKindSupportsReadings("vocab")).toBe(true);
    expect(entryKindSupportsReadings("kanji")).toBe(true);
    expect(entryKindSupportsReadings("radical")).toBe(false);

    expect(parseVocabReading("パー・ティ")).toEqual({
      ok: true,
      reading: "パー・ティ",
      okurigana: "",
    });
    expect(parseVocabReading("ヷイオリン")).toEqual({
      ok: true,
      reading: "ヷイオリン",
      okurigana: "",
    });
    expect(parseVocabReading("た.べる")).toEqual({ ok: false, reason: "invalid" });
    expect(parseVocabReading("taberu")).toEqual({ ok: false, reason: "invalid" });
  });

  it("resolves effective vocab sort and default sort directions", () => {
    expect(getEffectiveVocabSort({})).toBe("frequency");
    expect(getEffectiveVocabSort({ q: "食べる" })).toBe("relevance");
    expect(getEffectiveVocabSort({ q: "食べる", sort: "jlpt" })).toBe("jlpt");

    expect(getDefaultVocabSortOrder("relevance")).toBeUndefined();
    expect(getDefaultVocabSortOrder("frequency")).toBe("asc");
    expect(getDefaultVocabSortOrder("jlpt")).toBe("desc");
    expect(getDefaultVocabSortOrder("id")).toBe("asc");

    expect(getEffectiveVocabSortOrder({})).toBe("asc");
    expect(getEffectiveVocabSortOrder({ q: "食べる" })).toBeUndefined();
    expect(getEffectiveVocabSortOrder({ sort: "jlpt" })).toBe("desc");
    expect(getEffectiveVocabSortOrder({ sort: "jlpt", order: "asc" })).toBe("asc");
  });
});
