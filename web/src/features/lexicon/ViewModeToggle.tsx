import type { LexiconViewMode } from "@momiji/core/lexicon";
import { useTranslation } from "react-i18next";
import { Icon } from "../../ui";

export interface ViewModeToggleProps {
  viewMode: LexiconViewMode;
  onChange: (mode: LexiconViewMode) => void;
}

export function ViewModeToggle({ viewMode, onChange }: ViewModeToggleProps) {
  const { t } = useTranslation("lexicon");

  return (
    // biome-ignore lint/a11y/useSemanticElements: segmented button strip uses CSS grid children
    <div className="btn-strip" role="group" aria-label={t("view.label")}>
      <button type="button" aria-pressed={viewMode === "rows"} onClick={() => onChange("rows")}>
        <Icon name="list" className="icon-sm" />
        <span>{t("view.rows")}</span>
      </button>
      <button type="button" aria-pressed={viewMode === "grid"} onClick={() => onChange("grid")}>
        <Icon name="layout-grid" className="icon-sm" />
        <span>{t("view.grid")}</span>
      </button>
    </div>
  );
}
