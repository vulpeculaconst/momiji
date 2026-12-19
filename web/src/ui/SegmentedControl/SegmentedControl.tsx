import "./SegmentedControl.css";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import { type ReactElement, type KeyboardEvent as ReactKeyboardEvent, useRef } from "react";
import { Icon, type IconName } from "../Icon/Icon";

export interface SegmentedControlOption<T extends string = string> {
  value: T;
  label: string;
  ariaLabel?: string;
  title?: string;
  icon?: IconName;
  disabled?: boolean;
}

export type SegmentedControlSize = "sm" | "md";
export type SegmentedControlMode = "radio" | "toggle";
export type SegmentedControlColumns = 2 | 3 | 4;

interface SegmentedControlBaseProps<T extends string = string> {
  id?: string;
  options: readonly SegmentedControlOption<T>[];
  ariaLabel?: string;
  ariaLabelledBy?: string;
  size?: SegmentedControlSize;
  columns?: SegmentedControlColumns;
  invalid?: boolean;
  describedBy?: string;
  disabled?: boolean;
  className?: string;
}

export interface SingleSegmentedControlProps<T extends string = string>
  extends SegmentedControlBaseProps<T> {
  multiple?: false;
  value: T;
  onChange: (value: T) => void;
  mode?: SegmentedControlMode;
}

export interface MultiSegmentedControlProps<T extends string = string>
  extends SegmentedControlBaseProps<T> {
  multiple: true;
  value: readonly T[];
  onChange: (next: T[]) => void;
  mode?: never;
}

export type SegmentedControlProps<T extends string = string> =
  SingleSegmentedControlProps<T> | MultiSegmentedControlProps<T>;

/**
 * Accessible segmented control backed by `.btn-strip`, supporting single-select `radio`
 * (roving tabindex + arrow keys) / `toggle` (`aria-pressed`), multi-select (`multiple`),
 * and optional 2D grid layouts (`columns`), all with >= 44x44px touch targets.
 */
export function SegmentedControl<T extends string = string>(
  props: MultiSegmentedControlProps<T>,
): ReactElement;
export function SegmentedControl<T extends string = string>(
  props: SingleSegmentedControlProps<T>,
): ReactElement;
export function SegmentedControl<T extends string = string>(
  props: SegmentedControlProps<T>,
): ReactElement {
  const {
    id,
    options,
    ariaLabel,
    ariaLabelledBy,
    size = "md",
    columns,
    invalid = false,
    describedBy,
    disabled = false,
    className,
  } = props;
  const buttonRefs = useRef(new Map<number, HTMLButtonElement>());

  const isOptionDisabled = (opt: SegmentedControlOption<T>) => disabled || Boolean(opt.disabled);

  const classes = className
    ? `btn-strip segmented-control ${className}`
    : "btn-strip segmented-control";

  if (props.multiple) {
    const selectedSet = new Set<T>(props.value);
    const toggleMultiValue = (optionValue: T) => {
      const nextSet = new Set<T>(selectedSet);
      if (nextSet.has(optionValue)) {
        nextSet.delete(optionValue);
      } else {
        nextSet.add(optionValue);
      }
      const next = options.filter((item) => nextSet.has(item.value)).map((item) => item.value);
      props.onChange(next);
    };

    return (
      <fieldset
        id={id}
        aria-label={ariaLabel}
        aria-labelledby={ariaLabelledBy}
        aria-invalid={invalid ? "true" : undefined}
        aria-describedby={describedBy}
        aria-disabled={disabled || undefined}
        data-size={size}
        data-columns={columns}
        className={classes}
      >
        {options.map((opt) => {
          const optDisabled = isOptionDisabled(opt);
          return (
            <button
              key={opt.value}
              type="button"
              aria-label={opt.ariaLabel}
              title={opt.title}
              aria-pressed={selectedSet.has(opt.value)}
              disabled={optDisabled}
              className="segmented-control-item"
              onClick={() => {
                if (!optDisabled) {
                  toggleMultiValue(opt.value);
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

  const { value, onChange, mode = "radio" } = props;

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
        data-columns={columns}
        className={classes}
      >
        {options.map((opt) => {
          const optDisabled = isOptionDisabled(opt);
          return (
            <button
              key={opt.value}
              type="button"
              aria-label={opt.ariaLabel}
              title={opt.title}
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
      data-columns={columns}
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
            aria-label={opt.ariaLabel}
            title={opt.title}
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
