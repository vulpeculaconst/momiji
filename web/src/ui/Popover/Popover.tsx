import "./Popover.css";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import {
  createContext,
  type ReactNode,
  type ToggleEvent as ReactToggleEvent,
  type RefObject,
  useCallback,
  useContext,
  useEffect,
  useId,
  useLayoutEffect,
  useRef,
  useState,
} from "react";

export type PopoverAlign = "start" | "end";
export type PopoverPlacement = "bottom" | "top";

export interface PopoverTriggerProps {
  id: string;
  "aria-expanded": boolean;
  "aria-controls": string;
  onClick: () => void;
  ref: RefObject<HTMLButtonElement | null>;
  popoverTarget?: string;
}

export interface PopoverProps {
  align?: PopoverAlign;
  placement?: PopoverPlacement;
  ariaLabel?: string;
  className?: string;
  panelClassName?: string;
  open?: boolean;
  onOpenChange?: (open: boolean) => void;
  renderTrigger: (props: PopoverTriggerProps) => ReactNode;
  children: ReactNode | ((controls: { close: () => void }) => ReactNode);
}

interface PopoverCapabilities {
  supportsNativePopover: boolean;
  supportsAnchorPositioning: boolean;
}

type PopoverPanelElement = HTMLElement & {
  showPopover?: () => void;
  hidePopover?: () => void;
};

const PopoverCloseContext = createContext<(() => void) | null>(null);

/** Returns a callback that closes the nearest enclosing `<Popover>`. */
export function usePopoverClose(): () => void {
  const close = useContext(PopoverCloseContext);
  if (!close) {
    throw new Error("usePopoverClose must be used within Popover");
  }
  return close;
}

function detectPopoverCapabilities(): PopoverCapabilities {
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

/**
 * Accessible disclosure popover primitive using native Top Layer + CSS Anchor Positioning
 * when supported, with a positioned fallback for other browsers and test environments.
 */
export function Popover({
  align = "start",
  placement = "bottom",
  ariaLabel,
  className,
  panelClassName,
  open,
  onOpenChange,
  renderTrigger,
  children,
}: PopoverProps) {
  const [{ supportsNativePopover, supportsAnchorPositioning }] =
    useState(detectPopoverCapabilities);
  const useNativePopover = supportsNativePopover && supportsAnchorPositioning;

  const rawId = useId();
  const sanitizedId = rawId.replace(/[^a-zA-Z0-9_-]/g, "") || "0";
  const triggerId = `${rawId}-trigger`;
  const panelId = `${rawId}-panel`;

  const wrapRef = useRef<HTMLDivElement>(null);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const panelRef = useRef<HTMLElement>(null);

  const isControlled = open !== undefined;
  const [internalOpen, setInternalOpen] = useState(false);
  const isOpen = isControlled ? open : internalOpen;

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

  const close = useCallback(() => {
    if (useNativePopover) {
      const panelEl = panelRef.current as PopoverPanelElement | null;
      if (panelEl && typeof panelEl.hidePopover === "function") {
        try {
          panelEl.hidePopover();
        } catch {
          // Ignore when already closed or detached.
        }
      }
    }
    notifyOpenChange(false);
  }, [useNativePopover, notifyOpenChange]);

  // Path A: Bind CSS Anchor Positioning identifiers via CSSOM without inline style attributes.
  useLayoutEffect(() => {
    if (!useNativePopover) {
      return;
    }
    const triggerEl = triggerRef.current;
    const panelEl = panelRef.current;
    if (!triggerEl || !panelEl) {
      return;
    }
    const ident = `--popover-${sanitizedId}`;
    triggerEl.style.setProperty("anchor-name", ident);
    panelEl.style.setProperty("position-anchor", ident);
    return () => {
      triggerEl.style.removeProperty("anchor-name");
      panelEl.style.removeProperty("position-anchor");
    };
  }, [useNativePopover, sanitizedId]);

  // Path A: Synchronize optional controlled `open` prop to native popover state.
  useEffect(() => {
    if (!useNativePopover || !isControlled) {
      return;
    }
    const panelEl = panelRef.current as PopoverPanelElement | null;
    if (!panelEl) {
      return;
    }
    if (open) {
      if (typeof panelEl.showPopover === "function" && !isPanelPopoverOpen(panelEl)) {
        try {
          panelEl.showPopover();
        } catch {
          // Ignore when already open or detached.
        }
      }
    } else if (
      typeof panelEl.hidePopover === "function" &&
      (prevControlledOpenRef.current || isPanelPopoverOpen(panelEl))
    ) {
      try {
        panelEl.hidePopover();
      } catch {
        // Ignore when already closed or detached.
      }
    }
    prevControlledOpenRef.current = Boolean(open);
  }, [useNativePopover, isControlled, open]);

  // Path B: Check viewport clearance on open to flip placement above trigger if needed.
  useLayoutEffect(() => {
    if (useNativePopover || !isOpen) {
      setResolvedPlacement(placement);
      return;
    }
    const rect = triggerRef.current?.getBoundingClientRect();
    if (!rect || (rect.width === 0 && rect.height === 0 && rect.top === 0 && rect.bottom === 0)) {
      setResolvedPlacement(placement);
      return;
    }
    const spaceBelow = window.innerHeight - rect.bottom;
    const spaceAbove = rect.top;
    const panelHeight = panelRef.current?.getBoundingClientRect().height || 240;
    if (placement === "bottom") {
      setResolvedPlacement(spaceBelow < panelHeight && spaceAbove > spaceBelow ? "top" : "bottom");
    } else {
      setResolvedPlacement(spaceAbove < panelHeight && spaceBelow > spaceAbove ? "bottom" : "top");
    }
  }, [useNativePopover, isOpen, placement]);

  // Path B: IME-safe Escape (restoring focus to trigger) and outside pointerdown light dismiss.
  useEffect(() => {
    if (useNativePopover || !isOpen) {
      return;
    }
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape" && !event.defaultPrevented && !isImeComposingEvent(event)) {
        event.preventDefault();
        close();
        triggerRef.current?.focus();
      }
    };
    const onPointerDown = (event: PointerEvent) => {
      const wrap = wrapRef.current;
      if (wrap && event.target instanceof Node && !wrap.contains(event.target)) {
        close();
      }
    };
    window.addEventListener("keydown", onKeyDown);
    window.addEventListener("pointerdown", onPointerDown);
    return () => {
      window.removeEventListener("keydown", onKeyDown);
      window.removeEventListener("pointerdown", onPointerDown);
    };
  }, [useNativePopover, isOpen, close]);

  const handleTriggerClick = useCallback(() => {
    if (useNativePopover) {
      return;
    }
    notifyOpenChange(!isOpen);
  }, [useNativePopover, isOpen, notifyOpenChange]);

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

  const triggerProps: PopoverTriggerProps = {
    id: triggerId,
    "aria-expanded": isOpen,
    "aria-controls": panelId,
    onClick: handleTriggerClick,
    ref: triggerRef,
    ...(useNativePopover ? { popoverTarget: panelId } : {}),
  };

  const wrapClasses = className ? `momiji-popover-wrap ${className}` : "momiji-popover-wrap";
  const panelClasses = panelClassName
    ? `momiji-popover-panel ${panelClassName}`
    : "momiji-popover-panel";

  const content = typeof children === "function" ? children({ close }) : children;

  return (
    <PopoverCloseContext.Provider value={close}>
      <div ref={wrapRef} className={wrapClasses}>
        {renderTrigger(triggerProps)}
        <section
          id={panelId}
          ref={panelRef}
          className={panelClasses}
          aria-label={ariaLabel}
          popover={useNativePopover ? "auto" : undefined}
          data-align={align}
          data-placement={placement}
          data-resolved-placement={resolvedPlacement}
          data-open={!useNativePopover && isOpen ? "true" : undefined}
          hidden={!useNativePopover && !isOpen ? true : undefined}
          onToggle={useNativePopover ? handleToggle : undefined}
        >
          {content}
        </section>
      </div>
    </PopoverCloseContext.Provider>
  );
}
