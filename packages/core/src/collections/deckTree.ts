import type { CollectionItemDTO } from "../api/client.js";
import { extractKanjiCharacters, reorderIdsByIndex } from "./index.js";

export interface DeckRadicalNode {
  kind: "radical";
  id: string;
  item: CollectionItemDTO;
}

export interface DeckVocabNode {
  kind: "vocab";
  id: string;
  item: CollectionItemDTO;
}

export interface DeckKanjiNode {
  kind: "kanji";
  id: string;
  item: CollectionItemDTO;
  attachedVocab: CollectionItemDTO[];
}

export type DeckEntryNode = DeckRadicalNode | DeckKanjiNode | DeckVocabNode;

export interface DeckKindCounts {
  radicals: number;
  kanji: number;
  vocab: number;
}

export interface FlattenedDeckVocabItem {
  item: CollectionItemDTO;
  parentEntryId: string | null;
  parentKanjiChar: string | null;
}

/**
 * Groups flat `sort_order`-ordered collection items with nullable `parentEntryId`
 * into a unified ordered render tree. Attached vocab items missing their parent kanji
 * in the current list fall back cleanly to standalone top-level nodes so no item is lost.
 */
export function buildUnifiedDeckEntries(items: readonly CollectionItemDTO[]): DeckEntryNode[] {
  const kanjiNodesById = new Map<string, DeckKanjiNode>();
  const attachedIds = new Set<string>();
  const topLevelNodes: DeckEntryNode[] = [];

  for (const item of items) {
    if (item.entry.kind === "kanji") {
      const node: DeckKanjiNode = {
        kind: "kanji",
        id: item.entry.id,
        item,
        attachedVocab: [],
      };
      kanjiNodesById.set(item.entry.id, node);
      topLevelNodes.push(node);
      continue;
    }

    if (item.entry.kind === "vocab" && item.parentEntryId !== null) {
      continue;
    }

    if (item.entry.kind === "radical") {
      topLevelNodes.push({ kind: "radical", id: item.entry.id, item });
    } else {
      topLevelNodes.push({ kind: "vocab", id: item.entry.id, item });
    }
  }

  // First pass attaches children whose parent kanji is present, preserving relative order.
  for (const item of items) {
    if (item.entry.kind !== "vocab" || item.parentEntryId === null) {
      continue;
    }
    const parentNode = kanjiNodesById.get(item.parentEntryId);
    if (!parentNode) {
      continue;
    }
    parentNode.attachedVocab.push(item);
    attachedIds.add(item.entry.id);
  }

  // Orphan fallback: keep any attached vocab whose parent kanji isn't loaded at its own position.
  const hasOrphans = items.some(
    (item) =>
      item.entry.kind === "vocab" && item.parentEntryId !== null && !attachedIds.has(item.entry.id),
  );
  if (!hasOrphans) {
    return topLevelNodes;
  }

  const ordered: DeckEntryNode[] = [];
  for (const item of items) {
    if (attachedIds.has(item.entry.id)) {
      continue;
    }
    if (item.entry.kind === "kanji") {
      const node = kanjiNodesById.get(item.entry.id);
      if (node) {
        ordered.push(node);
      }
      continue;
    }
    if (item.entry.kind === "radical") {
      ordered.push({ kind: "radical", id: item.entry.id, item });
    } else {
      ordered.push({ kind: "vocab", id: item.entry.id, item });
    }
  }
  return ordered;
}

/** Counts radicals, kanji, and total vocabulary (attached + standalone) in a unified deck tree. */
export function computeDeckKindCounts(nodes: readonly DeckEntryNode[]): DeckKindCounts {
  let radicals = 0;
  let kanji = 0;
  let vocab = 0;

  for (const node of nodes) {
    if (node.kind === "radical") {
      radicals += 1;
    } else if (node.kind === "kanji") {
      kanji += 1;
      vocab += node.attachedVocab.length;
    } else {
      vocab += 1;
    }
  }

  return { radicals, kanji, vocab };
}

/** Flattens standalone and attached vocabulary in deck study order for the Learner View Vocab tab. */
export function flattenDeckVocabWithParent(
  nodes: readonly DeckEntryNode[],
): FlattenedDeckVocabItem[] {
  const result: FlattenedDeckVocabItem[] = [];

  for (const node of nodes) {
    if (node.kind === "vocab") {
      result.push({ item: node.item, parentEntryId: null, parentKanjiChar: null });
    } else if (node.kind === "kanji") {
      const parentChar = node.item.entry.character?.trim() || null;
      for (const vocabItem of node.attachedVocab) {
        result.push({
          item: vocabItem,
          parentEntryId: node.item.entry.id,
          parentKanjiChar: parentChar,
        });
      }
    }
  }

  return result;
}

/**
 * Returns deck kanji items that contain the given vocab word, preserving deck order.
 * Prefers server-supplied `entry.vocab.kanjiIds`, falling back to matching characters
 * extracted from `displayForm`.
 */
export function getValidKanjiParentsForVocab(
  vocabItem: CollectionItemDTO,
  kanjiItems: readonly CollectionItemDTO[],
): CollectionItemDTO[] {
  if (vocabItem.entry.kind !== "vocab") {
    return [];
  }

  const kanjiIds = vocabItem.entry.vocab?.kanjiIds;
  if (kanjiIds && kanjiIds.length > 0) {
    const idSet = new Set(kanjiIds);
    return kanjiItems.filter((k) => k.entry.kind === "kanji" && idSet.has(k.entry.id));
  }

  const form = vocabItem.entry.vocab?.displayForm ?? vocabItem.entry.character ?? "";
  const charSet = new Set(extractKanjiCharacters(form));
  if (charSet.size === 0) {
    return [];
  }

  return kanjiItems.filter((k) => {
    if (k.entry.kind !== "kanji") {
      return false;
    }
    const ch = k.entry.character?.trim();
    return Boolean(ch && charSet.has(ch));
  });
}

/** Reports whether `targetKanjiItem` is a valid parent drop target for `vocabItem`. */
export function isValidVocabDropTarget(
  vocabItem: CollectionItemDTO,
  targetKanjiItem: CollectionItemDTO,
): boolean {
  if (vocabItem.entry.kind !== "vocab" || targetKanjiItem.entry.kind !== "kanji") {
    return false;
  }
  if (vocabItem.entry.id === targetKanjiItem.entry.id) {
    return false;
  }
  return getValidKanjiParentsForVocab(vocabItem, [targetKanjiItem]).length > 0;
}

/** Flattens a unified deck entry tree back into a contiguous `entryId[]` permutation. */
export function flattenDeckEntryIds(nodes: readonly DeckEntryNode[]): string[] {
  const ids: string[] = [];
  for (const node of nodes) {
    ids.push(node.id);
    if (node.kind === "kanji") {
      for (const child of node.attachedVocab) {
        ids.push(child.entry.id);
      }
    }
  }
  return ids;
}

/**
 * Reorders top-level deck entries (moving a kanji together with its attached vocab as one
 * contiguous group) and returns the full flat `entryIds` permutation for `PUT /items/order`.
 */
export function computeKanjiGroupReorderIds(
  nodes: readonly DeckEntryNode[],
  fromTopLevelIndex: number,
  toTopLevelIndex: number,
): string[] {
  const topIds = nodes.map((n) => n.id);
  const reorderedTopIds = reorderIdsByIndex(topIds, fromTopLevelIndex, toTopLevelIndex);
  const byId = new Map(nodes.map((n) => [n.id, n]));
  const reorderedNodes: DeckEntryNode[] = [];
  for (const id of reorderedTopIds) {
    const node = byId.get(id);
    if (node) {
      reorderedNodes.push(node);
    }
  }
  return flattenDeckEntryIds(reorderedNodes);
}

/**
 * Computes the flat `entryIds` order when detaching a vocab item to top-level immediately
 * below its former parent kanji's remaining attached children.
 */
export function computeDetachOrderIds(
  items: readonly CollectionItemDTO[],
  vocabEntryId: string,
): string[] {
  const target = items.find((item) => item.entry.id === vocabEntryId);
  if (target?.entry.kind !== "vocab" || target.parentEntryId === null) {
    return items.map((item) => item.entry.id);
  }

  const nodes = buildUnifiedDeckEntries(items);
  const nextNodes: DeckEntryNode[] = [];

  for (const node of nodes) {
    if (node.kind === "kanji" && node.id === target.parentEntryId) {
      const remaining = node.attachedVocab.filter((v) => v.entry.id !== vocabEntryId);
      nextNodes.push({ ...node, attachedVocab: remaining });
      nextNodes.push({
        kind: "vocab",
        id: vocabEntryId,
        item: { ...target, parentEntryId: null },
      });
    } else {
      nextNodes.push(node);
    }
  }

  return flattenDeckEntryIds(nextNodes);
}

/**
 * Computes the flat `entryIds` order when attaching or re-parenting a vocab item to the
 * end of `parentKanjiId`'s attached vocabulary run.
 */
export function computeAttachOrderIds(
  items: readonly CollectionItemDTO[],
  vocabEntryId: string,
  parentKanjiId: string,
): string[] {
  const target = items.find((item) => item.entry.id === vocabEntryId);
  const parentExists = items.some(
    (item) => item.entry.id === parentKanjiId && item.entry.kind === "kanji",
  );
  if (target?.entry.kind !== "vocab" || !parentExists) {
    return items.map((item) => item.entry.id);
  }
  if (target.parentEntryId === parentKanjiId) {
    return items.map((item) => item.entry.id);
  }

  const nodes = buildUnifiedDeckEntries(items);
  const nextNodes: DeckEntryNode[] = [];

  for (const node of nodes) {
    if (node.kind === "vocab" && node.id === vocabEntryId) {
      continue;
    }
    if (node.kind === "kanji") {
      const filtered = node.attachedVocab.filter((v) => v.entry.id !== vocabEntryId);
      if (node.id === parentKanjiId) {
        nextNodes.push({
          ...node,
          attachedVocab: [...filtered, { ...target, parentEntryId: parentKanjiId }],
        });
      } else {
        nextNodes.push({ ...node, attachedVocab: filtered });
      }
      continue;
    }
    nextNodes.push(node);
  }

  return flattenDeckEntryIds(nextNodes);
}
