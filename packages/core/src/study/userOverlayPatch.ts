import type { OverlayDTO, StudyCardDTO, StudySessionDetailDTO } from "../api/client.js";

export type StudyCardUserOverlaySnapshot = Pick<
  OverlayDTO,
  "synonyms" | "meaningMnemonic" | "readingMnemonic"
>;

/**
 * Returns an updated copy of `card` with live personal synonyms and personal mnemonics applied.
 * Never mutates canonical meanings, deck synonyms, deck mnemonics, or `deckNote`.
 */
export function applyUserOverlayToStudyCard(
  card: StudyCardDTO,
  overlay: StudyCardUserOverlaySnapshot,
): StudyCardDTO {
  switch (card.cardType) {
    case "radical_naming":
      return {
        ...card,
        payload: {
          ...card.payload,
          userSynonyms: [...overlay.synonyms],
          userMeaningMnemonic: overlay.meaningMnemonic,
        },
      };
    case "kanji_meaning":
      return {
        ...card,
        payload: {
          ...card.payload,
          userSynonyms: [...overlay.synonyms],
          userMeaningMnemonic: overlay.meaningMnemonic,
        },
      };
    case "kanji_reading":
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
    case "vocab_meaning":
      return {
        ...card,
        payload: {
          ...card.payload,
          userSynonyms: [...overlay.synonyms],
          userMeaningMnemonic: overlay.meaningMnemonic,
        },
      };
    case "vocab_reading":
      return {
        ...card,
        payload: {
          ...card.payload,
          userReadingMnemonic: overlay.readingMnemonic,
        },
      };
  }
}

/**
 * Immutably patches `currentCard` and any `upcomingCards` matching `entryId` inside a cached
 * `StudySessionDetailDTO` without altering card IDs, queue order, attempt counts, or unrelated cards.
 */
export function applyUserOverlayToStudySession(
  session: StudySessionDetailDTO,
  entryId: string,
  overlay: StudyCardUserOverlaySnapshot,
): StudySessionDetailDTO {
  const currentCard =
    session.currentCard && session.currentCard.entryId === entryId
      ? applyUserOverlayToStudyCard(session.currentCard, overlay)
      : session.currentCard;

  let upcomingChanged = false;
  const upcomingCards = session.upcomingCards.map((card) => {
    if (card.entryId !== entryId) {
      return card;
    }
    upcomingChanged = true;
    return applyUserOverlayToStudyCard(card, overlay);
  });

  if (currentCard === session.currentCard && !upcomingChanged) {
    return session;
  }

  return {
    ...session,
    currentCard,
    upcomingCards: upcomingChanged ? upcomingCards : session.upcomingCards,
  };
}
