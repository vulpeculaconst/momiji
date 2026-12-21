import type { IconName } from "@momiji/icons";
import type {
  KanjiListParams,
  KanjiMeaning,
  KanjiReading,
  LexiconEntryListParams,
  RadicalListParams,
} from "../api/client.js";
import type { LocaleCode } from "../i18n/index.js";
import type { StrokePoint } from "../writing/types.js";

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
export const LEXICON_ALL_SORT_OPTIONS = ["relevance", "strokes", "id"] as const;
export const SORT_ORDER_OPTIONS = ["asc", "desc"] as const;
export const LEXICON_SCOPES = ["all", "kanji", "radicals", "vocab"] as const;
export const LEXICON_KIND_PARAMS = ["kanji", "radical", "vocab"] as const;
export const ENTITY_KINDS = ["radical", "kanji", "vocab"] as const;
export type EntityKind = (typeof ENTITY_KINDS)[number];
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
export const LEXICON_PAGE_SIZE = 24;
export const LEXICON_VIEW_MODE_STORAGE_KEY = "momiji_lexicon_view_mode";
export const SPOTLIGHT_INITIAL_EMPTY_LIMIT = 6;
export const SPOTLIGHT_INITIAL_SEARCH_LIMIT = 8;
export const SPOTLIGHT_SUBSEQUENT_LIMIT = 10;

export const STROKE_BANDS = [
  { id: "1-8", range: "1–8", min: 1, max: 8 },
  { id: "9-14", range: "9–14", min: 9, max: 14 },
  { id: "15-29", range: "15–29", min: 15, max: 29 },
] as const;

export type StrokeBand = (typeof STROKE_BANDS)[number];

export const KNOWN_POSITIONS: ReadonlySet<string> = new Set([
  "hen",
  "tsukuri",
  "kanmuri",
  "ashi",
  "tare",
  "nyou",
  "kamae",
  "inside",
  "standalone",
]);

export type CrossFilterKind = "radical" | "component" | "phonetic" | "canonicalRadical";

export type JlptLevel = (typeof JLPT_LEVELS)[number];
export type JoyoGrade = (typeof JOYO_GRADES)[number];
export type RikushoType = (typeof RIKU_SHO_TYPES)[number];
export type KanjiSortOption = (typeof KANJI_SORT_OPTIONS)[number];
export type RadicalSortOption = (typeof RADICAL_SORT_OPTIONS)[number];
export type LexiconAllSortOption = (typeof LEXICON_ALL_SORT_OPTIONS)[number];
export type LexiconSortOrder = (typeof SORT_ORDER_OPTIONS)[number];
export type LexiconScope = (typeof LEXICON_SCOPES)[number];
export type LexiconKindParam = (typeof LEXICON_KIND_PARAMS)[number];
export type RadicalPosition = (typeof RADICAL_POSITIONS)[number];
export type ComponentPosition = (typeof COMPONENT_POSITIONS)[number];
export type LexiconViewMode = (typeof LEXICON_VIEW_MODES)[number];

export interface KanjiFilterState {
  q?: string;
  jlpt?: readonly JlptLevel[];
  grade?: number;
  minStrokes?: number;
  maxStrokes?: number;
  compositionType?: RikushoType;
  radicalId?: string;
  componentId?: string;
  phoneticId?: string;
  sort?: KanjiSortOption;
  order?: LexiconSortOrder;
}

export interface RadicalFilterState {
  q?: string;
  kangxiOnly?: boolean;
  strokes?: number;
  position?: RadicalPosition;
  kangxiNumber?: number;
  canonicalRadicalId?: string;
  sort?: RadicalSortOption;
  order?: LexiconSortOrder;
}

export interface LexiconAllFilterState {
  q?: string;
  minStrokes?: number;
  maxStrokes?: number;
  sort?: LexiconAllSortOption;
  order?: LexiconSortOrder;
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

export type { StrokePoint };

function skipSvgSeparators(s: string, pos: number, allowComma: boolean): number {
  let i = pos;
  let seenComma = false;
  while (i < s.length) {
    const ch = s[i];
    if (ch === " " || ch === "\t" || ch === "\n" || ch === "\r") {
      i++;
    } else if (ch === "," && allowComma && !seenComma) {
      seenComma = true;
      i++;
    } else {
      break;
    }
  }
  return i;
}

function scanSvgNumber(s: string, pos: number): { value: number; nextPos: number } | null {
  let i = pos;
  if (i >= s.length) {
    return null;
  }
  if (s[i] === "+" || s[i] === "-") {
    i++;
  }
  let hasDigits = false;
  while (i < s.length && (s[i] ?? "") >= "0" && (s[i] ?? "") <= "9") {
    hasDigits = true;
    i++;
  }
  if (i < s.length && s[i] === ".") {
    i++;
    while (i < s.length && (s[i] ?? "") >= "0" && (s[i] ?? "") <= "9") {
      hasDigits = true;
      i++;
    }
  }
  if (!hasDigits) {
    return null;
  }
  if (i < s.length && (s[i] === "e" || s[i] === "E")) {
    let expPos = i + 1;
    if (expPos < s.length && (s[expPos] === "+" || s[expPos] === "-")) {
      expPos++;
    }
    let expDigits = false;
    while (expPos < s.length && (s[expPos] ?? "") >= "0" && (s[expPos] ?? "") <= "9") {
      expDigits = true;
      expPos++;
    }
    if (expDigits) {
      i = expPos;
    }
  }
  const value = Number.parseFloat(s.slice(pos, i));
  if (!Number.isFinite(value)) {
    return null;
  }
  return { value, nextPos: i };
}

/**
 * Extracts the initial pen-down (`M`/`m`) coordinate from a KanjiVG SVG path string
 * on the canonical 109x109 viewBox. Returns `null` when missing or non-finite.
 */
export function parseSvgPathStartPoint(d: string): StrokePoint | null {
  const start = skipSvgSeparators(d, 0, false);
  const cmd = d[start];
  if (cmd !== "M" && cmd !== "m") {
    return null;
  }
  const xPos = skipSvgSeparators(d, start + 1, false);
  const xParsed = scanSvgNumber(d, xPos);
  if (!xParsed) {
    return null;
  }
  const yPos = skipSvgSeparators(d, xParsed.nextPos, true);
  const yParsed = scanSvgNumber(d, yPos);
  if (!yParsed) {
    return null;
  }
  return { x: xParsed.value, y: yParsed.value };
}

const DIGITS_ONLY_RE = /^\d+$/;
const RIKU_SHO_SET: ReadonlySet<string> = new Set(RIKU_SHO_TYPES);
const KANJI_SORT_SET: ReadonlySet<string> = new Set(KANJI_SORT_OPTIONS);
const RADICAL_SORT_SET: ReadonlySet<string> = new Set(RADICAL_SORT_OPTIONS);
const LEXICON_ALL_SORT_SET: ReadonlySet<string> = new Set(LEXICON_ALL_SORT_OPTIONS);
const SORT_ORDER_SET: ReadonlySet<string> = new Set(SORT_ORDER_OPTIONS);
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

export function parseIntInRange(raw: string, min: number, max: number): number | undefined {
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

function isLexiconAllSortOption(value: string | undefined): value is LexiconAllSortOption {
  return value !== undefined && LEXICON_ALL_SORT_SET.has(value);
}

function isLexiconSortOrder(value: string | undefined): value is LexiconSortOrder {
  return value !== undefined && SORT_ORDER_SET.has(value);
}

function isRadicalPosition(value: string | undefined): value is RadicalPosition {
  return value !== undefined && RADICAL_POSITION_SET.has(value);
}

function normalizeJlptLevels(levels: readonly number[] | undefined): JlptLevel[] | undefined {
  if (!levels || levels.length === 0) {
    return undefined;
  }
  const valid = new Set<number>();
  for (const level of levels) {
    if (isIntInRange(level, 1, 5)) {
      valid.add(level);
    }
  }
  if (valid.size === 0) {
    return undefined;
  }
  return JLPT_LEVELS.filter((level) => valid.has(level));
}

export function parseKanjiFilters(entries: Iterable<readonly [string, string]>): KanjiFilterState {
  const state: KanjiFilterState = {};
  const jlptSet = new Set<JlptLevel>();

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
        for (const part of rawValue.split(",")) {
          const value = parseIntInRange(part, 1, 5);
          if (value !== undefined) {
            jlptSet.add(value as JlptLevel);
          }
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
      case "order": {
        const value = trimNonEmpty(rawValue);
        if (isLexiconSortOrder(value)) {
          state.order = value;
        }
        break;
      }
      default:
        break;
    }
  }

  if (jlptSet.size > 0) {
    state.jlpt = JLPT_LEVELS.filter((level) => jlptSet.has(level));
  }

  return state;
}

export function serializeKanjiFilters(state: KanjiFilterState): Array<[string, string]> {
  const entries: Array<[string, string]> = [];

  const q = trimNonEmpty(state.q);
  if (q !== undefined) {
    entries.push(["q", q]);
  }
  const jlpt = normalizeJlptLevels(state.jlpt);
  if (jlpt !== undefined) {
    for (const level of jlpt) {
      entries.push(["jlpt", String(level)]);
    }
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
  const explicitOrder = getExplicitKanjiSortOrder(state);
  if (explicitOrder !== undefined) {
    entries.push(["order", explicitOrder]);
  }

  return entries;
}

export function getEffectiveKanjiSort(state: KanjiFilterState): KanjiSortOption {
  return state.sort ?? (trimNonEmpty(state.q) ? "relevance" : "frequency");
}

export function getDefaultKanjiSortOrder(sort: KanjiSortOption): LexiconSortOrder | undefined {
  switch (sort) {
    case "relevance":
      return undefined;
    case "jlpt":
      return "desc";
    case "frequency":
    case "strokes":
    case "id":
      return "asc";
  }
}

export function getEffectiveKanjiSortOrder(state: KanjiFilterState): LexiconSortOrder | undefined {
  const defaultOrder = getDefaultKanjiSortOrder(getEffectiveKanjiSort(state));
  if (defaultOrder === undefined) {
    return undefined;
  }
  return isLexiconSortOrder(state.order) ? state.order : defaultOrder;
}

function getExplicitKanjiSortOrder(state: KanjiFilterState): LexiconSortOrder | undefined {
  if (!isLexiconSortOrder(state.order)) {
    return undefined;
  }
  const defaultOrder = getDefaultKanjiSortOrder(getEffectiveKanjiSort(state));
  if (defaultOrder === undefined || state.order === defaultOrder) {
    return undefined;
  }
  return state.order;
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
  const jlpt = normalizeJlptLevels(state.jlpt);
  if (jlpt !== undefined) {
    params.jlpt = jlpt;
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
  const explicitOrder = getExplicitKanjiSortOrder(state);
  if (explicitOrder !== undefined) {
    params.order = explicitOrder;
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
  if (normalizeJlptLevels(state.jlpt) !== undefined) {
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
      case "order": {
        const value = trimNonEmpty(rawValue);
        if (isLexiconSortOrder(value)) {
          state.order = value;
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
  const explicitOrder = getExplicitRadicalSortOrder(state);
  if (explicitOrder !== undefined) {
    entries.push(["order", explicitOrder]);
  }

  return entries;
}

export function getEffectiveRadicalSort(state: RadicalFilterState): RadicalSortOption {
  return state.sort ?? (trimNonEmpty(state.q) ? "relevance" : "kangxi");
}

export function getDefaultRadicalSortOrder(sort: RadicalSortOption): LexiconSortOrder | undefined {
  switch (sort) {
    case "relevance":
      return undefined;
    case "kangxi":
    case "strokes":
    case "id":
      return "asc";
  }
}

export function getEffectiveRadicalSortOrder(
  state: RadicalFilterState,
): LexiconSortOrder | undefined {
  const defaultOrder = getDefaultRadicalSortOrder(getEffectiveRadicalSort(state));
  if (defaultOrder === undefined) {
    return undefined;
  }
  return isLexiconSortOrder(state.order) ? state.order : defaultOrder;
}

function getExplicitRadicalSortOrder(state: RadicalFilterState): LexiconSortOrder | undefined {
  if (!isLexiconSortOrder(state.order)) {
    return undefined;
  }
  const defaultOrder = getDefaultRadicalSortOrder(getEffectiveRadicalSort(state));
  if (defaultOrder === undefined || state.order === defaultOrder) {
    return undefined;
  }
  return state.order;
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
  const explicitOrder = getExplicitRadicalSortOrder(state);
  if (explicitOrder !== undefined) {
    params.order = explicitOrder;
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
  let legacyStrokes: number | undefined;

  for (const [key, rawValue] of entries) {
    switch (key) {
      case "q": {
        const value = trimNonEmpty(rawValue);
        if (value !== undefined) {
          state.q = value;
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
      case "strokes": {
        const value = parseIntInRange(rawValue, 1, 64);
        if (value !== undefined) {
          legacyStrokes = value;
        }
        break;
      }
      case "sort": {
        const value = trimNonEmpty(rawValue);
        if (isLexiconAllSortOption(value)) {
          state.sort = value;
        }
        break;
      }
      case "order": {
        const value = trimNonEmpty(rawValue);
        if (isLexiconSortOrder(value)) {
          state.order = value;
        }
        break;
      }
      default:
        break;
    }
  }

  if (
    legacyStrokes !== undefined &&
    state.minStrokes === undefined &&
    state.maxStrokes === undefined
  ) {
    state.minStrokes = legacyStrokes;
    state.maxStrokes = legacyStrokes;
  }

  return state;
}

export function getEffectiveLexiconAllSort(state: LexiconAllFilterState): LexiconAllSortOption {
  return state.sort ?? (trimNonEmpty(state.q) ? "relevance" : "strokes");
}

export function getDefaultLexiconAllSortOrder(
  sort: LexiconAllSortOption,
): LexiconSortOrder | undefined {
  switch (sort) {
    case "relevance":
      return undefined;
    case "strokes":
    case "id":
      return "asc";
  }
}

export function getEffectiveLexiconAllSortOrder(
  state: LexiconAllFilterState,
): LexiconSortOrder | undefined {
  const defaultOrder = getDefaultLexiconAllSortOrder(getEffectiveLexiconAllSort(state));
  if (defaultOrder === undefined) {
    return undefined;
  }
  return isLexiconSortOrder(state.order) ? state.order : defaultOrder;
}

function getExplicitLexiconAllSortOrder(
  state: LexiconAllFilterState,
): LexiconSortOrder | undefined {
  if (!isLexiconSortOrder(state.order)) {
    return undefined;
  }
  const defaultOrder = getDefaultLexiconAllSortOrder(getEffectiveLexiconAllSort(state));
  if (defaultOrder === undefined || state.order === defaultOrder) {
    return undefined;
  }
  return state.order;
}

export function serializeLexiconAllFilters(state: LexiconAllFilterState): Array<[string, string]> {
  const entries: Array<[string, string]> = [];

  const q = trimNonEmpty(state.q);
  if (q !== undefined) {
    entries.push(["q", q]);
  }
  if (isIntInRange(state.minStrokes, 1, 64)) {
    entries.push(["minStrokes", String(state.minStrokes)]);
  }
  if (isIntInRange(state.maxStrokes, 1, 64)) {
    entries.push(["maxStrokes", String(state.maxStrokes)]);
  }
  if (isLexiconAllSortOption(state.sort)) {
    entries.push(["sort", state.sort]);
  }
  const explicitOrder = getExplicitLexiconAllSortOrder(state);
  if (explicitOrder !== undefined) {
    entries.push(["order", explicitOrder]);
  }

  return entries;
}

export function toLexiconEntryListParams(
  state: LexiconAllFilterState,
  locale: LocaleCode,
  cursor?: string,
  limit?: number,
): LexiconEntryListParams {
  const params: LexiconEntryListParams = { locale };

  const q = trimNonEmpty(state.q);
  if (q !== undefined) {
    params.q = q;
  }
  if (isIntInRange(state.minStrokes, 1, 64)) {
    params.minStrokes = state.minStrokes;
  }
  if (isIntInRange(state.maxStrokes, 1, 64)) {
    params.maxStrokes = state.maxStrokes;
  }
  if (isLexiconAllSortOption(state.sort)) {
    params.sort = state.sort;
  }
  const explicitOrder = getExplicitLexiconAllSortOrder(state);
  if (explicitOrder !== undefined) {
    params.order = explicitOrder;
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

export function countActiveLexiconAllFilters(state: LexiconAllFilterState): number {
  let count = 0;
  if (trimNonEmpty(state.q) !== undefined) {
    count += 1;
  }
  if (isIntInRange(state.minStrokes, 1, 64)) {
    count += 1;
  }
  if (isIntInRange(state.maxStrokes, 1, 64)) {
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

/** Converts a LexiconScope into the canonical `kind` query param value (omitted for `"all"`). */
export function toLexiconKindParam(scope: LexiconScope): LexiconKindParam | undefined {
  switch (scope) {
    case "kanji":
      return "kanji";
    case "radicals":
      return "radical";
    case "vocab":
      return "vocab";
    default:
      return undefined;
  }
}

function parseKindValue(raw: string | undefined): LexiconScope {
  switch (trimNonEmpty(raw)?.toLowerCase()) {
    case "kanji":
      return "kanji";
    case "radical":
      return "radicals";
    case "vocab":
      return "vocab";
    default:
      return "all";
  }
}

/**
 * Resolves the active LexiconScope from either a raw `kind` string or URL query entries.
 * Only canonical `kind=kanji` and `kind=radical` map to sub-scopes; missing or unknown values resolve to `"all"`.
 */
export function parseLexiconScope(
  input: string | null | undefined | Iterable<readonly [string, string]>,
): LexiconScope {
  if (input == null) {
    return "all";
  }
  if (typeof input === "string") {
    return parseKindValue(input);
  }
  let resolved: LexiconScope = "all";
  for (const [key, rawValue] of input) {
    if (key === "kind") {
      resolved = parseKindValue(rawValue);
    }
  }
  return resolved;
}

/**
 * Builds `/lexicon` query entries with canonical `kind` first for `kanji` / `radicals`,
 * omitting `kind` for `"all"` and stripping any existing `kind` entries from `entries`.
 */
export function buildLexiconSearchEntries(
  scope: LexiconScope,
  entries: Iterable<readonly [string, string]> = [],
): Array<[string, string]> {
  const result: Array<[string, string]> = [];
  const kind = toLexiconKindParam(scope);
  if (kind !== undefined) {
    result.push(["kind", kind]);
  }
  for (const [key, value] of entries) {
    if (key !== "kind") {
      result.push([key, value]);
    }
  }
  return result;
}

/** Formats a canonical `/lexicon` URL path with optional query entries for the given scope. */
export function buildLexiconPath(
  scope: LexiconScope,
  entries: Iterable<readonly [string, string]> = [],
): string {
  const searchEntries = buildLexiconSearchEntries(scope, entries);
  if (searchEntries.length === 0) {
    return "/lexicon";
  }
  const search = searchEntries
    .map(([key, value]) => `${encodeURIComponent(key)}=${encodeURIComponent(value)}`)
    .join("&");
  return `/lexicon?${search}`;
}

function resolveScopeSwitchFilters(
  currentScope: LexiconScope,
  entries: Iterable<readonly [string, string]>,
): { q?: string; minStrokes?: number; maxStrokes?: number; singleStroke?: number } {
  let q: string | undefined;
  let strokes: number | undefined;
  let minStrokes: number | undefined;
  let maxStrokes: number | undefined;

  for (const [key, rawValue] of entries) {
    switch (key) {
      case "q": {
        const trimmed = trimNonEmpty(rawValue);
        if (trimmed !== undefined) {
          q = trimmed;
        }
        break;
      }
      case "strokes":
        strokes = parseIntInRange(rawValue, 1, 64);
        break;
      case "minStrokes":
        minStrokes = parseIntInRange(rawValue, 1, 64);
        break;
      case "maxStrokes":
        maxStrokes = parseIntInRange(rawValue, 1, 64);
        break;
      default:
        break;
    }
  }

  if (currentScope === "radicals") {
    return {
      q,
      minStrokes: strokes,
      maxStrokes: strokes,
      singleStroke: strokes,
    };
  }

  const effectiveMin = minStrokes ?? (currentScope === "all" ? strokes : undefined);
  const effectiveMax = maxStrokes ?? (currentScope === "all" ? strokes : undefined);
  const singleStroke =
    effectiveMin !== undefined && effectiveMax !== undefined && effectiveMin === effectiveMax
      ? effectiveMin
      : undefined;

  return {
    q,
    minStrokes: effectiveMin,
    maxStrokes: effectiveMax,
    singleStroke,
  };
}

import { serializeVocabFilters, type VocabFilterState } from "./vocab.js";

/** Builds the target `/lexicon` path when switching scope, preserving `q` and compatible stroke filters. */
export function buildLexiconScopeSwitchPath(
  currentScope: LexiconScope,
  nextScope: LexiconScope,
  entries: Iterable<readonly [string, string]>,
): string {
  const { q, minStrokes, maxStrokes, singleStroke } = resolveScopeSwitchFilters(
    currentScope,
    entries,
  );
  if (nextScope === "kanji") {
    return buildLexiconPath(
      "kanji",
      serializeKanjiFilters({
        q,
        minStrokes,
        maxStrokes,
      }),
    );
  }
  if (nextScope === "radicals") {
    return buildLexiconPath(
      "radicals",
      serializeRadicalFilters({
        q,
        strokes: singleStroke,
      }),
    );
  }
  if (nextScope === "vocab") {
    return buildLexiconPath(
      "vocab",
      serializeVocabFilters({
        q,
      }),
    );
  }
  return buildLexiconPath(
    "all",
    serializeLexiconAllFilters({
      q,
      minStrokes,
      maxStrokes,
    }),
  );
}

/** Reports whether `value` is a valid `LexiconViewMode` (`"rows"` or `"grid"`). */
export function isLexiconViewMode(value: string | null | undefined): value is LexiconViewMode {
  return value != null && (LEXICON_VIEW_MODES as readonly string[]).includes(value);
}

/** Validates that a URL uses an explicit `http:` or `https:` scheme with a non-empty host. */
export function isSafeHttpUrl(raw: string): boolean {
  const trimmed = raw.trim();
  if (!trimmed) {
    return false;
  }
  for (let i = 0; i < trimmed.length; i++) {
    const code = trimmed.charCodeAt(i);
    if (code <= 0x1f || code === 0x7f) {
      return false;
    }
  }
  const lower = trimmed.toLowerCase();
  if (!lower.startsWith("https://") && !lower.startsWith("http://")) {
    return false;
  }
  const afterScheme = trimmed.slice(lower.startsWith("https://") ? 8 : 7);
  const authorityEnd = afterScheme.search(/[/?#]/);
  const authority = authorityEnd === -1 ? afterScheme : afterScheme.slice(0, authorityEnd);
  if (!authority || /\s/.test(authority)) {
    return false;
  }
  const host = authority.includes("@")
    ? authority.slice(authority.lastIndexOf("@") + 1)
    : authority;
  return host.length > 0 && !host.startsWith(":");
}

/** Returns the display glyph for a radical, falling back to its slug when `character` is empty. */
export function formatRadicalDisplayGlyph(
  character: string | null | undefined,
  slug: string,
): string {
  return character || slug;
}

/** Formats a radical label for filter pills (`character (name)` or `name` when glyphless). */
export function formatRadicalLabel(character: string | null | undefined, name: string): string {
  return character ? `${character} (${name})` : name;
}

/** Formats a compact stroke-range badge label (e.g. `"4"`, `"4–12"`, `"4+"`, `"≤12"`). */
export function formatStrokeBadge(
  minStrokes: number | undefined,
  maxStrokes: number | undefined,
): string | undefined {
  if (minStrokes === undefined && maxStrokes === undefined) {
    return undefined;
  }
  if (minStrokes !== undefined && maxStrokes !== undefined) {
    return minStrokes === maxStrokes ? String(minStrokes) : `${minStrokes}–${maxStrokes}`;
  }
  if (minStrokes !== undefined) {
    return `${minStrokes}+`;
  }
  return `≤${maxStrokes}`;
}

const POSITION_ICON_MAP: Record<string, IconName> = {
  hen: "position-hen",
  tsukuri: "position-tsukuri",
  kanmuri: "position-kanmuri",
  ashi: "position-ashi",
  tare: "position-tare",
  nyou: "position-nyou",
  kamae: "position-kamae",
  inside: "position-inside",
  standalone: "position-standalone",
};

/** Maps a radical/component structural position code to its `@momiji/icons` `IconName`. */
export function getPositionIconName(position: string): IconName | undefined {
  return POSITION_ICON_MAP[position];
}

const RIKUSHO_ICON_MAP: Record<RikushoType, IconName> = {
  pictograph: "rikusho-pictograph",
  ideograph: "rikusho-ideograph",
  compound_ideograph: "rikusho-compound",
  phono_semantic: "rikusho-phonetic",
  derivative: "rikusho-derivative",
  borrowing: "rikusho-borrowing",
};

/** Maps a Rikusho kanji composition type to its `@momiji/icons` `IconName`. */
export function getRikushoIconName(type: RikushoType): IconName {
  return RIKUSHO_ICON_MAP[type];
}

/** Formats compact primary meaning and on/kun reading preview strings for a kanji index row or tile. */
export function buildKanjiPreviewCopy(
  meanings: readonly KanjiMeaning[],
  readings: readonly KanjiReading[],
  fallbackText: string,
): {
  meaningText: string;
  readingsText: string;
} {
  const { primary, secondary } = splitKanjiMeanings(meanings);
  const meaningList = primary.length > 0 ? primary : secondary;
  const meaningText = meaningList.map((m) => m.text).join(", ") || fallbackText;
  const grouped = groupKanjiReadings(readings);
  const onPreview = grouped.on
    .slice(0, 2)
    .map((r) => formatReadingDisplay(r))
    .join(" · ");
  const kunPreview = grouped.kun
    .slice(0, 2)
    .map((r) => formatReadingDisplay(r))
    .join(" · ");
  const readingsText = [onPreview, kunPreview].filter(Boolean).join(" / ");
  return { meaningText, readingsText };
}

/** Appends a syntax snippet cleanly to an existing search query without duplicating trailing tokens. */
export function appendSearchSnippet(currentQuery: string, snippet: string): string {
  const trimmed = currentQuery.trim();
  const cleanSnippet = snippet.trim();
  if (!cleanSnippet) {
    return trimmed;
  }
  if (!trimmed) {
    return cleanSnippet;
  }
  if (trimmed === cleanSnippet || trimmed.endsWith(` ${cleanSnippet}`)) {
    return trimmed;
  }
  return `${trimmed} ${cleanSnippet}`;
}

/** TanStack Query key factory for lexicon, attributions, home ledger, and spotlight queries. */
export const lexiconKeys = {
  all: ["lexicon"] as const,
  entries: (locale: LocaleCode, filters: LexiconAllFilterState) =>
    ["lexicon", "entries", locale, filters] as const,
  spotlightEntries: (locale: LocaleCode, q: string, initialLimit: number) =>
    ["spotlight", "entries", locale, q, initialLimit] as const,
  attributions: () => ["lexicon", "attributions"] as const,
  homeLedger: (kind: "kanji" | "radicals") => ["home", "ledger", kind] as const,
  kanjiList: (locale: LocaleCode, filters: KanjiFilterState) =>
    ["kanji", "list", locale, filters] as const,
  kanjiDetail: (kanjiId: string | undefined, locale: LocaleCode) =>
    ["kanji", "detail", kanjiId, locale] as const,
  usedInPreview: (kanjiId: string | undefined, locale: LocaleCode) =>
    ["kanji", "usedInPreview", kanjiId, locale] as const,
  usedInVocabPreview: (kanjiId: string | undefined, locale: LocaleCode) =>
    ["kanji", "usedInVocabPreview", kanjiId, locale] as const,
  vocabList: (locale: LocaleCode, filters: VocabFilterState) =>
    ["vocab", "list", locale, filters] as const,
  vocabDetail: (vocabId: string | undefined, locale: LocaleCode) =>
    ["vocab", "detail", vocabId, locale] as const,
  radicalList: (locale: LocaleCode, filters: RadicalFilterState) =>
    ["radicals", "list", locale, filters] as const,
  radicalDetail: (radicalId: string | undefined, locale: LocaleCode) =>
    ["radicals", "detail", radicalId, locale] as const,
  radicalCanonical: (canonicalRadicalId: string | null | undefined, locale: LocaleCode) =>
    ["radicals", "canonicalDetail", canonicalRadicalId, locale] as const,
  radicalUsedIn: (radicalId: string | undefined, locale: LocaleCode) =>
    ["radicals", "usedInKanji", radicalId, locale] as const,
  crossFilterLabel: (kind: CrossFilterKind, id: string | undefined, locale: LocaleCode) =>
    ["lexicon", "crossFilterLabel", kind, id, locale] as const,
} as const;

export * from "./kanjiDetailDerivations.js";
export * from "./vocab.js";
