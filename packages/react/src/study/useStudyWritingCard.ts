import type { KanjiWritingCardDTO, StudyCardOutcome } from "@momiji/core/api";
import {
  evaluateWritingCompletion,
  resolveWritingGuideKnobs,
  type StudyGradedResult,
  type WritingGuidePath,
} from "@momiji/core/study";
import type {
  AcceptedStroke,
  StrokeEvaluation,
  StrokeEvaluator,
  StrokePoint,
  WritingSessionStatus,
  WritingViewBox,
} from "@momiji/core/writing";
import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import {
  type RejectedStrokeState,
  useStrokePractice,
  type WritingCompletionSummary,
} from "../writing/useStrokePractice.js";

/** Ordered progressive hint steps available on a `kanji_writing` study card. */
export type StudyWritingHintStep = "stroke_count" | "components" | "ghost_stroke";

/** Options accepted by {@link useStudyWritingCard}. */
export interface UseStudyWritingCardOptions {
  readonly card: KanjiWritingCardDTO;
  /** Optional stroke evaluator override (defaults to balanced geometric scorer). */
  readonly evaluator?: StrokeEvaluator;
  /** Optional rejection flash duration override in milliseconds. */
  readonly rejectedFlashMs?: number;
  /** Called once when the final stroke of the card is accepted. */
  readonly onComplete?: (
    outcome: Exclude<StudyCardOutcome, "dont_know">,
    evaluation: StudyGradedResult,
    summary: WritingCompletionSummary,
  ) => void;
}

/** State and callbacks driving a `kanji_writing` recall card with sticky hint tracking. */
export interface UseStudyWritingCardResult {
  readonly hintSteps: readonly StudyWritingHintStep[];
  readonly hintLevel: number;
  readonly totalHintSteps: number;
  readonly showStrokeCountHint: boolean;
  readonly showComponentsHint: boolean;
  readonly isGhostHintVisible: boolean;
  readonly assisted: boolean;
  readonly guidePaths: readonly WritingGuidePath[];
  readonly startDot: StrokePoint | null;
  readonly activeHintStrokeIndex: number | null;
  readonly acceptedStrokes: readonly AcceptedStroke[];
  readonly activePoints: readonly StrokePoint[];
  readonly rejectedStroke: RejectedStrokeState | null;
  readonly currentStrokeIndex: number;
  readonly totalStrokes: number;
  readonly status: WritingSessionStatus;
  readonly isCompleted: boolean;
  readonly totalMisses: number;
  readonly canUndo: boolean;
  readonly canClear: boolean;
  readonly viewBox: WritingViewBox;
  readonly lastEvaluation: StrokeEvaluation | null;
  readonly beginStroke: (point: StrokePoint) => void;
  readonly appendPoint: (point: StrokePoint) => void;
  readonly endStroke: () => void;
  readonly cancelStroke: () => void;
  readonly requestNextHint: () => void;
  readonly undo: () => void;
  readonly clear: () => void;
}

interface WritingCardMetaState {
  readonly cardKey: string;
  readonly hintLevel: number;
  readonly assisted: boolean;
}

const AUTO_GHOST_AFTER_MISSES = 2;

function getWritingCardKey(card: KanjiWritingCardDTO): string {
  return `${card.id}:${String(card.attemptCount)}`;
}

/**
 * DOM-free controller composing {@link useStrokePractice} with the progressive
 * `kanji_writing` hint ladder and sticky `assisted` flag keyed by `(card.id, card.attemptCount)`.
 */
export function useStudyWritingCard({
  card,
  evaluator,
  rejectedFlashMs,
  onComplete,
}: UseStudyWritingCardOptions): UseStudyWritingCardResult {
  const cardKey = getWritingCardKey(card);
  const componentCount = card.payload.components.length;

  const hintSteps = useMemo<readonly StudyWritingHintStep[]>(() => {
    const steps: StudyWritingHintStep[] = ["stroke_count"];
    if (componentCount > 0) {
      steps.push("components");
    }
    steps.push("ghost_stroke");
    return steps;
  }, [componentCount]);

  const totalHintSteps = hintSteps.length;
  const strokeCountStepIdx = hintSteps.indexOf("stroke_count");
  const componentsStepIdx = hintSteps.indexOf("components");
  const ghostStepIdx = hintSteps.indexOf("ghost_stroke");

  const [meta, setMeta] = useState<WritingCardMetaState>(() => ({
    cardKey,
    hintLevel: 0,
    assisted: false,
  }));

  // Reset synchronously on cardKey change so consumers never see a stale hint/assisted frame.
  let activeMeta = meta;
  if (meta.cardKey !== cardKey) {
    const reset: WritingCardMetaState = {
      cardKey,
      hintLevel: 0,
      assisted: false,
    };
    setMeta(reset);
    activeMeta = reset;
  }

  const assistedRef = useRef(activeMeta.assisted);
  const hintLevelRef = useRef<{ cardKey: string; hintLevel: number }>({
    cardKey,
    hintLevel: activeMeta.hintLevel,
  });
  const onCompleteRef = useRef(onComplete);
  useLayoutEffect(() => {
    onCompleteRef.current = onComplete;
  }, [onComplete]);

  const handlePracticeComplete = useCallback((summary: WritingCompletionSummary) => {
    const evaluation = evaluateWritingCompletion({
      totalMisses: summary.totalMisses,
      assisted: assistedRef.current,
    });
    onCompleteRef.current?.(evaluation.outcome, evaluation, summary);
  }, []);

  const practice = useStrokePractice({
    strokePaths: card.payload.strokePaths,
    autoGhostAfterMisses: AUTO_GHOST_AFTER_MISSES,
    evaluator,
    rejectedFlashMs,
    onComplete: handlePracticeComplete,
  });

  // Guard against reading stale auto-ghost state from the previous card during the reset render.
  const mountedCardKeyRef = useRef(cardKey);
  const isCardResetting = mountedCardKeyRef.current !== cardKey;
  const effectiveActiveHintStrokeIndex = isCardResetting ? null : practice.activeHintStrokeIndex;
  const effectiveActiveHintStroke = isCardResetting ? null : practice.activeHintStroke;

  const assisted =
    activeMeta.assisted || activeMeta.hintLevel > 0 || effectiveActiveHintStrokeIndex !== null;

  useLayoutEffect(() => {
    assistedRef.current = assisted;
  }, [assisted]);

  useLayoutEffect(() => {
    hintLevelRef.current = { cardKey, hintLevel: activeMeta.hintLevel };
  }, [cardKey, activeMeta.hintLevel]);

  // Persist sticky assisted latch once auto-ghost fires so undo/clear cannot erase it.
  useEffect(() => {
    if (
      !isCardResetting &&
      effectiveActiveHintStrokeIndex !== null &&
      meta.cardKey === cardKey &&
      !meta.assisted
    ) {
      assistedRef.current = true;
      setMeta((prev) =>
        prev.cardKey === cardKey && !prev.assisted ? { ...prev, assisted: true } : prev,
      );
    }
  }, [cardKey, effectiveActiveHintStrokeIndex, isCardResetting, meta.assisted, meta.cardKey]);

  // Reset stroke session when attemptCount changes on the same character (identical strokePaths).
  useEffect(() => {
    if (mountedCardKeyRef.current === cardKey) {
      return;
    }
    mountedCardKeyRef.current = cardKey;
    practice.clear();
  }, [cardKey, practice.clear]);

  const requestNextHint = useCallback(() => {
    if (practice.isCompleted) {
      return;
    }
    assistedRef.current = true;
    const currentLevel =
      hintLevelRef.current.cardKey === cardKey ? hintLevelRef.current.hintLevel : 0;
    const nextLevel = Math.min(totalHintSteps, currentLevel + 1);
    hintLevelRef.current = { cardKey, hintLevel: nextLevel };
    const shouldShowGhost = nextLevel > ghostStepIdx;

    setMeta((prev) =>
      prev.cardKey === cardKey && prev.hintLevel === nextLevel && prev.assisted
        ? prev
        : { cardKey, hintLevel: nextLevel, assisted: true },
    );

    if (shouldShowGhost) {
      practice.requestHint();
    }
  }, [cardKey, ghostStepIdx, practice.isCompleted, practice.requestHint, totalHintSteps]);

  // Clear and undo intentionally preserve sticky `assisted` and `hintLevel`.
  const undo = useCallback(() => {
    practice.undo();
  }, [practice.undo]);

  const clear = useCallback(() => {
    practice.clear();
  }, [practice.clear]);

  const guideKnobs = resolveWritingGuideKnobs("try", {
    strokes: practice.canonicalStrokes,
    currentStrokeIndex: practice.currentStrokeIndex,
    activeHintStroke: effectiveActiveHintStroke,
    isCompleted: practice.isCompleted,
  });

  const showStrokeCountHint =
    strokeCountStepIdx !== -1 && activeMeta.hintLevel > strokeCountStepIdx;
  const showComponentsHint = componentsStepIdx !== -1 && activeMeta.hintLevel > componentsStepIdx;
  const isGhostHintVisible = effectiveActiveHintStroke !== null;

  return {
    hintSteps,
    hintLevel: activeMeta.hintLevel,
    totalHintSteps,
    showStrokeCountHint,
    showComponentsHint,
    isGhostHintVisible,
    assisted,
    guidePaths: guideKnobs.guidePaths,
    startDot: guideKnobs.startDot,
    activeHintStrokeIndex: effectiveActiveHintStrokeIndex,
    acceptedStrokes: practice.acceptedStrokes,
    activePoints: practice.activePoints,
    rejectedStroke: practice.rejectedStroke,
    currentStrokeIndex: practice.currentStrokeIndex,
    totalStrokes: practice.totalStrokes,
    status: practice.status,
    isCompleted: practice.isCompleted,
    totalMisses: practice.totalMisses,
    canUndo: practice.canUndo,
    canClear: practice.canClear,
    viewBox: practice.viewBox,
    lastEvaluation: practice.lastEvaluation,
    beginStroke: practice.beginStroke,
    appendPoint: practice.appendPoint,
    endStroke: practice.endStroke,
    cancelStroke: practice.cancelStroke,
    requestNextHint,
    undo,
    clear,
  };
}
