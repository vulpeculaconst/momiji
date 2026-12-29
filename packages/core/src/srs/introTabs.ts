import type {
  SRSLessonEntryIntroDTO,
  SRSLessonTargetFacetDTO,
  StudyCardType,
} from "../api/client.js";

export type EntryInfoTabId = "meaning" | "reading" | "strokes" | "vocab";

export interface EntryInfoTabMeta {
  readonly id: EntryInfoTabId;
  readonly optional?: boolean;
}

/**
 * Returns the ordered adaptive tabs for a lesson intro sheet or review back.
 * Kanji exposes optional `vocab` only when attached vocabulary exist, and skips it in `Next` stepping.
 */
export function getIntroTabs(entry: SRSLessonEntryIntroDTO): EntryInfoTabMeta[] {
  switch (entry.entryKind) {
    case "radical":
      return [{ id: "meaning" }];
    case "vocab": {
      const payload = entry.payload;
      if (payload.entryKind !== "vocab") {
        return [{ id: "meaning" }];
      }
      const tabs: EntryInfoTabMeta[] = [{ id: "meaning" }];
      if (!payload.usuallyKana || payload.readings.length > 0) {
        tabs.push({ id: "reading" });
      }
      return tabs;
    }
    case "kanji": {
      const payload = entry.payload;
      if (payload.entryKind !== "kanji") {
        return [{ id: "meaning" }, { id: "reading" }];
      }
      const tabs: EntryInfoTabMeta[] = [{ id: "meaning" }, { id: "reading" }];
      if (payload.strokePaths.length > 0) {
        tabs.push({ id: "strokes" });
      }
      if (payload.attachedVocab.length > 0) {
        tabs.push({ id: "vocab", optional: true });
      }
      return tabs;
    }
  }
}

/** Maps a card type and optional facet key to its matching `EntryInfoTabId`. */
export function resolveReviewBackTab(cardType: StudyCardType, facetKey?: string): EntryInfoTabId {
  if (cardType === "kanji_writing" || facetKey === "writing") {
    return "strokes";
  }
  if (
    cardType === "kanji_reading" ||
    cardType === "vocab_reading" ||
    facetKey?.startsWith("reading:")
  ) {
    return "reading";
  }
  return "meaning";
}

/** Returns the set of tab IDs corresponding to the newly taught `targetFacets` of an intro entry. */
export function getTargetTabIds(
  targetFacets: readonly SRSLessonTargetFacetDTO[],
): Set<EntryInfoTabId> {
  const ids = new Set<EntryInfoTabId>();
  for (const facet of targetFacets) {
    ids.add(resolveReviewBackTab(facet.cardType, facet.facetKey));
  }
  return ids;
}

/**
 * Picks the initial tab for a lesson intro sheet, auto-opening the first newly taught facet
 * on incremental cross-deck lessons (e.g. `writing`-only opens straight on `strokes`).
 */
export function resolveInitialIntroTab(entry: SRSLessonEntryIntroDTO): EntryInfoTabId {
  const tabs = getIntroTabs(entry);
  const targets = getTargetTabIds(entry.targetFacets);
  if (targets.size > 0) {
    const firstMatch = tabs.find((tab) => targets.has(tab.id));
    if (firstMatch) {
      return firstMatch.id;
    }
  }
  return tabs[0]?.id ?? "meaning";
}

/** Returns true when a Kanji writing pass had misses or assistance and FSRS `Easy` must remain disabled/capped. */
export function isWritingEasyCapped(
  cardType: StudyCardType,
  missCount: number,
  assisted = false,
): boolean {
  return cardType === "kanji_writing" && (missCount > 0 || assisted);
}
