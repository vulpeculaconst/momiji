import "./collections.css";
import { COLLECTION_LIMITS, collectionKeys } from "@momiji/core/collections";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useEffect, useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { useNavigate } from "react-router";
import { apiClient } from "../../lib/api";
import { ModalDialog } from "../../ui";
import { OverlayErrorBanner } from "../overlays/OverlayErrorBanner";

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

  const titleId = useId();
  const descId = useId();

  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [includeNotes, setIncludeNotes] = useState(true);

  useEffect(() => {
    if (open) {
      const candidate = `${initialTitle} (${t("collections:actions.clone")})`;
      setTitle(candidate.slice(0, COLLECTION_LIMITS.maxTitle));
      setDescription(initialDescription);
      setIncludeNotes(true);
    }
  }, [initialDescription, initialTitle, open, t]);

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
      void navigate(`/collections/${encodeURIComponent(cloned.id)}`);
    },
  });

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
      footer={
        <>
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
            form="clone-collection-form"
            className="btn btn-primary"
            disabled={cloneMutation.isPending || !title.trim()}
            aria-busy={cloneMutation.isPending || undefined}
          >
            {t("collections:clone_dialog.submit")}
          </button>
        </>
      }
    >
      <form id="clone-collection-form" className="collection-dialog-form" onSubmit={handleSubmit}>
        <div className="collection-field">
          <label className="collection-field-label" htmlFor={titleId}>
            {t("collections:clone_dialog.title_label")}
          </label>
          <input
            id={titleId}
            type="text"
            className="field-control"
            maxLength={COLLECTION_LIMITS.maxTitle}
            required
            disabled={cloneMutation.isPending}
            value={title}
            onChange={(event) => setTitle(event.target.value)}
          />
        </div>

        <div className="collection-field">
          <label className="collection-field-label" htmlFor={descId}>
            {t("collections:clone_dialog.description_label")}
          </label>
          <textarea
            id={descId}
            className="field-control collection-textarea"
            maxLength={COLLECTION_LIMITS.maxDescription}
            disabled={cloneMutation.isPending}
            value={description}
            onChange={(event) => setDescription(event.target.value)}
          />
        </div>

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
          <OverlayErrorBanner error={cloneMutation.error} namespace="collections" />
        )}
      </form>
    </ModalDialog>
  );
}
