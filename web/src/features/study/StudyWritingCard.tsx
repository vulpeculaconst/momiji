import type {
  KanjiWritingCardDTO,
  StudyCardOutcome,
  StudyModality,
  WritingReadingCueDTO,
} from "@momiji/core/api";
import { formatReadingDisplay } from "@momiji/core/lexicon";
import { fromApiRichDoc } from "@momiji/core/overlays";
import { isEmptyRichDoc, type RichDoc } from "@momiji/core/richtext";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import type { StudyGradedResult } from "@momiji/core/study";
import type { StrokeEvaluator, WritingHandedness } from "@momiji/core/writing";
import { useStudyWritingCard } from "@momiji/react/study";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Button, Divider, EntityStamp, Icon, RichTextRenderer, StrokeCanvas } from "../../ui";
import { KanjiWriteSection } from "../lexicon/KanjiWriteSection";
import { StudyMnemonicSection } from "./StudyMnemonicSection";
import { StudyEscapeControls, StudyVerdictBand } from "./StudyVerdictBand";

export interface StudyWritingCardProps {
  card: KanjiWritingCardDTO;
  phase: "front" | "revealed";
  modality: StudyModality;
  sourceCollectionId?: string | null;
  retryMissed: boolean;
  submitting: boolean;
  evaluation: StudyGradedResult | null;
  settledOutcome: StudyCardOutcome | null;
  overridden: boolean;
  savingUserOverlay: boolean;
  snapAcceptedStrokes?: boolean;
  handedness?: WritingHandedness;
  focusCanvas?: boolean;
  shortcutsBlocked?: boolean;
  evaluator?: StrokeEvaluator;
  rejectedFlashMs?: number;
  onHandednessChange?: (next: WritingHandedness) => void;
  onFocusCanvasChange?: (next: boolean) => void;
  onSnapAcceptedStrokesChange?: (next: boolean) => void;
  onCompleteWriting: (
    outcome: Exclude<StudyCardOutcome, "dont_know">,
    evaluation: StudyGradedResult,
    summary?: { totalStrokes: number; totalMisses: number; hintsUsed: number },
  ) => void;
  onDontKnow: () => void;
  onRevealFlip: () => void;
  onGradeFlip: (outcome: StudyCardOutcome) => void;
  onToggleOverride: () => void;
  onNextCard: () => void;
  onSaveUserMnemonic: (nextValue: RichDoc | null) => Promise<void>;
}

interface WritingCompletionMeta {
  readonly cardKey: string;
  readonly totalMisses: number;
  readonly assisted: boolean;
}

function buildComponentHref(
  kind: "radical" | "kanji",
  componentId: string,
  deckId?: string | null,
): string {
  const segment = kind === "radical" ? "radicals" : "kanji";
  const base = `/lexicon/${segment}/${encodeURIComponent(componentId)}`;
  return deckId ? `${base}?deck=${encodeURIComponent(deckId)}` : base;
}

function isEditableTarget(target: EventTarget | null): boolean {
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

function hasOpenOverlay(): boolean {
  return Boolean(document.querySelector("[popover]:popover-open, dialog[open]"));
}

function WritingReadingsCue({ readings }: { readings: readonly WritingReadingCueDTO[] }) {
  const { t } = useTranslation("study");
  if (readings.length === 0) {
    return null;
  }
  return (
    <ul className="study-write-readings" aria-label={t("cards.active_readings", { ns: "study" })}>
      {readings.map((item, idx) => (
        <li
          key={`${item.readingType}-${item.reading}-${item.okurigana}-${String(idx)}`}
          className="study-write-reading-item"
        >
          <span className="study-write-reading-type">
            {t(`cards.reading_type.${item.readingType}`, { ns: "study" })}
          </span>
          <span className="study-write-reading-text" lang="ja">
            {formatReadingDisplay(item)}
          </span>
        </li>
      ))}
    </ul>
  );
}

interface StudyWritingCanvasFrontProps {
  card: KanjiWritingCardDTO;
  snapAcceptedStrokes: boolean;
  handedness: WritingHandedness;
  focusCanvas: boolean;
  shortcutsBlocked: boolean;
  evaluator?: StrokeEvaluator;
  rejectedFlashMs?: number;
  onHandednessChange?: (next: WritingHandedness) => void;
  onFocusCanvasChange?: (next: boolean) => void;
  onComplete: (
    outcome: Exclude<StudyCardOutcome, "dont_know">,
    evaluation: StudyGradedResult,
    summary: { totalStrokes: number; totalMisses: number; hintsUsed: number },
  ) => void;
  onDontKnow: () => void;
}

function StudyWritingCanvasFront({
  card,
  snapAcceptedStrokes,
  handedness,
  focusCanvas,
  shortcutsBlocked,
  evaluator,
  rejectedFlashMs,
  onHandednessChange,
  onFocusCanvasChange,
  onComplete,
  onDontKnow,
}: StudyWritingCanvasFrontProps) {
  const { t } = useTranslation("study");
  const focusButtonRef = useRef<HTMLButtonElement | null>(null);
  const prevFocusCanvasRef = useRef(focusCanvas);
  const writing = useStudyWritingCard({
    card,
    evaluator,
    rejectedFlashMs,
    onComplete,
  });

  useEffect(() => {
    const enteredFocus = !prevFocusCanvasRef.current && focusCanvas;
    prevFocusCanvasRef.current = focusCanvas;
    if (!enteredFocus) {
      return;
    }
    const active = document.activeElement;
    if (
      !active ||
      active === document.body ||
      active === document.documentElement ||
      active.closest(".study-topbar")
    ) {
      focusButtonRef.current?.focus();
    }
  }, [focusCanvas]);

  const acceptedStrokes = useMemo(
    () =>
      writing.acceptedStrokes.map((stroke) => ({
        key: `${String(stroke.strokeIndex)}:${stroke.svgPath}`,
        svgPath: stroke.svgPath,
        drawnPoints: stroke.drawnPoints,
      })),
    [writing.acceptedStrokes],
  );

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if (
        event.defaultPrevented ||
        isImeComposingEvent(event) ||
        event.metaKey ||
        event.ctrlKey ||
        event.altKey ||
        shortcutsBlocked ||
        isEditableTarget(event.target) ||
        hasOpenOverlay()
      ) {
        return;
      }
      const key = event.key.toLowerCase();
      if (key === "h") {
        if (!writing.isCompleted && !writing.isGhostHintVisible) {
          event.preventDefault();
          writing.requestNextHint();
        }
      } else if (key === "z") {
        if (!writing.isCompleted && writing.canUndo) {
          event.preventDefault();
          writing.undo();
        }
      } else if (key === "r") {
        if (!writing.isCompleted && writing.canClear) {
          event.preventDefault();
          writing.clear();
        }
      }
    };

    window.addEventListener("keydown", onKeyDown);
    return () => {
      window.removeEventListener("keydown", onKeyDown);
    };
  }, [
    shortcutsBlocked,
    writing.canClear,
    writing.canUndo,
    writing.clear,
    writing.isCompleted,
    writing.isGhostHintVisible,
    writing.requestNextHint,
    writing.undo,
  ]);

  const strokeCount =
    card.payload.strokeCount > 0 ? card.payload.strokeCount : writing.totalStrokes;
  const currentStrokeNumber = Math.min(
    writing.acceptedStrokes.length + 1,
    Math.max(writing.totalStrokes, 1),
  );
  const showDots = writing.totalStrokes > 0 && writing.totalStrokes <= 16;

  let liveStatus: string;
  if (writing.isCompleted) {
    liveStatus = t(
      writing.assisted
        ? "writing.status_completed_assisted"
        : "writing.status_completed_unassisted",
    );
  } else if (writing.rejectedStroke && writing.lastEvaluation && !writing.lastEvaluation.accepted) {
    const rejectedMsg = t(`writing.status_rejected_${writing.lastEvaluation.reason}`);
    liveStatus = writing.isGhostHintVisible
      ? `${rejectedMsg} ${t("writing.hint_trace_shown")}`
      : rejectedMsg;
  } else if (writing.isGhostHintVisible) {
    liveStatus = t("writing.hint_trace_shown");
  } else if (writing.showComponentsHint && card.payload.components.length > 0) {
    liveStatus = `${t("writing.hint_components")}: ${card.payload.components
      .map((comp) => comp.displayName)
      .join(", ")}`;
  } else if (writing.showStrokeCountHint) {
    liveStatus =
      writing.acceptedStrokes.length > 0
        ? `${t("writing.status_accepted")} ${t("writing.status_ready", {
            current: currentStrokeNumber,
            total: writing.totalStrokes,
          })}`
        : t("writing.hint_stroke_count", { count: strokeCount });
  } else if (writing.acceptedStrokes.length > 0) {
    liveStatus = t("writing.status_accepted");
  } else {
    liveStatus = t("cards.writing_cue");
  }

  return (
    <section
      className={focusCanvas ? "study-writing study-writing--focus" : "study-writing"}
      data-entity="kanji"
      data-hand={handedness}
      data-focus-canvas={focusCanvas ? "true" : undefined}
      aria-label={t("cards.writing_cue")}
    >
      <div className="study-write-cue">
        <div className="study-write-emblem-row">
          <EntityStamp kind="kanji" size="hero" decorative />
          <span className="study-write-cue-label">{t("cards.writing_cue")}</span>
        </div>
        <h1 className="study-write-cue-meaning">{card.payload.meanings.join(", ")}</h1>
        <WritingReadingsCue readings={card.payload.readings} />
      </div>

      <div className="study-write-stage">
        <div className="study-write-stage-bar">
          <div className="study-write-progress">
            {writing.showStrokeCountHint && (
              <>
                {showDots && (
                  <span className="study-write-dots" aria-hidden="true">
                    {Array.from({ length: writing.totalStrokes }, (_, idx) => {
                      const dotState =
                        idx < writing.acceptedStrokes.length
                          ? "done"
                          : idx === writing.currentStrokeIndex
                            ? "current"
                            : "pending";
                      return (
                        <span
                          key={`stroke-dot-${String(idx)}`}
                          className="study-write-dot"
                          data-state={dotState}
                        />
                      );
                    })}
                  </span>
                )}
                <span className="study-write-counter">
                  <span className="visually-hidden">
                    {t("writing.stroke_counter_aria", {
                      current: currentStrokeNumber,
                      total: writing.totalStrokes,
                    })}
                  </span>
                  <span aria-hidden="true">
                    {writing.acceptedStrokes.length} / {writing.totalStrokes}
                  </span>
                </span>
              </>
            )}
          </div>

          <div className="study-write-utilities">
            {onHandednessChange && (
              <button
                type="button"
                className="study-icon-btn study-write-hand-toggle"
                aria-pressed={handedness === "left"}
                aria-label={t("writing.swap_layout")}
                title={t("writing.swap_layout")}
                onClick={() => onHandednessChange(handedness === "left" ? "right" : "left")}
              >
                <Icon name="swap-horizontal" className="icon-sm" />
              </button>
            )}
            {onFocusCanvasChange && (
              <button
                ref={focusButtonRef}
                type="button"
                className="study-icon-btn"
                aria-pressed={focusCanvas}
                aria-label={focusCanvas ? t("writing.exit_focus") : t("writing.focus_canvas")}
                title={focusCanvas ? t("writing.exit_focus") : t("writing.focus_canvas")}
                onClick={() => onFocusCanvasChange(!focusCanvas)}
              >
                <Icon name={focusCanvas ? "minimize" : "maximize"} className="icon-sm" />
              </button>
            )}
          </div>
        </div>

        <div className="study-write-canvas-well">
          <StrokeCanvas
            viewBox={writing.viewBox}
            guidePaths={writing.guidePaths}
            startDot={writing.startDot}
            acceptedStrokes={acceptedStrokes}
            snapAcceptedStrokes={snapAcceptedStrokes}
            activePoints={writing.activePoints}
            rejectedPoints={writing.rejectedStroke?.points ?? null}
            rejectedAttemptId={writing.rejectedStroke?.attemptId}
            disabled={writing.isCompleted}
            aria-label={
              writing.showStrokeCountHint
                ? t("writing.canvas_aria", {
                    current: currentStrokeNumber,
                    total: writing.totalStrokes,
                  })
                : t("cards.writing_cue")
            }
            onBeginStroke={writing.beginStroke}
            onAppendPoint={writing.appendPoint}
            onEndStroke={writing.endStroke}
            onCancelStroke={writing.cancelStroke}
          />
        </div>

        <p className="visually-hidden" role="status" aria-live="polite">
          {liveStatus}
        </p>
      </div>

      <div className="study-write-hints">
        {writing.showStrokeCountHint && (
          <span className="study-write-hint-pill">
            {t("writing.hint_stroke_count", { count: strokeCount })}
          </span>
        )}
        {writing.showComponentsHint && card.payload.components.length > 0 && (
          <ul className="study-write-hint-components" aria-label={t("writing.hint_components")}>
            {card.payload.components.map((comp) => {
              const safeChar =
                comp.character && comp.character !== card.payload.character ? comp.character : null;
              return (
                <li
                  key={`${comp.kind}-${comp.componentId}-${String(comp.sortOrder)}`}
                  className="study-write-hint-chip"
                  data-entity={comp.kind}
                >
                  {safeChar ? (
                    <span className="study-ref-chip-glyph" lang="ja">
                      {safeChar}
                    </span>
                  ) : comp.kind === "radical" ? (
                    <Icon name="entity-radical-mark" className="study-ref-chip-mark" />
                  ) : null}{" "}
                  <span>{comp.displayName}</span>
                </li>
              );
            })}
          </ul>
        )}
      </div>

      <div className="study-write-controls">
        <div className="study-canvas-tools" role="toolbar" aria-label={t("writing.controls_aria")}>
          <Button
            variant="secondary"
            disabled={writing.isCompleted || writing.isGhostHintVisible}
            onClick={writing.requestNextHint}
          >
            {t("writing.hint_button", {
              used: writing.hintLevel,
              total: writing.totalHintSteps,
            })}
          </Button>
          <Button
            variant="secondary"
            leadingIcon="undo"
            disabled={!writing.canUndo}
            aria-label={t("writing.undo")}
            onClick={writing.undo}
          >
            <span className="study-tool-label">{t("writing.undo")}</span>
          </Button>
          <Button
            variant="secondary"
            leadingIcon="close"
            disabled={!writing.canClear}
            aria-label={t("writing.clear")}
            onClick={writing.clear}
          >
            <span className="study-tool-label">{t("writing.clear")}</span>
          </Button>
        </div>

        <Button variant="ghost" className="study-btn-dont-know" onClick={onDontKnow}>
          {t("actions.dont_know")}
        </Button>
      </div>
    </section>
  );
}

/**
 * Mobile/tablet-first Kanji Writing study card supporting interactive KanjiVG
 * stroke validation, progressive hints, Focus Canvas overlay, Flip fallback,
 * and progressive stroke-order diagram on the Back.
 */
export function StudyWritingCard({
  card,
  phase,
  modality,
  sourceCollectionId,
  retryMissed,
  submitting,
  evaluation,
  settledOutcome,
  overridden,
  savingUserOverlay,
  snapAcceptedStrokes = true,
  handedness = "right",
  focusCanvas = false,
  shortcutsBlocked = false,
  evaluator,
  rejectedFlashMs,
  onHandednessChange,
  onFocusCanvasChange,
  onSnapAcceptedStrokesChange,
  onCompleteWriting,
  onDontKnow,
  onRevealFlip,
  onGradeFlip,
  onToggleOverride,
  onNextCard,
  onSaveUserMnemonic,
}: StudyWritingCardProps) {
  const { t } = useTranslation(["study", "lexicon", "common"]);
  const [completionMeta, setCompletionMeta] = useState<WritingCompletionMeta | null>(null);

  const cardKey = `${card.id}:${String(card.attemptCount)}`;
  const activeMeta = completionMeta && completionMeta.cardKey === cardKey ? completionMeta : null;
  const deckId = card.sourceCollectionId ?? sourceCollectionId ?? undefined;
  const { payload } = card;

  const handleComplete = useCallback(
    (
      outcome: Exclude<StudyCardOutcome, "dont_know">,
      nextEvaluation: StudyGradedResult,
      summary: { totalStrokes: number; totalMisses: number; hintsUsed: number },
    ) => {
      setCompletionMeta({
        cardKey,
        totalMisses: summary.totalMisses,
        assisted: outcome !== "correct",
      });
      onCompleteWriting(outcome, nextEvaluation, summary);
    },
    [cardKey, onCompleteWriting],
  );

  if (phase === "front") {
    if (modality === "flip") {
      return (
        <article className="study-card" data-entity="kanji" data-phase="front">
          <header className="study-cap">
            <EntityStamp kind="kanji" size="hero" decorative className="study-cap-hanko" />
            <span className="study-cap-cue">{t("cards.writing_cue", { ns: "study" })}</span>

            <div className="study-cap-hero">
              <div className="study-write-flip-cue">
                <h1 className="study-write-cue-meaning">{payload.meanings.join(", ")}</h1>
                <WritingReadingsCue readings={payload.readings} />
              </div>
            </div>

            <div className="study-cap-meta" />
          </header>

          <div className="study-front-body">
            <p className="study-write-flip-hint">{t("writing.flip_cue_hint", { ns: "study" })}</p>
            <div className="study-action-row">
              <Button variant="ghost" className="study-btn-dont-know" onClick={onDontKnow}>
                {t("actions.dont_know", { ns: "study" })}
              </Button>
              <Button variant="primary" className="study-btn-submit" onClick={onRevealFlip}>
                {t("actions.reveal_answer", { ns: "study" })}
              </Button>
            </div>
          </div>
        </article>
      );
    }

    return (
      <StudyWritingCanvasFront
        card={card}
        snapAcceptedStrokes={snapAcceptedStrokes}
        handedness={handedness}
        focusCanvas={focusCanvas}
        shortcutsBlocked={shortcutsBlocked}
        evaluator={evaluator}
        rejectedFlashMs={rejectedFlashMs}
        onHandednessChange={onHandednessChange}
        onFocusCanvasChange={onFocusCanvasChange}
        onComplete={handleComplete}
        onDontKnow={onDontKnow}
      />
    );
  }

  const metaChips: string[] = [];
  if (payload.jlptLevel) {
    metaChips.push(t("jlpt.short", { ns: "lexicon", level: payload.jlptLevel }));
  }
  if (payload.joyoGrade) {
    const gradeKey = `grade.g${String(payload.joyoGrade)}`;
    metaChips.push(t(gradeKey, { ns: "lexicon", defaultValue: `G${String(payload.joyoGrade)}` }));
  }
  if (payload.strokeCount > 0) {
    metaChips.push(t("counts.strokes", { ns: "lexicon", count: payload.strokeCount }));
  }

  let summaryBadge: string | undefined;
  if (
    modality === "typed" &&
    !overridden &&
    settledOutcome !== null &&
    settledOutcome !== "dont_know" &&
    activeMeta
  ) {
    if (activeMeta.assisted) {
      summaryBadge = t("writing.verdict_assisted", { ns: "study" });
    } else if (activeMeta.totalMisses > 0) {
      summaryBadge = t("writing.verdict_misses", {
        ns: "study",
        count: activeMeta.totalMisses,
      });
    }
  }

  const showWrongEscape =
    modality === "typed" && settledOutcome !== null && settledOutcome !== "correct";
  const deckNoteDoc = fromApiRichDoc(payload.deckNote);
  const hasDeckNote = !isEmptyRichDoc(deckNoteDoc);

  return (
    <article className="study-card" data-entity="kanji" data-phase="revealed">
      <header className="study-cap">
        <EntityStamp kind="kanji" size="hero" decorative className="study-cap-hanko" />
        <span className="study-cap-cue">{t("cards.writing_cue", { ns: "study" })}</span>

        <div className="study-cap-hero">
          <span className="study-kanji-glyph" lang="ja">
            {payload.character}
          </span>
        </div>

        <div className="study-cap-meta">
          {metaChips.map((chip) => (
            <span key={chip} className="study-cap-chip">
              {chip}
            </span>
          ))}
        </div>
      </header>

      <StudyVerdictBand
        modality={modality}
        isKana={false}
        evaluation={evaluation}
        settledOutcome={settledOutcome}
        overridden={overridden}
        retryMissed={retryMissed}
        submitting={submitting}
        summaryBadge={summaryBadge}
        onGradeFlip={onGradeFlip}
        onToggleOverride={onToggleOverride}
        onNextCard={onNextCard}
      />

      <div className="study-desk">
        <StudyEscapeControls
          visible={showWrongEscape}
          overridden={overridden}
          synonymCandidate={null}
          synonymAdded={false}
          addingSynonym={false}
          submitting={submitting}
          onToggleOverride={onToggleOverride}
        />

        {payload.strokePaths.length > 0 && (
          <div className="study-desk-writing-diagram">
            <KanjiWriteSection
              key={cardKey}
              character={payload.character}
              strokePaths={payload.strokePaths}
              snapAcceptedStrokes={snapAcceptedStrokes}
              onSnapAcceptedStrokesChange={onSnapAcceptedStrokesChange}
            />
            <Divider variant="inset" />
          </div>
        )}

        <div className="study-desk-grid">
          <div className="study-desk-col">
            <section className="study-ref-section">
              <h2 className="study-ref-label">{t("cards.active_meanings", { ns: "study" })}</h2>
              <p className="study-kanji-meaning-text">{payload.meanings.join(", ")}</p>
            </section>

            {payload.readings.length > 0 && (
              <section className="study-ref-section">
                <h2 className="study-ref-label">{t("cards.active_readings", { ns: "study" })}</h2>
                <WritingReadingsCue readings={payload.readings} />
              </section>
            )}
          </div>

          <div className="study-desk-col">
            {payload.components.length > 0 && (
              <section className="study-ref-section">
                <h2 className="study-ref-label">{t("cards.components", { ns: "study" })}</h2>
                <ul className="study-chip-rail">
                  {payload.components.map((comp) => {
                    const isPhonetic = comp.role === "phonetic";
                    return (
                      <li key={`${comp.kind}-${comp.componentId}-${String(comp.sortOrder)}`}>
                        <a
                          className={
                            isPhonetic
                              ? "study-ref-chip study-ref-chip--phonetic"
                              : "study-ref-chip"
                          }
                          data-entity={comp.kind}
                          href={buildComponentHref(comp.kind, comp.componentId, deckId)}
                          target="_blank"
                          rel="noopener noreferrer"
                        >
                          {isPhonetic && (
                            <>
                              <Icon
                                name="rikusho-phonetic"
                                className="icon-sm"
                                label={t("cards.phonetic_source", { ns: "study" })}
                              />{" "}
                            </>
                          )}
                          {comp.character ? (
                            <span className="study-ref-chip-glyph" lang="ja">
                              {comp.character}
                            </span>
                          ) : comp.kind === "radical" ? (
                            <Icon name="entity-radical-mark" className="study-ref-chip-mark" />
                          ) : null}{" "}
                          <span className="study-ref-chip-name">{comp.displayName}</span>{" "}
                          <span className="visually-hidden">
                            {t("opens_in_new_tab", { ns: "common" })}
                          </span>
                        </a>
                      </li>
                    );
                  })}
                </ul>
              </section>
            )}

            <StudyMnemonicSection
              cardId={card.id}
              kind="meaning"
              userMnemonic={fromApiRichDoc(payload.userMeaningMnemonic)}
              referenceMnemonic={fromApiRichDoc(payload.meaningMnemonic)}
              referenceSource={payload.meaningMnemonicSource}
              referenceLocale={payload.meaningMnemonicLocale}
              activeLocale={payload.activeLocale}
              saving={savingUserOverlay}
              onSaveMnemonic={onSaveUserMnemonic}
            />

            {hasDeckNote && (
              <section className="study-ref-section">
                <h2 className="study-ref-label">{t("cards.deck_note", { ns: "study" })}</h2>
                <div className="study-notes-well">
                  <RichTextRenderer
                    doc={deckNoteDoc}
                    compact
                    headingLevelOffset={1}
                    className="study-deck-note-text"
                  />
                </div>
              </section>
            )}
          </div>
        </div>
      </div>
    </article>
  );
}
