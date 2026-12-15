import type { IncludeComponentsMode } from "@momiji/core/api";
import { INCLUDE_COMPONENTS_MODES } from "@momiji/core/collections";
import { useTranslation } from "react-i18next";
import { Icon, Popover, type PopoverAlign } from "../../ui";

export interface IncludeComponentsPickerProps {
  value: IncludeComponentsMode;
  onChange: (mode: IncludeComponentsMode) => void;
  align?: PopoverAlign;
  disabled?: boolean;
  showSkipEarlier?: boolean;
  skipEarlierItems?: boolean;
  onSkipEarlierItemsChange?: (next: boolean) => void;
}

/** Shared popover picker for kanji component inclusion mode and optional earlier-deck skip toggle. */
export function IncludeComponentsPicker({
  value,
  onChange,
  align = "start",
  disabled = false,
  showSkipEarlier = false,
  skipEarlierItems = true,
  onSkipEarlierItemsChange,
}: IncludeComponentsPickerProps) {
  const { t } = useTranslation(["collections", "common"]);

  return (
    <Popover align={align}>
      <Popover.Trigger className="btn btn-secondary" disabled={disabled}>
        <span>
          {t("collections:quick_add.components_chip", {
            mode: t(`collections:add_dialog.include_${value}`),
          })}
        </span>
        <Icon name="chevron-down" className="icon-sm" />
      </Popover.Trigger>
      <Popover.Content
        className="collection-components-popover"
        ariaLabel={t("collections:add_dialog.include_components_label")}
      >
        {INCLUDE_COMPONENTS_MODES.map((mode) => (
          <Popover.MenuItem
            key={mode}
            aria-pressed={value === mode}
            className="collection-components-option"
            onClick={() => onChange(mode)}
          >
            <span>{t(`collections:add_dialog.include_${mode}`)}</span>
            {value === mode && <Icon name="check" className="icon-sm" />}
          </Popover.MenuItem>
        ))}

        {showSkipEarlier && onSkipEarlierItemsChange && (
          <>
            <Popover.Divider />
            <label className="check-row collection-overflow-toggle">
              <input
                type="checkbox"
                checked={skipEarlierItems}
                disabled={disabled}
                onChange={(event) => onSkipEarlierItemsChange(event.target.checked)}
              />
              <span>{t("collections:add_dialog.skip_earlier_items")}</span>
            </label>
          </>
        )}
      </Popover.Content>
    </Popover>
  );
}
