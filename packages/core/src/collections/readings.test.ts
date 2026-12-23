import { describe, expect, it } from "vitest";
import type { CollectionItemDTO } from "../api/client.js";
import { formatDeckVocabReading, formatKanjiPlainReadings } from "./readings.js";

function makeKanjiItem(
  overrides: Partial<CollectionItemDTO["overlaySummary"]> = {},
): CollectionItemDTO {
  return {
    position: 0,
    note: null,
    parentEntryId: null,
    parentRole: null,
    createdAt: "2026-12-21T00:00:00Z",
    updatedAt: "2026-12-21T00:00:00Z",
    entry: {
      id: "k_sei",
      kind: "kanji",
      character: "生",
      slug: null,
      displayName: "life",
      positions: [],
      meanings: [{ text: "life", isPrimary: true, sortOrder: 0 }],
      readings: [
        { type: "on", reading: "セイ", okurigana: "", isPrimary: true, isJoyo: true, sortOrder: 0 },
        {
          type: "on",
          reading: "ショウ",
          okurigana: "",
          isPrimary: false,
          isJoyo: true,
          sortOrder: 1,
        },
        {
          type: "kun",
          reading: "い",
          okurigana: "きる",
          isPrimary: true,
          isJoyo: true,
          sortOrder: 2,
        },
        {
          type: "kun",
          reading: "う",
          okurigana: "まれる",
          isPrimary: false,
          isJoyo: true,
          sortOrder: 3,
        },
        {
          type: "kun",
          reading: "なま",
          okurigana: "",
          isPrimary: false,
          isJoyo: true,
          sortOrder: 4,
        },
      ],
    },
    overlaySummary: {
      hasOverlay: false,
      activeReadingCount: 5,
      totalReadingCount: 5,
      activeReadings: [],
      customReadings: [],
      hasMnemonic: false,
      hasNote: false,
      readingSelectionMode: "all_except_hidden",
      ...overrides,
      effectiveMeanings: overrides.effectiveMeanings ?? [],
    },
  };
}

function makeVocabItem(
  displayForm: string,
  primaryReading: string,
  activeReading?: string,
): CollectionItemDTO {
  return {
    position: 0,
    note: null,
    parentEntryId: null,
    parentRole: null,
    createdAt: "2026-12-21T00:00:00Z",
    updatedAt: "2026-12-21T00:00:00Z",
    entry: {
      id: `v_${displayForm}`,
      kind: "vocab",
      character: null,
      slug: null,
      displayName: displayForm,
      positions: [],
      meanings: [],
      readings: [],
      vocab: {
        displayForm,
        primaryReading,
        primaryGlosses: ["gloss"],
        pos: ["n"],
        isCommon: true,
        usuallyKana: displayForm === primaryReading,
        kanjiIds: [],
      },
    },
    overlaySummary: {
      hasOverlay: activeReading !== undefined,
      activeReadingCount: activeReading !== undefined ? 1 : 0,
      totalReadingCount: 1,
      activeReadings:
        activeReading !== undefined
          ? [
              {
                readingType: "vocab",
                reading: activeReading,
                okurigana: "",
                isPrimary: true,
                isJoyo: false,
                sortOrder: 0,
                source: "base",
              },
            ]
          : [],
      customReadings: [],
      effectiveMeanings: [],
      hasMnemonic: false,
      hasNote: false,
      readingSelectionMode: "all_except_hidden",
    },
  };
}

describe("@momiji/core/collections/readings", () => {
  it("formats active kanji readings with Japanese comma and overflow count", () => {
    const item = makeKanjiItem({
      hasOverlay: true,
      readingSelectionMode: "selected_only",
      activeReadingCount: 5,
      totalReadingCount: 8,
      activeReadings: [
        {
          readingType: "on",
          reading: "セイ",
          okurigana: "",
          isPrimary: true,
          isJoyo: true,
          sortOrder: 0,
          source: "base",
        },
        {
          readingType: "on",
          reading: "ショウ",
          okurigana: "",
          isPrimary: false,
          isJoyo: true,
          sortOrder: 1,
          source: "base",
        },
        {
          readingType: "kun",
          reading: "い",
          okurigana: "きる",
          isPrimary: true,
          isJoyo: true,
          sortOrder: 2,
          source: "base",
        },
        {
          readingType: "kun",
          reading: "う",
          okurigana: "まれる",
          isPrimary: false,
          isJoyo: true,
          sortOrder: 3,
          source: "base",
        },
        {
          readingType: "kun",
          reading: "なま",
          okurigana: "",
          isPrimary: false,
          isJoyo: true,
          sortOrder: 4,
          source: "base",
        },
      ],
    });

    expect(formatKanjiPlainReadings(item)).toEqual({
      text: "セイ、ショウ、い.きる、う.まれる",
      shown: ["セイ", "ショウ", "い.きる", "う.まれる"],
      overflowCount: 1,
      activeCount: 5,
      totalCount: 8,
      isViaVocabOnly: false,
    });
  });

  it("reports Via vocab only for 0-reading selected_only overlays without falling back to canonical", () => {
    const item = makeKanjiItem({
      hasOverlay: true,
      readingSelectionMode: "selected_only",
      activeReadingCount: 0,
      totalReadingCount: 5,
      activeReadings: [],
    });

    expect(formatKanjiPlainReadings(item)).toEqual({
      text: "",
      shown: [],
      overflowCount: 0,
      activeCount: 0,
      totalCount: 5,
      isViaVocabOnly: true,
    });
  });

  it("falls back to non-nanori canonical readings when no overlay summary readings are populated", () => {
    const item = makeKanjiItem({
      hasOverlay: false,
      activeReadingCount: 0,
      totalReadingCount: 0,
      activeReadings: [],
      readingSelectionMode: "all_except_hidden",
    });

    expect(formatKanjiPlainReadings(item, 3)).toEqual({
      text: "セイ、ショウ、い.きる",
      shown: ["セイ", "ショウ", "い.きる"],
      overflowCount: 2,
      activeCount: 5,
      totalCount: 5,
      isViaVocabOnly: false,
    });
  });

  it("formats plain vocab readings and suppresses redundant readings on kana-only words", () => {
    expect(formatDeckVocabReading(makeVocabItem("学生", "がくせい", "がくせい"))).toBe("がくせい");
    expect(formatDeckVocabReading(makeVocabItem("ありがとう", "ありがとう", "ありがとう"))).toBe(
      "",
    );
    expect(formatDeckVocabReading(makeVocabItem("生まれる", "うまれる"))).toBe("うまれる");
    expect(formatDeckVocabReading(makeKanjiItem())).toBe("");
  });
});
