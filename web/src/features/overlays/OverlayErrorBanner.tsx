import { resolveApiErrorTranslation, resolveValidationIssueTranslation } from "@momiji/core/i18n";
import { useTranslation } from "react-i18next";
import { AlertBanner, resolveFieldErrors } from "../../ui";

export type OverlayErrorNamespace = "overlays" | "collections";

/* TODO(slice-8): remove OverlayErrorBanner once lexicon/ (Slice 7) and collections/ (Slice 8) migrate directly to <AlertBanner>. */
export function OverlayErrorBanner({
  error,
  namespace = "overlays",
  highlightedFields,
}: {
  error?: unknown;
  namespace?: OverlayErrorNamespace | readonly OverlayErrorNamespace[];
  highlightedFields?: readonly string[];
}) {
  const namespaces = Array.isArray(namespace) ? namespace : [namespace];
  const { t } = useTranslation([...namespaces, "common"]);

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
  const lookup = resolveApiErrorTranslation(error, namespaces);
  const translatedIssues = unhighlightedIssues.map((issue) => {
    const issueLookup = resolveValidationIssueTranslation(issue, namespaces);
    return t(issueLookup.keys, issueLookup.params);
  });

  return (
    <AlertBanner tone="error" issues={translatedIssues}>
      {!suppressHeadline ? t(lookup.keys, lookup.params) : undefined}
    </AlertBanner>
  );
}
