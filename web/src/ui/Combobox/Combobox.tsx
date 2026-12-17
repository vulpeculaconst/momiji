import "./Combobox.css";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import {
  createContext,
  type HTMLAttributes,
  type InputHTMLAttributes,
  type ChangeEvent as ReactChangeEvent,
  type FocusEvent as ReactFocusEvent,
  type KeyboardEvent as ReactKeyboardEvent,
  type ReactNode,
  type PointerEvent as ReactPointerEvent,
  type Ref,
  type RefObject,
  useCallback,
  useContext,
  useEffect,
  useId,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import { FieldInputFrame, useOptionalFormField } from "../FormField/FormField";
import type { IconName } from "../Icon/Icon";
import {
  type PopoverAlign,
  type PopoverPlacement,
  useAnchorPopover,
} from "../Popover/useAnchorPopover";

export type ComboboxAlign = PopoverAlign;
export type ComboboxPlacement = PopoverPlacement;

export interface ComboboxProps {
  inputValue?: string;
  defaultInputValue?: string;
  onInputValueChange?: (value: string) => void;
  open?: boolean;
  defaultOpen?: boolean;
  onOpenChange?: (open: boolean) => void;
  activeValue?: string | null;
  onActiveValueChange?: (value: string | null) => void;
  autoHighlight?: boolean;
  closeOnSelect?: boolean;
  onSelect?: (value: string) => void;
  disabled?: boolean;
  align?: ComboboxAlign;
  placement?: ComboboxPlacement;
  className?: string;
  children: ReactNode;
}

export interface ComboboxInputProps
  extends Omit<
    InputHTMLAttributes<HTMLInputElement>,
    "value" | "defaultValue" | "onChange" | "role" | "type"
  > {
  ref?: Ref<HTMLInputElement>;
  startIcon?: IconName;
  onClear?: () => void;
  clearLabel?: string;
}

export interface ComboboxPopoverProps {
  matchAnchorWidth?: boolean;
  className?: string;
  children: ReactNode;
}

export interface ComboboxListboxProps extends Omit<HTMLAttributes<HTMLDivElement>, "role" | "id"> {
  ariaLabel?: string;
  ariaLabelledBy?: string;
}

export interface ComboboxGroupProps extends Omit<HTMLAttributes<HTMLDivElement>, "role"> {
  label?: ReactNode;
}

/**
 * Non-focusable listbox option row. `value` must be unique within the enclosing Combobox,
 * and any explicit `id` must also be unique. Duplicate values or ids throw a descriptive error
 * during registration/update rather than silently corrupting navigation or selection.
 */
export interface ComboboxOptionProps
  extends Omit<HTMLAttributes<HTMLDivElement>, "role" | "onSelect" | "aria-disabled"> {
  ref?: Ref<HTMLDivElement>;
  value: string;
  disabled?: boolean;
  closeOnSelect?: boolean;
  onSelect?: (value: string) => void;
}

export interface ComboboxStatusProps extends Omit<HTMLAttributes<HTMLDivElement>, "role"> {
  children?: ReactNode;
}

export type ComboboxEmptyProps = HTMLAttributes<HTMLDivElement>;

type ActiveSource = "keyboard" | "pointer" | "auto";

interface ComboboxOptionRecord {
  id: string;
  element: HTMLElement;
  value: string;
  disabled: boolean;
  closeOnSelect?: boolean;
  onSelect?: (value: string) => void;
}

interface ComboboxContextValue {
  baseId: string;
  inputId: string;
  listboxId: string;
  panelId: string;
  inputRef: RefObject<HTMLInputElement | null>;
  anchorRef: RefObject<HTMLElement | null>;
  panelRef: RefObject<HTMLElement | null>;
  inputValue: string;
  isOpen: boolean;
  disabled: boolean;
  align: ComboboxAlign;
  placement: ComboboxPlacement;
  options: readonly ComboboxOptionRecord[];
  enabledOptions: readonly ComboboxOptionRecord[];
  activeOption: ComboboxOptionRecord | null;
  activeValue: string | null;
  closeOnSelect: boolean;
  getInputValue: () => string;
  setOpen: (open: boolean) => void;
  openPopup: (initialActiveValue?: string) => void;
  closePopup: () => void;
  clearInput: () => void;
  setInputValueFromInput: (value: string) => void;
  setActiveValue: (value: string | null, source?: ActiveSource) => void;
  setActiveFromPointer: (value: string, event: ReactPointerEvent<HTMLElement>) => void;
  syncOptions: () => void;
  registerOption: (id: string, record: ComboboxOptionRecord) => void;
  unregisterOption: (id: string) => void;
  updateOption: (id: string, value: string, disabled: boolean) => void;
  selectOption: (record: ComboboxOptionRecord) => void;
}

const ComboboxContext = createContext<ComboboxContextValue | null>(null);

function useComboboxContext(componentName: string): ComboboxContextValue {
  const ctx = useContext(ComboboxContext);
  if (!ctx) {
    throw new Error(`${componentName} must be used within Combobox`);
  }
  return ctx;
}

function sanitizeId(rawId: string, fallback: string): string {
  return rawId.replace(/[^a-zA-Z0-9_-]/g, "") || fallback;
}

function assignRef<T>(ref: Ref<T> | undefined, node: T | null) {
  if (typeof ref === "function") {
    ref(node);
    return;
  }
  if (ref) {
    ref.current = node;
  }
}

function ComboboxRoot({
  inputValue: inputValueProp,
  defaultInputValue = "",
  onInputValueChange,
  open: openProp,
  defaultOpen = false,
  onOpenChange,
  activeValue: activeValueProp,
  onActiveValueChange,
  autoHighlight = true,
  closeOnSelect = true,
  onSelect,
  disabled = false,
  align = "start",
  placement = "bottom",
  className,
  children,
}: ComboboxProps) {
  const baseId = sanitizeId(useId(), "combobox");
  const inputId = `${baseId}-input`;
  const listboxId = `${baseId}-listbox`;
  const panelId = `${baseId}-popover`;

  const inputRef = useRef<HTMLInputElement | null>(null);
  const anchorRef = useRef<HTMLElement | null>(null);
  const panelRef = useRef<HTMLElement | null>(null);

  const [internalInputValue, setInternalInputValue] = useState(defaultInputValue);
  const isInputControlled = inputValueProp !== undefined;
  const inputValue = isInputControlled ? inputValueProp : internalInputValue;
  const inputValueRef = useRef(inputValue);
  inputValueRef.current = inputValue;

  const [internalOpen, setInternalOpen] = useState(defaultOpen);
  const isOpenControlled = openProp !== undefined;
  const isOpen = isOpenControlled ? openProp : internalOpen;
  const isOpenRef = useRef(isOpen);
  isOpenRef.current = isOpen;

  const onOpenChangeRef = useRef(onOpenChange);
  onOpenChangeRef.current = onOpenChange;
  const onInputValueChangeRef = useRef(onInputValueChange);
  onInputValueChangeRef.current = onInputValueChange;
  const onActiveValueChangeRef = useRef(onActiveValueChange);
  onActiveValueChangeRef.current = onActiveValueChange;
  const onSelectRef = useRef(onSelect);
  onSelectRef.current = onSelect;

  const setOpen = useCallback(
    (next: boolean) => {
      if (disabled && next) {
        return;
      }
      if (isOpenRef.current === next) {
        return;
      }
      isOpenRef.current = next;
      if (!isOpenControlled) {
        setInternalOpen(next);
      }
      onOpenChangeRef.current?.(next);
    },
    [disabled, isOpenControlled],
  );

  const closePopup = useCallback(() => setOpen(false), [setOpen]);

  const setInputValue = useCallback(
    (next: string) => {
      const changed = next !== inputValueRef.current;
      if (!isInputControlled) {
        setInternalInputValue(next);
      }
      inputValueRef.current = next;
      if (changed) {
        onInputValueChangeRef.current?.(next);
      }
    },
    [isInputControlled],
  );

  const setInputValueFromInput = useCallback(
    (next: string) => {
      setInputValue(next);
      if (disabled) {
        return;
      }
      if (next.trim().length > 0) {
        setOpen(true);
      } else {
        setOpen(false);
      }
    },
    [disabled, setInputValue, setOpen],
  );

  const getInputValue = useCallback(() => inputValueRef.current, []);

  const [options, setOptions] = useState<ComboboxOptionRecord[]>([]);
  const optionsRef = useRef<ComboboxOptionRecord[]>([]);
  const registryRef = useRef(new Map<string, ComboboxOptionRecord>());

  const syncOptions = useCallback((force = false) => {
    const next = Array.from(registryRef.current.values());
    next.sort((a, b) => {
      if (a.element === b.element) {
        return 0;
      }
      const position = a.element.compareDocumentPosition(b.element);
      if (position & Node.DOCUMENT_POSITION_FOLLOWING) {
        return -1;
      }
      if (position & Node.DOCUMENT_POSITION_PRECEDING) {
        return 1;
      }
      return 0;
    });
    const previous = optionsRef.current;
    if (
      !force &&
      previous.length === next.length &&
      previous.every((record, index) => record === next[index])
    ) {
      return;
    }
    optionsRef.current = next;
    setOptions(next);
  }, []);

  const assertUniqueOption = useCallback(
    (id: string, value: string, record: ComboboxOptionRecord) => {
      for (const existing of registryRef.current.values()) {
        if (existing === record) {
          continue;
        }
        if (existing.id === id) {
          throw new Error(`Combobox.Option id "${id}" must be unique within a Combobox.`);
        }
        if (existing.value === value) {
          throw new Error(`Combobox.Option value "${value}" must be unique within a Combobox.`);
        }
      }
    },
    [],
  );

  const registerOption = useCallback(
    (id: string, record: ComboboxOptionRecord) => {
      assertUniqueOption(id, record.value, record);
      registryRef.current.set(id, record);
      syncOptions();
    },
    [assertUniqueOption, syncOptions],
  );

  const unregisterOption = useCallback(
    (id: string) => {
      if (!registryRef.current.has(id)) {
        return;
      }
      registryRef.current.delete(id);
      syncOptions();
    },
    [syncOptions],
  );

  const updateOption = useCallback(
    (id: string, value: string, optionDisabled: boolean) => {
      const record = registryRef.current.get(id);
      if (!record) {
        return;
      }
      if (record.value === value && record.disabled === optionDisabled) {
        return;
      }
      assertUniqueOption(id, value, record);
      record.value = value;
      record.disabled = optionDisabled;
      syncOptions(true);
    },
    [assertUniqueOption, syncOptions],
  );

  const [internalActiveValue, setInternalActiveValue] = useState<string | null>(null);
  const isActiveControlled = activeValueProp !== undefined;
  const resolvedActiveValue = isActiveControlled ? (activeValueProp ?? null) : internalActiveValue;
  const enabledOptions = useMemo(() => options.filter((option) => !option.disabled), [options]);
  const activeOption = useMemo(
    () =>
      resolvedActiveValue != null
        ? (enabledOptions.find((option) => option.value === resolvedActiveValue) ?? null)
        : null,
    [enabledOptions, resolvedActiveValue],
  );

  const commitActive = useCallback(
    (next: string | null) => {
      if (!isActiveControlled) {
        setInternalActiveValue(next);
      }
      onActiveValueChangeRef.current?.(next);
    },
    [isActiveControlled],
  );

  const clearInput = useCallback(() => {
    setInputValue("");
    setOpen(false);
    const current = isActiveControlled ? (activeValueProp ?? null) : internalActiveValue;
    if (current !== null) {
      commitActive(null);
    }
  }, [
    activeValueProp,
    commitActive,
    internalActiveValue,
    isActiveControlled,
    setInputValue,
    setOpen,
  ]);

  const pendingOpenActiveRef = useRef<string | null>(null);
  const modalityRef = useRef<"keyboard" | "pointer">("keyboard");
  const openPopup = useCallback(
    (initialActiveValue?: string) => {
      if (initialActiveValue !== undefined) {
        pendingOpenActiveRef.current = initialActiveValue;
        modalityRef.current = "keyboard";
        const current = isActiveControlled ? (activeValueProp ?? null) : internalActiveValue;
        if (initialActiveValue !== current) {
          commitActive(initialActiveValue);
        }
      }
      setOpen(true);
    },
    [activeValueProp, commitActive, internalActiveValue, isActiveControlled, setOpen],
  );

  const setActiveValue = useCallback(
    (value: string | null, source: ActiveSource = "auto") => {
      if (source === "keyboard" || source === "pointer") {
        modalityRef.current = source;
      }
      const current = isActiveControlled ? (activeValueProp ?? null) : internalActiveValue;
      if (value === current) {
        return;
      }
      commitActive(value);
    },
    [activeValueProp, commitActive, internalActiveValue, isActiveControlled],
  );

  const lastPointerRef = useRef<{ x: number; y: number } | null>(null);
  const setActiveFromPointer = useCallback(
    (value: string, event: ReactPointerEvent<HTMLElement>) => {
      const { clientX, clientY } = event;
      if (typeof clientX === "number" && typeof clientY === "number") {
        const last = lastPointerRef.current;
        if (last && last.x === clientX && last.y === clientY) {
          return;
        }
        lastPointerRef.current = { x: clientX, y: clientY };
      }
      setActiveValue(value, "pointer");
    },
    [setActiveValue],
  );

  const prevOpenRef = useRef(false);
  useEffect(() => {
    const justOpened = isOpen && !prevOpenRef.current;
    prevOpenRef.current = isOpen;
    if (!isOpen) {
      pendingOpenActiveRef.current = null;
      return;
    }
    const current = resolvedActiveValue;
    if (justOpened) {
      const pending = pendingOpenActiveRef.current;
      pendingOpenActiveRef.current = null;
      if (pending != null && enabledOptions.some((option) => option.value === pending)) {
        return;
      }
      if (autoHighlight) {
        const next = enabledOptions[0]?.value ?? null;
        if (next !== current) {
          commitActive(next);
        }
        return;
      }
    }
    const valid = current != null && enabledOptions.some((option) => option.value === current);
    if (valid) {
      return;
    }
    const next = autoHighlight ? (enabledOptions[0]?.value ?? null) : null;
    if (next !== current) {
      commitActive(next);
    }
  }, [isOpen, autoHighlight, enabledOptions, resolvedActiveValue, commitActive]);

  useEffect(() => {
    if (!disabled) {
      return;
    }
    if (isOpen) {
      setOpen(false);
    }
    const current = isActiveControlled ? (activeValueProp ?? null) : internalActiveValue;
    if (current !== null) {
      commitActive(null);
    }
  }, [
    activeValueProp,
    commitActive,
    disabled,
    internalActiveValue,
    isActiveControlled,
    isOpen,
    setOpen,
  ]);

  useEffect(() => {
    if (!isOpen || !activeOption) {
      return;
    }
    if (modalityRef.current !== "keyboard") {
      return;
    }
    const element = activeOption.element;
    if (typeof element.scrollIntoView === "function") {
      element.scrollIntoView({ block: "nearest" });
    }
  }, [isOpen, activeOption]);

  const selectOption = useCallback(
    (record: ComboboxOptionRecord) => {
      if (record.disabled) {
        return;
      }
      record.onSelect?.(record.value);
      onSelectRef.current?.(record.value);
      const shouldClose = record.closeOnSelect ?? closeOnSelect;
      if (shouldClose) {
        closePopup();
      }
    },
    [closeOnSelect, closePopup],
  );

  const contextValue = useMemo<ComboboxContextValue>(
    () => ({
      baseId,
      inputId,
      listboxId,
      panelId,
      inputRef,
      anchorRef,
      panelRef,
      inputValue,
      isOpen,
      disabled,
      align,
      placement,
      options,
      enabledOptions,
      activeOption,
      activeValue: resolvedActiveValue,
      closeOnSelect,
      getInputValue,
      setOpen,
      openPopup,
      closePopup,
      clearInput,
      setInputValueFromInput,
      setActiveValue,
      setActiveFromPointer,
      syncOptions,
      registerOption,
      unregisterOption,
      updateOption,
      selectOption,
    }),
    [
      activeOption,
      align,
      baseId,
      clearInput,
      closeOnSelect,
      closePopup,
      disabled,
      enabledOptions,
      getInputValue,
      inputId,
      inputValue,
      isOpen,
      listboxId,
      openPopup,
      options,
      panelId,
      placement,
      registerOption,
      resolvedActiveValue,
      selectOption,
      setActiveFromPointer,
      setActiveValue,
      setInputValueFromInput,
      setOpen,
      syncOptions,
      unregisterOption,
      updateOption,
    ],
  );

  return (
    <ComboboxContext.Provider value={contextValue}>
      <div className={className ? `momiji-combobox ${className}` : "momiji-combobox"}>
        {children}
      </div>
    </ComboboxContext.Provider>
  );
}

function ComboboxInput({
  id,
  className,
  ref,
  startIcon,
  onClear,
  clearLabel,
  disabled: disabledProp,
  onKeyDown,
  onFocus,
  "aria-invalid": ariaInvalid,
  "aria-describedby": ariaDescribedBy,
  autoComplete = "off",
  inputMode = "search",
  ...rest
}: ComboboxInputProps) {
  const ctx = useComboboxContext("Combobox.Input");
  const formField = useOptionalFormField();
  const resolvedDisabled = Boolean(ctx.disabled || disabledProp || formField?.disabled);
  const inputId = id ?? formField?.inputId ?? ctx.inputId;
  const resolvedAriaInvalid = ariaInvalid ?? (formField?.isInvalid || undefined);
  const resolvedAriaDescribedBy = formField
    ? formField.getDescribedBy(ariaDescribedBy)
    : ariaDescribedBy;
  const { inputRef, anchorRef } = ctx;

  const setInputElementRef = useCallback(
    (node: HTMLInputElement | null) => {
      inputRef.current = node;
      assignRef(ref, node);
    },
    [inputRef, ref],
  );

  const handleChange = (event: ReactChangeEvent<HTMLInputElement>) => {
    if (resolvedDisabled) {
      return;
    }
    ctx.setInputValueFromInput(event.target.value);
  };

  const handleClear = () => {
    ctx.clearInput();
    onClear?.();
  };

  const handleFocus = (event: ReactFocusEvent<HTMLInputElement>) => {
    onFocus?.(event);
    if (event.defaultPrevented || resolvedDisabled) {
      return;
    }
    if (ctx.getInputValue().trim().length > 0) {
      ctx.openPopup();
    }
  };

  const handleKeyDown = (event: ReactKeyboardEvent<HTMLInputElement>) => {
    onKeyDown?.(event);
    if (event.defaultPrevented || resolvedDisabled) {
      return;
    }
    if (isImeComposingEvent(event.nativeEvent)) {
      return;
    }

    const enabled = ctx.enabledOptions;
    const key = event.key;

    if (key === "Escape") {
      if (ctx.isOpen) {
        event.preventDefault();
        event.stopPropagation();
        ctx.closePopup();
        return;
      }
      if (ctx.getInputValue().length > 0) {
        event.preventDefault();
        event.stopPropagation();
        handleClear();
      }
      return;
    }

    if (key === "ArrowDown" || key === "ArrowUp") {
      if (!ctx.isOpen) {
        if (enabled.length === 0) {
          return;
        }
        const next = key === "ArrowUp" ? enabled[enabled.length - 1] : enabled[0];
        if (!next) {
          return;
        }
        event.preventDefault();
        ctx.openPopup(next.value);
        return;
      }
      if (enabled.length === 0) {
        event.preventDefault();
        return;
      }
      event.preventDefault();
      const currentIndex = ctx.activeOption
        ? enabled.findIndex((option) => option.id === ctx.activeOption?.id)
        : -1;
      const nextIndex =
        key === "ArrowDown"
          ? currentIndex < 0
            ? 0
            : (currentIndex + 1) % enabled.length
          : currentIndex < 0
            ? enabled.length - 1
            : (currentIndex - 1 + enabled.length) % enabled.length;
      const nextOption = enabled[nextIndex];
      if (!nextOption) {
        return;
      }
      ctx.setActiveValue(nextOption.value, "keyboard");
      return;
    }

    if (!ctx.isOpen) {
      return;
    }

    if (key === "Home" || key === "End") {
      if (enabled.length === 0) {
        return;
      }
      const next = key === "Home" ? enabled[0] : enabled[enabled.length - 1];
      if (!next) {
        return;
      }
      event.preventDefault();
      ctx.setActiveValue(next.value, "keyboard");
      return;
    }

    if (key === "Enter") {
      if (!ctx.activeOption) {
        return;
      }
      event.preventDefault();
      ctx.selectOption(ctx.activeOption);
      return;
    }

    if (key === "Tab") {
      ctx.closePopup();
    }
  };

  return (
    <FieldInputFrame
      {...rest}
      ref={setInputElementRef}
      frameRef={anchorRef}
      id={inputId}
      type="text"
      inputMode={inputMode}
      autoComplete={autoComplete}
      className={className ? `momiji-combobox-input ${className}` : "momiji-combobox-input"}
      role="combobox"
      aria-autocomplete="list"
      aria-haspopup="listbox"
      aria-expanded={ctx.isOpen}
      aria-controls={ctx.listboxId}
      aria-activedescendant={ctx.isOpen && ctx.activeOption ? ctx.activeOption.id : undefined}
      aria-invalid={resolvedAriaInvalid}
      aria-describedby={resolvedAriaDescribedBy}
      value={ctx.inputValue}
      disabled={resolvedDisabled}
      startIcon={startIcon}
      clearLabel={clearLabel}
      onClear={onClear ? handleClear : undefined}
      onChange={handleChange}
      onKeyDown={handleKeyDown}
      onFocus={handleFocus}
    />
  );
}

function ComboboxPopover({ matchAnchorWidth = true, className, children }: ComboboxPopoverProps) {
  const ctx = useComboboxContext("Combobox.Popover");
  const { inputRef, anchorRef, panelRef, setOpen, isOpen, align, placement } = ctx;
  const { useNativePopover, resolvedPlacement, handleToggle } = useAnchorPopover({
    align,
    placement,
    open: isOpen,
    onOpenChange: setOpen,
    triggerRef: inputRef,
    anchorRef,
    panelRef,
    gapPx: 4,
    fallbackPanelHeight: 320,
    matchTriggerMinWidth: matchAnchorWidth,
    closeOnEscape: false,
    closeOnOutsidePointerDown: true,
    popoverMode: "manual",
  });

  return (
    <section
      ref={panelRef}
      id={ctx.panelId}
      className={className ? `momiji-combobox-popover ${className}` : "momiji-combobox-popover"}
      popover={useNativePopover ? "manual" : undefined}
      data-align={align}
      data-placement={placement}
      data-resolved-placement={resolvedPlacement}
      data-match-anchor={matchAnchorWidth ? "true" : undefined}
      data-open={!useNativePopover && isOpen ? "true" : undefined}
      hidden={!useNativePopover && !isOpen ? true : undefined}
      onToggle={useNativePopover ? handleToggle : undefined}
    >
      {children}
    </section>
  );
}

function ComboboxListbox({
  ariaLabel,
  ariaLabelledBy,
  "aria-label": ariaLabelAttr,
  "aria-labelledby": ariaLabelledByAttr,
  className,
  children,
  ...rest
}: ComboboxListboxProps) {
  const ctx = useComboboxContext("Combobox.Listbox");
  const resolvedAriaLabel = ariaLabel ?? ariaLabelAttr;
  const resolvedAriaLabelledBy = ariaLabelledBy ?? ariaLabelledByAttr;

  return (
    <div
      {...rest}
      id={ctx.listboxId}
      role="listbox"
      aria-label={resolvedAriaLabel}
      aria-labelledby={resolvedAriaLabelledBy}
      className={className ? `momiji-combobox-listbox ${className}` : "momiji-combobox-listbox"}
    >
      {children}
    </div>
  );
}

function ComboboxGroup({
  label,
  className,
  children,
  "aria-label": ariaLabel,
  "aria-labelledby": ariaLabelledBy,
  ...rest
}: ComboboxGroupProps) {
  const labelId = `${sanitizeId(useId(), "group")}-label`;
  const hasLabel = label !== undefined && label !== null && label !== false;
  const resolvedLabelledBy = ariaLabelledBy ?? (hasLabel ? labelId : undefined);
  const resolvedAriaLabel = !resolvedLabelledBy ? ariaLabel : undefined;

  return (
    // biome-ignore lint/a11y/useSemanticElements: ARIA group inside a custom combobox listbox
    <div
      {...rest}
      role="group"
      aria-label={resolvedAriaLabel}
      aria-labelledby={resolvedLabelledBy}
      className={className ? `momiji-combobox-group ${className}` : "momiji-combobox-group"}
    >
      {hasLabel && (
        <div id={labelId} className="field-kicker momiji-combobox-group-label">
          {label}
        </div>
      )}
      {children}
    </div>
  );
}

function ComboboxOption({
  value,
  disabled = false,
  closeOnSelect,
  onSelect,
  id,
  className,
  children,
  ref,
  onPointerMove,
  onPointerDown,
  onClick,
  ...rest
}: ComboboxOptionProps) {
  const ctx = useComboboxContext("Combobox.Option");
  const {
    registerOption,
    unregisterOption,
    updateOption,
    syncOptions,
    setActiveFromPointer,
    selectOption,
  } = ctx;
  const generatedId = useId();
  const optionId = id ?? `momiji-combobox-option-${sanitizeId(generatedId, "0")}`;
  const elementRef = useRef<HTMLDivElement | null>(null);
  const recordRef = useRef<ComboboxOptionRecord | null>(null);
  const latestRef = useRef({ value, disabled, closeOnSelect, onSelect });
  latestRef.current = { value, disabled, closeOnSelect, onSelect };

  const setElementRef = useCallback(
    (node: HTMLDivElement | null) => {
      elementRef.current = node;
      assignRef(ref, node);
    },
    [ref],
  );

  useLayoutEffect(() => {
    const element = elementRef.current;
    if (!element) {
      return;
    }
    const record: ComboboxOptionRecord = {
      id: optionId,
      element,
      value: latestRef.current.value,
      disabled: latestRef.current.disabled,
      closeOnSelect: latestRef.current.closeOnSelect,
      onSelect: latestRef.current.onSelect,
    };
    recordRef.current = record;
    registerOption(optionId, record);
    return () => {
      recordRef.current = null;
      unregisterOption(optionId);
    };
  }, [optionId, registerOption, unregisterOption]);

  useLayoutEffect(() => {
    const record = recordRef.current;
    if (!record) {
      return;
    }
    record.closeOnSelect = latestRef.current.closeOnSelect;
    record.onSelect = latestRef.current.onSelect;
    syncOptions();
  });

  useLayoutEffect(() => {
    updateOption(optionId, value, disabled);
  }, [optionId, value, disabled, updateOption]);

  const isActive = ctx.activeOption?.id === optionId;

  return (
    // biome-ignore lint/a11y/useKeyWithClickEvents: keyboard selection is owned by the combobox input via aria-activedescendant; option rows stay non-focusable
    <div
      {...rest}
      ref={setElementRef}
      id={optionId}
      role="option"
      tabIndex={-1}
      aria-selected={isActive}
      aria-disabled={disabled || undefined}
      data-active={isActive ? "true" : undefined}
      className={className ? `momiji-combobox-option ${className}` : "momiji-combobox-option"}
      onPointerDown={(event) => {
        onPointerDown?.(event);
        event.preventDefault();
      }}
      onPointerMove={(event) => {
        onPointerMove?.(event);
        if (event.defaultPrevented || disabled) {
          return;
        }
        setActiveFromPointer(value, event);
      }}
      onClick={(event) => {
        onClick?.(event);
        if (event.defaultPrevented || disabled) {
          return;
        }
        const record = recordRef.current;
        if (record) {
          selectOption(record);
        }
      }}
    >
      {children}
    </div>
  );
}

function ComboboxStatus({ className, children, ...rest }: ComboboxStatusProps) {
  return (
    <div
      {...rest}
      role="status"
      aria-live="polite"
      aria-atomic="true"
      className={
        className ? `momiji-combobox-status ${className}` : "momiji-combobox-status visually-hidden"
      }
    >
      {children}
    </div>
  );
}

function ComboboxEmpty({ className, children, ...rest }: ComboboxEmptyProps) {
  return (
    <div
      {...rest}
      className={className ? `momiji-combobox-empty ${className}` : "momiji-combobox-empty"}
    >
      {children}
    </div>
  );
}

/**
 * Compound async searchable combobox primitive owning ARIA wiring, Top-Layer popup
 * positioning, DOM-order option registration, active-option navigation, IME guards,
 * pointer/keyboard modality, scroll management, and dismissal semantics.
 */
export const Combobox = Object.assign(ComboboxRoot, {
  Input: ComboboxInput,
  Popover: ComboboxPopover,
  Listbox: ComboboxListbox,
  Group: ComboboxGroup,
  Option: ComboboxOption,
  Status: ComboboxStatus,
  Empty: ComboboxEmpty,
});
