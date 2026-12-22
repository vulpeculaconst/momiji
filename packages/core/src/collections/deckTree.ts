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
  attachedComponents: CollectionItemDTO[];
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

export interface FlattenedDeckRadicalItem {
  item: CollectionItemDTO;
  parentEntryId: string | null;
  parentKanjiChar: string | null;
}

/**
 * Groups flat `sort_order`-ordered collection items with nullable `parentEntryId`
 * into a unified ordered render tree. Attached components (radicals/kanji) and
 * attached vocabulary nest under their parent kanji; any attached item whose
 * parent kanji is missing in the current list falls back cleanly to top-level
 * at its own position so no item is ever lost.
 */
export function buildUnifiedDeckEntries(items: readonly CollectionItemDTO[]): DeckEntryNode[] {
  const kanjiNodesById = new Map<string, DeckKanjiNode>();
  const attachedIds = new Set<string>();
  const topLevelNodes: DeckEntryNode[] = [];

  for (const item of items) {
    if (item.parentEntryId !== null) {
      continue;
    }

    if (item.entry.kind === "kanji") {
      const node: DeckKanjiNode = {
        kind: "kanji",
        id: item.entry.id,
        item,
        attachedComponents: [],
        attachedVocab: [],
      };
      kanjiNodesById.set(item.entry.id, node);
      topLevelNodes.push(node);
    } else if (item.entry.kind === "radical") {
      topLevelNodes.push({ kind: "radical", id: item.entry.id, item });
    } else {
      topLevelNodes.push({ kind: "vocab", id: item.entry.id, item });
    }
  }

  // Attach children whose top-level parent kanji is present, preserving relative order.
  for (const item of items) {
    if (item.parentEntryId === null) {
      continue;
    }
    const parentNode = kanjiNodesById.get(item.parentEntryId);
    if (!parentNode) {
      continue;
    }
    if (item.parentRole === "component" || item.entry.kind !== "vocab") {
      parentNode.attachedComponents.push(item);
    } else {
      parentNode.attachedVocab.push(item);
    }
    attachedIds.add(item.entry.id);
  }

  // Orphan fallback: keep any attached item whose parent kanji isn't loaded at its own position.
  const hasOrphans = items.some(
    (item) => item.parentEntryId !== null && !attachedIds.has(item.entry.id),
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
      const existing = kanjiNodesById.get(item.entry.id);
      ordered.push(
        existing ?? {
          kind: "kanji",
          id: item.entry.id,
          item,
          attachedComponents: [],
          attachedVocab: [],
        },
      );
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
      for (const component of node.attachedComponents) {
        if (component.entry.kind === "radical") {
          radicals += 1;
        } else if (component.entry.kind === "kanji") {
          kanji += 1;
        } else {
          vocab += 1;
        }
      }
      vocab += node.attachedVocab.length;
    } else {
      vocab += 1;
    }
  }

  return { radicals, kanji, vocab };
}

/** Flattens standalone and attached radicals in deck order for the Learner View Radicals tab. */
export function flattenDeckRadicalsWithParent(
  nodes: readonly DeckEntryNode[],
): FlattenedDeckRadicalItem[] {
  const result: FlattenedDeckRadicalItem[] = [];

  for (const node of nodes) {
    if (node.kind === "radical") {
      result.push({ item: node.item, parentEntryId: null, parentKanjiChar: null });
    } else if (node.kind === "kanji") {
      const parentChar = node.item.entry.character?.trim() || null;
      for (const component of node.attachedComponents) {
        if (component.entry.kind === "radical") {
          result.push({
            item: component,
            parentEntryId: node.item.entry.id,
            parentKanjiChar: parentChar,
          });
        }
      }
    }
  }

  return result;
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
 * Returns top-level deck kanji items that contain the given vocab word, preserving deck order.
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
    return kanjiItems.filter(
      (k) => k.entry.kind === "kanji" && k.parentEntryId === null && idSet.has(k.entry.id),
    );
  }

  const form = vocabItem.entry.vocab?.displayForm ?? vocabItem.entry.character ?? "";
  const charSet = new Set(extractKanjiCharacters(form));
  if (charSet.size === 0) {
    return [];
  }

  return kanjiItems.filter((k) => {
    if (k.entry.kind !== "kanji" || k.parentEntryId !== null) {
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
  if (
    vocabItem.entry.kind !== "vocab" ||
    targetKanjiItem.entry.kind !== "kanji" ||
    targetKanjiItem.parentEntryId !== null
  ) {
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
      for (const component of node.attachedComponents) {
        ids.push(component.entry.id);
      }
      for (const child of node.attachedVocab) {
        ids.push(child.entry.id);
      }
    }
  }
  return ids;
}

/**
 * Reorders top-level deck entries (moving a kanji together with its attached components
 * and attached vocab as one contiguous group) and returns the full flat `entryIds`
 * permutation for `PUT /items/order`.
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
 * Computes the flat `entryIds` order when detaching an attached item to top-level:
 * - Detached components (`parentRole === "component"` or `entry.kind !== "vocab"`)
 *   land immediately **before** their former parent kanji (matching prerequisite/study order).
 * - Detached vocabulary lands immediately **after** its former parent kanji's remaining children.
 */
export function computeDetachOrderIds(
  items: readonly CollectionItemDTO[],
  entryId: string,
): string[] {
  const target = items.find((item) => item.entry.id === entryId);
  if (!target || target.parentEntryId === null) {
    return items.map((item) => item.entry.id);
  }

  const isComponent = target.parentRole === "component" || target.entry.kind !== "vocab";
  const nodes = buildUnifiedDeckEntries(items);
  let detached = false;
  const nextNodes: DeckEntryNode[] = [];

  for (const node of nodes) {
    if (node.kind === "kanji" && node.id === target.parentEntryId) {
      const remainingComponents = node.attachedComponents.filter((c) => c.entry.id !== entryId);
      const remainingVocab = node.attachedVocab.filter((v) => v.entry.id !== entryId);
      const wasAttached =
        remainingComponents.length !== node.attachedComponents.length ||
        remainingVocab.length !== node.attachedVocab.length;
      if (wasAttached) {
        detached = true;
        const updatedParent: DeckKanjiNode = {
          ...node,
          attachedComponents: remainingComponents,
          attachedVocab: remainingVocab,
        };
        const detachedItem: CollectionItemDTO = {
          ...target,
          parentEntryId: null,
          parentRole: null,
        };
        const detachedNode: DeckEntryNode =
          target.entry.kind === "radical"
            ? { kind: "radical", id: entryId, item: detachedItem }
            : target.entry.kind === "kanji"
              ? {
                  kind: "kanji",
                  id: entryId,
                  item: detachedItem,
                  attachedComponents: [],
                  attachedVocab: [],
                }
              : { kind: "vocab", id: entryId, item: detachedItem };

        if (isComponent) {
          nextNodes.push(detachedNode, updatedParent);
        } else {
          nextNodes.push(updatedParent, detachedNode);
        }
        continue;
      }
    }
    nextNodes.push(node);
  }

  if (!detached) {
    return items.map((item) => item.entry.id);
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
    (item) =>
      item.entry.id === parentKanjiId && item.entry.kind === "kanji" && item.parentEntryId === null,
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
          attachedVocab: [
            ...filtered,
            { ...target, parentEntryId: parentKanjiId, parentRole: "vocab" },
          ],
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
