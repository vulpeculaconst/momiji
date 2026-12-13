import { ApiError } from "@momiji/core/api";
import { resolveApiErrorTranslation, resolveValidationIssueTranslation } from "@momiji/core/i18n";
import { useTranslation } from "react-i18next";
import { Icon } from "../../ui";

export function FormErrorBanner({
  error,
  inlineMessage,
  highlightedFields,
}: {
  error?: unknown;
  inlineMessage?: string | null;
  highlightedFields?: readonly string[];
}) {
  const { t } = useTranslation(["auth", "common"]);

  if (inlineMessage) {
    return (
      <div className="auth-alert auth-alert-error" role="alert">
        <Icon name="alert" className="icon-sm" />
        <span>{inlineMessage}</span>
      </div>
    );
  }

  if (!error) {
    return null;
  }

  const lookup = resolveApiErrorTranslation(error, "auth");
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
    <div className="auth-alert auth-alert-error" role="alert">
      <Icon name="alert" className="icon-sm" />
      <div className="auth-alert-body">
        {!suppressHeadline && <p>{t(lookup.keys, lookup.params)}</p>}
        {suppressHeadline && visibleIssues.length === 1 && visibleIssues[0] ? (
          <p>
            {(() => {
              const issueLookup = resolveValidationIssueTranslation(visibleIssues[0], "auth");
              return t(issueLookup.keys, issueLookup.params);
            })()}
          </p>
        ) : (
          visibleIssues.length > 0 && (
            <ul className="auth-issue-list">
              {visibleIssues.map((issue) => {
                const issueLookup = resolveValidationIssueTranslation(issue, "auth");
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

export function hasFieldError(error: unknown, field: string): boolean {
  return error instanceof ApiError && Boolean(error.issueFor(field));
}

export function FieldErrorText({
  error,
  field,
  id,
}: {
  error?: unknown;
  field: string;
  id?: string;
}) {
  const { t } = useTranslation(["auth", "common"]);
  if (!(error instanceof ApiError)) {
    return null;
  }
  const issue = error.issueFor(field);
  if (!issue) {
    return null;
  }
  const lookup = resolveValidationIssueTranslation(issue, "auth");
  return (
    <p id={id} className="field-error">
      <Icon name="alert" className="icon-sm" />
      <span>{t(lookup.keys, lookup.params)}</span>
    </p>
  );
}
