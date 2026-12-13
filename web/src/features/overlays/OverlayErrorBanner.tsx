import { ApiError } from "@momiji/core/api";
import { resolveApiErrorTranslation, resolveValidationIssueTranslation } from "@momiji/core/i18n";
import { useTranslation } from "react-i18next";
import { Icon } from "../../ui";

export function OverlayErrorBanner({
  error,
  namespace = "overlays",
}: {
  error?: unknown;
  namespace?: "overlays" | "collections";
}) {
  const { t } = useTranslation([namespace, "common"]);

  if (!error) {
    return null;
  }

  const lookup = resolveApiErrorTranslation(error, namespace);
  const issues = error instanceof ApiError ? error.issues : [];

  return (
    <div className="overlay-alert-error" role="alert">
      <Icon name="alert" className="icon-sm" />
      <div className="overlay-alert-body">
        <p>{t(lookup.keys, lookup.params)}</p>
        {issues.length > 0 && (
          <ul className="overlay-issue-list">
            {issues.map((issue) => {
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
        )}
      </div>
    </div>
  );
}
