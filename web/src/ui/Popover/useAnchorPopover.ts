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

  const prevOpenForNativeRef = useRef(isOpen);
  const nativeHiddenByCloseRef = useRef(false);

  const anchorElementRef = useRef<HTMLElement | null | undefined>(undefined);
  const [anchorVersion, setAnchorVersion] = useState(0);
  useLayoutEffect(() => {
    const currentAnchor = anchorRef.current;
    if (anchorElementRef.current === currentAnchor) {
      return;
    }
    const wasInitialized = anchorElementRef.current !== undefined;
    anchorElementRef.current = currentAnchor;
    if (wasInitialized) {
      setAnchorVersion((version) => version + 1);
    }
  });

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
      nativeHiddenByCloseRef.current = false;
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
      nativeHiddenByCloseRef.current = true;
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
    void anchorVersion;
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
  }, [
    useNativePopover,
    supportsAnchorPositioning,
    sanitizedId,
    anchorRef,
    panelRef,
    anchorVersion,
  ]);

  // Synchronize native popover state to the current open value, including transitions
  // between controlled and uncontrolled modes so manual top-layer popovers never orphan.
  useLayoutEffect(() => {
    if (!useNativePopover) {
      return;
    }
    const panelEl = panelRef.current as PopoverPanelElement | null;
    if (!panelEl) {
      return;
    }
    if (isOpen) {
      if (isControlled) {
        showNativePopover(panelEl);
      }
      nativeHiddenByCloseRef.current = false;
    } else if (nativeHiddenByCloseRef.current) {
      nativeHiddenByCloseRef.current = false;
    } else if (prevOpenForNativeRef.current || isControlled || isPanelPopoverOpen(panelEl)) {
      hideNativePopover(panelEl);
    }
    prevOpenForNativeRef.current = isOpen;
  }, [useNativePopover, isOpen, isControlled, panelRef]);

  // Path A2: Native Top Layer without CSS Anchor Positioning -> viewport-clamped CSSOM coords.
  useLayoutEffect(() => {
    void anchorVersion;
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
        const viewportCap = Math.max(0, window.innerWidth - viewportMarginPx * 2);
        const minWidth = Math.round(
          Math.min(Math.max(anchorRect.width, DEFAULT_FALLBACK_MIN_WIDTH_PX), viewportCap),
        );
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
    const resizeObserverCtor = typeof ResizeObserver !== "undefined" ? ResizeObserver : undefined;
    let resizeObserver: ResizeObserver | undefined;
    if (resizeObserverCtor) {
      resizeObserver = new resizeObserverCtor(() => {
        updateCoordinates();
      });
      resizeObserver.observe(panelEl);
      const anchorEl = anchorRef.current;
      if (anchorEl) {
        resizeObserver.observe(anchorEl);
      }
    }
    window.addEventListener("scroll", updateCoordinates, { capture: true, passive: true });
    window.addEventListener("resize", updateCoordinates, { passive: true });
    return () => {
      resizeObserver?.disconnect();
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
    anchorVersion,
  ]);

  // Path B: Wrapper-relative fallback. Anchor position and width to the actual anchor frame
  // (not the containing block's full height/width) and re-run on async panel growth.
  useLayoutEffect(() => {
    void anchorVersion;
    if (useNativePopover) {
      return;
    }
    const panelEl = panelRef.current;
    const clearFallbackCoordinates = () => {
      if (!panelEl) {
        return;
      }
      panelEl.style.removeProperty("inset-block-start");
      panelEl.style.removeProperty("inset-block-end");
      panelEl.style.removeProperty("inset-inline-start");
      panelEl.style.removeProperty("inset-inline-end");
      panelEl.style.removeProperty("top");
      panelEl.style.removeProperty("bottom");
      panelEl.style.removeProperty("left");
      panelEl.style.removeProperty("right");
    };
    if (!isOpen) {
      clearFallbackCoordinates();
      setResolvedPlacement(placement);
      return;
    }

    const updateFallbackLayout = () => {
      const anchorEl = anchorRef.current;
      const currentPanel = panelRef.current;
      const anchorRect = anchorEl?.getBoundingClientRect();
      if (
        !anchorEl ||
        !currentPanel ||
        !anchorRect ||
        (anchorRect.width === 0 &&
          anchorRect.height === 0 &&
          anchorRect.top === 0 &&
          anchorRect.bottom === 0)
      ) {
        setResolvedPlacement(placement);
        return;
      }

      const panelRect = currentPanel.getBoundingClientRect();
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

      const panelWidth =
        panelRect.width ||
        currentPanel.offsetWidth ||
        (matchTriggerMinWidth ? Math.max(anchorRect.width, DEFAULT_FALLBACK_MIN_WIDTH_PX) : 192);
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

      const containingBlock =
        currentPanel.offsetParent instanceof HTMLElement
          ? currentPanel.offsetParent
          : currentPanel.parentElement;
      const containerRect = containingBlock?.getBoundingClientRect();
      const containerLeft = containerRect?.left ?? 0;
      const containerTop = containerRect?.top ?? 0;

      currentPanel.style.setProperty(
        "inset-block-start",
        `${Math.round(clampedTop - containerTop)}px`,
      );
      currentPanel.style.setProperty("inset-block-end", "auto");
      currentPanel.style.setProperty(
        "inset-inline-start",
        `${Math.round(clampedLeft - containerLeft)}px`,
      );
      currentPanel.style.setProperty("inset-inline-end", "auto");
    };

    updateFallbackLayout();
    const resizeObserverCtor = typeof ResizeObserver !== "undefined" ? ResizeObserver : undefined;
    let resizeObserver: ResizeObserver | undefined;
    if (resizeObserverCtor) {
      resizeObserver = new resizeObserverCtor(() => {
        updateFallbackLayout();
      });
      if (panelRef.current) {
        resizeObserver.observe(panelRef.current);
      }
      const anchorEl = anchorRef.current;
      if (anchorEl) {
        resizeObserver.observe(anchorEl);
      }
    }
    window.addEventListener("resize", updateFallbackLayout);
    return () => {
      resizeObserver?.disconnect();
      window.removeEventListener("resize", updateFallbackLayout);
      clearFallbackCoordinates();
    };
  }, [
    useNativePopover,
    isOpen,
    placement,
    align,
    gapPx,
    viewportMarginPx,
    fallbackPanelHeight,
    matchTriggerMinWidth,
    anchorRef,
    panelRef,
    anchorVersion,
  ]);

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
