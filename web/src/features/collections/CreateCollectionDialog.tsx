import "./collections.css";
import type { CollectionVisibility, IncludeComponentsMode } from "@momiji/core/api";
import { canPublishCollections, collectionKeys } from "@momiji/core/collections";
import type { RichDoc } from "@momiji/core/richtext";
import { useApiFieldError, useLocale } from "@momiji/react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { useNavigate } from "react-router";
import { apiClient } from "../../lib/api";
import { ApiErrorBanner, Button, Divider, Icon, ModalDialog, Surface, useToast } from "../../ui";
import { useAuth } from "../auth";
import { CollectionMetaFields, toApiRichDoc } from "./CollectionMetaFields";
import { CollectionPolicyFields } from "./CollectionPolicyFields";

export interface CreateCollectionDialogProps {
  open: boolean;
  onClose: () => void;
}

/** Modal dialog for creating a new root deck with collapsed default authoring options. */
export function CreateCollectionDialog({ open, onClose }: CreateCollectionDialogProps) {
  const { t } = useTranslation("collections");
  const locale = useLocale();
  const { user } = useAuth();
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const toast = useToast();
  const fieldError = useApiFieldError("collections");

  const [title, setTitle] = useState("");
  const [description, setDescription] = useState<RichDoc | null>(null);
  const [visibility, setVisibility] = useState<CollectionVisibility>("private");
  const [includeComponents, setIncludeComponents] = useState<IncludeComponentsMode>("none");
  const [skipEarlier, setSkipEarlier] = useState(true);
  const [enabledLocales, setEnabledLocales] = useState<string[]>([locale]);
  const [primaryLocale, setPrimaryLocale] = useState<string>(locale);
  const [optionsOpen, setOptionsOpen] = useState(false);

  const allowPublish = canPublishCollections(user);

  const createMutation = useMutation({
    mutationFn: () =>
      apiClient.collections.create({
        title: title.trim(),
        description: description ? toApiRichDoc(description) : undefined,
        visibility: allowPublish ? visibility : "private",
        settings: {
          defaultIncludeComponents: includeComponents,
          defaultSkipEarlierItems: skipEarlier,
          enabledLocales,
          primaryLocale,
        },
      }),
    onSuccess: async (created) => {
      onClose();
      await queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
      toast.show(t("form.created_toast", { title: created.title }), "success");
      void navigate(`/decks/${encodeURIComponent(created.id)}/edit`);
    },
  });

  const resetCreate = createMutation.reset;
  const wasOpenRef = useRef(false);

  useEffect(() => {
    const wasOpen = wasOpenRef.current;
    wasOpenRef.current = open;
    if (wasOpen && !open) {
      resetCreate();
      return;
    }
    if (!open) {
      return;
    }
    if (!wasOpen) {
      resetCreate();
      setTitle("");
      setDescription(null);
      setVisibility("private");
      setIncludeComponents("none");
      setSkipEarlier(true);
      setEnabledLocales([locale]);
      setPrimaryLocale(locale);
      setOptionsOpen(false);
    }
  }, [locale, open, resetCreate]);

  useEffect(() => {
    if (allowPublish && fieldError(createMutation.error, "visibility")) {
      setOptionsOpen(true);
    }
  }, [allowPublish, createMutation.error, fieldError]);

  const handleClose = () => {
    resetCreate();
    onClose();
  };

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (createMutation.isPending || !title.trim()) {
      return;
    }
    createMutation.mutate();
  };

  return (
    <ModalDialog
      open={open}
      onClose={handleClose}
      busy={createMutation.isPending}
      size="md"
      title={t("form.create_title")}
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
              error={createMutation.error}
              disabled={createMutation.isPending}
            />

            <Surface variant="well" tone="recessed" padding="none" radius="squircle-sm">
              <details
                className="collections-details"
                open={optionsOpen}
                onToggle={(event) => setOptionsOpen(event.currentTarget.open)}
              >
                <summary className="collections-details-summary">
                  <Icon name="sliders" className="icon-sm" />
                  <span>{t("form.more_options")}</span>
                </summary>
                <Divider variant="inset" spacing="none" />
                <div className="collections-details-body">
                  <CollectionPolicyFields
                    variant="modal"
                    showVisibility={allowPublish}
                    visibility={visibility}
                    onVisibilityChange={setVisibility}
                    allowPublishedOption={allowPublish}
                    defaultIncludeComponents={includeComponents}
                    onDefaultIncludeComponentsChange={setIncludeComponents}
                    defaultSkipEarlier={skipEarlier}
                    onDefaultSkipEarlierChange={setSkipEarlier}
                    enabledLocales={enabledLocales}
                    onEnabledLocalesChange={setEnabledLocales}
                    primaryLocale={primaryLocale}
                    onPrimaryLocaleChange={setPrimaryLocale}
                    error={createMutation.error}
                    disabled={createMutation.isPending}
                  />
                </div>
              </details>
            </Surface>

            {createMutation.isError && (
              <ApiErrorBanner
                error={createMutation.error}
                namespace="collections"
                highlightedFields={
                  allowPublish ? ["title", "description", "visibility"] : ["title", "description"]
                }
              />
            )}
          </ModalDialog.Body>

          <ModalDialog.Footer>
            <Button variant="ghost" disabled={createMutation.isPending} onClick={handleClose}>
              {t("actions.cancel")}
            </Button>
            <Button
              type="submit"
              variant="primary"
              disabled={createMutation.isPending || !title.trim()}
              aria-busy={createMutation.isPending || undefined}
            >
              {t("form.create_submit")}
            </Button>
          </ModalDialog.Footer>
        </form>
      )}
    </ModalDialog>
  );
}
