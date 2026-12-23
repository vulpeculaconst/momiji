import "./collections.css";
import { buildCloneCandidateTitle, collectionKeys } from "@momiji/core/collections";
import { normalizeRichDoc, type RichDoc } from "@momiji/core/richtext";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { useNavigate } from "react-router";
import { apiClient } from "../../lib/api";
import { ApiErrorBanner, Button, ModalDialog } from "../../ui";
import { CollectionMetaFields, toApiRichDoc } from "./CollectionMetaFields";

export interface CloneCollectionDialogProps {
  open: boolean;
  onClose: () => void;
  collectionId: string;
  initialTitle: string;
  initialDescription: RichDoc | null;
}

export function CloneCollectionDialog({
  open,
  onClose,
  collectionId,
  initialTitle,
  initialDescription,
}: CloneCollectionDialogProps) {
  const { t } = useTranslation(["collections", "common"]);
  const queryClient = useQueryClient();
  const navigate = useNavigate();

  const [title, setTitle] = useState("");
  const [description, setDescription] = useState<RichDoc | null>(null);
  const [includeNotes, setIncludeNotes] = useState(true);

  const cloneMutation = useMutation({
    mutationFn: () =>
      apiClient.collections.clone(collectionId, {
        title: title.trim() || undefined,
        description: toApiRichDoc(description),
        includeNotes,
      }),
    onSuccess: async (cloned) => {
      await queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
      onClose();
      void navigate(`/decks/${encodeURIComponent(cloned.id)}`);
    },
  });

  const resetClone = cloneMutation.reset;
  const wasOpenRef = useRef(false);

  useEffect(() => {
    const wasOpen = wasOpenRef.current;
    wasOpenRef.current = open;
    if (wasOpen && !open) {
      resetClone();
      return;
    }
    if (!open) {
      return;
    }
    if (!wasOpen) {
      resetClone();
      setTitle(buildCloneCandidateTitle(initialTitle, t("collections:actions.clone")));
      setDescription(normalizeRichDoc(initialDescription));
      setIncludeNotes(true);
    }
  }, [initialDescription, initialTitle, open, resetClone, t]);

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    cloneMutation.mutate();
  };

  return (
    <ModalDialog
      open={open}
      onClose={onClose}
      busy={cloneMutation.isPending}
      size="sm"
      title={t("collections:clone_dialog.title")}
    >
      {open && (
        <form onSubmit={handleSubmit}>
          <ModalDialog.Body className="collection-dialog-form">
            <CollectionMetaFields
              title={title}
              onTitleChange={setTitle}
              description={description}
              onDescriptionChange={setDescription}
              descriptionEditorVariant="compact"
              error={cloneMutation.error}
              disabled={cloneMutation.isPending}
              titleLabel={t("collections:clone_dialog.title_label")}
              titlePlaceholder=""
              descriptionLabel={t("collections:clone_dialog.description_label")}
              descriptionPlaceholder=""
            />

            <label className="check-row">
              <input
                type="checkbox"
                checked={includeNotes}
                disabled={cloneMutation.isPending}
                onChange={(event) => setIncludeNotes(event.target.checked)}
              />
              <span>{t("collections:clone_dialog.include_notes")}</span>
            </label>

            {cloneMutation.isError && (
              <ApiErrorBanner
                error={cloneMutation.error}
                namespace="collections"
                highlightedFields={["title", "description"]}
              />
            )}
          </ModalDialog.Body>

          <ModalDialog.Footer>
            <Button variant="ghost" disabled={cloneMutation.isPending} onClick={onClose}>
              {t("collections:actions.cancel")}
            </Button>
            <Button
              type="submit"
              variant="primary"
              disabled={cloneMutation.isPending || !title.trim()}
              aria-busy={cloneMutation.isPending || undefined}
            >
              {t("collections:clone_dialog.submit")}
            </Button>
          </ModalDialog.Footer>
        </form>
      )}
    </ModalDialog>
  );
}
