import "./Tabs.css";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import { type KeyboardEvent as ReactKeyboardEvent, type ReactNode, useId, useRef } from "react";
import { Icon, type IconName } from "../Icon/Icon";

export interface TabItem<T extends string = string> {
  id: T;
  label: string;
  icon?: IconName;
  count?: number;
  disabled?: boolean;
}

export interface TabsProps<T extends string = string> {
  items: readonly TabItem<T>[];
  value: T;
  onChange: (value: T) => void;
  ariaLabel?: string;
  ariaLabelledBy?: string;
  idBase?: string;
  panelId?: string;
  bordered?: boolean;
  endSlot?: ReactNode;
  className?: string;
}

export function getTabId(baseId: string, id: string): string {
  return `${baseId}-tab-${id}`;
}

export function getPanelId(baseId: string, id: string): string {
  return `${baseId}-panel-${id}`;
}

/**
 * Accessible WAI-ARIA tab strip built on `.mode-tabs` / `.mode-tab` with squircle hover,
 * 2.5px Vermilion active underline, >= 44x44px hitboxes, optional tabular counts, and `endSlot`.
 */
export function Tabs<T extends string = string>({
  items,
  value,
  onChange,
  ariaLabel,
  ariaLabelledBy,
  idBase,
  panelId,
  bordered = false,
  endSlot,
  className,
}: TabsProps<T>) {
  const generatedBaseId = useId();
  const resolvedBaseId = idBase ?? generatedBaseId;
  const tabRefs = useRef(new Map<number, HTMLButtonElement>());

  const selectedIndex = items.findIndex((item) => item.id === value && !item.disabled);
  const firstEnabledIndex = items.findIndex((item) => !item.disabled);
  const focusableIndex = selectedIndex >= 0 ? selectedIndex : firstEnabledIndex;

  const moveFocus = (currentIndex: number, step: 1 | -1 | "first" | "last") => {
    if (items.length === 0) {
      return;
    }

    let nextIndex = -1;
    if (step === "first") {
      nextIndex = items.findIndex((item) => !item.disabled);
    } else if (step === "last") {
      for (let i = items.length - 1; i >= 0; i--) {
        const item = items[i];
        if (item && !item.disabled) {
          nextIndex = i;
          break;
        }
      }
    } else {
      for (let offset = 1; offset <= items.length; offset++) {
        const candidate = (currentIndex + step * offset + items.length) % items.length;
        const item = items[candidate];
        if (item && !item.disabled) {
          nextIndex = candidate;
          break;
        }
      }
    }

    if (nextIndex < 0) {
      return;
    }
    const target = items[nextIndex];
    if (!target) {
      return;
    }
    tabRefs.current.get(nextIndex)?.focus();
    if (target.id !== value) {
      onChange(target.id);
    }
  };

  const handleKeyDown = (index: number, event: ReactKeyboardEvent<HTMLButtonElement>) => {
    if (isImeComposingEvent(event.nativeEvent) || event.defaultPrevented) {
      return;
    }
    switch (event.key) {
      case "ArrowRight":
        event.preventDefault();
        moveFocus(index, 1);
        break;
      case "ArrowLeft":
        event.preventDefault();
        moveFocus(index, -1);
        break;
      case "Home":
        event.preventDefault();
        moveFocus(index, "first");
        break;
      case "End":
        event.preventDefault();
        moveFocus(index, "last");
        break;
      default:
        break;
    }
  };

  const barClassName = className ? `tabs-bar ${className}` : "tabs-bar";

  return (
    <div className={barClassName} data-bordered={bordered ? "true" : undefined}>
      <div
        role="tablist"
        aria-label={ariaLabel}
        aria-labelledby={ariaLabelledBy}
        className="mode-tabs tabs-list"
      >
        {items.map((item, index) => {
          const isSelected = item.id === value;
          const isDisabled = Boolean(item.disabled);
          return (
            <button
              key={item.id}
              ref={(node) => {
                if (node) {
                  tabRefs.current.set(index, node);
                } else {
                  tabRefs.current.delete(index);
                }
              }}
              id={getTabId(resolvedBaseId, item.id)}
              type="button"
              role="tab"
              aria-selected={isSelected}
              aria-controls={panelId ?? getPanelId(resolvedBaseId, item.id)}
              tabIndex={index === focusableIndex ? 0 : -1}
              disabled={isDisabled}
              className="mode-tab tabs-tab"
              onClick={() => {
                if (!isDisabled) {
                  onChange(item.id);
                }
              }}
              onKeyDown={(event) => handleKeyDown(index, event)}
            >
              <span className="tabs-tab-content">
                {item.icon && <Icon name={item.icon} className="icon-sm" />}
                <span>{item.label}</span>
                {item.count !== undefined && (
                  <>
                    {" "}
                    <span className="tabs-tab-count">{item.count}</span>
                  </>
                )}
              </span>
            </button>
          );
        })}
      </div>
      {endSlot && <div className="tabs-end">{endSlot}</div>}
    </div>
  );
}
