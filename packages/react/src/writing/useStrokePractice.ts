import {
  type AcceptedStroke,
  type CanonicalStroke,
  createWritingSessionState,
  KANJIVG_VIEWBOX,
  prepareCanonicalStrokes,
  type StrokeEvaluation,
  type StrokeEvaluator,
  type StrokePoint,
  type WritingSessionAction,
  type WritingSessionState,
  type WritingSessionStatus,
  type WritingViewBox,
  writingSessionReducer,
} from "@momiji/core/writing";
import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";

type TimerHandle = unknown;

interface TimerHost {
  setTimeout(callback: () => void, delayMs?: number): TimerHandle;
  clearTimeout(handle: TimerHandle): void;
}

const timerHost = globalThis as unknown as TimerHost;

const DEFAULT_REJECTED_FLASH_MS = 450;

/** Summary passed to {@link UseStrokePracticeOptions.onComplete}. */
export interface WritingCompletionSummary {
  readonly totalStrokes: number;
  readonly totalMisses: number;
  readonly hintsUsed: number;
}

/** Rejected stroke polyline retained briefly for shake/flash feedback. */
export interface RejectedStrokeState {
  readonly points: readonly StrokePoint[];
  readonly evaluation: Extract<StrokeEvaluation, { accepted: false }>;
  /** Monotonically increasing counter so animations replay cleanly on repeated misses. */
  readonly attemptId: number;
}

/** Orthogonal configuration knobs for {@link useStrokePractice}. */
export interface UseStrokePracticeOptions {
  /** Ordered canonical SVG stroke paths (e.g., KanjiVG `d` strings). */
  readonly strokePaths: readonly string[];
  /** Coordinate space shared by drawn coordinates and canonical paths. Defaults to `KANJIVG_VIEWBOX`. */
  readonly viewBox?: WritingViewBox;
  /** Pluggable stroke evaluator. Defaults to `@momiji/core/writing` balanced geometric scorer. */
  readonly evaluator?: StrokeEvaluator;
  /** Consecutive misses on the current stroke before auto-revealing its ghost guide. Defaults to `2`; `0` disables. */
  readonly autoGhostAfterMisses?: number;
  /** Duration in milliseconds a rejected stroke stays visible. Defaults to `450`; `0` disables. */
  readonly rejectedFlashMs?: number;
  /** Called immediately after each stroke evaluation completes. */
  readonly onStrokeEvaluated?: (evaluation: StrokeEvaluation, strokeIndex: number) => void;
  /** Called once when the final stroke of the character is accepted. */
  readonly onComplete?: (summary: WritingCompletionSummary) => void;
}

/** Declarative state and stable, platform-agnostic stroke callbacks exposed by {@link useStrokePractice}. */
export interface UseStrokePracticeResult {
  readonly viewBox: WritingViewBox;
  readonly canonicalStrokes: readonly CanonicalStroke[];
  readonly acceptedStrokes: readonly AcceptedStroke[];
  readonly activePoints: readonly StrokePoint[];
  readonly rejectedStroke: RejectedStrokeState | null;
  readonly activeHintStroke: CanonicalStroke | null;
  readonly activeHintStrokeIndex: number | null;
  readonly status: WritingSessionStatus;
  readonly isDrawing: boolean;
  readonly isCompleted: boolean;
  readonly currentStrokeIndex: number;
  readonly totalStrokes: number;
  readonly missesOnCurrentStroke: number;
  readonly totalMisses: number;
  readonly hintsUsed: number;
  readonly lastEvaluation: StrokeEvaluation | null;
  readonly canUndo: boolean;
  readonly canClear: boolean;
  readonly beginStroke: (point: StrokePoint) => void;
  readonly appendPoint: (point: StrokePoint) => void;
  readonly appendPoints: (points: readonly StrokePoint[]) => void;
  readonly endStroke: () => void;
  readonly cancelStroke: () => void;
  readonly clear: () => void;
  readonly undo: () => void;
  readonly requestHint: () => void;
  readonly dismissHint: () => void;
}

function normalizeFlashMs(raw: number | undefined): number {
  if (raw === undefined) {
    return DEFAULT_REJECTED_FLASH_MS;
  }
  if (!Number.isFinite(raw) || raw <= 0) {
    return 0;
  }
  return Math.floor(raw);
}

/**
 * DOM-free controller hook for stroke-by-stroke kanji writing practice.
 * Manages canonical stroke preparation, live pointer-agnostic input, rejection flash timers,
 * undo/clear/hint state, and character resets without any hardcoded UI mode enums.
 */
export function useStrokePractice({
  strokePaths,
  viewBox = KANJIVG_VIEWBOX,
  evaluator,
  autoGhostAfterMisses,
  rejectedFlashMs,
  onStrokeEvaluated,
  onComplete,
}: UseStrokePracticeOptions): UseStrokePracticeResult {
  const strokePathsKey = strokePaths.join("\0");
  const viewBoxKey = `${String(viewBox.x)},${String(viewBox.y)},${String(viewBox.width)},${String(viewBox.height)}`;

  // biome-ignore lint/correctness/useExhaustiveDependencies: keyed by content string so identical recreated arrays do not reset practice state
  const canonicalStrokes = useMemo(() => prepareCanonicalStrokes(strokePaths), [strokePathsKey]);
  // biome-ignore lint/correctness/useExhaustiveDependencies: keyed by numeric viewBox tuple
  const stableViewBox = useMemo<WritingViewBox>(
    () => ({ x: viewBox.x, y: viewBox.y, width: viewBox.width, height: viewBox.height }),
    [viewBoxKey],
  );

  const [session, setSession] = useState<WritingSessionState>(() =>
    createWritingSessionState(canonicalStrokes, { viewBox: stableViewBox }),
  );
  const [rejectedStroke, setRejectedStroke] = useState<RejectedStrokeState | null>(null);

  const sessionRef = useRef<WritingSessionState>(session);
  const evaluatorRef = useRef(evaluator);
  const autoGhostRef = useRef(autoGhostAfterMisses);
  const flashMsRef = useRef(normalizeFlashMs(rejectedFlashMs));
  const onStrokeEvaluatedRef = useRef(onStrokeEvaluated);
  const onCompleteRef = useRef(onComplete);
  const rejectTimerRef = useRef<TimerHandle | null>(null);
  const rejectAttemptRef = useRef(0);
  const mountedConfigKeyRef = useRef(`${strokePathsKey}\x1f${viewBoxKey}`);

  useLayoutEffect(() => {
    sessionRef.current = session;
    evaluatorRef.current = evaluator;
    autoGhostRef.current = autoGhostAfterMisses;
    flashMsRef.current = normalizeFlashMs(rejectedFlashMs);
    onStrokeEvaluatedRef.current = onStrokeEvaluated;
    onCompleteRef.current = onComplete;
  }, [session, evaluator, autoGhostAfterMisses, rejectedFlashMs, onStrokeEvaluated, onComplete]);

  const clearRejectTimer = useCallback(() => {
    if (rejectTimerRef.current !== null) {
      timerHost.clearTimeout(rejectTimerRef.current);
      rejectTimerRef.current = null;
    }
  }, []);

  useEffect(() => {
    return () => {
      clearRejectTimer();
    };
  }, [clearRejectTimer]);

  const applyAction = useCallback((action: WritingSessionAction): WritingSessionState => {
    const prev = sessionRef.current;
    const next = writingSessionReducer(prev, action, {
      evaluator: evaluatorRef.current,
      autoGhostAfterMisses: autoGhostRef.current,
    });
    if (next !== prev) {
      sessionRef.current = next;
      setSession(next);
    }
    return next;
  }, []);

  const configKey = `${strokePathsKey}\x1f${viewBoxKey}`;
  useEffect(() => {
    if (mountedConfigKeyRef.current === configKey) {
      return;
    }
    mountedConfigKeyRef.current = configKey;
    clearRejectTimer();
    setRejectedStroke(null);
    applyAction({
      type: "RESET_CHARACTER",
      canonicalStrokes,
      viewBox: stableViewBox,
    });
  }, [configKey, canonicalStrokes, stableViewBox, applyAction, clearRejectTimer]);

  const beginStroke = useCallback(
    (point: StrokePoint) => {
      clearRejectTimer();
      setRejectedStroke(null);
      applyAction({ type: "BEGIN_STROKE", point });
    },
    [applyAction, clearRejectTimer],
  );

  const appendPoint = useCallback(
    (point: StrokePoint) => {
      applyAction({ type: "APPEND_POINTS", points: [point] });
    },
    [applyAction],
  );

  const appendPoints = useCallback(
    (points: readonly StrokePoint[]) => {
      applyAction({ type: "APPEND_POINTS", points });
    },
    [applyAction],
  );

  const endStroke = useCallback(() => {
    const prev = sessionRef.current;
    if (!prev.isDrawing) {
      return;
    }
    const evaluatedIndex = prev.currentStrokeIndex;
    const next = applyAction({
      type: "END_STROKE",
      evaluator: evaluatorRef.current,
    });
    const evaluation = next.lastEvaluation;
    if (!evaluation || next === prev) {
      return;
    }

    clearRejectTimer();
    if (evaluation.accepted) {
      setRejectedStroke(null);
      onStrokeEvaluatedRef.current?.(evaluation, evaluatedIndex);
      if (next.status === "completed") {
        onCompleteRef.current?.({
          totalStrokes: next.canonicalStrokes.length,
          totalMisses: next.totalMisses,
          hintsUsed: next.hintsUsed,
        });
      }
      return;
    }

    const rejectedPoints = next.lastRejectedPoints;
    const duration = flashMsRef.current;
    if (rejectedPoints && rejectedPoints.length > 0 && duration > 0) {
      rejectAttemptRef.current += 1;
      setRejectedStroke({
        points: rejectedPoints,
        evaluation,
        attemptId: rejectAttemptRef.current,
      });
      rejectTimerRef.current = timerHost.setTimeout(() => {
        rejectTimerRef.current = null;
        setRejectedStroke(null);
      }, duration);
    } else {
      setRejectedStroke(null);
    }
    onStrokeEvaluatedRef.current?.(evaluation, evaluatedIndex);
  }, [applyAction, clearRejectTimer]);

  const cancelStroke = useCallback(() => {
    applyAction({ type: "CANCEL_STROKE" });
  }, [applyAction]);

  const clear = useCallback(() => {
    clearRejectTimer();
    setRejectedStroke(null);
    applyAction({ type: "CLEAR" });
  }, [applyAction, clearRejectTimer]);

  const undo = useCallback(() => {
    clearRejectTimer();
    setRejectedStroke(null);
    applyAction({ type: "UNDO" });
  }, [applyAction, clearRejectTimer]);

  const requestHint = useCallback(() => {
    applyAction({ type: "REQUEST_HINT" });
  }, [applyAction]);

  const dismissHint = useCallback(() => {
    applyAction({ type: "DISMISS_HINT" });
  }, [applyAction]);

  const activeHintStroke =
    session.activeHintStrokeIndex !== null
      ? (session.canonicalStrokes[session.activeHintStrokeIndex] ?? null)
      : null;

  return {
    viewBox: session.viewBox,
    canonicalStrokes: session.canonicalStrokes,
    acceptedStrokes: session.acceptedStrokes,
    activePoints: session.activePoints,
    rejectedStroke,
    activeHintStroke,
    activeHintStrokeIndex: session.activeHintStrokeIndex,
    status: session.status,
    isDrawing: session.isDrawing,
    isCompleted: session.status === "completed",
    currentStrokeIndex: session.currentStrokeIndex,
    totalStrokes: session.canonicalStrokes.length,
    missesOnCurrentStroke: session.missesOnCurrentStroke,
    totalMisses: session.totalMisses,
    hintsUsed: session.hintsUsed,
    lastEvaluation: session.lastEvaluation,
    canUndo: session.acceptedStrokes.length > 0,
    canClear:
      session.acceptedStrokes.length > 0 ||
      session.isDrawing ||
      session.totalMisses > 0 ||
      session.hintsUsed > 0,
    beginStroke,
    appendPoint,
    appendPoints,
    endStroke,
    cancelStroke,
    clear,
    undo,
    requestHint,
    dismissHint,
  };
}
