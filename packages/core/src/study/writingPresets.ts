import type { CanonicalStroke, StrokePoint } from "../writing/types.js";

/** Ordered writing practice assistance presets layered above mode-agnostic `@momiji/core/writing`. */
export const WRITING_PRACTICE_PRESETS = ["try", "guided", "trace"] as const;

/** Named study preset controlling canonical guide visibility during writing practice. */
export type WritingPracticePreset = (typeof WRITING_PRACTICE_PRESETS)[number];

/** Canonical guide stroke descriptor matching `<StrokeCanvas>` input. */
export interface WritingGuidePath {
  readonly key: string;
  readonly d: string;
  readonly emphasis?: "faint" | "next";
}

/** Derived guide overlay and hint-button state produced by {@link resolveWritingGuideKnobs}. */
export interface WritingGuideKnobs {
  readonly guidePaths: readonly WritingGuidePath[];
  readonly startDot: StrokePoint | null;
  /** `true` when requesting a hint would add no new information (guide already visible or completed). */
  readonly isHintRedundant: boolean;
}

/** Session snapshot inputs consumed by {@link resolveWritingGuideKnobs}. */
export interface WritingGuidePresetInput {
  readonly strokes: readonly CanonicalStroke[];
  readonly currentStrokeIndex: number;
  readonly activeHintStroke: CanonicalStroke | null;
  readonly isCompleted: boolean;
}

function getStrokeStartDot(stroke: CanonicalStroke): StrokePoint | null {
  const first = stroke.points[0];
  if (!first) {
    return null;
  }
  return { x: first.x, y: first.y };
}

/**
 * Translates a named study preset (`try` / `guided` / `trace`) into orthogonal guide knobs
 * so `@momiji/core/writing` and `<StrokeCanvas>` remain strictly free of UI mode enums.
 */
export function resolveWritingGuideKnobs(
  preset: WritingPracticePreset,
  input: WritingGuidePresetInput,
): WritingGuideKnobs {
  const { strokes, currentStrokeIndex, activeHintStroke, isCompleted } = input;
  if (isCompleted || strokes.length === 0 || currentStrokeIndex >= strokes.length) {
    return {
      guidePaths: [],
      startDot: null,
      isHintRedundant: true,
    };
  }

  switch (preset) {
    case "try": {
      if (activeHintStroke) {
        return {
          guidePaths: [
            {
              key: `hint:${String(activeHintStroke.index)}`,
              d: activeHintStroke.path,
              emphasis: "next",
            },
          ],
          startDot: getStrokeStartDot(activeHintStroke),
          isHintRedundant: true,
        };
      }
      return {
        guidePaths: [],
        startDot: null,
        isHintRedundant: false,
      };
    }

    case "guided": {
      const current = strokes[currentStrokeIndex];
      if (!current) {
        return { guidePaths: [], startDot: null, isHintRedundant: true };
      }
      return {
        guidePaths: [
          {
            key: `next:${String(current.index)}`,
            d: current.path,
            emphasis: "next",
          },
        ],
        startDot: getStrokeStartDot(current),
        isHintRedundant: true,
      };
    }

    case "trace": {
      const current = strokes[currentStrokeIndex];
      if (!current) {
        return { guidePaths: [], startDot: null, isHintRedundant: true };
      }
      const guidePaths: WritingGuidePath[] = [
        {
          key: `next:${String(current.index)}`,
          d: current.path,
          emphasis: "next",
        },
      ];
      for (let i = currentStrokeIndex + 1; i < strokes.length; i++) {
        const upcoming = strokes[i];
        if (!upcoming) {
          continue;
        }
        guidePaths.push({
          key: `faint:${String(upcoming.index)}`,
          d: upcoming.path,
          emphasis: "faint",
        });
      }
      return {
        guidePaths,
        startDot: getStrokeStartDot(current),
        isHintRedundant: true,
      };
    }
  }
}
