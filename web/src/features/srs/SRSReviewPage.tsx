import "../study/study.css";
import "./srs.css";
import type { SRSReviewCardDTO, StudyCardOutcome, StudyModality } from "@momiji/core/api";
import { formatReadingDisplay } from "@momiji/core/lexicon";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import type { EntryInfoTabId } from "@momiji/core/srs";
import { isWritingEasyCapped, resolveReviewBackTab } from "@momiji/core/srs";
import type { StudyGradedResult } from "@momiji/core/study";
import {
  isSRSConflictError,
  useGradeSRSReviewCardMutation,
  usePatchSRSReviewUserOverlayMutation,
  useSRSReviewQueueQuery,
  useSRSSettingsQuery,
  useUpdateSRSSettingsMutation,
} from "@momiji/react/srs";
import { useStudyCardController } from "@momiji/react/study";
import { useWritingPreferences } from "@momiji/react/writing";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useSearchParams } from "react-router";
import { useDocumentTitle } from "../../lib/useDocumentTitle";
import { webWritingPrefsStorage } from "../../lib/writingPrefsStorage";
import {
  ApiErrorBanner,
  Button,
  Divider,
  EntityStamp,
  FallenLeavesIllustration,
  FormattedTime,
  Icon,
  Popover,
  useToast,
} from "../../ui";
import { StudyAnswerInput } from "../study/StudyAnswerInput";
import { StudyFuriganaText } from "../study/StudyFuriganaText";
import { StudyWritingCard } from "../study/StudyWritingCard";
import { EntryInfoTabs } from "./EntryInfoTabs";
import { getLessonSynonymCandidate } from "./lessonCardAdapter";
import { reviewCardToEntryInfo, reviewCardToStudyCard, type SRSRating } from "./reviewCardAdapter";
import { SRSReviewVerdictBar } from "./SRSReviewVerdictBar";

const EMPTY_ITEMS: SRSReviewCardDTO[] = [];
const MISTAKE_DELAY_MS = 1500;
const MISTAKE_DELAY_TICK_MS = 100;
const MAX_DURATION_MS = 86_400_000;
const EVAL_SETTINGS = {
  meaningStrictness: "any_one" as const,
  readingStrictness: "count_shown" as const,
  okuriganaMode: "guided" as const,
};

function isEditableElement(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) {
    return false;
  }
  const tag = target.tagName;
  return (
    tag === "INPUT" ||
    tag === "TEXTAREA" ||
    tag === "SELECT" ||
    target.isContentEditable ||
    Boolean(target.closest("[contenteditable='true'], [contenteditable='']"))
  );
}

function isInteractiveElement(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) {
    return false;
  }
  return Boolean(
    target.closest(
      "button, a, input, textarea, select, [role='button'], [role='radio'], [role='tab'], [role='menuitemradio']",
    ),
  );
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

function getPromptCue(card: SRSReviewCardDTO, t: (key: string) => string): string {
  switch (card.cardType) {
    case "radical_naming":
      return t("study:cards.radical_name_placeholder");
    case "kanji_meaning":
      return t("study:cards.meaning_placeholder");
    case "kanji_reading":
      return card.payload.readingType === "on"
        ? t("srs:intro.reading_on")
        : card.payload.readingType === "kun"
          ? t("srs:intro.reading_kun")
          : t("srs:intro.reading_nanori");
    case "kanji_writing":
      return t("study:cards.writing_cue");
    case "vocab_meaning":
      return t("study:cards.meaning_placeholder");
    case "vocab_reading":
      return t("srs:intro.tab_reading");
  }
}

function renderCapHero(card: SRSReviewCardDTO, revealed: boolean, t: (key: string) => string) {
  if (card.cardType === "kanji_writing" && !revealed) {
    return (
      <div className="study-write-flip-cue">
        <h1 className="study-write-cue-meaning">{card.payload.meanings.join(", ")}</h1>
        {card.payload.readings.length > 0 && (
          <ul className="study-write-readings" aria-label={t("study:cards.active_readings")}>
            {card.payload.readings.map((item, idx) => (
              <li
                key={`${item.readingType}-${item.reading}-${item.okurigana}-${String(idx)}`}
                className="study-write-reading-item"
              >
                <span className="study-write-reading-type">
                  {t(`study:cards.reading_type.${item.readingType}`)}
                </span>
                <span className="study-write-reading-text" lang="ja">
                  {formatReadingDisplay(item)}
                </span>
              </li>
            ))}
          </ul>
        )}
      </div>
    );
  }
  if (card.cardType === "vocab_meaning" || card.cardType === "vocab_reading") {
    return (
      <StudyFuriganaText
        segments={card.payload.furiganaSegments}
        displayForm={card.payload.displayForm}
        revealed={revealed}
      />
    );
  }
  if (card.cardType === "radical_naming" && !card.payload.character) {
    return (
      <span className="study-radical-mark-hero">
        <Icon name="entity-radical-mark" className="icon-md" />
        <span>{card.payload.slug}</span>
      </span>
    );
  }
  return (
    <span className="study-kanji-glyph" lang="ja">
      {card.payload.character}
    </span>
  );
}

/**
 * Distraction-free FSRS-6 Review Runner mounted at `/srs/reviews` outside `AppShell`:
 * Locked 3-zone stack (`Option A Cap → Flush Tonal Verdict Bar → Desk`) with split-commit
 * `Next card ↵` + `Tune ▾` popover, Mistake Delay, symmetric calm ghost escape hatches,
 * zero `<rt>` on unrevealed Flip Front, and shared `EntryInfoTabs`.
 */
export function SRSReviewPage() {
  const { t } = useTranslation(["srs", "study", "common"]);
  const toast = useToast();
  const [searchParams] = useSearchParams();
  const collectionId = searchParams.get("collectionId") || undefined;

  useDocumentTitle(t("srs:meta.review_title"));

  const queueParams = useMemo(
    () => ({ ...(collectionId ? { collectionId } : {}), limit: 50 }),
    [collectionId],
  );

  const queueQuery = useSRSReviewQueueQuery(queueParams);
  const settingsQuery = useSRSSettingsQuery();
  const updateSettingsMutation = useUpdateSRSSettingsMutation();
  const gradeMutation = useGradeSRSReviewCardMutation();
  const patchOverlayMutation = usePatchSRSReviewUserOverlayMutation(queueParams);

  const {
    preferences: writingPreferences,
    setSnapAcceptedStrokes,
    setHandedness,
    setFocusCanvas,
  } = useWritingPreferences({ storage: webWritingPrefsStorage });

  const [modality, setModality] = useState<StudyModality>("typed");
  const [reviewedCount, setReviewedCount] = useState(0);
  const [initialTotal, setInitialTotal] = useState<number | null>(null);
  const [stagedRating, setStagedRating] = useState<SRSRating | null>(null);
  const [writingMissCount, setWritingMissCount] = useState(0);
  const [writingAssisted, setWritingAssisted] = useState(false);
  const [delayRemainingMs, setDelayRemainingMs] = useState(0);
  const [tuneOpen, setTuneOpen] = useState(false);
  const [activeTabId, setActiveTabId] = useState<EntryInfoTabId>("meaning");
  const [reviewPracticeStrokes, setReviewPracticeStrokes] = useState(false);
  const [actionError, setActionError] = useState<unknown>(null);
  const [overlayError, setOverlayError] = useState<unknown>(null);

  const startedCardIdRef = useRef<string | null>(null);
  const delayTriggeredForRef = useRef<string | null>(null);
  const delayDeadlineRef = useRef<number>(0);
  const overlayInFlightRef = useRef(false);

  const items = queueQuery.data?.items ?? EMPTY_ITEMS;
  const activeCard = items[0] ?? null;
  const totalInQueue = queueQuery.data?.total ?? 0;

  useEffect(() => {
    if (queueQuery.data && initialTotal === null) {
      setInitialTotal(queueQuery.data.total);
    }
  }, [initialTotal, queueQuery.data]);

  const adaptedCard = useMemo(
    () => (activeCard ? reviewCardToStudyCard(activeCard) : null),
    [activeCard],
  );
  const entryInfo = useMemo(
    () => (activeCard ? reviewCardToEntryInfo(activeCard) : null),
    [activeCard],
  );

  const controller = useStudyCardController({
    card: adaptedCard,
    settings: EVAL_SETTINGS,
  });

  // Reset per-card local state cleanly whenever activeCard changes.
  useEffect(() => {
    const nextCardId = activeCard?.cardId ?? null;
    if (startedCardIdRef.current === nextCardId) {
      return;
    }
    startedCardIdRef.current = nextCardId;
    delayTriggeredForRef.current = null;
    setStagedRating(null);
    setWritingMissCount(0);
    setWritingAssisted(false);
    setDelayRemainingMs(0);
    setTuneOpen(false);
    setReviewPracticeStrokes(false);
    setActionError(null);
    setOverlayError(null);
    if (activeCard) {
      setActiveTabId(resolveReviewBackTab(activeCard.cardType, activeCard.facetKey));
    }
  }, [activeCard]);

  // Trigger 1.5s Mistake Delay on Typed/Writing initial incorrect or dont_know reveal (once per card).
  useEffect(() => {
    if (
      !activeCard ||
      modality === "flip" ||
      controller.phase !== "revealed" ||
      controller.overridden ||
      controller.settledOutcome === null ||
      controller.settledOutcome === "correct"
    ) {
      return;
    }
    if (delayTriggeredForRef.current === activeCard.cardId) {
      return;
    }
    delayTriggeredForRef.current = activeCard.cardId;
    delayDeadlineRef.current = Date.now() + MISTAKE_DELAY_MS;
    setDelayRemainingMs(MISTAKE_DELAY_MS);
  }, [activeCard, controller.overridden, controller.phase, controller.settledOutcome, modality]);

  // Single interval while Mistake Delay is active (computes from deadline to avoid drift).
  const isDelayActive = delayRemainingMs > 0;
  useEffect(() => {
    if (!isDelayActive) {
      return;
    }
    const timer = window.setInterval(() => {
      const remaining = Math.max(0, delayDeadlineRef.current - Date.now());
      setDelayRemainingMs(remaining);
      if (remaining === 0) {
        window.clearInterval(timer);
      }
    }, MISTAKE_DELAY_TICK_MS);
    return () => {
      window.clearInterval(timer);
    };
  }, [isDelayActive]);

  const showGradeTuning = settingsQuery.data?.showGradeTuning ?? false;
  const flipFourButtons = settingsQuery.data?.flipFourButtons ?? false;
  const burySiblings = settingsQuery.data?.burySiblings ?? false;

  const autoOutcome: "correct" | "incorrect" =
    controller.settledOutcome === "correct" ? "correct" : "incorrect";
  const autoRating: SRSRating = autoOutcome === "correct" ? "good" : "again";
  const easyCapped = activeCard
    ? isWritingEasyCapped(
        activeCard.cardType,
        writingMissCount,
        writingAssisted ||
          controller.settledOutcome === "dont_know" ||
          controller.settledOutcome === "incorrect",
      )
    : false;

  const effectiveRating: SRSRating =
    stagedRating && !(stagedRating === "easy" && easyCapped) ? stagedRating : autoRating;
  const effectiveOutcome: "correct" | "incorrect" =
    effectiveRating === "again" ? "incorrect" : "correct";

  const commitGrade = useCallback(
    async (rating: SRSRating, overridden: boolean) => {
      if (!activeCard || gradeMutation.isPending || overlayInFlightRef.current) {
        return;
      }
      const apiModality =
        modality === "flip"
          ? "flip"
          : activeCard.cardType === "kanji_writing"
            ? "writing"
            : "typed";
      const elapsed = Math.max(
        0,
        Math.min(MAX_DURATION_MS, Math.round(Date.now() - controller.startedAtMs)),
      );
      setActionError(null);
      try {
        await gradeMutation.mutateAsync({
          cardId: activeCard.cardId,
          body: {
            rating,
            modality: apiModality,
            overridden,
            durationMs: elapsed,
            attemptKey: controller.attemptKey || undefined,
            sourceCollectionId: collectionId,
            expectedVersion: activeCard.version,
          },
        });
        setReviewedCount((prev) => prev + 1);
      } catch (err) {
        if (!isSRSConflictError(err)) {
          setActionError(err);
        }
      }
    },
    [
      activeCard,
      collectionId,
      controller.attemptKey,
      controller.startedAtMs,
      gradeMutation,
      modality,
    ],
  );

  const handleCommitTyped = useCallback(() => {
    if (delayRemainingMs > 0) {
      return;
    }
    const isOverridden =
      controller.overridden || (stagedRating !== null && stagedRating !== autoRating);
    void commitGrade(effectiveRating, isOverridden);
  }, [
    autoRating,
    commitGrade,
    controller.overridden,
    delayRemainingMs,
    effectiveRating,
    stagedRating,
  ]);

  const handleCommitFlipRating = useCallback(
    (rating: SRSRating) => {
      void commitGrade(rating, false);
    },
    [commitGrade],
  );

  const handleMarkIncorrect = useCallback(() => {
    if (controller.settledOutcome === "correct" && !controller.overridden) {
      controller.toggleOverride();
    }
    setStagedRating("again");
  }, [controller]);

  const handleMarkCorrectUndo = useCallback(() => {
    setDelayRemainingMs(0);
    if (controller.settledOutcome !== "correct") {
      controller.toggleOverride();
    }
    setStagedRating("good");
  }, [controller]);

  const synonymCandidate = getLessonSynonymCandidate(
    adaptedCard,
    controller.singleValue,
    controller.evaluation,
  );

  const handleAddSynonym = useCallback(async () => {
    if (
      !adaptedCard ||
      !activeCard ||
      !synonymCandidate ||
      overlayInFlightRef.current ||
      patchOverlayMutation.isPending ||
      (adaptedCard.cardType !== "radical_naming" &&
        adaptedCard.cardType !== "kanji_meaning" &&
        adaptedCard.cardType !== "vocab_meaning")
    ) {
      return;
    }
    const originCardId = activeCard.cardId;
    overlayInFlightRef.current = true;
    setOverlayError(null);
    try {
      await patchOverlayMutation.mutateAsync({
        entryId: adaptedCard.entryId,
        patch: { synonyms: [...adaptedCard.payload.userSynonyms, synonymCandidate] },
      });
      if (startedCardIdRef.current !== originCardId) {
        return;
      }
      controller.markSynonymAdded(synonymCandidate);
      setDelayRemainingMs(0);
      if (controller.settledOutcome !== "correct" && !controller.overridden) {
        controller.toggleOverride();
      }
      setStagedRating("good");
      toast.show(t("srs:review.synonym_added_toast", { text: synonymCandidate }), "success");
    } catch (err) {
      if (startedCardIdRef.current === originCardId) {
        setOverlayError(err);
      }
    } finally {
      overlayInFlightRef.current = false;
    }
  }, [activeCard, adaptedCard, controller, patchOverlayMutation, synonymCandidate, t, toast]);

  const handleCompleteWriting = useCallback(
    (
      outcome: Exclude<StudyCardOutcome, "dont_know">,
      evaluation: StudyGradedResult,
      summary?: { totalStrokes: number; totalMisses: number; hintsUsed: number },
    ) => {
      if (summary) {
        setWritingMissCount(summary.totalMisses);
        setWritingAssisted(summary.hintsUsed > 0 || outcome !== "correct");
      } else {
        setWritingAssisted(outcome !== "correct");
      }
      controller.completeWriting(outcome, evaluation);
    },
    [controller],
  );

  const handleToggleSetting = (
    key: "showGradeTuning" | "flipFourButtons" | "burySiblings",
    checked: boolean,
  ) => {
    updateSettingsMutation.mutate({ [key]: checked });
  };

  // IME-safe keyboard shortcuts.
  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if (
        isImeComposingEvent(event) ||
        event.metaKey ||
        event.ctrlKey ||
        event.altKey ||
        isEditableElement(event.target) ||
        !activeCard
      ) {
        return;
      }

      if (controller.phase === "front" && modality === "flip") {
        if (
          !hasOpenOverlay() &&
          (event.key === " " || event.key === "Enter") &&
          !isInteractiveElement(event.target)
        ) {
          event.preventDefault();
          controller.revealFlip();
        }
        return;
      }

      if (controller.phase !== "revealed") {
        return;
      }

      if (modality !== "flip") {
        if (
          (event.key === "t" || event.key === "T") &&
          (tuneOpen || !hasOpenOverlay()) &&
          !isInteractiveElement(event.target)
        ) {
          event.preventDefault();
          setTuneOpen((prev) => !prev);
          return;
        }

        if (
          event.key === "Enter" &&
          !tuneOpen &&
          !hasOpenOverlay() &&
          delayRemainingMs <= 0 &&
          !isInteractiveElement(event.target)
        ) {
          event.preventDefault();
          handleCommitTyped();
          return;
        }
      }

      const digitsAllowed =
        tuneOpen ||
        (!hasOpenOverlay() &&
          ((modality !== "flip" && showGradeTuning) || (modality === "flip" && flipFourButtons)));

      if (digitsAllowed && ["1", "2", "3", "4"].includes(event.key)) {
        const ratingMap: Record<string, SRSRating> = {
          "1": "again",
          "2": "hard",
          "3": "good",
          "4": "easy",
        };
        const chosen = ratingMap[event.key];
        if (!chosen || (chosen === "easy" && easyCapped)) {
          return;
        }
        event.preventDefault();
        if (modality === "flip") {
          handleCommitFlipRating(chosen);
        } else {
          setStagedRating(chosen);
          if (tuneOpen) {
            setTuneOpen(false);
            window.requestAnimationFrame(() => {
              document.querySelector<HTMLButtonElement>(".srs-split-tune")?.focus();
            });
          }
        }
      }
    };

    window.addEventListener("keydown", onKeyDown);
    return () => {
      window.removeEventListener("keydown", onKeyDown);
    };
  }, [
    activeCard,
    controller,
    delayRemainingMs,
    easyCapped,
    flipFourButtons,
    handleCommitFlipRating,
    handleCommitTyped,
    modality,
    showGradeTuning,
    tuneOpen,
  ]);

  if (queueQuery.isPending) {
    return (
      <div className="study-shell">
        <header className="study-topbar">
          <div className="study-topbar-start">
            <Link to="/" className="study-icon-btn" aria-label={t("srs:intro.back_home")}>
              <Icon name="home" className="icon-sm" />
            </Link>
          </div>
          <div className="srs-topbar-center" />
          <div className="study-topbar-end" />
        </header>
        <main className="srs-intro-stage">
          <p className="loading-indicator" role="status">
            {t("srs:home.loading")}
          </p>
        </main>
      </div>
    );
  }

  if (queueQuery.isError) {
    return (
      <div className="study-shell">
        <header className="study-topbar">
          <div className="study-topbar-start">
            <Link to="/" className="study-icon-btn" aria-label={t("srs:intro.back_home")}>
              <Icon name="home" className="icon-sm" />
            </Link>
          </div>
          <div className="srs-topbar-center" />
          <div className="study-topbar-end" />
        </header>
        <main className="srs-intro-stage">
          <div className="srs-intro-wrap">
            <ApiErrorBanner error={queueQuery.error} namespace="srs" />
            <Button as={Link} variant="primary" to="/">
              {t("srs:review.back_to_study")}
            </Button>
          </div>
        </main>
      </div>
    );
  }

  const denominator = Math.max(initialTotal ?? totalInQueue, reviewedCount + items.length, 1);
  const progressPct = activeCard
    ? Math.min(100, Math.round((reviewedCount / denominator) * 100))
    : 100;
  const isFlip = modality === "flip";
  const isRevealed = controller.phase === "revealed";
  const showWrongUndo = isRevealed && !isFlip && effectiveOutcome === "incorrect";
  const showWrongRecovery =
    isRevealed &&
    !isFlip &&
    (effectiveOutcome === "incorrect" ||
      (autoOutcome === "incorrect" && Boolean(synonymCandidate)));
  const diffItems = controller.evaluation?.diff ?? [];
  const hasDiffMismatch = diffItems.some((d) => d.status === "wrong" || d.status === "missing");
  const showDiffChips =
    diffItems.length > 0 && (controller.settledOutcome === "dont_know" || hasDiffMismatch);

  return (
    <div className="study-shell">
      <header className="study-topbar">
        <div className="study-topbar-start">
          <Link to="/" className="study-icon-btn" aria-label={t("srs:intro.back_home")}>
            <Icon name="home" className="icon-sm" />
          </Link>
        </div>

        <div className="srs-topbar-center">
          <span className="study-progress-count">
            {activeCard
              ? `${reviewedCount} / ${denominator}`
              : `${reviewedCount} / ${reviewedCount}`}
          </span>
          <div className="srs-progress-track" aria-hidden="true">
            <svg
              className="srs-progress-svg"
              viewBox="0 0 100 2"
              preserveAspectRatio="none"
              aria-hidden="true"
              focusable="false"
            >
              <rect className="srs-progress-fill" x={0} y={0} width={progressPct} height={2} />
            </svg>
          </div>
        </div>

        <div className="study-topbar-end">
          {activeCard && (
            <button
              type="button"
              className="study-modality-btn"
              aria-pressed={isFlip}
              disabled={isRevealed || gradeMutation.isPending}
              aria-label={`${t("study:settings.modality_label")}: ${isFlip ? t("study:settings.modality.flip") : t("study:settings.modality.typed")}`}
              onClick={() => setModality((prev) => (prev === "flip" ? "typed" : "flip"))}
            >
              <Icon name={isFlip ? "flip-card" : "keyboard"} className="icon-sm" />
              <span className="study-modality-label">
                {isFlip ? t("study:settings.modality.flip") : t("study:settings.modality.typed")}
              </span>
            </button>
          )}

          <Popover align="end" placement="bottom">
            <Popover.Trigger className="study-icon-btn" aria-label={t("srs:intro.options_label")}>
              <Icon name="settings" className="icon-sm" />
            </Popover.Trigger>
            <Popover.Content
              role="dialog"
              size="wide"
              ariaLabel={t("srs:intro.options_label")}
              className="srs-config-popover"
            >
              {() => (
                <>
                  <div className="srs-pop-head">
                    <h2 className="srs-pop-title">{t("srs:intro.options_label")}</h2>
                    <Popover.Close
                      className="study-icon-btn"
                      aria-label={t("srs:intro.close_options")}
                    >
                      <Icon name="close" className="icon-sm" />
                    </Popover.Close>
                  </div>

                  <div className="srs-facet-list">
                    <label className="check-row">
                      <input
                        type="checkbox"
                        checked={showGradeTuning}
                        disabled={updateSettingsMutation.isPending}
                        onChange={(e) => handleToggleSetting("showGradeTuning", e.target.checked)}
                      />
                      <span>{t("srs:review.always_show_ratings")}</span>
                    </label>
                    <label className="check-row">
                      <input
                        type="checkbox"
                        checked={flipFourButtons}
                        disabled={updateSettingsMutation.isPending}
                        onChange={(e) => handleToggleSetting("flipFourButtons", e.target.checked)}
                      />
                      <span>{t("srs:review.flip_four_buttons")}</span>
                    </label>
                    <label className="check-row">
                      <input
                        type="checkbox"
                        checked={burySiblings}
                        disabled={updateSettingsMutation.isPending}
                        onChange={(e) => handleToggleSetting("burySiblings", e.target.checked)}
                      />
                      <span>{t("srs:review.bury_siblings")}</span>
                    </label>
                    <label className="check-row">
                      <input
                        type="checkbox"
                        checked={writingPreferences.snapAcceptedStrokes}
                        onChange={(e) => setSnapAcceptedStrokes(e.target.checked)}
                      />
                      <span>{t("study:writing.snap_strokes")}</span>
                    </label>
                  </div>

                  {updateSettingsMutation.isError && (
                    <ApiErrorBanner error={updateSettingsMutation.error} namespace="srs" />
                  )}
                </>
              )}
            </Popover.Content>
          </Popover>
        </div>
      </header>

      <main className="srs-intro-stage">
        {actionError !== null && (
          <div className="srs-intro-wrap">
            <ApiErrorBanner error={actionError} namespace="srs" />
          </div>
        )}
        {overlayError !== null && (
          <div className="srs-intro-wrap">
            <ApiErrorBanner error={overlayError} namespace="overlays" />
          </div>
        )}

        {!activeCard || !adaptedCard || !entryInfo ? (
          <section className="srs-grad-card">
            <FallenLeavesIllustration className="srs-fallen-leaves" />
            <h1>
              {reviewedCount > 0 ? t("srs:review.complete_title") : t("srs:review.empty_title")}
            </h1>
            <p className="srs-muted">
              {reviewedCount > 0 ? t("srs:review.complete_body") : t("srs:review.empty_body")}
            </p>
            {queueQuery.data?.nextDueAt && (
              <p className="srs-muted">
                {t("srs:home.next_review")}:{" "}
                <FormattedTime value={queueQuery.data.nextDueAt} mode="auto" />
              </p>
            )}
            <Button as={Link} variant="primary" to="/">
              {t("srs:review.back_to_study")}
            </Button>
          </section>
        ) : !isRevealed && adaptedCard.cardType === "kanji_writing" && modality === "typed" ? (
          <StudyWritingCard
            card={adaptedCard}
            phase="front"
            modality="typed"
            sourceCollectionId={collectionId}
            retryMissed={false}
            submitting={gradeMutation.isPending}
            evaluation={null}
            settledOutcome={null}
            overridden={false}
            savingUserOverlay={patchOverlayMutation.isPending}
            snapAcceptedStrokes={writingPreferences.snapAcceptedStrokes}
            handedness={writingPreferences.handedness}
            focusCanvas={writingPreferences.focusCanvas}
            onHandednessChange={setHandedness}
            onFocusCanvasChange={setFocusCanvas}
            onSnapAcceptedStrokesChange={setSnapAcceptedStrokes}
            onCompleteWriting={handleCompleteWriting}
            onDontKnow={controller.submitDontKnow}
            onRevealFlip={controller.revealFlip}
            onGradeFlip={controller.gradeFlip}
            onToggleOverride={controller.toggleOverride}
            onNextCard={handleCommitTyped}
            onSaveUserMnemonic={async () => {}}
          />
        ) : (
          <div className="srs-intro-wrap">
            <article className="srs-review-card" data-entity={activeCard.entryKind}>
              <header className="study-cap">
                <EntityStamp
                  kind={activeCard.entryKind}
                  size="hero"
                  decorative
                  className="study-cap-hanko"
                />
                <span className="study-cap-cue">{getPromptCue(activeCard, t)}</span>
                <div className="study-cap-hero">{renderCapHero(activeCard, isRevealed, t)}</div>
                <div className="study-cap-meta" />
              </header>

              {!isRevealed ? (
                isFlip ? (
                  <div className="srs-flip-front-bar">
                    {activeCard.cardType === "kanji_writing" && (
                      <p className="study-write-flip-hint">{t("study:writing.flip_cue_hint")}</p>
                    )}
                    <Button variant="primary" onClick={controller.revealFlip}>
                      {t("srs:review.reveal_answer")}
                    </Button>
                  </div>
                ) : (
                  <div className="srs-desk">
                    <StudyAnswerInput
                      card={adaptedCard}
                      modality="typed"
                      settings={EVAL_SETTINGS}
                      singleValue={controller.singleValue}
                      slotValues={controller.slotValues}
                      chipEntries={controller.chipEntries}
                      chipDraft={controller.chipDraft}
                      guard={controller.guard}
                      onSingleValueChange={controller.setSingleValue}
                      onSlotValueChange={controller.setSlotValue}
                      onChipDraftChange={controller.setChipDraft}
                      onAddChipEntry={controller.addChipEntry}
                      onRemoveChipEntry={controller.removeChipEntry}
                      onSubmitTyped={controller.submitTyped}
                      onDontKnow={controller.submitDontKnow}
                      onRevealFlip={controller.revealFlip}
                    />
                  </div>
                )
              ) : (
                <>
                  <SRSReviewVerdictBar
                    modality={modality}
                    cardType={activeCard.cardType}
                    intervalPreviews={activeCard.intervalPreviews}
                    effectiveOutcome={effectiveOutcome}
                    autoRating={autoRating}
                    effectiveRating={effectiveRating}
                    easyCapped={easyCapped}
                    writingMissCount={writingMissCount}
                    delayRemainingMs={delayRemainingMs}
                    showGradeTuning={showGradeTuning}
                    flipFourButtons={flipFourButtons}
                    tuneOpen={tuneOpen}
                    submitting={gradeMutation.isPending || patchOverlayMutation.isPending}
                    onTuneOpenChange={setTuneOpen}
                    onStageRating={setStagedRating}
                    onMarkIncorrect={handleMarkIncorrect}
                    onCommit={handleCommitTyped}
                    onCommitFlipRating={handleCommitFlipRating}
                  />

                  <div className="srs-desk">
                    {showWrongRecovery && (
                      <>
                        <div className="srs-recovery-block">
                          {showDiffChips && (
                            <ul className="study-diff-list">
                              {diffItems.map((item, idx) => (
                                <li
                                  key={`${item.status}-${item.text}-${String(idx)}`}
                                  className="study-diff-chip"
                                  data-diff={item.status}
                                >
                                  <Icon
                                    name={
                                      item.status === "hit"
                                        ? "check"
                                        : item.status === "wrong"
                                          ? "close"
                                          : "minus"
                                    }
                                    className="icon-sm"
                                  />
                                  <span>{item.text}</span>
                                </li>
                              ))}
                            </ul>
                          )}

                          <div className="srs-recovery-row">
                            {showWrongUndo && (
                              <Button
                                variant="ghost"
                                size="sm"
                                leadingIcon="undo"
                                disabled={gradeMutation.isPending}
                                onClick={handleMarkCorrectUndo}
                              >
                                {t("srs:review.mark_correct_undo")}
                              </Button>
                            )}

                            {synonymCandidate && (
                              <button
                                type="button"
                                className="token-suggest-btn"
                                disabled={controller.synonymAdded || patchOverlayMutation.isPending}
                                onClick={() => void handleAddSynonym()}
                              >
                                <Icon
                                  name={controller.synonymAdded ? "check" : "plus"}
                                  className="icon-sm"
                                />
                                <span>
                                  {controller.synonymAdded
                                    ? t("srs:review.added_personal_synonym")
                                    : t("srs:review.add_personal_synonym")}
                                </span>
                              </button>
                            )}
                          </div>
                        </div>
                        <Divider variant="inset" spacing="none" />
                      </>
                    )}

                    <EntryInfoTabs
                      entry={entryInfo}
                      mode="review"
                      activeTabId={activeTabId}
                      onTabChange={setActiveTabId}
                      hideRubyLead={
                        activeCard.cardType === "vocab_meaning" ||
                        activeCard.cardType === "vocab_reading"
                      }
                      snapAcceptedStrokes={writingPreferences.snapAcceptedStrokes}
                      reviewPracticeStrokes={reviewPracticeStrokes}
                      onToggleReviewPracticeStrokes={setReviewPracticeStrokes}
                    />
                  </div>
                </>
              )}
            </article>
          </div>
        )}
      </main>
    </div>
  );
}
