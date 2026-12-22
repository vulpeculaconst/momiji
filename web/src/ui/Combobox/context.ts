import type { PointerEvent as ReactPointerEvent, RefObject } from "react";
import { createContext, useContext } from "react";
import type { PopoverAlign, PopoverPlacement } from "../Popover/useAnchorPopover";

export type ComboboxAlign = PopoverAlign;
export type ComboboxPlacement = PopoverPlacement;
export type ComboboxActiveSource = "keyboard" | "pointer" | "auto";

export interface ComboboxOptionRecord {
  id: string;
  element: HTMLElement;
  value: string;
  disabled: boolean;
  closeOnSelect?: boolean;
  onSelect?: (value: string) => void;
}

export interface ComboboxContextValue {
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
  closeOnSelect: boolean;
  getInputValue: () => string;
  setOpen: (open: boolean) => void;
  openPopup: (initialActiveValue?: string) => void;
  closePopup: () => void;
  dismissAndFocusInput: () => void;
  consumeFocusOpenSuppression: () => boolean;
  clearInput: () => void;
  setInputValueFromInput: (value: string) => void;
  setActiveValue: (value: string | null, source?: ComboboxActiveSource) => void;
  setActiveFromPointer: (value: string, event: ReactPointerEvent<HTMLElement>) => void;
  syncOptions: () => void;
  registerOption: (id: string, record: ComboboxOptionRecord) => void;
  unregisterOption: (id: string) => void;
  updateOption: (id: string, value: string, disabled: boolean) => void;
  selectOption: (record: ComboboxOptionRecord) => void;
}

export const ComboboxContext = createContext<ComboboxContextValue | null>(null);

export function useComboboxContext(componentName: string): ComboboxContextValue {
  const ctx = useContext(ComboboxContext);
  if (!ctx) {
    throw new Error(`${componentName} must be used within Combobox`);
  }
  return ctx;
}

export function useOptionalComboboxContext(): ComboboxContextValue | null {
  return useContext(ComboboxContext);
}

export function sanitizeComboboxId(rawId: string, fallback: string): string {
  return rawId.replace(/[^a-zA-Z0-9_-]/g, "") || fallback;
}
