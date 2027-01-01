import {
  type FocusEvent as ReactFocusEvent,
  type RefObject,
  useCallback,
  useEffect,
  useId,
  useLayoutEffect,
  useRef,
  useState,
} from "react";

const EXPAND_DURATION_MS = 260;
const COLLAPSE_DURATION_MS = 180;
const EASE_OUT = "cubic-bezier(0.22, 1, 0.36, 1)";
/** Matches the bottom `3rem` mask fade stop in `Collapsible.css`. */
const FADE_ZONE_PX = 48;

function supportsInterpolateSize(): boolean {
  return (
    typeof CSS !== "undefined" &&
    typeof CSS.supports === "function" &&
    CSS.supports("interpolate-size", "allow-keywords")
  );
}

function prefersReducedMotion(): boolean {
  return (
    typeof window !== "undefined" &&
    typeof window.matchMedia === "function" &&
    window.matchMedia("(prefers-reduced-motion: reduce)").matches
  );
}

export interface UseCollapsibleOptions {
  /** Controlled expanded state. */
  expanded?: boolean;
  /** Initial expanded state when uncontrolled. Defaults to `false`. */
  defaultExpanded?: boolean;
  /** Called whenever expanded state changes. */
  onExpandedChange?: (expanded: boolean) => void;
  /** Resets uncontrolled expanded state back to `defaultExpanded` when this key changes. */
  resetKey?: string | number;
  /** Grace buffer in px above the cap before enabling collapse so 1-line overflows stay open. */
  hysteresisPx?: number;
  /** Fallback cap height in px used only when the CSS cap probe has no computed height (e.g. jsdom). */
  fallbackCapPx?: number;
}

export interface CollapsibleToggleState {
  expanded: boolean;
  isOverflowing: boolean;
  contentId: string;
  expand: () => void;
  collapse: () => void;
  toggle: () => void;
}

export interface UseCollapsibleResult extends CollapsibleToggleState {
  isCollapsed: boolean;
  containerRef: RefObject<HTMLDivElement | null>;
  contentRef: RefObject<HTMLDivElement | null>;
  capProbeRef: RefObject<HTMLDivElement | null>;
  onFocusCapture: (event: ReactFocusEvent<HTMLDivElement>) => void;
}

/**
 * Headless height-clamped disclosure hook: owns controlled/uncontrolled state,
 * `resetKey` auto-collapse, `ResizeObserver` overflow detection against a CSS cap probe,
 * `onFocusCapture` auto-expand for clipped descendants, and scroll recovery on collapse.
 */
export function useCollapsible({
  expanded: controlledExpanded,
  defaultExpanded = false,
  onExpandedChange,
  resetKey,
  hysteresisPx = 48,
  fallbackCapPx = 176,
}: UseCollapsibleOptions = {}): UseCollapsibleResult {
  const contentId = useId();
  const containerRef = useRef<HTMLDivElement | null>(null);
  const contentRef = useRef<HTMLDivElement | null>(null);
  const capProbeRef = useRef<HTMLDivElement | null>(null);
  const pendingFromHeightRef = useRef<number | null>(null);
  const activeAnimationRef = useRef<Animation | null>(null);
  const pendingScrollRecoverRef = useRef(false);

  const isControlled = controlledExpanded !== undefined;
  const [internalExpanded, setInternalExpanded] = useState(defaultExpanded);
  const expanded = isControlled ? controlledExpanded : internalExpanded;
  const [isOverflowing, setIsOverflowing] = useState(false);

  const prevResetKeyRef = useRef(resetKey);
  useLayoutEffect(() => {
    if (prevResetKeyRef.current !== resetKey) {
      prevResetKeyRef.current = resetKey;
      activeAnimationRef.current?.cancel();
      activeAnimationRef.current = null;
      pendingFromHeightRef.current = null;
      pendingScrollRecoverRef.current = false;
      if (!isControlled) {
        setInternalExpanded(defaultExpanded);
      }
    }
  }, [defaultExpanded, isControlled, resetKey]);

  const captureHeightForFallback = useCallback(() => {
    if (supportsInterpolateSize() || prefersReducedMotion()) {
      return;
    }
    const contentEl = contentRef.current;
    if (!contentEl || typeof contentEl.animate !== "function") {
      return;
    }
    pendingFromHeightRef.current = contentEl.getBoundingClientRect().height;
  }, []);

  useLayoutEffect(() => {
    const fromHeight = pendingFromHeightRef.current;
    pendingFromHeightRef.current = null;
    if (fromHeight !== null) {
      activeAnimationRef.current?.cancel();
      activeAnimationRef.current = null;
      const contentEl = contentRef.current;
      if (contentEl && typeof contentEl.animate === "function") {
        const toHeight = contentEl.getBoundingClientRect().height;
        if (Math.abs(fromHeight - toHeight) >= 1) {
          const anim = contentEl.animate(
            [{ blockSize: `${fromHeight}px` }, { blockSize: `${toHeight}px` }],
            {
              duration: expanded ? EXPAND_DURATION_MS : COLLAPSE_DURATION_MS,
              easing: EASE_OUT,
            },
          );
          activeAnimationRef.current = anim;
          const clearActive = () => {
            if (activeAnimationRef.current === anim) {
              activeAnimationRef.current = null;
            }
          };
          anim.onfinish = clearActive;
          anim.oncancel = clearActive;
        }
      }
    }

    if (!expanded && pendingScrollRecoverRef.current) {
      pendingScrollRecoverRef.current = false;
      const containerEl = containerRef.current;
      if (containerEl && typeof containerEl.getBoundingClientRect === "function") {
        const rect = containerEl.getBoundingClientRect();
        if (rect.top < 0 && typeof containerEl.scrollIntoView === "function") {
          containerEl.scrollIntoView({ block: "nearest" });
        }
      }
    }
  }, [expanded]);

  useEffect(
    () => () => {
      activeAnimationRef.current?.cancel();
      activeAnimationRef.current = null;
    },
    [],
  );

  const setExpanded = useCallback(
    (next: boolean) => {
      if (!isControlled) {
        setInternalExpanded(next);
      }
      if (next !== expanded) {
        onExpandedChange?.(next);
      }
    },
    [expanded, isControlled, onExpandedChange],
  );

  const expand = useCallback(() => {
    if (!expanded) {
      captureHeightForFallback();
    }
    setExpanded(true);
  }, [captureHeightForFallback, expanded, setExpanded]);

  const collapse = useCallback(() => {
    if (expanded) {
      captureHeightForFallback();
      pendingScrollRecoverRef.current = true;
    }
    setExpanded(false);
  }, [captureHeightForFallback, expanded, setExpanded]);

  const toggle = useCallback(() => {
    if (expanded) {
      collapse();
    } else {
      expand();
    }
  }, [collapse, expand, expanded]);

  useLayoutEffect(() => {
    const contentEl = contentRef.current;
    const probeEl = capProbeRef.current;
    if (!contentEl) {
      return;
    }

    const measure = () => {
      const probeRect = probeEl?.getBoundingClientRect();
      const probeHeight =
        (probeRect && probeRect.height > 0 ? probeRect.height : probeEl?.offsetHeight) || 0;
      const capPx = probeHeight > 0 ? probeHeight : fallbackCapPx;
      const overflowing = contentEl.scrollHeight > capPx + hysteresisPx;
      setIsOverflowing((prev) => (prev === overflowing ? prev : overflowing));
    };

    measure();
    if (typeof ResizeObserver === "undefined") {
      return;
    }
    const observer = new ResizeObserver(measure);
    observer.observe(contentEl);
    if (probeEl) {
      observer.observe(probeEl);
    }
    return () => {
      observer.disconnect();
    };
  }, [fallbackCapPx, hysteresisPx]);

  const isCollapsed = isOverflowing && !expanded;

  const onFocusCapture = useCallback(
    (event: ReactFocusEvent<HTMLDivElement>) => {
      if (!isCollapsed) {
        return;
      }
      const contentEl = contentRef.current;
      const target = event.target;
      if (!contentEl || !(target instanceof HTMLElement)) {
        return;
      }
      const contentRect = contentEl.getBoundingClientRect();
      const obscured =
        contentRect.height > 0
          ? target.getBoundingClientRect().bottom > contentRect.bottom - FADE_ZONE_PX
          : contentEl.clientHeight > 0 &&
            target.offsetTop + target.offsetHeight > contentEl.clientHeight - FADE_ZONE_PX;
      if (obscured) {
        expand();
      }
    },
    [expand, isCollapsed],
  );

  return {
    expanded,
    isOverflowing,
    isCollapsed,
    contentId,
    expand,
    collapse,
    toggle,
    containerRef,
    contentRef,
    capProbeRef,
    onFocusCapture,
  };
}
