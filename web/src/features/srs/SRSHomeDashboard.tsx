import "./srs.css";
import type {
  SRSDeckCoverageSummaryDTO,
  SRSEnrollmentDTO,
  SRSLessonSessionSummaryDTO,
} from "@momiji/core/api";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import {
  useActiveSRSLessonSessionsQuery,
  useCreateSRSLessonSessionMutation,
  useSRSEnrollmentsQuery,
  useSRSSummaryQuery,
} from "@momiji/react/srs";
import { useCallback, useEffect, useId, useMemo } from "react";
import { useTranslation } from "react-i18next";
import { Link, useNavigate } from "react-router";
import { useDocumentTitle } from "../../lib/useDocumentTitle";
import {
  ApiErrorBanner,
  Button,
  Divider,
  FallenLeavesIllustration,
  FormattedTime,
  Surface,
} from "../../ui";
import tatsutagawaFrontispiece from "./assets/tatsutagawa-frontispiece.png";
import { CoverageBar } from "./CoverageBar";
import { DeckConfigurePopover } from "./DeckConfigurePopover";

const EMPTY_ENROLLMENTS: SRSEnrollmentDTO[] = [];
const EMPTY_COVERAGES: SRSDeckCoverageSummaryDTO[] = [];
const EMPTY_SESSIONS: SRSLessonSessionSummaryDTO[] = [];

function isEditableTarget(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) {
    return false;
  }
  const tag = target.tagName;
  return tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT" || target.isContentEditable;
}

function hasOpenOverlay(): boolean {
  if (document.querySelector("dialog[open]")) {
    return true;
  }
  try {
    return Boolean(document.querySelector("[popover]:popover-open"));
  } catch {
    return false;
  }
}

/**
 * Authenticated Study Home folio (Variant A 1.55fr / 0.9fr spine):
 * primary `Review N due` (R), secondary `Learn M ready` (L — direct auto-batch),
 * quiet `Lesson picker` link, active lesson `Resume` strip, enrolled deck list
 * with SVG `CoverageBar` + `DeckConfigurePopover`, and `Today’s Ledger` aside.
 */
export function SRSHomeDashboard() {
  const { t, i18n } = useTranslation("srs");
  const navigate = useNavigate();
  const headingId = useId();
  const decksHeadingId = useId();
  const ledgerHeadingId = useId();

  useDocumentTitle(t("meta.title"));

  const summaryQuery = useSRSSummaryQuery();
  const enrollmentsQuery = useSRSEnrollmentsQuery();
  const activeSessionsQuery = useActiveSRSLessonSessionsQuery();
  const createLessonMutation = useCreateSRSLessonSessionMutation();

  const summary = summaryQuery.data;
  const enrollments = enrollmentsQuery.data?.items ?? EMPTY_ENROLLMENTS;
  const coverages = summary?.enrolledDecks ?? EMPTY_COVERAGES;
  const activeSessions = activeSessionsQuery.data?.items ?? EMPTY_SESSIONS;

  const dueReviewsCount = summary?.dueReviewsCount ?? 0;
  const availableLessonsCount = summary?.availableLessonsCount ?? 0;
  const reviewsTodayCount = summary?.reviewsTodayCount ?? 0;
  const lessonsTodayCount = summary?.lessonsTodayCount ?? 0;
  const totalLearnedCards = summary?.totalLearnedCards ?? 0;
  const nextReviewDueAt = summary?.nextReviewDueAt ?? null;

  const numberFormatter = useMemo(
    () => new Intl.NumberFormat(i18n.resolvedLanguage || "en"),
    [i18n.resolvedLanguage],
  );

  const coverageById = useMemo(() => {
    const map = new Map<string, SRSDeckCoverageSummaryDTO>();
    for (const cov of coverages) {
      map.set(cov.collectionId, cov);
    }
    return map;
  }, [coverages]);

  const enrollmentById = useMemo(() => {
    const map = new Map<string, SRSEnrollmentDTO>();
    for (const enr of enrollments) {
      map.set(enr.rootCollectionId, enr);
    }
    return map;
  }, [enrollments]);

  const handleStartAutoLesson = useCallback(async () => {
    if (availableLessonsCount <= 0 || createLessonMutation.isPending) {
      return;
    }
    try {
      const created = await createLessonMutation.mutateAsync({});
      void navigate(`/srs/lessons/${encodeURIComponent(created.id)}`);
    } catch {
      // Error surfaced inline via ApiErrorBanner
    }
  }, [availableLessonsCount, createLessonMutation, navigate]);

  const hasEnrolledDecks = enrollments.length > 0;

  useEffect(() => {
    if (!hasEnrolledDecks) {
      return;
    }
    const handleKeyDown = (event: KeyboardEvent) => {
      if (
        isImeComposingEvent(event) ||
        event.metaKey ||
        event.ctrlKey ||
        event.altKey ||
        isEditableTarget(event.target) ||
        hasOpenOverlay()
      ) {
        return;
      }
      const key = event.key.toLowerCase();
      if (key === "r" && dueReviewsCount > 0) {
        event.preventDefault();
        void navigate("/srs/reviews");
      } else if (key === "l" && availableLessonsCount > 0 && !createLessonMutation.isPending) {
        event.preventDefault();
        void handleStartAutoLesson();
      }
    };
    window.addEventListener("keydown", handleKeyDown);
    return () => {
      window.removeEventListener("keydown", handleKeyDown);
    };
  }, [
    availableLessonsCount,
    createLessonMutation.isPending,
    dueReviewsCount,
    handleStartAutoLesson,
    hasEnrolledDecks,
    navigate,
  ]);

  if (summaryQuery.isPending || enrollmentsQuery.isPending) {
    return (
      <section className="srs-home-page" aria-labelledby={headingId}>
        <h1 id={headingId} className="visually-hidden">
          {t("home.title")}
        </h1>
        <p className="loading-indicator" role="status">
          {t("home.loading")}
        </p>
      </section>
    );
  }

  if (summaryQuery.isError || enrollmentsQuery.isError) {
    const error = summaryQuery.error ?? enrollmentsQuery.error;
    return (
      <section className="srs-home-page" aria-labelledby={headingId}>
        <h1 id={headingId}>{t("home.title")}</h1>
        <ApiErrorBanner error={error} namespace="srs" />
      </section>
    );
  }

  if (!hasEnrolledDecks) {
    return (
      <section className="srs-empty-grid" aria-labelledby={headingId}>
        <div className="srs-empty-copy">
          <h1 id={headingId}>{t("home.empty_title")}</h1>
          <p className="srs-muted">{t("home.empty_body")}</p>
          <div className="srs-hero-actions">
            <Button as={Link} variant="primary" to="/decks">
              {t("home.browse_decks")}
            </Button>
            <Button
              as={Link}
              variant="ghost"
              size="sm"
              leadingIcon="book-open"
              to="/guides/srs-and-scheduling"
            >
              {t("home.srs_guide")}
            </Button>
          </div>
        </div>
        <div className="srs-empty-art" aria-hidden="true">
          <img src={tatsutagawaFrontispiece} alt="" decoding="async" />
        </div>
      </section>
    );
  }

  const resumeSession = activeSessions[0] ?? null;
  const resumeEnrollment = resumeSession?.sourceCollectionId
    ? enrollmentById.get(resumeSession.sourceCollectionId)
    : undefined;
  const resumeDeckTitle =
    resumeEnrollment?.accessible && resumeEnrollment.title
      ? resumeEnrollment.title
      : t("home.title");
  const isAllCaughtUp = dueReviewsCount === 0 && availableLessonsCount === 0;

  return (
    <section className="srs-folio-grid" aria-labelledby={headingId}>
      <div className="srs-folio-main">
        <div className="srs-hero-block">
          <h1 id={headingId}>{t("home.title")}</h1>

          {isAllCaughtUp ? (
            <div className="srs-calm-state">
              <FallenLeavesIllustration className="srs-fallen-leaves" />
              <div>
                <p className="srs-resume-title">{t("home.caught_up_title")}</p>
                {nextReviewDueAt && (
                  <p className="srs-muted">
                    {t("home.caught_up_next", {
                      time: new Intl.DateTimeFormat(i18n.resolvedLanguage || "en", {
                        timeStyle: "short",
                      }).format(new Date(nextReviewDueAt)),
                    })}
                  </p>
                )}
              </div>
              <Button as={Link} variant="ghost" size="sm" to="/srs/lessons/picker">
                {t("home.lesson_picker")}
              </Button>
            </div>
          ) : (
            <div className="srs-hero-actions">
              {dueReviewsCount > 0 ? (
                <Button as={Link} variant="primary" to="/srs/reviews">
                  <span>{t("home.review_due", { count: dueReviewsCount })}</span>
                  <kbd className="srs-kbd-desktop">R</kbd>
                </Button>
              ) : (
                <Button variant="primary" disabled>
                  {t("home.review_due", { count: 0 })}
                </Button>
              )}

              <Button
                variant="secondary"
                disabled={availableLessonsCount === 0 || createLessonMutation.isPending}
                aria-busy={createLessonMutation.isPending || undefined}
                onClick={() => void handleStartAutoLesson()}
              >
                <span>{t("home.learn_ready", { count: availableLessonsCount })}</span>
                <kbd className="srs-kbd-desktop">L</kbd>
              </Button>

              <Button as={Link} variant="ghost" size="sm" to="/srs/lessons/picker">
                {t("home.lesson_picker")}
              </Button>
            </div>
          )}

          {createLessonMutation.isError && (
            <ApiErrorBanner error={createLessonMutation.error} namespace="srs" />
          )}
        </div>

        {resumeSession && (
          <Surface
            as="section"
            variant="well"
            padding="md"
            radius="squircle-sm"
            className="srs-resume-strip"
            aria-label={t("home.resume_title")}
          >
            <div className="srs-resume-copy">
              <p className="srs-resume-title">{t("home.resume_title")}</p>
              <p className="srs-resume-meta">
                {t("home.resume_meta", {
                  title: resumeDeckTitle,
                  count: resumeSession.entryCount,
                })}
              </p>
            </div>
            <Button
              as={Link}
              variant="secondary"
              size="sm"
              trailingIcon="arrow-right"
              to={`/srs/lessons/${encodeURIComponent(resumeSession.id)}`}
            >
              {t("home.resume_action")}
            </Button>
          </Surface>
        )}

        <section className="srs-deck-section" aria-labelledby={decksHeadingId}>
          <Divider variant="section" spacing="none" />
          <h2 id={decksHeadingId}>{t("home.enrolled_decks")}</h2>

          <ul className="srs-deck-list">
            {enrollments.map((enrollment) => {
              const coverage = coverageById.get(enrollment.rootCollectionId);
              const knownCount = coverage ? coverage.knownEntries + coverage.learnedEntries : 0;
              const learningCount = coverage?.inProgressEntries ?? 0;
              const newCount = coverage?.newEntries ?? 0;
              const suspendedCount = coverage?.suspendedEntries ?? 0;
              const uniqueActiveCardCount = coverage?.uniqueActiveCardCount ?? 0;
              const dueCount = coverage?.dueReviewFacets ?? 0;

              return (
                <li key={enrollment.rootCollectionId} className="srs-deck-row">
                  <div className="srs-deck-row-top">
                    <div className="srs-deck-title-wrap">
                      {enrollment.accessible ? (
                        <Link
                          className="srs-deck-title"
                          to={`/decks/${encodeURIComponent(enrollment.rootCollectionId)}`}
                        >
                          {enrollment.title}
                        </Link>
                      ) : (
                        <span className="srs-deck-title srs-deck-title-revoked">
                          {t("home.revoked_deck")}
                        </span>
                      )}
                      {enrollment.status === "paused" && (
                        <span className="badge">{t("home.paused")}</span>
                      )}
                    </div>
                    <DeckConfigurePopover
                      enrollment={enrollment}
                      uniqueActiveCardCount={uniqueActiveCardCount}
                    />
                  </div>

                  {enrollment.accessible && coverage && (
                    <>
                      <CoverageBar
                        known={knownCount}
                        learning={learningCount}
                        newCount={newCount}
                        suspended={suspendedCount}
                        total={coverage.totalEntries}
                      />
                      <div className="srs-deck-meta-row">
                        <span className="srs-deck-counts">
                          {t("home.coverage_counts", {
                            known: knownCount,
                            learning: learningCount,
                            new: newCount,
                          })}
                        </span>
                        {dueCount > 0 && (
                          <span className="srs-deck-due">
                            {t("home.due_count", { count: dueCount })}
                          </span>
                        )}
                      </div>
                    </>
                  )}
                </li>
              );
            })}
          </ul>
        </section>
      </div>

      <aside className="srs-ledger-aside" aria-labelledby={ledgerHeadingId}>
        <Divider variant="section" spacing="none" />
        <h2 id={ledgerHeadingId}>{t("home.ledger_title")}</h2>
        <dl className="srs-ledger-dl">
          <div className="srs-ledger-item">
            <dt>{t("home.reviewed_today")}</dt>
            <dd>{numberFormatter.format(reviewsTodayCount)}</dd>
          </div>
          <div className="srs-ledger-item">
            <dt>{t("home.learned_today")}</dt>
            <dd>{numberFormatter.format(lessonsTodayCount)}</dd>
          </div>
          <div className="srs-ledger-item">
            <dt>{t("home.total_learned")}</dt>
            <dd>{numberFormatter.format(totalLearnedCards)}</dd>
          </div>
          <div className="srs-ledger-item">
            <dt>{t("home.next_review")}</dt>
            <dd>
              {nextReviewDueAt ? (
                <FormattedTime value={nextReviewDueAt} mode="auto" />
              ) : (
                t("home.next_review_none")
              )}
            </dd>
          </div>
        </dl>
      </aside>
    </section>
  );
}
