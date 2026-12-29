import type { SRSReviewCardDTO, StudyCardDTO } from "@momiji/core/api";
import type { EntryInfoEntry } from "./EntryInfoTabs";

export type SRSRating = "again" | "hard" | "good" | "easy";

/**
 * Adapts an `SRSReviewCardDTO` to `StudyCardDTO` with zero type casts so SRS Reviews
 * reuse the existing `useStudyCardController`, `StudyAnswerInput`, and `StudyWritingCard`.
 */
export function reviewCardToStudyCard(card: SRSReviewCardDTO): StudyCardDTO {
  const base = {
    id: card.cardId,
    entryId: card.entryId,
    entryKind: card.entryKind,
    facetKey: card.facetKey,
    attemptCount: card.reps,
    wrongCount: card.lapses,
    lastOutcome: null,
    lastOverridden: false,
    sourceCollectionId: card.originCollectionId ?? null,
    status: "pending" as const,
  };

  switch (card.cardType) {
    case "radical_naming":
      return { ...base, cardType: "radical_naming", payload: card.payload };
    case "kanji_meaning":
      return { ...base, cardType: "kanji_meaning", payload: card.payload };
    case "kanji_reading":
      return { ...base, cardType: "kanji_reading", payload: card.payload };
    case "kanji_writing":
      return { ...base, cardType: "kanji_writing", payload: card.payload };
    case "vocab_meaning":
      return { ...base, cardType: "vocab_meaning", payload: card.payload };
    case "vocab_reading":
      return { ...base, cardType: "vocab_reading", payload: card.payload };
  }
}

/**
 * Adapts any `SRSReviewCardDTO` variant into `EntryInfoEntry` for the shared
 * `<EntryInfoTabs mode="review" />` component with zero type casts.
 */
export function reviewCardToEntryInfo(card: SRSReviewCardDTO): EntryInfoEntry {
  const targetFacets = [{ cardType: card.cardType, facetKey: card.facetKey }];

  switch (card.cardType) {
    case "radical_naming": {
      const p = card.payload;
      return {
        entryKind: "radical",
        targetFacets,
        payload: {
          entryKind: "radical",
          character: p.character,
          slug: p.slug,
          japaneseName: p.japaneseName,
          strokeCount: p.strokeCount,
          kangxiNumber: p.kangxiNumber,
          positions: p.positions,
          originKanji: p.originKanji,
          activeLocale: p.activeLocale,
          resolvedMeaningLocale: p.resolvedMeaningLocale,
          meanings: p.meanings,
          userSynonyms: p.userSynonyms,
          meaningMnemonic: p.meaningMnemonic,
          meaningMnemonicLocale: p.meaningMnemonicLocale,
          meaningMnemonicSource: p.meaningMnemonicSource,
          userMeaningMnemonic: p.userMeaningMnemonic,
          deckNote: p.deckNote,
          sourceCollectionId: p.sourceCollectionId,
          sourceCollectionTitle: p.sourceCollectionTitle,
        },
      };
    }

    case "kanji_meaning": {
      const p = card.payload;
      return {
        entryKind: "kanji",
        targetFacets,
        payload: {
          entryKind: "kanji",
          character: p.character,
          strokeCount: p.strokeCount,
          strokePaths: [],
          jlptLevel: p.jlptLevel,
          joyoGrade: p.joyoGrade,
          components: p.components,
          activeLocale: p.activeLocale,
          resolvedMeaningLocale: p.resolvedMeaningLocale,
          meanings: p.meanings,
          userSynonyms: p.userSynonyms,
          readings: [],
          meaningMnemonic: p.meaningMnemonic,
          meaningMnemonicLocale: p.meaningMnemonicLocale,
          meaningMnemonicSource: p.meaningMnemonicSource,
          userMeaningMnemonic: p.userMeaningMnemonic,
          readingMnemonic: null,
          readingMnemonicLocale: p.activeLocale,
          readingMnemonicSource: "base",
          userReadingMnemonic: null,
          deckNote: p.deckNote,
          attachedVocab: [],
          sourceCollectionId: p.sourceCollectionId,
          sourceCollectionTitle: p.sourceCollectionTitle,
        },
      };
    }

    case "kanji_reading": {
      const p = card.payload;
      return {
        entryKind: "kanji",
        targetFacets,
        payload: {
          entryKind: "kanji",
          character: p.character,
          strokeCount: 0,
          strokePaths: [],
          jlptLevel: undefined,
          joyoGrade: undefined,
          components: p.components,
          activeLocale: p.activeLocale,
          resolvedMeaningLocale: p.activeLocale,
          meanings: [],
          userSynonyms: [],
          readings: p.readings,
          meaningMnemonic: null,
          meaningMnemonicLocale: p.activeLocale,
          meaningMnemonicSource: "base",
          userMeaningMnemonic: null,
          readingMnemonic: p.readingMnemonic,
          readingMnemonicLocale: p.readingMnemonicLocale,
          readingMnemonicSource: p.readingMnemonicSource,
          userReadingMnemonic: p.userReadingMnemonic,
          deckNote: p.deckNote,
          attachedVocab: [],
          sourceCollectionId: p.sourceCollectionId,
          sourceCollectionTitle: p.sourceCollectionTitle,
        },
      };
    }

    case "kanji_writing": {
      const p = card.payload;
      return {
        entryKind: "kanji",
        targetFacets,
        payload: {
          entryKind: "kanji",
          character: p.character,
          strokeCount: p.strokeCount,
          strokePaths: p.strokePaths,
          jlptLevel: p.jlptLevel,
          joyoGrade: p.joyoGrade,
          components: p.components,
          activeLocale: p.activeLocale,
          resolvedMeaningLocale: p.resolvedMeaningLocale,
          meanings: p.meanings.map((text, idx) => ({
            text,
            isPrimary: idx === 0,
            source: "base" as const,
          })),
          userSynonyms: [],
          readings: p.readings.map((r) => ({
            reading: r.reading,
            okurigana: r.okurigana,
            isPrimary: false,
            isJoyo: true,
            source: "base" as const,
          })),
          meaningMnemonic: p.meaningMnemonic,
          meaningMnemonicLocale: p.meaningMnemonicLocale,
          meaningMnemonicSource: p.meaningMnemonicSource,
          userMeaningMnemonic: p.userMeaningMnemonic,
          readingMnemonic: null,
          readingMnemonicLocale: p.activeLocale,
          readingMnemonicSource: "base",
          userReadingMnemonic: null,
          deckNote: p.deckNote,
          attachedVocab: [],
          sourceCollectionId: p.sourceCollectionId,
          sourceCollectionTitle: p.sourceCollectionTitle,
        },
      };
    }

    case "vocab_meaning": {
      const p = card.payload;
      return {
        entryKind: "vocab",
        targetFacets,
        payload: {
          entryKind: "vocab",
          displayForm: p.displayForm,
          primaryReading: p.primaryReading,
          furiganaSegments: p.furiganaSegments,
          usuallyKana: p.usuallyKana,
          activeLocale: p.activeLocale,
          resolvedMeaningLocale: p.resolvedMeaningLocale,
          meanings: p.meanings,
          userSynonyms: p.userSynonyms,
          senses: p.senses,
          readings: [],
          kanji: p.kanji,
          kanjiReadingHints: [],
          meaningMnemonic: p.meaningMnemonic,
          meaningMnemonicLocale: p.meaningMnemonicLocale,
          meaningMnemonicSource: p.meaningMnemonicSource,
          userMeaningMnemonic: p.userMeaningMnemonic,
          readingMnemonic: null,
          readingMnemonicLocale: p.activeLocale,
          readingMnemonicSource: "base",
          userReadingMnemonic: null,
          deckNote: p.deckNote,
          parentKanjiId: p.parentKanjiId,
          sourceCollectionId: p.sourceCollectionId,
          sourceCollectionTitle: p.sourceCollectionTitle,
        },
      };
    }

    case "vocab_reading": {
      const p = card.payload;
      return {
        entryKind: "vocab",
        targetFacets,
        payload: {
          entryKind: "vocab",
          displayForm: p.displayForm,
          primaryReading: p.primaryReading,
          furiganaSegments: p.furiganaSegments,
          usuallyKana: false,
          activeLocale: p.activeLocale,
          resolvedMeaningLocale: p.activeLocale,
          meanings: p.meanings.map((text, idx) => ({
            text,
            isPrimary: idx === 0,
            source: "base" as const,
          })),
          userSynonyms: [],
          senses: p.senses,
          readings: p.readings,
          kanji: p.kanji,
          kanjiReadingHints: [],
          meaningMnemonic: null,
          meaningMnemonicLocale: p.activeLocale,
          meaningMnemonicSource: "base",
          userMeaningMnemonic: null,
          readingMnemonic: p.readingMnemonic,
          readingMnemonicLocale: p.readingMnemonicLocale,
          readingMnemonicSource: p.readingMnemonicSource,
          userReadingMnemonic: p.userReadingMnemonic,
          deckNote: p.deckNote,
          parentKanjiId: p.parentKanjiId,
          sourceCollectionId: p.sourceCollectionId,
          sourceCollectionTitle: p.sourceCollectionTitle,
        },
      };
    }
  }
}
