import { isImeComposingEvent } from "@momiji/core/shortcuts";
import {
  type ToggleEvent as ReactToggleEvent,
  type RefObject,
  useCallback,
  useEffect,
  useId,
  useLayoutEffect,
  useRef,
  useState,
} from "react";

export type PopoverAlign = "start" | "end";
export type PopoverPlacement = "bottom" | "top";
export type PopoverMode = "auto" | "manual";

export interface PopoverCapabilities {
  supportsNativePopover: boolean;
  supportsAnchorPositioning: boolean;
}

export interface UseAnchorPopoverOptions {
  align?: PopoverAlign;
  placement?: PopoverPlacement;
  open?: boolean;
  onOpenChange?: (open: boolean) => void;
  triggerRef: RefObject<HTMLElement | null>;
  anchorRef?: RefObject<HTMLElement | null>;
  panelRef: RefObject<HTMLElement | null>;
  gapPx?: number;
  viewportMarginPx?: number;
  fallbackPanelHeight?: number;
  matchTriggerMinWidth?: boolean;
  closeOnEscape?: boolean;
  closeOnOutsidePointerDown?: boolean;
  popoverMode?: PopoverMode;
}

export interface UseAnchorPopoverResult {
  useNativePopover: boolean;
  supportsAnchorPositioning: boolean;
  isOpen: boolean;
  resolvedPlacement: PopoverPlacement;
  triggerId: string;
  panelId: string;
  open: () => void;
  close: () => void;
  toggle: () => void;
  handleToggle: (event: ReactToggleEvent<HTMLElement>) => void;
}

type PopoverPanelElement = HTMLElement & {
  showPopover?: () => void;
  hidePopover?: () => void;
};

const DEFAULT_FALLBACK_MIN_WIDTH_PX = 224;

export function detectPopoverCapabilities(): PopoverCapabilities {
  const supportsNativePopover =
    typeof HTMLElement !== "undefined" && Object.hasOwn(HTMLElement.prototype, "popover");
  const supportsAnchorPositioning =
    typeof CSS !== "undefined" &&
    typeof CSS.supports === "function" &&
    CSS.supports("position-area: block-end") &&
    CSS.supports("anchor-name: --a");
  return { supportsNativePopover, supportsAnchorPositioning };
}

function isPanelPopoverOpen(panelEl: HTMLElement): boolean {
  try {
    return typeof panelEl.matches === "function" && panelEl.matches(":popover-open");
  } catch {
    return false;
  }
}

function showNativePopover(panelEl: PopoverPanelElement | null) {
  if (!panelEl || typeof panelEl.showPopover !== "function" || isPanelPopoverOpen(panelEl)) {
    return;
  }
  try {
    panelEl.showPopover();
  } catch {
    // Ignore when already open or detached.
  }
}

function hideNativePopover(panelEl: PopoverPanelElement | null) {
  if (!panelEl || typeof panelEl.hidePopover !== "function") {
    return;
  }
  try {
    panelEl.hidePopover();
  } catch {
    // Ignore when already closed or detached.
  }
}

/**
 * Shared Top-Layer popover & positioning hook for `Popover`, `ThemedSelect`, and comboboxes.
 * Enables native Top Layer (`popover="auto"` or `popover="manual"`) whenever supported
 * (decoupled from CSS Anchor Positioning) so popovers escape `<dialog>` clipping in all modern
 * browsers, with CSSOM coordinates or wrapper-relative positioning as progressive fallbacks.
 * `anchorRef` optionally decouples the positioned anchor from the keyboard/focus trigger ref.
 */
export function useAnchorPopover({
  align = "start",
  placement = "bottom",
  open: controlledOpen,
  onOpenChange,
  triggerRef,
  anchorRef: anchorRefProp,
  panelRef,
  gapPx = 8,
  viewportMarginPx = 8,
  fallbackPanelHeight = 240,
  matchTriggerMinWidth = false,
  closeOnEscape = true,
  closeOnOutsidePointerDown = true,
  popoverMode = "auto",
}: UseAnchorPopoverOptions): UseAnchorPopoverResult {
  const [{ supportsNativePopover, supportsAnchorPositioning }] =
    useState(detectPopoverCapabilities);
  const useNativePopover = supportsNativePopover;
  const anchorRef = anchorRefProp ?? triggerRef;

  const rawId = useId();
  const sanitizedId = rawId.replace(/[^a-zA-Z0-9_-]/g, "") || "0";
  const triggerId = `${rawId}-trigger`;
  const panelId = `${rawId}-panel`;

  const isControlled = controlledOpen !== undefined;
  const [internalOpen, setInternalOpen] = useState(false);
  const isOpen = isControlled ? controlledOpen : internalOpen;

  const [resolvedPlacement, setResolvedPlacement] = useState<PopoverPlacement>(placement);

  const lastReportedOpenRef = useRef(isOpen);
  lastReportedOpenRef.current = isOpen;

  const prevControlledOpenRef = useRef(false);

  const notifyOpenChange = useCallback(
    (nextOpen: boolean) => {
      if (!isControlled) {
        setInternalOpen(nextOpen);
      }
      if (lastReportedOpenRef.current !== nextOpen) {
        lastReportedOpenRef.current = nextOpen;
        onOpenChange?.(nextOpen);
      }
    },
    [isControlled, onOpenChange],
  );

  const open = useCallback(() => {
    if (useNativePopover) {
      showNativePopover(panelRef.current as PopoverPanelElement | null);
    }
    notifyOpenChange(true);
  }, [useNativePopover, panelRef, notifyOpenChange]);

  const close = useCallback(() => {
    const shouldRestoreFocus = Boolean(
      panelRef.current &&
        document.activeElement instanceof Node &&
        panelRef.current.contains(document.activeElement),
    );
    if (useNativePopover) {
      hideNativePopover(panelRef.current as PopoverPanelElement | null);
      prevControlledOpenRef.current = false;
    }
    notifyOpenChange(false);
    if (shouldRestoreFocus) {
      triggerRef.current?.focus();
    }
  }, [useNativePopover, panelRef, triggerRef, notifyOpenChange]);

  const toggle = useCallback(() => {
    if (isOpen) {
      close();
    } else {
      open();
    }
  }, [isOpen, open, close]);

  // Path A1: Bind CSS Anchor Positioning identifiers via CSSOM without inline style attributes.
  useLayoutEffect(() => {
    if (!useNativePopover || !supportsAnchorPositioning) {
      return;
    }
    const anchorEl = anchorRef.current;
    const panelEl = panelRef.current;
    if (!anchorEl || !panelEl) {
      return;
    }
    const ident = `--popover-${sanitizedId}`;
    anchorEl.style.setProperty("anchor-name", ident);
    panelEl.style.setProperty("position-anchor", ident);
    return () => {
      anchorEl.style.removeProperty("anchor-name");
      panelEl.style.removeProperty("position-anchor");
    };
  }, [useNativePopover, supportsAnchorPositioning, sanitizedId, anchorRef, panelRef]);

  // Path A: Synchronize optional controlled `open` prop to native popover state.
  useLayoutEffect(() => {
    if (!useNativePopover || !isControlled) {
      return;
    }
    const panelEl = panelRef.current as PopoverPanelElement | null;
    if (!panelEl) {
      return;
    }
    if (controlledOpen) {
      showNativePopover(panelEl);
    } else if (prevControlledOpenRef.current || isPanelPopoverOpen(panelEl)) {
      hideNativePopover(panelEl);
    }
    prevControlledOpenRef.current = Boolean(controlledOpen);
  }, [useNativePopover, isControlled, controlledOpen, panelRef]);

  // Path A2: Native Top Layer without CSS Anchor Positioning -> viewport-clamped CSSOM coords.
  useLayoutEffect(() => {
    if (!useNativePopover || supportsAnchorPositioning) {
      return;
    }
    const panelEl = panelRef.current;
    if (!panelEl) {
      return;
    }
    if (!isOpen) {
      panelEl.style.removeProperty("top");
      panelEl.style.removeProperty("left");
      if (matchTriggerMinWidth) {
        panelEl.style.removeProperty("min-width");
      }
      setResolvedPlacement(placement);
      return;
    }

    const updateCoordinates = () => {
      const anchorEl = anchorRef.current;
      const currentPanel = panelRef.current;
      if (!anchorEl || !currentPanel) {
        return;
      }
      const anchorRect = anchorEl.getBoundingClientRect();
      if (
        anchorRect.width === 0 &&
        anchorRect.height === 0 &&
        anchorRect.top === 0 &&
        anchorRect.bottom === 0
      ) {
        setResolvedPlacement(placement);
        return;
      }

      if (matchTriggerMinWidth) {
        const minWidth = Math.round(Math.max(anchorRect.width, DEFAULT_FALLBACK_MIN_WIDTH_PX));
        currentPanel.style.setProperty("min-width", `${minWidth}px`);
      }

      const panelRect = currentPanel.getBoundingClientRect();
      const panelWidth =
        panelRect.width ||
        currentPanel.offsetWidth ||
        (matchTriggerMinWidth ? Math.max(anchorRect.width, DEFAULT_FALLBACK_MIN_WIDTH_PX) : 192);
      const panelHeight = panelRect.height || currentPanel.offsetHeight || fallbackPanelHeight;

      const spaceBelow = window.innerHeight - anchorRect.bottom - viewportMarginPx;
      const spaceAbove = anchorRect.top - viewportMarginPx;
      const nextPlacement: PopoverPlacement =
        placement === "bottom"
          ? spaceBelow < panelHeight + gapPx && spaceAbove > spaceBelow
            ? "top"
            : "bottom"
          : spaceAbove < panelHeight + gapPx && spaceBelow > spaceAbove
            ? "bottom"
            : "top";

      setResolvedPlacement(nextPlacement);

      const rawTop =
        nextPlacement === "bottom"
          ? anchorRect.bottom + gapPx
          : anchorRect.top - panelHeight - gapPx;
      const maxTop = Math.max(
        viewportMarginPx,
        window.innerHeight - panelHeight - viewportMarginPx,
      );
      const clampedTop = Math.min(Math.max(viewportMarginPx, rawTop), maxTop);

      const rawLeft = align === "end" ? anchorRect.right - panelWidth : anchorRect.left;
      const maxLeft = Math.max(viewportMarginPx, window.innerWidth - panelWidth - viewportMarginPx);
      const clampedLeft = Math.min(Math.max(viewportMarginPx, rawLeft), maxLeft);

      currentPanel.style.setProperty("top", `${Math.round(clampedTop)}px`);
      currentPanel.style.setProperty("left", `${Math.round(clampedLeft)}px`);
    };

    updateCoordinates();
    window.addEventListener("scroll", updateCoordinates, { capture: true, passive: true });
    window.addEventListener("resize", updateCoordinates, { passive: true });
    return () => {
      window.removeEventListener("scroll", updateCoordinates, { capture: true });
      window.removeEventListener("resize", updateCoordinates);
      panelEl.style.removeProperty("top");
      panelEl.style.removeProperty("left");
      if (matchTriggerMinWidth) {
        panelEl.style.removeProperty("min-width");
      }
    };
  }, [
    useNativePopover,
    supportsAnchorPositioning,
    isOpen,
    placement,
    align,
    gapPx,
    viewportMarginPx,
    fallbackPanelHeight,
    matchTriggerMinWidth,
    anchorRef,
    panelRef,
  ]);

  // Path B: Check viewport clearance on open when native popover is unavailable.
  useLayoutEffect(() => {
    if (useNativePopover) {
      return;
    }
    if (!isOpen) {
      setResolvedPlacement(placement);
      return;
    }
    const rect = anchorRef.current?.getBoundingClientRect();
    if (!rect || (rect.width === 0 && rect.height === 0 && rect.top === 0 && rect.bottom === 0)) {
      setResolvedPlacement(placement);
      return;
    }
    const spaceBelow = window.innerHeight - rect.bottom;
    const spaceAbove = rect.top;
    const panelHeight = panelRef.current?.getBoundingClientRect().height || fallbackPanelHeight;
    if (placement === "bottom") {
      setResolvedPlacement(spaceBelow < panelHeight && spaceAbove > spaceBelow ? "top" : "bottom");
    } else {
      setResolvedPlacement(spaceAbove < panelHeight && spaceBelow > spaceAbove ? "bottom" : "top");
    }
  }, [useNativePopover, isOpen, placement, fallbackPanelHeight, anchorRef, panelRef]);

  // Escape key handling (both Path B and native popover inside <dialog> so Escape never leaks).
  useEffect(() => {
    if (!isOpen || !closeOnEscape) {
      return;
    }
    const handleEscape = (event: KeyboardEvent) => {
      if (event.key === "Escape" && !event.defaultPrevented && !isImeComposingEvent(event)) {
        event.preventDefault();
        close();
        triggerRef.current?.focus();
      }
    };

    if (!useNativePopover) {
      window.addEventListener("keydown", handleEscape);
      return () => {
        window.removeEventListener("keydown", handleEscape);
      };
    }

    const triggerEl = triggerRef.current;
    const panelEl = panelRef.current;
    triggerEl?.addEventListener("keydown", handleEscape);
    panelEl?.addEventListener("keydown", handleEscape);
    return () => {
      triggerEl?.removeEventListener("keydown", handleEscape);
      panelEl?.removeEventListener("keydown", handleEscape);
    };
  }, [useNativePopover, isOpen, closeOnEscape, close, triggerRef, panelRef]);

  // Outside pointerdown light dismiss. Native `auto` popovers handle this in the UA;
  // native `manual` popovers have no light dismiss, so manual mode keeps the JS path.
  const useJsOutsidePointerDismiss = !useNativePopover || popoverMode === "manual";
  useEffect(() => {
    if (!useJsOutsidePointerDismiss || !isOpen || !closeOnOutsidePointerDown) {
      return;
    }
    const onPointerDown = (event: PointerEvent) => {
      if (!(event.target instanceof Node)) {
        return;
      }
      if (anchorRef.current?.contains(event.target) || panelRef.current?.contains(event.target)) {
        return;
      }
      close();
    };
    window.addEventListener("pointerdown", onPointerDown);
    return () => {
      window.removeEventListener("pointerdown", onPointerDown);
    };
  }, [useJsOutsidePointerDismiss, isOpen, closeOnOutsidePointerDown, close, anchorRef, panelRef]);

  const handleToggle = useCallback(
    (event: ReactToggleEvent<HTMLElement>) => {
      if (!useNativePopover) {
        return;
      }
      const nextState =
        (event.nativeEvent as unknown as { newState?: string }).newState ??
        (event as unknown as { newState?: string }).newState;
      if (nextState === "open" || nextState === "closed") {
        notifyOpenChange(nextState === "open");
      }
    },
    [useNativePopover, notifyOpenChange],
  );

  return {
    useNativePopover,
    supportsAnchorPositioning,
    isOpen,
    resolvedPlacement,
    triggerId,
    panelId,
    open,
    close,
    toggle,
    handleToggle,
  };
}
