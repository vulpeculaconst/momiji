import { describe, expect, it } from "vitest";
import type { EffectiveCollectionItemDTO } from "../api/client.js";
import { buildDeckOverlayWithAddedSynonym, DeckSynonymError } from "./synonymOverlay.js";

function makeEffectiveItem(
  overrides?: Partial<EffectiveCollectionItemDTO["deckOverlay"]>,
): EffectiveCollectionItemDTO {
  return {
    activeLocale: "en",
    canonicalMeaningMnemonic: "",
    canonicalReadingMnemonic: "",
    deckNote: "Remember this kanji",
    deckOverlay: {
      note: "Remember this kanji",
      readingSelectionMode: "selected_only",
      readingRules: [{ readingType: "on", reading: "カイ", okurigana: "" }],
      customReadings: [
        {
          readingType: "kun",
          reading: "うみ",
          okurigana: "",
          isPrimary: true,
          sortOrder: 0,
        },
      ],
      translations: {
        en: {
          meaningSelectionMode: "all_except_hidden",
          meaningRules: ["water"],
          synonyms: ["brine"],
          meaningMnemonic: "English mnemonic",
          readingMnemonic: "English reading",
        },
        de: {
          meaningSelectionMode: "selected_only",
          meaningRules: ["meer"],
          synonyms: ["Ozean"],
          meaningMnemonic: "Deutscher Merkspruch",
          readingMnemonic: "",
        },
      },
      ...overrides,
    },
    enabledLocales: ["en", "de"],
    entry: {
      id: "k_umi",
      kind: "kanji",
      character: "海",
      displayName: "sea",
      positions: [],
      meanings: [{ text: "sea", isPrimary: true, sortOrder: 0 }],
      readings: [],
      strokeCount: 9,
      jlptLevel: 4,
      joyoGrade: 2,
    },
    hiddenCanonicalMeanings: [],
    hiddenCanonicalReadings: [],
    meaningMnemonic: "English mnemonic",
    meaningMnemonicLocale: "en",
    meaningMnemonicSource: "collection",
    meanings: [],
    parentEntryId: null,
    primaryLocale: "en",
    readingMnemonic: "English reading",
    readingMnemonicLocale: "en",
    readingMnemonicSource: "collection",
    readings: [],
    resolvedMeaningLocale: "en",
  };
}

describe("buildDeckOverlayWithAddedSynonym", () => {
  it("preserves all overlay fields and locales while appending trimmed synonym", () => {
    const item = makeEffectiveItem();
    const result = buildDeckOverlayWithAddedSynonym(item, "en", "  Deep Blue  ");

    expect(result).toEqual({
      note: "Remember this kanji",
      readingSelectionMode: "selected_only",
      readingRules: [{ readingType: "on", reading: "カイ", okurigana: "" }],
      customReadings: [
        {
          readingType: "kun",
          reading: "うみ",
          okurigana: "",
          isPrimary: true,
          sortOrder: 0,
        },
      ],
      translations: {
        en: {
          meaningSelectionMode: "all_except_hidden",
          meaningRules: ["water"],
          synonyms: ["brine", "Deep Blue"],
          meaningMnemonic: "English mnemonic",
          readingMnemonic: "English reading",
        },
        de: {
          meaningSelectionMode: "selected_only",
          meaningRules: ["meer"],
          synonyms: ["Ozean"],
          meaningMnemonic: "Deutscher Merkspruch",
          readingMnemonic: "",
        },
      },
    });

    // Does not mutate input DTO
    expect(item.deckOverlay.translations.en?.synonyms).toEqual(["brine"]);
  });

  it("initializes a missing locale translation cleanly", () => {
    const item = makeEffectiveItem({ translations: {} });
    const result = buildDeckOverlayWithAddedSynonym(item, "DE", "Meereswasser");
    expect(result.translations?.de).toEqual({
      meaningSelectionMode: "all_except_hidden",
      meaningRules: [],
      synonyms: ["Meereswasser"],
      meaningMnemonic: "",
      readingMnemonic: "",
    });
  });

  it("deduplicates case-insensitively and preserves existing list idempotently", () => {
    const item = makeEffectiveItem();
    const result = buildDeckOverlayWithAddedSynonym(item, "en", "  BRINE  ");
    expect(result.translations?.en?.synonyms).toEqual(["brine"]);
  });

  it("throws DeckSynonymError for empty, invalid locale, too_long, or >20 synonym cap", () => {
    const item = makeEffectiveItem();

    expect(() => buildDeckOverlayWithAddedSynonym(item, "   ", "ocean")).toThrow(DeckSynonymError);
    try {
      buildDeckOverlayWithAddedSynonym(item, "en", "   ");
      expect.unreachable("should have thrown");
    } catch (err) {
      expect(err).toBeInstanceOf(DeckSynonymError);
      expect((err as DeckSynonymError).reason).toBe("empty");
    }

    try {
      buildDeckOverlayWithAddedSynonym(item, "en", "x".repeat(81));
      expect.unreachable("should have thrown");
    } catch (err) {
      expect(err).toBeInstanceOf(DeckSynonymError);
      expect((err as DeckSynonymError).reason).toBe("too_long");
    }

    const fullItem = makeEffectiveItem({
      translations: {
        en: {
          meaningSelectionMode: "all_except_hidden",
          meaningRules: [],
          synonyms: Array.from({ length: 20 }, (_, i) => `syn-${i}`),
          meaningMnemonic: "",
          readingMnemonic: "",
        },
      },
    });
    try {
      buildDeckOverlayWithAddedSynonym(fullItem, "en", "syn-20");
      expect.unreachable("should have thrown");
    } catch (err) {
      expect(err).toBeInstanceOf(DeckSynonymError);
      expect((err as DeckSynonymError).reason).toBe("too_many");
    }
  });
});
