import "./studyLaunch.css";
import type { StudySessionSummaryDTO } from "@momiji/core/api";
import { formatStudyProgress } from "@momiji/core/study";
import { useAbandonStudySessionMutation } from "@momiji/react/study";
import { useId } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { ApiErrorBanner, Button, Surface } from "../../ui";

export interface ActivePracticeSessionsBarProps {
  sessions: readonly StudySessionSummaryDTO[];
  /** Display each session's source deck title (e.g. on the Collections Hub). */
  showDeckTitle?: boolean;
  className?: string;
}

/**
 * Quiet tonal well listing active practice sessions with tabular progress,
 * a `Resume practice` link, and an inline `Discard` action.
 */
export function ActivePracticeSessionsBar({
  sessions,
  showDeckTitle = false,
  className,
}: ActivePracticeSessionsBarProps) {
  const { t } = useTranslation("study");
  const titleId = useId();
  const abandonMutation = useAbandonStudySessionMutation();

  if (sessions.length === 0) {
    return null;
  }

  const classes = ["study-active-bar", className].filter(Boolean).join(" ");

  return (
    <Surface
      as="section"
      variant="well"
      padding="md"
      radius="squircle-sm"
      className={classes}
      aria-labelledby={titleId}
    >
      <h2 id={titleId} className="study-active-bar-title">
        {t("study:launcher.resume_title")}
      </h2>

      {abandonMutation.isError && (
        <ApiErrorBanner error={abandonMutation.error} namespace="study" />
      )}

      <ul className="study-active-list">
        {sessions.map((session) => {
          const isDiscarding =
            abandonMutation.isPending && abandonMutation.variables === session.id;
          const progress = formatStudyProgress(session.progress);
          return (
            <li key={session.id} className="study-active-row">
              <div className="study-active-meta">
                {showDeckTitle && (
                  <span className="study-active-deck">{session.source.collectionTitle}</span>
                )}
                <span className="study-active-progress">
                  {t("study:launcher.resume_progress", { progress })}
                </span>
              </div>

              <div className="study-active-actions">
                <Button
                  as={Link}
                  variant="secondary"
                  trailingIcon="arrow-right"
                  to={`/study/${encodeURIComponent(session.id)}`}
                >
                  {t("study:actions.resume_practice")}
                </Button>
                <Button
                  variant="ghost"
                  disabled={abandonMutation.isPending}
                  aria-busy={isDiscarding || undefined}
                  onClick={() => abandonMutation.mutate(session.id)}
                >
                  {t("study:actions.discard_session")}
                </Button>
              </div>
            </li>
          );
        })}
      </ul>
    </Surface>
  );
}
