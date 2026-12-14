import type {
  CustomReadingDTO,
  MeaningRuleDTO,
  OverlayEntryKind,
  OverlayListParams,
  OverlayReadingRefDTO,
  OverlayReadingType,
  OverlaySelectionMode,
  ReadingRuleDTO,
} from "../api/client.js";
import type { LocaleCode } from "../i18n/index.js";

export const OVERLAY_LIMITS = {
  meaningMnemonic: 4000,
  readingMnemonic: 4000,
  note: 8000,
  maxSynonyms: 20,
  maxSynonymLength: 80,
  maxTags: 20,
  maxTagLength: 48,
  maxReadingRules: 50,
  maxCustomReadings: 20,
  maxMeaningRules: 50,
  maxReadingLength: 64,
  maxOkuriganaLength: 64,
  maxQueryLength: 128,
  maxLookupEntryIds: 100,
} as const;

export const OVERLAY_SORT_OPTIONS = ["updated_desc", "updated_asc"] as const;
export type OverlaySortOption = (typeof OVERLAY_SORT_OPTIONS)[number];

export interface OverlayDraft {
  bookmarked?: boolean;
  meaningMnemonic?: string;
  readingMnemonic?: string;
  note?: string;
  synonyms?: readonly string[];
  tags?: readonly string[];
  readingSelectionMode?: OverlaySelectionMode;
  readingRules?: readonly (OverlayReadingRefDTO | ReadingRuleDTO)[];
  customReadings?: readonly CustomReadingDTO[];
  meaningSelectionMode?: OverlaySelectionMode;
  meaningRules?: readonly MeaningRuleDTO[];
}

export interface PartitionedKanjiReadings<T> {
  visible: T[];
  hidden: T[];
}

export interface NormalizedOverlayToken {
  display: string;
  norm: string;
}

export type OverlayTokenKind = "synonym" | "tag";

export type OverlayTokenValidationResult =
  | { ok: true; display: string; norm: string }
  | { ok: false; reason: "empty" | "invalid" | "too_long" | "duplicate" | "too_many" };

export interface OverlayFilterState {
  kind?: OverlayEntryKind;
  bookmarked?: boolean;
  tag?: string;
  q?: string;
  sort?: OverlaySortOption;
}

const OVERLAY_SORT_SET: ReadonlySet<string> = new Set(OVERLAY_SORT_OPTIONS);

/** Counts Unicode code points (matching Go's utf8.RuneCountInString). */
export function countOverlayCodePoints(value: string): number {
  return Array.from(value).length;
}

/**
 * Checks for ASCII/C1 control characters and Unicode bidirectional overrides,
 * matching backend single-line or multiline overlay text rules.
 */
export function hasUnsafeOverlayText(value: string, allowMultiline = false): boolean {
  for (const ch of value) {
    const code = ch.codePointAt(0);
    if (code === undefined) {
      continue;
    }
    if (
      (code >= 0x202a && code <= 0x202e) ||
      (code >= 0x2066 && code <= 0x2069) ||
      code === 0x200e ||
      code === 0x200f ||
      code === 0x061c
    ) {
      return true;
    }
    const isControl = code <= 0x1f || (code >= 0x7f && code <= 0x9f);
    if (isControl) {
      if (allowMultiline && (code === 0x0a || code === 0x09)) {
        continue;
      }
      return true;
    }
  }
  return false;
}

/** Reports whether an overlay draft has no non-empty personal data and is not bookmarked. */
export function isOverlayEmpty(draft: OverlayDraft): boolean {
  if (draft.bookmarked) {
    return false;
  }
  if ((draft.meaningMnemonic ?? "").trim().length > 0) {
    return false;
  }
  if ((draft.readingMnemonic ?? "").trim().length > 0) {
    return false;
  }
  if ((draft.note ?? "").trim().length > 0) {
    return false;
  }
  if ((draft.synonyms?.length ?? 0) > 0) {
    return false;
  }
  if ((draft.tags?.length ?? 0) > 0) {
    return false;
  }
  if (draft.readingSelectionMode === "selected_only") {
    return false;
  }
  if ((draft.readingRules?.length ?? 0) > 0) {
    return false;
  }
  if ((draft.customReadings?.length ?? 0) > 0) {
    return false;
  }
  if (draft.meaningSelectionMode === "selected_only") {
    return false;
  }
  if ((draft.meaningRules?.length ?? 0) > 0) {
    return false;
  }
  return true;
}

/** Computes a NUL-delimited natural identity key for a kanji reading or reading rule. */
export function readingNaturalKey(ref: {
  type?: OverlayReadingType;
  readingType?: OverlayReadingType;
  reading: string;
  okurigana: string;
}): string {
  const kind = ref.type ?? ref.readingType ?? "kun";
  const reading = ref.reading.normalize("NFC").trim();
  const okurigana = ref.okurigana.normalize("NFC").trim();
  return `${kind}\0${reading}\0${okurigana}`;
}

/**
 * Splits canonical kanji readings into visible and hidden lists using natural keys,
 * safely ignoring any stale hidden readings no longer present in canonicalReadings.
 */
export function partitionKanjiReadings<
  T extends Pick<OverlayReadingRefDTO, "type" | "reading" | "okurigana">,
>(
  canonicalReadings: readonly T[],
  hiddenReadings: readonly OverlayReadingRefDTO[],
): PartitionedKanjiReadings<T> {
  if (hiddenReadings.length === 0) {
    return { visible: canonicalReadings.slice(), hidden: [] };
  }

  const hiddenKeys = new Set(hiddenReadings.map((ref) => readingNaturalKey(ref)));
  const visible: T[] = [];
  const hidden: T[] = [];

  for (const reading of canonicalReadings) {
    if (hiddenKeys.has(readingNaturalKey(reading))) {
      hidden.push(reading);
    } else {
      visible.push(reading);
    }
  }

  return { visible, hidden };
}

/** Immutably toggles a reading in or out of a hidden-readings list. */
export function toggleHiddenReading(
  current: readonly OverlayReadingRefDTO[],
  target: Pick<OverlayReadingRefDTO, "type" | "reading" | "okurigana">,
): OverlayReadingRefDTO[] {
  const targetKey = readingNaturalKey(target);
  const exists = current.some((item) => readingNaturalKey(item) === targetKey);
  if (exists) {
    return current.filter((item) => readingNaturalKey(item) !== targetKey);
  }
  return [
    ...current,
    {
      type: target.type,
      reading: target.reading.normalize("NFC").trim(),
      okurigana: target.okurigana.normalize("NFC").trim(),
    },
  ];
}

/**
 * Filters a hidden-readings list against current canonical readings and deduplicates
 * by natural key so client writes never fail after a lexicon sync removes a reading.
 */
export function filterValidHiddenReadings(
  current: readonly OverlayReadingRefDTO[],
  canonicalReadings: readonly Pick<OverlayReadingRefDTO, "type" | "reading" | "okurigana">[],
): OverlayReadingRefDTO[] {
  if (current.length === 0 || canonicalReadings.length === 0) {
    return [];
  }

  const canonicalKeys = new Set(canonicalReadings.map((ref) => readingNaturalKey(ref)));
  const seen = new Set<string>();
  const filtered: OverlayReadingRefDTO[] = [];

  for (const item of current) {
    const key = readingNaturalKey(item);
    if (!canonicalKeys.has(key) || seen.has(key)) {
      continue;
    }
    seen.add(key);
    filtered.push({
      type: item.type,
      reading: item.reading.normalize("NFC").trim(),
      okurigana: item.okurigana.normalize("NFC").trim(),
    });
  }

  return filtered;
}

/** Normalizes a single synonym or tag token with Unicode NFC and case-folded lookup key. */
export function normalizeOverlayToken(raw: string): NormalizedOverlayToken | null {
  const display = raw.trim().normalize("NFC");
  if (!display) {
    return null;
  }
  const norm = display.toLowerCase().normalize("NFC");
  if (!norm) {
    return null;
  }
  return { display, norm };
}

function tokenLimitsFor(kind: OverlayTokenKind): { maxItems: number; maxLength: number } {
  if (kind === "synonym") {
    return {
      maxItems: OVERLAY_LIMITS.maxSynonyms,
      maxLength: OVERLAY_LIMITS.maxSynonymLength,
    };
  }
  return {
    maxItems: OVERLAY_LIMITS.maxTags,
    maxLength: OVERLAY_LIMITS.maxTagLength,
  };
}

/** Validates a candidate synonym or tag against backend length, control-char, and dedupe rules. */
export function validateOverlayToken(
  raw: string,
  existing: readonly string[],
  kind: OverlayTokenKind,
): OverlayTokenValidationResult {
  const normalized = normalizeOverlayToken(raw);
  if (!normalized) {
    return { ok: false, reason: "empty" };
  }
  if (hasUnsafeOverlayText(normalized.display, false)) {
    return { ok: false, reason: "invalid" };
  }
  const { maxItems, maxLength } = tokenLimitsFor(kind);
  if (
    countOverlayCodePoints(normalized.display) > maxLength ||
    countOverlayCodePoints(normalized.norm) > maxLength
  ) {
    return { ok: false, reason: "too_long" };
  }

  const existingNorms = new Set(
    existing
      .map((item) => normalizeOverlayToken(item)?.norm)
      .filter((item): item is string => item !== undefined),
  );
  if (existingNorms.has(normalized.norm)) {
    return { ok: false, reason: "duplicate" };
  }
  if (existingNorms.size >= maxItems) {
    return { ok: false, reason: "too_many" };
  }

  return { ok: true, display: normalized.display, norm: normalized.norm };
}

/** Normalizes, deduplicates, and caps a list of synonyms or tags matching backend rules. */
export function normalizeOverlayTokens(
  rawTokens: readonly string[],
  kind: OverlayTokenKind,
): string[] {
  const { maxItems, maxLength } = tokenLimitsFor(kind);
  const seen = new Set<string>();
  const result: string[] = [];

  for (const raw of rawTokens) {
    const normalized = normalizeOverlayToken(raw);
    if (!normalized) {
      continue;
    }
    if (hasUnsafeOverlayText(normalized.display, false)) {
      continue;
    }
    if (
      countOverlayCodePoints(normalized.display) > maxLength ||
      countOverlayCodePoints(normalized.norm) > maxLength
    ) {
      continue;
    }
    if (seen.has(normalized.norm)) {
      continue;
    }
    seen.add(normalized.norm);
    result.push(normalized.display);
    if (result.length >= maxItems) {
      break;
    }
  }

  return result;
}

function trimNonEmpty(raw: string | undefined): string | undefined {
  if (raw === undefined) {
    return undefined;
  }
  const trimmed = raw.trim();
  return trimmed.length > 0 ? trimmed : undefined;
}

/** Parses bookmark/overlay list filters from URL query entries. */
export function parseOverlayFilters(
  entries: Iterable<readonly [string, string]>,
): OverlayFilterState {
  const state: OverlayFilterState = {};

  for (const [key, rawValue] of entries) {
    switch (key) {
      case "kind": {
        const value = trimNonEmpty(rawValue);
        if (value === "kanji" || value === "radical") {
          state.kind = value;
        }
        break;
      }
      case "bookmarked": {
        const normalized = rawValue.trim().toLowerCase();
        if (normalized === "true" || normalized === "1") {
          state.bookmarked = true;
        } else if (normalized === "false" || normalized === "0") {
          state.bookmarked = false;
        }
        break;
      }
      case "tag": {
        const value = trimNonEmpty(rawValue);
        if (value !== undefined) {
          state.tag = value.normalize("NFC");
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
      case "sort": {
        const value = trimNonEmpty(rawValue);
        if (value !== undefined && OVERLAY_SORT_SET.has(value) && value !== "updated_desc") {
          state.sort = value as OverlaySortOption;
        }
        break;
      }
      default:
        break;
    }
  }

  return state;
}

/** Serializes bookmark/overlay filter state into URL query entries. */
export function serializeOverlayFilters(state: OverlayFilterState): Array<[string, string]> {
  const entries: Array<[string, string]> = [];

  if (state.kind === "kanji" || state.kind === "radical") {
    entries.push(["kind", state.kind]);
  }
  if (state.bookmarked !== undefined) {
    entries.push(["bookmarked", state.bookmarked ? "true" : "false"]);
  }
  const tag = trimNonEmpty(state.tag);
  if (tag !== undefined) {
    entries.push(["tag", tag.normalize("NFC")]);
  }
  const q = trimNonEmpty(state.q);
  if (q !== undefined) {
    entries.push(["q", q]);
  }
  if (state.sort === "updated_asc") {
    entries.push(["sort", state.sort]);
  }

  return entries;
}

/** Converts OverlayFilterState and pagination options into API query parameters. */
export function toOverlayListParams(
  state: OverlayFilterState,
  locale: LocaleCode,
  cursor?: string,
  limit?: number,
): OverlayListParams {
  const params: OverlayListParams = { locale };

  if (state.kind === "kanji" || state.kind === "radical") {
    params.kind = state.kind;
  }
  if (state.bookmarked !== undefined) {
    params.bookmarked = state.bookmarked;
  }
  const tag = trimNonEmpty(state.tag);
  if (tag !== undefined) {
    params.tag = tag.normalize("NFC");
  }
  const q = trimNonEmpty(state.q);
  if (q !== undefined) {
    params.q = q;
  }
  if (state.sort === "updated_desc" || state.sort === "updated_asc") {
    params.sort = state.sort;
  }
  const trimmedCursor = trimNonEmpty(cursor);
  if (trimmedCursor !== undefined) {
    params.cursor = trimmedCursor;
  }
  if (limit !== undefined && Number.isInteger(limit) && limit > 0) {
    params.limit = limit;
  }

  return params;
}

/** TanStack Query key factory for personal lexicon overlays. */
export const overlayKeys = {
  all: ["overlays"] as const,
  lists: () => [...overlayKeys.all, "list"] as const,
  list: (filters: OverlayListParams = {}) => [...overlayKeys.lists(), filters] as const,
  details: () => [...overlayKeys.all, "detail"] as const,
  detail: (entryId: string) => [...overlayKeys.details(), entryId] as const,
  tags: () => [...overlayKeys.all, "tags"] as const,
  badges: () => [...overlayKeys.all, "badges"] as const,
  badgeBatch: (entryIds: readonly string[]) =>
    [...overlayKeys.badges(), [...entryIds].sort()] as const,
} as const;
