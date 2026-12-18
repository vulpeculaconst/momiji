import type { CollectionItemDTO } from "@momiji/core/api";
import { collectionKeys } from "@momiji/core/collections";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useEffect, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { ApiErrorBanner } from "../../lib/ApiErrorBanner";
import { apiClient } from "../../lib/api";
import { Button, ModalDialog, useToast } from "../../ui";
import { CollectionTargetList } from "./CollectionTargetList";
import { useEditableDeckTree } from "./deckTree";
import type { useCollectionsLocale } from "./useCollectionsLocale";

export function MoveItemDialog({
  item,
  collectionId,
  locale,
  onClose,
}: {
  item: CollectionItemDTO | null;
  collectionId: string;
  locale: ReturnType<typeof useCollectionsLocale>;
  onClose: () => void;
}) {
  const { t } = useTranslation(["collections", "common"]);
  const queryClient = useQueryClient();
  const toast = useToast();

  const editableQuery = useEditableDeckTree(Boolean(item));
  const targets = useMemo(
    () => editableQuery.nodes.filter((d) => d.id !== collectionId),
    [collectionId, editableQuery.nodes],
  );

  const [targetId, setTargetId] = useState("");

  useEffect(() => {
    if (!item) {
      setTargetId("");
      return;
    }
    if (targets.length > 0 && !targets.some((d) => d.id === targetId)) {
      setTargetId(targets[0]?.id ?? "");
    }
  }, [item, targetId, targets]);

  const moveMutation = useMutation({
    mutationFn: () => {
      if (!item) {
        return Promise.reject(new Error("No entry selected"));
      }
      return apiClient.collections.moveItem(
        collectionId,
        item.entry.id,
        { targetCollectionId: targetId },
        { locale },
      );
    },
    onSuccess: async () => {
      const targetTitle = targets.find((d) => d.id === targetId)?.title ?? "";
      const entryName = item?.entry.character ?? item?.entry.displayName ?? "";
      toast.show(
        t("collections:items.moved_toast", { entry: entryName, title: targetTitle }),
        "success",
      );
      await queryClient.invalidateQueries({ queryKey: collectionKeys.items(collectionId) });
      await queryClient.invalidateQueries({ queryKey: collectionKeys.items(targetId) });
      await queryClient.invalidateQueries({ queryKey: collectionKeys.details() });
      await queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
      onClose();
    },
  });

  const resetMove = moveMutation.reset;
  useEffect(() => {
    if (!item) {
      resetMove();
    }
  }, [item, resetMove]);

  const entryDisplay = item?.entry.character ?? item?.entry.displayName ?? "";

  return (
    <ModalDialog
      open={Boolean(item)}
      onClose={onClose}
      busy={moveMutation.isPending}
      size="sm"
      title={t("collections:items.move_title", { entry: entryDisplay })}
    >
      <form
        onSubmit={(event: FormEvent<HTMLFormElement>) => {
          event.preventDefault();
          if (targetId) {
            moveMutation.mutate();
          }
        }}
      >
        <ModalDialog.Body className="collection-dialog-form">
          {editableQuery.isPending ? (
            <p className="loading-indicator" role="status">
              {t("collections:hub.loading")}
            </p>
          ) : targets.length === 0 ? (
            <p className="prose">{t("collections:items.move_empty")}</p>
          ) : (
            <CollectionTargetList
              targets={targets}
              selectedId={targetId}
              onSelect={(deck) => setTargetId(deck.id)}
              label={t("collections:items.move_select_label")}
              disabled={moveMutation.isPending}
            />
          )}

          {moveMutation.isError && (
            <ApiErrorBanner error={moveMutation.error} namespace="collections" />
          )}
        </ModalDialog.Body>

        <ModalDialog.Footer>
          <Button variant="ghost" disabled={moveMutation.isPending} onClick={onClose}>
            {t("collections:actions.cancel")}
          </Button>
          <Button
            type="submit"
            variant="primary"
            disabled={moveMutation.isPending || !targetId}
            aria-busy={moveMutation.isPending || undefined}
          >
            {t("collections:actions.move")}
          </Button>
        </ModalDialog.Footer>
      </form>
    </ModalDialog>
  );
}
