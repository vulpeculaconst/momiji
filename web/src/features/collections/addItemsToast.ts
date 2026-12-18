import type { AddItemsOutcomeSummary } from "@momiji/core/collections";
import type { TFunction } from "i18next";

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
