import "./LexiconFilterBar.css";
import type { LexiconSortOrder } from "@momiji/core/lexicon";
import { useId } from "react";
import { useTranslation } from "react-i18next";
import { IconButton, ThemedSelect, type ThemedSelectOption } from "../../ui";

export interface SortControlProps<T extends string> {
  value: T;
  options: readonly ThemedSelectOption<T>[];
  order: LexiconSortOrder | undefined;
  defaultOrder: LexiconSortOrder | undefined;
  onSortChange: (sort: T) => void;
  onOrderChange: (order: LexiconSortOrder | undefined) => void;
}

/** Shared sort selector and carved direction toggle button for lexicon filter bars. */
export function SortControl<T extends string>({
  value,
  options,
  order,
  defaultOrder,
  onSortChange,
  onOrderChange,
}: SortControlProps<T>) {
  const { t } = useTranslation("lexicon");
  const baseId = useId();
  const sortId = `${baseId}-sort`;
  const sortLabelId = `${baseId}-sort-label`;

  const directionLabel =
    order === undefined
      ? t("sort.direction_relevance_disabled")
      : order === "asc"
        ? t("sort.direction_asc")
        : t("sort.direction_desc");

  return (
    <div className="lexicon-filter-sort">
      <label id={sortLabelId} className="field-kicker lexicon-filter-inline-label" htmlFor={sortId}>
        {t("filters.sort_label")}
      </label>
      <div className="lexicon-sort-pair">
        <ThemedSelect
          id={sortId}
          labelId={sortLabelId}
          value={value}
          options={options}
          onChange={onSortChange}
        />
        <IconButton
          variant="secondary"
          icon={order === "asc" ? "sort-asc" : "sort-desc"}
          disabled={order === undefined}
          aria-label={directionLabel}
          title={directionLabel}
          onClick={() => {
            if (order === undefined) {
              return;
            }
            const nextOrder: LexiconSortOrder = order === "asc" ? "desc" : "asc";
            onOrderChange(nextOrder === defaultOrder ? undefined : nextOrder);
          }}
        />
      </div>
    </div>
  );
}
