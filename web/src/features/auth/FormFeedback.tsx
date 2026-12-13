import { ApiError } from "@momiji/core/api";
import { resolveApiErrorTranslation, resolveValidationIssueTranslation } from "@momiji/core/i18n";
import { useTranslation } from "react-i18next";
import { Icon } from "../../ui";

export function FormErrorBanner({
  error,
  inlineMessage,
}: {
  error?: unknown;
  inlineMessage?: string | null;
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

  return (
    <div className="auth-alert auth-alert-error" role="alert">
      <Icon name="alert" className="icon-sm" />
      <div className="auth-alert-body">
        <p>{t(lookup.keys, lookup.params)}</p>
        {issues.length > 0 && (
          <ul className="auth-issue-list">
            {issues.map((issue) => {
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
      {t(lookup.keys, lookup.params)}
    </p>
  );
}
