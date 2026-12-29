import "./Toast.css";
import {
  AUTO_DISMISS_MS,
  enqueueToast,
  MAX_ACTIVE_TOASTS,
  markToastClosing,
  normalizeToastMessage,
  RESUME_MIN_MS,
  removeToast,
  type ToastLevel,
  type ToastRecord,
} from "@momiji/core/toast";
import {
  createContext,
  type ReactNode,
  useCallback,
  useContext,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import { useTranslation } from "react-i18next";
import { Icon } from "../Icon/Icon";

export type { ToastLevel };

export interface ToastAction {
  label: string;
  onClick: () => void;
}

export interface ToastShowOptions {
  action?: ToastAction;
}

interface ToastItem extends ToastRecord {
  priorFocus: HTMLElement | null;
  action?: ToastAction;
}

interface ToastTimerState {
  timerId: number | null;
  remainingMs: number;
  startedAt: number;
  pausedByFocus: boolean;
  pausedByHover: boolean;
}

interface ToastContextValue {
  show: (message: string, level?: ToastLevel, options?: ToastShowOptions) => void;
}

const STACK_GAP_PX = 10;
const EXIT_ANIMATION_CAP_MS = 400;

const ToastContext = createContext<ToastContextValue | null>(null);

export function useToast(): ToastContextValue {
  const ctx = useContext(ToastContext);
  if (!ctx) {
    throw new Error("useToast must be used within ToastProvider");
  }
  return ctx;
}

declare global {
  interface Document {
    ariaNotify?: (message: string, options?: { priority?: "normal" | "high" }) => void;
  }
}

function hasOtherOpenPopover(): boolean {
  try {
    return Boolean(document.querySelector("[popover]:popover-open:not(.toast)"));
  } catch {
    return false;
  }
}

function supportsNativePopover(): boolean {
  return (
    typeof HTMLElement !== "undefined" && typeof HTMLElement.prototype.showPopover === "function"
  );
}

export function ToastProvider({ children }: { children: ReactNode }) {
  const nativePopoverSupported = supportsNativePopover();
  const { t } = useTranslation("common");
  const [toasts, setToasts] = useState<ToastItem[]>([]);
  const toastsRef = useRef<ToastItem[]>([]);
  toastsRef.current = toasts;

  const counterRef = useRef(0);
  const elementsRef = useRef(new Map<string, HTMLElement>());
  const timersRef = useRef(new Map<string, ToastTimerState>());
  const closingIdsRef = useRef(new Set<string>());
  const politeRef = useRef<HTMLDivElement | null>(null);
  const assertiveRef = useRef<HTMLDivElement | null>(null);

  const announce = useCallback((message: string, level: ToastLevel) => {
    if (typeof document !== "undefined" && typeof document.ariaNotify === "function") {
      document.ariaNotify(message, {
        priority: level === "error" ? "high" : "normal",
      });
      return;
    }

    const target = level === "error" ? assertiveRef.current : politeRef.current;
    if (!target) {
      return;
    }
    target.textContent = "";
    requestAnimationFrame(() => {
      target.textContent = message;
    });
  }, []);

  const clearTimer = useCallback((id: string) => {
    const state = timersRef.current.get(id);
    if (state && state.timerId !== null) {
      window.clearTimeout(state.timerId);
      state.timerId = null;
    }
  }, []);

  const finalizeClose = useCallback(
    (id: string, restoreFocusTarget: HTMLElement | null) => {
      const closingEl = elementsRef.current.get(id);
      clearTimer(id);
      timersRef.current.delete(id);
      elementsRef.current.delete(id);
      closingIdsRef.current.delete(id);

      const remaining = removeToast(toastsRef.current, id);
      toastsRef.current = remaining;
      setToasts((prev) => removeToast(prev, id));

      if (restoreFocusTarget?.isConnected) {
        queueMicrotask(() => {
          const active = document.activeElement;
          const movedOutsideClosingToast =
            active instanceof HTMLElement &&
            active !== document.body &&
            active !== document.documentElement &&
            !closingEl?.contains(active);
          if (document.querySelector("dialog[open]") || movedOutsideClosingToast) {
            return;
          }
          const nextToast = remaining[0];
          if (nextToast) {
            const nextEl = elementsRef.current.get(nextToast.id);
            const nextBtn = nextEl?.querySelector<HTMLButtonElement>(".toast-close");
            if (nextBtn) {
              nextBtn.focus();
              return;
            }
          }
          restoreFocusTarget.focus();
        });
      }
    },
    [clearTimer],
  );

  const dismiss = useCallback(
    (id: string, options: { allowFocusPause?: boolean; skipFocusRestore?: boolean } = {}) => {
      if (closingIdsRef.current.has(id)) {
        return;
      }

      const target = toastsRef.current.find((item) => item.id === id);
      if (!target) {
        return;
      }

      const el = elementsRef.current.get(id);
      const timer = timersRef.current.get(id);
      if (
        options.allowFocusPause &&
        timer &&
        (timer.pausedByFocus || timer.pausedByHover || el?.matches(":focus-within"))
      ) {
        timer.remainingMs = Math.max(timer.remainingMs, RESUME_MIN_MS);
        return;
      }

      closingIdsRef.current.add(id);
      clearTimer(id);

      const wasFocusedOnClose = Boolean(el?.contains(document.activeElement));
      const priorFocusToRestore =
        wasFocusedOnClose && !options.skipFocusRestore ? target.priorFocus : null;

      setToasts((prev) => markToastClosing(prev, id));

      if (!el) {
        finalizeClose(id, priorFocusToRestore);
        return;
      }

      if (typeof el.hidePopover === "function") {
        try {
          el.hidePopover();
        } catch {
          // Ignore if already closed or disconnected.
        }
      } else {
        el.removeAttribute("data-fallback-open");
      }

      const animations =
        typeof el.getAnimations === "function" ? el.getAnimations({ subtree: true }) : [];
      if (animations.length === 0) {
        finalizeClose(id, priorFocusToRestore);
        return;
      }

      void Promise.race([
        Promise.allSettled(animations.map((anim) => anim.finished)),
        new Promise<void>((resolve) => window.setTimeout(resolve, EXIT_ANIMATION_CAP_MS)),
      ]).then(() => {
        finalizeClose(id, priorFocusToRestore);
      });
    },
    [clearTimer, finalizeClose],
  );

  const startTimer = useCallback(
    (id: string) => {
      const state = timersRef.current.get(id);
      if (!state || state.pausedByFocus || state.pausedByHover) {
        return;
      }
      if (state.timerId !== null) {
        window.clearTimeout(state.timerId);
      }
      state.startedAt = Date.now();
      state.timerId = window.setTimeout(() => {
        state.timerId = null;
        dismiss(id, { allowFocusPause: true });
      }, state.remainingMs);
    },
    [dismiss],
  );

  const pauseTimer = useCallback((id: string) => {
    const state = timersRef.current.get(id);
    if (!state || state.timerId === null) {
      return;
    }
    window.clearTimeout(state.timerId);
    state.timerId = null;
    const elapsed = Date.now() - state.startedAt;
    state.remainingMs = Math.max(RESUME_MIN_MS, state.remainingMs - elapsed);
  }, []);

  const show = useCallback(
    (message: string, level: ToastLevel = "info", options?: ToastShowOptions) => {
      const normalized = normalizeToastMessage(message);
      if (!normalized) {
        return;
      }

      const id = `momiji-toast-${++counterRef.current}`;
      const priorFocus =
        document.activeElement instanceof HTMLElement ? document.activeElement : null;

      const newToast: ToastItem = {
        id,
        message: normalized,
        level,
        closing: false,
        priorFocus,
        action: options?.action,
      };

      const { next, evicted } = enqueueToast(toastsRef.current, newToast, MAX_ACTIVE_TOASTS);
      for (const dropped of evicted) {
        clearTimer(dropped.id);
        timersRef.current.delete(dropped.id);
        elementsRef.current.delete(dropped.id);
        closingIdsRef.current.delete(dropped.id);
      }

      timersRef.current.set(id, {
        timerId: null,
        remainingMs: AUTO_DISMISS_MS,
        startedAt: Date.now(),
        pausedByFocus: false,
        pausedByHover: false,
      });

      toastsRef.current = next;
      setToasts((prev) => enqueueToast(prev, newToast, MAX_ACTIVE_TOASTS).next);

      announce(normalized, level);
      startTimer(id);
    },
    [announce, clearTimer, startTimer],
  );

  useLayoutEffect(() => {
    let offset = 0;
    for (let i = toasts.length - 1; i >= 0; i--) {
      const toast = toasts[i];
      if (!toast) {
        continue;
      }
      const el = elementsRef.current.get(toast.id);
      if (!el) {
        continue;
      }
      if (!toast.closing) {
        if (typeof el.showPopover === "function") {
          let isOpen = false;
          try {
            isOpen = el.matches(":popover-open");
          } catch {
            isOpen = false;
          }
          if (!isOpen) {
            try {
              el.showPopover();
            } catch {
              el.setAttribute("data-fallback-open", "");
            }
          }
        } else {
          el.setAttribute("data-fallback-open", "");
        }
      }
      el.style.setProperty("--toast-offset", `${offset}px`);
      offset += el.offsetHeight + STACK_GAP_PX;
    }
  }, [toasts]);

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key !== "Escape" || event.defaultPrevented || toasts.length === 0) {
        return;
      }

      const focused = toasts.find((item) =>
        elementsRef.current.get(item.id)?.contains(document.activeElement),
      );
      if (focused) {
        event.preventDefault();
        dismiss(focused.id);
        return;
      }

      if (document.querySelector("dialog[open]") || hasOtherOpenPopover()) {
        return;
      }

      const newest = toasts[toasts.length - 1];
      if (newest) {
        event.preventDefault();
        dismiss(newest.id);
      }
    };

    document.addEventListener("keydown", onKeyDown);
    return () => document.removeEventListener("keydown", onKeyDown);
  }, [dismiss, toasts]);

  useEffect(() => {
    const timers = timersRef.current;
    return () => {
      for (const state of timers.values()) {
        if (state.timerId !== null) {
          window.clearTimeout(state.timerId);
        }
      }
      timers.clear();
    };
  }, []);

  return (
    <ToastContext.Provider value={{ show }}>
      {children}
      <div className="toast-host">
        <section
          className="toast-region"
          aria-label={t("toast.region_label")}
          hidden={toasts.length === 0}
        >
          {toasts.map((toast) => (
            // biome-ignore lint/a11y/noStaticElementInteractions: hover/focus handlers pause auto-dismiss timer for WCAG 2.2.1
            <div
              key={toast.id}
              id={toast.id}
              ref={(node) => {
                if (node) {
                  elementsRef.current.set(toast.id, node);
                } else {
                  elementsRef.current.delete(toast.id);
                }
              }}
              className="toast"
              popover={nativePopoverSupported ? "manual" : undefined}
              data-level={toast.level}
              data-closing={toast.closing ? "" : undefined}
              onFocus={() => {
                const state = timersRef.current.get(toast.id);
                if (state) {
                  state.pausedByFocus = true;
                  pauseTimer(toast.id);
                }
              }}
              onBlur={(event) => {
                const el = elementsRef.current.get(toast.id);
                if (event.relatedTarget instanceof Node && el?.contains(event.relatedTarget)) {
                  return;
                }
                const state = timersRef.current.get(toast.id);
                if (state) {
                  state.pausedByFocus = false;
                  startTimer(toast.id);
                }
              }}
              onPointerEnter={() => {
                const state = timersRef.current.get(toast.id);
                if (state) {
                  state.pausedByHover = true;
                  pauseTimer(toast.id);
                }
              }}
              onPointerLeave={() => {
                const state = timersRef.current.get(toast.id);
                if (state) {
                  state.pausedByHover = false;
                  startTimer(toast.id);
                }
              }}
            >
              <span className="toast-message">{toast.message}</span>
              {toast.action && (
                <button
                  type="button"
                  className="toast-action"
                  onClick={() => {
                    if (closingIdsRef.current.has(toast.id)) {
                      return;
                    }
                    toast.action?.onClick();
                    dismiss(toast.id, { skipFocusRestore: true });
                  }}
                >
                  {toast.action.label}
                </button>
              )}
              <button
                type="button"
                className="toast-close"
                aria-label={`${t("toast.dismiss_label")}: ${toast.message}`}
                onClick={() => dismiss(toast.id)}
              >
                <Icon name="close" className="icon-sm" />
              </button>
            </div>
          ))}
        </section>
        <div ref={politeRef} className="visually-hidden" aria-live="polite" aria-atomic="true" />
        <div
          ref={assertiveRef}
          className="visually-hidden"
          role="alert"
          aria-live="assertive"
          aria-atomic="true"
        />
      </div>
    </ToastContext.Provider>
  );
}
