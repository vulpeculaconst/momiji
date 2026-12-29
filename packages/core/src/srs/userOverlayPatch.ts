import type {
  SRSLessonCardDTO,
  SRSLessonEntryIntroDTO,
  SRSLessonSessionDetailDTO,
  SRSReviewCardDTO,
  SRSReviewQueueResponseDTO,
} from "../api/client.js";
import type { StudyCardUserOverlaySnapshot } from "../study/userOverlayPatch.js";

/** Immutably applies live personal synonyms and mnemonics to an SRS lesson intro entry. */
export function applyUserOverlayToSRSIntroEntry(
  entry: SRSLessonEntryIntroDTO,
  overlay: StudyCardUserOverlaySnapshot,
): SRSLessonEntryIntroDTO {
  switch (entry.payload.entryKind) {
    case "radical":
      return {
        ...entry,
        payload: {
          ...entry.payload,
          userSynonyms: [...overlay.synonyms],
          userMeaningMnemonic: overlay.meaningMnemonic,
        },
      };
    case "kanji":
      return {
        ...entry,
        payload: {
          ...entry.payload,
          userSynonyms: [...overlay.synonyms],
          userMeaningMnemonic: overlay.meaningMnemonic,
          userReadingMnemonic: overlay.readingMnemonic,
        },
      };
    case "vocab":
      return {
        ...entry,
        payload: {
          ...entry.payload,
          userSynonyms: [...overlay.synonyms],
          userMeaningMnemonic: overlay.meaningMnemonic,
          userReadingMnemonic: overlay.readingMnemonic,
        },
      };
  }
}

function patchCardWithOverlay<T extends SRSLessonCardDTO | SRSReviewCardDTO>(
  card: T,
  overlay: StudyCardUserOverlaySnapshot,
): T {
  switch (card.cardType) {
    case "radical_naming":
    case "kanji_meaning":
    case "vocab_meaning":
      return {
        ...card,
        payload: {
          ...card.payload,
          userSynonyms: [...overlay.synonyms],
          userMeaningMnemonic: overlay.meaningMnemonic,
        },
      };
    case "kanji_reading":
    case "vocab_reading":
      return {
        ...card,
        payload: {
          ...card.payload,
          userReadingMnemonic: overlay.readingMnemonic,
        },
      };
    case "kanji_writing":
      return {
        ...card,
        payload: {
          ...card.payload,
          userMeaningMnemonic: overlay.meaningMnemonic,
        },
      };
  }
}

/** Immutably applies live personal synonyms and mnemonics to an SRS lesson quiz card. */
export function applyUserOverlayToSRSLessonCard(
  card: SRSLessonCardDTO,
  overlay: StudyCardUserOverlaySnapshot,
): SRSLessonCardDTO {
  return patchCardWithOverlay(card, overlay);
}

/** Immutably applies live personal synonyms and mnemonics across a cached SRS lesson session. */
export function applyUserOverlayToSRSLessonSession(
  session: SRSLessonSessionDetailDTO,
  entryId: string,
  overlay: StudyCardUserOverlaySnapshot,
): SRSLessonSessionDetailDTO {
  let introsChanged = false;
  const introEntries = session.introEntries.map((entry) => {
    if (entry.entryId !== entryId) {
      return entry;
    }
    introsChanged = true;
    return applyUserOverlayToSRSIntroEntry(entry, overlay);
  });

  const currentCard =
    session.currentCard && session.currentCard.entryId === entryId
      ? applyUserOverlayToSRSLessonCard(session.currentCard, overlay)
      : session.currentCard;

  let upcomingChanged = false;
  const upcomingCards = session.upcomingCards.map((card) => {
    if (card.entryId !== entryId) {
      return card;
    }
    upcomingChanged = true;
    return applyUserOverlayToSRSLessonCard(card, overlay);
  });

  if (!introsChanged && currentCard === session.currentCard && !upcomingChanged) {
    return session;
  }

  return {
    ...session,
    introEntries: introsChanged ? introEntries : session.introEntries,
    currentCard,
    upcomingCards: upcomingChanged ? upcomingCards : session.upcomingCards,
  };
}

/** Immutably applies live personal synonyms and mnemonics to an SRS review card. */
export function applyUserOverlayToSRSReviewCard(
  card: SRSReviewCardDTO,
  overlay: StudyCardUserOverlaySnapshot,
): SRSReviewCardDTO {
  return patchCardWithOverlay(card, overlay);
}

/** Immutably applies live personal synonyms and mnemonics across a cached SRS review queue. */
export function applyUserOverlayToSRSReviewQueue(
  queue: SRSReviewQueueResponseDTO,
  entryId: string,
  overlay: StudyCardUserOverlaySnapshot,
): SRSReviewQueueResponseDTO {
  let changed = false;
  const items = queue.items.map((card) => {
    if (card.entryId !== entryId) {
      return card;
    }
    changed = true;
    return applyUserOverlayToSRSReviewCard(card, overlay);
  });
  return changed ? { ...queue, items } : queue;
}
