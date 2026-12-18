import { extractFieldError, resolveValidationIssueTranslation } from "@momiji/core/i18n";
import { useCallback, useMemo } from "react";
import { useTranslation } from "react-i18next";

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

/**
 * Translates an API `ValidationIssue` for `field` in the given i18next namespace(s),
 * returning `undefined` when no validation issue exists for that field.
 */
export function useApiFieldError(namespace: string | readonly string[] = "common") {
  const namespaceKey = buildNamespaceKey(namespace);
  const namespaces = useMemo(() => namespaceKey.split("|"), [namespaceKey]);
  const { t } = useTranslation(namespaces);

  return useCallback(
    (error: unknown, field: string): string | undefined => {
      const issue = extractFieldError(error, field);
      if (!issue) {
        return undefined;
      }
      const lookup = resolveValidationIssueTranslation(issue, namespaces);
      return t(lookup.keys, lookup.params);
    },
    [t, namespaces],
  );
}
