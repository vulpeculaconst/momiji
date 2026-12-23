import { describe, expect, it } from "vitest";
import type {
  CustomReadingDTO,
  EffectiveCollectionItemDTO,
  KanjiComponentRef,
  KanjiDetail,
  KanjiReading,
} from "../api/client.js";
import { toApiRichDoc } from "../overlays/index.js";
import { plainTextToRichDoc } from "../richtext/index.js";
import {
  deriveCustomReadingKeys,
  deriveDisplayReadings,
  deriveHiddenReadings,
  deriveSortedComponents,
  deriveSplitMeanings,
  deriveToggledReadingRules,
  hasKanjiNotesContent,
} from "./kanjiDetailDerivations.js";

function rt(text: string) {
  return toApiRichDoc(plainTextToRichDoc(text));
}

const ON_READING: KanjiReading = {
  type: "on",
  reading: "キョウ",
  okurigana: "",
  isPrimary: true,
  isJoyo: true,
  sortOrder: 0,
};

const KUN_READING: KanjiReading = {
  type: "kun",
  reading: "ひび",
  okurigana: "く",
  isPrimary: true,
  isJoyo: true,
  sortOrder: 1,
};

const NANORI_READING: KanjiReading = {
  type: "nanori",
  reading: "おと",
  okurigana: "",
  isPrimary: false,
  isJoyo: false,
  sortOrder: 2,
};

const SAMPLE_READINGS: KanjiReading[] = [ON_READING, KUN_READING, NANORI_READING];

const SAMPLE_KANJI: Pick<
  KanjiDetail,
  "meanings" | "readings" | "meaningMnemonic" | "readingMnemonic" | "etymologyNote"
> = {
  meanings: [
    { text: "echo", isPrimary: true, sortOrder: 0 },
    { text: "resound", isPrimary: false, sortOrder: 1 },
  ],
  readings: SAMPLE_READINGS,
  meaningMnemonic: rt("Sound returning."),
  readingMnemonic: rt("KYO."),
  etymologyNote: rt("Phono-semantic compound."),
};

describe("deriveSplitMeanings", () => {
  it("returns empty primary and secondary lists when kanji is undefined", () => {
    expect(deriveSplitMeanings(undefined, undefined)).toEqual({ primary: [], secondary: [] });
  });

  it("splits canonical meanings when no effective deck context exists", () => {
    const result = deriveSplitMeanings(SAMPLE_KANJI, undefined);
    expect(result.primary.map((m) => m.text)).toEqual(["echo"]);
    expect(result.secondary.map((m) => m.text)).toEqual(["resound"]);
  });

  it("prefers base-source meanings from effective item over non-base meanings", () => {
    const effective: Pick<EffectiveCollectionItemDTO, "meanings"> = {
      meanings: [
        {
          meaning: "custom syn",
          isPrimary: true,
          sortOrder: 0,
          locale: "en",
          source: "collection",
        },
        { meaning: "reverberate", isPrimary: true, sortOrder: 1, locale: "de", source: "base" },
      ],
    };
    const result = deriveSplitMeanings(SAMPLE_KANJI, effective);
    expect(result.primary).toEqual([
      { text: "reverberate", isPrimary: true, sortOrder: 1, resolvedLocale: "de" },
    ]);
    expect(result.secondary).toEqual([]);
  });

  it("falls back to non-base effective meanings when no base meanings remain visible", () => {
    const effective: Pick<EffectiveCollectionItemDTO, "meanings"> = {
      meanings: [
        {
          meaning: "custom syn",
          isPrimary: false,
          sortOrder: 0,
          locale: "en",
          source: "collection",
        },
      ],
    };
    const result = deriveSplitMeanings(SAMPLE_KANJI, effective);
    expect(result.primary).toEqual([]);
    expect(result.secondary).toEqual([
      { text: "custom syn", isPrimary: false, sortOrder: 0, resolvedLocale: "en" },
    ]);
  });

  it("falls back to canonical meanings when effective meanings array is empty", () => {
    const result = deriveSplitMeanings(SAMPLE_KANJI, { meanings: [] });
    expect(result.primary.map((m) => m.text)).toEqual(["echo"]);
    expect(result.secondary.map((m) => m.text)).toEqual(["resound"]);
  });
});

describe("deriveCustomReadingKeys", () => {
  it("builds natural keys for custom readings", () => {
    const custom: CustomReadingDTO[] = [
      { readingType: "kun", reading: "ひび", okurigana: "き", isPrimary: false, sortOrder: 0 },
    ];
    const keys = deriveCustomReadingKeys(custom);
    expect(keys.has("kun\0ひび\0き")).toBe(true);
    expect(deriveCustomReadingKeys(undefined).size).toBe(0);
  });
});

describe("deriveDisplayReadings", () => {
  it("returns empty array when kanji is undefined", () => {
    expect(deriveDisplayReadings(undefined, undefined, true, undefined)).toEqual([]);
  });

  it("merges visible and hidden canonical readings from effective deck item", () => {
    const effective: Pick<EffectiveCollectionItemDTO, "readings" | "hiddenCanonicalReadings"> = {
      readings: [
        {
          readingType: "on",
          reading: "キョウ",
          okurigana: "",
          isPrimary: true,
          isJoyo: true,
          sortOrder: 0,
          source: "base",
        },
      ],
      hiddenCanonicalReadings: [
        {
          readingType: "kun",
          reading: "ひび",
          okurigana: "く",
          isJoyo: true,
          isPrimary: true,
          sortOrder: 1,
        },
      ],
    };
    const result = deriveDisplayReadings(SAMPLE_KANJI, effective, true, undefined);
    expect(result).toEqual([
      { type: "on", reading: "キョウ", okurigana: "", isPrimary: true, isJoyo: true, sortOrder: 0 },
      {
        type: "kun",
        reading: "ひび",
        okurigana: "く",
        isPrimary: false,
        isJoyo: true,
        sortOrder: 1000,
      },
    ]);
  });

  it("ignores custom readings when unauthenticated", () => {
    const custom: CustomReadingDTO[] = [
      { readingType: "on", reading: "ケイ", okurigana: "", isPrimary: false, sortOrder: 0 },
    ];
    expect(deriveDisplayReadings(SAMPLE_KANJI, undefined, false, custom)).toEqual(SAMPLE_READINGS);
  });

  it("appends non-duplicate personal custom readings when authenticated", () => {
    const custom: CustomReadingDTO[] = [
      { readingType: "on", reading: "キョウ", okurigana: "", isPrimary: true, sortOrder: 0 },
      { readingType: "on", reading: "ケイ", okurigana: "", isPrimary: false, sortOrder: 4 },
    ];
    const result = deriveDisplayReadings(SAMPLE_KANJI, undefined, true, custom);
    expect(result).toHaveLength(4);
    expect(result[3]).toEqual({
      type: "on",
      reading: "ケイ",
      okurigana: "",
      isPrimary: false,
      isJoyo: true,
      sortOrder: 4,
    });
  });
});

describe("deriveHiddenReadings", () => {
  it("returns empty array when unauthenticated or missing kanji", () => {
    expect(deriveHiddenReadings(SAMPLE_KANJI, undefined, false, undefined)).toEqual([]);
    expect(deriveHiddenReadings(undefined, undefined, true, undefined)).toEqual([]);
  });

  it("maps effective hidden canonical readings", () => {
    const result = deriveHiddenReadings(
      SAMPLE_KANJI,
      {
        hiddenCanonicalReadings: [
          {
            readingType: "kun",
            reading: "ひび",
            okurigana: "く",
            isJoyo: true,
            isPrimary: true,
            sortOrder: 1,
          },
        ],
      },
      true,
      undefined,
    );
    expect(result).toEqual([
      {
        type: "kun",
        reading: "ひび",
        okurigana: "く",
        isPrimary: false,
        isJoyo: true,
        sortOrder: 1000,
      },
    ]);
  });

  it("computes hidden readings for all_except_hidden and selected_only modes with nanori opt-in", () => {
    const rule = { readingType: "on" as const, reading: "キョウ", okurigana: "" };
    const nanoriRule = { readingType: "nanori" as const, reading: "おと", okurigana: "" };
    expect(
      deriveHiddenReadings(SAMPLE_KANJI, undefined, true, undefined).map((r) => r.reading),
    ).toEqual(["おと"]);

    expect(
      deriveHiddenReadings(SAMPLE_KANJI, undefined, true, {
        readingSelectionMode: "all_except_hidden",
        readingRules: [rule],
      }).map((r) => r.reading),
    ).toEqual(["キョウ", "おと"]);

    expect(
      deriveHiddenReadings(SAMPLE_KANJI, undefined, true, {
        readingSelectionMode: "all_except_hidden",
        readingRules: [nanoriRule],
      }).map((r) => r.reading),
    ).toEqual([]);

    expect(
      deriveHiddenReadings(SAMPLE_KANJI, undefined, true, {
        readingSelectionMode: "selected_only",
        readingRules: [rule],
      }).map((r) => r.reading),
    ).toEqual(["ひび", "おと"]);
  });
});

describe("deriveSortedComponents", () => {
  it("sorts components by sortOrder without mutating the source array", () => {
    const components: KanjiComponentRef[] = [
      {
        componentId: "b",
        kind: "radical",
        character: "音",
        slug: "sound",
        displayName: "Sound",
        role: "semantic",
        sortOrder: 2,
      },
      {
        componentId: "a",
        kind: "kanji",
        character: "郷",
        slug: null,
        displayName: "Hometown",
        role: "phonetic",
        sortOrder: 0,
      },
    ];
    const sorted = deriveSortedComponents(components);
    expect(sorted.map((c) => c.componentId)).toEqual(["a", "b"]);
    expect(components.map((c) => c.componentId)).toEqual(["b", "a"]);
    expect(deriveSortedComponents(undefined)).toEqual([]);
  });
});

describe("deriveToggledReadingRules", () => {
  it("adds missing reading rule, removes existing rule, and strips stale non-canonical rules", () => {
    const staleRule = { readingType: "on" as const, reading: "OLD", okurigana: "" };
    const added = deriveToggledReadingRules(SAMPLE_READINGS, [staleRule], ON_READING);
    expect(added).toEqual([{ readingType: "on", reading: "キョウ", okurigana: "" }]);

    const removed = deriveToggledReadingRules(SAMPLE_READINGS, added, ON_READING);
    expect(removed).toEqual([]);
  });
});

describe("hasKanjiNotesContent", () => {
  it("detects presence of non-empty mnemonics, deck notes, or etymology", () => {
    const emptyKanji = { meaningMnemonic: rt("  "), readingMnemonic: null, etymologyNote: null };
    expect(hasKanjiNotesContent(emptyKanji, undefined)).toBe(false);
    expect(hasKanjiNotesContent({ ...emptyKanji, etymologyNote: rt("Origin") }, undefined)).toBe(
      true,
    );
    expect(
      hasKanjiNotesContent(emptyKanji, {
        meaningMnemonic: null,
        readingMnemonic: null,
        deckNote: rt("Lesson 1"),
      }),
    ).toBe(true);
    expect(
      hasKanjiNotesContent(
        { meaningMnemonic: rt("Base"), readingMnemonic: null, etymologyNote: null },
        { meaningMnemonic: null, readingMnemonic: null, deckNote: null },
      ),
    ).toBe(false);
  });
});
