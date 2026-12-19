import type { StrokeEvaluator } from "@momiji/core/writing";
import { act, renderHook } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { useStrokePractice } from "./useStrokePractice.js";

const TWO_STROKE_PATHS: readonly string[] = ["M19.5,39.86L87.12,36.65", "M51.75,10.5L53.5,98.75"];
const OTHER_PATHS: readonly string[] = ["M10,50L95,50"];

const acceptAll: StrokeEvaluator = {
  evaluate: () => ({ accepted: true, score: 1 }),
};

const rejectDirection: StrokeEvaluator = {
  evaluate: () => ({ accepted: false, score: 0.1, reason: "wrong_direction" }),
};

describe("useStrokePractice", () => {
  afterEach(() => {
    vi.useRealTimers();
  });

  it("handles synchronous begin -> append -> end, completion callback, and stable callbacks", () => {
    const onStrokeEvaluated = vi.fn();
    const onComplete = vi.fn();
    const { result, rerender } = renderHook(
      ({ paths }) =>
        useStrokePractice({
          strokePaths: paths,
          evaluator: acceptAll,
          onStrokeEvaluated,
          onComplete,
        }),
      { initialProps: { paths: TWO_STROKE_PATHS } },
    );

    const initialCallbacks = {
      beginStroke: result.current.beginStroke,
      appendPoint: result.current.appendPoint,
      endStroke: result.current.endStroke,
      clear: result.current.clear,
      undo: result.current.undo,
      requestHint: result.current.requestHint,
      dismissHint: result.current.dismissHint,
    };

    expect(result.current.status).toBe("idle");
    expect(result.current.totalStrokes).toBe(2);
    expect(result.current.canUndo).toBe(false);
    expect(result.current.canClear).toBe(false);

    // Synchronous multi-step stroke inside one act block must not see stale activePoints.
    act(() => {
      result.current.beginStroke({ x: 20, y: 40 });
      result.current.appendPoint({ x: 50, y: 38 });
      result.current.appendPoints([{ x: 86, y: 37 }]);
      result.current.endStroke();
    });

    expect(result.current.currentStrokeIndex).toBe(1);
    expect(result.current.acceptedStrokes).toHaveLength(1);
    expect(result.current.acceptedStrokes[0]?.drawnPoints).toEqual([
      { x: 20, y: 40 },
      { x: 50, y: 38 },
      { x: 86, y: 37 },
    ]);
    expect(result.current.canUndo).toBe(true);
    expect(result.current.canClear).toBe(true);
    expect(onStrokeEvaluated).toHaveBeenCalledTimes(1);
    expect(onStrokeEvaluated).toHaveBeenLastCalledWith({ accepted: true, score: 1 }, 0);
    expect(onComplete).not.toHaveBeenCalled();

    // Recreating strokePaths array with identical content must NOT reset session state.
    rerender({ paths: [...TWO_STROKE_PATHS] });
    expect(result.current.currentStrokeIndex).toBe(1);
    expect(result.current.acceptedStrokes).toHaveLength(1);

    // Referential stability of callbacks across renders.
    expect(result.current.beginStroke).toBe(initialCallbacks.beginStroke);
    expect(result.current.appendPoint).toBe(initialCallbacks.appendPoint);
    expect(result.current.endStroke).toBe(initialCallbacks.endStroke);
    expect(result.current.clear).toBe(initialCallbacks.clear);
    expect(result.current.undo).toBe(initialCallbacks.undo);
    expect(result.current.requestHint).toBe(initialCallbacks.requestHint);
    expect(result.current.dismissHint).toBe(initialCallbacks.dismissHint);

    // Finish final stroke.
    act(() => {
      result.current.beginStroke({ x: 52, y: 11 });
      result.current.appendPoint({ x: 53, y: 98 });
      result.current.endStroke();
    });
    expect(result.current.isCompleted).toBe(true);
    expect(result.current.status).toBe("completed");
    expect(onComplete).toHaveBeenCalledTimes(1);
    expect(onComplete).toHaveBeenCalledWith({
      totalStrokes: 2,
      totalMisses: 0,
      hintsUsed: 0,
    });
  });

  it("flashes rejected strokes, auto-ghosts after misses, and clears timers on clear/undo/reset/unmount", () => {
    vi.useFakeTimers();
    const onStrokeEvaluated = vi.fn();

    const { result, rerender, unmount } = renderHook(
      ({ paths, evaluator }) =>
        useStrokePractice({
          strokePaths: paths,
          evaluator,
          autoGhostAfterMisses: 2,
          rejectedFlashMs: 400,
          onStrokeEvaluated,
        }),
      { initialProps: { paths: TWO_STROKE_PATHS, evaluator: rejectDirection } },
    );

    // First miss: rejectedStroke flashes and clears after 400ms.
    act(() => {
      result.current.beginStroke({ x: 80, y: 40 });
      result.current.appendPoint({ x: 20, y: 40 });
      result.current.endStroke();
    });
    expect(result.current.missesOnCurrentStroke).toBe(1);
    expect(result.current.activeHintStroke).toBeNull();
    expect(result.current.rejectedStroke?.attemptId).toBe(1);
    expect(result.current.rejectedStroke?.evaluation.reason).toBe("wrong_direction");
    expect(onStrokeEvaluated).toHaveBeenLastCalledWith(
      { accepted: false, score: 0.1, reason: "wrong_direction" },
      0,
    );

    act(() => {
      vi.advanceTimersByTime(400);
    });
    expect(result.current.rejectedStroke).toBeNull();

    // Second miss: auto-reveals ghost hint stroke and bumps attemptId.
    act(() => {
      result.current.beginStroke({ x: 80, y: 40 });
      result.current.appendPoint({ x: 20, y: 40 });
      result.current.endStroke();
    });
    expect(result.current.missesOnCurrentStroke).toBe(2);
    expect(result.current.activeHintStrokeIndex).toBe(0);
    expect(result.current.activeHintStroke?.path).toBe(TWO_STROKE_PATHS[0]);
    expect(result.current.rejectedStroke?.attemptId).toBe(2);

    // Clear cancels pending flash timer and resets session state.
    act(() => {
      result.current.clear();
    });
    expect(result.current.rejectedStroke).toBeNull();
    expect(result.current.missesOnCurrentStroke).toBe(0);
    expect(result.current.activeHintStroke).toBeNull();
    expect(vi.getTimerCount()).toBe(0);

    // Accept one stroke, then undo it.
    rerender({ paths: TWO_STROKE_PATHS, evaluator: acceptAll });
    act(() => {
      result.current.beginStroke({ x: 20, y: 40 });
      result.current.endStroke();
    });
    expect(result.current.currentStrokeIndex).toBe(1);

    act(() => {
      result.current.undo();
    });
    expect(result.current.currentStrokeIndex).toBe(0);
    expect(result.current.acceptedStrokes).toEqual([]);

    // Trigger a flash timer then change strokePaths to verify reset + timer cleanup.
    rerender({ paths: TWO_STROKE_PATHS, evaluator: rejectDirection });
    act(() => {
      result.current.beginStroke({ x: 80, y: 40 });
      result.current.endStroke();
    });
    expect(vi.getTimerCount()).toBe(1);

    rerender({ paths: OTHER_PATHS, evaluator: rejectDirection });
    expect(result.current.totalStrokes).toBe(1);
    expect(result.current.rejectedStroke).toBeNull();
    expect(vi.getTimerCount()).toBe(0);

    // Trigger a flash timer then unmount to verify cleanup on unmount.
    act(() => {
      result.current.beginStroke({ x: 80, y: 40 });
      result.current.endStroke();
    });
    expect(vi.getTimerCount()).toBe(1);
    unmount();
    expect(vi.getTimerCount()).toBe(0);
  });

  it("supports cancelStroke, manual hint request/dismiss, and zero flash duration", () => {
    vi.useFakeTimers();
    const { result } = renderHook(() =>
      useStrokePractice({
        strokePaths: TWO_STROKE_PATHS,
        evaluator: rejectDirection,
        rejectedFlashMs: 0,
      }),
    );

    act(() => {
      result.current.beginStroke({ x: 20, y: 40 });
      result.current.appendPoint({ x: 30, y: 40 });
      result.current.cancelStroke();
    });
    expect(result.current.isDrawing).toBe(false);
    expect(result.current.activePoints).toEqual([]);
    expect(result.current.missesOnCurrentStroke).toBe(0);

    act(() => {
      result.current.requestHint();
    });
    expect(result.current.hintsUsed).toBe(1);
    expect(result.current.activeHintStroke?.path).toBe(TWO_STROKE_PATHS[0]);

    act(() => {
      result.current.dismissHint();
    });
    expect(result.current.activeHintStroke).toBeNull();

    // With rejectedFlashMs=0, no timer is scheduled and rejectedStroke stays null.
    act(() => {
      result.current.beginStroke({ x: 80, y: 40 });
      result.current.endStroke();
    });
    expect(result.current.rejectedStroke).toBeNull();
    expect(vi.getTimerCount()).toBe(0);
  });

  it("resets session state when viewBox changes even if strokePaths are unchanged", () => {
    const { result, rerender } = renderHook(
      ({ viewBox }) =>
        useStrokePractice({
          strokePaths: TWO_STROKE_PATHS,
          viewBox,
          evaluator: acceptAll,
        }),
      { initialProps: { viewBox: { x: 0, y: 0, width: 109, height: 109 } } },
    );

    act(() => {
      result.current.beginStroke({ x: 20, y: 40 });
      result.current.endStroke();
    });
    expect(result.current.currentStrokeIndex).toBe(1);

    rerender({ viewBox: { x: 0, y: 0, width: 200, height: 200 } });
    expect(result.current.currentStrokeIndex).toBe(0);
    expect(result.current.acceptedStrokes).toEqual([]);
    expect(result.current.viewBox).toEqual({ x: 0, y: 0, width: 200, height: 200 });
  });
});
