import "../study/study.css";
import "./srs.css";
import {
  ApiError,
  type PatchSRSLessonSettingsDTO,
  type SRSLessonEntryIntroDTO,
  type StudyMeaningStrictness,
  type StudyModality,
  type StudyOkuriganaMode,
  type StudyReadingStrictness,
} from "@momiji/core/api";
import { toApiRichDoc } from "@momiji/core/overlays";
import { isEmptyRichDoc, type RichDoc } from "@momiji/core/richtext";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import {
  type EntryInfoTabId,
  getIntroTabs,
  getTargetTabIds,
  resolveInitialIntroTab,
} from "@momiji/core/srs";
import {
  isSRSConflictError,
  useAbandonSRSLessonSessionMutation,
  usePatchSRSLessonUserOverlayMutation,
  useRecordSRSLessonCardResultMutation,
  useSRSLessonSessionQuery,
  useStartSRSLessonQuizMutation,
  useUpdateSRSLessonSessionMutation,
} from "@momiji/react/srs";
import { useStudyCardController } from "@momiji/react/study";
import { useWritingPreferences } from "@momiji/react/writing";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useParams } from "react-router";
import { useDocumentTitle } from "../../lib/useDocumentTitle";
import { webWritingPrefsStorage } from "../../lib/writingPrefsStorage";
import {
  ApiErrorBanner,
  Button,
  ConfirmDialog,
  Divider,
  EmptyState,
  EntityStamp,
  FallenLeavesIllustration,
  FormattedTime,
  Icon,
  Popover,
  SegmentedControl,
  useToast,
} from "../../ui";
import { StudyKanjiCard } from "../study/StudyKanjiCardBack";
import { StudyRadicalCard } from "../study/StudyRadicalCard";
import { StudyVocabCard } from "../study/StudyVocabCard";
import { StudyWritingCard } from "../study/StudyWritingCard";
import { EntryInfoTabs } from "./EntryInfoTabs";
import { getLessonSynonymCandidate, lessonCardToStudyCard } from "./lessonCardAdapter";

const EMPTY_INTRO_ENTRIES: SRSLessonEntryIntroDTO[] = [];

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
      "button, a, input, textarea, select, [role='button'], [role='radio'], [role='tab']",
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

function getIntroHero(entry: SRSLessonEntryIntroDTO): string {
  return entry.payload.entryKind === "vocab" ? entry.payload.displayForm : entry.payload.character;
}

function renderIntroHeroContent(entry: SRSLessonEntryIntroDTO) {
  if (entry.payload.entryKind === "radical" && !entry.payload.character) {
    return (
      <span className="study-radical-mark-hero">
        <Icon name="entity-radical-mark" className="icon-md" />
        <span>{entry.payload.slug}</span>
      </span>
    );
  }
  return (
    <span
      className={entry.entryKind === "vocab" ? "study-vocab-headword" : "study-kanji-glyph"}
      lang="ja"
    >
      {getIntroHero(entry)}
    </span>
  );
}

/**
 * Distraction-free SRS Lesson Runner mounted at `/srs/lessons/:sessionId` outside `AppShell`:
 * - Phase 1 (`intro`): `44rem` folio, facet-aware `EntryInfoTabs`, zero queue rail,
 *   omits disabled `← Back` on step 1, skips optional `Vocab` in `Next`, launches quiz
 *   directly via `Start quiz →` with zero interstitial screen.
 * - Phase 2 (`quiz`): interleaved Learn-Check reusing existing study cards & controller.
 * - Phase 3 (`completed`): calm Graduation summary with `FallenLeavesIllustration`.
 */
export function SRSLessonSessionPage() {
  const { sessionId } = useParams<{ sessionId: string }>();
  const toast = useToast();
  const { t } = useTranslation(["srs", "study", "common"]);

  useDocumentTitle(t("srs:meta.intro_title"));

  const sessionQuery = useSRSLessonSessionQuery(sessionId);
  const session = sessionQuery.data;
  const introEntries = session?.introEntries ?? EMPTY_INTRO_ENTRIES;

  const updateSessionMutation = useUpdateSRSLessonSessionMutation(sessionId ?? "");
  const startQuizMutation = useStartSRSLessonQuizMutation(sessionId ?? "");
  const recordResultMutation = useRecordSRSLessonCardResultMutation(sessionId ?? "");
  const abandonMutation = useAbandonSRSLessonSessionMutation();
  const patchUserOverlayMutation = usePatchSRSLessonUserOverlayMutation(sessionId ?? "");

  const {
    preferences: writingPreferences,
    setSnapAcceptedStrokes,
    setHandedness,
    setFocusCanvas,
  } = useWritingPreferences({ storage: webWritingPrefsStorage });

  const [introIndex, setIntroIndex] = useState(0);
  const [activeTabId, setActiveTabId] = useState<EntryInfoTabId>("meaning");
  const [confirmEndOpen, setConfirmEndOpen] = useState(false);
  const [actionError, setActionError] = useState<unknown>(null);
  const [overlayError, setOverlayError] = useState<unknown>(null);

  const initializedSessionIdRef = useRef<string | null>(null);
  const activeCardIdRef = useRef<string | null>(null);
  const overlayInFlightRef = useRef(false);

  // Initialize intro index & tab once when session loads (or switches).
  useEffect(() => {
    if (!session || introEntries.length === 0) {
      return;
    }
    if (initializedSessionIdRef.current === session.id) {
      return;
    }
    initializedSessionIdRef.current = session.id;
    const clamped = Math.min(Math.max(0, session.introIndex), introEntries.length - 1);
    setIntroIndex(clamped);
    const entry = introEntries[clamped];
    if (entry) {
      setActiveTabId(resolveInitialIntroTab(entry));
    }
  }, [introEntries, session]);

  const settings = session?.settings ?? {
    modality: "typed" as const,
    meaningStrictness: "any_one" as const,
    readingStrictness: "count_shown" as const,
    okuriganaMode: "guided" as const,
  };

  const adaptedCard = useMemo(
    () => (session?.currentCard ? lessonCardToStudyCard(session.currentCard) : null),
    [session?.currentCard],
  );
  activeCardIdRef.current = adaptedCard?.id ?? null;

  const controller = useStudyCardController({
    card: adaptedCard,
    settings,
  });

  const currentIntroEntry = introEntries[introIndex] ?? introEntries[0] ?? null;
  const introTabs = useMemo(
    () => (currentIntroEntry ? getIntroTabs(currentIntroEntry) : []),
    [currentIntroEntry],
  );
  const requiredIntroTabs = useMemo(() => introTabs.filter((tab) => !tab.optional), [introTabs]);
  const targetTabIds = useMemo(
    () =>
      currentIntroEntry
        ? getTargetTabIds(currentIntroEntry.targetFacets)
        : new Set<EntryInfoTabId>(),
    [currentIntroEntry],
  );
  const newTabIds = useMemo(() => {
    if (targetTabIds.size === 0 || targetTabIds.size >= requiredIntroTabs.length) {
      return new Set<EntryInfoTabId>();
    }
    return targetTabIds;
  }, [requiredIntroTabs.length, targetTabIds]);

  const stepList = requiredIntroTabs.length > 0 ? requiredIntroTabs : introTabs;
  const currentReqIdx = stepList.findIndex((tab) => tab.id === activeTabId);
  const isOptionalActive = currentReqIdx === -1;
  const isFirstStep =
    introIndex === 0 &&
    (currentReqIdx <= 0 || (isOptionalActive && introTabs[0]?.id === activeTabId));
  const isLastTabOfEntry = isOptionalActive || currentReqIdx >= stepList.length - 1;
  const isLastStep = introIndex >= introEntries.length - 1 && isLastTabOfEntry;

  const handleUpdateSettings = useCallback(
    (patch: PatchSRSLessonSettingsDTO) => {
      if (!sessionId) {
        return;
      }
      setActionError(null);
      updateSessionMutation.mutate(
        { settings: patch },
        {
          onError: (err) => setActionError(err),
        },
      );
    },
    [sessionId, updateSessionMutation],
  );

  const handleIntroBack = useCallback(() => {
    if (isFirstStep) {
      return;
    }
    if (isOptionalActive) {
      const lastReq = stepList[stepList.length - 1];
      if (lastReq) {
        setActiveTabId(lastReq.id);
      }
      return;
    }
    if (currentReqIdx > 0) {
      const prevTab = stepList[currentReqIdx - 1];
      if (prevTab) {
        setActiveTabId(prevTab.id);
      }
      return;
    }
    if (introIndex > 0) {
      const nextIdx = introIndex - 1;
      const prevEntry = introEntries[nextIdx];
      setIntroIndex(nextIdx);
      if (prevEntry) {
        const prevTabs = getIntroTabs(prevEntry);
        const prevReq = prevTabs.filter((tab) => !tab.optional);
        const last = (prevReq.length > 0 ? prevReq : prevTabs)[
          (prevReq.length > 0 ? prevReq : prevTabs).length - 1
        ];
        setActiveTabId(last?.id ?? "meaning");
      }
      updateSessionMutation.mutate({ introIndex: nextIdx });
    }
  }, [
    currentReqIdx,
    introEntries,
    introIndex,
    isFirstStep,
    isOptionalActive,
    stepList,
    updateSessionMutation,
  ]);

  const handleIntroForward = useCallback(async () => {
    if (!session) {
      return;
    }
    if (!isLastTabOfEntry && currentReqIdx >= 0 && currentReqIdx < stepList.length - 1) {
      const nextTab = stepList[currentReqIdx + 1];
      if (nextTab) {
        setActiveTabId(nextTab.id);
      }
      return;
    }
    if (introIndex < introEntries.length - 1) {
      const nextIdx = introIndex + 1;
      const nextEntry = introEntries[nextIdx];
      setIntroIndex(nextIdx);
      if (nextEntry) {
        setActiveTabId(resolveInitialIntroTab(nextEntry));
      }
      updateSessionMutation.mutate({ introIndex: nextIdx });
      return;
    }
    setActionError(null);
    try {
      await startQuizMutation.mutateAsync();
    } catch (err) {
      if (!isSRSConflictError(err)) {
        setActionError(err);
      }
    }
  }, [
    currentReqIdx,
    introEntries,
    introIndex,
    isLastTabOfEntry,
    session,
    startQuizMutation,
    stepList,
    updateSessionMutation,
  ]);

  const handleNextCard = useCallback(async () => {
    if (!adaptedCard || recordResultMutation.isPending || overlayInFlightRef.current) {
      return;
    }
    const input = controller.buildCommitInput();
    if (!input) {
      return;
    }
    setActionError(null);
    setOverlayError(null);
    try {
      await recordResultMutation.mutateAsync({
        cardId: adaptedCard.id,
        body: input,
      });
    } catch (err) {
      if (!isSRSConflictError(err)) {
        setActionError(err);
      }
    }
  }, [adaptedCard, controller, recordResultMutation]);

  const synonymCandidate = getLessonSynonymCandidate(
    adaptedCard,
    controller.singleValue,
    controller.evaluation,
  );

  const handleAddSynonym = useCallback(async () => {
    if (
      !adaptedCard ||
      !synonymCandidate ||
      overlayInFlightRef.current ||
      patchUserOverlayMutation.isPending ||
      (adaptedCard.cardType !== "radical_naming" &&
        adaptedCard.cardType !== "kanji_meaning" &&
        adaptedCard.cardType !== "vocab_meaning")
    ) {
      return;
    }
    const originCardId = adaptedCard.id;
    overlayInFlightRef.current = true;
    setOverlayError(null);
    try {
      await patchUserOverlayMutation.mutateAsync({
        entryId: adaptedCard.entryId,
        patch: { synonyms: [...adaptedCard.payload.userSynonyms, synonymCandidate] },
      });
      if (activeCardIdRef.current !== originCardId) {
        return;
      }
      controller.markSynonymAdded(synonymCandidate);
      if (controller.settledOutcome !== "correct" && !controller.overridden) {
        controller.toggleOverride();
      }
      toast.show(t("study:actions.synonym_added", { synonym: synonymCandidate }), "success");
    } catch (err) {
      if (activeCardIdRef.current === originCardId) {
        setOverlayError(err);
      }
    } finally {
      overlayInFlightRef.current = false;
    }
  }, [adaptedCard, controller, patchUserOverlayMutation, synonymCandidate, t, toast]);

  const handleAddUserSynonym = useCallback(
    async (synonym: string) => {
      if (
        !adaptedCard ||
        overlayInFlightRef.current ||
        (adaptedCard.cardType !== "radical_naming" &&
          adaptedCard.cardType !== "kanji_meaning" &&
          adaptedCard.cardType !== "vocab_meaning")
      ) {
        return;
      }
      const originCardId = adaptedCard.id;
      overlayInFlightRef.current = true;
      setOverlayError(null);
      try {
        await patchUserOverlayMutation.mutateAsync({
          entryId: adaptedCard.entryId,
          patch: { synonyms: [...adaptedCard.payload.userSynonyms, synonym] },
        });
        if (activeCardIdRef.current === originCardId) {
          toast.show(t("study:actions.synonym_added", { synonym }), "success");
        }
      } finally {
        overlayInFlightRef.current = false;
      }
    },
    [adaptedCard, patchUserOverlayMutation, t, toast],
  );

  const handleRemoveUserSynonym = useCallback(
    async (_synonym: string, index: number) => {
      if (
        !adaptedCard ||
        overlayInFlightRef.current ||
        (adaptedCard.cardType !== "radical_naming" &&
          adaptedCard.cardType !== "kanji_meaning" &&
          adaptedCard.cardType !== "vocab_meaning")
      ) {
        return;
      }
      const nextSynonyms = adaptedCard.payload.userSynonyms.filter((_, idx) => idx !== index);
      overlayInFlightRef.current = true;
      setOverlayError(null);
      try {
        await patchUserOverlayMutation.mutateAsync({
          entryId: adaptedCard.entryId,
          patch: { synonyms: nextSynonyms },
        });
      } finally {
        overlayInFlightRef.current = false;
      }
    },
    [adaptedCard, patchUserOverlayMutation],
  );

  const handleSaveUserMnemonic = useCallback(
    async (nextValue: RichDoc | null) => {
      if (!adaptedCard || overlayInFlightRef.current) {
        return;
      }
      const normalized = nextValue && !isEmptyRichDoc(nextValue) ? toApiRichDoc(nextValue) : null;
      const patch =
        adaptedCard.cardType === "kanji_reading" || adaptedCard.cardType === "vocab_reading"
          ? { readingMnemonic: normalized }
          : { meaningMnemonic: normalized };
      overlayInFlightRef.current = true;
      setOverlayError(null);
      try {
        await patchUserOverlayMutation.mutateAsync({
          entryId: adaptedCard.entryId,
          patch,
        });
      } finally {
        overlayInFlightRef.current = false;
      }
    },
    [adaptedCard, patchUserOverlayMutation],
  );

  const handleConfirmEnd = useCallback(async () => {
    if (!session || abandonMutation.isPending) {
      return;
    }
    setActionError(null);
    try {
      await abandonMutation.mutateAsync(session.id);
      setConfirmEndOpen(false);
    } catch (err) {
      setActionError(err);
    }
  }, [abandonMutation, session]);

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if (
        isImeComposingEvent(event) ||
        event.metaKey ||
        event.ctrlKey ||
        event.altKey ||
        confirmEndOpen ||
        hasOpenOverlay() ||
        isEditableElement(event.target)
      ) {
        return;
      }
      if (session?.status !== "active") {
        return;
      }

      if (session.phase === "intro") {
        if (isInteractiveElement(event.target) || event.target instanceof SVGElement) {
          return;
        }
        if (event.key === "ArrowRight") {
          event.preventDefault();
          void handleIntroForward();
        } else if (event.key === "ArrowLeft" && !isFirstStep) {
          event.preventDefault();
          handleIntroBack();
        }
        return;
      }

      if (session.phase === "quiz" && adaptedCard) {
        if (controller.phase === "front" && settings.modality === "flip") {
          if ((event.key === " " || event.key === "Enter") && !isInteractiveElement(event.target)) {
            event.preventDefault();
            controller.revealFlip();
          }
          return;
        }
        if (controller.phase === "revealed") {
          const canAdvance = controller.settledOutcome !== null;
          const isAdvanceKey =
            event.key === "Enter" ||
            (adaptedCard.cardType === "kanji_writing" && event.key === "ArrowRight");
          if (canAdvance && isAdvanceKey && !isInteractiveElement(event.target)) {
            event.preventDefault();
            void handleNextCard();
          }
        }
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => {
      window.removeEventListener("keydown", onKeyDown);
    };
  }, [
    adaptedCard,
    confirmEndOpen,
    controller,
    handleIntroBack,
    handleIntroForward,
    handleNextCard,
    isFirstStep,
    session,
    settings.modality,
  ]);

  const entryMetaById = useMemo(() => {
    const map = new Map<
      string,
      { display: string; entryKind: SRSLessonEntryIntroDTO["entryKind"] }
    >();
    for (const entry of introEntries) {
      map.set(entry.entryId, { display: getIntroHero(entry), entryKind: entry.entryKind });
    }
    return map;
  }, [introEntries]);

  if (sessionQuery.isPending) {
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

  if (sessionQuery.isError || !session) {
    const isNotFound = sessionQuery.error instanceof ApiError && sessionQuery.error.status === 404;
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
          {isNotFound ? (
            <EmptyState
              title={t("srs:intro.empty_title")}
              description={t("srs:intro.empty_body")}
              action={
                <Button as={Link} variant="primary" to="/">
                  {t("srs:intro.back_to_study")}
                </Button>
              }
            />
          ) : (
            <div className="srs-intro-wrap">
              <ApiErrorBanner error={sessionQuery.error} namespace="srs" />
              <Button as={Link} variant="primary" to="/">
                {t("srs:intro.back_to_study")}
              </Button>
            </div>
          )}
        </main>
      </div>
    );
  }

  const isCompleted = session.status === "completed" || Boolean(session.graduation);
  const isAbandoned = session.status === "abandoned";
  const isIntro =
    session.status === "active" && session.phase === "intro" && Boolean(currentIntroEntry);

  const progressLabel = isCompleted
    ? t("srs:intro.graduated_title")
    : isIntro
      ? `${introIndex + 1} / ${introEntries.length}`
      : `${session.progress.clearedCards} / ${session.progress.totalCards}`;

  const progressPct = isCompleted
    ? 100
    : isIntro
      ? introEntries.length > 0
        ? Math.round(((introIndex + 1) / introEntries.length) * 100)
        : 0
      : session.progress.totalCards > 0
        ? Math.round((session.progress.clearedCards / session.progress.totalCards) * 100)
        : 0;

  const pickerHref = session.sourceCollectionId
    ? `/srs/lessons/picker?collectionId=${encodeURIComponent(session.sourceCollectionId)}`
    : "/srs/lessons/picker";

  const hasWritingCards =
    introEntries.some((entry) =>
      entry.targetFacets.some((facet) => facet.cardType === "kanji_writing"),
    ) || adaptedCard?.cardType === "kanji_writing";

  return (
    <div className="study-shell">
      <header className="study-topbar">
        <div className="study-topbar-start">
          <Link to="/" className="study-icon-btn" aria-label={t("srs:intro.back_home")}>
            <Icon name="home" className="icon-sm" />
          </Link>
        </div>

        <div className="srs-topbar-center">
          <span className="study-progress-count">{progressLabel}</span>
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
          {!isCompleted && !isAbandoned && (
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
                {({ close }) => (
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

                    {isIntro && (
                      <>
                        <Link className="srs-pop-link" to={pickerHref} onClick={close}>
                          <Icon name="layers" className="icon-sm" />
                          <span>{t("srs:home.lesson_picker")}</span>
                        </Link>
                        <Popover.Divider />
                      </>
                    )}

                    <div className="srs-pop-section">
                      <span className="srs-pop-label">{t("study:settings.modality_label")}</span>
                      <SegmentedControl
                        size="sm"
                        ariaLabel={t("study:settings.modality_label")}
                        value={settings.modality}
                        disabled={updateSessionMutation.isPending}
                        options={[
                          {
                            value: "typed" as StudyModality,
                            label: t("study:settings.modality.typed"),
                          },
                          {
                            value: "flip" as StudyModality,
                            label: t("study:settings.modality.flip"),
                          },
                        ]}
                        onChange={(modality) => handleUpdateSettings({ modality })}
                      />
                    </div>

                    <div className="srs-pop-section">
                      <span className="srs-pop-label">
                        {t("study:settings.meaning_strictness_label")}
                      </span>
                      <SegmentedControl
                        size="sm"
                        ariaLabel={t("study:settings.meaning_strictness_label")}
                        value={settings.meaningStrictness}
                        disabled={updateSessionMutation.isPending}
                        options={[
                          {
                            value: "any_one" as StudyMeaningStrictness,
                            label: t("study:settings.meaning_strictness.any"),
                          },
                          {
                            value: "all_shown" as StudyMeaningStrictness,
                            label: t("study:settings.meaning_strictness.all_shown"),
                          },
                          {
                            value: "all_hidden" as StudyMeaningStrictness,
                            label: t("study:settings.meaning_strictness.all_hidden"),
                          },
                        ]}
                        onChange={(meaningStrictness) =>
                          handleUpdateSettings({ meaningStrictness })
                        }
                      />
                    </div>

                    <div className="srs-pop-section">
                      <span className="srs-pop-label">
                        {t("study:settings.reading_strictness_label")}
                      </span>
                      <SegmentedControl
                        size="sm"
                        ariaLabel={t("study:settings.reading_strictness_label")}
                        value={settings.readingStrictness}
                        disabled={updateSessionMutation.isPending}
                        options={[
                          {
                            value: "count_shown" as StudyReadingStrictness,
                            label: t("study:settings.reading_strictness.count_shown"),
                          },
                          {
                            value: "count_hidden" as StudyReadingStrictness,
                            label: t("study:settings.reading_strictness.count_hidden"),
                          },
                        ]}
                        onChange={(readingStrictness) =>
                          handleUpdateSettings({ readingStrictness })
                        }
                      />
                    </div>

                    <div className="srs-pop-section">
                      <span className="srs-pop-label">
                        {t("study:settings.okurigana_mode_label")}
                      </span>
                      <SegmentedControl
                        size="sm"
                        ariaLabel={t("study:settings.okurigana_mode_label")}
                        value={settings.okuriganaMode}
                        disabled={updateSessionMutation.isPending}
                        options={[
                          {
                            value: "guided" as StudyOkuriganaMode,
                            label: t("study:settings.okurigana_mode.guided"),
                          },
                          {
                            value: "strict" as StudyOkuriganaMode,
                            label: t("study:settings.okurigana_mode.strict"),
                          },
                        ]}
                        onChange={(okuriganaMode) => handleUpdateSettings({ okuriganaMode })}
                      />
                    </div>

                    {hasWritingCards && (
                      <label className="check-row">
                        <input
                          type="checkbox"
                          checked={writingPreferences.snapAcceptedStrokes}
                          onChange={(event) => setSnapAcceptedStrokes(event.target.checked)}
                        />
                        <span>{t("study:writing.snap_strokes")}</span>
                      </label>
                    )}

                    <Popover.Divider />

                    <Button
                      variant="danger-ghost"
                      size="sm"
                      leadingIcon="log-out"
                      onClick={() => {
                        close();
                        setConfirmEndOpen(true);
                      }}
                    >
                      {t("study:actions.end_practice")}
                    </Button>
                  </>
                )}
              </Popover.Content>
            </Popover>
          )}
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

        {isCompleted ? (
          <section className="srs-grad-card">
            <FallenLeavesIllustration className="srs-fallen-leaves" />
            <h1>{t("srs:intro.graduated_title")}</h1>
            {session.graduation && (
              <>
                <p className="srs-muted">
                  {session.graduation.firstDueAt ? (
                    <>
                      <span>
                        {t("srs:home.total_learned")}: {session.graduation.graduatedCount}
                      </span>{" "}
                      · <span>{t("srs:home.next_review")}: </span>
                      <FormattedTime value={session.graduation.firstDueAt} mode="auto" />
                    </>
                  ) : (
                    t("srs:intro.graduated_summary", {
                      count: session.graduation.graduatedCount,
                      due: "—",
                    })
                  )}
                </p>
                {session.graduation.cards.length > 0 && (
                  <ul className="srs-grad-grid">
                    {session.graduation.cards.map((grad) => {
                      const meta = entryMetaById.get(grad.entryId);
                      return (
                        <li
                          key={grad.cardId}
                          className="srs-grad-item"
                          data-entity={meta?.entryKind ?? "kanji"}
                        >
                          <span className="srs-grad-glyph" lang="ja">
                            {meta?.display ?? grad.entryId}
                          </span>
                          <span className="srs-muted">{t(`srs:card_types.${grad.cardType}`)}</span>
                        </li>
                      );
                    })}
                  </ul>
                )}
              </>
            )}
            <Button as={Link} variant="primary" to="/">
              {t("srs:intro.back_to_study")}
            </Button>
          </section>
        ) : isAbandoned ? (
          <EmptyState
            title={t("srs:intro.empty_title")}
            action={
              <Button as={Link} variant="primary" to="/">
                {t("srs:intro.back_to_study")}
              </Button>
            }
          />
        ) : isIntro && currentIntroEntry ? (
          <div className="srs-intro-wrap">
            <article className="srs-intro-card" data-entity={currentIntroEntry.entryKind}>
              <header className="study-cap">
                <EntityStamp
                  kind={currentIntroEntry.entryKind}
                  size="hero"
                  decorative
                  className="study-cap-hanko"
                />
                <span className="study-cap-cue">
                  {t(`common:entity.${currentIntroEntry.entryKind}`)}
                </span>
                <div className="study-cap-hero">{renderIntroHeroContent(currentIntroEntry)}</div>
                <div className="study-cap-meta" />
              </header>

              <div className="srs-intro-body">
                <EntryInfoTabs
                  entry={currentIntroEntry}
                  mode="intro"
                  activeTabId={activeTabId}
                  onTabChange={setActiveTabId}
                  newTabIds={newTabIds}
                  snapAcceptedStrokes={writingPreferences.snapAcceptedStrokes}
                />
              </div>

              <footer className="srs-intro-foot">
                <Divider variant="inset" spacing="none" />
                <div className="srs-intro-nav">
                  {!isFirstStep && (
                    <Button
                      variant="ghost"
                      size="sm"
                      leadingIcon="arrow-left"
                      onClick={handleIntroBack}
                    >
                      {t("srs:intro.back")}
                    </Button>
                  )}
                  <Button
                    variant="primary"
                    className="srs-intro-nav-next"
                    trailingIcon="arrow-right"
                    disabled={startQuizMutation.isPending}
                    aria-busy={startQuizMutation.isPending || undefined}
                    onClick={() => void handleIntroForward()}
                  >
                    {isLastStep ? t("srs:intro.start_quiz") : t("srs:intro.next")}
                  </Button>
                </div>
              </footer>
            </article>
          </div>
        ) : adaptedCard ? (
          adaptedCard.cardType === "radical_naming" ? (
            <StudyRadicalCard
              card={adaptedCard}
              phase={controller.phase}
              modality={settings.modality}
              settings={settings}
              sourceCollectionId={adaptedCard.sourceCollectionId}
              retryMissed
              submitting={recordResultMutation.isPending || patchUserOverlayMutation.isPending}
              singleValue={controller.singleValue}
              slotValues={controller.slotValues}
              chipEntries={controller.chipEntries}
              chipDraft={controller.chipDraft}
              guard={controller.guard}
              evaluation={controller.evaluation}
              settledOutcome={controller.settledOutcome}
              overridden={controller.overridden}
              synonymCandidate={synonymCandidate}
              synonymAdded={controller.synonymAdded}
              addingSynonym={patchUserOverlayMutation.isPending}
              savingUserOverlay={patchUserOverlayMutation.isPending}
              onSingleValueChange={controller.setSingleValue}
              onSlotValueChange={controller.setSlotValue}
              onChipDraftChange={controller.setChipDraft}
              onAddChipEntry={controller.addChipEntry}
              onRemoveChipEntry={controller.removeChipEntry}
              onSubmitTyped={controller.submitTyped}
              onDontKnow={controller.submitDontKnow}
              onRevealFlip={controller.revealFlip}
              onGradeFlip={controller.gradeFlip}
              onToggleOverride={controller.toggleOverride}
              onNextCard={() => void handleNextCard()}
              onAddSynonym={synonymCandidate ? () => void handleAddSynonym() : undefined}
              onAddUserSynonym={handleAddUserSynonym}
              onRemoveUserSynonym={handleRemoveUserSynonym}
              onSaveUserMnemonic={handleSaveUserMnemonic}
            />
          ) : adaptedCard.cardType === "kanji_writing" ? (
            <StudyWritingCard
              card={adaptedCard}
              phase={controller.phase}
              modality={settings.modality}
              sourceCollectionId={adaptedCard.sourceCollectionId}
              retryMissed
              submitting={recordResultMutation.isPending || patchUserOverlayMutation.isPending}
              evaluation={controller.evaluation}
              settledOutcome={controller.settledOutcome}
              overridden={controller.overridden}
              savingUserOverlay={patchUserOverlayMutation.isPending}
              snapAcceptedStrokes={writingPreferences.snapAcceptedStrokes}
              handedness={writingPreferences.handedness}
              focusCanvas={writingPreferences.focusCanvas}
              shortcutsBlocked={confirmEndOpen}
              onHandednessChange={setHandedness}
              onFocusCanvasChange={setFocusCanvas}
              onSnapAcceptedStrokesChange={setSnapAcceptedStrokes}
              onCompleteWriting={controller.completeWriting}
              onDontKnow={controller.submitDontKnow}
              onRevealFlip={controller.revealFlip}
              onGradeFlip={controller.gradeFlip}
              onToggleOverride={controller.toggleOverride}
              onNextCard={() => void handleNextCard()}
              onSaveUserMnemonic={handleSaveUserMnemonic}
            />
          ) : adaptedCard.cardType === "kanji_meaning" ||
            adaptedCard.cardType === "kanji_reading" ? (
            <StudyKanjiCard
              card={adaptedCard}
              phase={controller.phase}
              modality={settings.modality}
              settings={settings}
              sourceCollectionId={adaptedCard.sourceCollectionId}
              retryMissed
              submitting={recordResultMutation.isPending || patchUserOverlayMutation.isPending}
              singleValue={controller.singleValue}
              slotValues={controller.slotValues}
              chipEntries={controller.chipEntries}
              chipDraft={controller.chipDraft}
              guard={controller.guard}
              evaluation={controller.evaluation}
              settledOutcome={controller.settledOutcome}
              overridden={controller.overridden}
              synonymCandidate={synonymCandidate}
              synonymAdded={controller.synonymAdded}
              addingSynonym={patchUserOverlayMutation.isPending}
              savingUserOverlay={patchUserOverlayMutation.isPending}
              onSingleValueChange={controller.setSingleValue}
              onSlotValueChange={controller.setSlotValue}
              onChipDraftChange={controller.setChipDraft}
              onAddChipEntry={controller.addChipEntry}
              onRemoveChipEntry={controller.removeChipEntry}
              onSubmitTyped={controller.submitTyped}
              onDontKnow={controller.submitDontKnow}
              onRevealFlip={controller.revealFlip}
              onGradeFlip={controller.gradeFlip}
              onToggleOverride={controller.toggleOverride}
              onNextCard={() => void handleNextCard()}
              onAddSynonym={synonymCandidate ? () => void handleAddSynonym() : undefined}
              onAddUserSynonym={handleAddUserSynonym}
              onRemoveUserSynonym={handleRemoveUserSynonym}
              onSaveUserMnemonic={handleSaveUserMnemonic}
            />
          ) : (
            <StudyVocabCard
              card={adaptedCard}
              phase={controller.phase}
              modality={settings.modality}
              settings={settings}
              sourceCollectionId={adaptedCard.sourceCollectionId}
              retryMissed
              submitting={recordResultMutation.isPending || patchUserOverlayMutation.isPending}
              singleValue={controller.singleValue}
              slotValues={controller.slotValues}
              chipEntries={controller.chipEntries}
              chipDraft={controller.chipDraft}
              guard={controller.guard}
              evaluation={controller.evaluation}
              settledOutcome={controller.settledOutcome}
              overridden={controller.overridden}
              synonymCandidate={synonymCandidate}
              synonymAdded={controller.synonymAdded}
              addingSynonym={patchUserOverlayMutation.isPending}
              savingUserOverlay={patchUserOverlayMutation.isPending}
              onSingleValueChange={controller.setSingleValue}
              onSlotValueChange={controller.setSlotValue}
              onChipDraftChange={controller.setChipDraft}
              onAddChipEntry={controller.addChipEntry}
              onRemoveChipEntry={controller.removeChipEntry}
              onSubmitTyped={controller.submitTyped}
              onDontKnow={controller.submitDontKnow}
              onRevealFlip={controller.revealFlip}
              onGradeFlip={controller.gradeFlip}
              onToggleOverride={controller.toggleOverride}
              onNextCard={() => void handleNextCard()}
              onAddSynonym={synonymCandidate ? () => void handleAddSynonym() : undefined}
              onAddUserSynonym={handleAddUserSynonym}
              onRemoveUserSynonym={handleRemoveUserSynonym}
              onSaveUserMnemonic={handleSaveUserMnemonic}
            />
          )
        ) : null}
      </main>

      <ConfirmDialog
        open={confirmEndOpen}
        title={t("study:session.confirm_end_title")}
        description={t("study:session.confirm_end_body")}
        confirmLabel={t("study:actions.end_practice")}
        cancelLabel={t("study:actions.keep_practicing")}
        closeLabel={t("study:actions.close")}
        variant="danger"
        confirmIcon="log-out"
        busy={abandonMutation.isPending}
        onConfirm={() => void handleConfirmEnd()}
        onCancel={() => setConfirmEndOpen(false)}
      />
    </div>
  );
}
