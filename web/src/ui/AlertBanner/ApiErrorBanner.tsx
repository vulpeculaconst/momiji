import {
  resolveApiErrorTranslation,
  resolveFieldErrors,
  resolveValidationIssueTranslation,
} from "@momiji/core/i18n";
import { type ReactNode, useMemo } from "react";
import { useTranslation } from "react-i18next";
import { AlertBanner, type AlertBannerSurface } from "./AlertBanner";

function buildNamespaceKey(namespace: string | readonly string[]): string {
  const list = typeof namespace === "string" ? [namespace] : [...namespace];
  const deduped: string[] = [];
  for (const item of list) {
    if (item && !deduped.includes(item)) {
      deduped.push(item);
    }
  }
  if (!deduped.includes("common")) {
    deduped.push("common");
  }
  return deduped.join("|");
}

export interface ApiErrorBannerProps {
  error?: unknown;
  namespace?: string | readonly string[];
  inlineMessage?: string | null;
  highlightedFields?: readonly string[];
  action?: ReactNode;
  surface?: AlertBannerSurface;
  className?: string;
}

/**
 * Translates an API or validation error into `<AlertBanner tone="error">`, suppressing
 * redundant 422 headlines/issues when all validation issues are rendered inline.
 */
export function ApiErrorBanner({
  error,
  namespace = "common",
  inlineMessage,
  highlightedFields,
  action,
  surface,
  className,
}: ApiErrorBannerProps) {
  const namespaceKey = buildNamespaceKey(namespace);
  const namespaces = useMemo(() => namespaceKey.split("|"), [namespaceKey]);
  const { t } = useTranslation(namespaces);

  if (inlineMessage) {
    return (
      <AlertBanner tone="error" surface={surface} action={action} className={className}>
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
  const lookup = resolveApiErrorTranslation(error, namespace);
  const translatedIssues = unhighlightedIssues.map((issue) => {
    const issueLookup = resolveValidationIssueTranslation(issue, namespace);
    return t(issueLookup.keys, issueLookup.params);
  });

  return (
    <AlertBanner
      tone="error"
      surface={surface}
      action={action}
      className={className}
      issues={translatedIssues}
    >
      {!suppressHeadline ? t(lookup.keys, lookup.params) : undefined}
    </AlertBanner>
  );
}
