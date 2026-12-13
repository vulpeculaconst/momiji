import { ApiError } from "@momiji/core/api";
import { resolveApiErrorTranslation, resolveValidationIssueTranslation } from "@momiji/core/i18n";
import { useTranslation } from "react-i18next";
import { Icon } from "../../ui";

export function OverlayErrorBanner({
  error,
  namespace = "overlays",
  highlightedFields,
}: {
  error?: unknown;
  namespace?: "overlays" | "collections";
  highlightedFields?: readonly string[];
}) {
  const { t } = useTranslation([namespace, "common"]);

  if (!error) {
    return null;
  }

  const lookup = resolveApiErrorTranslation(error, namespace);
  const issues = error instanceof ApiError ? error.issues : [];
  const isValidation = error instanceof ApiError && error.code === "validation.failed";
  const highlightedSet = highlightedFields ? new Set(highlightedFields) : null;
  const hasHighlightedMatch =
    Boolean(highlightedSet) &&
    issues.some((issue) => Boolean(issue.field && highlightedSet?.has(issue.field)));
  const suppressHeadline = isValidation && issues.length > 0 && !hasHighlightedMatch;
  const visibleIssues =
    isValidation && hasHighlightedMatch && highlightedSet
      ? issues.filter((issue) => !issue.field || !highlightedSet.has(issue.field))
      : issues;

  return (
    <div className="overlay-alert-error" role="alert">
      <Icon name="alert" className="icon-sm" />
      <div className="overlay-alert-body">
        {!suppressHeadline && <p>{t(lookup.keys, lookup.params)}</p>}
        {suppressHeadline && visibleIssues.length === 1 && visibleIssues[0] ? (
          <p>
            {(() => {
              const issueLookup = resolveValidationIssueTranslation(visibleIssues[0], namespace);
              return t(issueLookup.keys, issueLookup.params);
            })()}
          </p>
        ) : (
          visibleIssues.length > 0 && (
            <ul className="overlay-issue-list">
              {visibleIssues.map((issue) => {
                const issueLookup = resolveValidationIssueTranslation(issue, namespace);
                return (
                  <li
                    key={`${issue.field ?? "field"}-${issue.code}-${JSON.stringify(issue.params ?? {})}`}
                  >
                    {t(issueLookup.keys, issueLookup.params)}
                  </li>
                );
              })}
            </ul>
          )
        )}
      </div>
    </div>
  );
}
