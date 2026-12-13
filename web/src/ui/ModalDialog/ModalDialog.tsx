import "./ModalDialog.css";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import {
  type ReactNode,
  type PointerEvent as ReactPointerEvent,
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
  footer?: ReactNode;
  className?: string;
  children: ReactNode;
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

/** Accessible native `<dialog>` wrapper with backdrop-click, Escape, and focus restoration. */
export function ModalDialog({
  open,
  title,
  description,
  onClose,
  busy = false,
  size = "md",
  closeLabel,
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
        const focusTarget = dialog.querySelector<HTMLElement>(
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
  }, [open]);

  const requestClose = () => {
    if (!busy) {
      onClose();
    }
  };

  const resolvedCloseLabel = closeLabel ?? t("spotlight.close", "Close");

  return (
    <dialog
      ref={dialogRef}
      className={className ? `modal-dialog ${className}` : "modal-dialog"}
      data-size={size}
      aria-modal="true"
      aria-labelledby={titleId}
      aria-describedby={description ? descriptionId : undefined}
      aria-busy={busy || undefined}
      onCancel={(e) => {
        e.preventDefault();
        requestClose();
      }}
      onKeyDown={(e) => {
        if (e.key === "Escape" && !isImeComposingEvent(e.nativeEvent)) {
          e.preventDefault();
          requestClose();
        }
      }}
      onPointerDown={(e) => {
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
        <div className="modal-dialog-body">
          {description && (
            <p id={descriptionId} className="modal-dialog-description">
              {description}
            </p>
          )}
          {children}
        </div>
        {footer !== undefined && <div className="modal-dialog-footer">{footer}</div>}
      </div>
    </dialog>
  );
}
