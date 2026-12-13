import { ApiError } from "@momiji/core/api";
import { resolveValidationIssueTranslation } from "@momiji/core/i18n";
import { useTranslation } from "react-i18next";
import { Icon } from "../../ui";

export function hasCollectionFieldError(error: unknown, field: string): boolean {
  return error instanceof ApiError && Boolean(error.issueFor(field));
}

export function CollectionFieldError({
  error,
  field,
  id,
}: {
  error?: unknown;
  field: string;
  id?: string;
}) {
  const { t } = useTranslation(["collections", "common"]);
  if (!(error instanceof ApiError)) {
    return null;
  }
  const issue = error.issueFor(field);
  if (!issue) {
    return null;
  }
  const lookup = resolveValidationIssueTranslation(issue, "collections");
  return (
    <p id={id} className="field-error" role="alert">
      <Icon name="alert" className="icon-sm" />
      <span>{t(lookup.keys, lookup.params)}</span>
    </p>
  );
}
