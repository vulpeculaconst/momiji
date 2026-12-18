import { ApiError } from "@momiji/core/api";
import { resolveApiErrorTranslation, resolveValidationIssueTranslation } from "@momiji/core/i18n";
import { useTranslation } from "react-i18next";

/** Resolves a localized error string for lexicon queries and validation failures. */
export function useLexiconErrorMessage(error: unknown): string {
  const { t } = useTranslation(["lexicon", "common"]);
  if (
    error instanceof ApiError &&
    error.code === "validation.failed" &&
    error.issues &&
    error.issues.length > 0
  ) {
    const issue = error.issues[0];
    if (issue) {
      const issueLookup = resolveValidationIssueTranslation(issue, "lexicon");
      return t(issueLookup.keys, issueLookup.params);
    }
  }
  const lookup = resolveApiErrorTranslation(error, "lexicon");
  return t(lookup.keys, lookup.params);
}
