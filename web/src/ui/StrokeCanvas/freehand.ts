import type { StrokePoint } from "@momiji/core/writing";
import getStroke from "perfect-freehand";

const DEFAULT_VIEWBOX_WIDTH = 109;
const DEFAULT_SIZE_RATIO = 0.042;
const DEFAULT_THINNING = 0.45;
const DEFAULT_SMOOTHING = 0.5;
const DEFAULT_STREAMLINE = 0.45;

/** Options controlling freehand ink outline generation. */
export interface FreehandStrokeOptions {
  /** Base stroke diameter in viewBox units. Defaults to `viewBoxWidth * 0.042`. */
  readonly size?: number;
  /** Override automatic pressure simulation detection. */
  readonly simulatePressure?: boolean;
  /** Pressure-based width variation (`[-1, 1]`). Defaults to `0.45`. */
  readonly thinning?: number;
  /** Path smoothing factor (`[0, 1]`). Defaults to `0.5`. */
  readonly smoothing?: number;
  /** Input streamline factor (`[0, 1]`). Defaults to `0.45`. */
  readonly streamline?: number;
}

/** Converts a closed polygon outline returned by `perfect-freehand` into an SVG path `d` string. */
export function getSvgPathFromStrokeOutline(outline: readonly (readonly number[])[]): string {
  const first = outline[0];
  if (outline.length === 0 || !first) {
    return "";
  }
  const f0 = first[0];
  const f1 = first[1];
  if (f0 === undefined || f1 === undefined) {
    return "";
  }
  const d: Array<string | number> = ["M", f0, f1, "Q"];
  for (let i = 0; i < outline.length; i++) {
    const curr = outline[i];
    const next = outline[(i + 1) % outline.length];
    if (
      !curr ||
      !next ||
      curr[0] === undefined ||
      curr[1] === undefined ||
      next[0] === undefined ||
      next[1] === undefined
    ) {
      continue;
    }
    const midX = (curr[0] + next[0]) / 2;
    const midY = (curr[1] + next[1]) / 2;
    d.push(curr[0], curr[1], midX, midY);
  }
  d.push("Z");
  return d.join(" ");
}

function buildDotPath(x: number, y: number, radius: number): string {
  const r = Math.max(1e-6, radius);
  const startX = x - r;
  return `M ${startX} ${y} A ${r} ${r} 0 1 0 ${x + r} ${y} A ${r} ${r} 0 1 0 ${startX} ${y} Z`;
}

/**
 * Converts raw {@link StrokePoint} input into a smooth filled SVG path `d` string
 * scaled to `viewBoxWidth`. Returns `""` when no finite points remain.
 */
export function pointsToFreehandPath(
  points: readonly StrokePoint[],
  viewBoxWidth: number,
  options?: FreehandStrokeOptions,
): string {
  const finitePoints: StrokePoint[] = [];
  for (const pt of points) {
    if (!Number.isFinite(pt.x) || !Number.isFinite(pt.y)) {
      continue;
    }
    if (pt.pressure !== undefined && !Number.isFinite(pt.pressure)) {
      finitePoints.push({ x: pt.x, y: pt.y });
      continue;
    }
    finitePoints.push(pt);
  }

  if (finitePoints.length === 0) {
    return "";
  }

  const safeWidth =
    Number.isFinite(viewBoxWidth) && viewBoxWidth > 0 ? viewBoxWidth : DEFAULT_VIEWBOX_WIDTH;
  const size =
    options?.size !== undefined && Number.isFinite(options.size) && options.size > 0
      ? options.size
      : safeWidth * DEFAULT_SIZE_RATIO;

  const first = finitePoints[0];
  if (finitePoints.length === 1 && first) {
    return buildDotPath(first.x, first.y, size / 2);
  }

  const hasRealPressure = finitePoints.some(
    (pt) => pt.pressure !== undefined && pt.pressure > 0 && pt.pressure !== 0.5,
  );
  const simulatePressure = options?.simulatePressure ?? !hasRealPressure;

  const inputPoints = finitePoints.map((pt) =>
    pt.pressure !== undefined ? [pt.x, pt.y, pt.pressure] : [pt.x, pt.y],
  );

  const outline = getStroke(inputPoints, {
    size,
    thinning: options?.thinning ?? DEFAULT_THINNING,
    smoothing: options?.smoothing ?? DEFAULT_SMOOTHING,
    streamline: options?.streamline ?? DEFAULT_STREAMLINE,
    simulatePressure,
    last: true,
  });

  return getSvgPathFromStrokeOutline(outline);
}
