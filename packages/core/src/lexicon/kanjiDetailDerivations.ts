import type {
  CustomReadingDTO,
  EffectiveCollectionItemDTO,
  KanjiComponentRef,
  KanjiDetail,
  KanjiMeaning,
  KanjiReading,
  OverlayDTO,
  ReadingRuleDTO,
} from "../api/client.js";
import { DEFAULT_LOCALE, isSupportedLocale } from "../i18n/index.js";
import { fromApiRichDoc, isReadingSelected, readingNaturalKey } from "../overlays/index.js";
import { isEmptyRichDoc } from "../richtext/index.js";
import { type SplitKanjiMeanings, splitKanjiMeanings } from "./index.js";

/** Splits canonical or deck-effective meanings into primary and secondary groups. */
export function deriveSplitMeanings(
  kanji: Pick<KanjiDetail, "meanings"> | undefined,
  effective: Pick<EffectiveCollectionItemDTO, "meanings"> | undefined,
): SplitKanjiMeanings {
  if (!kanji) {
    return { primary: [], secondary: [] };
  }
  if (effective) {
    const baseVisible: KanjiMeaning[] = effective.meanings
      .filter((m) => m.source === "base")
      .map((m) => ({
        text: m.meaning,
        isPrimary: m.isPrimary,
        sortOrder: m.sortOrder,
        resolvedLocale: isSupportedLocale(m.locale) ? m.locale : DEFAULT_LOCALE,
      }));
    if (baseVisible.length > 0) {
      return splitKanjiMeanings(baseVisible);
    }
    if (effective.meanings.length > 0) {
      const synVisible: KanjiMeaning[] = effective.meanings.map((m) => ({
        text: m.meaning,
        isPrimary: m.isPrimary,
        sortOrder: m.sortOrder,
        resolvedLocale: isSupportedLocale(m.locale) ? m.locale : DEFAULT_LOCALE,
      }));
      return splitKanjiMeanings(synVisible);
    }
  }
  return splitKanjiMeanings(kanji.meanings);
}

/** Collects natural keys for personal custom readings so canonical toggles skip them. */
export function deriveCustomReadingKeys(
  customReadings: readonly CustomReadingDTO[] | undefined,
): Set<string> {
  const keys = new Set<string>();
  for (const reading of customReadings ?? []) {
    keys.add(readingNaturalKey(reading));
  }
  return keys;
}

/** Combines canonical, effective deck, and personal custom readings for monograph display. */
function isKanjiReadingType(rt: CustomReadingDTO["readingType"]): rt is KanjiReading["type"] {
  return rt === "on" || rt === "kun" || rt === "nanori";
}

export function deriveDisplayReadings(
  kanji: Pick<KanjiDetail, "readings"> | undefined,
  effective: Pick<EffectiveCollectionItemDTO, "readings" | "hiddenCanonicalReadings"> | undefined,
  isAuthenticated: boolean,
  customReadings: readonly CustomReadingDTO[] | undefined,
): KanjiReading[] {
  if (!kanji) {
    return [];
  }
  if (effective) {
    const visible: KanjiReading[] = effective.readings
      .filter(
        (r): r is (typeof effective.readings)[number] & { readingType: KanjiReading["type"] } =>
          isKanjiReadingType(r.readingType),
      )
      .map((r) => ({
        type: r.readingType,
        reading: r.reading,
        okurigana: r.okurigana,
        isPrimary: r.isPrimary,
        isJoyo: r.isJoyo,
        sortOrder: r.sortOrder,
      }));
    const hidden: KanjiReading[] = effective.hiddenCanonicalReadings
      .filter(
        (
          r,
        ): r is (typeof effective.hiddenCanonicalReadings)[number] & {
          readingType: KanjiReading["type"];
        } => isKanjiReadingType(r.readingType),
      )
      .map((r, index) => ({
        type: r.readingType,
        reading: r.reading,
        okurigana: r.okurigana,
        isPrimary: false,
        isJoyo: true,
        sortOrder: 1000 + index,
      }));
    return [...visible, ...hidden];
  }
  if (!isAuthenticated || !customReadings?.length) {
    return kanji.readings;
  }
  const canonicalKeys = new Set(kanji.readings.map((r) => readingNaturalKey(r)));
  const extraCustom: KanjiReading[] = customReadings
    .filter(
      (r): r is CustomReadingDTO & { readingType: KanjiReading["type"] } =>
        isKanjiReadingType(r.readingType) && !canonicalKeys.has(readingNaturalKey(r)),
    )
    .map((r, index) => ({
      type: r.readingType,
      reading: r.reading,
      okurigana: r.okurigana,
      isPrimary: r.isPrimary ?? false,
      isJoyo: true,
      sortOrder: r.sortOrder ?? kanji.readings.length + index + 1,
    }));
  return [...kanji.readings, ...extraCustom];
}

/** Resolves the list of hidden canonical readings for the active study context. */
export function deriveHiddenReadings(
  kanji: Pick<KanjiDetail, "readings"> | undefined,
  effective: Pick<EffectiveCollectionItemDTO, "hiddenCanonicalReadings"> | undefined,
  isAuthenticated: boolean,
  overlay: Pick<OverlayDTO, "readingSelectionMode" | "readingRules"> | undefined,
): KanjiReading[] {
  if (!kanji || !isAuthenticated) {
    return [];
  }
  if (effective) {
    return effective.hiddenCanonicalReadings
      .filter(
        (
          r,
        ): r is (typeof effective.hiddenCanonicalReadings)[number] & {
          readingType: KanjiReading["type"];
        } => isKanjiReadingType(r.readingType),
      )
      .map((r, index) => ({
        type: r.readingType,
        reading: r.reading,
        okurigana: r.okurigana,
        isPrimary: false,
        isJoyo: true,
        sortOrder: 1000 + index,
      }));
  }
  const mode = overlay?.readingSelectionMode ?? "all_except_hidden";
  const ruleKeys = new Set((overlay?.readingRules ?? []).map((rule) => readingNaturalKey(rule)));
  return kanji.readings.filter((r) => !isReadingSelected(r, mode, ruleKeys));
}

/** Returns kanji decomposition components sorted by ascending `sortOrder`. */
export function deriveSortedComponents(
  components: readonly KanjiComponentRef[] | undefined,
): KanjiComponentRef[] {
  if (!components) {
    return [];
  }
  return [...components].sort((a, b) => a.sortOrder - b.sortOrder);
}

/** Toggles a canonical reading inside personal overlay reading rules and prunes stale entries. */
export function deriveToggledReadingRules(
  canonicalReadings: readonly KanjiReading[],
  existingRules: readonly ReadingRuleDTO[] | undefined,
  targetReading: KanjiReading,
): ReadingRuleDTO[] {
  const canonicalKeys = new Set(canonicalReadings.map((r) => readingNaturalKey(r)));
  const validRules = (existingRules ?? []).filter((rule) =>
    canonicalKeys.has(readingNaturalKey(rule)),
  );
  const targetKey = readingNaturalKey(targetReading);
  const exists = validRules.some((rule) => readingNaturalKey(rule) === targetKey);
  if (exists) {
    return validRules.filter((rule) => readingNaturalKey(rule) !== targetKey);
  }
  return [
    ...validRules,
    {
      readingType: targetReading.type,
      reading: targetReading.reading,
      okurigana: targetReading.okurigana,
    },
  ];
}

/** Reports whether a kanji monograph has any non-empty mnemonics, deck notes, or etymology. */
export function hasKanjiNotesContent(
  kanji: Pick<KanjiDetail, "meaningMnemonic" | "readingMnemonic" | "etymologyNote">,
  effective:
    | Pick<EffectiveCollectionItemDTO, "meaningMnemonic" | "readingMnemonic" | "deckNote">
    | undefined,
): boolean {
  if (effective) {
    return (
      !isEmptyRichDoc(fromApiRichDoc(effective.meaningMnemonic)) ||
      !isEmptyRichDoc(fromApiRichDoc(effective.readingMnemonic)) ||
      !isEmptyRichDoc(fromApiRichDoc(effective.deckNote)) ||
      !isEmptyRichDoc(fromApiRichDoc(kanji.etymologyNote))
    );
  }
  return (
    !isEmptyRichDoc(fromApiRichDoc(kanji.meaningMnemonic)) ||
    !isEmptyRichDoc(fromApiRichDoc(kanji.readingMnemonic)) ||
    !isEmptyRichDoc(fromApiRichDoc(kanji.etymologyNote))
  );
}
