import type { KanjiMeaning, KanjiReading, OverlayDTO } from "@momiji/core/api";
import { describe, expect, it } from "vitest";
import {
  applyMeaningQuickPreset,
  applyReadingQuickPreset,
  cloneOverlayValue,
  createEmptyOverlayValue,
  editorValueToPatchPersonalOverlay,
  editorValueToPutCollectionOverlay,
  formatReadingWithOkuriganaPreview,
  isMeaningSelected,
  isReadingSelected,
  overlayDtoToEditorValue,
  parseDotReading,
  resetPersonalOverlayValue,
  switchMeaningSelectionMode,
  switchReadingSelectionMode,
  toggleCanonicalMeaningRule,
  toggleCanonicalReadingRule,
} from "./overlayEditorMapping";

const PRIMARY_ON_READING: KanjiReading = {
  type: "on",
  reading: "ショク",
  okurigana: "",
  isPrimary: true,
  isJoyo: true,
  sortOrder: 0,
};
const SECONDARY_ON_READING: KanjiReading = {
  type: "on",
  reading: "ジキ",
  okurigana: "",
  isPrimary: false,
  isJoyo: true,
  sortOrder: 1,
};

const SAMPLE_READINGS: readonly KanjiReading[] = [
  PRIMARY_ON_READING,
  SECONDARY_ON_READING,
  { type: "kun", reading: "た", okurigana: "べる", isPrimary: true, isJoyo: true, sortOrder: 0 },
  { type: "kun", reading: "く", okurigana: "う", isPrimary: false, isJoyo: true, sortOrder: 1 },
];

const MEAL_MEANING: KanjiMeaning = { text: "meal", isPrimary: false, sortOrder: 2 };

const SAMPLE_MEANINGS: readonly KanjiMeaning[] = [
  { text: "eat", isPrimary: true, sortOrder: 0 },
  { text: "food", isPrimary: true, sortOrder: 1 },
  MEAL_MEANING,
];

describe("overlayEditorMapping", () => {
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
    expect(formatReadingWithOkuriganaPreview("た", "べます")).toBe("た（べます）");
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
      meaningMnemonic: "Good food",
      readingMnemonic: "Shock",
      note: "Lesson 4",
    };

    const editorValue = overlayDtoToEditorValue(dto);
    expect(editorValue.readingRules).toEqual([{ type: "on", reading: "ショク", okurigana: "" }]);
    expect(editorValue.synonyms).toEqual(["dine"]);

    // Mutating clone does not affect original value
    const cloned = cloneOverlayValue(editorValue);
    cloned.synonyms = ["changed"];
    expect(editorValue.synonyms).toEqual(["dine"]);

    // Radical PUT strips readings and readingMnemonic
    expect(editorValueToPutCollectionOverlay(editorValue, "radical", "en")).toEqual({
      readingSelectionMode: "all_except_hidden",
      readingRules: [],
      customReadings: [],
      meaningSelectionMode: "all_except_hidden",
      meaningRules: [{ locale: "de", meaningNorm: "essen" }],
      synonyms: ["dine"],
      meaningMnemonic: "Good food",
      readingMnemonic: "",
      note: "Lesson 4",
    });

    // Personal PATCH omits locked categories
    expect(
      editorValueToPatchPersonalOverlay(editorValue, "kanji", "en", ["readings", "mnemonics"]),
    ).toEqual({
      meaningSelectionMode: "all_except_hidden",
      meaningRules: [{ locale: "de", meaningNorm: "essen" }],
      synonyms: ["dine"],
    });
  });

  it("handles reading selection checks, presets, and mode switching without losing active set", () => {
    const empty = createEmptyOverlayValue();
    expect(isReadingSelected(PRIMARY_ON_READING, "all_except_hidden", new Set())).toBe(true);
    expect(isReadingSelected(PRIMARY_ON_READING, "selected_only", new Set())).toBe(false);

    const primaryOnly = applyReadingQuickPreset(empty, "primary", SAMPLE_READINGS);
    expect(primaryOnly.readingSelectionMode).toBe("selected_only");
    expect(primaryOnly.readingRules).toEqual([
      { type: "on", reading: "ショク", okurigana: "" },
      { type: "kun", reading: "た", okurigana: "べる" },
    ]);

    const switched = switchReadingSelectionMode(primaryOnly, "all_except_hidden", SAMPLE_READINGS);
    expect(switched.readingSelectionMode).toBe("all_except_hidden");
    expect(switched.readingRules).toEqual([
      { type: "on", reading: "ジキ", okurigana: "" },
      { type: "kun", reading: "く", okurigana: "う" },
    ]);

    const toggled = toggleCanonicalReadingRule(switched, SECONDARY_ON_READING);
    expect(toggled.readingRules).toEqual([{ type: "kun", reading: "く", okurigana: "う" }]);

    expect(applyReadingQuickPreset(toggled, "all", SAMPLE_READINGS)).toEqual(empty);
  });

  it("handles meaning selection checks, presets, mode switching, and locked personal reset", () => {
    const empty = createEmptyOverlayValue();
    expect(isMeaningSelected("Meal", "all_except_hidden", new Set(["meal"]))).toBe(false);
    expect(isMeaningSelected("Meal", "selected_only", new Set(["meal"]))).toBe(true);

    const primaryMeanings = applyMeaningQuickPreset(empty, "primary", SAMPLE_MEANINGS, "en");
    expect(primaryMeanings.meaningSelectionMode).toBe("selected_only");
    expect(primaryMeanings.meaningRules).toEqual([
      { locale: "en", meaningNorm: "eat" },
      { locale: "en", meaningNorm: "food" },
    ]);

    const switched = switchMeaningSelectionMode(
      primaryMeanings,
      "all_except_hidden",
      SAMPLE_MEANINGS,
      "en",
    );
    expect(switched.meaningRules).toEqual([{ locale: "en", meaningNorm: "meal" }]);

    const toggled = toggleCanonicalMeaningRule(switched, MEAL_MEANING, "en");
    expect(toggled.meaningRules).toEqual([]);

    const dirty = {
      ...primaryMeanings,
      readingSelectionMode: "selected_only" as const,
      customReadings: [{ type: "kun" as const, reading: "た", okurigana: "べます" }],
      synonyms: ["bite"],
      meaningMnemonic: "Custom",
      readingMnemonic: "Custom",
      note: "Custom",
    };

    const reset = resetPersonalOverlayValue(dirty, new Set(["readings"]));
    expect(reset.readingSelectionMode).toBe("selected_only");
    expect(reset.customReadings).toHaveLength(1);
    expect(reset.meaningSelectionMode).toBe("all_except_hidden");
    expect(reset.meaningRules).toEqual([]);
    expect(reset.synonyms).toEqual([]);
    expect(reset.meaningMnemonic).toBe("");
    expect(reset.readingMnemonic).toBe("");
    expect(reset.note).toBe("");
  });
});
