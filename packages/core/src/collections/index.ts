import type { TFunction } from "i18next";
import type {
  AddCollectionItemsResultDTO,
  CollectionDetailDTO,
  CollectionEntrySummaryDTO,
  CollectionItemDTO,
  CollectionItemListParams,
  CollectionListParams,
  CollectionNavRefDTO,
  EffectiveCollectionSettingsDTO,
  EffectiveReadingDTO,
  ExternalKanjiParams,
  KanjiReading,
  KanjiReadingType,
  LexiconEntryListItem,
  VocabSuggestionsParams,
} from "../api/client.js";
import { hasCapability, type MeProfile } from "../auth/index.js";
import type { LocaleCode } from "../i18n/index.js";
import { isEmptyRichDoc, type RichDoc } from "../richtext/index.js";

export const COLLECTION_VISIBILITIES = ["private", "published"] as const;
export const COLLECTION_SCOPES = [
  "mine",
  "shared",
  "subscribed",
  "published",
  "accessible",
] as const;
export const COLLECTION_HUB_TABS = [
  "accessible",
  "mine",
  "shared",
  "subscribed",
  "published",
] as const;
export const COLLECTION_MEMBER_ROLES = ["viewer", "editor"] as const;
export const INCLUDE_COMPONENTS_MODES = ["none", "direct", "recursive"] as const;
export const QUICK_ADD_SCOPES = ["all", "kanji", "radical", "vocab", "decks"] as const;

export const COLLECTIONS_PAGE_SIZE = 24;
export const COLLECTION_VIEW_ITEMS_PAGE_SIZE = 50;
export const COLLECTION_EDIT_ITEMS_PAGE_SIZE = 200;

export const COLLECTION_LIMITS = {
  maxOwnedRootCollections: 200,
  maxDepth: 5,
  maxChildrenPerCollection: 100,
  maxCollectionItems: 2500,
  maxBatchAddEntries: 100,
  maxPresenceEntryIds: 500,
  maxExpandedEntriesPerRequest: 1500,
  maxCollectionMembers: 100,
  maxTitle: 120,
  maxDescription: 2000,
  maxItemNote: 8000,
  maxQueryLength: 128,
} as const;

export type CollectionScope = (typeof COLLECTION_SCOPES)[number];
export type QuickAddScope = (typeof QUICK_ADD_SCOPES)[number];

export interface EditableDeckNode {
  id: string;
  title: string;
  depth: number;
  itemCount: number;
  totalItemCount: number;
  childCount: number;
  parentId: string | null;
  containsEntry: boolean;
  effectiveSettings: EffectiveCollectionSettingsDTO;
}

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

/** Checks whether the given user has permission to publish collections. */
export function canPublishCollections(
  user: Pick<MeProfile, "capabilities"> | null | undefined,
): boolean {
  return hasCapability(user, "collections.publish");
}

/** Resolves the active deck display/study locale from UI locale + deck language settings. */
export function resolveDeckDisplayLocale(
  uiLocale: string,
  enabledLocales: readonly string[] | undefined,
  primaryLocale: string | undefined,
): string {
  if (enabledLocales?.includes(uiLocale)) {
    return uiLocale;
  }
  if (primaryLocale) {
    return primaryLocale;
  }
  return enabledLocales?.[0] ?? "en";
}

/** Formats a compact uppercase language badge label (e.g. "DE", "EN · DE"). */
export function formatDeckLocalesBadge(enabledLocales: readonly string[] | undefined): string {
  if (!enabledLocales || enabledLocales.length === 0) {
    return "";
  }
  return enabledLocales.map((loc) => loc.toUpperCase()).join(" · ");
}

/** Returns true when a child collection inherits its add-item defaults from its parent. */
export function isDefaultsInherited(collection: Pick<CollectionDetailDTO, "settings">): boolean {
  return (
    collection.settings.defaultIncludeComponents === null &&
    collection.settings.defaultSkipEarlierItems === null
  );
}

/** Builds a bounded default title when cloning a collection. */
export function buildCloneCandidateTitle(initialTitle: string, cloneLabel: string): string {
  return `${initialTitle} (${cloneLabel})`.slice(0, COLLECTION_LIMITS.maxTitle);
}

/** Formats a single-line reading preview for a collection entry summary + custom readings. */
export function formatCollectionEntryReadings(item: CollectionItemDTO): string {
  if (item.entry.kind === "radical") {
    return item.entry.japaneseName?.trim() ?? "";
  }
  if (item.entry.kind === "vocab") {
    const active = item.overlaySummary.activeReadings;
    if (
      active !== undefined &&
      (active.length > 0 ||
        item.overlaySummary.hasOverlay ||
        item.overlaySummary.totalReadingCount > 0)
    ) {
      return active
        .map((r) => r.reading)
        .slice(0, 4)
        .join(" · ");
    }
    return item.entry.vocab?.primaryReading ?? "";
  }
  const active = item.overlaySummary.activeReadings;
  if (
    active !== undefined &&
    (active.length > 0 ||
      item.overlaySummary.hasOverlay ||
      item.overlaySummary.totalReadingCount > 0)
  ) {
    return active
      .map((r) => (r.okurigana ? `${r.reading}.${r.okurigana}` : r.reading))
      .slice(0, 6)
      .join(" · ");
  }
  const canonical = item.entry.readings
    .filter((r) => r.type !== "nanori")
    .map((r) => (r.okurigana ? `${r.reading}.${r.okurigana}` : r.reading));
  const custom = item.overlaySummary.customReadings.map((r) =>
    r.okurigana ? `${r.reading}.${r.okurigana}` : r.reading,
  );
  const combined = [...canonical, ...custom];
  return combined.slice(0, 6).join(" · ");
}

/** Builds a quiet at-a-glance overlay micro-summary for deck entry rows. */
export function formatCollectionOverlayMicroSummary(
  item: CollectionItemDTO,
  t: TFunction<readonly ["collections", "lexicon", "overlays", "common"]>,
): string {
  const parts: string[] = [];
  const { overlaySummary } = item;

  if (
    (item.entry.kind === "kanji" || item.entry.kind === "vocab") &&
    overlaySummary.totalReadingCount > 0
  ) {
    parts.push(
      t("collections:items.overlay_readings_count", {
        active: overlaySummary.activeReadingCount,
        total: overlaySummary.totalReadingCount,
      }),
    );
  }

  for (const cr of overlaySummary.customReadings.slice(0, 2)) {
    parts.push(`+${cr.okurigana ? `${cr.reading}.${cr.okurigana}` : cr.reading}`);
  }

  if (overlaySummary.hasMnemonic) {
    parts.push(t("collections:items.overlay_mnemonic_badge"));
  }

  if (overlaySummary.hasNote && isEmptyRichDoc(item.note as RichDoc | null | undefined)) {
    parts.push(t("collections:items.overlay_note_badge"));
  }

  return parts.join(" · ");
}

/** Resolves the deck-aware display name for a radical, kanji, or component row. */
export function getDeckItemDisplayName(item: CollectionItemDTO): string {
  return item.overlaySummary.effectiveDisplayName?.trim() || item.entry.displayName;
}

/** Resolves the deck-aware gloss summary for a vocabulary row. */
export function getDeckVocabGloss(item: CollectionItemDTO): string {
  const effective = (item.overlaySummary.effectiveMeanings ?? [])
    .map((s) => s.trim())
    .filter(Boolean);
  if (effective.length > 0) {
    return effective.join("; ");
  }
  const glosses = item.entry.vocab?.primaryGlosses?.map((s) => s.trim()).filter(Boolean) ?? [];
  return glosses.length > 0 ? glosses.join("; ") : getDeckItemDisplayName(item);
}

/** Resolves the lexicon detail route path for a collection entry, preserving optional deck context. */
export function getEntryLexiconPath(
  entry: Pick<CollectionEntrySummaryDTO, "id" | "kind">,
  deckId?: string,
): string {
  let base: string;
  switch (entry.kind) {
    case "kanji":
      base = `/lexicon/kanji/${encodeURIComponent(entry.id)}`;
      break;
    case "vocab":
      base = `/lexicon/vocab/${encodeURIComponent(entry.id)}`;
      break;
    default:
      base = `/lexicon/radicals/${encodeURIComponent(entry.id)}`;
      break;
  }
  return deckId ? `${base}?deck=${encodeURIComponent(deckId)}` : base;
}

/** Formats a navigation deck reference label. */
export function formatNavDeckLabel(ref: CollectionNavRefDTO): string {
  return ref.title;
}

/** Formats a single-line Toast message summarizing add-items API outcome. */
export function formatAddItemsToast(
  summary: AddItemsOutcomeSummary,
  targetLabel: string,
  t: TFunction<readonly ["collections", "lexicon", "overlays", "common"]>,
): { message: string; variant: "success" | "info" } {
  const totalSkipped =
    summary.skippedAlreadyPresentCount + summary.skippedCoveredByEarlierItemsCount;

  if (!summary.hasAdded) {
    if (summary.skippedCoveredByEarlierItemsCount > 0) {
      const deckNames = summary.distinctCoveringCollections.map((d) => d.title).join(", ");
      return {
        message: t("collections:outcome.toast_none_added_earlier", { decks: deckNames }),
        variant: "info",
      };
    }
    return {
      message: t("collections:outcome.toast_none_added_present"),
      variant: "info",
    };
  }

  const extras: string[] = [];
  if (summary.componentAddedCount > 0) {
    extras.push(
      t("collections:outcome.toast_components_part", { count: summary.componentAddedCount }),
    );
  }
  if (totalSkipped > 0) {
    extras.push(t("collections:outcome.toast_skipped_part", { count: totalSkipped }));
  }

  const base = t("collections:outcome.toast_added_label", { label: targetLabel });
  return {
    message: extras.length > 0 ? `${base} (${extras.join(", ")})` : base,
    variant: "success",
  };
}

/** Resolves a concise display label for a QuickAdd lexicon search result entry. */
export function getQuickAddEntryDisplayLabel(entry: LexiconEntryListItem): string {
  switch (entry.kind) {
    case "kanji":
      return entry.character ?? entry.kanji.meanings[0]?.text ?? entry.id;
    case "vocab":
      return entry.vocab.displayForm || entry.id;
    case "radical":
      return entry.character ?? entry.radical.name ?? entry.id;
  }
}

/** Prioritizes exact-character kanji/radical/vocab matches when QuickAdd searches a single character. */
export function sortQuickAddEntriesForSingleChar(
  items: readonly LexiconEntryListItem[],
  query: string,
): LexiconEntryListItem[] {
  const score = (item: LexiconEntryListItem): number => {
    switch (item.kind) {
      case "kanji":
        return item.character === query ? 0 : 3;
      case "radical":
        return item.character === query ? 1 : 3;
      case "vocab":
        return item.vocab.displayForm === query ? 2 : 3;
    }
  };
  return [...items].sort((a, b) => score(a) - score(b));
}

/** Converts effective collection reading DTOs into canonical `KanjiReading` display shapes. */
export function effectiveReadingsToKanjiReadings(
  readings: readonly EffectiveReadingDTO[],
): KanjiReading[] {
  return readings
    .filter(
      (r): r is EffectiveReadingDTO & { readingType: KanjiReadingType } =>
        r.readingType === "on" || r.readingType === "kun" || r.readingType === "nanori",
    )
    .map((r) => ({
      type: r.readingType,
      reading: r.reading,
      okurigana: r.okurigana,
      isPrimary: r.isPrimary,
      isJoyo: r.isJoyo,
      sortOrder: r.sortOrder,
    }));
}

/** TanStack Query key factory for decks, items, presence, effective items, and members. */
export const collectionKeys = {
  all: ["collections"] as const,
  lists: () => [...collectionKeys.all, "list"] as const,
  list: (filters: CollectionListParams = {}) => [...collectionKeys.lists(), filters] as const,
  editableTreePrefix: () => [...collectionKeys.lists(), "editableTree"] as const,
  editableTree: (containsEntryId?: string) =>
    [...collectionKeys.lists(), "editableTree", containsEntryId ?? ""] as const,
  details: () => [...collectionKeys.all, "detail"] as const,
  detail: (collectionId: string, locale?: LocaleCode) =>
    locale !== undefined
      ? ([...collectionKeys.details(), collectionId, locale] as const)
      : ([...collectionKeys.details(), collectionId] as const),
  items: (collectionId: string) => [...collectionKeys.all, "items", collectionId] as const,
  itemList: (collectionId: string, params: CollectionItemListParams = {}) =>
    [...collectionKeys.items(collectionId), params] as const,
  allEffectiveItems: () => [...collectionKeys.all, "effectiveItem"] as const,
  effectiveItems: (collectionId: string) =>
    [...collectionKeys.all, "effectiveItem", collectionId] as const,
  effectiveItem: (collectionId: string, entryId: string, locale?: LocaleCode) =>
    locale !== undefined
      ? ([...collectionKeys.effectiveItems(collectionId), entryId, locale] as const)
      : ([...collectionKeys.effectiveItems(collectionId), entryId] as const),
  presencePrefix: (collectionId: string) =>
    [...collectionKeys.all, "presence", collectionId] as const,
  presence: (collectionId: string, entryIds: readonly string[]) =>
    [...collectionKeys.all, "presence", collectionId, [...entryIds].sort()] as const,
  previewComponentsPrefix: (collectionId: string) =>
    [...collectionKeys.all, "previewComponents", collectionId] as const,
  previewComponents: (
    collectionId: string,
    locale: LocaleCode,
    includeComponents: string,
    skipEarlierItems: boolean,
    entryIds: readonly string[],
  ) =>
    [
      ...collectionKeys.all,
      "previewComponents",
      collectionId,
      locale,
      includeComponents,
      skipEarlierItems,
      [...entryIds].sort(),
    ] as const,
  members: (collectionId: string) => [...collectionKeys.all, "members", collectionId] as const,
  quickAddEntries: (locale: LocaleCode, scope: string, query: string) =>
    [...collectionKeys.all, "quickAdd", "entries", locale, scope, query] as const,
  quickAddDecksPrefix: (collectionId: string) =>
    [...collectionKeys.all, "quickAdd", "decks", collectionId] as const,
  quickAddDecks: (collectionId: string, query: string) =>
    [...collectionKeys.all, "quickAdd", "decks", collectionId, query] as const,
  vocabSuggestionsPrefix: (collectionId: string) =>
    [...collectionKeys.all, "vocabSuggestions", collectionId] as const,
  vocabSuggestions: (collectionId: string, kanjiId: string, params: VocabSuggestionsParams = {}) =>
    [...collectionKeys.vocabSuggestionsPrefix(collectionId), kanjiId, params] as const,
  externalKanjiPrefix: (collectionId: string) =>
    [...collectionKeys.all, "externalKanji", collectionId] as const,
  externalKanji: (collectionId: string, params: ExternalKanjiParams = {}) =>
    [...collectionKeys.externalKanjiPrefix(collectionId), params] as const,
} as const;

export * from "./deckTree.js";
export * from "./importExport.js";
export * from "./readings.js";
export * from "./vocabPicker.js";
