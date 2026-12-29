import { describe, expect, it } from "vitest";
import type { SRSLessonSessionDetailDTO, SRSReviewQueueResponseDTO } from "../api/client.js";
import {
  applyUserOverlayToSRSLessonSession,
  applyUserOverlayToSRSReviewQueue,
} from "./userOverlayPatch.js";

describe("SRS userOverlayPatch", () => {
  const doc = { version: 1 as const, type: "doc" as const, content: [] };

  it("patches matching introEntries, currentCard, and upcomingCards without touching others", () => {
    const session: SRSLessonSessionDetailDTO = {
      id: "ls_1",
      phase: "intro",
      status: "active",
      introIndex: 0,
      entryCount: 1,
      facetBudget: 10,
      locale: "en",
      sourceCollectionId: null,
      completedAt: null,
      settings: {
        modality: "typed",
        meaningStrictness: "any_one",
        readingStrictness: "count_shown",
        okuriganaMode: "guided",
      },
      progress: {
        totalCards: 2,
        clearedCards: 0,
        remainingCards: 2,
        firstTryCorrectCards: 0,
        totalAttempts: 0,
      },
      introEntries: [
        {
          position: 0,
          entryId: "kan_mei",
          entryKind: "kanji",
          originLocale: "en",
          targetFacets: [{ cardType: "kanji_meaning", facetKey: "meaning" }],
          payload: {
            entryKind: "kanji",
            character: "明",
            strokeCount: 8,
            strokePaths: [],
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
            attachedVocab: [],
          },
        },
      ],
      currentCard: {
        id: "lc_1",
        facetKey: "meaning",
        entryId: "kan_mei",
        entryKind: "kanji",
        cardType: "kanji_meaning",
        status: "pending",
        attemptCount: 0,
        wrongCount: 0,
        lastOverridden: false,
        payload: {
          character: "明",
          strokeCount: 8,
          activeLocale: "en",
          resolvedMeaningLocale: "en",
          meanings: [{ text: "Bright", isPrimary: true, source: "base" }],
          userSynonyms: [],
          components: [],
          meaningMnemonic: null,
          meaningMnemonicLocale: "en",
          meaningMnemonicSource: "base",
          userMeaningMnemonic: null,
          deckNote: null,
        },
      },
      upcomingCards: [],
      createdAt: "2026-12-29T10:00:00Z",
      updatedAt: "2026-12-29T10:00:00Z",
      lastActivityAt: "2026-12-29T10:00:00Z",
      expiresAt: "2026-12-30T10:00:00Z",
    };

    const next = applyUserOverlayToSRSLessonSession(session, "kan_mei", {
      synonyms: ["radiant"],
      meaningMnemonic: doc,
      readingMnemonic: doc,
    });
    expect(next.introEntries[0]?.payload.userSynonyms).toEqual(["radiant"]);
    expect(
      next.currentCard?.cardType === "kanji_meaning" && next.currentCard.payload.userSynonyms,
    ).toEqual(["radiant"]);
    expect(
      next.currentCard?.cardType === "kanji_meaning" &&
        next.currentCard.payload.userMeaningMnemonic,
    ).toBe(doc);
    expect(
      applyUserOverlayToSRSLessonSession(session, "other", {
        synonyms: [],
        meaningMnemonic: null,
        readingMnemonic: null,
      }),
    ).toBe(session);
  });

  it("patches matching cards in a review queue immutably", () => {
    const queue: SRSReviewQueueResponseDTO = {
      items: [
        {
          cardId: "c_1",
          cardType: "radical_naming",
          entryId: "rad_1",
          entryKind: "radical",
          facetKey: "name",
          originLocale: "en",
          fsrsState: "review",
          stability: 4,
          difficulty: 5,
          reps: 2,
          lapses: 0,
          step: 0,
          version: 1,
          dueAt: "2026-12-29T10:00:00Z",
          lastReviewAt: null,
          buriedUntil: null,
          intervalPreviews: {
            again: {
              rating: "again",
              nextState: "relearning",
              intervalSeconds: 900,
              dueAt: "2026-12-29T10:15:00Z",
            },
            hard: {
              rating: "hard",
              nextState: "review",
              intervalSeconds: 86400,
              dueAt: "2026-12-30T10:00:00Z",
            },
            good: {
              rating: "good",
              nextState: "review",
              intervalSeconds: 345600,
              dueAt: "2027-01-02T10:00:00Z",
            },
            easy: {
              rating: "easy",
              nextState: "review",
              intervalSeconds: 604800,
              dueAt: "2027-01-05T10:00:00Z",
            },
          },
          payload: {
            character: "音",
            slug: "sound",
            strokeCount: 9,
            positions: ["hen"],
            activeLocale: "en",
            resolvedMeaningLocale: "en",
            meanings: [{ text: "Sound", isPrimary: true, source: "base" }],
            userSynonyms: [],
            meaningMnemonic: null,
            meaningMnemonicLocale: "en",
            meaningMnemonicSource: "base",
            userMeaningMnemonic: null,
            deckNote: null,
          },
        },
      ],
      total: 1,
      buriedCount: 0,
      nextDueAt: null,
      asOf: "2026-12-29T10:00:00Z",
    };

    const next = applyUserOverlayToSRSReviewQueue(queue, "rad_1", {
      synonyms: ["tone"],
      meaningMnemonic: doc,
      readingMnemonic: null,
    });
    expect(
      next.items[0]?.cardType === "radical_naming" && next.items[0].payload.userSynonyms,
    ).toEqual(["tone"]);
    expect(
      applyUserOverlayToSRSReviewQueue(queue, "missing", {
        synonyms: [],
        meaningMnemonic: null,
        readingMnemonic: null,
      }),
    ).toBe(queue);
  });
});
