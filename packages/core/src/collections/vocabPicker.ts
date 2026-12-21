import type {
  AddCollectionItemEntryInput,
  VocabSuggestionDTO,
  VocabSuggestionMissingKanjiDTO,
} from "../api/client.js";

export const VOCAB_PICKER_SCOPES = ["deck", "learned", "all"] as const;
export type VocabPickerScope = (typeof VOCAB_PICKER_SCOPES)[number];

export const VOCAB_PICKER_PAGE_SIZE = 25;

export interface PartitionedMissingKanji {
  externalLearned: VocabSuggestionMissingKanjiDTO[];
  trulyUnlearned: VocabSuggestionMissingKanjiDTO[];
}

/**
 * Stably sinks already-in-deck and earlier-deck-covered suggestions below addable words
 * while preserving the server's frequency ranking within each group.
 */
export function sortVocabSuggestionsForCuration(
  items: readonly VocabSuggestionDTO[],
): VocabSuggestionDTO[] {
  const addable: VocabSuggestionDTO[] = [];
  const sunk: VocabSuggestionDTO[] = [];

  for (const item of items) {
    if (item.alreadyInDeck || item.coveredByEarlier !== undefined) {
      sunk.push(item);
    } else {
      addable.push(item);
    }
  }

  return [...addable, ...sunk];
}

/** Partitions missing kanji into externally learned vs. truly unlearned sets for warning UI. */
export function partitionMissingKanji(
  missingKanji: readonly VocabSuggestionMissingKanjiDTO[],
): PartitionedMissingKanji {
  const externalLearned: VocabSuggestionMissingKanjiDTO[] = [];
  const trulyUnlearned: VocabSuggestionMissingKanjiDTO[] = [];

  for (const kanji of missingKanji) {
    if (kanji.inLearnedSet) {
      externalLearned.push(kanji);
    } else {
      trulyUnlearned.push(kanji);
    }
  }

  return { externalLearned, trulyUnlearned };
}

export interface AtomicAddVocabEntriesInput {
  vocabEntryId: string;
  parentKanjiId: string;
  /** Optional missing kanji IDs to insert atomically before `parentKanjiId`. */
  missingKanjiIds?: readonly string[];
  /** Override insertion anchor for missing kanji (defaults to `parentKanjiId`). */
  insertMissingBeforeEntryId?: string;
}

/**
 * Builds the `entries` payload for atomic 1-click `"Add word + <kanji>"` via
 * `POST /api/v1/collections/{collectionId}/items`.
 */
export function buildAtomicAddVocabEntries({
  vocabEntryId,
  parentKanjiId,
  missingKanjiIds = [],
  insertMissingBeforeEntryId,
}: AtomicAddVocabEntriesInput): AddCollectionItemEntryInput[] {
  const entries: AddCollectionItemEntryInput[] = [];
  const anchorId = insertMissingBeforeEntryId ?? parentKanjiId;
  const seen = new Set<string>();

  for (const kanjiId of missingKanjiIds) {
    if (!kanjiId || kanjiId === parentKanjiId || seen.has(kanjiId)) {
      continue;
    }
    seen.add(kanjiId);
    entries.push({
      entryId: kanjiId,
      includeComponents: "none",
      insertBeforeEntryId: anchorId,
    });
  }

  entries.push({
    entryId: vocabEntryId,
    includeComponents: "none",
    parentEntryId: parentKanjiId,
  });

  return entries;
}
