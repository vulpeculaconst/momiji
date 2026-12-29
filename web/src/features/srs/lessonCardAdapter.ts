import type { SRSLessonCardDTO, StudyCardDTO } from "@momiji/core/api";
import { validateOverlayToken } from "@momiji/core/overlays";
import { normalizeMeaning, type StudyGradedResult } from "@momiji/core/study";

/**
 * Adapts an `SRSLessonCardDTO` to `StudyCardDTO` with zero type casts so Learn-Check
 * reuses the exact existing study card components and `useStudyCardController`.
 */
export function lessonCardToStudyCard(card: SRSLessonCardDTO): StudyCardDTO {
  const base = {
    id: card.id,
    entryId: card.entryId,
    entryKind: card.entryKind,
    facetKey: card.facetKey,
    attemptCount: card.attemptCount,
    wrongCount: card.wrongCount,
    lastOutcome: card.lastOutcome ?? null,
    lastOverridden: card.lastOverridden,
    sourceCollectionId: card.originCollectionId ?? null,
    status: card.status,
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

/** Extracts a valid personal-synonym candidate from a missed meaning card attempt. */
export function getLessonSynonymCandidate(
  card: StudyCardDTO | null,
  singleValue: string,
  evaluation: StudyGradedResult | null,
): string | null {
  if (!card) {
    return null;
  }
  if (
    card.cardType !== "radical_naming" &&
    card.cardType !== "kanji_meaning" &&
    card.cardType !== "vocab_meaning"
  ) {
    return null;
  }
  if (evaluation?.outcome !== "incorrect") {
    return null;
  }

  let candidate = "";
  if (evaluation.diff && evaluation.diff.length > 0) {
    const firstWrong = evaluation.diff.find((item) => item.status === "wrong");
    candidate = firstWrong?.text.trim() ?? "";
  } else {
    candidate = singleValue.trim();
  }

  const normalized = normalizeMeaning(candidate);
  if (!normalized) {
    return null;
  }

  const alreadyInMeanings = card.payload.meanings.some(
    (item) => normalizeMeaning(item.text) === normalized,
  );
  if (alreadyInMeanings) {
    return null;
  }
  const alreadyInUserSynonyms = card.payload.userSynonyms.some(
    (item) => normalizeMeaning(item) === normalized,
  );
  if (alreadyInUserSynonyms) {
    return null;
  }
  return validateOverlayToken(candidate, card.payload.userSynonyms, "synonym").ok
    ? candidate
    : null;
}
