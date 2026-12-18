import type {
  CollectionContentOverlayDTO,
  KanjiMeaning,
  KanjiReading,
  OverlayDTO,
  OverlayEntryKind,
  OverlayReadingType,
  PatchOverlayInput,
  PutCollectionItemOverlayInput,
} from "@momiji/core/api";
import {
  countOverlayCodePoints,
  hasUnsafeOverlayText,
  normalizeOverlayToken,
  OVERLAY_LIMITS,
  readingNaturalKey,
} from "@momiji/core/overlays";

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
  meaningMnemonic: string;
  readingMnemonic: string;
  note: string;
}

export interface EntryOverlayDeckReference {
  deckTitle?: string;
  lockedCategories?: readonly EntryOverlayLockedCategory[];
  lockedByDeckTitle?: string;
  meaningMnemonic?: string;
  readingMnemonic?: string;
  note?: string;
  effectiveReadings?: readonly EntryOverlayCustomReading[];
  effectiveMeanings?: readonly string[];
}

export const MAX_CUSTOM_READINGS = 20;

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

export function formatReadingWithOkuriganaPreview(reading: string, okurigana: string): string {
  return okurigana ? `${reading}（${okurigana}）` : reading;
}

export function normalizeMeaningKey(text: string): string {
  return normalizeOverlayToken(text)?.norm ?? text.trim().normalize("NFC").toLowerCase();
}

export function createEmptyOverlayValue(): EntryOverlayValue {
  return {
    readingSelectionMode: "all_except_hidden",
    readingRules: [],
    customReadings: [],
    meaningSelectionMode: "all_except_hidden",
    meaningRules: [],
    synonyms: [],
    meaningMnemonic: "",
    readingMnemonic: "",
    note: "",
  };
}

/** Converts a personal OverlayDTO or deck CollectionContentOverlayDTO to EntryOverlayValue. */
export function overlayDtoToEditorValue(
  dto:
    | Pick<
        OverlayDTO | CollectionContentOverlayDTO,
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
    meaningMnemonic: dto.meaningMnemonic,
    readingMnemonic: dto.readingMnemonic,
    note: dto.note,
  };
}

/** Converts an EntryOverlayValue to PUT /collections/{id}/items/{entryId}/overlay payload. */
export function editorValueToPutCollectionOverlay(
  value: EntryOverlayValue,
  entryKind: OverlayEntryKind,
  defaultLocale: "en" | "de" = "en",
): PutCollectionItemOverlayInput {
  return {
    readingSelectionMode: entryKind === "kanji" ? value.readingSelectionMode : "all_except_hidden",
    readingRules:
      entryKind === "kanji"
        ? value.readingRules.map((r) => ({
            readingType: r.type,
            reading: r.reading,
            okurigana: r.okurigana,
          }))
        : [],
    customReadings:
      entryKind === "kanji"
        ? value.customReadings.map((cr, idx) => ({
            readingType: cr.type,
            reading: cr.reading,
            okurigana: cr.okurigana,
            isPrimary: cr.isPrimary ?? true,
            sortOrder: cr.sortOrder ?? idx,
          }))
        : [],
    meaningSelectionMode: value.meaningSelectionMode,
    meaningRules: value.meaningRules.map((r) => ({
      locale: r.locale === "de" ? "de" : defaultLocale,
      meaningNorm: r.meaningNorm,
    })),
    synonyms: [...value.synonyms],
    meaningMnemonic: value.meaningMnemonic,
    readingMnemonic: entryKind === "kanji" ? value.readingMnemonic : "",
    note: value.note,
  };
}

/** Converts an EntryOverlayValue to PATCH /me/overlays/{entryId} payload. */
export function editorValueToPatchPersonalOverlay(
  value: EntryOverlayValue,
  entryKind: OverlayEntryKind,
  defaultLocale: "en" | "de" = "en",
  lockedCategories: readonly EntryOverlayLockedCategory[] = [],
): PatchOverlayInput {
  const locked = new Set(lockedCategories);
  const payload: PatchOverlayInput = {};

  if (!locked.has("readings") && entryKind === "kanji") {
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
      locale: r.locale === "de" ? "de" : defaultLocale,
      meaningNorm: r.meaningNorm,
    }));
    payload.synonyms = [...value.synonyms];
  }

  if (!locked.has("mnemonics")) {
    payload.meaningMnemonic = value.meaningMnemonic;
    payload.note = value.note;
    if (entryKind === "kanji") {
      payload.readingMnemonic = value.readingMnemonic;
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
  reading: Pick<KanjiReading, "type" | "reading" | "okurigana">,
  mode: EntryOverlaySelectionMode,
  ruleKeys: ReadonlySet<string>,
): boolean {
  const inRules = ruleKeys.has(readingNaturalKey(reading));
  return mode === "all_except_hidden" ? !inRules : inRules;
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
  reading: Pick<KanjiReading, "type" | "reading" | "okurigana">,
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
  canonicalReadings: readonly KanjiReading[],
): EntryOverlayValue {
  if (nextMode === prev.readingSelectionMode) {
    return prev;
  }
  const prevKeys = new Set(prev.readingRules.map((r) => readingNaturalKey(r)));
  const readingRules: EntryOverlayReadingRule[] = [];
  for (const r of canonicalReadings) {
    const active = isReadingSelected(r, prev.readingSelectionMode, prevKeys);
    const shouldStoreRule = nextMode === "all_except_hidden" ? !active : active;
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

export function applyReadingQuickPreset(
  prev: EntryOverlayValue,
  preset: "all" | "primary",
  canonicalReadings: readonly KanjiReading[],
): EntryOverlayValue {
  if (preset === "all") {
    return { ...prev, readingSelectionMode: "all_except_hidden", readingRules: [] };
  }
  const readingRules = canonicalReadings
    .filter((r) => r.isPrimary)
    .map((r) => ({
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
  const exists = prev.meaningRules.some((r) => normalizeMeaningKey(r.meaningNorm) === norm);
  const meaningRules = exists
    ? prev.meaningRules.filter((r) => normalizeMeaningKey(r.meaningNorm) !== norm)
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
  const prevNorms = new Set(prev.meaningRules.map((r) => normalizeMeaningKey(r.meaningNorm)));
  const meaningRules: EntryOverlayMeaningRule[] = [];
  for (const m of sortedMeanings) {
    const active = isMeaningSelected(m.text, prev.meaningSelectionMode, prevNorms);
    const shouldStore = nextMode === "all_except_hidden" ? !active : active;
    if (shouldStore) {
      meaningRules.push({ locale, meaningNorm: normalizeMeaningKey(m.text) });
    }
  }
  return { ...prev, meaningSelectionMode: nextMode, meaningRules };
}

export function applyMeaningQuickPreset(
  prev: EntryOverlayValue,
  preset: "all" | "primary",
  sortedMeanings: readonly KanjiMeaning[],
  locale: string,
): EntryOverlayValue {
  if (preset === "all") {
    return { ...prev, meaningSelectionMode: "all_except_hidden", meaningRules: [] };
  }
  const meaningRules = sortedMeanings
    .filter((m) => m.isPrimary)
    .map((m) => ({ locale, meaningNorm: normalizeMeaningKey(m.text) }));
  return { ...prev, meaningSelectionMode: "selected_only", meaningRules };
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
      : { meaningMnemonic: "", readingMnemonic: "", note: "" }),
  };
}
