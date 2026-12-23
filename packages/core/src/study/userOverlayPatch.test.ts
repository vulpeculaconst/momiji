import { describe, expect, it } from "vitest";
import type {
  KanjiMeaningCardDTO,
  KanjiReadingCardDTO,
  KanjiWritingCardDTO,
  RadicalNamingCardDTO,
  StudySessionDetailDTO,
  VocabMeaningCardDTO,
  VocabReadingCardDTO,
} from "../api/client.js";
import type { ApiRichDoc } from "../overlays/index.js";
import { plainTextToRichDoc } from "../richtext/index.js";
import { applyUserOverlayToStudyCard, applyUserOverlayToStudySession } from "./userOverlayPatch.js";

function rt(text: string): ApiRichDoc {
  const doc = plainTextToRichDoc(text);
  if (!doc) {
    throw new Error(`Expected non-empty RichDoc for "${text}"`);
  }
  return doc as unknown as ApiRichDoc;
}

function makeKanjiMeaning(entryId: string, id: string): KanjiMeaningCardDTO {
  return {
    id,
    cardType: "kanji_meaning",
    facetKey: "meaning",
    entryId,
    entryKind: "kanji",
    status: "pending",
    attemptCount: 1,
    wrongCount: 1,
    lastOutcome: "incorrect",
    lastOverridden: false,
    payload: {
      character: "海",
      activeLocale: "en",
      resolvedMeaningLocale: "en",
      meanings: [{ text: "sea", isPrimary: true, source: "base" }],
      userSynonyms: ["old"],
      meaningMnemonic: rt("deck meaning mnemonic"),
      meaningMnemonicLocale: "en",
      meaningMnemonicSource: "collection",
      userMeaningMnemonic: null,
      deckNote: rt("keep note"),
      components: [],
      strokeCount: 9,
    },
  };
}

function makeKanjiReading(entryId: string, id: string): KanjiReadingCardDTO {
  return {
    id,
    cardType: "kanji_reading",
    facetKey: "reading:on",
    entryId,
    entryKind: "kanji",
    status: "pending",
    attemptCount: 0,
    wrongCount: 0,
    lastOutcome: null,
    lastOverridden: false,
    payload: {
      character: "海",
      readingType: "on",
      activeLocale: "en",
      readings: [{ reading: "カイ", okurigana: "", isPrimary: true, isJoyo: true, source: "base" }],
      readingMnemonic: rt("deck reading mnemonic"),
      readingMnemonicLocale: "en",
      readingMnemonicSource: "base",
      userReadingMnemonic: null,
      deckNote: null,
      meanings: ["sea"],
      components: [],
    },
  };
}

function makeVocabMeaning(entryId: string, id: string): VocabMeaningCardDTO {
  return {
    id,
    cardType: "vocab_meaning",
    facetKey: "meaning",
    entryId,
    entryKind: "vocab",
    status: "pending",
    attemptCount: 0,
    wrongCount: 0,
    lastOutcome: null,
    lastOverridden: false,
    payload: {
      displayForm: "火山",
      primaryReading: "かざん",
      furiganaSegments: [],
      usuallyKana: false,
      activeLocale: "en",
      resolvedMeaningLocale: "en",
      meanings: [{ text: "volcano", isPrimary: true, source: "base" }],
      userSynonyms: [],
      senses: [],
      meaningMnemonic: rt("base volcano meaning"),
      meaningMnemonicLocale: "en",
      meaningMnemonicSource: "base",
      userMeaningMnemonic: null,
      deckNote: null,
      kanji: [],
    },
  };
}

function makeVocabReading(entryId: string, id: string): VocabReadingCardDTO {
  return {
    id,
    cardType: "vocab_reading",
    facetKey: "reading:vocab",
    entryId,
    entryKind: "vocab",
    status: "pending",
    attemptCount: 0,
    wrongCount: 0,
    lastOutcome: null,
    lastOverridden: false,
    payload: {
      displayForm: "火山",
      primaryReading: "かざん",
      furiganaSegments: [],
      activeLocale: "en",
      readings: [
        { reading: "かざん", okurigana: "", isPrimary: true, isJoyo: true, source: "base" },
      ],
      readingMnemonic: rt("base volcano reading"),
      readingMnemonicLocale: "en",
      readingMnemonicSource: "base",
      userReadingMnemonic: null,
      deckNote: null,
      meanings: ["volcano"],
      senses: [],
      kanji: [],
    },
  };
}

function makeRadicalNaming(entryId: string, id: string): RadicalNamingCardDTO {
  return {
    id,
    cardType: "radical_naming",
    facetKey: "name",
    entryId,
    entryKind: "radical",
    status: "pending",
    attemptCount: 0,
    wrongCount: 0,
    lastOutcome: null,
    lastOverridden: false,
    payload: {
      character: "氵",
      slug: "water-left",
      activeLocale: "en",
      resolvedMeaningLocale: "en",
      meanings: [{ text: "water", isPrimary: true, source: "base" }],
      userSynonyms: ["old"],
      meaningMnemonic: rt("deck radical mnemonic"),
      meaningMnemonicLocale: "en",
      meaningMnemonicSource: "collection",
      userMeaningMnemonic: null,
      deckNote: rt("keep radical note"),
      positions: ["hen"],
      strokeCount: 3,
    },
  };
}

function makeKanjiWriting(entryId: string, id: string): KanjiWritingCardDTO {
  return {
    id,
    cardType: "kanji_writing",
    facetKey: "writing",
    entryId,
    entryKind: "kanji",
    status: "pending",
    attemptCount: 0,
    wrongCount: 0,
    lastOutcome: null,
    lastOverridden: false,
    payload: {
      character: "海",
      activeLocale: "en",
      resolvedMeaningLocale: "en",
      meanings: ["sea"],
      readings: [{ reading: "カイ", okurigana: "", readingType: "on" }],
      meaningMnemonic: rt("deck writing meaning mnemonic"),
      meaningMnemonicLocale: "en",
      meaningMnemonicSource: "base",
      userMeaningMnemonic: null,
      deckNote: rt("keep writing note"),
      components: [],
      strokeCount: 9,
      strokePaths: ["M10,10L90,10"],
    },
  };
}

function makeSession(
  currentCard: StudySessionDetailDTO["currentCard"],
  upcomingCards: StudySessionDetailDTO["upcomingCards"],
): StudySessionDetailDTO {
  return {
    id: "stu_1",
    kind: "adhoc",
    status: "active",
    source: {
      kind: "collection",
      collectionId: "col_1",
      collectionTitle: "Deck",
      includeSubcollections: false,
      activeLocale: "en",
    },
    order: "deck_interleaved",
    retryMissed: true,
    cardTypes: ["kanji_meaning", "kanji_reading", "vocab_meaning", "vocab_reading"],
    settings: {
      modality: "typed",
      meaningStrictness: "any_one",
      readingStrictness: "count_shown",
      okuriganaMode: "guided",
    },
    progress: {
      totalCards: 4,
      clearedCards: 0,
      failedCards: 0,
      remainingCards: 4,
      firstTryCorrectCards: 0,
      totalAttempts: 0,
      accuracy: null,
    },
    createdAt: "2026-12-22T00:00:00Z",
    updatedAt: "2026-12-22T00:00:00Z",
    lastActivityAt: "2026-12-22T00:00:00Z",
    completedAt: null,
    expiresAt: "2026-12-29T00:00:00Z",
    currentCard,
    upcomingCards,
  };
}

describe("userOverlayPatch", () => {
  const overlay = {
    synonyms: ["ocean", "brine"],
    meaningMnemonic: rt("my meaning story"),
    readingMnemonic: rt("my reading story"),
  };

  it("updates only user overlay fields across all 6 card types without touching deck data", () => {
    const rn = applyUserOverlayToStudyCard(makeRadicalNaming("r_1", "c_0"), overlay);
    expect(rn.cardType).toBe("radical_naming");
    if (rn.cardType === "radical_naming") {
      expect(rn.payload.userSynonyms).toEqual(["ocean", "brine"]);
      expect(rn.payload.userMeaningMnemonic).toEqual(rt("my meaning story"));
      expect(rn.payload.meaningMnemonic).toEqual(rt("deck radical mnemonic"));
      expect(rn.payload.deckNote).toEqual(rt("keep radical note"));
    }

    const kw = applyUserOverlayToStudyCard(makeKanjiWriting("k_1", "c_w"), overlay);
    expect(kw.cardType).toBe("kanji_writing");
    if (kw.cardType === "kanji_writing") {
      expect(kw.payload.userMeaningMnemonic).toEqual(rt("my meaning story"));
      expect(kw.payload.meaningMnemonic).toEqual(rt("deck writing meaning mnemonic"));
      expect(kw.payload.deckNote).toEqual(rt("keep writing note"));
    }

    const km = applyUserOverlayToStudyCard(makeKanjiMeaning("k_1", "c_1"), overlay);
    expect(km.cardType).toBe("kanji_meaning");
    if (km.cardType === "kanji_meaning") {
      expect(km.payload.userSynonyms).toEqual(["ocean", "brine"]);
      expect(km.payload.userMeaningMnemonic).toEqual(rt("my meaning story"));
      expect(km.payload.meaningMnemonic).toEqual(rt("deck meaning mnemonic"));
      expect(km.payload.deckNote).toEqual(rt("keep note"));
      expect(km.payload.meanings).toEqual([{ text: "sea", isPrimary: true, source: "base" }]);
    }

    const kr = applyUserOverlayToStudyCard(makeKanjiReading("k_1", "c_2"), overlay);
    expect(kr.cardType).toBe("kanji_reading");
    if (kr.cardType === "kanji_reading") {
      expect(kr.payload.userReadingMnemonic).toEqual(rt("my reading story"));
      expect(kr.payload.readingMnemonic).toEqual(rt("deck reading mnemonic"));
    }

    const vm = applyUserOverlayToStudyCard(makeVocabMeaning("v_1", "c_3"), overlay);
    expect(vm.cardType).toBe("vocab_meaning");
    if (vm.cardType === "vocab_meaning") {
      expect(vm.payload.userSynonyms).toEqual(["ocean", "brine"]);
      expect(vm.payload.userMeaningMnemonic).toEqual(rt("my meaning story"));
      expect(vm.payload.meaningMnemonic).toEqual(rt("base volcano meaning"));
    }

    const vr = applyUserOverlayToStudyCard(makeVocabReading("v_1", "c_4"), overlay);
    expect(vr.cardType).toBe("vocab_reading");
    if (vr.cardType === "vocab_reading") {
      expect(vr.payload.userReadingMnemonic).toEqual(rt("my reading story"));
      expect(vr.payload.readingMnemonic).toEqual(rt("base volcano reading"));
    }

    // Mutating the source overlay array must not leak into the patched card payload.
    const mutable = { ...overlay, synonyms: ["mutable"] };
    const isolated = applyUserOverlayToStudyCard(makeKanjiMeaning("k_1", "c_5"), mutable);
    mutable.synonyms.push("leaked");
    expect(isolated.cardType).toBe("kanji_meaning");
    if (isolated.cardType === "kanji_meaning") {
      expect(isolated.payload.userSynonyms).toEqual(["mutable"]);
    }
  });

  it("immutably patches matching currentCard and upcomingCards while keeping unrelated refs", () => {
    const matchingCurrent = makeKanjiMeaning("k_1", "c_1");
    const matchingUpcoming = makeKanjiReading("k_1", "c_2");
    const unrelatedUpcoming = makeVocabMeaning("v_2", "c_3");
    const session = makeSession(matchingCurrent, [matchingUpcoming, unrelatedUpcoming]);

    const updated = applyUserOverlayToStudySession(session, "k_1", overlay);
    expect(updated).not.toBe(session);
    expect(updated.currentCard?.id).toBe("c_1");
    expect(updated.currentCard?.attemptCount).toBe(1);
    expect(
      updated.upcomingCards[0]?.cardType === "kanji_reading" &&
        updated.upcomingCards[0].payload.userReadingMnemonic,
    ).toEqual(rt("my reading story"));
    expect(updated.upcomingCards[1]).toBe(unrelatedUpcoming);

    // No-op when entryId is not present in the session window.
    expect(applyUserOverlayToStudySession(session, "k_missing", overlay)).toBe(session);
  });
});
