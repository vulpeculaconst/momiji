import type {
  CollectionEntrySummaryDTO,
  CollectionItemDTO,
  CollectionNavRefDTO,
} from "@momiji/core/api";
import { hasCapability, type MeProfile } from "@momiji/core/auth";
import type { AddItemsOutcomeSummary } from "@momiji/core/collections";
import { isSupportedLocale, type LocaleCode } from "@momiji/core/i18n";
import type { TFunction } from "i18next";
import { useEffect } from "react";
import { useTranslation } from "react-i18next";

export function canPublishCollections(
  user: Pick<MeProfile, "capabilities"> | null | undefined,
): boolean {
  return hasCapability(user, "collections.publish");
}

export function useCollectionsLocale(): LocaleCode {
  const { i18n } = useTranslation();
  return isSupportedLocale(i18n.resolvedLanguage) ? i18n.resolvedLanguage : "en";
}

export function useDocumentTitle(title: string): void {
  useEffect(() => {
    if (typeof document !== "undefined") {
      document.title = title;
    }
  }, [title]);
}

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

/** Formats a single-line Toast message summarizing add-items API outcome. */
export function formatAddItemsToast(
  summary: AddItemsOutcomeSummary,
  targetLabel: string,
  t: TFunction<["collections", "lexicon", "overlays", "common"]>,
): { message: string; variant: "success" | "info" } {
  const totalSkipped =
    summary.skippedAlreadyPresentCount + summary.skippedCoveredByEarlierItemsCount;

  if (!summary.hasAdded) {
    if (summary.skippedCoveredByEarlierItemsCount > 0) {
      const deckNames = summary.distinctCoveringCollections.map((d) => d.title).join(", ");
      return {
        message: t("collections:outcome.toast_none_added_earlier", { decks: deckNames }),
        variant: "info",
      };
    }
    return {
      message: t("collections:outcome.toast_none_added_present"),
      variant: "info",
    };
  }

  const extras: string[] = [];
  if (summary.componentAddedCount > 0) {
    extras.push(
      t("collections:outcome.toast_components_part", { count: summary.componentAddedCount }),
    );
  }
  if (totalSkipped > 0) {
    extras.push(t("collections:outcome.toast_skipped_part", { count: totalSkipped }));
  }

  const base = t("collections:outcome.toast_added_label", { label: targetLabel });
  return {
    message: extras.length > 0 ? `${base} (${extras.join(", ")})` : base,
    variant: "success",
  };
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
