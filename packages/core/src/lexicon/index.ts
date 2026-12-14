import type {
  KanjiListParams,
  KanjiMeaning,
  KanjiReading,
  RadicalListParams,
} from "../api/client.js";
import type { LocaleCode } from "../i18n/index.js";

export const JLPT_LEVELS = [5, 4, 3, 2, 1] as const;
export const JOYO_GRADES = [1, 2, 3, 4, 5, 6, 8] as const;
export const RIKU_SHO_TYPES = [
  "pictograph",
  "ideograph",
  "compound_ideograph",
  "phono_semantic",
  "derivative",
  "borrowing",
] as const;
export const KANJI_SORT_OPTIONS = ["relevance", "frequency", "strokes", "jlpt", "id"] as const;
export const RADICAL_SORT_OPTIONS = ["relevance", "kangxi", "strokes", "id"] as const;
export const LEXICON_SCOPES = ["all", "kanji", "radicals"] as const;
export const RADICAL_POSITIONS = [
  "hen",
  "tsukuri",
  "kanmuri",
  "ashi",
  "tare",
  "nyou",
  "kamae",
  "standalone",
] as const;
export const COMPONENT_POSITIONS = [
  "hen",
  "tsukuri",
  "kanmuri",
  "ashi",
  "tare",
  "nyou",
  "kamae",
  "inside",
] as const;
export const LEXICON_VIEW_MODES = ["rows", "grid"] as const;

export type JlptLevel = (typeof JLPT_LEVELS)[number];
export type JoyoGrade = (typeof JOYO_GRADES)[number];
export type RikushoType = (typeof RIKU_SHO_TYPES)[number];
export type KanjiSortOption = (typeof KANJI_SORT_OPTIONS)[number];
export type RadicalSortOption = (typeof RADICAL_SORT_OPTIONS)[number];
export type LexiconScope = (typeof LEXICON_SCOPES)[number];
export type RadicalPosition = (typeof RADICAL_POSITIONS)[number];
export type ComponentPosition = (typeof COMPONENT_POSITIONS)[number];
export type LexiconViewMode = (typeof LEXICON_VIEW_MODES)[number];

export interface KanjiFilterState {
  q?: string;
  jlpt?: JlptLevel;
  grade?: number;
  minStrokes?: number;
  maxStrokes?: number;
  compositionType?: RikushoType;
  radicalId?: string;
  componentId?: string;
  phoneticId?: string;
  sort?: KanjiSortOption;
}

export interface RadicalFilterState {
  q?: string;
  kangxiOnly?: boolean;
  strokes?: number;
  position?: RadicalPosition;
  kangxiNumber?: number;
  canonicalRadicalId?: string;
  sort?: RadicalSortOption;
}

export interface LexiconAllFilterState {
  q?: string;
  strokes?: number;
}

export interface GroupedKanjiReadings {
  on: KanjiReading[];
  kun: KanjiReading[];
  nanori: KanjiReading[];
}

export interface SplitKanjiMeanings {
  primary: KanjiMeaning[];
  secondary: KanjiMeaning[];
}

const DIGITS_ONLY_RE = /^\d+$/;
const RIKU_SHO_SET: ReadonlySet<string> = new Set(RIKU_SHO_TYPES);
const KANJI_SORT_SET: ReadonlySet<string> = new Set(KANJI_SORT_OPTIONS);
const RADICAL_SORT_SET: ReadonlySet<string> = new Set(RADICAL_SORT_OPTIONS);
const RADICAL_POSITION_SET: ReadonlySet<string> = new Set(RADICAL_POSITIONS);

function trimNonEmpty(raw: string | undefined): string | undefined {
  if (raw === undefined) {
    return undefined;
  }
  const trimmed = raw.trim();
  return trimmed.length > 0 ? trimmed : undefined;
}

function isIntInRange(value: number | undefined, min: number, max: number): value is number {
  return value !== undefined && Number.isInteger(value) && value >= min && value <= max;
}

function parseIntInRange(raw: string, min: number, max: number): number | undefined {
  const trimmed = raw.trim();
  if (!DIGITS_ONLY_RE.test(trimmed)) {
    return undefined;
  }
  const parsed = Number.parseInt(trimmed, 10);
  return isIntInRange(parsed, min, max) ? parsed : undefined;
}

function isRikushoType(value: string | undefined): value is RikushoType {
  return value !== undefined && RIKU_SHO_SET.has(value);
}

function isKanjiSortOption(value: string | undefined): value is KanjiSortOption {
  return value !== undefined && KANJI_SORT_SET.has(value);
}

function isRadicalSortOption(value: string | undefined): value is RadicalSortOption {
  return value !== undefined && RADICAL_SORT_SET.has(value);
}

function isRadicalPosition(value: string | undefined): value is RadicalPosition {
  return value !== undefined && RADICAL_POSITION_SET.has(value);
}

export function parseKanjiFilters(entries: Iterable<readonly [string, string]>): KanjiFilterState {
  const state: KanjiFilterState = {};

  for (const [key, rawValue] of entries) {
    switch (key) {
      case "q": {
        const value = trimNonEmpty(rawValue);
        if (value !== undefined) {
          state.q = value;
        }
        break;
      }
      case "jlpt": {
        const value = parseIntInRange(rawValue, 1, 5);
        if (value !== undefined) {
          state.jlpt = value as JlptLevel;
        }
        break;
      }
      case "grade": {
        const value = parseIntInRange(rawValue, 1, 8);
        if (value !== undefined) {
          state.grade = value;
        }
        break;
      }
      case "minStrokes": {
        const value = parseIntInRange(rawValue, 1, 64);
        if (value !== undefined) {
          state.minStrokes = value;
        }
        break;
      }
      case "maxStrokes": {
        const value = parseIntInRange(rawValue, 1, 64);
        if (value !== undefined) {
          state.maxStrokes = value;
        }
        break;
      }
      case "compositionType": {
        const value = trimNonEmpty(rawValue);
        if (isRikushoType(value)) {
          state.compositionType = value;
        }
        break;
      }
      case "radicalId": {
        const value = trimNonEmpty(rawValue);
        if (value !== undefined) {
          state.radicalId = value;
        }
        break;
      }
      case "componentId": {
        const value = trimNonEmpty(rawValue);
        if (value !== undefined) {
          state.componentId = value;
        }
        break;
      }
      case "phoneticId": {
        const value = trimNonEmpty(rawValue);
        if (value !== undefined) {
          state.phoneticId = value;
        }
        break;
      }
      case "sort": {
        const value = trimNonEmpty(rawValue);
        if (isKanjiSortOption(value)) {
          state.sort = value;
        }
        break;
      }
      default:
        break;
    }
  }

  return state;
}

export function serializeKanjiFilters(state: KanjiFilterState): Array<[string, string]> {
  const entries: Array<[string, string]> = [];

  const q = trimNonEmpty(state.q);
  if (q !== undefined) {
    entries.push(["q", q]);
  }
  if (isIntInRange(state.jlpt, 1, 5)) {
    entries.push(["jlpt", String(state.jlpt)]);
  }
  if (isIntInRange(state.grade, 1, 8)) {
    entries.push(["grade", String(state.grade)]);
  }
  if (isIntInRange(state.minStrokes, 1, 64)) {
    entries.push(["minStrokes", String(state.minStrokes)]);
  }
  if (isIntInRange(state.maxStrokes, 1, 64)) {
    entries.push(["maxStrokes", String(state.maxStrokes)]);
  }
  if (isRikushoType(state.compositionType)) {
    entries.push(["compositionType", state.compositionType]);
  }
  const radicalId = trimNonEmpty(state.radicalId);
  if (radicalId !== undefined) {
    entries.push(["radicalId", radicalId]);
  }
  const componentId = trimNonEmpty(state.componentId);
  if (componentId !== undefined) {
    entries.push(["componentId", componentId]);
  }
  const phoneticId = trimNonEmpty(state.phoneticId);
  if (phoneticId !== undefined) {
    entries.push(["phoneticId", phoneticId]);
  }
  if (isKanjiSortOption(state.sort)) {
    entries.push(["sort", state.sort]);
  }

  return entries;
}

export function getEffectiveKanjiSort(state: KanjiFilterState): KanjiSortOption {
  return state.sort ?? (trimNonEmpty(state.q) ? "relevance" : "frequency");
}

export function toKanjiListParams(
  state: KanjiFilterState,
  locale: LocaleCode,
  cursor?: string,
  limit?: number,
): KanjiListParams {
  const params: KanjiListParams = { locale };

  const q = trimNonEmpty(state.q);
  if (q !== undefined) {
    params.q = q;
  }
  if (isIntInRange(state.jlpt, 1, 5)) {
    params.jlpt = state.jlpt;
  }
  if (isIntInRange(state.grade, 1, 8)) {
    params.grade = state.grade;
  }
  if (isIntInRange(state.minStrokes, 1, 64)) {
    params.minStrokes = state.minStrokes;
  }
  if (isIntInRange(state.maxStrokes, 1, 64)) {
    params.maxStrokes = state.maxStrokes;
  }
  if (isRikushoType(state.compositionType)) {
    params.compositionType = state.compositionType;
  }
  const radicalId = trimNonEmpty(state.radicalId);
  if (radicalId !== undefined) {
    params.radicalId = radicalId;
  }
  const componentId = trimNonEmpty(state.componentId);
  if (componentId !== undefined) {
    params.componentId = componentId;
  }
  const phoneticId = trimNonEmpty(state.phoneticId);
  if (phoneticId !== undefined) {
    params.phoneticId = phoneticId;
  }
  if (isKanjiSortOption(state.sort)) {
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

export function countSecondaryKanjiFilters(state: KanjiFilterState): number {
  let count = 0;
  if (isIntInRange(state.grade, 1, 8)) {
    count += 1;
  }
  if (isIntInRange(state.minStrokes, 1, 64)) {
    count += 1;
  }
  if (isIntInRange(state.maxStrokes, 1, 64)) {
    count += 1;
  }
  if (isRikushoType(state.compositionType)) {
    count += 1;
  }
  return count;
}

export function countActiveKanjiFilters(state: KanjiFilterState): number {
  let count = countSecondaryKanjiFilters(state);
  if (trimNonEmpty(state.q) !== undefined) {
    count += 1;
  }
  if (isIntInRange(state.jlpt, 1, 5)) {
    count += 1;
  }
  if (trimNonEmpty(state.radicalId) !== undefined) {
    count += 1;
  }
  if (trimNonEmpty(state.componentId) !== undefined) {
    count += 1;
  }
  if (trimNonEmpty(state.phoneticId) !== undefined) {
    count += 1;
  }
  return count;
}

export function parseRadicalFilters(
  entries: Iterable<readonly [string, string]>,
): RadicalFilterState {
  const state: RadicalFilterState = {};

  for (const [key, rawValue] of entries) {
    switch (key) {
      case "q": {
        const value = trimNonEmpty(rawValue);
        if (value !== undefined) {
          state.q = value;
        }
        break;
      }
      case "kangxiOnly": {
        const normalized = rawValue.trim().toLowerCase();
        if (normalized === "true" || normalized === "1") {
          state.kangxiOnly = true;
        }
        break;
      }
      case "strokes": {
        const value = parseIntInRange(rawValue, 1, 32);
        if (value !== undefined) {
          state.strokes = value;
        }
        break;
      }
      case "position": {
        const value = trimNonEmpty(rawValue);
        if (isRadicalPosition(value)) {
          state.position = value;
        }
        break;
      }
      case "kangxiNumber": {
        const value = parseIntInRange(rawValue, 1, 214);
        if (value !== undefined) {
          state.kangxiNumber = value;
        }
        break;
      }
      case "canonicalRadicalId": {
        const value = trimNonEmpty(rawValue);
        if (value !== undefined) {
          state.canonicalRadicalId = value;
        }
        break;
      }
      case "sort": {
        const value = trimNonEmpty(rawValue);
        if (isRadicalSortOption(value)) {
          state.sort = value;
        }
        break;
      }
      default:
        break;
    }
  }

  return state;
}

export function serializeRadicalFilters(state: RadicalFilterState): Array<[string, string]> {
  const entries: Array<[string, string]> = [];

  const q = trimNonEmpty(state.q);
  if (q !== undefined) {
    entries.push(["q", q]);
  }
  if (state.kangxiOnly === true) {
    entries.push(["kangxiOnly", "true"]);
  }
  if (isIntInRange(state.strokes, 1, 32)) {
    entries.push(["strokes", String(state.strokes)]);
  }
  if (isRadicalPosition(state.position)) {
    entries.push(["position", state.position]);
  }
  if (isIntInRange(state.kangxiNumber, 1, 214)) {
    entries.push(["kangxiNumber", String(state.kangxiNumber)]);
  }
  const canonicalRadicalId = trimNonEmpty(state.canonicalRadicalId);
  if (canonicalRadicalId !== undefined) {
    entries.push(["canonicalRadicalId", canonicalRadicalId]);
  }
  if (isRadicalSortOption(state.sort)) {
    entries.push(["sort", state.sort]);
  }

  return entries;
}

export function getEffectiveRadicalSort(state: RadicalFilterState): RadicalSortOption {
  return state.sort ?? (trimNonEmpty(state.q) ? "relevance" : "kangxi");
}

export function toRadicalListParams(
  state: RadicalFilterState,
  locale: LocaleCode,
  cursor?: string,
  limit?: number,
): RadicalListParams {
  const params: RadicalListParams = { locale };

  const q = trimNonEmpty(state.q);
  if (q !== undefined) {
    params.q = q;
  }
  if (state.kangxiOnly === true) {
    params.kangxiOnly = true;
  }
  if (isIntInRange(state.strokes, 1, 32)) {
    params.strokes = state.strokes;
  }
  if (isRadicalPosition(state.position)) {
    params.position = state.position;
  }
  if (isIntInRange(state.kangxiNumber, 1, 214)) {
    params.kangxiNumber = state.kangxiNumber;
  }
  const canonicalRadicalId = trimNonEmpty(state.canonicalRadicalId);
  if (canonicalRadicalId !== undefined) {
    params.canonicalRadicalId = canonicalRadicalId;
  }
  if (isRadicalSortOption(state.sort)) {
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

export function parseLexiconAllFilters(
  entries: Iterable<readonly [string, string]>,
): LexiconAllFilterState {
  const state: LexiconAllFilterState = {};

  for (const [key, rawValue] of entries) {
    switch (key) {
      case "q": {
        const value = trimNonEmpty(rawValue);
        if (value !== undefined) {
          state.q = value;
        }
        break;
      }
      case "strokes": {
        const value = parseIntInRange(rawValue, 1, 64);
        if (value !== undefined) {
          state.strokes = value;
        }
        break;
      }
      default:
        break;
    }
  }

  return state;
}

export function serializeLexiconAllFilters(state: LexiconAllFilterState): Array<[string, string]> {
  const entries: Array<[string, string]> = [];

  const q = trimNonEmpty(state.q);
  if (q !== undefined) {
    entries.push(["q", q]);
  }
  if (isIntInRange(state.strokes, 1, 64)) {
    entries.push(["strokes", String(state.strokes)]);
  }

  return entries;
}

export function countActiveLexiconAllFilters(state: LexiconAllFilterState): number {
  let count = 0;
  if (trimNonEmpty(state.q) !== undefined) {
    count += 1;
  }
  if (isIntInRange(state.strokes, 1, 64)) {
    count += 1;
  }
  return count;
}

export function countSecondaryRadicalFilters(state: RadicalFilterState): number {
  let count = 0;
  if (isRadicalPosition(state.position)) {
    count += 1;
  }
  if (isIntInRange(state.kangxiNumber, 1, 214)) {
    count += 1;
  }
  return count;
}

export function countActiveRadicalFilters(state: RadicalFilterState): number {
  let count = countSecondaryRadicalFilters(state);
  if (trimNonEmpty(state.q) !== undefined) {
    count += 1;
  }
  if (state.kangxiOnly === true) {
    count += 1;
  }
  if (isIntInRange(state.strokes, 1, 32)) {
    count += 1;
  }
  if (trimNonEmpty(state.canonicalRadicalId) !== undefined) {
    count += 1;
  }
  return count;
}

function compareReadings(a: KanjiReading, b: KanjiReading): number {
  if (a.isPrimary !== b.isPrimary) {
    return a.isPrimary ? -1 : 1;
  }
  return a.sortOrder - b.sortOrder;
}

export function groupKanjiReadings(readings: readonly KanjiReading[]): GroupedKanjiReadings {
  const on: KanjiReading[] = [];
  const kun: KanjiReading[] = [];
  const nanori: KanjiReading[] = [];

  for (const reading of readings) {
    switch (reading.type) {
      case "on":
        on.push(reading);
        break;
      case "kun":
        kun.push(reading);
        break;
      case "nanori":
        nanori.push(reading);
        break;
    }
  }

  on.sort(compareReadings);
  kun.sort(compareReadings);
  nanori.sort(compareReadings);

  return { on, kun, nanori };
}

export function formatReadingDisplay(reading: Pick<KanjiReading, "reading" | "okurigana">): string {
  return reading.okurigana ? `${reading.reading}.${reading.okurigana}` : reading.reading;
}

export function splitKanjiMeanings(meanings: readonly KanjiMeaning[]): SplitKanjiMeanings {
  const primary: KanjiMeaning[] = [];
  const secondary: KanjiMeaning[] = [];

  for (const meaning of meanings) {
    if (meaning.isPrimary) {
      primary.push(meaning);
    } else {
      secondary.push(meaning);
    }
  }

  primary.sort((a, b) => a.sortOrder - b.sortOrder);
  secondary.sort((a, b) => a.sortOrder - b.sortOrder);

  return { primary, secondary };
}

export function isLocaleFallback(requestedLocale: LocaleCode, resolvedLocale: string): boolean {
  const resolved = resolvedLocale.trim().toLowerCase();
  if (!resolved) {
    return false;
  }
  return requestedLocale.trim().toLowerCase() !== resolved;
}
