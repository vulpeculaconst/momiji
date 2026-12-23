import type { KanjiWritingCardDTO } from "@momiji/core/api";
import type { StrokeEvaluator } from "@momiji/core/writing";
import { act, cleanup, renderHook } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { useStudyWritingCard } from "./useStudyWritingCard.js";

const TWO_STROKES = ["M19.5,39.86L87.12,36.65", "M51.75,10.5L53.5,98.75"];
const OTHER_STROKE = ["M10,50L95,50"];

function makeWritingCard(overrides: Partial<KanjiWritingCardDTO> = {}): KanjiWritingCardDTO {
  return {
    id: "card_w_1",
    cardType: "kanji_writing",
    entryId: "ent_k_1",
    entryKind: "kanji",
    facetKey: "writing",
    status: "pending",
    attemptCount: 0,
    wrongCount: 0,
    lastOutcome: null,
    lastOverridden: false,
    payload: {
      activeLocale: "en",
      resolvedMeaningLocale: "en",
      character: "十",
      meanings: ["ten"],
      readings: [{ reading: "ジュウ", okurigana: "", readingType: "on" }],
      meaningMnemonic: null,
      meaningMnemonicLocale: "en",
      meaningMnemonicSource: "base",
      userMeaningMnemonic: null,
      deckNote: null,
      components: [
        {
          componentId: "cmp_r_1",
          kind: "radical",
          displayName: "one",
          role: "meaning",
          sortOrder: 0,
          character: "一",
        },
      ],
      strokeCount: 2,
      strokePaths: TWO_STROKES,
    },
    ...overrides,
  };
}

function createScriptedEvaluator(results: boolean[]): StrokeEvaluator {
  let cursor = 0;
  return {
    evaluate: () => {
      const ok = results[cursor] ?? true;
      cursor += 1;
      return ok
        ? { accepted: true, score: 1 }
        : { accepted: false, score: 0.1, reason: "wrong_direction" };
    },
  };
}

function drawStroke(
  result: { current: ReturnType<typeof useStudyWritingCard> },
  start = { x: 20, y: 40 },
  end = { x: 86, y: 37 },
) {
  act(() => {
    result.current.beginStroke(start);
    result.current.appendPoint(end);
    result.current.endStroke();
  });
}

describe("useStudyWritingCard", () => {
  afterEach(() => {
    cleanup();
    vi.useRealTimers();
  });

  it("completes unassisted card with correct outcome", () => {
    const onComplete = vi.fn();
    const { result } = renderHook(() =>
      useStudyWritingCard({
        card: makeWritingCard(),
        evaluator: createScriptedEvaluator([true, true]),
        rejectedFlashMs: 0,
        onComplete,
      }),
    );

    expect(result.current.hintSteps).toEqual(["stroke_count", "components", "ghost_stroke"]);
    expect(result.current.hintLevel).toBe(0);
    expect(result.current.assisted).toBe(false);
    expect(result.current.guidePaths).toEqual([]);

    drawStroke(result);
    expect(result.current.currentStrokeIndex).toBe(1);
    expect(onComplete).not.toHaveBeenCalled();

    drawStroke(result);
    expect(result.current.isCompleted).toBe(true);
    expect(onComplete).toHaveBeenCalledWith(
      "correct",
      {
        status: "graded",
        outcome: "correct",
        closeMatch: false,
        normalizedEntries: [],
      },
      { totalStrokes: 2, totalMisses: 0, hintsUsed: 0 },
    );
  });

  it("steps through full hint ladder with components and supports ghost hints on subsequent strokes", () => {
    const onComplete = vi.fn();
    const { result } = renderHook(() =>
      useStudyWritingCard({
        card: makeWritingCard(),
        evaluator: createScriptedEvaluator([true, true]),
        rejectedFlashMs: 0,
        onComplete,
      }),
    );

    // Step 1: stroke count
    act(() => result.current.requestNextHint());
    expect(result.current.hintLevel).toBe(1);
    expect(result.current.showStrokeCountHint).toBe(true);
    expect(result.current.showComponentsHint).toBe(false);
    expect(result.current.isGhostHintVisible).toBe(false);
    expect(result.current.assisted).toBe(true);

    // Step 2: components
    act(() => result.current.requestNextHint());
    expect(result.current.hintLevel).toBe(2);
    expect(result.current.showComponentsHint).toBe(true);
    expect(result.current.isGhostHintVisible).toBe(false);

    // Step 3: ghost stroke on stroke 0
    act(() => result.current.requestNextHint());
    expect(result.current.hintLevel).toBe(3);
    expect(result.current.isGhostHintVisible).toBe(true);
    expect(result.current.activeHintStrokeIndex).toBe(0);
    expect(result.current.guidePaths).toHaveLength(1);
    expect(result.current.startDot).not.toBeNull();

    // Accept stroke 0 -> ghost clears for stroke 1
    drawStroke(result);
    expect(result.current.currentStrokeIndex).toBe(1);
    expect(result.current.isGhostHintVisible).toBe(false);

    // Pressing Hint again at max level reveals ghost for stroke 1 without exceeding totalHintSteps.
    act(() => result.current.requestNextHint());
    expect(result.current.hintLevel).toBe(3);
    expect(result.current.isGhostHintVisible).toBe(true);
    expect(result.current.activeHintStrokeIndex).toBe(1);

    drawStroke(result);
    expect(onComplete).toHaveBeenCalledWith(
      "incorrect",
      {
        status: "graded",
        outcome: "incorrect",
        closeMatch: false,
        normalizedEntries: [],
      },
      { totalStrokes: 2, totalMisses: 0, hintsUsed: 2 },
    );
  });

  it("omits components step when card has no components", () => {
    const base = makeWritingCard();
    const noCompCard: KanjiWritingCardDTO = {
      ...base,
      payload: { ...base.payload, components: [] },
    };
    const { result } = renderHook(() =>
      useStudyWritingCard({
        card: noCompCard,
        evaluator: createScriptedEvaluator([true, true]),
        rejectedFlashMs: 0,
      }),
    );

    expect(result.current.hintSteps).toEqual(["stroke_count", "ghost_stroke"]);
    expect(result.current.totalHintSteps).toBe(2);

    act(() => result.current.requestNextHint());
    expect(result.current.showStrokeCountHint).toBe(true);
    expect(result.current.showComponentsHint).toBe(false);
    expect(result.current.isGhostHintVisible).toBe(false);

    act(() => result.current.requestNextHint());
    expect(result.current.isGhostHintVisible).toBe(true);
    expect(result.current.assisted).toBe(true);
  });

  it("latches assisted on auto-ghost after 2 misses and preserves assisted across undo and clear", () => {
    const onComplete = vi.fn();
    const evaluator = createScriptedEvaluator([false, false, true, true, true]);
    const card = makeWritingCard();
    const { result } = renderHook(() =>
      useStudyWritingCard({
        card,
        // Miss, miss (auto-ghost!), accept stroke 0, then after undo/clear accept strokes 0 & 1.
        evaluator,
        rejectedFlashMs: 0,
        onComplete,
      }),
    );

    // 1 miss: no auto-ghost yet
    drawStroke(result);
    expect(result.current.activeHintStrokeIndex).toBeNull();
    expect(result.current.assisted).toBe(false);

    // 2nd miss: auto-ghost triggers and latches assisted
    drawStroke(result);
    expect(result.current.activeHintStrokeIndex).toBe(0);
    expect(result.current.isGhostHintVisible).toBe(true);
    expect(result.current.assisted).toBe(true);

    // Accept stroke 0, then undo and clear -> assisted MUST remain sticky true
    drawStroke(result);
    expect(result.current.acceptedStrokes).toHaveLength(1);
    act(() => result.current.undo());
    expect(result.current.acceptedStrokes).toHaveLength(0);
    expect(result.current.assisted).toBe(true);

    act(() => result.current.clear());
    expect(result.current.acceptedStrokes).toHaveLength(0);
    expect(result.current.assisted).toBe(true);

    // Complete after clear -> still graded incorrect because assisted stayed true
    drawStroke(result);
    drawStroke(result);
    expect(onComplete).toHaveBeenCalledWith(
      "incorrect",
      {
        status: "graded",
        outcome: "incorrect",
        closeMatch: false,
        normalizedEntries: [],
      },
      { totalStrokes: 2, totalMisses: 0, hintsUsed: 0 },
    );
  });

  it("resets hintLevel, assisted, and strokes on attemptCount change or new card", () => {
    const onComplete = vi.fn();
    const evaluator = createScriptedEvaluator([true, false, false, true, true]);
    const cardA = makeWritingCard({ id: "card_a", attemptCount: 0 });
    const { result, rerender } = renderHook(
      ({ card }) =>
        useStudyWritingCard({
          card,
          evaluator,
          rejectedFlashMs: 0,
          onComplete,
        }),
      { initialProps: { card: cardA } },
    );

    // Trigger manual hint, an accepted stroke, and auto-ghost on stroke 1 on card A
    act(() => result.current.requestNextHint());
    drawStroke(result);
    drawStroke(result);
    drawStroke(result);
    expect(result.current.assisted).toBe(true);
    expect(result.current.hintLevel).toBe(1);
    expect(result.current.activeHintStrokeIndex).toBe(1);
    expect(result.current.acceptedStrokes).toHaveLength(1);

    // Same card id + strokePaths, incremented attemptCount -> resets cleanly
    rerender({ card: makeWritingCard({ id: "card_a", attemptCount: 1 }) });
    expect(result.current.assisted).toBe(false);
    expect(result.current.hintLevel).toBe(0);
    expect(result.current.activeHintStrokeIndex).toBeNull();
    expect(result.current.acceptedStrokes).toHaveLength(0);

    // Switch to a completely different card with different strokePaths
    act(() => result.current.requestNextHint());
    expect(result.current.assisted).toBe(true);
    const cardB = makeWritingCard({
      id: "card_b",
      attemptCount: 0,
      payload: {
        ...cardA.payload,
        character: "一",
        strokeCount: 1,
        strokePaths: OTHER_STROKE,
      },
    });
    rerender({ card: cardB });
    expect(result.current.assisted).toBe(false);
    expect(result.current.hintLevel).toBe(0);
    expect(result.current.totalStrokes).toBe(1);
  });

  it("advances hintLevel and triggers ghost stroke on rapid synchronous requestNextHint calls", () => {
    const { result } = renderHook(() =>
      useStudyWritingCard({
        card: makeWritingCard(),
        evaluator: createScriptedEvaluator([true, true]),
        rejectedFlashMs: 0,
      }),
    );

    act(() => result.current.requestNextHint());
    expect(result.current.hintLevel).toBe(1);
    expect(result.current.isGhostHintVisible).toBe(false);

    act(() => {
      result.current.requestNextHint();
      result.current.requestNextHint();
    });

    expect(result.current.hintLevel).toBe(3);
    expect(result.current.showComponentsHint).toBe(true);
    expect(result.current.isGhostHintVisible).toBe(true);
    expect(result.current.activeHintStrokeIndex).toBe(0);
    expect(result.current.guidePaths).toHaveLength(1);
  });

  it("calls onComplete strictly once when extra strokes are drawn after final stroke", () => {
    const onComplete = vi.fn();
    const { result } = renderHook(() =>
      useStudyWritingCard({
        card: makeWritingCard(),
        evaluator: createScriptedEvaluator([true, true, true]),
        rejectedFlashMs: 0,
        onComplete,
      }),
    );

    act(() => {
      result.current.beginStroke({ x: 20, y: 40 });
      result.current.appendPoint({ x: 86, y: 37 });
      result.current.endStroke();

      result.current.beginStroke({ x: 52, y: 11 });
      result.current.appendPoint({ x: 54, y: 98 });
      result.current.endStroke();

      result.current.beginStroke({ x: 20, y: 40 });
      result.current.appendPoint({ x: 86, y: 37 });
      result.current.endStroke();
    });

    drawStroke(result);

    expect(result.current.isCompleted).toBe(true);
    expect(result.current.acceptedStrokes).toHaveLength(2);
    expect(onComplete).toHaveBeenCalledTimes(1);
  });
});
