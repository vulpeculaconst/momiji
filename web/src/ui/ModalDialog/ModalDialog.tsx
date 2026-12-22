import "./ModalDialog.css";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import {
  Children,
  createContext,
  isValidElement,
  type ReactNode,
  type PointerEvent as ReactPointerEvent,
  type RefObject,
  useContext,
  useId,
  useLayoutEffect,
  useRef,
} from "react";
import { useTranslation } from "react-i18next";
import { Icon } from "../Icon/Icon";

export type ModalDialogSize = "sm" | "md" | "lg";
export type ModalDialogMobilePresentation = "dialog" | "sheet";
export type ModalDialogHeaderVariant = "default" | "tonal";

interface ModalDialogBaseProps {
  open: boolean;
  description?: string;
  onClose: () => void;
  busy?: boolean;
  size?: ModalDialogSize;
  mobilePresentation?: ModalDialogMobilePresentation;
  closeLabel?: string;
  initialFocusRef?: RefObject<HTMLElement | null>;
  footer?: ReactNode;
  className?: string;
  children: ReactNode;
}

export type ModalDialogProps = ModalDialogBaseProps &
  (
    | {
        /** Accessible dialog title rendered in the default header. */
        title: string;
      }
    | {
        /**
         * Omit `title` only when rendering `<ModalDialog.Header>` with `<ModalDialog.Title>`.
         * Throws at runtime while open if neither `title` nor the compound header+title slots are supplied.
         */
        title?: undefined;
      }
  );

export interface ModalDialogHeaderProps {
  variant?: ModalDialogHeaderVariant;
  className?: string;
  children: ReactNode;
}

export interface ModalDialogTitleProps {
  className?: string;
  children: ReactNode;
}

export interface ModalDialogBodyProps {
  className?: string;
  children: ReactNode;
}

export interface ModalDialogFooterProps {
  className?: string;
  children: ReactNode;
}

interface ModalDialogContextValue {
  titleId: string;
  description?: string;
  descriptionId: string;
  busy: boolean;
  requestClose: () => void;
  resolvedCloseLabel: string;
}

const ModalDialogContext = createContext<ModalDialogContextValue | null>(null);

function hasOpenPopoverDescendant(dialog: HTMLDialogElement | null): boolean {
  if (!dialog) {
    return false;
  }
  try {
    if (dialog.querySelector("[popover]:popover-open")) {
      return true;
    }
  } catch {
    // Ignore unsupported :popover-open selector in legacy or test DOM engines.
  }
  return Boolean(
    dialog.querySelector(
      '.themed-select-listbox[data-open="true"], .momiji-popover-panel[data-open="true"]',
    ),
  );
}

function isOutsideDialog(
  event: ReactPointerEvent<HTMLDialogElement>,
  dialog: HTMLDialogElement | null,
): boolean {
  if (!dialog || event.target !== dialog) {
    return false;
  }
  const rect = dialog.getBoundingClientRect();
  if (rect.width === 0 && rect.height === 0) {
    return true;
  }
  return (
    event.clientX < rect.left ||
    event.clientX > rect.right ||
    event.clientY < rect.top ||
    event.clientY > rect.bottom
  );
}

function ModalDialogHeader({ variant = "default", className, children }: ModalDialogHeaderProps) {
  const ctx = useContext(ModalDialogContext);
  if (!ctx) {
    throw new Error("ModalDialog.Header must be used within ModalDialog");
  }
  const headClasses = [
    "modal-dialog-head",
    variant === "tonal" ? "modal-dialog-head--tonal" : undefined,
    className,
  ]
    .filter(Boolean)
    .join(" ");
  return (
    <div className={headClasses}>
      <div className="modal-dialog-head-slot">{children}</div>
      <button
        type="button"
        className="btn btn-ghost modal-dialog-close"
        disabled={ctx.busy}
        onClick={ctx.requestClose}
        aria-label={ctx.resolvedCloseLabel}
      >
        <Icon name="close" className="icon-sm" />
      </button>
    </div>
  );
}

function ModalDialogTitle({ className, children }: ModalDialogTitleProps) {
  const ctx = useContext(ModalDialogContext);
  if (!ctx) {
    throw new Error("ModalDialog.Title must be used within ModalDialog");
  }
  return (
    <h2 id={ctx.titleId} className={className}>
      {children}
    </h2>
  );
}

function ModalDialogBody({ className, children }: ModalDialogBodyProps) {
  const ctx = useContext(ModalDialogContext);
  return (
    <div className={className ? `modal-dialog-body ${className}` : "modal-dialog-body"}>
      {ctx?.description && (
        <p id={ctx.descriptionId} className="modal-dialog-description">
          {ctx.description}
        </p>
      )}
      {children}
    </div>
  );
}

function ModalDialogFooter({ className, children }: ModalDialogFooterProps) {
  return (
    <div className={className ? `modal-dialog-footer ${className}` : "modal-dialog-footer"}>
      {children}
    </div>
  );
}

type ModalSlotComponent =
  | typeof ModalDialogHeader
  | typeof ModalDialogTitle
  | typeof ModalDialogBody
  | typeof ModalDialogFooter;

function containsModalSlot(node: ReactNode, target: ModalSlotComponent): boolean {
  let found = false;
  Children.forEach(node, (child) => {
    if (found || !isValidElement(child)) {
      return;
    }
    if (child.type === target) {
      found = true;
      return;
    }
    const props = child.props as { children?: ReactNode } | undefined;
    if (props?.children !== undefined && containsModalSlot(props.children, target)) {
      found = true;
    }
  });
  return found;
}

/**
 * Accessible native `<dialog>` wrapper with backdrop-click, Escape, focus restoration,
 * and optional `ModalDialog.Header` / `ModalDialog.Title` / `ModalDialog.Body` / `ModalDialog.Footer`
 * compound slots for custom headers and `<form>` layouts.
 */
function ModalDialogRoot({
  open,
  title,
  description,
  onClose,
  busy = false,
  size = "md",
  mobilePresentation = "dialog",
  closeLabel,
  initialFocusRef,
  footer,
  className,
  children,
}: ModalDialogProps) {
  const { t } = useTranslation("common");
  const dialogRef = useRef<HTMLDialogElement>(null);
  const previousFocusRef = useRef<HTMLElement | null>(null);
  const pointerDownOutsideRef = useRef(false);
  const wasOpenRef = useRef(false);
  const titleId = useId();
  const descriptionId = useId();

  useLayoutEffect(() => {
    if (!open) {
      return;
    }
    const dialog = dialogRef.current;
    const viewport = window.visualViewport;
    if (!dialog || !viewport) {
      return;
    }

    const syncViewport = () => {
      const height = viewport.height;
      if (!Number.isFinite(height) || height <= 0) {
        return;
      }
      const layoutHeight = document.documentElement.clientHeight || window.innerHeight;
      const offsetTop = Math.max(0, viewport.offsetTop);
      const bottom = Math.max(0, layoutHeight - offsetTop - height);
      dialog.style.setProperty("--modal-viewport-block-size", `${height}px`);
      dialog.style.setProperty("--modal-viewport-block-start", `${offsetTop}px`);
      dialog.style.setProperty("--modal-viewport-block-end", `${bottom}px`);
    };

    syncViewport();
    viewport.addEventListener("resize", syncViewport);
    viewport.addEventListener("scroll", syncViewport);
    return () => {
      viewport.removeEventListener("resize", syncViewport);
      viewport.removeEventListener("scroll", syncViewport);
      dialog.style.removeProperty("--modal-viewport-block-size");
      dialog.style.removeProperty("--modal-viewport-block-start");
      dialog.style.removeProperty("--modal-viewport-block-end");
    };
  }, [open]);

  useLayoutEffect(() => {
    const dialog = dialogRef.current;
    if (!dialog) {
      return;
    }

    if (open) {
      if (wasOpenRef.current) {
        return;
      }
      wasOpenRef.current = true;
      if (
        document.activeElement instanceof HTMLElement &&
        !dialog.contains(document.activeElement)
      ) {
        previousFocusRef.current = document.activeElement;
      }
      if (!dialog.open) {
        if (typeof dialog.showModal === "function") {
          dialog.showModal();
        } else {
          dialog.setAttribute("open", "");
        }
      }
      const preferred = initialFocusRef?.current;
      let focusTarget: HTMLElement | null = null;
      if (preferred && dialog.contains(preferred)) {
        focusTarget = preferred;
      } else if (!dialog.contains(document.activeElement)) {
        focusTarget = dialog.querySelector<HTMLElement>(
          "button:not(:disabled), [href], input:not(:disabled), select:not(:disabled), textarea:not(:disabled), [tabindex]:not([tabindex='-1'])",
        );
      }
      if (focusTarget && document.activeElement !== focusTarget) {
        focusTarget.focus({ preventScroll: true });
      }
    } else {
      wasOpenRef.current = false;
      if (dialog.open || dialog.hasAttribute("open")) {
        if (typeof dialog.close === "function") {
          dialog.close();
        } else {
          dialog.removeAttribute("open");
        }
        const prev = previousFocusRef.current;
        previousFocusRef.current = null;
        if (prev?.isConnected) {
          prev.focus({ preventScroll: true });
        }
      }
    }
  }, [initialFocusRef, open]);

  const requestClose = () => {
    if (!busy) {
      onClose();
    }
  };

  const resolvedCloseLabel = closeLabel ?? t("spotlight.close", "Close");
  const hasHeaderSlot = containsModalSlot(children, ModalDialogHeader);
  const hasTitleSlot = containsModalSlot(children, ModalDialogTitle);
  const hasBodySlot = containsModalSlot(children, ModalDialogBody);
  const hasFooterSlot = containsModalSlot(children, ModalDialogFooter);
  const usesCompoundLayout = hasHeaderSlot || hasBodySlot || hasFooterSlot;

  if (open && title === undefined && !(hasHeaderSlot && hasTitleSlot)) {
    throw new Error(
      "ModalDialog requires either a title prop or <ModalDialog.Header> with <ModalDialog.Title>",
    );
  }

  const useAriaLabelledBy = hasHeaderSlot ? hasTitleSlot : title !== undefined;
  const useAriaLabel = hasHeaderSlot && !hasTitleSlot && title !== undefined;

  return (
    <ModalDialogContext.Provider
      value={{ titleId, description, descriptionId, busy, requestClose, resolvedCloseLabel }}
    >
      <dialog
        ref={dialogRef}
        className={className ? `modal-dialog ${className}` : "modal-dialog"}
        data-size={size}
        data-mobile-presentation={mobilePresentation}
        aria-modal="true"
        aria-label={useAriaLabel ? title : undefined}
        aria-labelledby={useAriaLabelledBy ? titleId : undefined}
        aria-describedby={description ? descriptionId : undefined}
        aria-busy={busy || undefined}
        {...({ closedby: !busy ? "any" : "none" } as Record<string, string>)}
        onCancel={(e) => {
          if (e.defaultPrevented || hasOpenPopoverDescendant(dialogRef.current)) {
            return;
          }
          e.preventDefault();
          requestClose();
        }}
        onKeyDown={(e) => {
          if (e.defaultPrevented || hasOpenPopoverDescendant(dialogRef.current)) {
            return;
          }
          if (e.key === "Escape" && !isImeComposingEvent(e.nativeEvent)) {
            e.preventDefault();
            requestClose();
          }
        }}
        onPointerDown={(e) => {
          if (hasOpenPopoverDescendant(dialogRef.current)) {
            pointerDownOutsideRef.current = false;
            return;
          }
          pointerDownOutsideRef.current = isOutsideDialog(e, dialogRef.current);
        }}
        onPointerUp={(e) => {
          if (pointerDownOutsideRef.current && isOutsideDialog(e, dialogRef.current)) {
            requestClose();
          }
          pointerDownOutsideRef.current = false;
        }}
      >
        <div className="modal-dialog-inner">
          {!hasHeaderSlot && (
            <div className="modal-dialog-head">
              <h2 id={titleId}>{title}</h2>
              <button
                type="button"
                className="btn btn-ghost modal-dialog-close"
                disabled={busy}
                onClick={requestClose}
                aria-label={resolvedCloseLabel}
              >
                <Icon name="close" className="icon-sm" />
              </button>
            </div>
          )}
          {usesCompoundLayout ? (
            children
          ) : (
            <div className="modal-dialog-body">
              {description && (
                <p id={descriptionId} className="modal-dialog-description">
                  {description}
                </p>
              )}
              {children}
            </div>
          )}
          {footer !== undefined && !hasFooterSlot && (
            <div className="modal-dialog-footer">{footer}</div>
          )}
        </div>
      </dialog>
    </ModalDialogContext.Provider>
  );
}

export const ModalDialog = Object.assign(ModalDialogRoot, {
  Header: ModalDialogHeader,
  Title: ModalDialogTitle,
  Body: ModalDialogBody,
  Footer: ModalDialogFooter,
});
