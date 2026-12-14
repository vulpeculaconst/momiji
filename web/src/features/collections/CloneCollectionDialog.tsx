import "./collections.css";
import { COLLECTION_LIMITS, collectionKeys } from "@momiji/core/collections";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { useNavigate } from "react-router";
import { apiClient } from "../../lib/api";
import { FormField, ModalDialog } from "../../ui";
import { OverlayErrorBanner } from "../overlays/OverlayErrorBanner";
import { getCollectionFieldErrorText } from "./CollectionFieldError";

export interface CloneCollectionDialogProps {
  open: boolean;
  onClose: () => void;
  collectionId: string;
  initialTitle: string;
  initialDescription: string;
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
  const [description, setDescription] = useState("");
  const [includeNotes, setIncludeNotes] = useState(true);

  const cloneMutation = useMutation({
    mutationFn: () =>
      apiClient.collections.clone(collectionId, {
        title: title.trim() || undefined,
        description: description.trim() || undefined,
        includeNotes,
      }),
    onSuccess: async (cloned) => {
      await queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
      onClose();
      void navigate(`/decks/${encodeURIComponent(cloned.id)}`);
    },
  });

  const resetClone = cloneMutation.reset;
  const wasOpenRef = useRef(open);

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
    }
    const candidate = `${initialTitle} (${t("collections:actions.clone")})`;
    setTitle(candidate.slice(0, COLLECTION_LIMITS.maxTitle));
    setDescription(initialDescription);
    setIncludeNotes(true);
  }, [initialDescription, initialTitle, open, resetClone, t]);

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    cloneMutation.mutate();
  };

  const titleError = getCollectionFieldErrorText(cloneMutation.error, "title", t);
  const descError = getCollectionFieldErrorText(cloneMutation.error, "description", t);

  return (
    <ModalDialog
      open={open}
      onClose={onClose}
      busy={cloneMutation.isPending}
      size="sm"
      title={t("collections:clone_dialog.title")}
    >
      <form onSubmit={handleSubmit}>
        <ModalDialog.Body className="collection-dialog-form">
          <FormField error={titleError} disabled={cloneMutation.isPending}>
            <FormField.Label>{t("collections:clone_dialog.title_label")}</FormField.Label>
            <FormField.Input
              type="text"
              maxLength={COLLECTION_LIMITS.maxTitle}
              required
              value={title}
              onChange={(event) => setTitle(event.target.value)}
              onClear={() => setTitle("")}
            />
            <FormField.Error />
          </FormField>

          <FormField error={descError} disabled={cloneMutation.isPending}>
            <FormField.Label>{t("collections:clone_dialog.description_label")}</FormField.Label>
            <FormField.Textarea
              className="collection-textarea"
              maxLength={COLLECTION_LIMITS.maxDescription}
              value={description}
              onChange={(event) => setDescription(event.target.value)}
              onClear={() => setDescription("")}
            />
            <FormField.Error />
          </FormField>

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
            <OverlayErrorBanner
              error={cloneMutation.error}
              namespace="collections"
              highlightedFields={["title", "description"]}
            />
          )}
        </ModalDialog.Body>

        <ModalDialog.Footer>
          <button
            type="button"
            className="btn btn-ghost"
            disabled={cloneMutation.isPending}
            onClick={onClose}
          >
            {t("collections:actions.cancel")}
          </button>
          <button
            type="submit"
            className="btn btn-primary"
            disabled={cloneMutation.isPending || !title.trim()}
            aria-busy={cloneMutation.isPending || undefined}
          >
            {t("collections:clone_dialog.submit")}
          </button>
        </ModalDialog.Footer>
      </form>
    </ModalDialog>
  );
}
