import { describe, expect, it } from "vitest";
import {
  isFiniteStrokePoint,
  parseSvgPathToPoints,
  polylineLength,
  prepareCanonicalStrokes,
  resamplePolyline,
} from "./svgPath.js";

const KANJIVG_SAMPLE_PATHS = {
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

describe("parseSvgPathToPoints", () => {
  it("parses all commands (M/m, L/l, H/h, V/v, C/c, S/s, Q/q, T/t, Z/z)", () => {
    const linePts = parseSvgPathToPoints("M10,20 L30,40 l10,-10 H60 h-10 V50 v-5 Z");
    expect(linePts).toEqual([
      { x: 10, y: 20 },
      { x: 30, y: 40 },
      { x: 40, y: 30 },
      { x: 60, y: 30 },
      { x: 50, y: 30 },
      { x: 50, y: 50 },
      { x: 50, y: 45 },
      { x: 10, y: 20 },
    ]);

    const cubicSmooth = parseSvgPathToPoints("M0,0 C10,20 20,20 30,0 S50,-20 60,0", {
      curveSegments: 4,
    });
    expect(cubicSmooth[0]).toEqual({ x: 0, y: 0 });
    expect(cubicSmooth[4]).toEqual({ x: 30, y: 0 });
    expect(cubicSmooth[cubicSmooth.length - 1]).toEqual({ x: 60, y: 0 });
    // Reflected first control point for S is (40, -20), creating a symmetric S-wave.
    expect(cubicSmooth[2]?.y ?? 0).toBeGreaterThan(0);
    expect(cubicSmooth[6]?.y ?? 0).toBeLessThan(0);

    const quadSmooth = parseSvgPathToPoints("M0,0 Q10,20 20,0 T40,0 t20,0", {
      curveSegments: 4,
    });
    expect(quadSmooth[0]).toEqual({ x: 0, y: 0 });
    expect(quadSmooth[4]).toEqual({ x: 20, y: 0 });
    expect(quadSmooth[8]).toEqual({ x: 40, y: 0 });
    expect(quadSmooth[quadSmooth.length - 1]).toEqual({ x: 60, y: 0 });
    expect(quadSmooth[2]?.y ?? 0).toBeCloseTo(10, 6);
    expect(quadSmooth[6]?.y ?? 0).toBeCloseTo(-10, 6);
    expect(quadSmooth[10]?.y ?? 0).toBeCloseTo(10, 6);
  });

  it("handles S/s and T/t without a preceding curve command", () => {
    const pts = parseSvgPathToPoints("M0,0 S10,10 20,0 T40,0", { curveSegments: 2 });
    expect(pts[0]).toEqual({ x: 0, y: 0 });
    expect(pts[pts.length - 1]).toEqual({ x: 40, y: 0 });
    expect(pts.every(isFiniteStrokePoint)).toBe(true);
  });

  it("supports implicit repeated commands, scientific notation, and compact separators", () => {
    const compact = parseSvgPathToPoints("M12.5-3.4.5 10");
    expect(compact).toEqual([
      { x: 12.5, y: -3.4 },
      { x: 0.5, y: 10 },
    ]);

    const commaRepeat = parseSvgPathToPoints("M10,20,30,40,50,60");
    expect(commaRepeat).toEqual([
      { x: 10, y: 20 },
      { x: 30, y: 40 },
      { x: 50, y: 60 },
    ]);

    const relMoveImplicitLine = parseSvgPathToPoints("m10,10 5,5 5,0");
    expect(relMoveImplicitLine).toEqual([
      { x: 10, y: 10 },
      { x: 15, y: 15 },
      { x: 20, y: 15 },
    ]);

    const sci = parseSvgPathToPoints("M1.5e1,2.5E+1l1e-1-2e0");
    expect(sci).toHaveLength(2);
    expect(sci[0]).toEqual({ x: 15, y: 25 });
    expect(sci[1]?.x).toBeCloseTo(15.1, 6);
    expect(sci[1]?.y).toBeCloseTo(23, 6);
  });

  it("handles real KanjiVG paths for 一, 人, 木, 永, 水, 海", () => {
    for (const [kanji, paths] of Object.entries(KANJIVG_SAMPLE_PATHS)) {
      const prepared = prepareCanonicalStrokes(paths);
      expect(prepared.length, `expected all strokes for ${kanji}`).toBe(paths.length);
      for (let i = 0; i < prepared.length; i++) {
        const stroke = prepared[i];
        expect(stroke?.index).toBe(i);
        expect(stroke?.points.length).toBe(32);
        expect(stroke?.length ?? 0).toBeGreaterThan(0);
        expect(stroke?.points.every(isFiniteStrokePoint)).toBe(true);
      }
    }
  });

  it("returns empty arrays for empty, non-move, or malformed paths", () => {
    expect(parseSvgPathToPoints("")).toEqual([]);
    expect(parseSvgPathToPoints("   ")).toEqual([]);
    expect(parseSvgPathToPoints("L10,10")).toEqual([]);
    expect(parseSvgPathToPoints("M10")).toEqual([]);
    expect(parseSvgPathToPoints("M10,,20")).toEqual([]);
    expect(parseSvgPathToPoints("M10,20,L30,40")).toEqual([]);
    expect(parseSvgPathToPoints("M1e999,20")).toEqual([]);
    expect(parseSvgPathToPoints("M10,20e")).toEqual([]);
    expect(parseSvgPathToPoints("M10,10;alert(1)")).toEqual([]);
  });
});

describe("polylineLength & resamplePolyline", () => {
  it("computes exact Euclidean length and handles degenerate inputs", () => {
    expect(polylineLength([])).toBe(0);
    expect(polylineLength([{ x: 1, y: 2 }])).toBe(0);
    expect(
      polylineLength([
        { x: 0, y: 0 },
        { x: 3, y: 4 },
        { x: 3, y: 14 },
      ]),
    ).toBeCloseTo(15, 6);
    expect(
      polylineLength([
        { x: 0, y: 0 },
        { x: Number.NaN, y: 5 },
      ]),
    ).toBe(0);
  });

  it("resamples uniformly by arc length and preserves exact endpoints and pressure", () => {
    const line = [
      { x: 0, y: 0, pressure: 0.2 },
      { x: 10, y: 0, pressure: 0.4 },
      { x: 100, y: 0, pressure: 1.0 },
    ];
    const sampled = resamplePolyline(line, 5);
    expect(sampled).toHaveLength(5);
    expect(sampled[0]).toEqual({ x: 0, y: 0, pressure: 0.2 });
    expect(sampled[1]?.x).toBeCloseTo(25, 6);
    expect(sampled[2]?.x).toBeCloseTo(50, 6);
    expect(sampled[3]?.x).toBeCloseTo(75, 6);
    expect(sampled[4]).toEqual({ x: 100, y: 0, pressure: 1.0 });
  });

  it("handles single-point, zero-length, empty, and non-finite inputs", () => {
    expect(resamplePolyline([], 5)).toEqual([]);
    expect(resamplePolyline([{ x: 1, y: 2 }], 0)).toEqual([]);
    expect(resamplePolyline([{ x: 1, y: 2 }], Number.NaN)).toEqual([]);
    expect(
      resamplePolyline(
        [
          { x: 1, y: 2 },
          { x: Number.POSITIVE_INFINITY, y: 3 },
        ],
        4,
      ),
    ).toEqual([]);
    expect(resamplePolyline([{ x: 5, y: 6 }], 1)).toEqual([{ x: 5, y: 6 }]);
    expect(resamplePolyline([{ x: 5, y: 6 }], 3)).toEqual([
      { x: 5, y: 6 },
      { x: 5, y: 6 },
      { x: 5, y: 6 },
    ]);
  });

  it("prepareCanonicalStrokes skips empty or malformed entries and keeps sequential indices", () => {
    const prepared = prepareCanonicalStrokes(["  ", "M10,10 L50,10", "bad", "M50,10 V60"], {
      sampleCount: 16,
    });
    expect(prepared).toHaveLength(2);
    expect(prepared[0]?.index).toBe(0);
    expect(prepared[0]?.points).toHaveLength(16);
    expect(prepared[1]?.index).toBe(1);
    expect(prepared[1]?.points).toHaveLength(16);
  });
});
