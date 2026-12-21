import type { CollectionItemDTO } from "../api/client.js";
import { formatReadingDisplay } from "../lexicon/index.js";

export const KANJI_READING_SEPARATOR = "、";
export const DEFAULT_MAX_VISIBLE_KANJI_READINGS = 4;

export interface KanjiPlainReadingsSummary {
  /** Visible readings joined with Japanese comma (`、`), e.g. `"セイ、ショウ、い.きる"`. */
  text: string;
  /** Individual formatted readings rendered before overflow truncation. */
  shown: string[];
  /** Number of additional active readings beyond `maxVisible`. */
  overflowCount: number;
  /** Total active readings after deck overlay rules. */
  activeCount: number;
  /** Total selectable readings (non-nanori canonical + active nanori/custom). */
  totalCount: number;
  /** True when zero isolated readings are active (`Via vocab only`). */
  isViaVocabOnly: boolean;
}

/**
 * Formats a kanji collection item's active readings as calm `Plain 、` text with dot
 * okurigana notation (`い.きる`). Respects explicit 0-reading `selected_only` overlays
 * so `Via vocab only` is never masked by canonical readings.
 */
export function formatKanjiPlainReadings(
  item: CollectionItemDTO,
  maxVisible: number = DEFAULT_MAX_VISIBLE_KANJI_READINGS,
): KanjiPlainReadingsSummary {
  const { overlaySummary, entry } = item;
  const useOverlayActive =
    overlaySummary.readingSelectionMode === "selected_only" ||
    overlaySummary.hasOverlay ||
    overlaySummary.activeReadings.length > 0;

  let formattedList: string[];
  if (useOverlayActive) {
    formattedList = overlaySummary.activeReadings
      .map((r) => formatReadingDisplay({ reading: r.reading, okurigana: r.okurigana }))
      .filter(Boolean);
  } else {
    const canonical = entry.readings
      .filter((r) => r.type !== "nanori")
      .map((r) => formatReadingDisplay({ reading: r.reading, okurigana: r.okurigana }));
    const custom = overlaySummary.customReadings.map((r) =>
      formatReadingDisplay({ reading: r.reading, okurigana: r.okurigana }),
    );
    formattedList = [...canonical, ...custom].filter(Boolean);
  }

  const limit = Math.max(0, Math.floor(maxVisible));
  const shown = formattedList.slice(0, limit);
  const activeCount = formattedList.length;
  const overflowCount = Math.max(0, activeCount - shown.length);
  const totalCount =
    overlaySummary.totalReadingCount > 0 ? overlaySummary.totalReadingCount : activeCount;

  return {
    text: shown.join(KANJI_READING_SEPARATOR),
    shown,
    overflowCount,
    activeCount,
    totalCount,
    isViaVocabOnly: activeCount === 0,
  };
}

/**
 * Returns the plain kana reading subline for a vocabulary deck item, suppressed to `""`
 * when the word is kana-only (`reading === displayForm`).
 */
export function formatDeckVocabReading(item: CollectionItemDTO): string {
  if (item.entry.kind !== "vocab") {
    return "";
  }
  const displayForm = item.entry.vocab?.displayForm?.trim() ?? "";
  const active = item.overlaySummary.activeReadings;
  const useOverlayActive =
    item.overlaySummary.readingSelectionMode === "selected_only" ||
    item.overlaySummary.hasOverlay ||
    active.length > 0;

  let reading = "";
  if (useOverlayActive) {
    const first = active[0];
    reading = first?.reading.trim() ?? "";
  } else {
    reading = item.entry.vocab?.primaryReading?.trim() ?? "";
  }

  if (!reading || reading === displayForm) {
    return "";
  }
  return reading;
}
