import type { LexiconViewMode } from "@momiji/core/lexicon";
import { useMemo } from "react";
import { useTranslation } from "react-i18next";
import { SegmentedControl, type SegmentedControlOption } from "../../ui";

export interface ViewModeToggleProps {
  viewMode: LexiconViewMode;
  onChange: (mode: LexiconViewMode) => void;
}

export function ViewModeToggle({ viewMode, onChange }: ViewModeToggleProps) {
  const { t } = useTranslation("lexicon");

  const options = useMemo<readonly SegmentedControlOption<LexiconViewMode>[]>(
    () => [
      { value: "rows", label: t("view.rows"), icon: "list" },
      { value: "grid", label: t("view.grid"), icon: "layout-grid" },
    ],
    [t],
  );

  return (
    <SegmentedControl
      mode="toggle"
      size="sm"
      ariaLabel={t("view.label")}
      options={options}
      value={viewMode}
      onChange={onChange}
    />
  );
}
