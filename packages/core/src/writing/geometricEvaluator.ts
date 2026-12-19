import { isFiniteStrokePoint, polylineLength, resamplePolyline } from "./svgPath.js";
import {
  type CanonicalStroke,
  KANJIVG_VIEWBOX,
  type StrokeEvaluation,
  type StrokeEvaluationContext,
  type StrokeEvaluationMetrics,
  type StrokeEvaluator,
  type StrokePoint,
  type StrokeRejectionReason,
  type WritingViewBox,
} from "./types.js";

/** Named difficulty presets for {@link createGeometricStrokeEvaluator}. */
export type GeometricScorerPreset = "lenient" | "balanced" | "strict";

/** Tunable thresholds for geometric stroke scoring, normalized to the viewBox diagonal. */
export interface GeometricScorerOptions {
  /** Uniform sample count for direction and shape comparisons. */
  readonly sampleCount: number;
  /** Minimum drawn arc length as a fraction of the viewBox diagonal. */
  readonly minStrokeLengthRatio: number;
  /** Minimum drawn-to-target arc-length ratio for non-dot strokes. */
  readonly minRelativeLengthRatio: number;
  /** Target arc length below this fraction of the viewBox diagonal is treated as a short dot. */
  readonly dotLengthThresholdRatio: number;
  /** Minimum cosine of overall start→end vector angle (`[-1, 1]`). */
  readonly minOverallDirectionCos: number;
  /** Minimum mean cosine of corresponding segment tangents (`[-1, 1]`). */
  readonly minSegmentDirectionCos: number;
  /** Maximum endpoint distance from offset-adjusted target as a fraction of viewBox diagonal. */
  readonly maxEndpointDistanceRatio: number;
  /** Maximum relative-translation offset magnitude learned from prior accepted strokes (fraction of viewBox diagonal). */
  readonly maxRelativeOffsetRatio: number;
  /** Maximum mean pointwise L2 distance on centered, lightly scale-normalized polylines (fraction of viewBox diagonal). */
  readonly maxShapeDistanceRatio: number;
  /** Minimum composite score in `[0, 1]` required for acceptance after hard checks pass. */
  readonly minAcceptScore: number;
  /** `[min, max]` scale factor clamp applied to centered drawn shape before L2 comparison. */
  readonly shapeScaleClamp: readonly [min: number, max: number];
}

/** Built-in scorer presets with monotonically stricter thresholds (`lenient` → `balanced` → `strict`). */
export const GEOMETRIC_SCORER_PRESETS: Readonly<
  Record<GeometricScorerPreset, GeometricScorerOptions>
> = {
  lenient: {
    sampleCount: 32,
    minStrokeLengthRatio: 0.015,
    minRelativeLengthRatio: 0.25,
    dotLengthThresholdRatio: 0.08,
    minOverallDirectionCos: 0.2,
    minSegmentDirectionCos: 0.1,
    maxEndpointDistanceRatio: 0.3,
    maxRelativeOffsetRatio: 0.14,
    maxShapeDistanceRatio: 0.095,
    minAcceptScore: 0.4,
    shapeScaleClamp: [0.6, 1.6],
  },
  balanced: {
    sampleCount: 32,
    minStrokeLengthRatio: 0.025,
    minRelativeLengthRatio: 0.35,
    dotLengthThresholdRatio: 0.08,
    minOverallDirectionCos: 0.4,
    minSegmentDirectionCos: 0.3,
    maxEndpointDistanceRatio: 0.22,
    maxRelativeOffsetRatio: 0.14,
    maxShapeDistanceRatio: 0.06,
    minAcceptScore: 0.55,
    shapeScaleClamp: [0.7, 1.4],
  },
  strict: {
    sampleCount: 32,
    minStrokeLengthRatio: 0.035,
    minRelativeLengthRatio: 0.48,
    dotLengthThresholdRatio: 0.08,
    minOverallDirectionCos: 0.62,
    minSegmentDirectionCos: 0.5,
    maxEndpointDistanceRatio: 0.14,
    maxRelativeOffsetRatio: 0.14,
    maxShapeDistanceRatio: 0.038,
    minAcceptScore: 0.7,
    shapeScaleClamp: [0.8, 1.25],
  },
};

const ZERO_VECTOR_EPSILON = 1e-6;
const POSITION_SCORE_FALLOFF = 0.35;
const SHAPE_SCORE_FALLOFF = 0.15;
const DOT_MIN_SUBSCORE = 0.65;

const WEIGHT_DIRECTION = 0.35;
const WEIGHT_POSITION = 0.35;
const WEIGHT_SHAPE = 0.3;

const EMPTY_METRICS: StrokeEvaluationMetrics = {
  lengthRatio: 0,
  directionScore: 0,
  positionScore: 0,
  shapeScore: 0,
};

function clamp(value: number, min: number, max: number): number {
  return Math.min(max, Math.max(min, value));
}

function clamp01(value: number): number {
  return clamp(value, 0, 1);
}

function resolveOptions(
  optionsOrPreset?: Partial<GeometricScorerOptions> | GeometricScorerPreset,
): GeometricScorerOptions {
  if (optionsOrPreset === undefined) {
    return GEOMETRIC_SCORER_PRESETS.balanced;
  }
  if (typeof optionsOrPreset === "string") {
    return GEOMETRIC_SCORER_PRESETS[optionsOrPreset];
  }
  const base = GEOMETRIC_SCORER_PRESETS.balanced;
  return {
    sampleCount: optionsOrPreset.sampleCount ?? base.sampleCount,
    minStrokeLengthRatio: optionsOrPreset.minStrokeLengthRatio ?? base.minStrokeLengthRatio,
    minRelativeLengthRatio: optionsOrPreset.minRelativeLengthRatio ?? base.minRelativeLengthRatio,
    dotLengthThresholdRatio:
      optionsOrPreset.dotLengthThresholdRatio ?? base.dotLengthThresholdRatio,
    minOverallDirectionCos: optionsOrPreset.minOverallDirectionCos ?? base.minOverallDirectionCos,
    minSegmentDirectionCos: optionsOrPreset.minSegmentDirectionCos ?? base.minSegmentDirectionCos,
    maxEndpointDistanceRatio:
      optionsOrPreset.maxEndpointDistanceRatio ?? base.maxEndpointDistanceRatio,
    maxRelativeOffsetRatio: optionsOrPreset.maxRelativeOffsetRatio ?? base.maxRelativeOffsetRatio,
    maxShapeDistanceRatio: optionsOrPreset.maxShapeDistanceRatio ?? base.maxShapeDistanceRatio,
    minAcceptScore: optionsOrPreset.minAcceptScore ?? base.minAcceptScore,
    shapeScaleClamp: optionsOrPreset.shapeScaleClamp ?? base.shapeScaleClamp,
  };
}

function resolveViewBox(viewBox?: WritingViewBox): WritingViewBox {
  return viewBox ?? KANJIVG_VIEWBOX;
}

function computeCentroid(points: readonly StrokePoint[]): { x: number; y: number } {
  let sumX = 0;
  let sumY = 0;
  for (const pt of points) {
    sumX += pt.x;
    sumY += pt.y;
  }
  const inv = points.length > 0 ? 1 / points.length : 0;
  return { x: sumX * inv, y: sumY * inv };
}

function computeBoundedRelativeOffset(
  acceptedDrawnStrokes: readonly (readonly StrokePoint[])[],
  acceptedCanonicalStrokes: readonly CanonicalStroke[],
  maxOffset: number,
): { x: number; y: number } {
  const pairCount = Math.min(acceptedDrawnStrokes.length, acceptedCanonicalStrokes.length);
  if (pairCount === 0 || maxOffset <= 0) {
    return { x: 0, y: 0 };
  }
  let sumDx = 0;
  let sumDy = 0;
  let validPairs = 0;
  for (let i = 0; i < pairCount; i++) {
    const drawn = acceptedDrawnStrokes[i];
    const canonical = acceptedCanonicalStrokes[i];
    if (!drawn || !canonical || drawn.length < 2 || canonical.points.length < 2) {
      continue;
    }
    if (!drawn.every(isFiniteStrokePoint) || !canonical.points.every(isFiniteStrokePoint)) {
      continue;
    }
    const dc = computeCentroid(drawn);
    const cc = computeCentroid(canonical.points);
    sumDx += dc.x - cc.x;
    sumDy += dc.y - cc.y;
    validPairs++;
  }
  if (validPairs === 0) {
    return { x: 0, y: 0 };
  }
  let dx = sumDx / validPairs;
  let dy = sumDy / validPairs;
  const magnitude = Math.hypot(dx, dy);
  if (magnitude > maxOffset) {
    const scale = maxOffset / magnitude;
    dx *= scale;
    dy *= scale;
  }
  return { x: dx, y: dy };
}

function cosineSimilarity(ax: number, ay: number, bx: number, by: number): number | null {
  const lenA = Math.hypot(ax, ay);
  const lenB = Math.hypot(bx, by);
  if (lenA <= ZERO_VECTOR_EPSILON || lenB <= ZERO_VECTOR_EPSILON) {
    return null;
  }
  return clamp((ax * bx + ay * by) / (lenA * lenB), -1, 1);
}

function computeDirectionMetrics(
  drawn: readonly StrokePoint[],
  target: readonly StrokePoint[],
): { overallCos: number; avgSegmentCos: number; rawScore: number } {
  const dStart = drawn[0] as StrokePoint;
  const dEnd = drawn[drawn.length - 1] as StrokePoint;
  const tStart = target[0] as StrokePoint;
  const tEnd = target[target.length - 1] as StrokePoint;

  const overallCos =
    cosineSimilarity(dEnd.x - dStart.x, dEnd.y - dStart.y, tEnd.x - tStart.x, tEnd.y - tStart.y) ??
    0;

  let segCosSum = 0;
  let segCount = 0;
  const len = Math.min(drawn.length, target.length);
  for (let i = 1; i < len; i++) {
    const d0 = drawn[i - 1] as StrokePoint;
    const d1 = drawn[i] as StrokePoint;
    const t0 = target[i - 1] as StrokePoint;
    const t1 = target[i] as StrokePoint;
    const cos = cosineSimilarity(d1.x - d0.x, d1.y - d0.y, t1.x - t0.x, t1.y - t0.y);
    if (cos !== null) {
      segCosSum += cos;
      segCount++;
    }
  }
  const avgSegmentCos = segCount > 0 ? segCosSum / segCount : 0;
  const rawScore = clamp01(0.5 * overallCos + 0.5 * avgSegmentCos);
  return { overallCos, avgSegmentCos, rawScore };
}

function computeMeanShapeDistance(
  drawn: readonly StrokePoint[],
  target: readonly StrokePoint[],
  scale: number,
): number {
  const count = Math.min(drawn.length, target.length);
  if (count === 0) {
    return Number.POSITIVE_INFINITY;
  }
  const dc = computeCentroid(drawn);
  const tc = computeCentroid(target);
  let sumDist = 0;
  for (let i = 0; i < count; i++) {
    const dp = drawn[i] as StrokePoint;
    const tp = target[i] as StrokePoint;
    const dx = (dp.x - dc.x) * scale - (tp.x - tc.x);
    const dy = (dp.y - dc.y) * scale - (tp.y - tc.y);
    sumDist += Math.hypot(dx, dy);
  }
  return sumDist / count;
}

function reject(
  reason: StrokeRejectionReason,
  score: number,
  metrics: StrokeEvaluationMetrics,
): StrokeEvaluation {
  return { accepted: false, score: clamp01(score), reason, metrics };
}

function weakestReason(
  isDot: boolean,
  directionScore: number,
  positionScore: number,
  shapeScore: number,
): StrokeRejectionReason {
  if (isDot) {
    return "wrong_position";
  }
  if (directionScore <= positionScore && directionScore <= shapeScore) {
    return "wrong_direction";
  }
  if (positionScore <= shapeScore) {
    return "wrong_position";
  }
  return "wrong_shape";
}

function normalizeSampleCount(raw: number): number {
  if (!Number.isFinite(raw)) {
    return GEOMETRIC_SCORER_PRESETS.balanced.sampleCount;
  }
  return Math.max(2, Math.floor(raw));
}

function normalizeScaleClamp(
  clampTuple: readonly [min: number, max: number],
): readonly [min: number, max: number] {
  const [rawMin, rawMax] = clampTuple;
  if (!Number.isFinite(rawMin) || !Number.isFinite(rawMax) || rawMin <= 0 || rawMax <= 0) {
    return GEOMETRIC_SCORER_PRESETS.balanced.shapeScaleClamp;
  }
  return rawMin <= rawMax ? [rawMin, rawMax] : [rawMax, rawMin];
}

/**
 * Creates a pure-TS, viewBox-invariant geometric {@link StrokeEvaluator}.
 *
 * All distance and length thresholds are normalized by `Math.hypot(viewBox.width, viewBox.height)`.
 * Evaluates strokes in four stages:
 * 1. Minimum length and tiny-dot guard (`too_short`), relaxing direction/shape checks for short dots.
 * 2. Direction fidelity via overall start→end cosine and mean segment tangent cosine (`wrong_direction`).
 * 3. Endpoint position fidelity with a bounded relative-translation offset from prior accepted strokes (`wrong_position`).
 * 4. Centered, lightly scale-normalized mean pointwise L2 shape fidelity (`wrong_shape`).
 */
export function createGeometricStrokeEvaluator(
  optionsOrPreset?: Partial<GeometricScorerOptions> | GeometricScorerPreset,
): StrokeEvaluator {
  const options = resolveOptions(optionsOrPreset);
  const sampleCount = normalizeSampleCount(options.sampleCount);
  const [minScaleClamp, maxScaleClamp] = normalizeScaleClamp(options.shapeScaleClamp);

  return {
    evaluate(
      drawn: readonly StrokePoint[],
      target: CanonicalStroke,
      context?: Partial<StrokeEvaluationContext>,
    ): StrokeEvaluation {
      const viewBox = resolveViewBox(context?.viewBox);
      if (
        !Number.isFinite(viewBox.width) ||
        !Number.isFinite(viewBox.height) ||
        viewBox.width <= 0 ||
        viewBox.height <= 0
      ) {
        return reject("too_short", 0, EMPTY_METRICS);
      }
      const diag = Math.hypot(viewBox.width, viewBox.height);
      if (
        drawn.length < 2 ||
        target.points.length < 2 ||
        !Number.isFinite(target.length) ||
        target.length <= 0 ||
        !drawn.every(isFiniteStrokePoint) ||
        !target.points.every(isFiniteStrokePoint)
      ) {
        return reject("too_short", 0, EMPTY_METRICS);
      }

      const drawnLength = polylineLength(drawn);
      const isDot = target.length < options.dotLengthThresholdRatio * diag;
      const lengthRatio = drawnLength / target.length;
      const minAbsLength = options.minStrokeLengthRatio * diag * (isDot ? 0.5 : 1);

      if (drawnLength < minAbsLength || (!isDot && lengthRatio < options.minRelativeLengthRatio)) {
        return reject("too_short", 0, {
          ...EMPTY_METRICS,
          lengthRatio,
        });
      }

      const drawnResampled = resamplePolyline(drawn, sampleCount);
      const targetResampled = resamplePolyline(target.points, sampleCount);

      // 1. Direction fidelity
      const direction = computeDirectionMetrics(drawnResampled, targetResampled);
      const directionScore = isDot
        ? Math.max(DOT_MIN_SUBSCORE, direction.rawScore)
        : direction.rawScore;

      // 2. Position fidelity (bounded relative translation from prior accepted strokes)
      const offset = computeBoundedRelativeOffset(
        context?.acceptedDrawnStrokes ?? [],
        context?.acceptedCanonicalStrokes ?? [],
        options.maxRelativeOffsetRatio * diag,
      );
      const dStart = drawnResampled[0] as StrokePoint;
      const dEnd = drawnResampled[drawnResampled.length - 1] as StrokePoint;
      const tStart = targetResampled[0] as StrokePoint;
      const tEnd = targetResampled[targetResampled.length - 1] as StrokePoint;

      const startDist = Math.hypot(
        dStart.x - (tStart.x + offset.x),
        dStart.y - (tStart.y + offset.y),
      );
      const endDist = Math.hypot(dEnd.x - (tEnd.x + offset.x), dEnd.y - (tEnd.y + offset.y));
      const worstDistRatio = Math.max(startDist, endDist) / diag;
      const positionScore = clamp01(1 - worstDistRatio / POSITION_SCORE_FALLOFF);

      // 3. Shape fidelity (centered & lightly scale-normalized mean pointwise L2 distance)
      const scaleFactor =
        drawnLength > ZERO_VECTOR_EPSILON
          ? clamp(target.length / drawnLength, minScaleClamp, maxScaleClamp)
          : 1;
      const meanShapeDistRatio =
        computeMeanShapeDistance(drawnResampled, targetResampled, scaleFactor) / diag;
      const rawShapeScore = clamp01(1 - meanShapeDistRatio / SHAPE_SCORE_FALLOFF);
      const shapeScore = isDot ? Math.max(DOT_MIN_SUBSCORE, rawShapeScore) : rawShapeScore;

      const metrics: StrokeEvaluationMetrics = {
        lengthRatio,
        directionScore,
        positionScore,
        shapeScore,
      };
      const score = clamp01(
        WEIGHT_DIRECTION * directionScore +
          WEIGHT_POSITION * positionScore +
          WEIGHT_SHAPE * shapeScore,
      );

      // Check direction before position so reversed strokes report the clearer feedback.
      if (
        !isDot &&
        (direction.overallCos < options.minOverallDirectionCos ||
          direction.avgSegmentCos < options.minSegmentDirectionCos)
      ) {
        return reject("wrong_direction", score, metrics);
      }

      if (worstDistRatio > options.maxEndpointDistanceRatio) {
        return reject("wrong_position", score, metrics);
      }

      if (!isDot && meanShapeDistRatio > options.maxShapeDistanceRatio) {
        return reject("wrong_shape", score, metrics);
      }

      if (score < options.minAcceptScore) {
        return reject(
          weakestReason(isDot, directionScore, positionScore, shapeScore),
          score,
          metrics,
        );
      }

      return { accepted: true, score, metrics };
    },
  };
}
