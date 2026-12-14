import { describe, expect, it } from "vitest";
import type { KanjiReading, OverlayReadingRefDTO } from "../api/client.js";
import {
  countOverlayCodePoints,
  filterValidHiddenReadings,
  hasUnsafeOverlayText,
  isOverlayEmpty,
  normalizeOverlayToken,
  normalizeOverlayTokens,
  OVERLAY_LIMITS,
  overlayKeys,
  parseOverlayFilters,
  partitionKanjiReadings,
  readingNaturalKey,
  serializeOverlayFilters,
  toggleHiddenReading,
  toOverlayListParams,
  validateOverlayToken,
} from "./index.js";

const canonicalReadings: KanjiReading[] = [
  { type: "on", reading: "オウ", okurigana: "", isPrimary: true, isJoyo: true, sortOrder: 0 },
  { type: "on", reading: "ヨウ", okurigana: "", isPrimary: false, isJoyo: false, sortOrder: 1 },
  { type: "kun", reading: "さくら", okurigana: "", isPrimary: true, isJoyo: true, sortOrder: 0 },
  { type: "kun", reading: "さ", okurigana: "く", isPrimary: false, isJoyo: false, sortOrder: 1 },
  { type: "nanori", reading: "さき", okurigana: "", isPrimary: false, isJoyo: false, sortOrder: 0 },
];

describe("@momiji/core/overlays", () => {
  it("exposes expected backend-aligned limits", () => {
    expect(OVERLAY_LIMITS).toMatchObject({
      meaningMnemonic: 4000,
      readingMnemonic: 4000,
      note: 8000,
      maxSynonyms: 20,
      maxSynonymLength: 80,
      maxTags: 20,
      maxTagLength: 48,
      maxReadingRules: 50,
      maxCustomReadings: 20,
      maxMeaningRules: 50,
      maxReadingLength: 64,
    });
  });

  it("detects empty vs non-empty overlay drafts accurately", () => {
    expect(isOverlayEmpty({})).toBe(true);
    expect(
      isOverlayEmpty({
        bookmarked: false,
        meaningMnemonic: "   \n\t ",
        readingMnemonic: "",
        note: " ",
        synonyms: [],
        tags: [],
        readingSelectionMode: "all_except_hidden",
        readingRules: [],
        customReadings: [],
        meaningSelectionMode: "all_except_hidden",
        meaningRules: [],
      }),
    ).toBe(true);

    expect(isOverlayEmpty({ bookmarked: true })).toBe(false);
    expect(isOverlayEmpty({ meaningMnemonic: "cherry blossom" })).toBe(false);
    expect(isOverlayEmpty({ readingMnemonic: "sakura" })).toBe(false);
    expect(isOverlayEmpty({ note: "review in spring" })).toBe(false);
    expect(isOverlayEmpty({ synonyms: ["blossom"] })).toBe(false);
    expect(isOverlayEmpty({ tags: ["spring"] })).toBe(false);
    expect(isOverlayEmpty({ readingSelectionMode: "selected_only" })).toBe(false);
    expect(
      isOverlayEmpty({
        readingRules: [{ type: "on", reading: "ヨウ", okurigana: "" }],
      }),
    ).toBe(false);
  });

  it("partitions canonical readings and safely ignores stale hidden refs", () => {
    const hiddenRefs: OverlayReadingRefDTO[] = [
      { type: "on", reading: "ヨウ", okurigana: "" },
      { type: "kun", reading: "さ", okurigana: "く" },
      // Stale reading removed by a lexicon sync:
      { type: "nanori", reading: "removed", okurigana: "" },
    ];

    const partitioned = partitionKanjiReadings(canonicalReadings, hiddenRefs);
    expect(partitioned.visible.map((r) => readingNaturalKey(r))).toEqual([
      readingNaturalKey({ type: "on", reading: "オウ", okurigana: "" }),
      readingNaturalKey({ type: "kun", reading: "さくら", okurigana: "" }),
      readingNaturalKey({ type: "nanori", reading: "さき", okurigana: "" }),
    ]);
    expect(partitioned.hidden.map((r) => readingNaturalKey(r))).toEqual([
      readingNaturalKey({ type: "on", reading: "ヨウ", okurigana: "" }),
      readingNaturalKey({ type: "kun", reading: "さ", okurigana: "く" }),
    ]);
  });

  it("immutably toggles hidden readings and filters stale post-sync refs", () => {
    const initial: OverlayReadingRefDTO[] = [{ type: "on", reading: "ヨウ", okurigana: "" }];
    const snapshot = initial.slice();

    const added = toggleHiddenReading(initial, { type: "kun", reading: "さ", okurigana: "く" });
    expect(initial).toEqual(snapshot);
    expect(added).toEqual([
      { type: "on", reading: "ヨウ", okurigana: "" },
      { type: "kun", reading: "さ", okurigana: "く" },
    ]);

    const removed = toggleHiddenReading(added, { type: "on", reading: "ヨウ", okurigana: "" });
    expect(removed).toEqual([{ type: "kun", reading: "さ", okurigana: "く" }]);

    const withStaleAndDup: OverlayReadingRefDTO[] = [
      { type: "on", reading: "ヨウ", okurigana: "" },
      { type: "on", reading: "ヨウ", okurigana: "" },
      { type: "kun", reading: "stale", okurigana: "" },
      { type: "nanori", reading: "さき", okurigana: "" },
    ];
    expect(filterValidHiddenReadings(withStaleAndDup, canonicalReadings)).toEqual([
      { type: "on", reading: "ヨウ", okurigana: "" },
      { type: "nanori", reading: "さき", okurigana: "" },
    ]);
  });

  it("normalizes and validates synonyms and tags matching backend rules", () => {
    expect(countOverlayCodePoints("🌸桜")).toBe(2);
    expect(hasUnsafeOverlayText("line1\nline2", false)).toBe(true);
    expect(hasUnsafeOverlayText("line1\nline2", true)).toBe(false);
    expect(hasUnsafeOverlayText("bad\u202Etext", true)).toBe(true);

    // NFD "e\u0301" normalizes to NFC "é"
    const token = normalizeOverlayToken("  Cafe\u0301  ");
    expect(token).toEqual({ display: "Café", norm: "café" });
    expect(normalizeOverlayToken("   ")).toBeNull();

    expect(validateOverlayToken("Sakura", ["sakura"], "synonym")).toEqual({
      ok: false,
      reason: "duplicate",
    });
    expect(validateOverlayToken("a\tb", [], "tag")).toEqual({
      ok: false,
      reason: "invalid",
    });
    expect(validateOverlayToken("x".repeat(49), [], "tag")).toEqual({
      ok: false,
      reason: "too_long",
    });
    expect(
      validateOverlayToken(
        "extra",
        Array.from({ length: 20 }, (_, i) => `tag-${i}`),
        "tag",
      ),
    ).toEqual({ ok: false, reason: "too_many" });
    expect(validateOverlayToken("  Hanami  ", ["sakura"], "synonym")).toEqual({
      ok: true,
      display: "Hanami",
      norm: "hanami",
    });

    expect(normalizeOverlayTokens(["  Spring ", "spring", "", "bad\nline", "N5"], "tag")).toEqual([
      "Spring",
      "N5",
    ]);
  });

  it("parses, serializes, and builds query keys for overlay filters", () => {
    const parsed = parseOverlayFilters([
      ["kind", "kanji"],
      ["bookmarked", "true"],
      ["tag", "  spring  "],
      ["q", " sakura "],
      ["sort", "updated_asc"],
      ["bogus", "ignored"],
    ]);
    expect(parsed).toEqual({
      kind: "kanji",
      bookmarked: true,
      tag: "spring",
      q: "sakura",
      sort: "updated_asc",
    });

    const serialized = serializeOverlayFilters(parsed);
    expect(parseOverlayFilters(serialized)).toEqual(parsed);
    expect(toOverlayListParams(parsed, "de", "cur_1", 24)).toEqual({
      locale: "de",
      kind: "kanji",
      bookmarked: true,
      tag: "spring",
      q: "sakura",
      sort: "updated_asc",
      cursor: "cur_1",
      limit: 24,
    });

    expect(overlayKeys.detail("kanji_sakura")).toEqual(["overlays", "detail", "kanji_sakura"]);
    expect(overlayKeys.badgeBatch(["b", "a"])).toEqual(["overlays", "badges", ["a", "b"]]);
  });
});
