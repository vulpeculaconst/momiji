import "./Option.css";
import {
  type HTMLAttributes,
  type MouseEvent as ReactMouseEvent,
  type ReactNode,
  type PointerEvent as ReactPointerEvent,
  type Ref,
  useCallback,
  useId,
  useLayoutEffect,
  useRef,
} from "react";
import { assignRef } from "../assignRef";
import {
  type ComboboxOptionRecord,
  sanitizeComboboxId,
  useOptionalComboboxContext,
} from "../Combobox/context";

export interface OptionProps
  extends Omit<HTMLAttributes<HTMLDivElement>, "children" | "onSelect" | "role"> {
  ref?: Ref<HTMLDivElement>;
  /** Required when rendered inside a Combobox; registers the option value. */
  value?: string;
  /**
   * Explicit active state for standalone listboxes; also drives aria-selected when neither
   * `selected` nor `aria-selected` is supplied. Combobox context owns active/selected inside Combobox.
   */
  active?: boolean;
  /**
   * Explicit aria-selected state for standalone listboxes. Combobox context owns
   * active/selected inside Combobox.
   */
  selected?: boolean;
  disabled?: boolean;
  /** Per-option close override when used inside Combobox. */
  closeOnSelect?: boolean;
  /** Selection callback when used inside Combobox. */
  onSelect?: (value: string) => void;
  trailing?: ReactNode;
  children?: ReactNode;
}

/**
 * Shared option-row primitive. Inside a Combobox it registers itself for keyboard and
 * pointer selection; outside a Combobox it renders an explicit listbox option whose ARIA,
 * keyboard, and selection behavior stays with the caller. Children must be non-interactive.
 */
export function Option({
  ref,
  value,
  active = false,
  selected,
  disabled = false,
  closeOnSelect,
  onSelect,
  trailing,
  className,
  children,
  id,
  tabIndex,
  onClick,
  onPointerDown,
  onPointerMove,
  "aria-disabled": ariaDisabled,
  "aria-selected": ariaSelected,
  ...rest
}: OptionProps) {
  const ctx = useOptionalComboboxContext();
  const generatedId = useId();
  const optionId =
    id ?? (ctx ? `momiji-combobox-option-${sanitizeComboboxId(generatedId, "0")}` : undefined);
  const optionValue = value ?? "";
  const resolvedDisabled = disabled || ariaDisabled === true || ariaDisabled === "true";
  const elementRef = useRef<HTMLDivElement | null>(null);
  const recordRef = useRef<ComboboxOptionRecord | null>(null);
  const latestRef = useRef({
    value: optionValue,
    disabled: resolvedDisabled,
    closeOnSelect,
    onSelect,
  });
  latestRef.current = { value: optionValue, disabled: resolvedDisabled, closeOnSelect, onSelect };

  const { registerOption, unregisterOption, updateOption, syncOptions } = ctx ?? {};

  const setElementRef = useCallback(
    (node: HTMLDivElement | null) => {
      elementRef.current = node;
      assignRef(ref, node);
    },
    [ref],
  );

  useLayoutEffect(() => {
    if (!registerOption || !unregisterOption) {
      return;
    }
    const element = elementRef.current;
    if (!element) {
      return;
    }
    const record: ComboboxOptionRecord = {
      id: optionId ?? "",
      element,
      value: latestRef.current.value,
      disabled: latestRef.current.disabled,
      closeOnSelect: latestRef.current.closeOnSelect,
      onSelect: latestRef.current.onSelect,
    };
    recordRef.current = record;
    registerOption(record.id, record);
    return () => {
      recordRef.current = null;
      unregisterOption(record.id);
    };
  }, [optionId, registerOption, unregisterOption]);

  useLayoutEffect(() => {
    const record = recordRef.current;
    if (!record) {
      return;
    }
    record.closeOnSelect = latestRef.current.closeOnSelect;
    record.onSelect = latestRef.current.onSelect;
    syncOptions?.();
  });

  useLayoutEffect(() => {
    if (!updateOption) {
      return;
    }
    updateOption(optionId ?? "", optionValue, resolvedDisabled);
  }, [optionId, optionValue, resolvedDisabled, updateOption]);

  if (ctx && value === undefined) {
    throw new Error('Option requires a "value" prop inside a Combobox.');
  }

  const isActive = ctx ? ctx.activeOption?.id === optionId : active;
  const resolvedSelected = ctx ? isActive : (selected ?? ariaSelected ?? active);

  const handlePointerDown = (event: ReactPointerEvent<HTMLDivElement>) => {
    if (resolvedDisabled) {
      event.preventDefault();
      return;
    }
    onPointerDown?.(event);
    if (!ctx) {
      return;
    }
    event.preventDefault();
  };

  const handlePointerMove = (event: ReactPointerEvent<HTMLDivElement>) => {
    onPointerMove?.(event);
    if (!ctx || event.defaultPrevented || resolvedDisabled) {
      return;
    }
    ctx.setActiveFromPointer(optionValue, event);
  };

  const handleClick = (event: ReactMouseEvent<HTMLDivElement>) => {
    if (resolvedDisabled) {
      event.preventDefault();
      return;
    }
    onClick?.(event);
    if (!ctx || event.defaultPrevented) {
      return;
    }
    const record = recordRef.current;
    if (record) {
      ctx.selectOption(record);
    }
  };

  const classes = ["option", ctx ? "momiji-combobox-option" : undefined, className]
    .filter(Boolean)
    .join(" ");

  return (
    // biome-ignore lint/a11y/useKeyWithClickEvents: keyboard selection is owned by the surrounding combobox/input via aria-activedescendant; option rows stay non-focusable
    <div
      {...rest}
      ref={setElementRef}
      id={optionId}
      role="option"
      tabIndex={ctx ? -1 : tabIndex}
      aria-selected={resolvedSelected}
      aria-disabled={resolvedDisabled ? true : ariaDisabled}
      data-active={isActive ? "true" : undefined}
      className={classes}
      onPointerDown={handlePointerDown}
      onPointerMove={handlePointerMove}
      onClick={handleClick}
    >
      {children}
      {trailing !== undefined && trailing !== null && trailing !== false && (
        <span className="option-trailing">{trailing}</span>
      )}
    </div>
  );
}
