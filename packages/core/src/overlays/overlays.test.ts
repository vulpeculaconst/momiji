import { describe, expect, it } from "vitest";
import type {
  KanjiMeaning,
  KanjiReading,
  OverlayDTO,
  OverlayReadingRefDTO,
} from "../api/client.js";
import { plainTextToRichDoc, type RichDoc } from "../richtext/index.js";
import {
  type ApiRichDoc,
  applyMeaningQuickPreset,
  applyReadingQuickPreset,
  buildDeckKanjiReadingTogglePatch,
  buildDeckKanjiViaVocabOnlyPatch,
  chunkOverlayEntryIds,
  clearKanjiReadingsToViaVocabOnly,
  cloneOverlayValue,
  countOverlayCodePoints,
  createEmptyOverlayValue,
  deckEditorValueToPutCollectionOverlay,
  deckLocaleOverlayToEntryValue,
  deckOverlayDtoToEditorValue,
  editorValueToPatchPersonalOverlay,
  filterValidHiddenReadings,
  formatReadingWithOkuriganaPreview,
  getActiveReadingPreset,
  getMeaningRuleNormsForLocale,
  getSuggestedPersonalSynonyms,
  hasUnsafeOverlayText,
  isMeaningSelected,
  isOverlayEmpty,
  isReadingSelected,
  MAX_CUSTOM_READINGS,
  normalizeOverlayToken,
  normalizeOverlayTokens,
  OVERLAY_LIMITS,
  OVERLAY_LIST_PAGE_SIZE,
  overlayDtoToEditorValue,
  overlayKeys,
  parseDotReading,
  parseOverlayFilters,
  partitionKanjiReadings,
  readingNaturalKey,
  resetPersonalOverlayValue,
  serializeOverlayFilters,
  setFrozenReadingGroupSelected,
  setReadingGroupSelected,
  switchMeaningSelectionMode,
  switchReadingSelectionMode,
  toggleCanonicalMeaningRule,
  toggleCanonicalReadingRule,
  toggleFrozenCanonicalMeaning,
  toggleFrozenCanonicalReading,
  toggleHiddenReading,
  toggleKanjiActiveReadingInDeckOverlay,
  toOverlayListParams,
  validateOverlayToken,
  vocabSensesToCanonicalMeanings,
} from "./index.js";

function rt(text: string): RichDoc {
  const doc = plainTextToRichDoc(text);
  if (!doc) {
    throw new Error(`Expected non-empty RichDoc for "${text}"`);
  }
  return doc;
}

function rtApi(text: string): ApiRichDoc {
  return rt(text) as unknown as ApiRichDoc;
}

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
      maxMeaningRules: 200,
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

    const parsedVocab = parseOverlayFilters([["kind", "vocab"]]);
    expect(parsedVocab).toEqual({ kind: "vocab" });
    expect(serializeOverlayFilters(parsedVocab)).toEqual([["kind", "vocab"]]);
    expect(toOverlayListParams(parsedVocab, "en")).toEqual({
      locale: "en",
      kind: "vocab",
    });

    expect(overlayKeys.detail("kanji_sakura")).toEqual(["overlays", "detail", "kanji_sakura"]);
    expect(overlayKeys.badgeBatch(["b", "a"])).toEqual(["overlays", "badges", ["a", "b"]]);
    expect(MAX_CUSTOM_READINGS).toBe(OVERLAY_LIMITS.maxCustomReadings);
    expect(OVERLAY_LIST_PAGE_SIZE).toBe(24);
  });

  it("deduplicates, sorts, and chunks entry IDs for overlay badge lookup", () => {
    expect(chunkOverlayEntryIds(["", "k_2", "k_1", "k_2"])).toEqual([["k_1", "k_2"]]);
    expect(chunkOverlayEntryIds([])).toEqual([]);
    const many = Array.from({ length: 125 }, (_, i) => `k_${String(i).padStart(3, "0")}`);
    const batches = chunkOverlayEntryIds(many);
    expect(batches).toHaveLength(2);
    expect(batches[0]).toHaveLength(100);
    expect(batches[1]).toHaveLength(25);
  });

  it("parses dot-notation readings and formats live okurigana previews", () => {
    expect(parseDotReading("た.べます")).toEqual({
      ok: true,
      reading: "た",
      okurigana: "べます",
    });
    expect(parseDotReading("ショク")).toEqual({
      ok: true,
      reading: "ショク",
      okurigana: "",
    });
    expect(parseDotReading("   ")).toEqual({ ok: false, reason: "empty" });
    expect(parseDotReading("た..べます")).toEqual({ ok: false, reason: "invalid" });
    expect(parseDotReading(".べます")).toEqual({ ok: false, reason: "invalid" });
    expect(parseDotReading("た.")).toEqual({ ok: false, reason: "invalid" });
    expect(parseDotReading("a".repeat(65))).toEqual({ ok: false, reason: "too_long" });
    expect(formatReadingWithOkuriganaPreview("た", "べます")).toBe("た.べます");
    expect(formatReadingWithOkuriganaPreview("ショク", "")).toBe("ショク");
  });

  it("maps DTOs to editor values and back to PUT/PATCH payloads respecting entryKind and locks", () => {
    expect(overlayDtoToEditorValue(null)).toEqual(createEmptyOverlayValue());

    const dto: Pick<
      OverlayDTO,
      | "readingSelectionMode"
      | "readingRules"
      | "customReadings"
      | "meaningSelectionMode"
      | "meaningRules"
      | "synonyms"
      | "meaningMnemonic"
      | "readingMnemonic"
      | "note"
    > = {
      readingSelectionMode: "selected_only",
      readingRules: [{ readingType: "on", reading: "ショク", okurigana: "" }],
      customReadings: [
        { readingType: "kun", reading: "た", okurigana: "べます", isPrimary: true, sortOrder: 0 },
      ],
      meaningSelectionMode: "all_except_hidden",
      meaningRules: [{ locale: "de", meaningNorm: "essen" }],
      synonyms: ["dine"],
      meaningMnemonic: rtApi("Good food"),
      readingMnemonic: rtApi("Shock"),
      note: rtApi("Lesson 4"),
    };

    const editorValue = overlayDtoToEditorValue(dto);
    expect(editorValue.readingRules).toEqual([{ type: "on", reading: "ショク", okurigana: "" }]);
    expect(editorValue.synonyms).toEqual(["dine"]);

    // Mutating clone does not affect original value
    const cloned = cloneOverlayValue(editorValue);
    cloned.synonyms = ["changed"];
    expect(editorValue.synonyms).toEqual(["dine"]);

    // Personal PATCH omits locked categories
    expect(
      editorValueToPatchPersonalOverlay(editorValue, "kanji", "en", ["readings", "mnemonics"]),
    ).toEqual({
      meaningSelectionMode: "all_except_hidden",
      meaningRules: [{ locale: "de", meaningNorm: "essen" }],
      synonyms: ["dine"],
    });

    // Deck overlay multi-locale round-trip & radical stripping
    const deckVal = deckOverlayDtoToEditorValue({
      readingSelectionMode: "selected_only",
      readingRules: [{ readingType: "on", reading: "ショク", okurigana: "" }],
      customReadings: [
        { readingType: "kun", reading: "た", okurigana: "べます", isPrimary: true, sortOrder: 0 },
      ],
      note: rtApi("Lesson 4"),
      translations: {
        en: {
          meaningSelectionMode: "all_except_hidden",
          meaningRules: [],
          synonyms: ["dine"],
          meaningMnemonic: rtApi("Good food"),
          readingMnemonic: rtApi("Shock"),
        },
        de: {
          meaningSelectionMode: "selected_only",
          meaningRules: ["essen"],
          synonyms: ["speisen"],
          meaningMnemonic: rtApi("Gutes Essen"),
          readingMnemonic: null,
        },
      },
    });
    expect(deckLocaleOverlayToEntryValue(deckVal, "de").meaningRules).toEqual([
      { locale: "de", meaningNorm: "essen" },
    ]);
    expect(deckEditorValueToPutCollectionOverlay(deckVal, "radical", ["en", "de"])).toEqual({
      readingSelectionMode: "all_except_hidden",
      readingRules: [],
      customReadings: [],
      note: rt("Lesson 4"),
      translations: {
        en: {
          meaningSelectionMode: "all_except_hidden",
          meaningRules: [],
          synonyms: ["dine"],
          meaningMnemonic: rt("Good food"),
          readingMnemonic: null,
        },
        de: {
          meaningSelectionMode: "selected_only",
          meaningRules: ["essen"],
          synonyms: ["speisen"],
          meaningMnemonic: rt("Gutes Essen"),
          readingMnemonic: null,
        },
      },
    });

    // Personal synonym suggestions exclude duplicates (case/NFC-insensitive)
    expect(getSuggestedPersonalSynonyms(["Dine", "Café", "Cafe\u0301", "Feast"], ["dine"])).toEqual(
      ["Café", "Feast"],
    );
  });

  it("handles reading selection checks, presets, and mode switching without losing active set", () => {
    const primaryOn: KanjiReading = {
      type: "on",
      reading: "ショク",
      okurigana: "",
      isPrimary: true,
      isJoyo: true,
      sortOrder: 0,
    };
    const secondaryOn: KanjiReading = {
      type: "on",
      reading: "ジキ",
      okurigana: "",
      isPrimary: false,
      isJoyo: true,
      sortOrder: 1,
    };
    const nanoriReading: KanjiReading = {
      type: "nanori",
      reading: "ぐい",
      okurigana: "",
      isPrimary: false,
      isJoyo: false,
      sortOrder: 0,
    };
    const sampleReadings: readonly KanjiReading[] = [
      primaryOn,
      secondaryOn,
      {
        type: "kun",
        reading: "た",
        okurigana: "べる",
        isPrimary: true,
        isJoyo: true,
        sortOrder: 0,
      },
      { type: "kun", reading: "く", okurigana: "う", isPrimary: false, isJoyo: true, sortOrder: 1 },
      nanoriReading,
    ];

    const empty = createEmptyOverlayValue();
    expect(isReadingSelected(primaryOn, "all_except_hidden", new Set())).toBe(true);
    expect(isReadingSelected(primaryOn, "selected_only", new Set())).toBe(false);
    // Nanori is opt-in in all_except_hidden mode.
    expect(isReadingSelected(nanoriReading, "all_except_hidden", new Set())).toBe(false);
    expect(
      isReadingSelected(
        nanoriReading,
        "all_except_hidden",
        new Set([readingNaturalKey(nanoriReading)]),
      ),
    ).toBe(true);
    expect(isReadingSelected(nanoriReading, "selected_only", new Set())).toBe(false);
    expect(
      isReadingSelected(
        nanoriReading,
        "selected_only",
        new Set([readingNaturalKey(nanoriReading)]),
      ),
    ).toBe(true);

    // Default empty overlay matches "on_kun" preset when nanori readings exist.
    expect(getActiveReadingPreset("all_except_hidden", [], sampleReadings)).toBe("on_kun");
    expect(
      getActiveReadingPreset(
        "all_except_hidden",
        [{ type: "nanori", reading: "ぐい", okurigana: "" }],
        sampleReadings,
      ),
    ).toBe("all");
    expect(
      getActiveReadingPreset(
        "all_except_hidden",
        [{ type: "on", reading: "ジキ", okurigana: "" }],
        sampleReadings,
      ),
    ).toBeNull();
    // Without nanori readings, all on/kun active resolves to "all" (and partial to null).
    expect(getActiveReadingPreset("all_except_hidden", [], sampleReadings.slice(0, 4))).toBe("all");
    expect(
      getActiveReadingPreset(
        "all_except_hidden",
        [{ type: "on", reading: "ジキ", okurigana: "" }],
        sampleReadings.slice(0, 4),
      ),
    ).toBeNull();
    // Nanori-only kanji resolves to null when 0 active and "all" when all active.
    expect(getActiveReadingPreset("all_except_hidden", [], [nanoriReading])).toBeNull();
    expect(
      getActiveReadingPreset(
        "all_except_hidden",
        [{ type: "nanori", reading: "ぐい", okurigana: "" }],
        [nanoriReading],
      ),
    ).toBe("all");

    const selectedSubset = {
      ...empty,
      readingSelectionMode: "selected_only" as const,
      readingRules: [
        { type: "on" as const, reading: "ショク", okurigana: "" },
        { type: "kun" as const, reading: "た", okurigana: "べる" },
      ],
    };

    const switched = switchReadingSelectionMode(
      selectedSubset,
      "all_except_hidden",
      sampleReadings,
    );
    expect(switched.readingSelectionMode).toBe("all_except_hidden");
    // Nanori was inactive in selected_only, so it must NOT be stored as an opt-in rule.
    expect(switched.readingRules).toEqual([
      { type: "on", reading: "ジキ", okurigana: "" },
      { type: "kun", reading: "く", okurigana: "う" },
    ]);

    const toggled = toggleCanonicalReadingRule(switched, secondaryOn);
    expect(toggled.readingRules).toEqual([{ type: "kun", reading: "く", okurigana: "う" }]);

    // Switching to selected_only and back preserves an opted-in nanori reading.
    const withNanori = applyReadingQuickPreset(toggled, "all", sampleReadings);
    expect(withNanori.readingSelectionMode).toBe("selected_only");
    expect(withNanori.readingRules).toHaveLength(5);
    expect(
      switchReadingSelectionMode(withNanori, "all_except_hidden", sampleReadings).readingRules,
    ).toEqual([{ type: "nanori", reading: "ぐい", okurigana: "" }]);

    expect(applyReadingQuickPreset(withNanori, "on_kun", sampleReadings)).toEqual(empty);
    expect(applyReadingQuickPreset(withNanori, "none", sampleReadings)).toEqual({
      ...empty,
      readingSelectionMode: "selected_only",
      readingRules: [],
    });

    // Frozen toggle helpers store selected_only when customized and normalize back to all_except_hidden at default.
    const frozenOff = toggleFrozenCanonicalReading(empty, secondaryOn, sampleReadings);
    expect(frozenOff.readingSelectionMode).toBe("selected_only");
    expect(frozenOff.readingRules).toHaveLength(3);
    expect(toggleFrozenCanonicalReading(frozenOff, secondaryOn, sampleReadings)).toEqual(empty);

    const frozenNanori = setFrozenReadingGroupSelected(empty, "nanori", true, sampleReadings);
    expect(frozenNanori.readingSelectionMode).toBe("selected_only");
    expect(frozenNanori.readingRules).toHaveLength(5);
    expect(setFrozenReadingGroupSelected(frozenNanori, "nanori", false, sampleReadings)).toEqual(
      empty,
    );

    // Group selection toggles handle on/kun (invert) and nanori (opt-in) cleanly.
    const hiddenOn = setReadingGroupSelected(empty, "on", false, sampleReadings);
    expect(hiddenOn.readingRules).toEqual([
      { type: "on", reading: "ショク", okurigana: "" },
      { type: "on", reading: "ジキ", okurigana: "" },
    ]);
    const restoredOn = setReadingGroupSelected(hiddenOn, "on", true, sampleReadings);
    expect(restoredOn.readingRules).toEqual([]);
    const optedInNanori = setReadingGroupSelected(restoredOn, "nanori", true, sampleReadings);
    expect(optedInNanori.readingRules).toEqual([
      { type: "nanori", reading: "ぐい", okurigana: "" },
    ]);
    expect(setReadingGroupSelected(optedInNanori, "nanori", false, sampleReadings)).toEqual(empty);

    const selOnlyWithKun = setReadingGroupSelected(
      { ...empty, readingSelectionMode: "selected_only" },
      "kun",
      true,
      sampleReadings,
    );
    expect(selOnlyWithKun.readingRules).toEqual([
      { type: "kun", reading: "た", okurigana: "べる" },
      { type: "kun", reading: "く", okurigana: "う" },
    ]);
    const selOnlyWithNanori = setReadingGroupSelected(
      selOnlyWithKun,
      "nanori",
      true,
      sampleReadings,
    );
    expect(selOnlyWithNanori.readingRules).toHaveLength(3);
    expect(
      setReadingGroupSelected(selOnlyWithNanori, "kun", false, sampleReadings).readingRules,
    ).toEqual([{ type: "nanori", reading: "ぐい", okurigana: "" }]);

    // Toggling nanori preserves existing on/kun rules in both modes.
    const hiddenOnRule = { type: "on" as const, reading: "ジキ", okurigana: "" };
    const allExceptWithHiddenOnAndNanori = setReadingGroupSelected(
      { ...empty, readingRules: [hiddenOnRule] },
      "nanori",
      true,
      sampleReadings,
    );
    expect(allExceptWithHiddenOnAndNanori.readingRules).toEqual([
      hiddenOnRule,
      { type: "nanori", reading: "ぐい", okurigana: "" },
    ]);
    expect(
      setReadingGroupSelected(allExceptWithHiddenOnAndNanori, "nanori", false, sampleReadings)
        .readingRules,
    ).toEqual([hiddenOnRule]);
    expect(
      setReadingGroupSelected(selOnlyWithNanori, "nanori", false, sampleReadings).readingRules,
    ).toEqual(selOnlyWithKun.readingRules);
  });

  it("handles meaning selection checks, presets, mode switching, and locked personal reset", () => {
    const mealMeaning: KanjiMeaning = { text: "meal", isPrimary: false, sortOrder: 2 };
    const sampleMeanings: readonly KanjiMeaning[] = [
      { text: "eat", isPrimary: true, sortOrder: 0 },
      { text: "food", isPrimary: true, sortOrder: 1 },
      mealMeaning,
    ];

    const empty = createEmptyOverlayValue();
    expect(isMeaningSelected("Meal", "all_except_hidden", new Set(["meal"]))).toBe(false);
    expect(isMeaningSelected("Meal", "selected_only", new Set(["meal"]))).toBe(true);

    const primaryMeanings = applyMeaningQuickPreset(empty, "primary", sampleMeanings, "en");
    expect(primaryMeanings.meaningSelectionMode).toBe("selected_only");
    expect(primaryMeanings.meaningRules).toEqual([
      { locale: "en", meaningNorm: "eat" },
      { locale: "en", meaningNorm: "food" },
    ]);

    const switched = switchMeaningSelectionMode(
      primaryMeanings,
      "all_except_hidden",
      sampleMeanings,
      "en",
    );
    expect(switched.meaningRules).toEqual([{ locale: "en", meaningNorm: "meal" }]);

    const toggled = toggleCanonicalMeaningRule(switched, mealMeaning, "en");
    expect(toggled.meaningRules).toEqual([]);

    const frozenMeaning = toggleFrozenCanonicalMeaning(empty, mealMeaning, sampleMeanings, "en");
    expect(frozenMeaning.meaningSelectionMode).toBe("selected_only");
    expect(frozenMeaning.meaningRules).toEqual([
      { locale: "en", meaningNorm: "eat" },
      { locale: "en", meaningNorm: "food" },
    ]);
    expect(toggleFrozenCanonicalMeaning(frozenMeaning, mealMeaning, sampleMeanings, "en")).toEqual(
      empty,
    );
    expect(applyMeaningQuickPreset(empty, "none", sampleMeanings, "en")).toEqual({
      ...empty,
      meaningSelectionMode: "selected_only",
      meaningRules: [],
    });

    const dirty = {
      ...primaryMeanings,
      readingSelectionMode: "selected_only" as const,
      customReadings: [{ type: "kun" as const, reading: "た", okurigana: "べます" }],
      synonyms: ["bite"],
      meaningMnemonic: rt("Custom"),
      readingMnemonic: rt("Custom"),
      note: rt("Custom"),
    };

    const reset = resetPersonalOverlayValue(dirty, new Set(["readings"]));
    expect(reset.readingSelectionMode).toBe("selected_only");
    expect(reset.customReadings).toHaveLength(1);
    expect(reset.meaningSelectionMode).toBe("all_except_hidden");
    expect(reset.meaningRules).toEqual([]);
    expect(reset.synonyms).toEqual([]);
    expect(reset.meaningMnemonic).toBeNull();
    expect(reset.readingMnemonic).toBeNull();
    expect(reset.note).toBeNull();
  });

  it("preserves meaning rules across locales without overwriting or wiping the other locale", () => {
    const enMeanings: readonly KanjiMeaning[] = [
      { text: "eat", isPrimary: true, sortOrder: 0 },
      { text: "food", isPrimary: false, sortOrder: 1 },
    ];
    const deMeanings: readonly KanjiMeaning[] = [
      { text: "essen", isPrimary: true, sortOrder: 0 },
      { text: "nahrung", isPrimary: false, sortOrder: 1 },
    ];

    const base = {
      ...createEmptyOverlayValue(),
      meaningSelectionMode: "selected_only" as const,
      meaningRules: [
        { locale: "en", meaningNorm: "eat" },
        { locale: "de", meaningNorm: "essen" },
      ],
    };

    // Filtering norms by locale isolates each language.
    expect(Array.from(getMeaningRuleNormsForLocale(base.meaningRules, "en"))).toEqual(["eat"]);
    expect(Array.from(getMeaningRuleNormsForLocale(base.meaningRules, "de"))).toEqual(["essen"]);

    // Saving under "de" defaultLocale must NOT rewrite existing "en" rules to "de".
    expect(editorValueToPatchPersonalOverlay(base, "kanji", "de").meaningRules).toEqual([
      { locale: "en", meaningNorm: "eat" },
      { locale: "de", meaningNorm: "essen" },
    ]);

    // Toggling a rule in "de" preserves "en" rules (even if text collided).
    const toggledDe = toggleCanonicalMeaningRule(base, { text: "nahrung" }, "de");
    expect(toggledDe.meaningRules).toEqual([
      { locale: "en", meaningNorm: "eat" },
      { locale: "de", meaningNorm: "essen" },
      { locale: "de", meaningNorm: "nahrung" },
    ]);

    // Frozen toggle, quick presets, and mode switch in "de" preserve "en" rules.
    const frozenDe = toggleFrozenCanonicalMeaning(base, { text: "nahrung" }, deMeanings, "de");
    expect(frozenDe.meaningSelectionMode).toBe("selected_only");
    expect(frozenDe.meaningRules).toEqual([
      { locale: "en", meaningNorm: "eat" },
      { locale: "de", meaningNorm: "essen" },
      { locale: "de", meaningNorm: "nahrung" },
    ]);

    const presetAllDe = applyMeaningQuickPreset(base, "all", deMeanings, "de");
    expect(presetAllDe.meaningSelectionMode).toBe("selected_only");
    expect(presetAllDe.meaningRules).toEqual([
      { locale: "en", meaningNorm: "eat" },
      { locale: "de", meaningNorm: "essen" },
      { locale: "de", meaningNorm: "nahrung" },
    ]);

    const presetNoneDe = applyMeaningQuickPreset(base, "none", deMeanings, "de");
    expect(presetNoneDe.meaningRules).toEqual([{ locale: "en", meaningNorm: "eat" }]);

    const switchedEn = switchMeaningSelectionMode(base, "all_except_hidden", enMeanings, "en");
    expect(switchedEn.meaningSelectionMode).toBe("all_except_hidden");
    expect(switchedEn.meaningRules).toEqual([
      { locale: "de", meaningNorm: "essen" },
      { locale: "en", meaningNorm: "food" },
    ]);
  });

  it("preserves vocab readings and readingMnemonic in payloads while stripping them for radicals", () => {
    const vocabValue = {
      ...createEmptyOverlayValue(),
      readingSelectionMode: "selected_only" as const,
      readingRules: [{ type: "vocab" as const, reading: "たべる", okurigana: "" }],
      customReadings: [
        { type: "vocab" as const, reading: "くう", okurigana: "", isPrimary: false, sortOrder: 1 },
      ],
      meaningMnemonic: rt("Eat mnemonic"),
      readingMnemonic: rt("Taberu mnemonic"),
      note: rt("Common verb"),
    };

    const personalVocab = editorValueToPatchPersonalOverlay(vocabValue, "vocab", "en");
    expect(personalVocab.readingSelectionMode).toBe("selected_only");
    expect(personalVocab.readingRules).toEqual([
      { readingType: "vocab", reading: "たべる", okurigana: "" },
    ]);
    expect(personalVocab.customReadings).toEqual([
      { readingType: "vocab", reading: "くう", okurigana: "", isPrimary: false, sortOrder: 1 },
    ]);
    expect(personalVocab.readingMnemonic).toEqual(rt("Taberu mnemonic"));

    const personalRadical = editorValueToPatchPersonalOverlay(vocabValue, "radical", "en");
    expect(personalRadical.readingSelectionMode).toBeUndefined();
    expect(personalRadical.readingRules).toBeUndefined();
    expect(personalRadical.customReadings).toBeUndefined();
    expect(personalRadical.readingMnemonic).toBeUndefined();

    const deckPayload = deckEditorValueToPutCollectionOverlay(
      {
        readingSelectionMode: vocabValue.readingSelectionMode,
        readingRules: vocabValue.readingRules,
        customReadings: vocabValue.customReadings,
        note: vocabValue.note,
        translations: {
          en: {
            meaningSelectionMode: "all_except_hidden",
            meaningRules: [],
            synonyms: [],
            meaningMnemonic: rt("Deck meaning"),
            readingMnemonic: rt("Deck reading"),
          },
        },
      },
      "vocab",
      ["en"],
    );
    expect(deckPayload.readingSelectionMode).toBe("selected_only");
    expect(deckPayload.readingRules).toHaveLength(1);
    expect(deckPayload.customReadings).toHaveLength(1);
    expect(deckPayload.translations?.en?.readingMnemonic).toEqual(rt("Deck reading"));

    const deckRadicalPayload = deckEditorValueToPutCollectionOverlay(
      {
        readingSelectionMode: vocabValue.readingSelectionMode,
        readingRules: vocabValue.readingRules,
        customReadings: vocabValue.customReadings,
        note: vocabValue.note,
        translations: {
          en: {
            meaningSelectionMode: "all_except_hidden",
            meaningRules: [],
            synonyms: [],
            meaningMnemonic: rt("Deck meaning"),
            readingMnemonic: rt("Deck reading"),
          },
        },
      },
      "radical",
      ["en"],
    );
    expect(deckRadicalPayload.readingSelectionMode).toBe("all_except_hidden");
    expect(deckRadicalPayload.readingRules).toEqual([]);
    expect(deckRadicalPayload.customReadings).toEqual([]);
    expect(deckRadicalPayload.translations?.en?.readingMnemonic).toBeNull();
  });

  it("deduplicates repeated meaning norms in applyMeaningQuickPreset", () => {
    const dupMeanings: readonly KanjiMeaning[] = [
      { text: "To Eat", isPrimary: true, sortOrder: 0 },
      { text: "to eat", isPrimary: true, sortOrder: 1 },
      { text: "consume", isPrimary: false, sortOrder: 2 },
    ];
    const presetPrimary = applyMeaningQuickPreset(
      createEmptyOverlayValue(),
      "primary",
      dupMeanings,
      "en",
    );
    expect(presetPrimary.meaningRules).toEqual([{ locale: "en", meaningNorm: "to eat" }]);

    const presetAll = applyMeaningQuickPreset(
      {
        ...createEmptyOverlayValue(),
        meaningSelectionMode: "selected_only",
        meaningRules: [{ locale: "de", meaningNorm: "essen" }],
      },
      "all",
      dupMeanings,
      "en",
    );
    expect(presetAll.meaningRules).toEqual([
      { locale: "de", meaningNorm: "essen" },
      { locale: "en", meaningNorm: "to eat" },
      { locale: "en", meaningNorm: "consume" },
    ]);
  });

  it("toggles deck kanji readings and clears to via-vocab-only while preserving other fields", () => {
    const initial = {
      readingSelectionMode: "selected_only" as const,
      readingRules: [
        { type: "on" as const, reading: "オウ", okurigana: "" },
        { type: "nanori" as const, reading: "さき", okurigana: "" },
      ],
      customReadings: [
        {
          type: "kun" as const,
          reading: "はな",
          okurigana: "びら",
          isPrimary: false,
          sortOrder: 0,
        },
      ],
      note: rt("Deck note stays intact"),
      translations: {
        en: {
          meaningSelectionMode: "all_except_hidden" as const,
          meaningRules: [],
          synonyms: ["sakura"],
          meaningMnemonic: rt("Keep me"),
          readingMnemonic: rt("Keep me too"),
        },
        de: {
          meaningSelectionMode: "all_except_hidden" as const,
          meaningRules: [],
          synonyms: ["Kirschblüte"],
          meaningMnemonic: null,
          readingMnemonic: null,
        },
      },
    };

    const toggled = toggleKanjiActiveReadingInDeckOverlay(
      initial,
      { type: "kun", reading: "さくら", okurigana: "" },
      canonicalReadings,
    );
    expect(toggled.readingSelectionMode).toBe("selected_only");
    expect(toggled.readingRules).toEqual([
      { type: "on", reading: "オウ", okurigana: "" },
      { type: "kun", reading: "さくら", okurigana: "" },
      { type: "nanori", reading: "さき", okurigana: "" },
    ]);
    expect(toggled.customReadings).toEqual(initial.customReadings);
    expect(toggled.note).toEqual(rt("Deck note stays intact"));
    expect(toggled.translations).toEqual(initial.translations);

    const cleared = clearKanjiReadingsToViaVocabOnly(toggled);
    expect(cleared.readingSelectionMode).toBe("selected_only");
    expect(cleared.readingRules).toEqual([]);
    expect(cleared.customReadings).toEqual(initial.customReadings);
    expect(cleared.note).toEqual(rt("Deck note stays intact"));
    expect(cleared.translations).toEqual(initial.translations);

    const patch = buildDeckKanjiReadingTogglePatch(
      {
        readingSelectionMode: "selected_only",
        readingRules: [{ type: "on", reading: "オウ", okurigana: "" }],
      },
      { type: "kun", reading: "さ", okurigana: "く" },
      canonicalReadings,
    );
    expect(patch).toEqual({
      readingSelectionMode: "selected_only",
      readingRules: [
        { readingType: "on", reading: "オウ", okurigana: "" },
        { readingType: "kun", reading: "さ", okurigana: "く" },
      ],
    });

    expect(buildDeckKanjiViaVocabOnlyPatch()).toEqual({
      readingSelectionMode: "selected_only",
      readingRules: [],
    });

    // Active nanori rule (both canonical and non-canonical) survives toggle and via-vocab-only patches.
    const nanoriRule = { type: "nanori" as const, reading: "さき", okurigana: "" };
    const extraNanoriRule = { type: "nanori" as const, reading: "さくらぎ", okurigana: "" };
    expect(
      buildDeckKanjiReadingTogglePatch(
        {
          readingSelectionMode: "all_except_hidden",
          readingRules: [nanoriRule, extraNanoriRule],
        },
        { type: "kun", reading: "さ", okurigana: "く" },
        canonicalReadings,
      ),
    ).toEqual({
      readingSelectionMode: "selected_only",
      readingRules: [
        { readingType: "on", reading: "オウ", okurigana: "" },
        { readingType: "on", reading: "ヨウ", okurigana: "" },
        { readingType: "kun", reading: "さくら", okurigana: "" },
        { readingType: "nanori", reading: "さき", okurigana: "" },
        { readingType: "nanori", reading: "さくらぎ", okurigana: "" },
      ],
    });

    expect(
      buildDeckKanjiReadingTogglePatch(
        {
          readingSelectionMode: "selected_only",
          readingRules: [
            { type: "on", reading: "オウ", okurigana: "" },
            nanoriRule,
            extraNanoriRule,
          ],
        },
        { type: "kun", reading: "さ", okurigana: "く" },
        canonicalReadings,
      ),
    ).toEqual({
      readingSelectionMode: "selected_only",
      readingRules: [
        { readingType: "on", reading: "オウ", okurigana: "" },
        { readingType: "kun", reading: "さ", okurigana: "く" },
        { readingType: "nanori", reading: "さき", okurigana: "" },
        { readingType: "nanori", reading: "さくらぎ", okurigana: "" },
      ],
    });

    expect(
      buildDeckKanjiViaVocabOnlyPatch([
        { type: "on", reading: "オウ", okurigana: "" },
        nanoriRule,
        extraNanoriRule,
      ]),
    ).toEqual({
      readingSelectionMode: "selected_only",
      readingRules: [
        { readingType: "nanori", reading: "さき", okurigana: "" },
        { readingType: "nanori", reading: "さくらぎ", okurigana: "" },
      ],
    });

    // Hidden/inactive canonical nanori is NOT opted in during toggle or via-vocab-only.
    expect(
      buildDeckKanjiReadingTogglePatch(
        {
          readingSelectionMode: "all_except_hidden",
          readingRules: [],
        },
        { type: "kun", reading: "さ", okurigana: "く" },
        canonicalReadings,
      ),
    ).toEqual({
      readingSelectionMode: "selected_only",
      readingRules: [
        { readingType: "on", reading: "オウ", okurigana: "" },
        { readingType: "on", reading: "ヨウ", okurigana: "" },
        { readingType: "kun", reading: "さくら", okurigana: "" },
      ],
    });
  });

  it("derives deduplicated canonical meanings from vocab senses respecting locale and primary rules", () => {
    // Multi-sense primary vs. secondary (including empty leading sense and explanatory gloss).
    const multiSense = [
      {
        sortOrder: 0,
        resolvedLocale: "en",
        glosses: [],
      },
      {
        sortOrder: 1,
        resolvedLocale: "en",
        glosses: [
          { text: "to eat", isExpl: false, sortOrder: 0 },
          { text: "consumption of food", isExpl: true, sortOrder: 1 },
        ],
      },
      {
        sortOrder: 2,
        resolvedLocale: "en",
        glosses: [{ text: "to consume", isExpl: false, sortOrder: 0 }],
      },
    ];
    expect(vocabSensesToCanonicalMeanings(multiSense, "en")).toEqual([
      { text: "to eat", isPrimary: true, sortOrder: 0 },
      { text: "consumption of food", isPrimary: false, sortOrder: 1 },
      { text: "to consume", isPrimary: false, sortOrder: 2 },
    ]);

    // Mixed bilingual senses filter strictly to the matching target locale.
    const mixedBilingual = [
      {
        sortOrder: 0,
        resolvedLocale: "de",
        glosses: [
          { text: "essen", isExpl: false, sortOrder: 0 },
          { text: "Nahrung aufnehmen", isExpl: true, sortOrder: 1 },
        ],
      },
      {
        sortOrder: 1,
        resolvedLocale: "en",
        glosses: [{ text: "to swallow", isExpl: false, sortOrder: 0 }],
      },
      {
        sortOrder: 2,
        resolvedLocale: "de",
        glosses: [{ text: "speisen", isExpl: false, sortOrder: 0 }],
      },
    ];
    expect(vocabSensesToCanonicalMeanings(mixedBilingual, "de")).toEqual([
      { text: "essen", isPrimary: true, sortOrder: 0 },
      { text: "Nahrung aufnehmen", isPrimary: false, sortOrder: 1 },
      { text: "speisen", isPrimary: false, sortOrder: 2 },
    ]);

    // Pure fallback retains fallback senses when no sense matches the requested locale.
    const pureFallback = [
      {
        sortOrder: 0,
        resolvedLocale: "en",
        glosses: [{ text: "to eat", isExpl: false, sortOrder: 0 }],
      },
      {
        sortOrder: 1,
        resolvedLocale: "en",
        glosses: [{ text: "to live on", isExpl: false, sortOrder: 0 }],
      },
    ];
    expect(vocabSensesToCanonicalMeanings(pureFallback, "de")).toEqual([
      { text: "to eat", isPrimary: true, sortOrder: 0 },
      { text: "to live on", isPrimary: false, sortOrder: 1 },
    ]);

    // Trimming and Unicode NFC / case-insensitive deduplication with dense sortOrder.
    const unnormalized = [
      {
        sortOrder: 0,
        resolvedLocale: "de",
        glosses: [
          { text: "   ", isExpl: false, sortOrder: 0 },
          { text: "  Cafe\u0301  ", isExpl: false, sortOrder: 1 },
          { text: "café", isExpl: false, sortOrder: 2 },
        ],
      },
      {
        sortOrder: 1,
        resolvedLocale: "de",
        glosses: [
          { text: "CAFÉ", isExpl: false, sortOrder: 0 },
          { text: "  Kaffeehaus ", isExpl: false, sortOrder: 1 },
        ],
      },
    ];
    expect(vocabSensesToCanonicalMeanings(unnormalized, "de")).toEqual([
      { text: "Cafe\u0301", isPrimary: true, sortOrder: 0 },
      { text: "Kaffeehaus", isPrimary: false, sortOrder: 1 },
    ]);
  });
});
