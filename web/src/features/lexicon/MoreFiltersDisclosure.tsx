import "./LexiconFilterBar.css";
import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { Button, Icon, Surface } from "../../ui";

export interface MoreFiltersToggleProps {
  panelId: string;
  open: boolean;
  activeCount: number;
  onToggle: () => void;
}

/** Disclosure toggle button with active filter count badge and chevron indicator. */
export function MoreFiltersToggle({
  panelId,
  open,
  activeCount,
  onToggle,
}: MoreFiltersToggleProps) {
  const { t } = useTranslation("lexicon");

  return (
    <Button
      variant="secondary"
      className="lexicon-more-toggle"
      leadingIcon="sliders"
      aria-expanded={open}
      aria-controls={panelId}
      data-active={activeCount > 0 ? "true" : undefined}
      onClick={onToggle}
    >
      <span>{t("filters.more_filters")}</span>
      {activeCount > 0 && <span className="badge lexicon-more-badge">{activeCount}</span>}
      <Icon name="chevron-down" className="icon-sm lexicon-more-chevron" />
    </Button>
  );
}

export interface MoreFiltersPanelProps {
  id: string;
  children: ReactNode;
}

/** Borderless tonal paper well housing secondary lexicon filter controls. */
export function MoreFiltersPanel({ id, children }: MoreFiltersPanelProps) {
  return (
    <Surface
      id={id}
      variant="well"
      padding="md"
      radius="squircle"
      className="lexicon-filter-more-panel"
    >
      {children}
    </Surface>
  );
}

export const MoreFiltersDisclosure = {
  Toggle: MoreFiltersToggle,
  Panel: MoreFiltersPanel,
};
