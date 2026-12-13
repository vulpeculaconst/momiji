import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { ModalDialog } from "./ModalDialog";

export type ConfirmDialogVariant = "default" | "danger";

export interface ConfirmDialogProps {
  open: boolean;
  title: string;
  description?: string;
  confirmLabel: string;
  cancelLabel?: string;
  closeLabel?: string;
  variant?: ConfirmDialogVariant;
  busy?: boolean;
  onConfirm: () => void;
  onCancel: () => void;
  children?: ReactNode;
}

/** Confirmation modal built on `ModalDialog` with default and danger action variants. */
export function ConfirmDialog({
  open,
  title,
  description,
  confirmLabel,
  cancelLabel,
  closeLabel,
  variant = "default",
  busy = false,
  onConfirm,
  onCancel,
  children,
}: ConfirmDialogProps) {
  const { t } = useTranslation("auth");
  const resolvedCancel = cancelLabel ?? t("actions.cancel", "Cancel");

  return (
    <ModalDialog
      open={open}
      title={title}
      description={description}
      size="sm"
      busy={busy}
      closeLabel={closeLabel}
      onClose={onCancel}
      footer={
        <>
          <button type="button" className="btn btn-ghost" disabled={busy} onClick={onCancel}>
            {resolvedCancel}
          </button>
          <button
            type="button"
            className={variant === "danger" ? "btn btn-danger" : "btn btn-primary"}
            disabled={busy}
            aria-busy={busy || undefined}
            onClick={onConfirm}
          >
            {confirmLabel}
          </button>
        </>
      }
    >
      {children}
    </ModalDialog>
  );
}
