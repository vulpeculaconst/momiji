import { useTranslation } from "react-i18next";
import { ApiErrorBanner, ConfirmDialog } from "../../ui";

export interface DeleteCollectionConfirmProps {
  open: boolean;
  collectionTitle: string;
  isNested: boolean;
  isPending: boolean;
  error: unknown;
  onConfirm: () => void;
  onCancel: () => void;
}

/** Shared danger ConfirmDialog for deleting a root or nested deck. */
export function DeleteCollectionConfirm({
  open,
  collectionTitle,
  isNested,
  isPending,
  error,
  onConfirm,
  onCancel,
}: DeleteCollectionConfirmProps) {
  const { t } = useTranslation(["collections", "common"]);
  const description = isNested
    ? t("collections:delete_dialog.body_nested", { title: collectionTitle })
    : t("collections:delete_dialog.body_deck", { title: collectionTitle });

  return (
    <ConfirmDialog
      open={open}
      title={t("collections:delete_dialog.title")}
      description={description}
      confirmLabel={t("collections:delete_dialog.confirm")}
      cancelLabel={t("collections:actions.cancel")}
      variant="danger"
      busy={isPending}
      onConfirm={onConfirm}
      onCancel={onCancel}
    >
      <ApiErrorBanner error={error} namespace="collections" />
    </ConfirmDialog>
  );
}
