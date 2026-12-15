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
  useEffect,
  useId,
  useRef,
} from "react";
import { useTranslation } from "react-i18next";
import { Icon } from "../Icon/Icon";

export type ModalDialogSize = "sm" | "md" | "lg";

export interface ModalDialogProps {
  open: boolean;
  title: string;
  description?: string;
  onClose: () => void;
  busy?: boolean;
  size?: ModalDialogSize;
  closeLabel?: string;
  initialFocusRef?: RefObject<HTMLElement | null>;
  footer?: ReactNode;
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
  description?: string;
  descriptionId: string;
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

function containsModalSlot(
  node: ReactNode,
  target: typeof ModalDialogBody | typeof ModalDialogFooter,
): boolean {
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
 * and optional `ModalDialog.Body` / `ModalDialog.Footer` compound slots for `<form>` layouts.
 */
function ModalDialogRoot({
  open,
  title,
  description,
  onClose,
  busy = false,
  size = "md",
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
  const titleId = useId();
  const descriptionId = useId();

  useEffect(() => {
    const dialog = dialogRef.current;
    if (!dialog) {
      return;
    }

    if (open) {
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
      if (!dialog.contains(document.activeElement)) {
        const preferred = initialFocusRef?.current;
        const focusTarget =
          preferred && dialog.contains(preferred)
            ? preferred
            : dialog.querySelector<HTMLElement>(
                "button:not(:disabled), [href], input:not(:disabled), select:not(:disabled), textarea:not(:disabled), [tabindex]:not([tabindex='-1'])",
              );
        focusTarget?.focus();
      }
    } else if (dialog.open || dialog.hasAttribute("open")) {
      if (typeof dialog.close === "function") {
        dialog.close();
      } else {
        dialog.removeAttribute("open");
      }
      const prev = previousFocusRef.current;
      previousFocusRef.current = null;
      if (prev?.isConnected) {
        prev.focus();
      }
    }
  }, [initialFocusRef, open]);

  const requestClose = () => {
    if (!busy) {
      onClose();
    }
  };

  const resolvedCloseLabel = closeLabel ?? t("spotlight.close", "Close");
  const hasBodySlot = containsModalSlot(children, ModalDialogBody);
  const hasFooterSlot = containsModalSlot(children, ModalDialogFooter);
  const usesCompoundLayout = hasBodySlot || hasFooterSlot;

  return (
    <ModalDialogContext.Provider value={{ description, descriptionId }}>
      <dialog
        ref={dialogRef}
        className={className ? `modal-dialog ${className}` : "modal-dialog"}
        data-size={size}
        aria-modal="true"
        aria-labelledby={titleId}
        aria-describedby={description ? descriptionId : undefined}
        aria-busy={busy || undefined}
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
  Body: ModalDialogBody,
  Footer: ModalDialogFooter,
});
