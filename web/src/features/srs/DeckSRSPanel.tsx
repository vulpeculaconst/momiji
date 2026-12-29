import "./srs.css";
import type { SRSDeckCoverageSummaryDTO, SRSEnrollmentDTO } from "@momiji/core/api";
import {
  useCreateSRSLessonSessionMutation,
  useUpsertSRSEnrollmentMutation,
} from "@momiji/react/srs";
import { useTranslation } from "react-i18next";
import { Link, useNavigate } from "react-router";
import { ApiErrorBanner, Button, Surface, useToast } from "../../ui";
import { CoverageBar } from "./CoverageBar";
import { DeckConfigurePopover } from "./DeckConfigurePopover";

export interface DeckSRSPanelProps {
  collectionId: string;
  rootCollectionId: string;
  collectionTitle: string;
  summary: SRSDeckCoverageSummaryDTO;
  enrollment?: SRSEnrollmentDTO;
}

/**
 * Deck-page SRS integration strip rendered below metadata inside `CollectionViewPage`:
 * shows `Enroll in SRS` for unenrolled decks, or due/new/learned stats + SVG `CoverageBar`
 * + `Review this deck`, `Learn this deck`, `Lesson picker`, and `Configure` when enrolled.
 */
export function DeckSRSPanel({
  collectionId,
  rootCollectionId,
  collectionTitle,
  summary,
  enrollment,
}: DeckSRSPanelProps) {
  const { t, i18n } = useTranslation("srs");
  const navigate = useNavigate();
  const toast = useToast();
  const upsertEnrollment = useUpsertSRSEnrollmentMutation();
  const createLessonMutation = useCreateSRSLessonSessionMutation();

  const numberFormatter = new Intl.NumberFormat(i18n.resolvedLanguage || "en");

  const knownCount = summary.knownEntries + summary.learnedEntries;
  const hasProgress =
    knownCount > 0 || summary.inProgressEntries > 0 || summary.suspendedEntries > 0;

  const handleEnroll = async () => {
    try {
      await upsertEnrollment.mutateAsync({
        collectionId: rootCollectionId,
        body: { status: "active" },
      });
      toast.show(t("deck.enrolled_toast", { title: collectionTitle }), "success");
    } catch {
      // Error surfaced inline via ApiErrorBanner
    }
  };

  const handleLearnDeck = async () => {
    if (summary.newFacets <= 0 || createLessonMutation.isPending) {
      return;
    }
    try {
      const created = await createLessonMutation.mutateAsync({ collectionId });
      void navigate(`/srs/lessons/${encodeURIComponent(created.id)}`);
    } catch {
      // Error surfaced inline via ApiErrorBanner
    }
  };

  if (!summary.enrolled) {
    return (
      <Surface
        as="section"
        variant="well"
        padding="md"
        radius="squircle-sm"
        className="srs-deck-panel"
        aria-label={t("home.title")}
      >
        <div className="srs-deck-unenrolled">
          <div className="srs-deck-unenrolled-cov">
            {hasProgress && (
              <>
                <CoverageBar
                  known={knownCount}
                  learning={summary.inProgressEntries}
                  newCount={summary.newEntries}
                  suspended={summary.suspendedEntries}
                  total={summary.totalEntries}
                />
                <span className="srs-deck-counts">
                  {t("home.coverage_counts", {
                    known: knownCount,
                    learning: summary.inProgressEntries,
                    new: summary.newEntries,
                  })}
                </span>
              </>
            )}
          </div>
          <Button
            variant="secondary"
            leadingIcon="plus"
            disabled={upsertEnrollment.isPending}
            aria-busy={upsertEnrollment.isPending || undefined}
            onClick={() => void handleEnroll()}
          >
            {t("deck.enroll")}
          </Button>
        </div>
        {upsertEnrollment.isError && (
          <ApiErrorBanner error={upsertEnrollment.error} namespace="srs" />
        )}
      </Surface>
    );
  }

  return (
    <Surface
      as="section"
      variant="well"
      padding="md"
      radius="squircle-sm"
      className="srs-deck-panel"
      aria-label={t("home.title")}
    >
      <div className="srs-deck-stat-row">
        <div className="srs-deck-stat">
          <span className="srs-deck-stat-num">
            {numberFormatter.format(summary.dueReviewFacets)}
          </span>
          <span className="srs-deck-stat-lbl">{t("deck.due_reviews")}</span>
        </div>
        <div className="srs-deck-stat">
          <span className="srs-deck-stat-num">{numberFormatter.format(summary.newFacets)}</span>
          <span className="srs-deck-stat-lbl">{t("deck.new_facets")}</span>
        </div>
        <div className="srs-deck-stat">
          <span className="srs-deck-stat-num">{numberFormatter.format(knownCount)}</span>
          <span className="srs-deck-stat-lbl">{t("deck.learned_known")}</span>
        </div>
        <div className="srs-deck-stat">
          <span className="srs-deck-stat-num">{numberFormatter.format(summary.totalEntries)}</span>
          <span className="srs-deck-stat-lbl">{t("deck.total_entries")}</span>
        </div>
      </div>

      <CoverageBar
        known={knownCount}
        learning={summary.inProgressEntries}
        newCount={summary.newEntries}
        suspended={summary.suspendedEntries}
        total={summary.totalEntries}
      />

      <div className="srs-deck-actions">
        {summary.dueReviewFacets > 0 ? (
          <Button
            as={Link}
            variant="primary"
            to={`/srs/reviews?collectionId=${encodeURIComponent(collectionId)}`}
          >
            {t("deck.review")}
          </Button>
        ) : (
          <Button variant="secondary" disabled>
            {t("deck.review")}
          </Button>
        )}

        <Button
          variant="secondary"
          disabled={summary.newFacets === 0 || createLessonMutation.isPending}
          aria-busy={createLessonMutation.isPending || undefined}
          onClick={() => void handleLearnDeck()}
        >
          {t("deck.learn")}
        </Button>

        <Button
          as={Link}
          variant="ghost"
          size="sm"
          to={`/srs/lessons/picker?collectionId=${encodeURIComponent(collectionId)}`}
        >
          {t("deck.lesson_picker")}
        </Button>

        {enrollment && (
          <DeckConfigurePopover
            enrollment={enrollment}
            uniqueActiveCardCount={summary.uniqueActiveCardCount}
          />
        )}
      </div>

      {createLessonMutation.isError && (
        <ApiErrorBanner error={createLessonMutation.error} namespace="srs" />
      )}
    </Surface>
  );
}
