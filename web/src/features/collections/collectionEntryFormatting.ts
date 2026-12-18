import type {
  CollectionEntrySummaryDTO,
  CollectionItemDTO,
  CollectionNavRefDTO,
} from "@momiji/core/api";
import type { TFunction } from "i18next";

/** Formats a single-line reading preview for a collection entry summary + custom readings. */
export function formatCollectionEntryReadings(item: CollectionItemDTO): string {
  if (item.entry.kind !== "kanji") {
    return item.entry.japaneseName?.trim() ?? "";
  }
  const canonical = item.entry.readings.map((r) =>
    r.okurigana ? `${r.reading}.${r.okurigana}` : r.reading,
  );
  const custom = item.overlaySummary.customReadings.map((r) =>
    r.okurigana ? `${r.reading}.${r.okurigana}` : r.reading,
  );
  const combined = [...canonical, ...custom];
  return combined.slice(0, 6).join(" · ");
}

/** Builds a quiet at-a-glance overlay micro-summary for deck entry rows. */
export function formatCollectionOverlayMicroSummary(
  item: CollectionItemDTO,
  t: TFunction<["collections", "lexicon", "overlays", "common"]>,
): string {
  const parts: string[] = [];
  const { overlaySummary } = item;

  if (item.entry.kind === "kanji" && overlaySummary.totalReadingCount > 0) {
    parts.push(
      t("collections:items.overlay_readings_count", {
        active: overlaySummary.activeReadingCount,
        total: overlaySummary.totalReadingCount,
      }),
    );
  }

  for (const cr of overlaySummary.customReadings.slice(0, 2)) {
    parts.push(`+${cr.okurigana ? `${cr.reading}.${cr.okurigana}` : cr.reading}`);
  }

  if (overlaySummary.hasMnemonic) {
    parts.push(t("collections:items.overlay_mnemonic_badge"));
  }

  if (overlaySummary.hasNote || item.note.trim().length > 0) {
    parts.push(t("collections:items.overlay_note_badge"));
  }

  return parts.join(" · ");
}

export function getEntryLexiconPath(
  entry: Pick<CollectionEntrySummaryDTO, "id" | "kind">,
  deckId?: string,
): string {
  const base =
    entry.kind === "kanji"
      ? `/lexicon/kanji/${encodeURIComponent(entry.id)}`
      : `/lexicon/radicals/${encodeURIComponent(entry.id)}`;
  return deckId ? `${base}?deck=${encodeURIComponent(deckId)}` : base;
}

export function formatNavDeckLabel(ref: CollectionNavRefDTO): string {
  return ref.title;
}
