import { describe, expect, it, vi } from "vitest";
import { createWritingSessionState, writingSessionReducer } from "./session.js";
import { prepareCanonicalStrokes } from "./svgPath.js";
import type { StrokeEvaluator, StrokePoint } from "./types.js";

const TWO_STROKE_PATHS = ["M19.5,39.86L87.12,36.65", "M51.75,10.5L53.5,98.75"] as const;

const acceptAll: StrokeEvaluator = {
  evaluate: () => ({ accepted: true, score: 1 }),
};

const rejectWrongDirection: StrokeEvaluator = {
  evaluate: () => ({ accepted: false, score: 0.1, reason: "wrong_direction" }),
};

describe("writingSessionReducer", () => {
  it("starts idle and advances accepted strokes storing both svgPath and drawnPoints", () => {
    const strokes = prepareCanonicalStrokes(TWO_STROKE_PATHS);
    let state = createWritingSessionState(strokes);
    expect(state.status).toBe("idle");
    expect(state.currentStrokeIndex).toBe(0);
    expect(state.acceptedStrokes).toEqual([]);

    const drawn1: StrokePoint[] = [
      { x: 20, y: 40 },
      { x: 86, y: 37 },
    ];
    state = writingSessionReducer(state, { type: "BEGIN_STROKE", point: drawn1[0] as StrokePoint });
    expect(state.status).toBe("drawing");
    expect(state.isDrawing).toBe(true);

    state = writingSessionReducer(state, {
      type: "APPEND_POINTS",
      points: [drawn1[1] as StrokePoint, { x: Number.NaN, y: 0 }],
    });
    expect(state.activePoints).toEqual(drawn1);

    state = writingSessionReducer(
      state,
      { type: "END_STROKE" },
      { evaluator: acceptAll, autoGhostAfterMisses: 2 },
    );
    expect(state.status).toBe("idle");
    expect(state.isDrawing).toBe(false);
    expect(state.currentStrokeIndex).toBe(1);
    expect(state.activePoints).toEqual([]);
    expect(state.acceptedStrokes).toEqual([
      {
        strokeIndex: 0,
        svgPath: TWO_STROKE_PATHS[0],
        drawnPoints: drawn1,
      },
    ]);
    expect(state.lastEvaluation).toEqual({ accepted: true, score: 1 });
    expect(state.lastRejectedPoints).toBeNull();

    // Complete final stroke.
    state = writingSessionReducer(state, { type: "BEGIN_STROKE", point: { x: 52, y: 11 } });
    state = writingSessionReducer(state, { type: "APPEND_POINTS", points: [{ x: 53, y: 98 }] });
    state = writingSessionReducer(state, { type: "END_STROKE", evaluator: acceptAll });
    expect(state.status).toBe("completed");
    expect(state.currentStrokeIndex).toBe(2);
    expect(state.acceptedStrokes).toHaveLength(2);

    // Extra strokes after completion are ignored.
    const completed = state;
    expect(
      writingSessionReducer(completed, { type: "BEGIN_STROKE", point: { x: 10, y: 10 } }),
    ).toBe(completed);
    expect(writingSessionReducer(completed, { type: "REQUEST_HINT" })).toBe(completed);
  });

  it("tracks misses, auto-reveals ghost hint at threshold, and supports disabling auto-ghost", () => {
    const strokes = prepareCanonicalStrokes(TWO_STROKE_PATHS);
    let state = createWritingSessionState(strokes);

    const drawAndReject = (threshold: number) => {
      state = writingSessionReducer(state, { type: "BEGIN_STROKE", point: { x: 80, y: 40 } });
      state = writingSessionReducer(state, { type: "APPEND_POINTS", points: [{ x: 20, y: 40 }] });
      state = writingSessionReducer(
        state,
        { type: "END_STROKE", evaluator: rejectWrongDirection },
        { autoGhostAfterMisses: threshold },
      );
    };

    drawAndReject(2);
    expect(state.missesOnCurrentStroke).toBe(1);
    expect(state.totalMisses).toBe(1);
    expect(state.activeHintStrokeIndex).toBeNull();
    expect(state.lastEvaluation?.reason).toBe("wrong_direction");
    expect(state.lastRejectedPoints).toEqual([
      { x: 80, y: 40 },
      { x: 20, y: 40 },
    ]);

    drawAndReject(2);
    expect(state.missesOnCurrentStroke).toBe(2);
    expect(state.totalMisses).toBe(2);
    expect(state.activeHintStrokeIndex).toBe(0);

    // Starting a new stroke clears lastRejectedPoints while keeping the hint visible.
    state = writingSessionReducer(state, { type: "BEGIN_STROKE", point: { x: 20, y: 40 } });
    expect(state.lastRejectedPoints).toBeNull();
    expect(state.activeHintStrokeIndex).toBe(0);

    // Accepting clears missesOnCurrentStroke and activeHintStrokeIndex.
    state = writingSessionReducer(state, { type: "END_STROKE", evaluator: acceptAll });
    expect(state.missesOnCurrentStroke).toBe(0);
    expect(state.activeHintStrokeIndex).toBeNull();
    expect(state.totalMisses).toBe(2);

    // Disabling auto-ghost with 0 keeps activeHintStrokeIndex null even after repeated misses.
    drawAndReject(0);
    drawAndReject(0);
    expect(state.missesOnCurrentStroke).toBe(2);
    expect(state.activeHintStrokeIndex).toBeNull();
  });

  it("passes prior accepted drawn and canonical strokes to evaluator context", () => {
    const strokes = prepareCanonicalStrokes(TWO_STROKE_PATHS);
    const evaluate = vi.fn<StrokeEvaluator["evaluate"]>(() => ({ accepted: true, score: 1 }));
    const evaluator: StrokeEvaluator = { evaluate };

    let state = createWritingSessionState(strokes);
    state = writingSessionReducer(state, { type: "BEGIN_STROKE", point: { x: 20, y: 40 } });
    state = writingSessionReducer(state, { type: "APPEND_POINTS", points: [{ x: 86, y: 37 }] });
    state = writingSessionReducer(state, { type: "END_STROKE", evaluator });

    state = writingSessionReducer(state, { type: "BEGIN_STROKE", point: { x: 52, y: 11 } });
    state = writingSessionReducer(state, { type: "APPEND_POINTS", points: [{ x: 53, y: 98 }] });
    state = writingSessionReducer(state, { type: "END_STROKE", evaluator });

    expect(evaluate).toHaveBeenCalledTimes(2);
    expect(evaluate.mock.calls[1]?.[2]).toEqual({
      viewBox: state.viewBox,
      acceptedDrawnStrokes: [
        [
          { x: 20, y: 40 },
          { x: 86, y: 37 },
        ],
      ],
      acceptedCanonicalStrokes: [strokes[0]],
      consecutiveMisses: 0,
    });
  });

  it("supports manual REQUEST_HINT without double-counting and DISMISS_HINT", () => {
    const strokes = prepareCanonicalStrokes(TWO_STROKE_PATHS);
    let state = createWritingSessionState(strokes);

    state = writingSessionReducer(state, { type: "REQUEST_HINT" });
    expect(state.activeHintStrokeIndex).toBe(0);
    expect(state.hintsUsed).toBe(1);

    // Repeating while already visible does not increment hintsUsed again.
    state = writingSessionReducer(state, { type: "REQUEST_HINT" });
    expect(state.hintsUsed).toBe(1);

    state = writingSessionReducer(state, { type: "DISMISS_HINT" });
    expect(state.activeHintStrokeIndex).toBeNull();
    expect(writingSessionReducer(state, { type: "DISMISS_HINT" })).toBe(state);
  });

  it("supports UNDO from in-progress and completed states", () => {
    const strokes = prepareCanonicalStrokes(TWO_STROKE_PATHS);
    let state = createWritingSessionState(strokes);

    // No-op when nothing accepted.
    expect(writingSessionReducer(state, { type: "UNDO" })).toBe(state);

    // Accept both strokes to reach completed state.
    state = writingSessionReducer(state, { type: "BEGIN_STROKE", point: { x: 20, y: 40 } });
    state = writingSessionReducer(state, { type: "END_STROKE", evaluator: acceptAll });
    state = writingSessionReducer(state, { type: "BEGIN_STROKE", point: { x: 52, y: 11 } });
    state = writingSessionReducer(state, { type: "END_STROKE", evaluator: acceptAll });
    expect(state.status).toBe("completed");

    // First undo steps back to stroke 1.
    state = writingSessionReducer(state, { type: "UNDO" });
    expect(state.status).toBe("idle");
    expect(state.currentStrokeIndex).toBe(1);
    expect(state.acceptedStrokes).toHaveLength(1);
    expect(state.lastEvaluation).toBeNull();

    // Second undo steps back to stroke 0.
    state = writingSessionReducer(state, { type: "UNDO" });
    expect(state.currentStrokeIndex).toBe(0);
    expect(state.acceptedStrokes).toEqual([]);
  });

  it("supports CANCEL_STROKE, CLEAR, RESET_CHARACTER, and empty stroke lists", () => {
    const strokes = prepareCanonicalStrokes(TWO_STROKE_PATHS);
    let state = createWritingSessionState(strokes);

    state = writingSessionReducer(state, { type: "BEGIN_STROKE", point: { x: 20, y: 40 } });
    state = writingSessionReducer(state, { type: "CANCEL_STROKE" });
    expect(state.isDrawing).toBe(false);
    expect(state.activePoints).toEqual([]);
    expect(state.status).toBe("idle");

    state = writingSessionReducer(state, { type: "BEGIN_STROKE", point: { x: 20, y: 40 } });
    state = writingSessionReducer(state, { type: "END_STROKE", evaluator: acceptAll });
    state = writingSessionReducer(state, { type: "REQUEST_HINT" });
    state = writingSessionReducer(state, { type: "CLEAR" });
    expect(state.currentStrokeIndex).toBe(0);
    expect(state.acceptedStrokes).toEqual([]);
    expect(state.hintsUsed).toBe(0);
    expect(state.totalMisses).toBe(0);
    expect(state.activeHintStrokeIndex).toBeNull();

    const nextStrokes = prepareCanonicalStrokes(["M10,50L90,50"]);
    const customViewBox = { x: 0, y: 0, width: 200, height: 200 };
    state = writingSessionReducer(state, {
      type: "RESET_CHARACTER",
      canonicalStrokes: nextStrokes,
      viewBox: customViewBox,
    });
    expect(state.canonicalStrokes).toBe(nextStrokes);
    expect(state.viewBox).toEqual(customViewBox);
    expect(state.status).toBe("idle");

    // Empty stroke sequence stays idle and ignores drawing/hint actions.
    const empty = createWritingSessionState([]);
    expect(empty.status).toBe("idle");
    expect(writingSessionReducer(empty, { type: "BEGIN_STROKE", point: { x: 1, y: 1 } })).toBe(
      empty,
    );
    expect(writingSessionReducer(empty, { type: "REQUEST_HINT" })).toBe(empty);
  });

  it("defensively clones input points and ignores non-finite coordinates", () => {
    const strokes = prepareCanonicalStrokes(TWO_STROKE_PATHS);
    const pt = { x: 20, y: 40 };
    let state = createWritingSessionState(strokes);

    expect(
      writingSessionReducer(state, { type: "BEGIN_STROKE", point: { x: Number.NaN, y: 0 } }),
    ).toBe(state);

    state = writingSessionReducer(state, { type: "BEGIN_STROKE", point: pt });
    pt.x = 999;
    expect(state.activePoints[0]).toEqual({ x: 20, y: 40 });
  });
});
