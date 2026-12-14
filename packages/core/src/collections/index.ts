import type {
  AddCollectionItemsResultDTO,
  CollectionItemListParams,
  CollectionListParams,
  CollectionNavRefDTO,
} from "../api/client.js";
import type { LocaleCode } from "../i18n/index.js";

export const COLLECTION_VISIBILITIES = ["private", "published"] as const;
export const COLLECTION_SCOPES = [
  "mine",
  "shared",
  "subscribed",
  "published",
  "accessible",
] as const;
export const COLLECTION_MEMBER_ROLES = ["viewer", "editor"] as const;
export const INCLUDE_COMPONENTS_MODES = ["none", "direct", "recursive"] as const;

export const COLLECTION_LIMITS = {
  maxOwnedRootCollections: 200,
  maxDepth: 5,
  maxChildrenPerCollection: 100,
  maxCollectionItems: 2500,
  maxBatchAddEntries: 100,
  maxPresenceEntryIds: 500,
  maxExpandedEntriesPerRequest: 500,
  maxCollectionMembers: 100,
  maxTitle: 120,
  maxDescription: 2000,
  maxItemNote: 8000,
  maxQueryLength: 128,
} as const;

export type CollectionScope = (typeof COLLECTION_SCOPES)[number];

export interface CollectionFilterState {
  scope?: CollectionScope;
  q?: string;
}

export interface CollectionListParamExtras {
  cursor?: string;
  limit?: number;
  containsEntryId?: string;
  excludeSubtreeOf?: string;
  editableOnly?: boolean;
}

export interface AddItemsOutcomeSummary {
  addedCount: number;
  directAddedCount: number;
  componentAddedCount: number;
  skippedAlreadyPresentCount: number;
  skippedCoveredByEarlierItemsCount: number;
  distinctCoveringCollections: CollectionNavRefDTO[];
  totalItems: number;
  hasAdded: boolean;
  hasSkipped: boolean;
}

const COLLECTION_SCOPE_SET: ReadonlySet<string> = new Set(COLLECTION_SCOPES);

function trimNonEmpty(raw: string | undefined): string | undefined {
  if (raw === undefined) {
    return undefined;
  }
  const trimmed = raw.trim();
  return trimmed.length > 0 ? trimmed : undefined;
}

function isCollectionScope(value: string | undefined): value is CollectionScope {
  return value !== undefined && COLLECTION_SCOPE_SET.has(value);
}

/** Parses collection list filters from URL query entries. */
export function parseCollectionFilters(
  entries: Iterable<readonly [string, string]>,
): CollectionFilterState {
  const state: CollectionFilterState = {};

  for (const [key, rawValue] of entries) {
    switch (key) {
      case "scope": {
        const value = trimNonEmpty(rawValue);
        if (isCollectionScope(value)) {
          state.scope = value;
        }
        break;
      }
      case "q": {
        const value = trimNonEmpty(rawValue);
        if (value !== undefined) {
          state.q = value;
        }
        break;
      }
      default:
        break;
    }
  }

  return state;
}

/** Serializes collection filter state into URL query entries. */
export function serializeCollectionFilters(state: CollectionFilterState): Array<[string, string]> {
  const entries: Array<[string, string]> = [];

  if (isCollectionScope(state.scope) && state.scope !== "accessible") {
    entries.push(["scope", state.scope]);
  }
  const q = trimNonEmpty(state.q);
  if (q !== undefined) {
    entries.push(["q", q]);
  }

  return entries;
}

/** Converts CollectionFilterState and optional query flags into API list parameters. */
export function toCollectionListParams(
  state: CollectionFilterState,
  extras: CollectionListParamExtras = {},
): CollectionListParams {
  const params: CollectionListParams = {};

  if (isCollectionScope(state.scope)) {
    params.scope = state.scope;
  }
  const q = trimNonEmpty(state.q);
  if (q !== undefined) {
    params.q = q;
  }

  const containsEntryId = trimNonEmpty(extras.containsEntryId);
  if (containsEntryId !== undefined) {
    params.containsEntryId = containsEntryId;
  }
  const excludeSubtreeOf = trimNonEmpty(extras.excludeSubtreeOf);
  if (excludeSubtreeOf !== undefined) {
    params.excludeSubtreeOf = excludeSubtreeOf;
  }
  if (extras.editableOnly !== undefined) {
    params.editableOnly = extras.editableOnly;
  }
  const cursor = trimNonEmpty(extras.cursor);
  if (cursor !== undefined) {
    params.cursor = cursor;
  }
  if (extras.limit !== undefined && Number.isInteger(extras.limit) && extras.limit > 0) {
    params.limit = extras.limit;
  }

  return params;
}

/** Counts active collection filters excluding the listing scope tab. */
export function countActiveCollectionFilters(state: CollectionFilterState): number {
  return trimNonEmpty(state.q) !== undefined ? 1 : 0;
}

/**
 * Immutably moves an item in an ID list from `fromIndex` to `toIndex`.
 * Returns a shallow copy unchanged if indices are out of bounds or equal.
 */
export function reorderIdsByIndex(
  ids: readonly string[],
  fromIndex: number,
  toIndex: number,
): string[] {
  if (
    !Number.isInteger(fromIndex) ||
    !Number.isInteger(toIndex) ||
    fromIndex < 0 ||
    toIndex < 0 ||
    fromIndex >= ids.length ||
    toIndex >= ids.length ||
    fromIndex === toIndex
  ) {
    return ids.slice();
  }

  const next = ids.slice();
  const [moved] = next.splice(fromIndex, 1);
  if (moved === undefined) {
    return ids.slice();
  }
  next.splice(toIndex, 0, moved);
  return next;
}

/**
 * Immutably moves `id` by `delta` positions (e.g., -1 up, +1 down) clamped to list bounds.
 */
export function moveIdByOffset(ids: readonly string[], id: string, delta: number): string[] {
  if (!Number.isInteger(delta) || delta === 0 || ids.length === 0) {
    return ids.slice();
  }
  const fromIndex = ids.indexOf(id);
  if (fromIndex === -1) {
    return ids.slice();
  }
  const toIndex = Math.max(0, Math.min(ids.length - 1, fromIndex + delta));
  return reorderIdsByIndex(ids, fromIndex, toIndex);
}

/**
 * Extracts unique CJK kanji characters in order of appearance for multi-kanji paste quick-add.
 */
export function extractKanjiCharacters(raw: string): string[] {
  const seen = new Set<string>();
  const chars: string[] = [];
  for (const ch of raw) {
    const code = ch.codePointAt(0);
    if (code === undefined) {
      continue;
    }
    const isKanji =
      (code >= 0x4e00 && code <= 0x9fff) ||
      (code >= 0x3400 && code <= 0x4dbf) ||
      (code >= 0xf900 && code <= 0xfaff) ||
      (code >= 0x20000 && code <= 0x2ebef);
    if (isKanji && !seen.has(ch)) {
      seen.add(ch);
      chars.push(ch);
    }
  }
  return chars;
}

/**
 * Summarizes the result of POST /collections/{collectionId}/items for localized toast
 * feedback, including deduplicated covering earlier decks ordered by tree depth/position.
 */
export function formatAddItemsOutcome(result: AddCollectionItemsResultDTO): AddItemsOutcomeSummary {
  let directAddedCount = 0;
  let componentAddedCount = 0;
  for (const item of result.added) {
    if (item.addedAsComponent) {
      componentAddedCount += 1;
    } else {
      directAddedCount += 1;
    }
  }

  const coveringMap = new Map<string, CollectionNavRefDTO>();
  for (const covered of result.skippedCoveredByEarlierItems) {
    const col = covered.coveredByCollection;
    if (!coveringMap.has(col.id)) {
      coveringMap.set(col.id, col);
    }
  }
  const distinctCoveringCollections = Array.from(coveringMap.values()).sort(
    (a, b) => a.depth - b.depth || (a.position ?? 0) - (b.position ?? 0),
  );

  const addedCount = result.added.length;
  const skippedAlreadyPresentCount = result.skippedAlreadyPresent.length;
  const skippedCoveredByEarlierItemsCount = result.skippedCoveredByEarlierItems.length;

  return {
    addedCount,
    directAddedCount,
    componentAddedCount,
    skippedAlreadyPresentCount,
    skippedCoveredByEarlierItemsCount,
    distinctCoveringCollections,
    totalItems: result.totalItems,
    hasAdded: addedCount > 0,
    hasSkipped: skippedAlreadyPresentCount > 0 || skippedCoveredByEarlierItemsCount > 0,
  };
}

/** TanStack Query key factory for decks, items, presence, effective items, and members. */
export const collectionKeys = {
  all: ["collections"] as const,
  lists: () => [...collectionKeys.all, "list"] as const,
  list: (filters: CollectionListParams = {}) => [...collectionKeys.lists(), filters] as const,
  details: () => [...collectionKeys.all, "detail"] as const,
  detail: (collectionId: string, locale?: LocaleCode) =>
    locale !== undefined
      ? ([...collectionKeys.details(), collectionId, locale] as const)
      : ([...collectionKeys.details(), collectionId] as const),
  items: (collectionId: string) => [...collectionKeys.all, "items", collectionId] as const,
  itemList: (collectionId: string, params: CollectionItemListParams = {}) =>
    [...collectionKeys.items(collectionId), params] as const,
  effectiveItems: (collectionId: string) =>
    [...collectionKeys.all, "effectiveItem", collectionId] as const,
  effectiveItem: (collectionId: string, entryId: string, locale?: LocaleCode) =>
    locale !== undefined
      ? ([...collectionKeys.effectiveItems(collectionId), entryId, locale] as const)
      : ([...collectionKeys.effectiveItems(collectionId), entryId] as const),
  presence: (collectionId: string, entryIds: readonly string[]) =>
    [...collectionKeys.all, "presence", collectionId, [...entryIds].sort()] as const,
  members: (collectionId: string) => [...collectionKeys.all, "members", collectionId] as const,
} as const;
