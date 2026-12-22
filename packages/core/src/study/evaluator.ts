import type {
  KanjiMeaningCardDTO,
  KanjiReadingCardDTO,
  MeaningItemDTO,
  RadicalNamingCardDTO,
  ReadingItemDTO,
  StudyCardDTO,
  StudyCardOutcome,
  StudyMeaningStrictness,
  StudyOkuriganaMode,
  StudyReadingStrictness,
  StudySessionProgressDTO,
  StudySessionSettingsDTO,
  VocabMeaningCardDTO,
  VocabReadingCardDTO,
} from "../api/client.js";
import { finalizeKanaInput, type KanaInputMode } from "../kana/index.js";

export type MeaningCardDTO = RadicalNamingCardDTO | KanjiMeaningCardDTO | VocabMeaningCardDTO;
export type ReadingCardDTO = KanjiReadingCardDTO | VocabReadingCardDTO;

export interface WritingCompletionEvaluationInput {
  readonly totalMisses: number;
  readonly assisted: boolean;
}

export type StudyGuardCode =
  | "empty_input"
  | "duplicate_entry"
  | "wrong_script_katakana"
  | "wrong_script_hiragana"
  | "missing_okurigana_dot"
  | "invalid_vocab_kana";

export interface StudyGuardResult {
  readonly status: "guard";
  readonly guard: {
    readonly code: StudyGuardCode;
    readonly index: number;
  };
}

export interface StudyDiffItem {
  readonly text: string;
  readonly status: "hit" | "wrong" | "missing";
  readonly closeMatch?: boolean;
}

export interface StudyGradedResult {
  readonly status: "graded";
  readonly outcome: Exclude<StudyCardOutcome, "dont_know">;
  readonly closeMatch: boolean;
  readonly normalizedEntries: readonly string[];
  readonly diff?: readonly StudyDiffItem[];
}

export type StudyEvaluationResult = StudyGuardResult | StudyGradedResult;

export interface MeaningTarget {
  readonly text: string;
  readonly normalized: string;
  readonly acceptedNormalized: readonly string[];
  readonly isPrimary: boolean;
  readonly source: MeaningItemDTO["source"] | "user";
}

const MEANING_PUNCTUATION_RE = /[.,!?;:'"()[\]{}/\\–—-]/g;
const PAREN_GROUP_RE = /\([^()]*\)/g;
const HIRAGANA_RE = /[\u3041-\u3096\u309D-\u309F]/;
const KATAKANA_RE = /[\u30A1-\u30FA\u30FD-\u30FF]/;
const ASCII_LATIN_RE = /[A-Za-z]/;
const VALID_VOCAB_KANA_RE = /^[\u3041-\u3096\u3099-\u309F\u30A1-\u30FA\u30FB-\u30FF]+$/;
const OKURIGANA_DOT_VARIANT_RE = /[・．･]/g;
const MIN_TYPO_LENGTH = 5;
const MAX_TYPO_DISTANCE = 1;

/**
 * Normalizes a meaning string for comparison:
 * NFKC, lowercase, strip punctuation (`[.,!?;:'"()[\]{}/\\–—-]`), collapse whitespace, and trim.
 */
export function normalizeMeaning(raw: string): string {
  return raw
    .normalize("NFKC")
    .toLowerCase()
    .replace(MEANING_PUNCTUATION_RE, "")
    .replace(/\s+/g, " ")
    .trim();
}

/**
 * Computes exact Levenshtein edit distance between two strings using O(min(a, b)) memory.
 */
export function levenshteinDistance(a: string, b: string): number {
  const left = Array.from(a);
  const right = Array.from(b);
  if (left.length === 0) {
    return right.length;
  }
  if (right.length === 0) {
    return left.length;
  }

  // Ensure `short` is the shorter array to bound DP row memory.
  const [short, long] = left.length <= right.length ? [left, right] : [right, left];
  let prev = new Array<number>(short.length + 1);
  let curr = new Array<number>(short.length + 1);

  for (let j = 0; j <= short.length; j++) {
    prev[j] = j;
  }

  for (let i = 1; i <= long.length; i++) {
    curr[0] = i;
    const longChar = long[i - 1];
    for (let j = 1; j <= short.length; j++) {
      const cost = longChar === short[j - 1] ? 0 : 1;
      const deletion = (prev[j] ?? 0) + 1;
      const insertion = (curr[j - 1] ?? 0) + 1;
      const substitution = (prev[j - 1] ?? 0) + cost;
      curr[j] = Math.min(deletion, insertion, substitution);
    }
    const tmp = prev;
    prev = curr;
    curr = tmp;
  }

  return prev[short.length] ?? 0;
}

function countCodePoints(text: string): number {
  let count = 0;
  for (let i = 0; i < text.length; ) {
    const cp = text.codePointAt(i);
    if (cp === undefined) {
      break;
    }
    i += cp > 0xffff ? 2 : 1;
    count += 1;
  }
  return count;
}

function nextCodePoint(text: string, index: number): { cp: number; next: number } | null {
  if (index >= text.length) {
    return null;
  }
  const cp = text.codePointAt(index);
  if (cp === undefined) {
    return null;
  }
  return { cp, next: index + (cp > 0xffff ? 2 : 1) };
}

function isWithinEditDistanceOne(a: string, b: string, lenA: number, lenB: number): boolean {
  let i = 0;
  let j = 0;
  let edits = 0;
  while (i < a.length && j < b.length) {
    const ca = nextCodePoint(a, i);
    const cb = nextCodePoint(b, j);
    if (!ca || !cb) {
      break;
    }
    if (ca.cp === cb.cp) {
      i = ca.next;
      j = cb.next;
      continue;
    }
    edits += 1;
    if (edits > MAX_TYPO_DISTANCE) {
      return false;
    }
    if (lenA === lenB) {
      i = ca.next;
      j = cb.next;
    } else if (lenA > lenB) {
      i = ca.next;
    } else {
      j = cb.next;
    }
  }
  if (i < a.length || j < b.length) {
    edits += 1;
  }
  return edits <= MAX_TYPO_DISTANCE;
}

function isCloseMeaningMatch(input: string, target: string): boolean {
  // UTF-16 length pre-guard avoids scanning when lengths already differ by > 2 code units.
  if (Math.abs(input.length - target.length) > MAX_TYPO_DISTANCE * 2) {
    return false;
  }
  const inputLen = countCodePoints(input);
  const targetLen = countCodePoints(target);
  if (inputLen < MIN_TYPO_LENGTH || targetLen < MIN_TYPO_LENGTH) {
    return false;
  }
  if (Math.abs(inputLen - targetLen) > MAX_TYPO_DISTANCE) {
    return false;
  }
  return isWithinEditDistanceOne(input, target, inputLen, targetLen);
}

function stripParentheticals(raw: string): string {
  const nfkc = raw.normalize("NFKC");
  if (!nfkc.includes("(")) {
    return nfkc;
  }
  let current = nfkc;
  while (true) {
    const next = current.replace(PAREN_GROUP_RE, " ");
    if (next === current) {
      return current;
    }
    current = next;
  }
}

function buildMeaningTarget(
  rawText: string,
  isPrimary: boolean,
  source: MeaningTarget["source"],
): MeaningTarget | null {
  const text = rawText.trim();
  const normalized = normalizeMeaning(text);
  if (!normalized) {
    return null;
  }
  const stripped = normalizeMeaning(stripParentheticals(text));
  const acceptedNormalized =
    stripped && stripped !== normalized ? [normalized, stripped] : [normalized];
  return {
    text,
    normalized,
    acceptedNormalized,
    isPrimary,
    source,
  };
}

function deduplicateMeanings(items: readonly MeaningItemDTO[]): MeaningTarget[] {
  const seen = new Set<string>();
  const out: MeaningTarget[] = [];
  for (const item of items) {
    const target = buildMeaningTarget(item.text, item.isPrimary, item.source);
    if (!target || seen.has(target.normalized)) {
      continue;
    }
    seen.add(target.normalized);
    out.push(target);
  }
  return out;
}

/**
 * Returns required meaning targets for `all_shown` / `all_hidden` modes:
 * unique normalized `source === "base"` meanings, falling back to all meanings when none are `base`.
 */
export function getRequiredMeaningTargets(meanings: readonly MeaningItemDTO[]): MeaningTarget[] {
  const baseItems = meanings.filter((item) => item.source === "base");
  const sourceItems = baseItems.length > 0 ? baseItems : meanings;
  return deduplicateMeanings(sourceItems);
}

function splitMeaningPools(
  meanings: readonly MeaningItemDTO[],
  userSynonyms: readonly string[] = [],
): {
  required: MeaningTarget[];
  optionalSynonyms: MeaningTarget[];
} {
  const baseItems = meanings.filter((item) => item.source === "base");
  const required = deduplicateMeanings(baseItems.length > 0 ? baseItems : meanings);
  const seenNorms = new Set<string>();
  for (const target of required) {
    for (const norm of target.acceptedNormalized) {
      seenNorms.add(norm);
    }
  }
  const optionalSynonyms: MeaningTarget[] = [];

  if (baseItems.length > 0) {
    for (const target of deduplicateMeanings(
      meanings.filter((item) => item.source === "collection"),
    )) {
      if (seenNorms.has(target.normalized)) {
        continue;
      }
      seenNorms.add(target.normalized);
      optionalSynonyms.push(target);
    }
  }

  for (const raw of userSynonyms) {
    const target = buildMeaningTarget(raw, false, "user");
    if (!target || seenNorms.has(target.normalized)) {
      continue;
    }
    seenNorms.add(target.normalized);
    optionalSynonyms.push(target);
  }

  return { required, optionalSynonyms };
}

function matchesMeaningTarget(
  input: string,
  target: MeaningTarget,
  mode: "exact_full" | "exact" | "close",
): boolean {
  if (mode === "exact_full") {
    return input === target.normalized;
  }
  if (mode === "exact") {
    return target.acceptedNormalized.includes(input);
  }
  return target.acceptedNormalized.some((candidate) => isCloseMeaningMatch(input, candidate));
}

function findMeaningMatchIndex(
  input: string,
  targets: readonly MeaningTarget[],
  consumed: ReadonlySet<number>,
  mode: "exact_full" | "exact" | "close",
): number {
  for (let i = 0; i < targets.length; i++) {
    if (consumed.has(i)) {
      continue;
    }
    const target = targets[i];
    if (!target) {
      continue;
    }
    if (matchesMeaningTarget(input, target, mode)) {
      return i;
    }
  }
  return -1;
}

/**
 * Evaluates a `radical_naming`, `kanji_meaning`, or `vocab_meaning` card submission according to `strictness`.
 */
export function evaluateMeaningAnswer(
  card: MeaningCardDTO,
  rawEntries: readonly string[],
  strictness: StudyMeaningStrictness,
): StudyEvaluationResult {
  const { required, optionalSynonyms } = splitMeaningPools(
    card.payload.meanings,
    card.payload.userSynonyms,
  );

  if (strictness === "any_one") {
    const raw = rawEntries[0] ?? "";
    const normalized = normalizeMeaning(raw);
    if (!normalized) {
      return { status: "guard", guard: { code: "empty_input", index: 0 } };
    }
    const allTargets = [...required, ...optionalSynonyms];
    const exactIdx = findMeaningMatchIndex(normalized, allTargets, new Set(), "exact");
    if (exactIdx !== -1) {
      return {
        status: "graded",
        outcome: "correct",
        closeMatch: false,
        normalizedEntries: [normalized],
      };
    }
    const closeIdx = findMeaningMatchIndex(normalized, allTargets, new Set(), "close");
    if (closeIdx !== -1) {
      return {
        status: "graded",
        outcome: "correct",
        closeMatch: true,
        normalizedEntries: [normalized],
      };
    }
    return {
      status: "graded",
      outcome: "incorrect",
      closeMatch: false,
      normalizedEntries: [normalized],
    };
  }

  if (strictness === "all_shown") {
    const slotCount = required.length;
    const normalizedSlots: string[] = [];
    const displaySlots: string[] = [];
    for (let i = 0; i < slotCount; i++) {
      const raw = rawEntries[i] ?? "";
      const norm = normalizeMeaning(raw);
      if (!norm) {
        return { status: "guard", guard: { code: "empty_input", index: i } };
      }
      normalizedSlots.push(norm);
      displaySlots.push(raw.trim());
    }

    const seen = new Set<string>();
    for (let i = 0; i < normalizedSlots.length; i++) {
      const norm = normalizedSlots[i];
      if (!norm) {
        continue;
      }
      if (seen.has(norm)) {
        return { status: "guard", guard: { code: "duplicate_entry", index: i } };
      }
      seen.add(norm);
    }

    return gradeMultiMeaningEntries(
      displaySlots,
      normalizedSlots,
      required,
      optionalSynonyms,
      "all_shown",
    );
  }

  // all_hidden (Hard): open chip list, graded strictly on submit.
  const displayEntries: string[] = [];
  const normalizedEntries: string[] = [];
  for (const raw of rawEntries) {
    const norm = normalizeMeaning(raw);
    if (!norm) {
      continue;
    }
    displayEntries.push(raw.trim());
    normalizedEntries.push(norm);
  }
  if (normalizedEntries.length === 0) {
    return { status: "guard", guard: { code: "empty_input", index: 0 } };
  }

  const seen = new Set<string>();
  for (let i = 0; i < normalizedEntries.length; i++) {
    const norm = normalizedEntries[i];
    if (!norm) {
      continue;
    }
    if (seen.has(norm)) {
      return { status: "guard", guard: { code: "duplicate_entry", index: i } };
    }
    seen.add(norm);
  }

  return gradeMultiMeaningEntries(
    displayEntries,
    normalizedEntries,
    required,
    optionalSynonyms,
    "all_hidden",
  );
}

function gradeMultiMeaningEntries(
  displayEntries: readonly string[],
  normalizedEntries: readonly string[],
  required: readonly MeaningTarget[],
  optionalSynonyms: readonly MeaningTarget[],
  strictness: "all_shown" | "all_hidden",
): StudyGradedResult {
  const consumedRequired = new Set<number>();
  const consumedOptional = new Set<number>();
  const entryMatch = new Array<{ status: "hit" | "wrong"; closeMatch: boolean }>(
    normalizedEntries.length,
  ).fill({ status: "wrong", closeMatch: false });

  // Pass 1a: exact full-gloss matches before stripped-parenthetical matches so a specific
  // full gloss cannot be stolen by an earlier entry matching its stripped form.
  for (let i = 0; i < normalizedEntries.length; i++) {
    const norm = normalizedEntries[i];
    if (!norm) {
      continue;
    }
    const reqIdx = findMeaningMatchIndex(norm, required, consumedRequired, "exact_full");
    if (reqIdx !== -1) {
      consumedRequired.add(reqIdx);
      entryMatch[i] = { status: "hit", closeMatch: false };
      continue;
    }
    const optIdx = findMeaningMatchIndex(norm, optionalSynonyms, consumedOptional, "exact_full");
    if (optIdx !== -1) {
      consumedOptional.add(optIdx);
      entryMatch[i] = { status: "hit", closeMatch: false };
    }
  }

  // Pass 1b: exact matches including parenthetical-stripped variants.
  for (let i = 0; i < normalizedEntries.length; i++) {
    if (entryMatch[i]?.status === "hit") {
      continue;
    }
    const norm = normalizedEntries[i];
    if (!norm) {
      continue;
    }
    const reqIdx = findMeaningMatchIndex(norm, required, consumedRequired, "exact");
    if (reqIdx !== -1) {
      consumedRequired.add(reqIdx);
      entryMatch[i] = { status: "hit", closeMatch: false };
      continue;
    }
    const optIdx = findMeaningMatchIndex(norm, optionalSynonyms, consumedOptional, "exact");
    if (optIdx !== -1) {
      consumedOptional.add(optIdx);
      entryMatch[i] = { status: "hit", closeMatch: false };
    }
  }

  // Pass 2: fuzzy matches (distance <= 1, length >= 5) for remaining unmatched entries.
  for (let i = 0; i < normalizedEntries.length; i++) {
    if (entryMatch[i]?.status === "hit") {
      continue;
    }
    const norm = normalizedEntries[i];
    if (!norm) {
      continue;
    }
    const reqIdx = findMeaningMatchIndex(norm, required, consumedRequired, "close");
    if (reqIdx !== -1) {
      consumedRequired.add(reqIdx);
      entryMatch[i] = { status: "hit", closeMatch: true };
      continue;
    }
    const optIdx = findMeaningMatchIndex(norm, optionalSynonyms, consumedOptional, "close");
    if (optIdx !== -1) {
      consumedOptional.add(optIdx);
      entryMatch[i] = { status: "hit", closeMatch: true };
    }
  }

  const diff: StudyDiffItem[] = [];
  let hasWrong = false;
  let anyClose = false;
  for (let i = 0; i < displayEntries.length; i++) {
    const match = entryMatch[i] ?? { status: "wrong" as const, closeMatch: false };
    if (match.status === "wrong") {
      hasWrong = true;
    }
    if (match.closeMatch) {
      anyClose = true;
    }
    const item: StudyDiffItem = match.closeMatch
      ? { text: displayEntries[i] ?? "", status: match.status, closeMatch: true }
      : { text: displayEntries[i] ?? "", status: match.status };
    diff.push(item);
  }

  const hasMissing = consumedRequired.size < required.length;
  // In all_shown, optional deck/personal synonyms may validly fill any slot when no entry is wrong.
  // When wrong (or in all_hidden Hard mode), surface every unmatched required meaning as missing.
  const isCorrect = strictness === "all_shown" ? !hasWrong : !hasWrong && !hasMissing;

  if (!isCorrect) {
    for (let i = 0; i < required.length; i++) {
      if (!consumedRequired.has(i)) {
        const target = required[i];
        if (target) {
          diff.push({ text: target.text, status: "missing" });
        }
      }
    }
  }

  return {
    status: "graded",
    outcome: isCorrect ? "correct" : "incorrect",
    closeMatch: anyClose,
    normalizedEntries,
    diff,
  };
}

function isKatakanaOnlyReading(text: string): boolean {
  return KATAKANA_RE.test(text) && !HIRAGANA_RE.test(text) && !ASCII_LATIN_RE.test(text);
}

function isHiraganaOnlyReading(text: string): boolean {
  return HIRAGANA_RE.test(text) && !KATAKANA_RE.test(text) && !ASCII_LATIN_RE.test(text);
}

/**
 * Resolves the WanaKana conversion mode for a card's input field:
 * - `"katakana"` for `on` kanji readings or all-katakana vocab readings.
 * - `"hiragana"` for `kun`/`nanori` kanji readings or all-hiragana vocab readings.
 * - `"auto"` for mixed-script vocab readings (or meaning cards).
 */
export function resolveKanaInputMode(card: StudyCardDTO): KanaInputMode {
  if (card.cardType === "kanji_reading") {
    return card.payload.readingType === "on" ? "katakana" : "hiragana";
  }
  if (card.cardType === "vocab_reading") {
    const readings = card.payload.readings.map((r) => r.reading.trim()).filter(Boolean);
    if (readings.length === 0) {
      return "auto";
    }
    if (readings.every(isKatakanaOnlyReading)) {
      return "katakana";
    }
    if (readings.every(isHiraganaOnlyReading)) {
      return "hiragana";
    }
    return "auto";
  }
  return "auto";
}

function formatReadingCanonical(item: ReadingItemDTO): string {
  return item.okurigana ? `${item.reading}.${item.okurigana}` : item.reading;
}

function normalizeReadingRaw(
  raw: string,
  mode: KanaInputMode,
  normalizeOkuriganaDot: boolean,
): string {
  const prepped = raw.trim().normalize("NFKC");
  if (!prepped) {
    return "";
  }
  const dotted = normalizeOkuriganaDot ? prepped.replace(OKURIGANA_DOT_VARIANT_RE, ".") : prepped;
  return finalizeKanaInput(dotted, { mode, preserveDot: true }).trim();
}

function matchesReadingItem(
  input: string,
  item: ReadingItemDTO,
  card: ReadingCardDTO,
  allowGuidedForms: boolean,
): boolean {
  if (card.cardType === "vocab_reading") {
    return input === item.reading;
  }
  if (card.payload.readingType !== "kun") {
    return input === item.reading;
  }
  if (!item.okurigana) {
    return input === item.reading;
  }
  const dotted = `${item.reading}.${item.okurigana}`;
  if (input === dotted) {
    return true;
  }
  if (allowGuidedForms) {
    return input === item.reading || input === `${item.reading}${item.okurigana}`;
  }
  return false;
}

function hasSharedKunStem(readings: readonly ReadingItemDTO[], stem: string): boolean {
  let count = 0;
  for (const r of readings) {
    if (r.reading === stem) {
      count++;
      if (count >= 2) {
        return true;
      }
    }
  }
  return false;
}

function canPairReadings(
  entries: readonly string[],
  readings: readonly ReadingItemDTO[],
  card: ReadingCardDTO,
  allowGuidedForms: boolean,
): boolean {
  // Kuhn's augmenting-path bipartite matching: O(n^3) worst case vs O(n!) DFS.
  const matchRight = new Array<number>(readings.length).fill(-1);

  const tryAugment = (entryIdx: number, visited: boolean[]): boolean => {
    const input = entries[entryIdx];
    if (input === undefined) {
      return false;
    }
    for (let rIdx = 0; rIdx < readings.length; rIdx++) {
      if (visited[rIdx]) {
        continue;
      }
      const reading = readings[rIdx];
      if (!reading || !matchesReadingItem(input, reading, card, allowGuidedForms)) {
        continue;
      }
      visited[rIdx] = true;
      const prevOwner = matchRight[rIdx] ?? -1;
      if (prevOwner === -1 || tryAugment(prevOwner, visited)) {
        matchRight[rIdx] = entryIdx;
        return true;
      }
    }
    return false;
  };

  for (let i = 0; i < entries.length; i++) {
    const visited = new Array<boolean>(readings.length).fill(false);
    if (!tryAugment(i, visited)) {
      return false;
    }
  }
  return true;
}

/**
 * Evaluates a `kanji_reading` or `vocab_reading` card submission with exact kana matching
 * and non-penalizing input guards.
 */
export function evaluateReadingAnswer(
  card: ReadingCardDTO,
  rawEntries: readonly string[],
  strictness: StudyReadingStrictness,
  okuriganaMode: StudyOkuriganaMode,
): StudyEvaluationResult {
  const mode = resolveKanaInputMode(card);
  const isKunKanji = card.cardType === "kanji_reading" && card.payload.readingType === "kun";
  const isOnKanji = card.cardType === "kanji_reading" && card.payload.readingType === "on";
  const isNanoriKanji = card.cardType === "kanji_reading" && card.payload.readingType === "nanori";
  const requireDot = isKunKanji && (okuriganaMode === "strict" || strictness === "count_hidden");
  const allowGuidedForms = isKunKanji && !requireDot;

  const readings = card.payload.readings;
  const normalizedEntries: string[] = [];

  if (strictness === "count_shown") {
    const slotCount = readings.length;
    for (let i = 0; i < slotCount; i++) {
      const normalized = normalizeReadingRaw(rawEntries[i] ?? "", mode, isKunKanji);
      if (!normalized) {
        return { status: "guard", guard: { code: "empty_input", index: i } };
      }
      normalizedEntries.push(normalized);
    }
  } else {
    for (const raw of rawEntries) {
      const normalized = normalizeReadingRaw(raw, mode, isKunKanji);
      if (!normalized) {
        continue;
      }
      normalizedEntries.push(normalized);
    }
    if (normalizedEntries.length === 0) {
      return { status: "guard", guard: { code: "empty_input", index: 0 } };
    }
  }

  // Script and okurigana guards run before duplicate/grading checks.
  const vocabAllHiragana =
    card.cardType === "vocab_reading" &&
    readings.length > 0 &&
    readings.every((r) => isHiraganaOnlyReading(r.reading));
  const vocabAllKatakana =
    card.cardType === "vocab_reading" &&
    readings.length > 0 &&
    readings.every((r) => isKatakanaOnlyReading(r.reading));

  for (let i = 0; i < normalizedEntries.length; i++) {
    const val = normalizedEntries[i] ?? "";

    if (isOnKanji) {
      if (HIRAGANA_RE.test(val) || ASCII_LATIN_RE.test(val)) {
        return { status: "guard", guard: { code: "wrong_script_katakana", index: i } };
      }
    } else if (isKunKanji || isNanoriKanji) {
      if (KATAKANA_RE.test(val) || ASCII_LATIN_RE.test(val)) {
        return { status: "guard", guard: { code: "wrong_script_hiragana", index: i } };
      }
    } else {
      // vocab_reading: reject unconverted ASCII/Latin or non-kana/non-prolongation characters.
      if (!VALID_VOCAB_KANA_RE.test(val)) {
        return { status: "guard", guard: { code: "invalid_vocab_kana", index: i } };
      }
      if (vocabAllHiragana && KATAKANA_RE.test(val)) {
        return { status: "guard", guard: { code: "wrong_script_hiragana", index: i } };
      }
      if (vocabAllKatakana && HIRAGANA_RE.test(val)) {
        return { status: "guard", guard: { code: "wrong_script_katakana", index: i } };
      }
    }

    if (requireDot && !val.includes(".")) {
      const missingDot = readings.some(
        (r) => r.okurigana.length > 0 && `${r.reading}${r.okurigana}` === val,
      );
      if (missingDot) {
        return { status: "guard", guard: { code: "missing_okurigana_dot", index: i } };
      }
    }
  }

  // Duplicate guard (skip stem-only collision in guided kun mode when multiple active readings share the stem).
  const seen = new Set<string>();
  for (let i = 0; i < normalizedEntries.length; i++) {
    const val = normalizedEntries[i] ?? "";
    if (seen.has(val)) {
      if (allowGuidedForms && hasSharedKunStem(readings, val)) {
        continue;
      }
      return { status: "guard", guard: { code: "duplicate_entry", index: i } };
    }
    seen.add(val);
  }

  // Compute per-item diff and exact bipartite match outcome.
  const usedReadings = new Set<number>();
  const matchedEntries = new Array<boolean>(normalizedEntries.length).fill(false);

  // Prefer exact dotted / full matches before guided stem fallbacks so diff highlights cleanly.
  for (let i = 0; i < normalizedEntries.length; i++) {
    const val = normalizedEntries[i] ?? "";
    const exactIdx = readings.findIndex(
      (r, rIdx) => !usedReadings.has(rIdx) && matchesReadingItem(val, r, card, false),
    );
    if (exactIdx !== -1) {
      usedReadings.add(exactIdx);
      matchedEntries[i] = true;
    }
  }
  if (allowGuidedForms) {
    for (let i = 0; i < normalizedEntries.length; i++) {
      if (matchedEntries[i]) {
        continue;
      }
      const val = normalizedEntries[i] ?? "";
      const guidedIdx = readings.findIndex(
        (r, rIdx) => !usedReadings.has(rIdx) && matchesReadingItem(val, r, card, true),
      );
      if (guidedIdx !== -1) {
        usedReadings.add(guidedIdx);
        matchedEntries[i] = true;
      }
    }
  }

  const allEntriesHit =
    normalizedEntries.length === readings.length &&
    (matchedEntries.every(Boolean) ||
      canPairReadings(normalizedEntries, readings, card, allowGuidedForms));

  const diff: StudyDiffItem[] = normalizedEntries.map((val, i) => ({
    text: val,
    status: matchedEntries[i] || allEntriesHit ? "hit" : "wrong",
  }));

  if (!allEntriesHit) {
    for (let rIdx = 0; rIdx < readings.length; rIdx++) {
      if (!usedReadings.has(rIdx)) {
        const reading = readings[rIdx];
        if (reading) {
          diff.push({ text: formatReadingCanonical(reading), status: "missing" });
        }
      }
    }
  }

  return {
    status: "graded",
    outcome: allEntriesHit ? "correct" : "incorrect",
    closeMatch: false,
    normalizedEntries,
    diff,
  };
}

/**
 * Evaluates a completed `kanji_writing` card attempt.
 * Any hint or auto-ghost assistance grades the attempt as `"incorrect"` (still reversible via override).
 */
export function evaluateWritingCompletion(
  input: WritingCompletionEvaluationInput,
): StudyGradedResult {
  return {
    status: "graded",
    outcome: input.assisted ? "incorrect" : "correct",
    closeMatch: false,
    normalizedEntries: [],
  };
}

/**
 * Evaluates any `StudyCardDTO` variant using the session's strictness and okurigana settings.
 */
export function evaluateStudyCard(
  card: StudyCardDTO,
  rawEntries: readonly string[],
  settings: Pick<
    StudySessionSettingsDTO,
    "meaningStrictness" | "readingStrictness" | "okuriganaMode"
  >,
): StudyEvaluationResult {
  if (
    card.cardType === "radical_naming" ||
    card.cardType === "kanji_meaning" ||
    card.cardType === "vocab_meaning"
  ) {
    return evaluateMeaningAnswer(card, rawEntries, settings.meaningStrictness);
  }
  if (card.cardType === "kanji_writing") {
    return evaluateWritingCompletion({ totalMisses: 0, assisted: true });
  }
  return evaluateReadingAnswer(
    card,
    rawEntries,
    settings.readingStrictness,
    settings.okuriganaMode,
  );
}

/**
 * Evaluates partial entered values on `I don't know` for multi-answer modes
 * (`all_shown`, `all_hidden`, `count_shown` with >1 slot, `count_hidden`) without
 * failing on empty slots or missing count. Returns `null` when not in a multi-answer
 * mode or when no non-empty answer was entered.
 */
export function evaluateDontKnowPartial(
  card: StudyCardDTO,
  settings: Pick<
    StudySessionSettingsDTO,
    "meaningStrictness" | "readingStrictness" | "okuriganaMode"
  >,
  rawEntries: readonly string[],
): StudyGradedResult | null {
  if (
    card.cardType === "radical_naming" ||
    card.cardType === "kanji_meaning" ||
    card.cardType === "vocab_meaning"
  ) {
    if (settings.meaningStrictness === "any_one") {
      return null;
    }
    const displayEntries: string[] = [];
    const normalizedEntries: string[] = [];
    for (const raw of rawEntries) {
      const norm = normalizeMeaning(raw);
      if (!norm) {
        continue;
      }
      displayEntries.push(raw.trim());
      normalizedEntries.push(norm);
    }
    if (normalizedEntries.length === 0) {
      return null;
    }
    const { required, optionalSynonyms } = splitMeaningPools(
      card.payload.meanings,
      card.payload.userSynonyms,
    );
    const graded = gradeMultiMeaningEntries(
      displayEntries,
      normalizedEntries,
      required,
      optionalSynonyms,
      "all_hidden",
    );
    return {
      ...graded,
      outcome: "incorrect",
    };
  }
  if (card.cardType === "kanji_writing") {
    return null;
  }

  const readings = card.payload.readings;
  const isMultiReading =
    settings.readingStrictness === "count_hidden" ||
    (settings.readingStrictness === "count_shown" && readings.length > 1);
  if (!isMultiReading) {
    return null;
  }

  const mode = resolveKanaInputMode(card);
  const isKunKanji = card.cardType === "kanji_reading" && card.payload.readingType === "kun";
  const requireDot =
    isKunKanji &&
    (settings.okuriganaMode === "strict" || settings.readingStrictness === "count_hidden");
  const allowGuidedForms = isKunKanji && !requireDot;

  const normalizedEntries: string[] = [];
  for (const raw of rawEntries) {
    const normalized = normalizeReadingRaw(raw, mode, isKunKanji);
    if (!normalized) {
      continue;
    }
    normalizedEntries.push(normalized);
  }
  if (normalizedEntries.length === 0) {
    return null;
  }

  const usedReadings = new Set<number>();
  const matchedEntries = new Array<boolean>(normalizedEntries.length).fill(false);

  for (let i = 0; i < normalizedEntries.length; i++) {
    const val = normalizedEntries[i] ?? "";
    const exactIdx = readings.findIndex(
      (r, rIdx) => !usedReadings.has(rIdx) && matchesReadingItem(val, r, card, false),
    );
    if (exactIdx !== -1) {
      usedReadings.add(exactIdx);
      matchedEntries[i] = true;
    }
  }
  if (allowGuidedForms) {
    for (let i = 0; i < normalizedEntries.length; i++) {
      if (matchedEntries[i]) {
        continue;
      }
      const val = normalizedEntries[i] ?? "";
      const guidedIdx = readings.findIndex(
        (r, rIdx) => !usedReadings.has(rIdx) && matchesReadingItem(val, r, card, true),
      );
      if (guidedIdx !== -1) {
        usedReadings.add(guidedIdx);
        matchedEntries[i] = true;
      }
    }
  }

  const diff: StudyDiffItem[] = normalizedEntries.map((val, i) => ({
    text: val,
    status: matchedEntries[i] ? "hit" : "wrong",
  }));

  for (let rIdx = 0; rIdx < readings.length; rIdx++) {
    if (!usedReadings.has(rIdx)) {
      const reading = readings[rIdx];
      if (reading) {
        diff.push({ text: formatReadingCanonical(reading), status: "missing" });
      }
    }
  }

  return {
    status: "graded",
    outcome: "incorrect",
    closeMatch: false,
    normalizedEntries,
    diff,
  };
}

/**
 * Formats session progress as zero-padded `DD / TT` (e.g. `07 / 32`, `007 / 120`).
 */
export function formatStudyProgress(
  progress: Pick<StudySessionProgressDTO, "clearedCards" | "failedCards" | "totalCards">,
): string {
  const total = Math.max(0, Math.trunc(progress.totalCards));
  const done = Math.max(
    0,
    Math.min(total, Math.trunc(progress.clearedCards) + Math.trunc(progress.failedCards)),
  );
  const digits = Math.max(2, String(total).length);
  return `${String(done).padStart(digits, "0")} / ${String(total).padStart(digits, "0")}`;
}

/**
 * Formats first-try accuracy ratio (`0..1` or `null`) as a percentage string (`"84%"` or `"—"`).
 */
export function formatAccuracyPercent(accuracy: number | null): string {
  if (accuracy === null || !Number.isFinite(accuracy)) {
    return "—";
  }
  const pct = Math.round(Math.max(0, Math.min(1, accuracy)) * 100);
  return `${pct}%`;
}
