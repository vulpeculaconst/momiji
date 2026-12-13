import "./SegmentedControl.css";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import { type KeyboardEvent as ReactKeyboardEvent, useRef } from "react";
import { Icon, type IconName } from "../Icon/Icon";

export interface SegmentedControlOption<T extends string = string> {
  value: T;
  label: string;
  icon?: IconName;
  disabled?: boolean;
}

export type SegmentedControlSize = "sm" | "md";
export type SegmentedControlMode = "radio" | "toggle";

export interface SegmentedControlProps<T extends string = string> {
  id?: string;
  options: readonly SegmentedControlOption<T>[];
  value: T;
  onChange: (value: T) => void;
  ariaLabel?: string;
  ariaLabelledBy?: string;
  size?: SegmentedControlSize;
  mode?: SegmentedControlMode;
  invalid?: boolean;
  describedBy?: string;
  disabled?: boolean;
  className?: string;
}

/**
 * Accessible segmented control backed by `.btn-strip`, supporting `radio` (roving tabindex +
 * arrow keys) and `toggle` (`aria-pressed`) modes with >= 44x44px touch targets.
 */
export function SegmentedControl<T extends string = string>({
  id,
  options,
  value,
  onChange,
  ariaLabel,
  ariaLabelledBy,
  size = "md",
  mode = "radio",
  invalid = false,
  describedBy,
  disabled = false,
  className,
}: SegmentedControlProps<T>) {
  const buttonRefs = useRef(new Map<number, HTMLButtonElement>());

  const isOptionDisabled = (opt: SegmentedControlOption<T>) => disabled || Boolean(opt.disabled);

  const selectedIndex = options.findIndex((opt) => opt.value === value && !isOptionDisabled(opt));
  const firstEnabledIndex = options.findIndex((opt) => !isOptionDisabled(opt));
  const focusableIndex = selectedIndex >= 0 ? selectedIndex : firstEnabledIndex;

  const moveRadioFocus = (currentIndex: number, step: 1 | -1 | "first" | "last") => {
    if (options.length === 0) {
      return;
    }

    let nextIndex = -1;
    if (step === "first") {
      nextIndex = options.findIndex((opt) => !isOptionDisabled(opt));
    } else if (step === "last") {
      for (let i = options.length - 1; i >= 0; i--) {
        const opt = options[i];
        if (opt && !isOptionDisabled(opt)) {
          nextIndex = i;
          break;
        }
      }
    } else {
      for (let offset = 1; offset <= options.length; offset++) {
        const candidate = (currentIndex + step * offset + options.length) % options.length;
        const opt = options[candidate];
        if (opt && !isOptionDisabled(opt)) {
          nextIndex = candidate;
          break;
        }
      }
    }

    if (nextIndex < 0) {
      return;
    }
    const targetOption = options[nextIndex];
    if (!targetOption) {
      return;
    }
    buttonRefs.current.get(nextIndex)?.focus();
    if (targetOption.value !== value) {
      onChange(targetOption.value);
    }
  };

  const handleRadioKeyDown = (index: number, event: ReactKeyboardEvent<HTMLButtonElement>) => {
    if (disabled || isImeComposingEvent(event.nativeEvent)) {
      return;
    }
    switch (event.key) {
      case "ArrowRight":
      case "ArrowDown":
        event.preventDefault();
        moveRadioFocus(index, 1);
        break;
      case "ArrowLeft":
      case "ArrowUp":
        event.preventDefault();
        moveRadioFocus(index, -1);
        break;
      case "Home":
        event.preventDefault();
        moveRadioFocus(index, "first");
        break;
      case "End":
        event.preventDefault();
        moveRadioFocus(index, "last");
        break;
      default:
        break;
    }
  };

  const classes = className
    ? `btn-strip segmented-control ${className}`
    : "btn-strip segmented-control";

  if (mode === "toggle") {
    return (
      <fieldset
        id={id}
        aria-label={ariaLabel}
        aria-labelledby={ariaLabelledBy}
        aria-invalid={invalid ? "true" : undefined}
        aria-describedby={describedBy}
        aria-disabled={disabled || undefined}
        data-size={size}
        className={classes}
      >
        {options.map((opt) => {
          const optDisabled = isOptionDisabled(opt);
          return (
            <button
              key={opt.value}
              type="button"
              aria-pressed={opt.value === value}
              disabled={optDisabled}
              className="segmented-control-item"
              onClick={() => {
                if (!optDisabled) {
                  onChange(opt.value);
                }
              }}
            >
              {opt.icon && <Icon name={opt.icon} className="icon-sm" />}
              <span>{opt.label}</span>
            </button>
          );
        })}
      </fieldset>
    );
  }

  return (
    <div
      id={id}
      role="radiogroup"
      aria-label={ariaLabel}
      aria-labelledby={ariaLabelledBy}
      aria-invalid={invalid ? "true" : undefined}
      aria-describedby={describedBy}
      aria-disabled={disabled || undefined}
      data-size={size}
      className={classes}
    >
      {options.map((opt, index) => {
        const optDisabled = isOptionDisabled(opt);
        return (
          // biome-ignore lint/a11y/useSemanticElements: WAI-ARIA button-based radio in roving-tabindex segmented strip
          <button
            key={opt.value}
            ref={(node) => {
              if (node) {
                buttonRefs.current.set(index, node);
              } else {
                buttonRefs.current.delete(index);
              }
            }}
            type="button"
            role="radio"
            aria-checked={opt.value === value}
            tabIndex={index === focusableIndex ? 0 : -1}
            disabled={optDisabled}
            className="segmented-control-item"
            onClick={() => {
              if (!optDisabled) {
                onChange(opt.value);
              }
            }}
            onKeyDown={(event) => handleRadioKeyDown(index, event)}
          >
            {opt.icon && <Icon name={opt.icon} className="icon-sm" />}
            <span>{opt.label}</span>
          </button>
        );
      })}
    </div>
  );
}
