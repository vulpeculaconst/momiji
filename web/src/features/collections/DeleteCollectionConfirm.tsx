import type { CollectionDetailDTO } from "@momiji/core/api";
import { collectionKeys } from "@momiji/core/collections";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { useNavigate } from "react-router";
import { ApiErrorBanner } from "../../lib/ApiErrorBanner";
import { apiClient } from "../../lib/api";
import { ConfirmDialog, useToast } from "../../ui";

/** Shared delete mutation and confirmation dialog state for a collection. */
export function useDeleteCollection(
  collection: Pick<CollectionDetailDTO, "id" | "title" | "parentId"> | undefined,
) {
  const { t } = useTranslation(["collections", "common"]);
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const toast = useToast();
  const [open, setOpen] = useState(false);

  const mutation = useMutation({
    mutationFn: () => apiClient.collections.remove(collection?.id ?? ""),
    onSuccess: async () => {
      const parentId = collection?.parentId;
      setOpen(false);
      await queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
      if (collection?.title) {
        toast.show(
          t("collections:delete_dialog.deleted_toast", { title: collection.title }),
          "success",
        );
      }
      if (parentId) {
        await queryClient.invalidateQueries({ queryKey: collectionKeys.detail(parentId) });
        void navigate(`/decks/${encodeURIComponent(parentId)}`, { replace: true });
      } else {
        void navigate("/decks", { replace: true });
      }
    },
  });

  const reset = mutation.reset;

  return {
    open,
    isPending: mutation.isPending,
    error: mutation.error,
    openConfirm: () => {
      reset();
      setOpen(true);
    },
    closeConfirm: () => {
      reset();
      setOpen(false);
    },
    confirmDelete: () => mutation.mutate(),
  };
}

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
