import type {
  CustomReadingDTO,
  EffectiveCollectionItemDTO,
  KanjiComponentRef,
  KanjiDetail,
  KanjiMeaning,
  KanjiReading,
  OverlayDTO,
  ReadingRuleDTO,
} from "@momiji/core/api";
import { type SplitKanjiMeanings, splitKanjiMeanings } from "@momiji/core/lexicon";
import { readingNaturalKey } from "@momiji/core/overlays";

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
        resolvedLocale: m.locale === "de" ? "de" : "en",
      }));
    if (baseVisible.length > 0) {
      return splitKanjiMeanings(baseVisible);
    }
    if (effective.meanings.length > 0) {
      const synVisible: KanjiMeaning[] = effective.meanings.map((m) => ({
        text: m.meaning,
        isPrimary: m.isPrimary,
        sortOrder: m.sortOrder,
        resolvedLocale: m.locale === "de" ? "de" : "en",
      }));
      return splitKanjiMeanings(synVisible);
    }
  }
  return splitKanjiMeanings(kanji.meanings);
}

export function deriveCustomReadingKeys(
  customReadings: readonly CustomReadingDTO[] | undefined,
): Set<string> {
  const keys = new Set<string>();
  for (const reading of customReadings ?? []) {
    keys.add(readingNaturalKey(reading));
  }
  return keys;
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
    const visible: KanjiReading[] = effective.readings.map((r) => ({
      type: r.readingType,
      reading: r.reading,
      okurigana: r.okurigana,
      isPrimary: r.isPrimary,
      isJoyo: r.isJoyo,
      sortOrder: r.sortOrder,
    }));
    const hidden: KanjiReading[] = effective.hiddenCanonicalReadings.map((r, index) => ({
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
    .filter((r) => !canonicalKeys.has(readingNaturalKey(r)))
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
    return effective.hiddenCanonicalReadings.map((r, index) => ({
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
  if (mode === "selected_only") {
    return kanji.readings.filter((r) => !ruleKeys.has(readingNaturalKey(r)));
  }
  return kanji.readings.filter((r) => ruleKeys.has(readingNaturalKey(r)));
}

export function deriveSortedComponents(
  components: readonly KanjiComponentRef[] | undefined,
): KanjiComponentRef[] {
  if (!components) {
    return [];
  }
  return [...components].sort((a, b) => a.sortOrder - b.sortOrder);
}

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

export function hasKanjiNotesContent(
  kanji: Pick<KanjiDetail, "meaningMnemonic" | "readingMnemonic" | "etymologyNote">,
  effective:
    | Pick<EffectiveCollectionItemDTO, "meaningMnemonic" | "readingMnemonic" | "deckNote">
    | undefined,
): boolean {
  if (effective) {
    return Boolean(
      effective.meaningMnemonic.trim() ||
        effective.readingMnemonic.trim() ||
        effective.deckNote.trim() ||
        kanji.etymologyNote.trim(),
    );
  }
  return Boolean(
    kanji.meaningMnemonic.trim() || kanji.readingMnemonic.trim() || kanji.etymologyNote.trim(),
  );
}
