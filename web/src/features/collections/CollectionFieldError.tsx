import { ApiError } from "@momiji/core/api";
import { resolveValidationIssueTranslation } from "@momiji/core/i18n";
import type { TFunction } from "i18next";
import { useTranslation } from "react-i18next";
import { Icon } from "../../ui";

export function hasCollectionFieldError(error: unknown, field: string): boolean {
  return error instanceof ApiError && Boolean(error.issueFor(field));
}

export function getCollectionFieldErrorText(
  error: unknown,
  field: string,
  t: TFunction<["collections", "common"]>,
): string | undefined {
  if (!(error instanceof ApiError)) {
    return undefined;
  }
  const issue = error.issueFor(field);
  if (!issue) {
    return undefined;
  }
  const lookup = resolveValidationIssueTranslation(issue, "collections");
  return t(lookup.keys, lookup.params);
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
