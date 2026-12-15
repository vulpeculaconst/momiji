import { resolveApiErrorTranslation, resolveValidationIssueTranslation } from "@momiji/core/i18n";
import { useCallback } from "react";
import { useTranslation } from "react-i18next";
import { AlertBanner, extractFieldError, resolveFieldErrors } from "../../ui";

/**
 * Translates an API `ValidationIssue` for `field` in the `"auth"` i18n namespace,
 * returning `undefined` when no validation issue exists for that field.
 */
export function useAuthFieldError() {
  const { t } = useTranslation(["auth", "common"]);
  return useCallback(
    (error: unknown, field: string): string | undefined => {
      const issue = extractFieldError(error, field);
      if (!issue) {
        return undefined;
      }
      const lookup = resolveValidationIssueTranslation(issue, "auth");
      return t(lookup.keys, lookup.params);
    },
    [t],
  );
}

/**
 * Auth-scoped error banner backed by shared `<AlertBanner tone="error">`,
 * partitioning 422 validation issues already highlighted inline.
 */
export function AuthErrorBanner({
  error,
  inlineMessage,
  highlightedFields,
  className,
}: {
  error?: unknown;
  inlineMessage?: string | null;
  highlightedFields?: readonly string[];
  className?: string;
}) {
  const { t } = useTranslation(["auth", "common"]);

  if (inlineMessage) {
    return (
      <AlertBanner tone="error" className={className}>
        {inlineMessage}
      </AlertBanner>
    );
  }

  if (!error) {
    return null;
  }

  const { isValidation, issues, unhighlightedIssues, bannerSuppressed } = resolveFieldErrors(
    error,
    highlightedFields,
  );
  if (bannerSuppressed) {
    return null;
  }

  const suppressHeadline = isValidation && issues.length > 0;
  const lookup = resolveApiErrorTranslation(error, "auth");
  const translatedIssues = unhighlightedIssues.map((issue) => {
    const issueLookup = resolveValidationIssueTranslation(issue, "auth");
    return t(issueLookup.keys, issueLookup.params);
  });

  return (
    <AlertBanner tone="error" className={className} issues={translatedIssues}>
      {!suppressHeadline ? t(lookup.keys, lookup.params) : undefined}
    </AlertBanner>
  );
}
