import { describe, expect, it } from "vitest";
import type { KanjiMeaning, KanjiReading } from "../api/client.js";
import {
  appendSearchSnippet,
  buildKanjiPreviewCopy,
  buildLexiconPath,
  buildLexiconScopeSwitchPath,
  buildLexiconSearchEntries,
  COMPONENT_POSITIONS,
  countActiveKanjiFilters,
  countActiveLexiconAllFilters,
  countActiveRadicalFilters,
  countSecondaryKanjiFilters,
  countSecondaryRadicalFilters,
  formatRadicalDisplayGlyph,
  formatRadicalLabel,
  formatReadingDisplay,
  formatStrokeBadge,
  getDefaultKanjiSortOrder,
  getDefaultLexiconAllSortOrder,
  getDefaultRadicalSortOrder,
  getEffectiveKanjiSort,
  getEffectiveKanjiSortOrder,
  getEffectiveLexiconAllSort,
  getEffectiveLexiconAllSortOrder,
  getEffectiveRadicalSort,
  getEffectiveRadicalSortOrder,
  getPositionIconName,
  getRikushoIconName,
  groupKanjiReadings,
  isLexiconViewMode,
  isLocaleFallback,
  isSafeHttpUrl,
  JLPT_LEVELS,
  JOYO_GRADES,
  KANJI_SORT_OPTIONS,
  KNOWN_POSITIONS,
  LEXICON_ALL_SORT_OPTIONS,
  LEXICON_KIND_PARAMS,
  LEXICON_PAGE_SIZE,
  LEXICON_SCOPES,
  LEXICON_VIEW_MODE_STORAGE_KEY,
  LEXICON_VIEW_MODES,
  lexiconKeys,
  parseKanjiFilters,
  parseLexiconAllFilters,
  parseLexiconScope,
  parseRadicalFilters,
  parseSvgPathStartPoint,
  RADICAL_POSITIONS,
  RADICAL_SORT_OPTIONS,
  RIKU_SHO_TYPES,
  SORT_ORDER_OPTIONS,
  SPOTLIGHT_INITIAL_EMPTY_LIMIT,
  SPOTLIGHT_INITIAL_SEARCH_LIMIT,
  SPOTLIGHT_SUBSEQUENT_LIMIT,
  STROKE_BANDS,
  serializeKanjiFilters,
  serializeLexiconAllFilters,
  serializeRadicalFilters,
  splitKanjiMeanings,
  toKanjiListParams,
  toLexiconEntryListParams,
  toLexiconKindParam,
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
    expect(KANJI_SORT_OPTIONS).toEqual(["relevance", "frequency", "strokes", "jlpt", "id"]);
    expect(RADICAL_SORT_OPTIONS).toEqual(["relevance", "kangxi", "strokes", "id"]);
    expect(LEXICON_ALL_SORT_OPTIONS).toEqual(["relevance", "strokes", "id"]);
    expect(SORT_ORDER_OPTIONS).toEqual(["asc", "desc"]);
    expect(LEXICON_SCOPES).toEqual(["all", "kanji", "radicals", "vocab"]);
    expect(LEXICON_KIND_PARAMS).toEqual(["kanji", "radical", "vocab"]);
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
  it("parses valid entries including repeated and comma-separated jlpt levels and drops invalid values", () => {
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
      jlpt: [4],
      grade: 2,
      minStrokes: 1,
      maxStrokes: 64,
      compositionType: "phono_semantic",
      radicalId: "rad_mizu",
      componentId: "comp_mai",
      phoneticId: "phon_mai",
      sort: "frequency",
    });

    // Repeated jlpt params, comma-separated manual input, duplicates, and out-of-range values
    // normalize to deduplicated canonical descending order (5..1).
    expect(
      parseKanjiFilters([
        ["jlpt", "2"],
        ["jlpt", "5,4"],
        ["jlpt", "4"],
        ["jlpt", "0"],
        ["jlpt", "6"],
        ["jlpt", "1, 5"],
      ]),
    ).toEqual({ jlpt: [5, 4, 2, 1] });

    const invalid = parseKanjiFilters([
      ["q", "   "],
      ["jlpt", "0"],
      ["jlpt", "6"],
      ["jlpt", "5abc"],
      ["jlpt", "0,6,abc"],
      ["grade", "9"],
      ["minStrokes", "0"],
      ["maxStrokes", "65"],
      ["compositionType", "made_up"],
      ["sort", "bogus"],
    ]);
    expect(invalid).toEqual({});
    expect(parseKanjiFilters([["sort", "id"]])).toEqual({ sort: "id" });
    expect(parseKanjiFilters([["sort", "relevance"]])).toEqual({ sort: "relevance" });
  });

  it("serializes, converts to API params, and counts primary and secondary filters", () => {
    const state = {
      q: "water",
      jlpt: [5, 4] as const,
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
      ["jlpt", "4"],
      ["grade", "1"],
      ["minStrokes", "4"],
      ["maxStrokes", "12"],
      ["compositionType", "pictograph"],
      ["radicalId", "rad_mizu"],
      ["sort", "strokes"],
    ]);
    expect(parseKanjiFilters(serialized)).toEqual(state);

    // Single JLPT stays compact and unsorted/duplicate input normalizes descending.
    expect(serializeKanjiFilters({ jlpt: [5] })).toEqual([["jlpt", "5"]]);
    expect(serializeKanjiFilters({ jlpt: [2, 5, 2] })).toEqual([
      ["jlpt", "5"],
      ["jlpt", "2"],
    ]);
    expect(serializeKanjiFilters({ jlpt: [] })).toEqual([]);
    expect(buildLexiconPath("kanji", serializeKanjiFilters({ jlpt: [5, 4] }))).toBe(
      "/lexicon?kind=kanji&jlpt=5&jlpt=4",
    );

    expect(toKanjiListParams(state, "de", "cur_1", 24)).toEqual({
      locale: "de",
      q: "water",
      jlpt: [5, 4],
      grade: 1,
      minStrokes: 4,
      maxStrokes: 12,
      compositionType: "pictograph",
      radicalId: "rad_mizu",
      sort: "strokes",
      cursor: "cur_1",
      limit: 24,
    });
    expect(toKanjiListParams({ jlpt: [] }, "en")).toEqual({ locale: "en" });

    expect(countSecondaryKanjiFilters(state)).toBe(4);
    expect(countActiveKanjiFilters(state)).toBe(7);
    expect(countActiveKanjiFilters({ jlpt: [] })).toBe(0);
    expect(countActiveKanjiFilters({ sort: "frequency" })).toBe(0);
    expect(serializeKanjiFilters({ sort: "id" })).toEqual([["sort", "id"]]);
    expect(serializeKanjiFilters({ sort: undefined })).toEqual([]);
    expect(toKanjiListParams({ sort: "id" }, "en")).toEqual({ locale: "en", sort: "id" });
    expect(toKanjiListParams({}, "en")).toEqual({ locale: "en" });

    expect(getEffectiveKanjiSort({})).toBe("frequency");
    expect(getEffectiveKanjiSort({ q: "   " })).toBe("frequency");
    expect(getEffectiveKanjiSort({ q: "water" })).toBe("relevance");
    expect(getEffectiveKanjiSort({ q: "water", sort: "id" })).toBe("id");
    expect(getEffectiveKanjiSort({ sort: "strokes" })).toBe("strokes");
  });

  it("handles kanji sort order defaults, parsing, serialization, and API params", () => {
    expect(getDefaultKanjiSortOrder("relevance")).toBeUndefined();
    expect(getDefaultKanjiSortOrder("jlpt")).toBe("desc");
    expect(getDefaultKanjiSortOrder("frequency")).toBe("asc");
    expect(getDefaultKanjiSortOrder("strokes")).toBe("asc");
    expect(getDefaultKanjiSortOrder("id")).toBe("asc");

    expect(getEffectiveKanjiSortOrder({})).toBe("asc");
    expect(getEffectiveKanjiSortOrder({ order: "desc" })).toBe("desc");
    expect(getEffectiveKanjiSortOrder({ sort: "jlpt" })).toBe("desc");
    expect(getEffectiveKanjiSortOrder({ sort: "jlpt", order: "asc" })).toBe("asc");
    expect(getEffectiveKanjiSortOrder({ q: "water" })).toBeUndefined();
    expect(getEffectiveKanjiSortOrder({ q: "water", order: "desc" })).toBeUndefined();
    expect(getEffectiveKanjiSortOrder({ q: "water", sort: "strokes" })).toBe("asc");
    expect(getEffectiveKanjiSortOrder({ q: "water", sort: "strokes", order: "desc" })).toBe("desc");
    expect(getEffectiveKanjiSortOrder({ sort: "relevance", order: "asc" })).toBeUndefined();

    expect(parseKanjiFilters([["order", " desc "]])).toEqual({ order: "desc" });
    expect(parseKanjiFilters([["order", "asc"]])).toEqual({ order: "asc" });
    expect(
      parseKanjiFilters([
        ["order", "sideways"],
        ["order", "ASC"],
      ]),
    ).toEqual({});

    // Emit order only when non-default and not sorting by relevance.
    expect(serializeKanjiFilters({ order: "desc" })).toEqual([["order", "desc"]]);
    expect(serializeKanjiFilters({ order: "asc" })).toEqual([]);
    expect(serializeKanjiFilters({ sort: "jlpt", order: "desc" })).toEqual([["sort", "jlpt"]]);
    expect(serializeKanjiFilters({ sort: "jlpt", order: "asc" })).toEqual([
      ["sort", "jlpt"],
      ["order", "asc"],
    ]);
    expect(serializeKanjiFilters({ q: "water", order: "desc" })).toEqual([["q", "water"]]);
    expect(serializeKanjiFilters({ sort: "relevance", order: "asc" })).toEqual([
      ["sort", "relevance"],
    ]);
    expect(serializeKanjiFilters({ q: "water", sort: "strokes", order: "desc" })).toEqual([
      ["q", "water"],
      ["sort", "strokes"],
      ["order", "desc"],
    ]);

    expect(toKanjiListParams({ order: "desc" }, "en")).toEqual({ locale: "en", order: "desc" });
    expect(toKanjiListParams({ order: "asc" }, "en")).toEqual({ locale: "en" });
    expect(toKanjiListParams({ sort: "jlpt", order: "desc" }, "en")).toEqual({
      locale: "en",
      sort: "jlpt",
    });
    expect(toKanjiListParams({ sort: "jlpt", order: "asc" }, "en")).toEqual({
      locale: "en",
      sort: "jlpt",
      order: "asc",
    });
    expect(toKanjiListParams({ q: "water", order: "desc" }, "en")).toEqual({
      locale: "en",
      q: "water",
    });
    expect(toKanjiListParams({ sort: "relevance", order: "asc" }, "en")).toEqual({
      locale: "en",
      sort: "relevance",
    });
    expect(countActiveKanjiFilters({ order: "desc" })).toBe(0);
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
      ["sort", "id"],
    ]);

    expect(parsed).toEqual({
      q: "water",
      kangxiOnly: true,
      strokes: 3,
      position: "hen",
      kangxiNumber: 85,
      canonicalRadicalId: "rad_mizu",
      sort: "id",
    });

    expect(parseRadicalFilters([["kangxiOnly", "1"]])).toEqual({ kangxiOnly: true });
    expect(parseRadicalFilters([["sort", "relevance"]])).toEqual({ sort: "relevance" });

    const invalid = parseRadicalFilters([
      ["kangxiOnly", "false"],
      ["strokes", "0"],
      ["strokes", "33"],
      ["position", "inside"],
      ["kangxiNumber", "0"],
      ["kangxiNumber", "215"],
      ["sort", "jlpt"],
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
      sort: "strokes" as const,
    };

    const serialized = serializeRadicalFilters(state);
    expect(serialized).toEqual([
      ["q", "water"],
      ["kangxiOnly", "true"],
      ["strokes", "3"],
      ["position", "hen"],
      ["kangxiNumber", "85"],
      ["canonicalRadicalId", "rad_mizu"],
      ["sort", "strokes"],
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
      sort: "strokes",
      cursor: "cur_r",
      limit: 40,
    });
    expect(toRadicalListParams({ sort: "id" }, "en")).toEqual({ locale: "en", sort: "id" });
    expect(toRadicalListParams({}, "en")).toEqual({ locale: "en" });

    expect(countSecondaryRadicalFilters(state)).toBe(2);
    expect(countActiveRadicalFilters(state)).toBe(6);
    expect(countActiveRadicalFilters({ kangxiOnly: false, sort: "kangxi" })).toBe(0);

    expect(getEffectiveRadicalSort({})).toBe("kangxi");
    expect(getEffectiveRadicalSort({ q: "  " })).toBe("kangxi");
    expect(getEffectiveRadicalSort({ q: "mizu" })).toBe("relevance");
    expect(getEffectiveRadicalSort({ q: "mizu", sort: "id" })).toBe("id");
    expect(getEffectiveRadicalSort({ sort: "strokes" })).toBe("strokes");
  });

  it("handles radical sort order defaults, parsing, serialization, and API params", () => {
    expect(getDefaultRadicalSortOrder("relevance")).toBeUndefined();
    expect(getDefaultRadicalSortOrder("kangxi")).toBe("asc");
    expect(getDefaultRadicalSortOrder("strokes")).toBe("asc");
    expect(getDefaultRadicalSortOrder("id")).toBe("asc");

    expect(getEffectiveRadicalSortOrder({})).toBe("asc");
    expect(getEffectiveRadicalSortOrder({ order: "desc" })).toBe("desc");
    expect(getEffectiveRadicalSortOrder({ sort: "strokes" })).toBe("asc");
    expect(getEffectiveRadicalSortOrder({ sort: "strokes", order: "desc" })).toBe("desc");
    expect(getEffectiveRadicalSortOrder({ q: "mizu" })).toBeUndefined();
    expect(getEffectiveRadicalSortOrder({ q: "mizu", order: "desc" })).toBeUndefined();
    expect(getEffectiveRadicalSortOrder({ q: "mizu", sort: "id", order: "desc" })).toBe("desc");
    expect(getEffectiveRadicalSortOrder({ sort: "relevance", order: "asc" })).toBeUndefined();

    expect(parseRadicalFilters([["order", " desc "]])).toEqual({ order: "desc" });
    expect(parseRadicalFilters([["order", "asc"]])).toEqual({ order: "asc" });
    expect(parseRadicalFilters([["order", "bogus"]])).toEqual({});

    expect(serializeRadicalFilters({ order: "desc" })).toEqual([["order", "desc"]]);
    expect(serializeRadicalFilters({ order: "asc" })).toEqual([]);
    expect(serializeRadicalFilters({ sort: "strokes", order: "desc" })).toEqual([
      ["sort", "strokes"],
      ["order", "desc"],
    ]);
    expect(serializeRadicalFilters({ sort: "strokes", order: "asc" })).toEqual([
      ["sort", "strokes"],
    ]);
    expect(serializeRadicalFilters({ q: "mizu", order: "desc" })).toEqual([["q", "mizu"]]);
    expect(serializeRadicalFilters({ sort: "relevance", order: "desc" })).toEqual([
      ["sort", "relevance"],
    ]);

    expect(toRadicalListParams({ order: "desc" }, "en")).toEqual({ locale: "en", order: "desc" });
    expect(toRadicalListParams({ order: "asc" }, "en")).toEqual({ locale: "en" });
    expect(toRadicalListParams({ sort: "id", order: "desc" }, "en")).toEqual({
      locale: "en",
      sort: "id",
      order: "desc",
    });
    expect(toRadicalListParams({ q: "mizu", order: "desc" }, "en")).toEqual({
      locale: "en",
      q: "mizu",
    });
    expect(countActiveRadicalFilters({ order: "desc" })).toBe(0);
  });
});

describe("lexicon all filter helpers", () => {
  it("parses, serializes, converts to API params, and counts active filters cleanly", () => {
    const parsed = parseLexiconAllFilters([
      ["q", "  on:ichi  "],
      ["minStrokes", "4"],
      ["maxStrokes", "12"],
      ["sort", "id"],
      ["order", "desc"],
      ["unknown", "ignored"],
    ]);
    expect(parsed).toEqual({
      q: "on:ichi",
      minStrokes: 4,
      maxStrokes: 12,
      sort: "id",
      order: "desc",
    });
    expect(serializeLexiconAllFilters(parsed)).toEqual([
      ["q", "on:ichi"],
      ["minStrokes", "4"],
      ["maxStrokes", "12"],
      ["sort", "id"],
      ["order", "desc"],
    ]);
    expect(countActiveLexiconAllFilters(parsed)).toBe(3);

    expect(toLexiconEntryListParams(parsed, "de", "cur_all", 24)).toEqual({
      locale: "de",
      q: "on:ichi",
      minStrokes: 4,
      maxStrokes: 12,
      sort: "id",
      order: "desc",
      cursor: "cur_all",
      limit: 24,
    });

    // Legacy ?strokes=N remains backwards-compatible as an exact stroke range.
    expect(parseLexiconAllFilters([["strokes", "12"]])).toEqual({
      minStrokes: 12,
      maxStrokes: 12,
    });
    expect(
      parseLexiconAllFilters([
        ["strokes", "12"],
        ["minStrokes", "4"],
      ]),
    ).toEqual({ minStrokes: 4 });

    expect(
      parseLexiconAllFilters([
        ["q", "   "],
        ["minStrokes", "0"],
        ["maxStrokes", "65"],
        ["sort", "jlpt"],
        ["order", "sideways"],
      ]),
    ).toEqual({});
    expect(serializeLexiconAllFilters({ sort: "strokes", order: "asc" })).toEqual([
      ["sort", "strokes"],
    ]);
    expect(serializeLexiconAllFilters({ q: "water", order: "desc" })).toEqual([["q", "water"]]);
    expect(countActiveLexiconAllFilters({ sort: "id", order: "desc" })).toBe(0);

    expect(getEffectiveLexiconAllSort({})).toBe("strokes");
    expect(getEffectiveLexiconAllSort({ q: "water" })).toBe("relevance");
    expect(getEffectiveLexiconAllSort({ q: "water", sort: "id" })).toBe("id");
    expect(getDefaultLexiconAllSortOrder("relevance")).toBeUndefined();
    expect(getDefaultLexiconAllSortOrder("strokes")).toBe("asc");
    expect(getDefaultLexiconAllSortOrder("id")).toBe("asc");
    expect(getEffectiveLexiconAllSortOrder({})).toBe("asc");
    expect(getEffectiveLexiconAllSortOrder({ q: "water" })).toBeUndefined();
    expect(getEffectiveLexiconAllSortOrder({ q: "water", sort: "strokes", order: "desc" })).toBe(
      "desc",
    );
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

describe("lexicon scope and URL helpers", () => {
  it("parses canonical kind values and query entry iterables safely", () => {
    expect(parseLexiconScope(undefined)).toBe("all");
    expect(parseLexiconScope(null)).toBe("all");
    expect(parseLexiconScope("")).toBe("all");
    expect(parseLexiconScope("all")).toBe("all");
    expect(parseLexiconScope("kanji")).toBe("kanji");
    expect(parseLexiconScope("  KANJI  ")).toBe("kanji");
    expect(parseLexiconScope("radical")).toBe("radicals");
    expect(parseLexiconScope("radicals")).toBe("all");
    expect(parseLexiconScope("vocab")).toBe("vocab");
    expect(parseLexiconScope("unknown")).toBe("all");

    expect(parseLexiconScope([["q", "water"]])).toBe("all");
    expect(
      parseLexiconScope([
        ["kind", "kanji"],
        ["jlpt", "5"],
      ]),
    ).toBe("kanji");
    expect(
      parseLexiconScope([
        ["kind", "radical"],
        ["strokes", "3"],
      ]),
    ).toBe("radicals");
    expect(parseLexiconScope([["kind", "bogus"]])).toBe("all");
  });

  it("maps scopes to canonical kind params, query entries, and /lexicon paths", () => {
    expect(toLexiconKindParam("all")).toBeUndefined();
    expect(toLexiconKindParam("kanji")).toBe("kanji");
    expect(toLexiconKindParam("radicals")).toBe("radical");
    expect(toLexiconKindParam("vocab")).toBe("vocab");

    expect(buildLexiconSearchEntries("all")).toEqual([]);
    expect(
      buildLexiconSearchEntries("all", [
        ["kind", "kanji"],
        ["q", "water"],
      ]),
    ).toEqual([["q", "water"]]);
    expect(
      buildLexiconSearchEntries("kanji", [
        ["kind", "radical"],
        ["q", "water"],
        ["jlpt", "5"],
      ]),
    ).toEqual([
      ["kind", "kanji"],
      ["q", "water"],
      ["jlpt", "5"],
    ]);
    expect(buildLexiconSearchEntries("radicals", [["strokes", "3"]])).toEqual([
      ["kind", "radical"],
      ["strokes", "3"],
    ]);

    expect(buildLexiconPath("all")).toBe("/lexicon");
    expect(buildLexiconPath("kanji")).toBe("/lexicon?kind=kanji");
    expect(buildLexiconPath("radicals")).toBe("/lexicon?kind=radical");
    expect(buildLexiconPath("vocab", [["q", "水"]])).toBe("/lexicon?kind=vocab&q=%E6%B0%B4");
    expect(
      buildLexiconPath(
        "kanji",
        serializeKanjiFilters({ q: "on:ichi", minStrokes: 1, maxStrokes: 1 }),
      ),
    ).toBe("/lexicon?kind=kanji&q=on%3Aichi&minStrokes=1&maxStrokes=1");
    expect(buildLexiconPath("radicals", serializeRadicalFilters({ q: "water", strokes: 3 }))).toBe(
      "/lexicon?kind=radical&q=water&strokes=3",
    );
    expect(buildLexiconPath("all", serializeLexiconAllFilters({ q: "on:ichi" }))).toBe(
      "/lexicon?q=on%3Aichi",
    );
  });

  it("switches scopes while preserving q and compatible stroke filters", () => {
    expect(
      buildLexiconScopeSwitchPath("all", "kanji", [
        ["q", "on:ichi"],
        ["strokes", "1"],
      ]),
    ).toBe("/lexicon?kind=kanji&q=on%3Aichi&minStrokes=1&maxStrokes=1");

    expect(
      buildLexiconScopeSwitchPath("all", "kanji", [
        ["q", "water"],
        ["minStrokes", "4"],
        ["maxStrokes", "8"],
      ]),
    ).toBe("/lexicon?kind=kanji&q=water&minStrokes=4&maxStrokes=8");

    expect(
      buildLexiconScopeSwitchPath("kanji", "radicals", [
        ["kind", "kanji"],
        ["q", "on:ichi"],
        ["minStrokes", "1"],
        ["maxStrokes", "1"],
      ]),
    ).toBe("/lexicon?kind=radical&q=on%3Aichi&strokes=1");

    expect(
      buildLexiconScopeSwitchPath("kanji", "radicals", [
        ["kind", "kanji"],
        ["q", "complex"],
        ["minStrokes", "35"],
        ["maxStrokes", "35"],
      ]),
    ).toBe("/lexicon?kind=radical&q=complex");

    expect(
      buildLexiconScopeSwitchPath("kanji", "vocab", [
        ["q", "水"],
        ["minStrokes", "4"],
      ]),
    ).toBe("/lexicon?kind=vocab&q=%E6%B0%B4");

    expect(
      buildLexiconScopeSwitchPath("radicals", "all", [
        ["kind", "radical"],
        ["q", "water"],
        ["strokes", "3"],
      ]),
    ).toBe("/lexicon?q=water&minStrokes=3&maxStrokes=3");

    expect(
      buildLexiconScopeSwitchPath("kanji", "all", [
        ["kind", "kanji"],
        ["jlpt", "5"],
        ["minStrokes", "4"],
        ["maxStrokes", "8"],
      ]),
    ).toBe("/lexicon?minStrokes=4&maxStrokes=8");

    expect(
      buildLexiconScopeSwitchPath("all", "radicals", [
        ["q", "water"],
        ["minStrokes", "4"],
        ["maxStrokes", "8"],
      ]),
    ).toBe("/lexicon?kind=radical&q=water");
  });

  it("extracts leading M/m start coordinates from KanjiVG SVG paths", () => {
    expect(parseSvgPathStartPoint("M19.75,38.11c2.5,0.64,5.38,0.55,8,0.29")).toEqual({
      x: 19.75,
      y: 38.11,
    });
    expect(parseSvgPathStartPoint("  m 52.5 14.25 L 52.5 89.5")).toEqual({
      x: 52.5,
      y: 14.25,
    });
    expect(parseSvgPathStartPoint("M.5-10.25L20,30")).toEqual({
      x: 0.5,
      y: -10.25,
    });
    expect(parseSvgPathStartPoint("M1.5e1,2.5e1L30,40")).toEqual({
      x: 15,
      y: 25,
    });
    expect(parseSvgPathStartPoint("M10.5.25L20,30")).toEqual({
      x: 10.5,
      y: 0.25,
    });
    expect(parseSvgPathStartPoint("M.5.5")).toEqual({ x: 0.5, y: 0.5 });
    expect(parseSvgPathStartPoint("M+10\n+20")).toEqual({ x: 10, y: 20 });
    expect(parseSvgPathStartPoint("M1e999,20")).toBeNull();
    expect(parseSvgPathStartPoint("M10,,20")).toBeNull();
    expect(parseSvgPathStartPoint("M,20")).toBeNull();
    expect(parseSvgPathStartPoint("   ")).toBeNull();
    expect(parseSvgPathStartPoint("L10,10")).toBeNull();
    expect(parseSvgPathStartPoint("M10")).toBeNull();
    expect(parseSvgPathStartPoint("")).toBeNull();
  });
});

describe("lexicon domain constants, formatters, icons, and query keys", () => {
  it("exposes pagination, spotlight, view mode, and stroke band constants", () => {
    expect(LEXICON_PAGE_SIZE).toBe(24);
    expect(LEXICON_VIEW_MODE_STORAGE_KEY).toBe("momiji_lexicon_view_mode");
    expect(SPOTLIGHT_INITIAL_EMPTY_LIMIT).toBe(6);
    expect(SPOTLIGHT_INITIAL_SEARCH_LIMIT).toBe(8);
    expect(SPOTLIGHT_SUBSEQUENT_LIMIT).toBe(10);
    expect(STROKE_BANDS).toEqual([
      { id: "1-8", range: "1–8", min: 1, max: 8 },
      { id: "9-14", range: "9–14", min: 9, max: 14 },
      { id: "15-29", range: "15–29", min: 15, max: 29 },
    ]);
    expect(KNOWN_POSITIONS.has("hen")).toBe(true);
    expect(KNOWN_POSITIONS.has("inside")).toBe(true);
    expect(KNOWN_POSITIONS.has("standalone")).toBe(true);

    expect(isLexiconViewMode("rows")).toBe(true);
    expect(isLexiconViewMode("grid")).toBe(true);
    expect(isLexiconViewMode("cards")).toBe(false);
    expect(isLexiconViewMode(null)).toBe(false);
    expect(isLexiconViewMode(undefined)).toBe(false);
  });

  it("validates http(s) URLs and rejects unsafe or malformed schemes", () => {
    expect(isSafeHttpUrl("https://creativecommons.org/licenses/by-sa/4.0/")).toBe(true);
    expect(isSafeHttpUrl("http://localhost:8080/docs?x=1#top")).toBe(true);
    expect(isSafeHttpUrl("  https://example.com/a b  ")).toBe(true);
    expect(isSafeHttpUrl("javascript:alert(1)")).toBe(false);
    expect(isSafeHttpUrl("data:text/html,<script>alert(1)</script>")).toBe(false);
    expect(isSafeHttpUrl("//evil.com/path")).toBe(false);
    expect(isSafeHttpUrl("https://")).toBe(false);
    expect(isSafeHttpUrl("https:///path")).toBe(false);
    expect(isSafeHttpUrl("https://exa mple.com")).toBe(false);
    expect(isSafeHttpUrl("https://example.com\njavascript:alert(1)")).toBe(false);
    expect(isSafeHttpUrl("")).toBe(false);
  });

  it("formats radical glyphs, radical labels, stroke badges, kanji previews, and search snippets", () => {
    expect(formatRadicalDisplayGlyph("氵", "three-drop-water")).toBe("氵");
    expect(formatRadicalDisplayGlyph(null, "bottom-water")).toBe("bottom-water");
    expect(formatRadicalDisplayGlyph("", "bottom-water")).toBe("bottom-water");

    expect(formatRadicalLabel("氵", "Water")).toBe("氵 (Water)");
    expect(formatRadicalLabel(null, "Bottom Water")).toBe("Bottom Water");

    expect(formatStrokeBadge(undefined, undefined)).toBeUndefined();
    expect(formatStrokeBadge(4, 4)).toBe("4");
    expect(formatStrokeBadge(4, 12)).toBe("4–12");
    expect(formatStrokeBadge(4, undefined)).toBe("4+");
    expect(formatStrokeBadge(undefined, 12)).toBe("≤12");

    expect(
      buildKanjiPreviewCopy(
        [
          { text: "echo", isPrimary: true, sortOrder: 0 },
          { text: "resound", isPrimary: true, sortOrder: 1 },
          { text: "reverberate", isPrimary: false, sortOrder: 2 },
        ],
        [
          {
            type: "on",
            reading: "キョウ",
            okurigana: "",
            isPrimary: true,
            isJoyo: true,
            sortOrder: 0,
          },
          {
            type: "on",
            reading: "ケイ",
            okurigana: "",
            isPrimary: false,
            isJoyo: true,
            sortOrder: 1,
          },
          {
            type: "on",
            reading: "コウ",
            okurigana: "",
            isPrimary: false,
            isJoyo: false,
            sortOrder: 2,
          },
          {
            type: "kun",
            reading: "ひび",
            okurigana: "く",
            isPrimary: true,
            isJoyo: true,
            sortOrder: 0,
          },
        ],
        "響",
      ),
    ).toEqual({
      meaningText: "echo, resound",
      readingsText: "キョウ · ケイ / ひび.く",
    });
    expect(buildKanjiPreviewCopy([], [], "響")).toEqual({
      meaningText: "響",
      readingsText: "",
    });

    expect(appendSearchSnippet("", "on:")).toBe("on:");
    expect(appendSearchSnippet("water", "on:")).toBe("water on:");
    expect(appendSearchSnippet("water on:", "on:")).toBe("water on:");
    expect(appendSearchSnippet("on:", "on:")).toBe("on:");
    expect(appendSearchSnippet("water", "   ")).toBe("water");
  });

  it("maps positions and rikusho types to strongly typed IconName values", () => {
    expect(getPositionIconName("hen")).toBe("position-hen");
    expect(getPositionIconName("inside")).toBe("position-inside");
    expect(getPositionIconName("standalone")).toBe("position-standalone");
    expect(getPositionIconName("unknown")).toBeUndefined();

    for (const type of RIKU_SHO_TYPES) {
      expect(getRikushoIconName(type)).toMatch(/^rikusho-/);
    }
    expect(getRikushoIconName("phono_semantic")).toBe("rikusho-phonetic");
  });

  it("builds stable lexiconKeys tuples", () => {
    expect(lexiconKeys.all).toEqual(["lexicon"]);
    expect(lexiconKeys.attributions()).toEqual(["lexicon", "attributions"]);
    expect(lexiconKeys.homeLedger("kanji")).toEqual(["home", "ledger", "kanji"]);
    expect(lexiconKeys.homeLedger("radicals")).toEqual(["home", "ledger", "radicals"]);
    expect(lexiconKeys.entries("en", { q: "water" })).toEqual([
      "lexicon",
      "entries",
      "en",
      { q: "water" },
    ]);
    expect(lexiconKeys.spotlightEntries("en", "water", 8)).toEqual([
      "spotlight",
      "entries",
      "en",
      "water",
      8,
    ]);
    expect(lexiconKeys.kanjiList("de", { jlpt: [5] })).toEqual([
      "kanji",
      "list",
      "de",
      { jlpt: [5] },
    ]);
    expect(lexiconKeys.kanjiDetail("k_hibiki", "en")).toEqual([
      "kanji",
      "detail",
      "k_hibiki",
      "en",
    ]);
    expect(lexiconKeys.usedInPreview("k_hibiki", "en")).toEqual([
      "kanji",
      "usedInPreview",
      "k_hibiki",
      "en",
    ]);
    expect(lexiconKeys.radicalList("en", { kangxiOnly: true })).toEqual([
      "radicals",
      "list",
      "en",
      { kangxiOnly: true },
    ]);
    expect(lexiconKeys.radicalDetail("rad_sanzui", "en")).toEqual([
      "radicals",
      "detail",
      "rad_sanzui",
      "en",
    ]);
    expect(lexiconKeys.radicalCanonical("rad_mizu", "en")).toEqual([
      "radicals",
      "canonicalDetail",
      "rad_mizu",
      "en",
    ]);
    expect(lexiconKeys.radicalUsedIn("rad_sanzui", "en")).toEqual([
      "radicals",
      "usedInKanji",
      "rad_sanzui",
      "en",
    ]);
    expect(lexiconKeys.crossFilterLabel("radical", "rad_sanzui", "en")).toEqual([
      "lexicon",
      "crossFilterLabel",
      "radical",
      "rad_sanzui",
      "en",
    ]);
  });
});
