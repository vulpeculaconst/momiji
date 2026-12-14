import { ApiError } from "@momiji/core/api";
import { resolveApiErrorTranslation, resolveValidationIssueTranslation } from "@momiji/core/i18n";
import { useTranslation } from "react-i18next";
import { Icon } from "../../ui";

export type OverlayErrorNamespace = "overlays" | "collections";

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

  const lookup = resolveApiErrorTranslation(error, namespaces);
  const issues = error instanceof ApiError ? error.issues : [];
  const isValidation = error instanceof ApiError && error.code === "validation.failed";
  const highlightedSet = highlightedFields ? new Set(highlightedFields) : null;
  const visibleIssues =
    isValidation && highlightedSet
      ? issues.filter((issue) => !issue.field || !highlightedSet.has(issue.field))
      : issues;

  if (isValidation && issues.length > 0 && visibleIssues.length === 0) {
    return null;
  }

  const suppressHeadline = isValidation && issues.length > 0;

  return (
    <div className="overlay-alert-error" role="alert">
      <Icon name="alert" className="icon-sm" />
      <div className="overlay-alert-body">
        {!suppressHeadline && <p>{t(lookup.keys, lookup.params)}</p>}
        {suppressHeadline && visibleIssues.length === 1 && visibleIssues[0] ? (
          <p>
            {(() => {
              const issueLookup = resolveValidationIssueTranslation(visibleIssues[0], namespaces);
              return t(issueLookup.keys, issueLookup.params);
            })()}
          </p>
        ) : (
          visibleIssues.length > 0 && (
            <ul className="overlay-issue-list">
              {visibleIssues.map((issue) => {
                const issueLookup = resolveValidationIssueTranslation(issue, namespaces);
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
