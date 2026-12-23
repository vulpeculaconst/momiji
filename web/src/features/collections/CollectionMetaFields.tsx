import type { CollectionDetailDTO } from "@momiji/core/api";
import { COLLECTION_LIMITS } from "@momiji/core/collections";
import type { RichDoc } from "@momiji/core/richtext";
import { useApiFieldError } from "@momiji/react";
import { useTranslation } from "react-i18next";
import { FormField, RichTextEditor, type RichTextEditorVariant } from "../../ui";

export type ApiRichDoc = NonNullable<CollectionDetailDTO["description"]>;

/** Narrowly bridges `@momiji/core/richtext`'s readonly `RichDoc` to OpenAPI's mutable DTO shape. */
export function toApiRichDoc(doc: RichDoc | null): ApiRichDoc | null {
  return doc as ApiRichDoc | null;
}

export interface CollectionMetaFieldsProps {
  title: string;
  onTitleChange: (next: string) => void;
  description: RichDoc | null;
  onDescriptionChange: (next: RichDoc | null) => void;
  descriptionEditorVariant?: RichTextEditorVariant;
  error?: unknown;
  disabled?: boolean;
  requiredTitle?: boolean;
  titleLabel?: string;
  titlePlaceholder?: string;
  descriptionLabel?: string;
  descriptionPlaceholder?: string;
}

/** Shared Title and Description FormField inputs for collection creation, cloning, and settings forms. */
export function CollectionMetaFields({
  title,
  onTitleChange,
  description,
  onDescriptionChange,
  descriptionEditorVariant = "compact",
  error,
  disabled = false,
  requiredTitle = true,
  titleLabel,
  titlePlaceholder,
  descriptionLabel,
  descriptionPlaceholder,
}: CollectionMetaFieldsProps) {
  const { t } = useTranslation(["collections", "common"]);
  const fieldError = useApiFieldError("collections");

  const resolvedTitlePlaceholder =
    titlePlaceholder === undefined ? t("collections:form.title_placeholder") : titlePlaceholder;
  const resolvedDescPlaceholder =
    descriptionPlaceholder === undefined
      ? t("collections:form.description_placeholder")
      : descriptionPlaceholder;

  return (
    <>
      <FormField error={fieldError(error, "title")} disabled={disabled}>
        <FormField.Label>{titleLabel ?? t("collections:form.title_label")}</FormField.Label>
        <FormField.Input
          type="text"
          maxLength={COLLECTION_LIMITS.maxTitle}
          placeholder={resolvedTitlePlaceholder || undefined}
          required={requiredTitle}
          value={title}
          onChange={(event) => onTitleChange(event.target.value)}
          onClear={() => onTitleChange("")}
        />
        <FormField.Error />
      </FormField>

      <FormField error={fieldError(error, "description")} disabled={disabled}>
        <FormField.Label>
          {descriptionLabel ?? t("collections:form.description_label")}
        </FormField.Label>
        <RichTextEditor
          variant={descriptionEditorVariant}
          maxRunes={COLLECTION_LIMITS.maxDescription}
          placeholder={resolvedDescPlaceholder || undefined}
          clearLabel={t("common:richtext_editor.clear_content")}
          value={description}
          onChange={onDescriptionChange}
          onClear={() => onDescriptionChange(null)}
        />
        <FormField.Error />
      </FormField>
    </>
  );
}
