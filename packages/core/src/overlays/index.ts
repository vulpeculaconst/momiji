import type {
  CollectionContentOverlayDTO,
  CollectionReadingRuleDTO,
  CustomReadingDTO,
  KanjiMeaning,
  MeaningRuleDTO,
  OverlayDTO,
  OverlayEntryKind,
  OverlayListParams,
  OverlayReadingRefDTO,
  OverlayReadingType,
  OverlaySelectionMode,
  PatchCollectionItemOverlayInput,
  PatchOverlayInput,
  PutCollectionItemOverlayInput,
  ReadingRuleDTO,
  VocabSense,
} from "../api/client.js";
import type { components } from "../api/schema.js";
import { DEFAULT_LOCALE, isSupportedLocale, type LocaleCode } from "../i18n/index.js";
import { isEmptyRichDoc, plainTextToRichDoc, type RichDoc } from "../richtext/index.js";

export type ApiRichDoc = components["schemas"]["RichDoc"];

/**
 * Adapts a generated OpenAPI RichDoc (or legacy string) into a readonly
 * `@momiji/core/richtext` `RichDoc | null`.
 */
export function fromApiRichDoc(
  doc: ApiRichDoc | RichDoc | string | null | undefined,
): RichDoc | null {
  if (doc == null) {
    return null;
  }
  if (typeof doc === "string") {
    return plainTextToRichDoc(doc);
  }
  if (doc.type !== "doc" || !Array.isArray(doc.content)) {
    return null;
  }
  return doc as unknown as RichDoc;
}

/**
 * Adapts a `@momiji/core/richtext` `RichDoc | null` to the mutable OpenAPI
 * write schema, mapping empty/null docs to `null` so writes clear cleanly.
 */
export function toApiRichDoc(doc: RichDoc | null | undefined): ApiRichDoc | null {
  if (!doc || isEmptyRichDoc(doc)) {
    return null;
  }
  return doc as unknown as ApiRichDoc;
}

function isProseNonEmpty(value: RichDoc | string | null | undefined): boolean {
  if (value == null) {
    return false;
  }
  if (typeof value === "string") {
    return value.trim().length > 0;
  }
  return !isEmptyRichDoc(value);
}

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
  maxMeaningRules: 200,
  maxReadingLength: 64,
  maxOkuriganaLength: 64,
  maxQueryLength: 128,
  maxLookupEntryIds: 100,
} as const;

export const MAX_CUSTOM_READINGS = OVERLAY_LIMITS.maxCustomReadings;
export const OVERLAY_LIST_PAGE_SIZE = 24;

export const OVERLAY_SORT_OPTIONS = ["updated_desc", "updated_asc"] as const;
export type OverlaySortOption = (typeof OVERLAY_SORT_OPTIONS)[number];

export interface OverlayDraft {
  bookmarked?: boolean;
  meaningMnemonic?: RichDoc | string | null;
  readingMnemonic?: RichDoc | string | null;
  note?: RichDoc | string | null;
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
  if (isProseNonEmpty(draft.meaningMnemonic)) {
    return false;
  }
  if (isProseNonEmpty(draft.readingMnemonic)) {
    return false;
  }
  if (isProseNonEmpty(draft.note)) {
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
function isOverlayEntryKind(value: string | undefined): value is OverlayEntryKind {
  return value === "kanji" || value === "radical" || value === "vocab";
}

export function parseOverlayFilters(
  entries: Iterable<readonly [string, string]>,
): OverlayFilterState {
  const state: OverlayFilterState = {};

  for (const [key, rawValue] of entries) {
    switch (key) {
      case "kind": {
        const value = trimNonEmpty(rawValue);
        if (isOverlayEntryKind(value)) {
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

  if (isOverlayEntryKind(state.kind)) {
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

  if (isOverlayEntryKind(state.kind)) {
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

/** Deduplicates, sorts, and chunks entry IDs into bounded overlay lookup batches. */
export function chunkOverlayEntryIds(
  entryIds: readonly string[],
  maxBatchSize: number = OVERLAY_LIMITS.maxLookupEntryIds,
): string[][] {
  const unique = Array.from(new Set(entryIds.filter(Boolean)));
  unique.sort();
  if (unique.length === 0) {
    return [];
  }
  const size = Math.max(1, Math.floor(maxBatchSize));
  const batches: string[][] = [];
  for (let i = 0; i < unique.length; i += size) {
    batches.push(unique.slice(i, i + size));
  }
  return batches;
}

export type EntryOverlayEditorMode = "collection" | "personal";
export type EntryOverlaySelectionMode = "all_except_hidden" | "selected_only";
export type EntryOverlayLockedCategory = "readings" | "meanings" | "mnemonics";

export interface EntryOverlayReadingRule {
  type: OverlayReadingType;
  reading: string;
  okurigana: string;
}

export interface EntryOverlayCustomReading {
  type: OverlayReadingType;
  reading: string;
  okurigana: string;
  isPrimary?: boolean;
  sortOrder?: number;
}

export interface EntryOverlayMeaningRule {
  locale?: string;
  meaningNorm: string;
}

export interface EntryOverlayValue {
  readingSelectionMode: EntryOverlaySelectionMode;
  readingRules: readonly EntryOverlayReadingRule[];
  customReadings: readonly EntryOverlayCustomReading[];
  meaningSelectionMode: EntryOverlaySelectionMode;
  meaningRules: readonly EntryOverlayMeaningRule[];
  synonyms: readonly string[];
  meaningMnemonic: RichDoc | null;
  readingMnemonic: RichDoc | null;
  note: RichDoc | null;
}

export interface EntryOverlayDeckReference {
  deckTitle?: string;
  lockedCategories?: readonly EntryOverlayLockedCategory[];
  lockedByDeckTitle?: string;
  meaningMnemonic?: RichDoc | null;
  readingMnemonic?: RichDoc | null;
  note?: RichDoc | null;
  effectiveReadings?: readonly EntryOverlayCustomReading[];
  effectiveMeanings?: readonly string[];
}

export type ParsedDotReading =
  | { ok: true; reading: string; okurigana: string }
  | { ok: false; reason: "empty" | "invalid" | "too_long" };

export function parseDotReading(raw: string): ParsedDotReading {
  const normalized = raw.trim().normalize("NFC");
  if (!normalized) {
    return { ok: false, reason: "empty" };
  }
  if (hasUnsafeOverlayText(normalized, false)) {
    return { ok: false, reason: "invalid" };
  }
  const parts = normalized.split(".");
  if (parts.length > 2) {
    return { ok: false, reason: "invalid" };
  }
  const stem = parts[0]?.trim() ?? "";
  const okurigana = parts[1]?.trim() ?? "";
  if (!stem || (parts.length === 2 && !okurigana)) {
    return { ok: false, reason: "invalid" };
  }
  if (
    countOverlayCodePoints(stem) > OVERLAY_LIMITS.maxReadingLength ||
    countOverlayCodePoints(okurigana) > OVERLAY_LIMITS.maxOkuriganaLength
  ) {
    return { ok: false, reason: "too_long" };
  }
  return { ok: true, reading: stem, okurigana };
}

/** Reports whether the given lexicon entry kind supports canonical/custom readings and reading mnemonics. */
export function entryKindSupportsReadings(kind: OverlayEntryKind): boolean {
  return kind === "kanji" || kind === "vocab";
}

function isVocabKanaCodePoint(code: number): boolean {
  return (
    (code >= 0x3041 && code <= 0x3096) || // hiragana
    code === 0x309d ||
    code === 0x309e || // hiragana iteration marks
    (code >= 0x30a1 && code <= 0x30fa) || // katakana including ヷヸヹヺ
    code === 0x30fb || // ・ middle dot
    code === 0x30fc || // ー prolonged mark
    code === 0x30fd ||
    code === 0x30fe // katakana iteration marks
  );
}

/** Validates a flat kana vocabulary reading (no okurigana dot notation; allows `・` and `ヷヸヹヺ`). */
export function parseVocabReading(raw: string): ParsedDotReading {
  const normalized = raw.trim().normalize("NFC");
  if (!normalized) {
    return { ok: false, reason: "empty" };
  }
  if (hasUnsafeOverlayText(normalized, false)) {
    return { ok: false, reason: "invalid" };
  }
  if (normalized.includes(".") || normalized.includes("\uff0e")) {
    return { ok: false, reason: "invalid" };
  }
  for (const ch of normalized) {
    const code = ch.codePointAt(0);
    if (code === undefined || !isVocabKanaCodePoint(code)) {
      return { ok: false, reason: "invalid" };
    }
  }
  if (countOverlayCodePoints(normalized) > OVERLAY_LIMITS.maxReadingLength) {
    return { ok: false, reason: "too_long" };
  }
  return { ok: true, reading: normalized, okurigana: "" };
}

export function formatReadingWithOkuriganaPreview(reading: string, okurigana: string): string {
  return okurigana ? `${reading}.${okurigana}` : reading;
}

export function normalizeMeaningKey(text: string): string {
  return normalizeOverlayToken(text)?.norm ?? text.trim().normalize("NFC").toLowerCase();
}

/**
 * Derives deduplicated canonical `KanjiMeaning[]` items from vocabulary senses for a target locale,
 * matching backend `loadVocabOverlayDataByID` / `loadCanonicalEntryForOverlay` semantics.
 */
export function vocabSensesToCanonicalMeanings(
  senses: readonly Pick<VocabSense, "sortOrder" | "resolvedLocale" | "glosses">[],
  locale?: string,
): KanjiMeaning[] {
  const hasLocaleMatch = Boolean(locale) && senses.some((s) => s.resolvedLocale === locale);
  const matchingSenses = hasLocaleMatch
    ? senses.filter((s) => s.resolvedLocale === locale)
    : senses;
  let minSortOrder = Number.POSITIVE_INFINITY;
  for (const sense of matchingSenses) {
    if (sense.glosses.length > 0 && sense.sortOrder < minSortOrder) {
      minSortOrder = sense.sortOrder;
    }
  }
  const seen = new Set<string>();
  const out: KanjiMeaning[] = [];
  for (const sense of matchingSenses) {
    for (const gloss of sense.glosses) {
      const text = gloss.text.trim();
      if (!text) {
        continue;
      }
      const norm = normalizeMeaningKey(text);
      if (!norm || seen.has(norm)) {
        continue;
      }
      seen.add(norm);
      out.push({
        text,
        isPrimary: sense.sortOrder === minSortOrder && !gloss.isExpl,
        sortOrder: out.length,
      });
    }
  }
  return out;
}

export function createEmptyOverlayValue(): EntryOverlayValue {
  return {
    readingSelectionMode: "all_except_hidden",
    readingRules: [],
    customReadings: [],
    meaningSelectionMode: "all_except_hidden",
    meaningRules: [],
    synonyms: [],
    meaningMnemonic: null,
    readingMnemonic: null,
    note: null,
  };
}

export interface OverlayCanonicalReading {
  type: OverlayReadingType;
  reading: string;
  okurigana: string;
  isPrimary?: boolean;
  isJoyo?: boolean;
  sortOrder?: number;
}

export interface DeckLocaleOverlayValue {
  meaningSelectionMode: EntryOverlaySelectionMode;
  meaningRules: readonly string[];
  synonyms: readonly string[];
  meaningMnemonic: RichDoc | null;
  readingMnemonic: RichDoc | null;
}

export interface DeckOverlayValue {
  readingSelectionMode: EntryOverlaySelectionMode;
  readingRules: readonly EntryOverlayReadingRule[];
  customReadings: readonly EntryOverlayCustomReading[];
  note: RichDoc | null;
  translations: Readonly<Record<string, DeckLocaleOverlayValue>>;
}

export function createEmptyDeckLocaleOverlayValue(): DeckLocaleOverlayValue {
  return {
    meaningSelectionMode: "all_except_hidden",
    meaningRules: [],
    synonyms: [],
    meaningMnemonic: null,
    readingMnemonic: null,
  };
}

export function createEmptyDeckOverlayValue(): DeckOverlayValue {
  return {
    readingSelectionMode: "all_except_hidden",
    readingRules: [],
    customReadings: [],
    note: null,
    translations: {},
  };
}

export function hasDeckLocaleContent(tr: DeckLocaleOverlayValue | undefined): boolean {
  if (!tr) {
    return false;
  }
  return (
    tr.meaningSelectionMode !== "all_except_hidden" ||
    tr.meaningRules.length > 0 ||
    tr.synonyms.length > 0 ||
    !isEmptyRichDoc(tr.meaningMnemonic) ||
    !isEmptyRichDoc(tr.readingMnemonic)
  );
}

/** Returns personal lexicon synonyms not already present (case/NFC-insensitively) in deckSynonyms. */
export function getSuggestedPersonalSynonyms(
  personalSynonyms: readonly string[] | undefined,
  deckSynonyms: readonly string[],
): string[] {
  if (!personalSynonyms || personalSynonyms.length === 0) {
    return [];
  }
  const existing = new Set(deckSynonyms.map((s) => normalizeMeaningKey(s)));
  const out: string[] = [];
  const seen = new Set<string>();
  for (const syn of personalSynonyms) {
    const clean = syn.trim().normalize("NFC");
    if (!clean) {
      continue;
    }
    const key = normalizeMeaningKey(clean);
    if (existing.has(key) || seen.has(key)) {
      continue;
    }
    seen.add(key);
    out.push(clean);
  }
  return out;
}

/** Converts a deck CollectionContentOverlayDTO to multi-locale DeckOverlayValue. */
export function deckOverlayDtoToEditorValue(
  dto: CollectionContentOverlayDTO | null | undefined,
): DeckOverlayValue {
  if (!dto) {
    return createEmptyDeckOverlayValue();
  }
  const translations: Record<string, DeckLocaleOverlayValue> = {};
  for (const [loc, tr] of Object.entries(dto.translations ?? {})) {
    translations[loc] = {
      meaningSelectionMode: tr.meaningSelectionMode ?? "all_except_hidden",
      meaningRules: [...(tr.meaningRules ?? [])],
      synonyms: [...(tr.synonyms ?? [])],
      meaningMnemonic: fromApiRichDoc(tr.meaningMnemonic),
      readingMnemonic: fromApiRichDoc(tr.readingMnemonic),
    };
  }
  return {
    readingSelectionMode: dto.readingSelectionMode,
    readingRules: dto.readingRules.map((rule) => ({
      type: rule.readingType,
      reading: rule.reading,
      okurigana: rule.okurigana,
    })),
    customReadings: dto.customReadings.map((cr) => ({
      type: cr.readingType,
      reading: cr.reading,
      okurigana: cr.okurigana,
      isPrimary: cr.isPrimary,
      sortOrder: cr.sortOrder,
    })),
    note: fromApiRichDoc(dto.note),
    translations,
  };
}

/** Projects a multi-locale DeckOverlayValue at a specific locale into EntryOverlayValue for editing. */
export function deckLocaleOverlayToEntryValue(
  deckValue: DeckOverlayValue,
  locale: string,
): EntryOverlayValue {
  const tr = deckValue.translations[locale] ?? createEmptyDeckLocaleOverlayValue();
  return {
    readingSelectionMode: deckValue.readingSelectionMode,
    readingRules: deckValue.readingRules,
    customReadings: deckValue.customReadings,
    meaningSelectionMode: tr.meaningSelectionMode,
    meaningRules: tr.meaningRules.map((norm) => ({ locale, meaningNorm: norm })),
    synonyms: tr.synonyms,
    meaningMnemonic: tr.meaningMnemonic,
    readingMnemonic: tr.readingMnemonic,
    note: deckValue.note,
  };
}

/** Writes an edited EntryOverlayValue back into a multi-locale DeckOverlayValue for the given locale. */
export function applyEntryValueToDeckLocale(
  deckValue: DeckOverlayValue,
  locale: string,
  next: EntryOverlayValue,
): DeckOverlayValue {
  return {
    readingSelectionMode: next.readingSelectionMode,
    readingRules: next.readingRules,
    customReadings: next.customReadings,
    note: next.note,
    translations: {
      ...deckValue.translations,
      [locale]: {
        meaningSelectionMode: next.meaningSelectionMode,
        meaningRules: next.meaningRules
          .filter((r) => !r.locale || r.locale === locale)
          .map((r) => r.meaningNorm),
        synonyms: next.synonyms,
        meaningMnemonic: next.meaningMnemonic,
        readingMnemonic: next.readingMnemonic,
      },
    },
  };
}

/** Converts a multi-locale DeckOverlayValue to PUT /collections/{id}/items/{entryId}/overlay payload. */
export function deckEditorValueToPutCollectionOverlay(
  value: DeckOverlayValue,
  entryKind: OverlayEntryKind,
  enabledLocales: readonly string[],
): PutCollectionItemOverlayInput {
  const translations: NonNullable<PutCollectionItemOverlayInput["translations"]> = {};
  for (const loc of enabledLocales) {
    const tr = value.translations[loc];
    if (!tr || !hasDeckLocaleContent(tr)) {
      continue;
    }
    translations[loc] = {
      meaningSelectionMode: tr.meaningSelectionMode,
      meaningRules: [...tr.meaningRules],
      synonyms: [...tr.synonyms],
      meaningMnemonic: toApiRichDoc(tr.meaningMnemonic),
      readingMnemonic: entryKindSupportsReadings(entryKind)
        ? toApiRichDoc(tr.readingMnemonic)
        : null,
    };
  }
  const supportsReadings = entryKindSupportsReadings(entryKind);
  return {
    readingSelectionMode: supportsReadings ? value.readingSelectionMode : "all_except_hidden",
    readingRules: supportsReadings
      ? value.readingRules.map((r) => ({
          readingType: r.type,
          reading: r.reading,
          okurigana: r.okurigana,
        }))
      : [],
    customReadings: supportsReadings
      ? value.customReadings.map((cr, idx) => ({
          readingType: cr.type,
          reading: cr.reading,
          okurigana: cr.okurigana,
          isPrimary: cr.isPrimary ?? true,
          sortOrder: cr.sortOrder ?? idx,
        }))
      : [],
    note: toApiRichDoc(value.note),
    translations,
  };
}

/** Converts a personal OverlayDTO to EntryOverlayValue. */
export function overlayDtoToEditorValue(
  dto:
    | Pick<
        OverlayDTO,
        | "readingSelectionMode"
        | "readingRules"
        | "customReadings"
        | "meaningSelectionMode"
        | "meaningRules"
        | "synonyms"
        | "meaningMnemonic"
        | "readingMnemonic"
        | "note"
      >
    | null
    | undefined,
): EntryOverlayValue {
  if (!dto) {
    return createEmptyOverlayValue();
  }
  return {
    readingSelectionMode: dto.readingSelectionMode,
    readingRules: dto.readingRules.map((rule) => ({
      type: rule.readingType,
      reading: rule.reading,
      okurigana: rule.okurigana,
    })),
    customReadings: dto.customReadings.map((cr) => ({
      type: cr.readingType,
      reading: cr.reading,
      okurigana: cr.okurigana,
      isPrimary: cr.isPrimary,
      sortOrder: cr.sortOrder,
    })),
    meaningSelectionMode: dto.meaningSelectionMode,
    meaningRules: dto.meaningRules.map((rule) => ({
      locale: rule.locale,
      meaningNorm: rule.meaningNorm,
    })),
    synonyms: [...dto.synonyms],
    meaningMnemonic: fromApiRichDoc(dto.meaningMnemonic),
    readingMnemonic: fromApiRichDoc(dto.readingMnemonic),
    note: fromApiRichDoc(dto.note),
  };
}

/** Converts an EntryOverlayValue to PATCH /me/overlays/{entryId} payload. */
export function editorValueToPatchPersonalOverlay(
  value: EntryOverlayValue,
  entryKind: OverlayEntryKind,
  defaultLocale: LocaleCode = DEFAULT_LOCALE,
  lockedCategories: readonly EntryOverlayLockedCategory[] = [],
): PatchOverlayInput {
  const locked = new Set(lockedCategories);
  const payload: PatchOverlayInput = {};

  if (!locked.has("readings") && entryKindSupportsReadings(entryKind)) {
    payload.readingSelectionMode = value.readingSelectionMode;
    payload.readingRules = value.readingRules.map((r) => ({
      readingType: r.type,
      reading: r.reading,
      okurigana: r.okurigana,
    }));
    payload.customReadings = value.customReadings.map((cr, idx) => ({
      readingType: cr.type,
      reading: cr.reading,
      okurigana: cr.okurigana,
      isPrimary: cr.isPrimary ?? true,
      sortOrder: cr.sortOrder ?? idx,
    }));
  }

  if (!locked.has("meanings")) {
    payload.meaningSelectionMode = value.meaningSelectionMode;
    payload.meaningRules = value.meaningRules.map((r) => ({
      locale: isSupportedLocale(r.locale) ? r.locale : defaultLocale,
      meaningNorm: r.meaningNorm,
    }));
    payload.synonyms = [...value.synonyms];
  }

  if (!locked.has("mnemonics")) {
    payload.meaningMnemonic = toApiRichDoc(value.meaningMnemonic);
    payload.note = toApiRichDoc(value.note);
    if (entryKindSupportsReadings(entryKind)) {
      payload.readingMnemonic = toApiRichDoc(value.readingMnemonic);
    }
  }

  return payload;
}

export function cloneOverlayValue(value: EntryOverlayValue): EntryOverlayValue {
  return {
    readingSelectionMode: value.readingSelectionMode,
    readingRules: value.readingRules.map((rule) => ({ ...rule })),
    customReadings: value.customReadings.map((reading) => ({ ...reading })),
    meaningSelectionMode: value.meaningSelectionMode,
    meaningRules: value.meaningRules.map((rule) => ({ ...rule })),
    synonyms: [...value.synonyms],
    meaningMnemonic: value.meaningMnemonic,
    readingMnemonic: value.readingMnemonic,
    note: value.note,
  };
}

export function isReadingSelected(
  reading: Pick<OverlayCanonicalReading, "type" | "reading" | "okurigana">,
  mode: EntryOverlaySelectionMode,
  ruleKeys: ReadonlySet<string>,
): boolean {
  const inRules = ruleKeys.has(readingNaturalKey(reading));
  if (mode === "selected_only") {
    return inRules;
  }
  return reading.type === "nanori" ? inRules : !inRules;
}

export function getMeaningRuleNormsForLocale(
  meaningRules: readonly EntryOverlayMeaningRule[],
  locale: string,
): Set<string> {
  const norms = new Set<string>();
  for (const rule of meaningRules) {
    if (rule.locale === locale) {
      norms.add(normalizeMeaningKey(rule.meaningNorm));
    }
  }
  return norms;
}

export function isMeaningSelected(
  meaningText: string,
  mode: EntryOverlaySelectionMode,
  ruleNorms: ReadonlySet<string>,
): boolean {
  const inRules = ruleNorms.has(normalizeMeaningKey(meaningText));
  return mode === "all_except_hidden" ? !inRules : inRules;
}

export function toggleCanonicalReadingRule(
  prev: EntryOverlayValue,
  reading: Pick<OverlayCanonicalReading, "type" | "reading" | "okurigana">,
): EntryOverlayValue {
  const targetKey = readingNaturalKey(reading);
  const exists = prev.readingRules.some((r) => readingNaturalKey(r) === targetKey);
  const readingRules = exists
    ? prev.readingRules.filter((r) => readingNaturalKey(r) !== targetKey)
    : [
        ...prev.readingRules,
        {
          type: reading.type,
          reading: reading.reading.normalize("NFC").trim(),
          okurigana: reading.okurigana.normalize("NFC").trim(),
        },
      ];
  return { ...prev, readingRules };
}

export function switchReadingSelectionMode(
  prev: EntryOverlayValue,
  nextMode: EntryOverlaySelectionMode,
  canonicalReadings: readonly OverlayCanonicalReading[],
): EntryOverlayValue {
  if (nextMode === prev.readingSelectionMode) {
    return prev;
  }
  const prevKeys = new Set(prev.readingRules.map((r) => readingNaturalKey(r)));
  const readingRules: EntryOverlayReadingRule[] = [];
  for (const r of canonicalReadings) {
    const active = isReadingSelected(r, prev.readingSelectionMode, prevKeys);
    const shouldStoreRule =
      nextMode === "selected_only" ? active : r.type === "nanori" ? active : !active;
    if (shouldStoreRule) {
      readingRules.push({
        type: r.type,
        reading: r.reading.normalize("NFC").trim(),
        okurigana: r.okurigana.normalize("NFC").trim(),
      });
    }
  }
  return { ...prev, readingSelectionMode: nextMode, readingRules };
}

export function setReadingGroupSelected(
  prev: EntryOverlayValue,
  groupType: OverlayReadingType,
  selected: boolean,
  canonicalReadings: readonly OverlayCanonicalReading[],
): EntryOverlayValue {
  const groupReadings = canonicalReadings.filter((r) => r.type === groupType);
  if (groupReadings.length === 0) {
    return prev;
  }
  const groupKeys = new Set(groupReadings.map((r) => readingNaturalKey(r)));
  const remaining = prev.readingRules.filter((r) => !groupKeys.has(readingNaturalKey(r)));
  const shouldStore =
    prev.readingSelectionMode === "selected_only"
      ? selected
      : groupType === "nanori"
        ? selected
        : !selected;
  if (!shouldStore) {
    return { ...prev, readingRules: remaining };
  }
  const seen = new Set(remaining.map((r) => readingNaturalKey(r)));
  const additions: EntryOverlayReadingRule[] = [];
  for (const r of groupReadings) {
    const key = readingNaturalKey(r);
    if (seen.has(key)) {
      continue;
    }
    seen.add(key);
    additions.push({
      type: r.type,
      reading: r.reading.normalize("NFC").trim(),
      okurigana: r.okurigana.normalize("NFC").trim(),
    });
  }
  return { ...prev, readingRules: [...remaining, ...additions] };
}

export function getActiveReadingPreset(
  mode: EntryOverlaySelectionMode,
  readingRules: readonly (OverlayReadingRefDTO | EntryOverlayReadingRule | ReadingRuleDTO)[],
  canonicalReadings: readonly OverlayCanonicalReading[],
): "on_kun" | "all" | null {
  if (canonicalReadings.length === 0) {
    return null;
  }
  const ruleKeys = new Set(readingRules.map((r) => readingNaturalKey(r)));
  let matchesAll = true;
  let matchesOnKun = true;
  let hasNanori = false;
  let hasOnKun = false;
  for (const r of canonicalReadings) {
    const selected = isReadingSelected(r, mode, ruleKeys);
    if (!selected) {
      matchesAll = false;
    }
    if (r.type === "nanori") {
      hasNanori = true;
      if (selected) {
        matchesOnKun = false;
      }
    } else {
      hasOnKun = true;
      if (!selected) {
        matchesOnKun = false;
      }
    }
  }
  if (!hasNanori) {
    return matchesAll ? "all" : null;
  }
  if (hasOnKun && matchesOnKun) {
    return "on_kun";
  }
  if (matchesAll) {
    return "all";
  }
  return null;
}

function normalizeFrozenReadingRules(
  prev: EntryOverlayValue,
  activeKeys: ReadonlySet<string>,
  canonicalReadings: readonly OverlayCanonicalReading[],
): EntryOverlayValue {
  let matchesDefault = true;
  const selectedRules: EntryOverlayReadingRule[] = [];
  for (const r of canonicalReadings) {
    const active = activeKeys.has(readingNaturalKey(r));
    const isDefaultActive = r.type !== "nanori";
    if (active !== isDefaultActive) {
      matchesDefault = false;
    }
    if (active) {
      selectedRules.push({
        type: r.type,
        reading: r.reading.normalize("NFC").trim(),
        okurigana: r.okurigana.normalize("NFC").trim(),
      });
    }
  }
  if (matchesDefault) {
    return { ...prev, readingSelectionMode: "all_except_hidden", readingRules: [] };
  }
  return { ...prev, readingSelectionMode: "selected_only", readingRules: selectedRules };
}

export function toggleFrozenCanonicalReading(
  prev: EntryOverlayValue,
  reading: Pick<OverlayCanonicalReading, "type" | "reading" | "okurigana">,
  canonicalReadings: readonly OverlayCanonicalReading[],
): EntryOverlayValue {
  const prevKeys = new Set(prev.readingRules.map((r) => readingNaturalKey(r)));
  const targetKey = readingNaturalKey(reading);
  const nextActive = new Set<string>();
  for (const r of canonicalReadings) {
    const key = readingNaturalKey(r);
    const wasActive = isReadingSelected(r, prev.readingSelectionMode, prevKeys);
    const isActive = key === targetKey ? !wasActive : wasActive;
    if (isActive) {
      nextActive.add(key);
    }
  }
  return normalizeFrozenReadingRules(prev, nextActive, canonicalReadings);
}

export function setFrozenReadingGroupSelected(
  prev: EntryOverlayValue,
  groupType: OverlayReadingType,
  selected: boolean,
  canonicalReadings: readonly OverlayCanonicalReading[],
): EntryOverlayValue {
  const prevKeys = new Set(prev.readingRules.map((r) => readingNaturalKey(r)));
  const nextActive = new Set<string>();
  for (const r of canonicalReadings) {
    const key = readingNaturalKey(r);
    const wasActive = isReadingSelected(r, prev.readingSelectionMode, prevKeys);
    const isActive = r.type === groupType ? selected : wasActive;
    if (isActive) {
      nextActive.add(key);
    }
  }
  return normalizeFrozenReadingRules(prev, nextActive, canonicalReadings);
}

export function applyReadingQuickPreset(
  prev: EntryOverlayValue,
  preset: "on_kun" | "all" | "none",
  canonicalReadings: readonly OverlayCanonicalReading[],
): EntryOverlayValue {
  if (preset === "on_kun") {
    return { ...prev, readingSelectionMode: "all_except_hidden", readingRules: [] };
  }
  if (preset === "none") {
    return { ...prev, readingSelectionMode: "selected_only", readingRules: [] };
  }
  const hasNanori = canonicalReadings.some((r) => r.type === "nanori");
  if (!hasNanori) {
    return { ...prev, readingSelectionMode: "all_except_hidden", readingRules: [] };
  }
  const readingRules = canonicalReadings.map((r) => ({
    type: r.type,
    reading: r.reading.normalize("NFC").trim(),
    okurigana: r.okurigana.normalize("NFC").trim(),
  }));
  return { ...prev, readingSelectionMode: "selected_only", readingRules };
}

export function toggleCanonicalMeaningRule(
  prev: EntryOverlayValue,
  meaning: Pick<KanjiMeaning, "text">,
  locale: string,
): EntryOverlayValue {
  const norm = normalizeMeaningKey(meaning.text);
  const exists = prev.meaningRules.some(
    (r) => r.locale === locale && normalizeMeaningKey(r.meaningNorm) === norm,
  );
  const meaningRules = exists
    ? prev.meaningRules.filter(
        (r) => !(r.locale === locale && normalizeMeaningKey(r.meaningNorm) === norm),
      )
    : [...prev.meaningRules, { locale, meaningNorm: norm }];
  return { ...prev, meaningRules };
}

export function switchMeaningSelectionMode(
  prev: EntryOverlayValue,
  nextMode: EntryOverlaySelectionMode,
  sortedMeanings: readonly KanjiMeaning[],
  locale: string,
): EntryOverlayValue {
  if (nextMode === prev.meaningSelectionMode) {
    return prev;
  }
  const otherLocaleRules = prev.meaningRules.filter((r) => r.locale !== locale);
  const prevNorms = getMeaningRuleNormsForLocale(prev.meaningRules, locale);
  const localeRules: EntryOverlayMeaningRule[] = [];
  for (const m of sortedMeanings) {
    const active = isMeaningSelected(m.text, prev.meaningSelectionMode, prevNorms);
    const shouldStore = nextMode === "all_except_hidden" ? !active : active;
    if (shouldStore) {
      localeRules.push({ locale, meaningNorm: normalizeMeaningKey(m.text) });
    }
  }
  return {
    ...prev,
    meaningSelectionMode: nextMode,
    meaningRules: [...otherLocaleRules, ...localeRules],
  };
}

export function toggleFrozenCanonicalMeaning(
  prev: EntryOverlayValue,
  meaning: Pick<KanjiMeaning, "text">,
  sortedMeanings: readonly KanjiMeaning[],
  locale: string,
): EntryOverlayValue {
  const otherLocaleRules = prev.meaningRules.filter((r) => r.locale !== locale);
  const prevNorms = getMeaningRuleNormsForLocale(prev.meaningRules, locale);
  const targetNorm = normalizeMeaningKey(meaning.text);
  const selectedRules: EntryOverlayMeaningRule[] = [];
  const seenNorms = new Set<string>();
  let allActive = true;
  for (const m of sortedMeanings) {
    const norm = normalizeMeaningKey(m.text);
    if (!norm || seenNorms.has(norm)) {
      continue;
    }
    seenNorms.add(norm);
    const wasActive = isMeaningSelected(m.text, prev.meaningSelectionMode, prevNorms);
    const isActive = norm === targetNorm ? !wasActive : wasActive;
    if (isActive) {
      selectedRules.push({ locale, meaningNorm: norm });
    } else {
      allActive = false;
    }
  }
  if (allActive && otherLocaleRules.length === 0) {
    return { ...prev, meaningSelectionMode: "all_except_hidden", meaningRules: [] };
  }
  return {
    ...prev,
    meaningSelectionMode: "selected_only",
    meaningRules: [...otherLocaleRules, ...selectedRules],
  };
}

export function applyMeaningQuickPreset(
  prev: EntryOverlayValue,
  preset: "all" | "primary" | "none",
  sortedMeanings: readonly KanjiMeaning[],
  locale: string,
): EntryOverlayValue {
  const otherLocaleRules = prev.meaningRules.filter((r) => r.locale !== locale);
  if (preset === "all") {
    if (otherLocaleRules.length === 0) {
      return { ...prev, meaningSelectionMode: "all_except_hidden", meaningRules: [] };
    }
    const seenAll = new Set<string>();
    const allLocaleRules: EntryOverlayMeaningRule[] = [];
    for (const m of sortedMeanings) {
      const norm = normalizeMeaningKey(m.text);
      if (!norm || seenAll.has(norm)) {
        continue;
      }
      seenAll.add(norm);
      allLocaleRules.push({ locale, meaningNorm: norm });
    }
    return {
      ...prev,
      meaningSelectionMode:
        prev.meaningSelectionMode === "selected_only" ? "selected_only" : "all_except_hidden",
      meaningRules:
        prev.meaningSelectionMode === "selected_only"
          ? [...otherLocaleRules, ...allLocaleRules]
          : otherLocaleRules,
    };
  }
  if (preset === "none") {
    return {
      ...prev,
      meaningSelectionMode: "selected_only",
      meaningRules: otherLocaleRules,
    };
  }
  const primaryMeanings = sortedMeanings.filter((m) => m.isPrimary);
  if (primaryMeanings.length === sortedMeanings.length && otherLocaleRules.length === 0) {
    return { ...prev, meaningSelectionMode: "all_except_hidden", meaningRules: [] };
  }
  const seenPrimary = new Set<string>();
  const meaningRules: EntryOverlayMeaningRule[] = [];
  for (const m of primaryMeanings) {
    const norm = normalizeMeaningKey(m.text);
    if (!norm || seenPrimary.has(norm)) {
      continue;
    }
    seenPrimary.add(norm);
    meaningRules.push({ locale, meaningNorm: norm });
  }
  return {
    ...prev,
    meaningSelectionMode: "selected_only",
    meaningRules: [...otherLocaleRules, ...meaningRules],
  };
}

export function resetPersonalOverlayValue(
  prev: EntryOverlayValue,
  lockedCategories: ReadonlySet<EntryOverlayLockedCategory>,
): EntryOverlayValue {
  return {
    ...prev,
    ...(lockedCategories.has("readings")
      ? {}
      : { readingSelectionMode: "all_except_hidden", readingRules: [], customReadings: [] }),
    ...(lockedCategories.has("meanings")
      ? {}
      : { meaningSelectionMode: "all_except_hidden", meaningRules: [], synonyms: [] }),
    ...(lockedCategories.has("mnemonics")
      ? {}
      : { meaningMnemonic: null, readingMnemonic: null, note: null }),
  };
}

export type KanjiReadingPatchPayload = Required<
  Pick<PatchCollectionItemOverlayInput, "readingSelectionMode" | "readingRules">
>;

/**
 * Toggles a single canonical kanji reading inside a `DeckOverlayValue`, strictly preserving
 * `translations`, `note`, `customReadings`, and any untouched `nanori` selections.
 */
export function toggleKanjiActiveReadingInDeckOverlay(
  deckValue: DeckOverlayValue,
  target: Pick<OverlayCanonicalReading, "type" | "reading" | "okurigana">,
  canonicalReadings: readonly OverlayCanonicalReading[],
): DeckOverlayValue {
  const projected = toggleFrozenCanonicalReading(
    {
      ...createEmptyOverlayValue(),
      readingSelectionMode: deckValue.readingSelectionMode,
      readingRules: deckValue.readingRules,
      customReadings: deckValue.customReadings,
    },
    target,
    canonicalReadings,
  );
  return {
    ...deckValue,
    readingSelectionMode: projected.readingSelectionMode,
    readingRules: projected.readingRules,
  };
}

/** Sets a deck kanji's isolated readings to 0 (`Via vocab only`), preserving all other overlay fields. */
export function clearKanjiReadingsToViaVocabOnly(deckValue: DeckOverlayValue): DeckOverlayValue {
  return {
    ...deckValue,
    readingSelectionMode: "selected_only",
    readingRules: [],
  };
}

function extractPreservedNonOnKunRules(
  readingRules: readonly EntryOverlayReadingRule[] = [],
): EntryOverlayReadingRule[] {
  const seen = new Set<string>();
  const preserved: EntryOverlayReadingRule[] = [];
  for (const rule of readingRules) {
    if (rule.type === "on" || rule.type === "kun") {
      continue;
    }
    const normalized: EntryOverlayReadingRule = {
      type: rule.type,
      reading: rule.reading.normalize("NFC").trim(),
      okurigana: rule.okurigana.normalize("NFC").trim(),
    };
    const key = readingNaturalKey(normalized);
    if (seen.has(key)) {
      continue;
    }
    seen.add(key);
    preserved.push(normalized);
  }
  return preserved;
}

/**
 * Computes a minimal `PATCH /collections/{id}/items/{entryId}/overlay` payload for toggling
 * one canonical kanji reading in the quick Readings Popover, preserving any existing
 * non-`on`/`kun` reading rules (e.g. `nanori`).
 */
export function buildDeckKanjiReadingTogglePatch(
  current: {
    readingSelectionMode: EntryOverlaySelectionMode;
    readingRules: readonly EntryOverlayReadingRule[];
  },
  target: Pick<OverlayCanonicalReading, "type" | "reading" | "okurigana">,
  canonicalReadings: readonly OverlayCanonicalReading[],
): KanjiReadingPatchPayload {
  const next = toggleFrozenCanonicalReading(
    {
      ...createEmptyOverlayValue(),
      readingSelectionMode: current.readingSelectionMode,
      readingRules: current.readingRules,
    },
    target,
    canonicalReadings,
  );
  const readingRules: CollectionReadingRuleDTO[] = next.readingRules.map((rule) => ({
    readingType: rule.type,
    reading: rule.reading,
    okurigana: rule.okurigana,
  }));
  const targetKey = readingNaturalKey(target);
  const nextKeys = new Set(next.readingRules.map((rule) => readingNaturalKey(rule)));
  for (const rule of extractPreservedNonOnKunRules(current.readingRules)) {
    const key = readingNaturalKey(rule);
    if (key === targetKey || nextKeys.has(key)) {
      continue;
    }
    nextKeys.add(key);
    readingRules.push({
      readingType: rule.type,
      reading: rule.reading,
      okurigana: rule.okurigana,
    });
  }
  return {
    readingSelectionMode: next.readingSelectionMode,
    readingRules,
  };
}

/**
 * Builds a minimal `PATCH /overlay` payload switching a kanji to 0 isolated `on`/`kun` readings
 * (`Via vocab only`), preserving any existing non-`on`/`kun` reading rules (e.g. `nanori`).
 */
export function buildDeckKanjiViaVocabOnlyPatch(
  currentRules: readonly EntryOverlayReadingRule[] = [],
): KanjiReadingPatchPayload {
  const readingRules: CollectionReadingRuleDTO[] = extractPreservedNonOnKunRules(currentRules).map(
    (rule) => ({
      readingType: rule.type,
      reading: rule.reading,
      okurigana: rule.okurigana,
    }),
  );
  return {
    readingSelectionMode: "selected_only",
    readingRules,
  };
}
