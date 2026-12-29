import "./srs.css";
import { useDeleteSRSEnrollmentMutation } from "@momiji/react/srs";
import { useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { ApiErrorBanner, Button, ModalDialog, useToast } from "../../ui";

export interface UnenrollDeckDialogProps {
  open: boolean;
  collectionId: string;
  deckTitle: string;
  uniqueActiveCardCount: number;
  onClose: () => void;
}

/** Confirmation `<dialog>` for un-enrolling a deck with optional unique-card suspension. */
export function UnenrollDeckDialog({
  open,
  collectionId,
  deckTitle,
  uniqueActiveCardCount,
  onClose,
}: UnenrollDeckDialogProps) {
  const { t } = useTranslation("srs");
  const toast = useToast();
  const deleteMutation = useDeleteSRSEnrollmentMutation();
  const { reset: resetDelete } = deleteMutation;

  const [suspendUnique, setSuspendUnique] = useState(false);
  const wasOpenRef = useRef(false);

  useEffect(() => {
    if (open && !wasOpenRef.current) {
      setSuspendUnique(false);
      resetDelete();
    }
    wasOpenRef.current = open;
  }, [open, resetDelete]);

  const handleConfirm = async () => {
    try {
      await deleteMutation.mutateAsync({
        collectionId,
        params: uniqueActiveCardCount > 0 && suspendUnique ? { suspendUnique: true } : undefined,
      });
      toast.show(
        uniqueActiveCardCount > 0 && suspendUnique
          ? t("deck.unenrolled_suspended_toast", { title: deckTitle })
          : t("deck.unenrolled_toast", { title: deckTitle }),
        "success",
      );
      onClose();
    } catch {
      // Error surfaced inline via ApiErrorBanner
    }
  };

  return (
    <ModalDialog
      open={open}
      size="sm"
      title={t("configure.unenroll_title")}
      description={t("configure.unenroll_body", { title: deckTitle })}
      busy={deleteMutation.isPending}
      onClose={onClose}
      footer={
        <>
          <Button variant="ghost" disabled={deleteMutation.isPending} onClick={onClose}>
            {t("configure.cancel")}
          </Button>
          <Button
            variant="danger"
            leadingIcon="trash"
            disabled={deleteMutation.isPending}
            aria-busy={deleteMutation.isPending || undefined}
            onClick={() => void handleConfirm()}
          >
            {t("configure.unenroll")}
          </Button>
        </>
      }
    >
      <div className="srs-unenroll-body">
        {uniqueActiveCardCount > 0 ? (
          <>
            <label className="srs-unenroll-check">
              <input
                type="checkbox"
                checked={suspendUnique}
                disabled={deleteMutation.isPending}
                onChange={(event) => setSuspendUnique(event.target.checked)}
              />
              <span>{t("configure.suspend_unique", { count: uniqueActiveCardCount })}</span>
            </label>
            <p className="srs-muted">{t("configure.suspend_unique_note")}</p>
          </>
        ) : (
          <p className="srs-muted">{t("configure.suspend_unique_none")}</p>
        )}

        {deleteMutation.isError && <ApiErrorBanner error={deleteMutation.error} namespace="srs" />}
      </div>
    </ModalDialog>
  );
}
