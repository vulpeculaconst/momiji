import { describe, expect, it } from "vitest";
import { prepareCanonicalStrokes } from "../writing/svgPath.js";
import { resolveWritingGuideKnobs, WRITING_PRACTICE_PRESETS } from "./writingPresets.js";

const KI_PATHS = [
  "M19.5,39.86L87.12,36.65",
  "M51.75,10.5L53.5,98.75",
  "M50.75,39.5L15.75,80.25",
  "M54.5,39L93.75,79.25",
] as const;

describe("resolveWritingGuideKnobs", () => {
  const strokes = prepareCanonicalStrokes(KI_PATHS);

  it("exposes ordered Try / Guided / Trace presets", () => {
    expect(WRITING_PRACTICE_PRESETS).toEqual(["try", "guided", "trace"]);
  });

  it("resolves try preset for blank, active-hint, and completed states", () => {
    expect(
      resolveWritingGuideKnobs("try", {
        strokes,
        currentStrokeIndex: 0,
        activeHintStroke: null,
        isCompleted: false,
      }),
    ).toEqual({
      guidePaths: [],
      startDot: null,
      isHintRedundant: false,
    });

    const hintStroke = strokes[1];
    expect(hintStroke).toBeDefined();
    if (!hintStroke) return;

    const withHint = resolveWritingGuideKnobs("try", {
      strokes,
      currentStrokeIndex: 1,
      activeHintStroke: hintStroke,
      isCompleted: false,
    });
    expect(withHint.guidePaths).toEqual([{ key: "hint:1", d: hintStroke.path, emphasis: "next" }]);
    expect(withHint.startDot).toEqual({ x: 51.75, y: 10.5 });
    expect(withHint.isHintRedundant).toBe(true);

    expect(
      resolveWritingGuideKnobs("try", {
        strokes,
        currentStrokeIndex: strokes.length,
        activeHintStroke: null,
        isCompleted: true,
      }),
    ).toEqual({
      guidePaths: [],
      startDot: null,
      isHintRedundant: true,
    });
  });

  it("resolves guided preset for first, mid-stroke, and completed states", () => {
    const first = resolveWritingGuideKnobs("guided", {
      strokes,
      currentStrokeIndex: 0,
      activeHintStroke: null,
      isCompleted: false,
    });
    expect(first.guidePaths).toEqual([{ key: "next:0", d: KI_PATHS[0], emphasis: "next" }]);
    expect(first.startDot).toEqual({ x: 19.5, y: 39.86 });
    expect(first.isHintRedundant).toBe(true);

    const mid = resolveWritingGuideKnobs("guided", {
      strokes,
      currentStrokeIndex: 2,
      activeHintStroke: null,
      isCompleted: false,
    });
    expect(mid.guidePaths).toEqual([{ key: "next:2", d: KI_PATHS[2], emphasis: "next" }]);
    expect(mid.startDot).toEqual({ x: 50.75, y: 39.5 });
    expect(mid.isHintRedundant).toBe(true);

    const done = resolveWritingGuideKnobs("guided", {
      strokes,
      currentStrokeIndex: 4,
      activeHintStroke: null,
      isCompleted: true,
    });
    expect(done).toEqual({ guidePaths: [], startDot: null, isHintRedundant: true });
  });

  it("resolves trace preset with next emphasis on current stroke and faint on remaining strokes", () => {
    const first = resolveWritingGuideKnobs("trace", {
      strokes,
      currentStrokeIndex: 0,
      activeHintStroke: null,
      isCompleted: false,
    });
    expect(first.guidePaths).toEqual([
      { key: "next:0", d: KI_PATHS[0], emphasis: "next" },
      { key: "faint:1", d: KI_PATHS[1], emphasis: "faint" },
      { key: "faint:2", d: KI_PATHS[2], emphasis: "faint" },
      { key: "faint:3", d: KI_PATHS[3], emphasis: "faint" },
    ]);
    expect(first.startDot).toEqual({ x: 19.5, y: 39.86 });
    expect(first.isHintRedundant).toBe(true);

    const last = resolveWritingGuideKnobs("trace", {
      strokes,
      currentStrokeIndex: 3,
      activeHintStroke: null,
      isCompleted: false,
    });
    expect(last.guidePaths).toEqual([{ key: "next:3", d: KI_PATHS[3], emphasis: "next" }]);
    expect(last.startDot).toEqual({ x: 54.5, y: 39 });
    expect(last.isHintRedundant).toBe(true);
  });

  it("handles zero-stroke input cleanly across all presets", () => {
    for (const preset of WRITING_PRACTICE_PRESETS) {
      expect(
        resolveWritingGuideKnobs(preset, {
          strokes: [],
          currentStrokeIndex: 0,
          activeHintStroke: null,
          isCompleted: false,
        }),
      ).toEqual({
        guidePaths: [],
        startDot: null,
        isHintRedundant: true,
      });
    }
  });
});
