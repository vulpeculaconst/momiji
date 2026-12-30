// @vitest-environment node
import { describe, expect, it } from "vitest";
import { getSvgPathFromStrokeOutline, pointsToFreehandPath } from "./freehand";

describe("freehand", () => {
  it("converts outlines into closed quadratic SVG paths and handles empty input", () => {
    expect(getSvgPathFromStrokeOutline([])).toBe("");
    const path = getSvgPathFromStrokeOutline([
      [0, 0],
      [10, 0],
      [10, 10],
      [0, 10],
    ]);
    expect(path.startsWith("M 0 0 Q")).toBe(true);
    expect(path.endsWith("Z")).toBe(true);
  });

  it("handles 0-point, 1-point, non-finite, and multi-point strokes scaled to viewBoxWidth", () => {
    expect(pointsToFreehandPath([], 109)).toBe("");
    expect(
      pointsToFreehandPath(
        [
          { x: Number.NaN, y: 10 },
          { x: 20, y: Number.POSITIVE_INFINITY },
        ],
        109,
      ),
    ).toBe("");

    // Single-point tap produces a closed circular dot path.
    const dot = pointsToFreehandPath([{ x: 50, y: 50 }], 109);
    expect(dot.startsWith("M ")).toBe(true);
    expect(dot).toContain(" A ");
    expect(dot.endsWith(" Z")).toBe(true);

    // Multi-point stroke produces a smooth closed contour.
    const stroke = pointsToFreehandPath(
      [
        { x: 10, y: 50, pressure: 0.3 },
        { x: 40, y: 48, pressure: 0.7 },
        { x: 80, y: 46, pressure: 0.4 },
      ],
      109,
    );
    expect(stroke.startsWith("M ")).toBe(true);
    expect(stroke).toContain(" Q ");
    expect(stroke.endsWith(" Z")).toBe(true);

    // Scaling viewBoxWidth scales the generated dot radius proportionally (incl. small normalized viewBox).
    const dotUnit = pointsToFreehandPath([{ x: 0.5, y: 0.5 }], 1);
    const dotSmall = pointsToFreehandPath([{ x: 50, y: 50 }], 109);
    const dotLarge = pointsToFreehandPath([{ x: 50, y: 50 }], 1000);
    expect(dotUnit).toContain(" A 0.021 0.021 ");
    expect(dotSmall).not.toBe(dotLarge);
  });
});
