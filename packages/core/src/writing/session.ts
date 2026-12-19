import { createGeometricStrokeEvaluator } from "./geometricEvaluator.js";
import { isFiniteStrokePoint } from "./svgPath.js";
import {
  type CanonicalStroke,
  KANJIVG_VIEWBOX,
  type StrokeEvaluation,
  type StrokeEvaluator,
  type StrokePoint,
  type WritingViewBox,
} from "./types.js";

const DEFAULT_AUTO_GHOST_AFTER_MISSES = 2;
const DEFAULT_EVALUATOR = createGeometricStrokeEvaluator("balanced");

/** A validated stroke retained with both its canonical SVG path and raw user points. */
export interface AcceptedStroke {
  /** Zero-based index into `canonicalStrokes`. */
  readonly strokeIndex: number;
  /** Canonical SVG path `d` string for snapped rendering. */
  readonly svgPath: string;
  /** Raw drawn points retained so snap-to-canonical can be toggled without losing ink. */
  readonly drawnPoints: readonly StrokePoint[];
}

/** Lifecycle status of an active writing practice session. */
export type WritingSessionStatus = "idle" | "drawing" | "completed";

/** Immutable state snapshot for a single-character writing practice session. */
export interface WritingSessionState {
  readonly canonicalStrokes: readonly CanonicalStroke[];
  readonly viewBox: WritingViewBox;
  readonly currentStrokeIndex: number;
  readonly acceptedStrokes: readonly AcceptedStroke[];
  readonly activePoints: readonly StrokePoint[];
  readonly isDrawing: boolean;
  readonly status: WritingSessionStatus;
  readonly missesOnCurrentStroke: number;
  readonly totalMisses: number;
  readonly hintsUsed: number;
  readonly activeHintStrokeIndex: number | null;
  readonly lastEvaluation: StrokeEvaluation | null;
  readonly lastRejectedPoints: readonly StrokePoint[] | null;
}

/** Options accepted by {@link createWritingSessionState}. */
export interface CreateWritingSessionOptions {
  readonly viewBox?: WritingViewBox;
}

/** Options controlling {@link writingSessionReducer}. */
export interface WritingSessionReducerOptions {
  /** Default evaluator used when `END_STROKE` does not specify one. */
  readonly evaluator?: StrokeEvaluator;
  /**
   * Consecutive misses on the current stroke before auto-revealing its ghost hint.
   * Defaults to `2`. Pass `0` or `Number.POSITIVE_INFINITY` to disable auto-ghosting.
   */
  readonly autoGhostAfterMisses?: number;
}

/** State transitions supported by {@link writingSessionReducer}. */
export type WritingSessionAction =
  | { readonly type: "BEGIN_STROKE"; readonly point: StrokePoint }
  | { readonly type: "APPEND_POINTS"; readonly points: readonly StrokePoint[] }
  | { readonly type: "END_STROKE"; readonly evaluator?: StrokeEvaluator }
  | { readonly type: "CANCEL_STROKE" }
  | { readonly type: "REQUEST_HINT" }
  | { readonly type: "DISMISS_HINT" }
  | { readonly type: "CLEAR" }
  | { readonly type: "UNDO" }
  | {
      readonly type: "RESET_CHARACTER";
      readonly canonicalStrokes: readonly CanonicalStroke[];
      readonly viewBox?: WritingViewBox;
    };

function clonePoint(point: StrokePoint): StrokePoint {
  if (point.pressure !== undefined) {
    return { x: point.x, y: point.y, pressure: point.pressure };
  }
  return { x: point.x, y: point.y };
}

function shouldAutoGhost(nextMisses: number, threshold: number | undefined): boolean {
  const effective = threshold === undefined ? DEFAULT_AUTO_GHOST_AFTER_MISSES : threshold;
  if (!Number.isFinite(effective) || effective <= 0) {
    return false;
  }
  return nextMisses >= effective;
}

/** Creates the initial immutable writing session state for a prepared stroke sequence. */
export function createWritingSessionState(
  canonicalStrokes: readonly CanonicalStroke[],
  options?: CreateWritingSessionOptions,
): WritingSessionState {
  return {
    canonicalStrokes,
    viewBox: options?.viewBox ?? KANJIVG_VIEWBOX,
    currentStrokeIndex: 0,
    acceptedStrokes: [],
    activePoints: [],
    isDrawing: false,
    status: "idle",
    missesOnCurrentStroke: 0,
    totalMisses: 0,
    hintsUsed: 0,
    activeHintStrokeIndex: null,
    lastEvaluation: null,
    lastRejectedPoints: null,
  };
}

/**
 * Pure immutable reducer driving single-character stroke-by-stroke practice.
 * Contains no UI mode enums — behavior is controlled strictly through orthogonal actions and options.
 */
export function writingSessionReducer(
  state: WritingSessionState,
  action: WritingSessionAction,
  options?: WritingSessionReducerOptions,
): WritingSessionState {
  switch (action.type) {
    case "BEGIN_STROKE": {
      if (
        state.status === "completed" ||
        state.currentStrokeIndex >= state.canonicalStrokes.length ||
        !isFiniteStrokePoint(action.point)
      ) {
        return state;
      }
      return {
        ...state,
        isDrawing: true,
        status: "drawing",
        activePoints: [clonePoint(action.point)],
        lastRejectedPoints: null,
      };
    }

    case "APPEND_POINTS": {
      if (!state.isDrawing || action.points.length === 0) {
        return state;
      }
      const validPoints: StrokePoint[] = [];
      for (const point of action.points) {
        if (isFiniteStrokePoint(point)) {
          validPoints.push(clonePoint(point));
        }
      }
      if (validPoints.length === 0) {
        return state;
      }
      return {
        ...state,
        activePoints: [...state.activePoints, ...validPoints],
      };
    }

    case "CANCEL_STROKE": {
      if (!state.isDrawing && state.activePoints.length === 0) {
        return state;
      }
      const isCompleted =
        state.canonicalStrokes.length > 0 &&
        state.currentStrokeIndex >= state.canonicalStrokes.length;
      return {
        ...state,
        isDrawing: false,
        activePoints: [],
        status: isCompleted ? "completed" : "idle",
      };
    }

    case "END_STROKE": {
      if (!state.isDrawing) {
        return state;
      }
      const target = state.canonicalStrokes[state.currentStrokeIndex];
      if (!target) {
        return {
          ...state,
          isDrawing: false,
          activePoints: [],
          status: state.canonicalStrokes.length > 0 ? "completed" : "idle",
        };
      }

      const evaluator = action.evaluator ?? options?.evaluator ?? DEFAULT_EVALUATOR;
      const acceptedDrawnStrokes = state.acceptedStrokes.map((stroke) => stroke.drawnPoints);
      const acceptedCanonicalStrokes: CanonicalStroke[] = [];
      for (const stroke of state.acceptedStrokes) {
        const canonical = state.canonicalStrokes[stroke.strokeIndex];
        if (canonical) {
          acceptedCanonicalStrokes.push(canonical);
        }
      }

      const evaluation = evaluator.evaluate(state.activePoints, target, {
        viewBox: state.viewBox,
        acceptedDrawnStrokes,
        acceptedCanonicalStrokes,
        consecutiveMisses: state.missesOnCurrentStroke,
      });

      if (evaluation.accepted) {
        const nextIndex = state.currentStrokeIndex + 1;
        const accepted: AcceptedStroke = {
          strokeIndex: state.currentStrokeIndex,
          svgPath: target.path,
          drawnPoints: state.activePoints,
        };
        return {
          ...state,
          currentStrokeIndex: nextIndex,
          acceptedStrokes: [...state.acceptedStrokes, accepted],
          activePoints: [],
          isDrawing: false,
          status: nextIndex >= state.canonicalStrokes.length ? "completed" : "idle",
          missesOnCurrentStroke: 0,
          activeHintStrokeIndex: null,
          lastEvaluation: evaluation,
          lastRejectedPoints: null,
        };
      }

      const nextMisses = state.missesOnCurrentStroke + 1;
      const autoGhost = shouldAutoGhost(nextMisses, options?.autoGhostAfterMisses);
      return {
        ...state,
        activePoints: [],
        isDrawing: false,
        status: "idle",
        missesOnCurrentStroke: nextMisses,
        totalMisses: state.totalMisses + 1,
        activeHintStrokeIndex: autoGhost ? state.currentStrokeIndex : state.activeHintStrokeIndex,
        lastEvaluation: evaluation,
        lastRejectedPoints: state.activePoints,
      };
    }

    case "REQUEST_HINT": {
      if (
        state.status === "completed" ||
        state.currentStrokeIndex >= state.canonicalStrokes.length
      ) {
        return state;
      }
      const alreadyVisible = state.activeHintStrokeIndex === state.currentStrokeIndex;
      return {
        ...state,
        activeHintStrokeIndex: state.currentStrokeIndex,
        hintsUsed: alreadyVisible ? state.hintsUsed : state.hintsUsed + 1,
      };
    }

    case "DISMISS_HINT": {
      if (state.activeHintStrokeIndex === null) {
        return state;
      }
      return {
        ...state,
        activeHintStrokeIndex: null,
      };
    }

    case "UNDO": {
      if (state.acceptedStrokes.length === 0) {
        return state;
      }
      const nextAccepted = state.acceptedStrokes.slice(0, -1);
      return {
        ...state,
        currentStrokeIndex: nextAccepted.length,
        acceptedStrokes: nextAccepted,
        activePoints: [],
        isDrawing: false,
        status: "idle",
        missesOnCurrentStroke: 0,
        activeHintStrokeIndex: null,
        lastEvaluation: null,
        lastRejectedPoints: null,
      };
    }

    case "CLEAR": {
      return createWritingSessionState(state.canonicalStrokes, { viewBox: state.viewBox });
    }

    case "RESET_CHARACTER": {
      return createWritingSessionState(action.canonicalStrokes, {
        viewBox: action.viewBox ?? state.viewBox,
      });
    }
  }
}
