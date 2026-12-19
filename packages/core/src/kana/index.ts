import { toKana } from "wanakana";

export type KanaInputMode = "auto" | "hiragana" | "katakana";

export interface KanaConversionOptions {
  /**
   * Script conversion mode:
   * - `"auto"` (default): lowercase romaji -> Hiragana, UPPERCASE romaji -> Katakana.
   * - `"hiragana"`: all romaji -> Hiragana.
   * - `"katakana"`: all romaji -> Katakana.
   */
  mode?: KanaInputMode;
  /** Keep ASCII `.` literal for okurigana notation (e.g. `た.べる`). Defaults to `true`. */
  preserveDot?: boolean;
}

export interface KanaConversionResult {
  value: string;
  caret: number;
}

const DOT_PRESERVE_MAPPING: Readonly<Record<string, string>> = Object.freeze({ ".": "." });
const KANA_CHUNK_SIZE = 512;
const KANA_CHUNK_MIN = 256;
const SAFE_BREAK_RE = /[^a-zA-Z'-]/;

function applyAsciiCaseForMode(value: string, mode: KanaInputMode): string {
  switch (mode) {
    case "hiragana":
      return value.replace(/[A-Z]+/g, (segment) => segment.toLowerCase());
    case "katakana":
      return value.replace(/[a-z]+/g, (segment) => segment.toUpperCase());
    case "auto":
      return value;
  }
}

function resolveSyllabicN(char: string, mode: KanaInputMode): string {
  if (mode === "hiragana") {
    return "ん";
  }
  if (mode === "katakana") {
    return "ン";
  }
  return char === "N" ? "ン" : "ん";
}

/**
 * WanaKana checks `every(isCharUpperCase)` on chunks, so `N'` and `N ` emit Hiragana `ん`
 * even in Katakana/auto mode. Normalize `n'`/`N'` (and `N ` during IME typing) beforehand.
 */
function normalizeApostropheN(value: string, mode: KanaInputMode): string {
  return value.replace(/([nN])'/g, (_, ch: string) => resolveSyllabicN(ch, mode));
}

function normalizeSpaceN(value: string, mode: KanaInputMode): string {
  if (mode === "hiragana") {
    return value;
  }
  return value.replace(/N /g, "ン");
}

function flushDotBoundN(value: string, mode: KanaInputMode, preserveDot: boolean): string {
  if (!preserveDot) {
    return value;
  }
  return value.replace(/([nN])\./g, (_, ch: string) => `${resolveSyllabicN(ch, mode)}.`);
}

function flushTrailingN(value: string, mode: KanaInputMode, preserveDot: boolean): string {
  const pattern = preserveDot ? /([nN])(?=$|\.)/g : /([nN])$/g;
  return value.replace(pattern, (_, ch: string) => resolveSyllabicN(ch, mode));
}

function findChunkEnd(text: string, start: number): number {
  const maxEnd = Math.min(text.length, start + KANA_CHUNK_SIZE);
  if (maxEnd >= text.length) {
    return text.length;
  }
  const minEnd = start + KANA_CHUNK_MIN;
  for (let i = maxEnd - 1; i >= minEnd; i--) {
    const ch = text[i];
    if (ch !== undefined && SAFE_BREAK_RE.test(ch)) {
      return i + 1;
    }
  }
  return maxEnd;
}

/**
 * WanaKana's `applyMapping` uses non-tail recursion (O(n) stack frames) and O(n^2) slicing.
 * Chunking long inputs avoids stack overflows and tab freezes on large pastes.
 */
function toKanaChunked(
  text: string,
  imeMode: boolean,
  customKanaMapping: Record<string, string> | undefined,
): string {
  if (text.length <= KANA_CHUNK_SIZE) {
    return toKana(text, { IMEMode: imeMode, customKanaMapping });
  }
  let output = "";
  let start = 0;
  while (start < text.length) {
    const end = findChunkEnd(text, start);
    const isFinalChunk = end >= text.length;
    output += toKana(text.slice(start, end), {
      IMEMode: isFinalChunk ? imeMode : false,
      customKanaMapping,
    });
    start = end;
  }
  return output;
}

/**
 * Converts romaji up to the caret position using WanaKana IME semantics so mid-string edits
 * do not corrupt trailing characters or jump the cursor. Existing kana and kanji are preserved.
 *
 * Note: Because WanaKana uses `IMEMode: true`, multi-character pastes containing `nn` before a
 * vowel (e.g. `kanna`) follow IME rules and yield `かんあ` rather than `かんな`.
 */
export function convertKanaInput(
  rawValue: string,
  caret: number,
  options?: KanaConversionOptions,
): KanaConversionResult {
  const mode = options?.mode ?? "auto";
  const preserveDot = options?.preserveDot ?? true;
  const safeCaret = Number.isFinite(caret)
    ? Math.max(0, Math.min(rawValue.length, Math.trunc(caret)))
    : rawValue.length;

  const customKanaMapping = preserveDot
    ? (DOT_PRESERVE_MAPPING as Record<string, string>)
    : undefined;
  const casedBefore = applyAsciiCaseForMode(rawValue.slice(0, safeCaret), mode);
  const before = normalizeSpaceN(normalizeApostropheN(casedBefore, mode), mode);
  const after = rawValue.slice(safeCaret);

  const convertedRaw = toKanaChunked(before, true, customKanaMapping);
  const convertedBefore = flushDotBoundN(convertedRaw, mode, preserveDot);

  return {
    value: convertedBefore + after,
    caret: convertedBefore.length,
  };
}

/**
 * Flushes pending trailing `n`/`N` (and `n`/`N` before `.` when `preserveDot` is enabled) into
 * `ん`/`ン` on blur or submit without altering existing kana or kanji.
 */
export function finalizeKanaInput(rawValue: string, options?: KanaConversionOptions): string {
  if (!rawValue) {
    return rawValue;
  }
  const mode = options?.mode ?? "auto";
  const preserveDot = options?.preserveDot ?? true;
  const customKanaMapping = preserveDot
    ? (DOT_PRESERVE_MAPPING as Record<string, string>)
    : undefined;

  const cased = applyAsciiCaseForMode(rawValue, mode);
  const normalized = normalizeApostropheN(cased, mode);
  const converted = toKanaChunked(normalized, false, customKanaMapping);
  return flushTrailingN(converted, mode, preserveDot);
}
