import type { StudySessionDetailDTO } from "@momiji/core/api";
import { formatAccuracyPercent } from "@momiji/core/study";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { Button, Icon } from "../../ui";

export interface StudySummaryCardProps {
  session: StudySessionDetailDTO;
  restarting?: boolean;
  onPracticeAgain: () => void;
}

/**
 * Neutral Washi/Sumi summary card displayed on completed or abandoned practice sessions.
 * Deliberately untinted because practice sessions mix Kanji and Vocabulary items.
 */
export function StudySummaryCard({
  session,
  restarting = false,
  onPracticeAgain,
}: StudySummaryCardProps) {
  const { t } = useTranslation(["study", "common"]);
  const isCompleted = session.status === "completed";
  const deckTitle = session.source.collectionTitle;
  const accuracy = formatAccuracyPercent(session.progress.accuracy);

  return (
    <section className="study-summary-card" aria-labelledby="study-summary-heading">
      <header className="study-summary-cap">
        <Icon name="momiji-mark" className="study-summary-mark" />
        <div className="study-summary-heading">
          <h1 id="study-summary-heading" className="study-summary-title">
            {isCompleted
              ? t("summary.completed_title", { ns: "study" })
              : t("summary.abandoned_title", { ns: "study" })}
          </h1>
          <p className="study-summary-subtitle">
            {isCompleted
              ? t("summary.completed_subtitle", { ns: "study", deck: deckTitle })
              : t("summary.abandoned_subtitle", { ns: "study", deck: deckTitle })}
          </p>
        </div>
      </header>

      <div className="study-summary-body">
        <dl className="study-summary-stats">
          <div className="study-stat-item">
            <dt>{t("summary.accuracy", { ns: "study" })}</dt>
            <dd>{accuracy}</dd>
          </div>
          <div className="study-stat-item">
            <dt>{t("summary.cleared", { ns: "study" })}</dt>
            <dd>{session.progress.clearedCards}</dd>
          </div>
          <div className="study-stat-item">
            <dt>{t("summary.failed", { ns: "study" })}</dt>
            <dd>{session.progress.failedCards}</dd>
          </div>
          <div className="study-stat-item">
            <dt>{t("summary.total_attempts", { ns: "study" })}</dt>
            <dd>{session.progress.totalAttempts}</dd>
          </div>
        </dl>

        <div className="study-summary-actions">
          <Button
            variant="primary"
            disabled={restarting}
            aria-busy={restarting || undefined}
            onClick={onPracticeAgain}
          >
            {t("actions.practice_again", { ns: "study" })}
          </Button>

          {session.source.kind === "collection" && (
            <Button
              as={Link}
              variant="secondary"
              to={`/decks/${encodeURIComponent(session.source.collectionId)}`}
            >
              {t("actions.back_to_deck", { ns: "study" })}
            </Button>
          )}

          <Button as={Link} variant="ghost" to="/">
            {t("nav.home", { ns: "common" })}
          </Button>
        </div>
      </div>
    </section>
  );
}
