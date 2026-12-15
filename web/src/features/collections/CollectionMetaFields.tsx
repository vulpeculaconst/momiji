import { COLLECTION_LIMITS } from "@momiji/core/collections";
import { useTranslation } from "react-i18next";
import { useApiFieldError } from "../../lib/ApiErrorBanner";
import { FormField } from "../../ui";

export interface CollectionMetaFieldsProps {
  title: string;
  onTitleChange: (next: string) => void;
  description: string;
  onDescriptionChange: (next: string) => void;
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
        <FormField.Textarea
          className="collection-textarea"
          maxLength={COLLECTION_LIMITS.maxDescription}
          placeholder={resolvedDescPlaceholder || undefined}
          value={description}
          onChange={(event) => onDescriptionChange(event.target.value)}
          onClear={() => onDescriptionChange("")}
        />
        <FormField.Error />
      </FormField>
    </>
  );
}
