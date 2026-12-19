import { describe, expect, it } from "vitest";
import {
  createGeometricStrokeEvaluator,
  GEOMETRIC_SCORER_PRESETS,
  type GeometricScorerPreset,
} from "./geometricEvaluator.js";
import { prepareCanonicalStrokes } from "./svgPath.js";
import { KANJIVG_VIEWBOX, type StrokePoint, type WritingViewBox } from "./types.js";

const KANJIVG_PATHS = {
  一: [
    "M11,54.25c3.19,0.62,6.25,0.75,9.73,0.5c20.64-1.5,50.39-5.12,68.58-5.24c3.6-0.02,5.77,0.24,7.57,0.49",
  ],
  人: [
    "M54.5,20c0.37,2.12,0.23,4.03-0.22,6.27C51.68,39.48,38.25,72.25,16.5,87.25",
    "M46,54.25c6.12,6,25.51,22.24,35.52,29.72c3.66,2.73,6.94,4.64,11.48,5.53",
  ],
  木: [
    "M19.5,39.86c2.45,0.57,5.23,0.8,8.04,0.57C40.75,39.38,63,36.5,79.78,36.15c2.8-0.06,4.54,0.1,7.34,0.5",
    "M51.75,10.5c1.19,1.19,2,3,2,5c0,8.65,0,55.15-0.14,74.75c-0.03,4.19-0.07,7.15-0.11,8.25",
    "M50.75,39.5c0,1.12-0.61,2.44-1.42,3.95C41.75,57.5,26.7,73.93,15.75,80.25",
    "M54.5,39c4.62,6,23,25.75,31.76,34.61c2.27,2.29,4.61,4.39,7.49,5.64",
  ],
  永: [
    "M45.5,13.25c5.12,2.4,8.62,5.75,10.75,9",
    "M31.75,37.25c1.88,0.75,4.12,1,6.07,0.55c3.62-0.83,9.41-2.51,13.04-3.35c3-0.7,5.16,0.8,5.16,4.05c0,14.5-0.26,45.45-0.26,50c0,12-7.02,2.84-8.52,1.7",
    "M14.25,58.68c1.75,0.45,3.46,0.3,5-0.02c2.5-0.53,12.84-3.54,15.34-4.49c2.5-0.95,4.65,0.77,3.75,2.85C33.5,68.25,25.75,79.75,16,86.37",
    "M81.22,36.52c-0.1,1.11-0.78,2.03-1.52,2.7c-4.83,4.38-13.96,9.73-21.46,11.92",
    "M58,52.74c9.88,9.52,20.02,18.85,29.07,24.84c2.01,1.33,4.05,2.66,6.43,3.56",
  ],
  水: [
    "M52.77,15.08c1.08,1.08,1.67,2.49,1.76,5.52c0.4,14.55-0.26,62.16-0.26,67.12c0,9.78-7.52,0.03-9.02-1.22",
    "M17.5,45.75c1.75,0.62,3.73,0.43,5.25,0C25.88,44.88,36.09,41,38.59,40s4.47,1.24,3.75,3.5C39,54,28.25,69,19,74.75",
    "M81.22,27.5c-0.22,1.25-0.72,2.25-1.52,2.97c-5.64,5.1-12.45,9.78-22.45,13.78",
    "M57,46c8.82,10.73,19.23,21.46,28.42,27.42c2.16,1.4,4.52,3,7.08,3.58",
  ],
  海: [
    "M20.38,14.75c3.31,1.47,8.54,6.05,9.37,8.34",
    "M14.75,39.5c3.79,1.15,9.8,4.72,10.75,6.5",
    "M13.75,89.21C16,90,17.06,89.57,18,87.95c2.75-4.7,5.5-10.45,8-16.45",
    "M53,11c0.12,1.68-0.19,3.03-0.83,4.57C49.7,21.44,43.05,31.26,37.75,37",
    "M51.13,24.03c0.94,0.29,3.67,0.41,4.6,0.29c7.65-0.94,18.52-3.07,26.02-4.84c1.51-0.36,3.5-0.36,4.29-0.21",
    "M48.96,36.12C50,37,50.5,38.25,49.75,42.25C47.86,52.35,42.98,67.88,40,73c-1.75,3-0.5,4.43,1.5,4.5c14.75,0.5,31.22,2.68,44.24,10c2.04,1.15,3.97,2.39,5.76,3.75",
    "M50.78,37.57c6.97-0.07,24.47-2.7,30.7-3.57c2.51-0.35,3.96,0.99,3.79,3.12C84,52.75,77.33,84.33,73.95,92.43c-2.95,7.07-6.12,0.35-7.12-0.77",
    "M64.75,39.75c0.88,0.88,1.22,2.74,1,4c-1.5,8.5-5.5,25.75-8.25,33.75",
    "M30.63,58.98c1.85,0.45,5.24,0.61,7.09,0.45c16.91-1.43,37.36-3.68,55.69-4.15c3.08-0.08,4.93,0.21,6.47,0.44",
  ],
} as const;

function translate(points: readonly StrokePoint[], dx: number, dy: number): StrokePoint[] {
  return points.map((pt) => ({ x: pt.x + dx, y: pt.y + dy }));
}

function scaleAroundCentroid(points: readonly StrokePoint[], factor: number): StrokePoint[] {
  const cx = points.reduce((acc, p) => acc + p.x, 0) / points.length;
  const cy = points.reduce((acc, p) => acc + p.y, 0) / points.length;
  return points.map((pt) => ({
    x: cx + (pt.x - cx) * factor,
    y: cy + (pt.y - cy) * factor,
  }));
}

function scalePoints(points: readonly StrokePoint[], factor: number): StrokePoint[] {
  return points.map((pt) => ({ x: pt.x * factor, y: pt.y * factor }));
}

function zigzagBetween(start: StrokePoint, end: StrokePoint, amplitude: number): StrokePoint[] {
  const pts: StrokePoint[] = [];
  const dx = end.x - start.x;
  const dy = end.y - start.y;
  const len = Math.hypot(dx, dy) || 1;
  const nx = -dy / len;
  const ny = dx / len;
  const steps = 16;
  for (let i = 0; i <= steps; i++) {
    const t = i / steps;
    const wave = i === 0 || i === steps ? 0 : (i % 2 === 0 ? -1 : 1) * amplitude;
    pts.push({
      x: start.x + dx * t + nx * wave,
      y: start.y + dy * t + ny * wave,
    });
  }
  return pts;
}

describe("createGeometricStrokeEvaluator", () => {
  const evaluator = createGeometricStrokeEvaluator("balanced");

  it("accepts exact canonical strokes across 一, 人, 木, 永, 水, 海", () => {
    for (const [kanji, paths] of Object.entries(KANJIVG_PATHS)) {
      const strokes = prepareCanonicalStrokes(paths);
      const acceptedDrawn: StrokePoint[][] = [];
      const acceptedCanonical = [];
      for (const target of strokes) {
        const result = evaluator.evaluate(target.points, target, {
          viewBox: KANJIVG_VIEWBOX,
          acceptedDrawnStrokes: acceptedDrawn,
          acceptedCanonicalStrokes: acceptedCanonical,
        });
        expect(result.accepted, `${kanji} stroke ${target.index}`).toBe(true);
        expect(result.score).toBeGreaterThan(0.95);
        expect(result.reason).toBeUndefined();
        acceptedDrawn.push([...target.points]);
        acceptedCanonical.push(target);
      }
    }
  });

  it("rejects reversed strokes with wrong_direction", () => {
    const [ichi] = prepareCanonicalStrokes(KANJIVG_PATHS.一);
    expect(ichi).toBeDefined();
    if (!ichi) return;

    const reversed = [...ichi.points].reverse();
    const result = evaluator.evaluate(reversed, ichi);
    expect(result.accepted).toBe(false);
    expect(result.reason).toBe("wrong_direction");
  });

  it("rejects wrong stroke order on 木 (vertical stroke drawn for horizontal target)", () => {
    const strokes = prepareCanonicalStrokes(KANJIVG_PATHS.木);
    const horizontal = strokes[0];
    const vertical = strokes[1];
    expect(horizontal && vertical).toBeTruthy();
    if (!horizontal || !vertical) return;

    const result = evaluator.evaluate(vertical.points, horizontal);
    expect(result.accepted).toBe(false);
    expect(result.reason).toBe("wrong_direction");
  });

  it("rejects tiny accidental taps with too_short and degenerate/NaN inputs cleanly", () => {
    const [ichi] = prepareCanonicalStrokes(KANJIVG_PATHS.一);
    const [kaiDot] = prepareCanonicalStrokes(KANJIVG_PATHS.海);
    expect(ichi && kaiDot).toBeTruthy();
    if (!ichi || !kaiDot) return;

    const tinyTap = [
      { x: 11, y: 54.25 },
      { x: 12.5, y: 54.25 },
    ];
    expect(evaluator.evaluate(tinyTap, ichi).reason).toBe("too_short");

    // Microscopic tap on a dot target is still rejected.
    const dotTap = [
      { x: 20.38, y: 14.75 },
      { x: 21.2, y: 14.9 },
    ];
    expect(evaluator.evaluate(dotTap, kaiDot).reason).toBe("too_short");

    expect(evaluator.evaluate([], ichi).reason).toBe("too_short");
    expect(evaluator.evaluate([{ x: 11, y: 54.25 }], ichi).reason).toBe("too_short");
    expect(
      evaluator.evaluate(
        [
          { x: Number.NaN, y: 10 },
          { x: 50, y: 50 },
        ],
        ichi,
      ).reason,
    ).toBe("too_short");
    expect(
      evaluator.evaluate(ichi.points, ichi, {
        viewBox: { x: 0, y: 0, width: 0, height: 109 },
      }).reason,
    ).toBe("too_short");
  });

  it("relaxes direction and shape checks for short canonical dots (< 0.08 * diag)", () => {
    // Real KanjiVG short dot from 鬱 (stroke 19, ~6 KanjiVG units long).
    const [dot] = prepareCanonicalStrokes(["M33.78,47.58c1.41,0.79,3.63,3.24,3.99,4.47"]);
    expect(dot).toBeDefined();
    if (!dot) return;

    const diag = Math.hypot(KANJIVG_VIEWBOX.width, KANJIVG_VIEWBOX.height);
    expect(dot.length).toBeLessThan(0.08 * diag);

    // Drawn in reverse direction at the dot's position is still tolerated.
    const reversedDot = [...dot.points].reverse();
    expect(evaluator.evaluate(reversedDot, dot).accepted).toBe(true);

    // Drawn at the opposite corner of the canvas is still rejected as wrong_position.
    const misplacedDot = translate(dot.points, 55, 55);
    const misplaced = evaluator.evaluate(misplacedDot, dot);
    expect(misplaced.accepted).toBe(false);
    expect(misplaced.reason).toBe("wrong_position");
  });

  it("uses bounded relative-translation offset from prior accepted strokes", () => {
    const strokes = prepareCanonicalStrokes(KANJIVG_PATHS.木);
    const [s1, s2] = strokes;
    expect(s1 && s2).toBeTruthy();
    if (!s1 || !s2) return;

    // Shift stroke 2 by +38 units right (> maxEndpointDistanceRatio = 0.22 * 154.15 ≈ 33.9).
    const shiftedS2 = translate(s2.points, 38, 0);

    // Without prior context it fails wrong_position.
    const withoutContext = evaluator.evaluate(shiftedS2, s2);
    expect(withoutContext.accepted).toBe(false);
    expect(withoutContext.reason).toBe("wrong_position");

    // With prior stroke 1 consistently shifted by +20 units, the bounded offset absorbs the drift.
    const withContext = evaluator.evaluate(shiftedS2, s2, {
      acceptedDrawnStrokes: [translate(s1.points, 20, 0)],
      acceptedCanonicalStrokes: [s1],
    });
    expect(withContext.accepted).toBe(true);

    // An extreme shift (+80 units) exceeds the bounded offset cap and is still rejected.
    const wayOff = evaluator.evaluate(translate(s2.points, 80, 0), s2, {
      acceptedDrawnStrokes: [translate(s1.points, 80, 0)],
      acceptedCanonicalStrokes: [s1],
    });
    expect(wayOff.accepted).toBe(false);
    expect(wayOff.reason).toBe("wrong_position");
  });

  it("rejects wild shapes sharing the right endpoints", () => {
    const [ichi] = prepareCanonicalStrokes(KANJIVG_PATHS.一);
    expect(ichi).toBeDefined();
    if (!ichi) return;

    const start = ichi.points[0] as StrokePoint;
    const end = ichi.points[ichi.points.length - 1] as StrokePoint;

    // Huge arc peaking well away from the target keeps start→end correct and can fail shape or direction.
    const bowed: StrokePoint[] = [];
    for (let i = 0; i <= 24; i++) {
      const t = i / 24;
      bowed.push({
        x: start.x + (end.x - start.x) * t,
        y: start.y + (end.y - start.y) * t - Math.sin(t * Math.PI) * 38,
      });
    }
    const bowedResult = evaluator.evaluate(bowed, ichi);
    expect(bowedResult.accepted).toBe(false);
    expect(bowedResult.reason).toBe("wrong_shape");

    // Extreme zigzag between the correct endpoints is rejected too.
    const zigzag = zigzagBetween(start, end, 28);
    expect(evaluator.evaluate(zigzag, ichi).accepted).toBe(false);
  });

  it("is strictly invariant to viewBox scale and origin offset (109×109 vs 1000×1000)", () => {
    const scale = 1000 / 109;
    const originX = 120;
    const originY = -45;
    const largeViewBox: WritingViewBox = {
      x: originX,
      y: originY,
      width: 1000,
      height: 1000,
    };

    const strokesSmall = prepareCanonicalStrokes(KANJIVG_PATHS.水);
    for (const smallTarget of strokesSmall) {
      const largeTarget = {
        ...smallTarget,
        points: translate(scalePoints(smallTarget.points, scale), originX, originY),
        length: smallTarget.length * scale,
      };

      const variants: StrokePoint[][] = [
        translate(smallTarget.points, 6, -4),
        scaleAroundCentroid(smallTarget.points, 0.8),
        [...smallTarget.points].reverse(),
        translate(smallTarget.points, 45, 0),
      ];

      for (const drawnSmall of variants) {
        const drawnLarge = translate(scalePoints(drawnSmall, scale), originX, originY);
        const evalSmall = evaluator.evaluate(drawnSmall, smallTarget, {
          viewBox: KANJIVG_VIEWBOX,
        });
        const evalLarge = evaluator.evaluate(drawnLarge, largeTarget, {
          viewBox: largeViewBox,
        });
        expect(evalLarge.accepted).toBe(evalSmall.accepted);
        expect(evalLarge.reason).toBe(evalSmall.reason);
        expect(evalLarge.score).toBeCloseTo(evalSmall.score, 6);
        expect(evalLarge.metrics?.directionScore).toBeCloseTo(
          evalSmall.metrics?.directionScore ?? 0,
          6,
        );
        expect(evalLarge.metrics?.positionScore).toBeCloseTo(
          evalSmall.metrics?.positionScore ?? 0,
          6,
        );
        expect(evalLarge.metrics?.shapeScore).toBeCloseTo(evalSmall.metrics?.shapeScore ?? 0, 6);
      }
    }
  });

  it("maintains strictness ordering lenient >= balanced >= strict", () => {
    const presets: readonly GeometricScorerPreset[] = ["lenient", "balanced", "strict"];
    const evaluators = Object.fromEntries(
      presets.map((p) => [p, createGeometricStrokeEvaluator(p)]),
    ) as Record<GeometricScorerPreset, ReturnType<typeof createGeometricStrokeEvaluator>>;

    // Verify threshold monotonicity directly.
    expect(GEOMETRIC_SCORER_PRESETS.lenient.minAcceptScore).toBeLessThanOrEqual(
      GEOMETRIC_SCORER_PRESETS.balanced.minAcceptScore,
    );
    expect(GEOMETRIC_SCORER_PRESETS.balanced.minAcceptScore).toBeLessThanOrEqual(
      GEOMETRIC_SCORER_PRESETS.strict.minAcceptScore,
    );

    const strokes = prepareCanonicalStrokes(KANJIVG_PATHS.木);
    const s1 = strokes[0];
    const s3 = strokes[2];
    expect(s1 && s3).toBeTruthy();
    if (!s1 || !s3) return;

    const candidates: Array<{ name: string; target: typeof s1; drawn: StrokePoint[] }> = [
      { name: "exact", target: s1, drawn: [...s1.points] },
      { name: "shifted-10", target: s1, drawn: translate(s1.points, 0, 10) },
      { name: "shifted-25", target: s1, drawn: translate(s1.points, 0, 25) },
      { name: "shifted-38", target: s1, drawn: translate(s1.points, 0, 38) },
      { name: "scaled-0.65", target: s1, drawn: scaleAroundCentroid(s1.points, 0.65) },
      { name: "scaled-0.4", target: s1, drawn: scaleAroundCentroid(s1.points, 0.4) },
      { name: "sweep-shifted", target: s3, drawn: translate(s3.points, 18, 12) },
      { name: "reversed", target: s1, drawn: [...s1.points].reverse() },
    ];

    for (const { name, target, drawn } of candidates) {
      const rLenient = evaluators.lenient.evaluate(drawn, target);
      const rBalanced = evaluators.balanced.evaluate(drawn, target);
      const rStrict = evaluators.strict.evaluate(drawn, target);

      if (rStrict.accepted) {
        expect(rBalanced.accepted, `${name}: strict implies balanced`).toBe(true);
      }
      if (rBalanced.accepted) {
        expect(rLenient.accepted, `${name}: balanced implies lenient`).toBe(true);
      }
      expect(rLenient.score, `${name}: lenient >= balanced score`).toBeGreaterThanOrEqual(
        rBalanced.score - 1e-9,
      );
      expect(rBalanced.score, `${name}: balanced >= strict score`).toBeGreaterThanOrEqual(
        rStrict.score - 1e-9,
      );
    }

    // Custom option overrides merge cleanly over balanced defaults.
    const custom = createGeometricStrokeEvaluator({ maxEndpointDistanceRatio: 0.05 });
    expect(custom.evaluate(translate(s1.points, 0, 12), s1).accepted).toBe(false);
    expect(custom.evaluate(s1.points, s1).accepted).toBe(true);

    // Non-finite sampleCount and invalid/inverted shapeScaleClamp safely fall back / normalize.
    for (const badOpts of [
      { sampleCount: Number.NaN },
      { sampleCount: Number.POSITIVE_INFINITY },
      { shapeScaleClamp: [Number.NaN, 1.4] as const },
      { shapeScaleClamp: [0, 1.4] as const },
      { shapeScaleClamp: [1.4, 0.7] as const },
    ]) {
      const safeEval = createGeometricStrokeEvaluator(badOpts);
      const res = safeEval.evaluate(s1.points, s1);
      expect(res.accepted).toBe(true);
      expect(Number.isFinite(res.score)).toBe(true);
    }
  });
});
