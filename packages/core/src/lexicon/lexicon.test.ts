import { describe, expect, it } from "vitest";
import type { KanjiMeaning, KanjiReading } from "../api/client.js";
import {
  COMPONENT_POSITIONS,
  countActiveKanjiFilters,
  countActiveRadicalFilters,
  countSecondaryKanjiFilters,
  countSecondaryRadicalFilters,
  formatReadingDisplay,
  groupKanjiReadings,
  isLocaleFallback,
  JLPT_LEVELS,
  JOYO_GRADES,
  KANJI_SORT_OPTIONS,
  LEXICON_VIEW_MODES,
  parseKanjiFilters,
  parseRadicalFilters,
  RADICAL_POSITIONS,
  RIKU_SHO_TYPES,
  serializeKanjiFilters,
  serializeRadicalFilters,
  splitKanjiMeanings,
  toKanjiListParams,
  toRadicalListParams,
} from "./index.js";

describe("lexicon constants", () => {
  it("exposes expected domain option lists", () => {
    expect(JLPT_LEVELS).toEqual([5, 4, 3, 2, 1]);
    expect(JOYO_GRADES).toEqual([1, 2, 3, 4, 5, 6, 8]);
    expect(RIKU_SHO_TYPES).toEqual([
      "pictograph",
      "ideograph",
      "compound_ideograph",
      "phono_semantic",
      "derivative",
      "borrowing",
    ]);
    expect(KANJI_SORT_OPTIONS).toEqual(["id", "strokes", "jlpt", "frequency"]);
    expect(RADICAL_POSITIONS).toEqual([
      "hen",
      "tsukuri",
      "kanmuri",
      "ashi",
      "tare",
      "nyou",
      "kamae",
      "standalone",
    ]);
    expect(COMPONENT_POSITIONS).toEqual([
      "hen",
      "tsukuri",
      "kanmuri",
      "ashi",
      "tare",
      "nyou",
      "kamae",
      "inside",
    ]);
    expect(LEXICON_VIEW_MODES).toEqual(["rows", "grid"]);
  });
});

describe("kanji filter helpers", () => {
  it("parses valid entries and drops invalid bounds or unknown values", () => {
    const parsed = parseKanjiFilters([
      ["q", "  海  "],
      ["jlpt", "4"],
      ["grade", "2"],
      ["minStrokes", "1"],
      ["maxStrokes", "64"],
      ["compositionType", "phono_semantic"],
      ["radicalId", "rad_mizu"],
      ["componentId", "comp_mai"],
      ["phoneticId", "phon_mai"],
      ["sort", "frequency"],
      ["unknown", "ignored"],
    ]);

    expect(parsed).toEqual({
      q: "海",
      jlpt: 4,
      grade: 2,
      minStrokes: 1,
      maxStrokes: 64,
      compositionType: "phono_semantic",
      radicalId: "rad_mizu",
      componentId: "comp_mai",
      phoneticId: "phon_mai",
      sort: "frequency",
    });

    const invalid = parseKanjiFilters([
      ["q", "   "],
      ["jlpt", "0"],
      ["jlpt", "6"],
      ["jlpt", "5abc"],
      ["grade", "9"],
      ["minStrokes", "0"],
      ["maxStrokes", "65"],
      ["compositionType", "made_up"],
      ["sort", "id"],
      ["sort", "bogus"],
    ]);
    expect(invalid).toEqual({});
  });

  it("serializes, converts to API params, and counts primary and secondary filters", () => {
    const state = {
      q: "water",
      jlpt: 5 as const,
      grade: 1,
      minStrokes: 4,
      maxStrokes: 12,
      compositionType: "pictograph" as const,
      radicalId: "rad_mizu",
      sort: "strokes" as const,
    };

    const serialized = serializeKanjiFilters(state);
    expect(serialized).toEqual([
      ["q", "water"],
      ["jlpt", "5"],
      ["grade", "1"],
      ["minStrokes", "4"],
      ["maxStrokes", "12"],
      ["compositionType", "pictograph"],
      ["radicalId", "rad_mizu"],
      ["sort", "strokes"],
    ]);
    expect(parseKanjiFilters(serialized)).toEqual(state);

    expect(toKanjiListParams(state, "de", "cur_1", 24)).toEqual({
      locale: "de",
      q: "water",
      jlpt: 5,
      grade: 1,
      minStrokes: 4,
      maxStrokes: 12,
      compositionType: "pictograph",
      radicalId: "rad_mizu",
      sort: "strokes",
      cursor: "cur_1",
      limit: 24,
    });

    expect(countSecondaryKanjiFilters(state)).toBe(4);
    expect(countActiveKanjiFilters(state)).toBe(7);
    expect(countActiveKanjiFilters({ sort: "frequency" })).toBe(0);
    expect(serializeKanjiFilters({ sort: "id" })).toEqual([]);
  });
});

describe("radical filter helpers", () => {
  it("parses valid entries and rejects out-of-range numbers", () => {
    const parsed = parseRadicalFilters([
      ["q", " water "],
      ["kangxiOnly", "true"],
      ["strokes", "3"],
      ["position", "hen"],
      ["kangxiNumber", "85"],
      ["canonicalRadicalId", "rad_mizu"],
    ]);

    expect(parsed).toEqual({
      q: "water",
      kangxiOnly: true,
      strokes: 3,
      position: "hen",
      kangxiNumber: 85,
      canonicalRadicalId: "rad_mizu",
    });

    expect(parseRadicalFilters([["kangxiOnly", "1"]])).toEqual({ kangxiOnly: true });

    const invalid = parseRadicalFilters([
      ["kangxiOnly", "false"],
      ["strokes", "0"],
      ["strokes", "33"],
      ["position", "inside"],
      ["kangxiNumber", "0"],
      ["kangxiNumber", "215"],
    ]);
    expect(invalid).toEqual({});
  });

  it("serializes, converts to API params, and counts active/secondary filters", () => {
    const state = {
      q: "water",
      kangxiOnly: true,
      strokes: 3,
      position: "hen" as const,
      kangxiNumber: 85,
      canonicalRadicalId: "rad_mizu",
    };

    const serialized = serializeRadicalFilters(state);
    expect(serialized).toEqual([
      ["q", "water"],
      ["kangxiOnly", "true"],
      ["strokes", "3"],
      ["position", "hen"],
      ["kangxiNumber", "85"],
      ["canonicalRadicalId", "rad_mizu"],
    ]);
    expect(parseRadicalFilters(serialized)).toEqual(state);

    expect(toRadicalListParams(state, "en", "cur_r", 40)).toEqual({
      locale: "en",
      q: "water",
      kangxiOnly: true,
      strokes: 3,
      position: "hen",
      kangxiNumber: 85,
      canonicalRadicalId: "rad_mizu",
      cursor: "cur_r",
      limit: 40,
    });

    expect(countSecondaryRadicalFilters(state)).toBe(2);
    expect(countActiveRadicalFilters(state)).toBe(6);
    expect(countActiveRadicalFilters({ kangxiOnly: false })).toBe(0);
  });
});

describe("display helpers", () => {
  it("groups and sorts readings primary-first then sortOrder without mutating input", () => {
    const readings: KanjiReading[] = [
      { type: "on", reading: "スイ", okurigana: "", isPrimary: false, isJoyo: true, sortOrder: 1 },
      { type: "on", reading: "カイ", okurigana: "", isPrimary: true, isJoyo: true, sortOrder: 2 },
      { type: "kun", reading: "うみ", okurigana: "", isPrimary: true, isJoyo: true, sortOrder: 0 },
      {
        type: "kun",
        reading: "あま",
        okurigana: "る",
        isPrimary: false,
        isJoyo: false,
        sortOrder: 1,
      },
      {
        type: "nanori",
        reading: "み",
        okurigana: "",
        isPrimary: false,
        isJoyo: false,
        sortOrder: 0,
      },
    ];
    const snapshot = readings.slice();

    const grouped = groupKanjiReadings(readings);
    expect(readings).toEqual(snapshot);
    expect(grouped.on.map((r) => r.reading)).toEqual(["カイ", "スイ"]);
    expect(grouped.kun.map((r) => formatReadingDisplay(r))).toEqual(["うみ", "あま.る"]);
    expect(grouped.nanori.map((r) => r.reading)).toEqual(["み"]);
  });

  it("splits meanings into primary and secondary sorted by sortOrder", () => {
    const meanings: KanjiMeaning[] = [
      { text: "ocean", isPrimary: false, sortOrder: 2 },
      { text: "sea", isPrimary: true, sortOrder: 1 },
      { text: "deep water", isPrimary: false, sortOrder: 0 },
      { text: "water", isPrimary: true, sortOrder: 0 },
    ];

    const split = splitKanjiMeanings(meanings);
    expect(split.primary.map((m) => m.text)).toEqual(["water", "sea"]);
    expect(split.secondary.map((m) => m.text)).toEqual(["deep water", "ocean"]);
  });

  it("detects locale fallback accurately", () => {
    expect(isLocaleFallback("de", "en")).toBe(true);
    expect(isLocaleFallback("de", "de")).toBe(false);
    expect(isLocaleFallback("en", "EN")).toBe(false);
    expect(isLocaleFallback("de", "")).toBe(false);
  });
});
