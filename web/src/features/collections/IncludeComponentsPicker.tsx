import type { IncludeComponentsMode } from "@momiji/core/api";
import { INCLUDE_COMPONENTS_MODES } from "@momiji/core/collections";
import { useTranslation } from "react-i18next";
import { Icon, Menu, type PopoverAlign } from "../../ui";

export interface IncludeComponentsPickerProps {
  value: IncludeComponentsMode;
  onChange: (mode: IncludeComponentsMode) => void;
  align?: PopoverAlign;
  disabled?: boolean;
  showSkipEarlier?: boolean;
  skipEarlierItems?: boolean;
  onSkipEarlierItemsChange?: (next: boolean) => void;
}

/** Shared action menu picker for kanji component inclusion mode and optional earlier-deck skip toggle. */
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
    <Menu align={align}>
      <Menu.Trigger className="btn btn-secondary" disabled={disabled}>
        <span>
          {t("collections:quick_add.components_chip", {
            mode: t(`collections:add_dialog.include_${value}`),
          })}
        </span>
        <Icon name="chevron-down" className="icon-sm" />
      </Menu.Trigger>
      <Menu.Content
        className="collection-components-popover"
        ariaLabel={t("collections:add_dialog.include_components_label")}
      >
        {INCLUDE_COMPONENTS_MODES.map((mode) => (
          <Menu.Item
            key={mode}
            role="menuitemradio"
            aria-checked={value === mode}
            className="collection-components-option"
            onClick={() => onChange(mode)}
          >
            <span>{t(`collections:add_dialog.include_${mode}`)}</span>
            {value === mode && <Icon name="check" className="icon-sm" />}
          </Menu.Item>
        ))}

        {showSkipEarlier && onSkipEarlierItemsChange && (
          <>
            <Menu.Divider />
            <Menu.Item
              role="menuitemcheckbox"
              aria-checked={skipEarlierItems}
              closeOnClick={false}
              disabled={disabled}
              className="collection-components-option"
              onClick={() => onSkipEarlierItemsChange(!skipEarlierItems)}
            >
              <span>{t("collections:add_dialog.skip_earlier_items")}</span>
              {skipEarlierItems && <Icon name="check" className="icon-sm" />}
            </Menu.Item>
          </>
        )}
      </Menu.Content>
    </Menu>
  );
}
