import { collectionKeys } from "@momiji/core/collections";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { ApiErrorBanner } from "../../lib/ApiErrorBanner";
import { apiClient } from "../../lib/api";
import { Button, ModalDialog, useToast } from "../../ui";
import { CollectionMetaFields } from "./CollectionMetaFields";

export function CreateChildDeckDialog({
  open,
  onClose,
  parentId,
}: {
  open: boolean;
  onClose: () => void;
  parentId: string;
}) {
  const { t } = useTranslation(["collections", "common"]);
  const queryClient = useQueryClient();
  const toast = useToast();
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");

  const createChildMutation = useMutation({
    mutationFn: () =>
      apiClient.collections.createChild(parentId, {
        title: title.trim(),
        description: description.trim() || undefined,
      }),
    onSuccess: async (created) => {
      toast.show(
        t("collections:decks_tree.created_child_toast", { title: created.title }),
        "success",
      );
      await queryClient.invalidateQueries({ queryKey: collectionKeys.detail(parentId) });
      await queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
      onClose();
    },
  });

  const resetMutation = createChildMutation.reset;
  const wasOpenRef = useRef(open);
  useEffect(() => {
    const wasOpen = wasOpenRef.current;
    wasOpenRef.current = open;
    if (wasOpen && !open) {
      resetMutation();
      setTitle("");
      setDescription("");
    }
  }, [open, resetMutation]);

  return (
    <ModalDialog
      open={open}
      onClose={onClose}
      busy={createChildMutation.isPending}
      size="sm"
      title={t("collections:form.create_child_title")}
    >
      <form
        onSubmit={(event: FormEvent<HTMLFormElement>) => {
          event.preventDefault();
          if (title.trim()) {
            createChildMutation.mutate();
          }
        }}
      >
        <ModalDialog.Body className="collection-dialog-form">
          <CollectionMetaFields
            title={title}
            onTitleChange={setTitle}
            description={description}
            onDescriptionChange={setDescription}
            error={createChildMutation.error}
            disabled={createChildMutation.isPending}
          />

          {createChildMutation.isError && (
            <ApiErrorBanner
              error={createChildMutation.error}
              namespace="collections"
              highlightedFields={["title", "description"]}
            />
          )}
        </ModalDialog.Body>

        <ModalDialog.Footer>
          <Button variant="ghost" disabled={createChildMutation.isPending} onClick={onClose}>
            {t("collections:actions.cancel")}
          </Button>
          <Button
            type="submit"
            variant="primary"
            disabled={createChildMutation.isPending || !title.trim()}
            aria-busy={createChildMutation.isPending || undefined}
          >
            {t("collections:form.create_submit")}
          </Button>
        </ModalDialog.Footer>
      </form>
    </ModalDialog>
  );
}
