import type {
  LexiconEntryListItem,
  LexiconKanjiListItem,
  LexiconRadicalListItem,
  LexiconVocabListItem,
  VocabListItem,
  VocabListParams,
} from "../api/client.js";
import type { LocaleCode } from "../i18n/index.js";
import {
  JLPT_LEVELS,
  type JlptLevel,
  type LexiconSortOrder,
  parseIntInRange,
  SORT_ORDER_OPTIONS,
} from "./index.js";

export const VOCAB_POS_CATEGORIES = [
  "noun",
  "verb",
  "i_adjective",
  "na_adjective",
  "adverb",
  "particle",
  "conjunction",
  "interjection",
  "expression",
  "counter",
  "pronoun",
  "prefix",
  "suffix",
  "auxiliary",
] as const;

export type VocabPOSCategory = (typeof VOCAB_POS_CATEGORIES)[number];

export const VOCAB_SORT_OPTIONS = ["relevance", "frequency", "jlpt", "id"] as const;
export type VocabSortOption = (typeof VOCAB_SORT_OPTIONS)[number];

export interface VocabFilterState {
  q?: string;
  /** Defaults to `true` in UI (common vocabulary first); omitted/false searches all JMdict entries. */
  commonOnly?: boolean;
  pos?: readonly VocabPOSCategory[];
  jlpt?: readonly JlptLevel[];
  kanjiId?: string;
  sort?: VocabSortOption;
  order?: LexiconSortOrder;
}

const VOCAB_POS_SET: ReadonlySet<string> = new Set(VOCAB_POS_CATEGORIES);
const VOCAB_SORT_SET: ReadonlySet<string> = new Set(VOCAB_SORT_OPTIONS);
const SORT_ORDER_SET: ReadonlySet<string> = new Set(SORT_ORDER_OPTIONS);

function trimNonEmpty(raw: string | undefined): string | undefined {
  if (raw === undefined) {
    return undefined;
  }
  const trimmed = raw.trim();
  return trimmed.length > 0 ? trimmed : undefined;
}

export function isVocabItem(item: LexiconEntryListItem): item is LexiconVocabListItem {
  return item.kind === "vocab";
}

export function isKanjiItem(item: LexiconEntryListItem): item is LexiconKanjiListItem {
  return item.kind === "kanji";
}

export function isRadicalItem(item: LexiconEntryListItem): item is LexiconRadicalListItem {
  return item.kind === "radical";
}

/**
 * Maps a canonical JMdict part-of-speech code to Momiji's coarse filter category.
 * Mirrors `internal/search/pos.go` so list chips and filter params stay aligned.
 */
export function mapVocabPOSCodeToCategory(code: string): VocabPOSCategory | undefined {
  const c = code.trim().toLowerCase();
  if (!c) {
    return undefined;
  }
  if (c === "pn") {
    return "pronoun";
  }
  if (c === "n" || c === "n-pref" || c === "n-suf" || c === "n-t" || c === "n-pr") {
    return "noun";
  }
  if (c === "aux-v" || c === "aux") {
    return "auxiliary";
  }
  if (
    c === "v1" ||
    c === "v1-s" ||
    c.startsWith("v5") ||
    c.startsWith("vs") ||
    c === "vk" ||
    c === "vz" ||
    c === "vi" ||
    c === "vt" ||
    c === "v-unspec" ||
    c.startsWith("v2") ||
    c.startsWith("v4")
  ) {
    return "verb";
  }
  if (c === "adj-i" || c === "adj-ix" || c === "adj-kari" || c === "adj-ku" || c === "adj-shiku") {
    return "i_adjective";
  }
  if (
    c === "adj-na" ||
    c === "adj-no" ||
    c === "adj-pn" ||
    c === "adj-t" ||
    c === "adj-f" ||
    c === "adj-nari" ||
    c === "aux-adj"
  ) {
    return "na_adjective";
  }
  if (c === "adv" || c === "adv-to" || c === "n-adv") {
    return "adverb";
  }
  if (c === "conj") {
    return "conjunction";
  }
  if (c === "prt" || c === "cop") {
    return "particle";
  }
  if (c === "int") {
    return "interjection";
  }
  if (c === "exp") {
    return "expression";
  }
  if (c === "ctr" || c === "num") {
    return "counter";
  }
  if (c === "pref") {
    return "prefix";
  }
  if (c === "suf") {
    return "suffix";
  }
  return undefined;
}

/** Deduplicates JMdict POS codes into at most 2 concise coarse categories for list rows. */
export function formatVocabListPOS(codes: readonly string[], max = 2): VocabPOSCategory[] {
  const seen = new Set<VocabPOSCategory>();
  const out: VocabPOSCategory[] = [];
  for (const code of codes) {
    // Skip transitivity markers on list rows so verb rows show "Verb" cleanly.
    if (code === "vt" || code === "vi") {
      continue;
    }
    const cat = mapVocabPOSCodeToCategory(code);
    if (!cat || seen.has(cat)) {
      continue;
    }
    seen.add(cat);
    out.push(cat);
    if (out.length >= max) {
      break;
    }
  }
  return out;
}

/**
 * Maps canonical JMdict POS codes to approachable i18n keys under `lexicon:vocab.pos_code.*`.
 * Unlisted rare codes fall back to `vocab.pos_category.<category>`.
 */
export const VOCAB_POS_LABEL_KEYS: Readonly<Record<string, string>> = {
  n: "n",
  "n-adv": "n_adv",
  "n-pref": "n_pref",
  "n-suf": "n_suf",
  "n-t": "n_t",
  pn: "pn",
  v1: "v1",
  "v1-s": "v1",
  v5r: "v5",
  v5u: "v5",
  v5k: "v5",
  "v5k-s": "v5",
  v5g: "v5",
  v5s: "v5",
  v5t: "v5",
  v5n: "v5",
  v5b: "v5",
  v5m: "v5",
  "v5r-i": "v5",
  "v5u-s": "v5",
  v5uru: "v5",
  vs: "vs",
  "vs-s": "vs",
  "vs-i": "vs",
  vk: "vk",
  vz: "v1",
  vt: "vt",
  vi: "vi",
  "aux-v": "aux_v",
  "adj-i": "adj_i",
  "adj-ix": "adj_i",
  "adj-na": "adj_na",
  "adj-no": "adj_no",
  "adj-pn": "adj_pn",
  "adj-f": "adj_f",
  "adj-t": "adj_t",
  "aux-adj": "aux_adj",
  adv: "adv",
  "adv-to": "adv_to",
  prt: "prt",
  conj: "conj",
  cop: "cop",
  exp: "exp",
  int: "int",
  ctr: "ctr",
  num: "num",
  pref: "pref",
  suf: "suf",
  aux: "aux",
};

export function getVocabPOSCodeI18nKey(code: string): {
  type: "code" | "category";
  key: string;
} | null {
  const normalized = code.trim().toLowerCase();
  const mapped = VOCAB_POS_LABEL_KEYS[normalized];
  if (mapped) {
    return { type: "code", key: `vocab.pos_code.${mapped}` };
  }
  const cat = mapVocabPOSCodeToCategory(normalized);
  if (cat) {
    return {
      type: "category",
      key: `vocab.pos_category.${cat}`,
    };
  }
  return null;
}

export interface VocabPreviewCopy {
  displayForm: string;
  /** Empty when `displayForm === primaryReading` so kana-first words never duplicate themselves. */
  readingText: string;
  /** Non-headword kanji spellings (e.g. `"美味しい"` for unified kana-first `"おいしい"`). */
  altKanjiText: string;
  glossText: string;
  posCategories: VocabPOSCategory[];
}

export function buildVocabPreviewCopy(
  item: Pick<
    VocabListItem,
    "displayForm" | "primaryReading" | "usuallyKana" | "kanjiForms" | "primaryGlosses" | "pos"
  >,
): VocabPreviewCopy {
  const displayForm = item.displayForm.trim();
  const primaryReading = item.primaryReading.trim();
  const readingText =
    primaryReading.length > 0 && primaryReading !== displayForm ? primaryReading : "";

  const altKanjiForms = (item.kanjiForms ?? []).filter(
    (form) =>
      form.trim().length > 0 && form.trim() !== displayForm && form.trim() !== primaryReading,
  );
  // Show alternate kanji inline on kana-first words so searching the kanji spelling confirms the match.
  const altKanjiText =
    item.usuallyKana || displayForm === primaryReading ? altKanjiForms.slice(0, 2).join(" · ") : "";

  const glossText = (item.primaryGlosses ?? []).filter(Boolean).join("; ") || displayForm;
  const posCategories = formatVocabListPOS(item.pos ?? [], 2);

  return {
    displayForm,
    readingText,
    altKanjiText,
    glossText,
    posCategories,
  };
}

export function parseVocabFilters(entries: Iterable<readonly [string, string]>): VocabFilterState {
  const state: VocabFilterState = {};
  const posList: VocabPOSCategory[] = [];
  const jlptList: JlptLevel[] = [];

  for (const [key, rawValue] of entries) {
    switch (key) {
      case "q": {
        const value = trimNonEmpty(rawValue);
        if (value !== undefined) {
          state.q = value;
        }
        break;
      }
      case "commonOnly": {
        const v = rawValue.trim().toLowerCase();
        if (v === "false" || v === "0") {
          state.commonOnly = false;
        } else if (v === "true" || v === "1") {
          state.commonOnly = true;
        }
        break;
      }
      case "pos": {
        for (const token of rawValue.split(",")) {
          const cat = token.trim().toLowerCase();
          if (VOCAB_POS_SET.has(cat) && !posList.includes(cat as VocabPOSCategory)) {
            posList.push(cat as VocabPOSCategory);
          }
        }
        break;
      }
      case "jlpt": {
        for (const token of rawValue.split(",")) {
          const level = parseIntInRange(token, 1, 5);
          if (
            level !== undefined &&
            (JLPT_LEVELS as readonly number[]).includes(level) &&
            !jlptList.includes(level as JlptLevel)
          ) {
            jlptList.push(level as JlptLevel);
          }
        }
        break;
      }
      case "kanjiId": {
        const value = trimNonEmpty(rawValue);
        if (value !== undefined) {
          state.kanjiId = value;
        }
        break;
      }
      case "sort": {
        const v = rawValue.trim().toLowerCase();
        if (VOCAB_SORT_SET.has(v)) {
          state.sort = v as VocabSortOption;
        }
        break;
      }
      case "order": {
        const v = rawValue.trim().toLowerCase();
        if (SORT_ORDER_SET.has(v)) {
          state.order = v as LexiconSortOrder;
        }
        break;
      }
      default:
        break;
    }
  }

  if (posList.length > 0) {
    state.pos = posList;
  }
  if (jlptList.length > 0) {
    state.jlpt = jlptList;
  }
  return state;
}

export function serializeVocabFilters(state: VocabFilterState): Array<[string, string]> {
  const entries: Array<[string, string]> = [];
  const q = trimNonEmpty(state.q);
  if (q !== undefined) {
    entries.push(["q", q]);
  }
  if (state.commonOnly === false) {
    entries.push(["commonOnly", "false"]);
  }
  if (state.pos && state.pos.length > 0) {
    for (const cat of state.pos) {
      entries.push(["pos", cat]);
    }
  }
  if (state.jlpt && state.jlpt.length > 0) {
    for (const lvl of state.jlpt) {
      entries.push(["jlpt", String(lvl)]);
    }
  }
  const kanjiId = trimNonEmpty(state.kanjiId);
  if (kanjiId !== undefined) {
    entries.push(["kanjiId", kanjiId]);
  }
  if (state.sort && state.sort !== "frequency") {
    entries.push(["sort", state.sort]);
  }
  if (state.order) {
    entries.push(["order", state.order]);
  }
  return entries;
}

export function toVocabListParams(
  state: VocabFilterState,
  locale: LocaleCode,
  cursor?: string,
  limit?: number,
): VocabListParams {
  const params: VocabListParams = { locale };
  const q = trimNonEmpty(state.q);
  if (q !== undefined) {
    params.q = q;
  }
  if (state.commonOnly !== false) {
    params.commonOnly = true;
  }
  if (state.pos && state.pos.length > 0) {
    params.pos = [...state.pos];
  }
  if (state.jlpt && state.jlpt.length > 0) {
    params.jlpt = [...state.jlpt];
  }
  const kanjiId = trimNonEmpty(state.kanjiId);
  if (kanjiId !== undefined) {
    params.kanjiId = kanjiId;
  }
  if (state.sort) {
    params.sort = state.sort;
  }
  if (state.order) {
    params.order = state.order;
  }
  if (cursor) {
    params.cursor = cursor;
  }
  if (limit !== undefined && Number.isInteger(limit) && limit > 0) {
    params.limit = limit;
  }
  return params;
}

export function countActiveVocabFilters(state: VocabFilterState): number {
  let count = 0;
  if (trimNonEmpty(state.q)) {
    count++;
  }
  if (state.commonOnly === false) {
    count++;
  }
  if (state.pos && state.pos.length > 0) {
    count++;
  }
  if (state.jlpt && state.jlpt.length > 0) {
    count++;
  }
  if (trimNonEmpty(state.kanjiId)) {
    count++;
  }
  return count;
}

/** Resolves the effective sort field, matching backend default (`relevance` when querying, else `frequency`). */
export function getEffectiveVocabSort(state: VocabFilterState): VocabSortOption {
  if (state.sort) {
    return state.sort;
  }
  return trimNonEmpty(state.q) ? "relevance" : "frequency";
}

/** Returns the default sort direction for a vocab sort field (`undefined` for `relevance`). */
export function getDefaultVocabSortOrder(sort: VocabSortOption): LexiconSortOrder | undefined {
  switch (sort) {
    case "relevance":
      return undefined;
    case "jlpt":
      return "desc";
    case "frequency":
    case "id":
      return "asc";
  }
}

/** Resolves the effective sort direction for a vocab filter state (`undefined` for `relevance`). */
export function getEffectiveVocabSortOrder(state: VocabFilterState): LexiconSortOrder | undefined {
  const effectiveSort = getEffectiveVocabSort(state);
  if (effectiveSort === "relevance") {
    return undefined;
  }
  return state.order ?? getDefaultVocabSortOrder(effectiveSort);
}
