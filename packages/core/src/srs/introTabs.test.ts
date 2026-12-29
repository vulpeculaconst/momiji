import { describe, expect, it } from "vitest";
import type { SRSLessonEntryIntroDTO } from "../api/client.js";
import {
  getIntroTabs,
  getTargetTabIds,
  isWritingEasyCapped,
  resolveInitialIntroTab,
  resolveReviewBackTab,
} from "./introTabs.js";

function makeKanjiIntro(
  overrides: Partial<SRSLessonEntryIntroDTO> & {
    strokePaths?: string[];
    attachedCount?: number;
  } = {},
): SRSLessonEntryIntroDTO {
  const attachedVocab = Array.from({ length: overrides.attachedCount ?? 1 }, (_, i) => ({
    entryId: `voc_${i}`,
    displayForm: "説明",
    primaryReading: "せつめい",
    primaryMeaning: "Explanation",
    readings: [],
  }));
  return {
    position: 0,
    entryId: "kan_mei",
    entryKind: "kanji",
    originLocale: "en",
    targetFacets: overrides.targetFacets ?? [
      { cardType: "kanji_meaning", facetKey: "meaning" },
      { cardType: "kanji_reading", facetKey: "reading:on" },
      { cardType: "kanji_writing", facetKey: "writing" },
    ],
    payload: {
      entryKind: "kanji",
      character: "明",
      strokeCount: 8,
      strokePaths: overrides.strokePaths ?? ["M0,0L10,10"],
      components: [],
      activeLocale: "en",
      resolvedMeaningLocale: "en",
      meanings: [{ text: "Bright", isPrimary: true, source: "base" }],
      userSynonyms: [],
      readings: [],
      meaningMnemonic: null,
      meaningMnemonicLocale: "en",
      meaningMnemonicSource: "base",
      userMeaningMnemonic: null,
      readingMnemonic: null,
      readingMnemonicLocale: "en",
      readingMnemonicSource: "base",
      userReadingMnemonic: null,
      deckNote: null,
      attachedVocab,
    },
  };
}

describe("introTabs", () => {
  it("builds adaptive tabs for kanji with optional vocab only when attached", () => {
    expect(getIntroTabs(makeKanjiIntro({ attachedCount: 1 }))).toEqual([
      { id: "meaning" },
      { id: "reading" },
      { id: "strokes" },
      { id: "vocab", optional: true },
    ]);
    expect(getIntroTabs(makeKanjiIntro({ attachedCount: 0, strokePaths: [] }))).toEqual([
      { id: "meaning" },
      { id: "reading" },
    ]);
  });

  it("opens incremental writing-only kanji directly on strokes", () => {
    const entry = makeKanjiIntro({
      targetFacets: [{ cardType: "kanji_writing", facetKey: "writing" }],
    });
    expect([...getTargetTabIds(entry.targetFacets)]).toEqual(["strokes"]);
    expect(resolveInitialIntroTab(entry)).toBe("strokes");
  });

  it("maps review card types and writing misses correctly", () => {
    expect(resolveReviewBackTab("radical_naming", "name")).toBe("meaning");
    expect(resolveReviewBackTab("kanji_meaning", "meaning")).toBe("meaning");
    expect(resolveReviewBackTab("kanji_reading", "reading:on")).toBe("reading");
    expect(resolveReviewBackTab("vocab_reading", "reading:vocab")).toBe("reading");
    expect(resolveReviewBackTab("kanji_writing", "writing")).toBe("strokes");
    expect(resolveReviewBackTab("vocab_meaning", "meaning")).toBe("meaning");

    expect(isWritingEasyCapped("kanji_writing", 0)).toBe(false);
    expect(isWritingEasyCapped("kanji_writing", 2)).toBe(true);
    expect(isWritingEasyCapped("kanji_writing", 0, true)).toBe(true);
    expect(isWritingEasyCapped("kanji_meaning", 2)).toBe(false);
    expect(isWritingEasyCapped("kanji_meaning", 0, true)).toBe(false);
  });
});
