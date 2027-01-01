import "./srs.css";
import { useDeleteSRSEnrollmentMutation, useSRSDeckSummaryQuery } from "@momiji/react/srs";
import { useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { ApiErrorBanner, Button, ModalDialog, useToast } from "../../ui";

export interface UnenrollDeckDialogProps {
  open: boolean;
  collectionId: string;
  deckTitle: string;
  /** Optional pre-fetched unique active card count. When omitted, fetched lazily while open. */
  uniqueActiveCardCount?: number;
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

  const shouldFetchSummary = open && uniqueActiveCardCount === undefined;
  const summaryQuery = useSRSDeckSummaryQuery(collectionId, shouldFetchSummary);
  const resolvedUniqueCount =
    uniqueActiveCardCount ?? summaryQuery.data?.uniqueActiveCardCount ?? 0;
  const isLoadingCount = shouldFetchSummary && summaryQuery.isPending;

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
        params: resolvedUniqueCount > 0 && suspendUnique ? { suspendUnique: true } : undefined,
      });
      toast.show(
        resolvedUniqueCount > 0 && suspendUnique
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
            leadingIcon="log-out"
            disabled={deleteMutation.isPending || isLoadingCount}
            aria-busy={deleteMutation.isPending || undefined}
            onClick={() => void handleConfirm()}
          >
            {t("configure.unenroll")}
          </Button>
        </>
      }
    >
      <div className="srs-unenroll-body">
        {isLoadingCount ? (
          <p className="loading-indicator" role="status">
            {t("configure.loading_unique_cards")}
          </p>
        ) : shouldFetchSummary && summaryQuery.isError ? (
          <>
            <ApiErrorBanner error={summaryQuery.error} namespace="srs" />
            <p className="srs-muted">{t("configure.unenroll_summary_error")}</p>
            <div>
              <Button variant="ghost" size="sm" onClick={() => void summaryQuery.refetch()}>
                {t("configure.retry")}
              </Button>
            </div>
          </>
        ) : resolvedUniqueCount > 0 ? (
          <>
            <label className="check-row">
              <input
                type="checkbox"
                checked={suspendUnique}
                disabled={deleteMutation.isPending}
                onChange={(event) => setSuspendUnique(event.target.checked)}
              />
              <span>{t("configure.suspend_unique", { count: resolvedUniqueCount })}</span>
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
