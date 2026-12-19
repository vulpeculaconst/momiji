/** A single 2D coordinate sampled from a user stroke or canonical glyph path. */
export interface StrokePoint {
  readonly x: number;
  readonly y: number;
  /** Optional normalized stylus/pointer pressure in `[0, 1]`. */
  readonly pressure?: number;
}

/** Coordinate space bounds shared by drawn points and canonical stroke paths. */
export interface WritingViewBox {
  readonly x: number;
  readonly y: number;
  readonly width: number;
  readonly height: number;
}

/** Default KanjiVG coordinate space (`0 0 109 109`). */
export const KANJIVG_VIEWBOX: WritingViewBox = {
  x: 0,
  y: 0,
  width: 109,
  height: 109,
};

/** Machine-readable reason explaining why a drawn stroke was rejected. */
export type StrokeRejectionReason =
  "too_short" | "wrong_direction" | "wrong_position" | "wrong_shape";

/** Component metrics returned alongside an evaluation. */
export interface StrokeEvaluationMetrics {
  /** Drawn-to-target arc-length ratio (not clamped to `[0, 1]`). */
  readonly lengthRatio: number;
  /** Combined start→end and segment tangent direction score in `[0, 1]`. */
  readonly directionScore: number;
  /** Offset-adjusted endpoint proximity score in `[0, 1]`. */
  readonly positionScore: number;
  /** Centered, lightly scale-normalized pointwise shape score in `[0, 1]`. */
  readonly shapeScore: number;
}

/** Result returned by a {@link StrokeEvaluator} for a single drawn stroke. */
export type StrokeEvaluation =
  | {
      readonly accepted: true;
      /** Composite score in `[0, 1]` where `1` is an exact match. */
      readonly score: number;
      readonly reason?: undefined;
      readonly metrics?: StrokeEvaluationMetrics;
    }
  | {
      readonly accepted: false;
      /** Composite score in `[0, 1]` where `1` is an exact match. */
      readonly score: number;
      /** Primary reason the stroke was rejected. */
      readonly reason: StrokeRejectionReason;
      readonly metrics?: StrokeEvaluationMetrics;
    };

/** Pre-parsed, uniformly resampled canonical stroke ready for fast evaluation. */
export interface CanonicalStroke {
  /** Zero-based position in the prepared stroke sequence. */
  readonly index: number;
  /** Original trimmed SVG path `d` string. */
  readonly path: string;
  /** Uniformly resampled polyline along the canonical stroke. */
  readonly points: readonly StrokePoint[];
  /** Total arc length of the canonical stroke in viewBox units. */
  readonly length: number;
}

/** Additional context passed to a {@link StrokeEvaluator} during live scoring. */
export interface StrokeEvaluationContext {
  /** Coordinate space of both drawn and canonical points. Defaults to {@link KANJIVG_VIEWBOX}. */
  readonly viewBox: WritingViewBox;
  /** Previously accepted drawn strokes in order, used for bounded relative-offset tolerance. */
  readonly acceptedDrawnStrokes: readonly (readonly StrokePoint[])[];
  /** Canonical strokes corresponding 1:1 to `acceptedDrawnStrokes`. */
  readonly acceptedCanonicalStrokes: readonly CanonicalStroke[];
  /** Number of consecutive rejected attempts on the current target stroke, if tracked. */
  readonly consecutiveMisses?: number;
}

/** Pluggable strategy for validating a single user-drawn stroke against a canonical target. */
export interface StrokeEvaluator {
  evaluate(
    drawn: readonly StrokePoint[],
    target: CanonicalStroke,
    context?: Partial<StrokeEvaluationContext>,
  ): StrokeEvaluation;
}
