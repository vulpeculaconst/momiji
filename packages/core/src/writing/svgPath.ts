import type { CanonicalStroke, StrokePoint } from "./types.js";

const DEFAULT_CURVE_SEGMENTS = 16;
const DEFAULT_SAMPLE_COUNT = 32;
const POINT_EPSILON = 1e-6;

/** Options controlling SVG curve flattening. */
export interface ParseSvgPathOptions {
  /** Number of linear segments emitted per cubic or quadratic Bezier curve. Defaults to `16`. */
  readonly curveSegments?: number;
}

/** Options controlling canonical stroke preparation. */
export interface PrepareCanonicalStrokesOptions extends ParseSvgPathOptions {
  /** Uniform sample count stored on each prepared {@link CanonicalStroke}. Defaults to `32`. */
  readonly sampleCount?: number;
}

/** Returns true when both coordinates are finite numbers (and pressure, if present, is finite). */
export function isFiniteStrokePoint(point: StrokePoint): boolean {
  if (!Number.isFinite(point.x) || !Number.isFinite(point.y)) {
    return false;
  }
  return point.pressure === undefined || Number.isFinite(point.pressure);
}

function skipSvgWhitespace(s: string, pos: number): number {
  let i = pos;
  while (i < s.length) {
    const ch = s[i];
    if (ch === " " || ch === "\t" || ch === "\n" || ch === "\r" || ch === "\f") {
      i++;
    } else {
      break;
    }
  }
  return i;
}

function skipSvgCommaWsp(s: string, pos: number): number {
  let i = skipSvgWhitespace(s, pos);
  if (i < s.length && s[i] === ",") {
    i = skipSvgWhitespace(s, i + 1);
  }
  return i;
}

function isSvgCommand(ch: string | undefined): ch is string {
  if (ch === undefined) {
    return false;
  }
  return "MmLlHhVvCcSsQqTtZz".includes(ch);
}

function scanSvgNumber(s: string, pos: number): { value: number; nextPos: number } | null {
  let i = pos;
  if (i >= s.length) {
    return null;
  }
  if (s[i] === "+" || s[i] === "-") {
    i++;
  }
  let hasDigits = false;
  while (i < s.length) {
    const ch = s[i] ?? "";
    if (ch >= "0" && ch <= "9") {
      hasDigits = true;
      i++;
    } else {
      break;
    }
  }
  if (i < s.length && s[i] === ".") {
    i++;
    while (i < s.length) {
      const ch = s[i] ?? "";
      if (ch >= "0" && ch <= "9") {
        hasDigits = true;
        i++;
      } else {
        break;
      }
    }
  }
  if (!hasDigits) {
    return null;
  }
  if (i < s.length && (s[i] === "e" || s[i] === "E")) {
    let expPos = i + 1;
    if (expPos < s.length && (s[expPos] === "+" || s[expPos] === "-")) {
      expPos++;
    }
    let hasExpDigits = false;
    while (expPos < s.length) {
      const ch = s[expPos] ?? "";
      if (ch >= "0" && ch <= "9") {
        hasExpDigits = true;
        expPos++;
      } else {
        break;
      }
    }
    if (!hasExpDigits) {
      return null;
    }
    i = expPos;
  }
  const value = Number.parseFloat(s.slice(pos, i));
  if (!Number.isFinite(value)) {
    return null;
  }
  return { value, nextPos: i };
}

function canReadAnotherNumber(s: string, pos: number): boolean {
  const ch = s[pos];
  if (ch === undefined) {
    return false;
  }
  return (ch >= "0" && ch <= "9") || ch === "+" || ch === "-" || ch === ".";
}

function appendPoint(points: StrokePoint[], x: number, y: number): void {
  const prev = points[points.length - 1];
  if (prev && Math.hypot(x - prev.x, y - prev.y) <= POINT_EPSILON) {
    return;
  }
  points.push({ x, y });
}

function appendCubicBezier(
  points: StrokePoint[],
  x0: number,
  y0: number,
  x1: number,
  y1: number,
  x2: number,
  y2: number,
  x3: number,
  y3: number,
  segments: number,
): void {
  for (let step = 1; step <= segments; step++) {
    const t = step / segments;
    const u = 1 - t;
    const u2 = u * u;
    const t2 = t * t;
    const w0 = u2 * u;
    const w1 = 3 * u2 * t;
    const w2 = 3 * u * t2;
    const w3 = t2 * t;
    const x = w0 * x0 + w1 * x1 + w2 * x2 + w3 * x3;
    const y = w0 * y0 + w1 * y1 + w2 * y2 + w3 * y3;
    appendPoint(points, x, y);
  }
}

function appendQuadraticBezier(
  points: StrokePoint[],
  x0: number,
  y0: number,
  x1: number,
  y1: number,
  x2: number,
  y2: number,
  segments: number,
): void {
  for (let step = 1; step <= segments; step++) {
    const t = step / segments;
    const u = 1 - t;
    const w0 = u * u;
    const w1 = 2 * u * t;
    const w2 = t * t;
    const x = w0 * x0 + w1 * x1 + w2 * x2;
    const y = w0 * y0 + w1 * y1 + w2 * y2;
    appendPoint(points, x, y);
  }
}

function normalizeCurveSegments(raw: number | undefined): number {
  if (raw === undefined || !Number.isFinite(raw)) {
    return DEFAULT_CURVE_SEGMENTS;
  }
  return Math.max(1, Math.floor(raw));
}

function readArgs(
  d: string,
  startPos: number,
  count: number,
  firstAllowedComma: boolean,
): { values: number[]; nextPos: number } | null {
  const values: number[] = [];
  let pos = startPos;
  for (let i = 0; i < count; i++) {
    pos = i === 0 && !firstAllowedComma ? skipSvgWhitespace(d, pos) : skipSvgCommaWsp(d, pos);
    const parsed = scanSvgNumber(d, pos);
    if (!parsed) {
      return null;
    }
    values.push(parsed.value);
    pos = parsed.nextPos;
  }
  return { values, nextPos: pos };
}

/**
 * Parses an SVG path `d` string into a flattened polyline without any DOM dependency.
 *
 * Supports `M/m`, `L/l`, `H/h`, `V/v`, `C/c`, `S/s`, `Q/q`, `T/t`, and `Z/z`,
 * implicit repeated commands, scientific notation, and compact separators (e.g. `12.5-3.4.5`).
 * Returns `[]` for empty, unsupported, or malformed path strings.
 */
export function parseSvgPathToPoints(d: string, options?: ParseSvgPathOptions): StrokePoint[] {
  const curveSegments = normalizeCurveSegments(options?.curveSegments);
  const points: StrokePoint[] = [];

  let pos = skipSvgWhitespace(d, 0);
  if (pos >= d.length) {
    return [];
  }

  let cmd = "";
  let prevCmd = "";
  let curX = 0;
  let curY = 0;
  let subpathStartX = 0;
  let subpathStartY = 0;
  let lastCubicCtrlX = 0;
  let lastCubicCtrlY = 0;
  let lastQuadCtrlX = 0;
  let lastQuadCtrlY = 0;
  let hasMove = false;
  let isImplicitRepeat = false;

  while (pos < d.length) {
    const ch = d[pos];
    if (isSvgCommand(ch)) {
      cmd = ch;
      pos++;
      isImplicitRepeat = false;
    } else if (
      cmd !== "" &&
      (canReadAnotherNumber(d, pos) ||
        (ch === "," && canReadAnotherNumber(d, skipSvgWhitespace(d, pos + 1))))
    ) {
      isImplicitRepeat = true;
    } else {
      return [];
    }

    if (!hasMove && cmd !== "M" && cmd !== "m") {
      return [];
    }

    const isRelative = cmd === cmd.toLowerCase();

    switch (cmd) {
      case "M":
      case "m": {
        const read = readArgs(d, pos, 2, isImplicitRepeat);
        if (!read) {
          return [];
        }
        const [rawX = 0, rawY = 0] = read.values;
        // Per SVG path spec, an initial relative `m` behaves as absolute `M`.
        const nextX = hasMove && isRelative ? curX + rawX : rawX;
        const nextY = hasMove && isRelative ? curY + rawY : rawY;
        hasMove = true;
        curX = nextX;
        curY = nextY;
        subpathStartX = nextX;
        subpathStartY = nextY;
        appendPoint(points, curX, curY);
        pos = read.nextPos;
        prevCmd = cmd;
        // Subsequent coordinate pairs after M/m are treated as implicit L/l.
        cmd = isRelative ? "l" : "L";
        break;
      }
      case "L":
      case "l": {
        const read = readArgs(d, pos, 2, isImplicitRepeat);
        if (!read) {
          return [];
        }
        const [rawX = 0, rawY = 0] = read.values;
        curX = isRelative ? curX + rawX : rawX;
        curY = isRelative ? curY + rawY : rawY;
        appendPoint(points, curX, curY);
        pos = read.nextPos;
        prevCmd = cmd;
        break;
      }
      case "H":
      case "h": {
        const read = readArgs(d, pos, 1, isImplicitRepeat);
        if (!read) {
          return [];
        }
        const [rawX = 0] = read.values;
        curX = isRelative ? curX + rawX : rawX;
        appendPoint(points, curX, curY);
        pos = read.nextPos;
        prevCmd = cmd;
        break;
      }
      case "V":
      case "v": {
        const read = readArgs(d, pos, 1, isImplicitRepeat);
        if (!read) {
          return [];
        }
        const [rawY = 0] = read.values;
        curY = isRelative ? curY + rawY : rawY;
        appendPoint(points, curX, curY);
        pos = read.nextPos;
        prevCmd = cmd;
        break;
      }
      case "C":
      case "c": {
        const read = readArgs(d, pos, 6, isImplicitRepeat);
        if (!read) {
          return [];
        }
        const [rx1 = 0, ry1 = 0, rx2 = 0, ry2 = 0, rx = 0, ry = 0] = read.values;
        const x1 = isRelative ? curX + rx1 : rx1;
        const y1 = isRelative ? curY + ry1 : ry1;
        const x2 = isRelative ? curX + rx2 : rx2;
        const y2 = isRelative ? curY + ry2 : ry2;
        const x = isRelative ? curX + rx : rx;
        const y = isRelative ? curY + ry : ry;
        appendCubicBezier(points, curX, curY, x1, y1, x2, y2, x, y, curveSegments);
        lastCubicCtrlX = x2;
        lastCubicCtrlY = y2;
        curX = x;
        curY = y;
        pos = read.nextPos;
        prevCmd = cmd;
        break;
      }
      case "S":
      case "s": {
        const read = readArgs(d, pos, 4, isImplicitRepeat);
        if (!read) {
          return [];
        }
        const [rx2 = 0, ry2 = 0, rx = 0, ry = 0] = read.values;
        const hasPrevCubic =
          prevCmd === "C" || prevCmd === "c" || prevCmd === "S" || prevCmd === "s";
        const x1 = hasPrevCubic ? 2 * curX - lastCubicCtrlX : curX;
        const y1 = hasPrevCubic ? 2 * curY - lastCubicCtrlY : curY;
        const x2 = isRelative ? curX + rx2 : rx2;
        const y2 = isRelative ? curY + ry2 : ry2;
        const x = isRelative ? curX + rx : rx;
        const y = isRelative ? curY + ry : ry;
        appendCubicBezier(points, curX, curY, x1, y1, x2, y2, x, y, curveSegments);
        lastCubicCtrlX = x2;
        lastCubicCtrlY = y2;
        curX = x;
        curY = y;
        pos = read.nextPos;
        prevCmd = cmd;
        break;
      }
      case "Q":
      case "q": {
        const read = readArgs(d, pos, 4, isImplicitRepeat);
        if (!read) {
          return [];
        }
        const [rx1 = 0, ry1 = 0, rx = 0, ry = 0] = read.values;
        const x1 = isRelative ? curX + rx1 : rx1;
        const y1 = isRelative ? curY + ry1 : ry1;
        const x = isRelative ? curX + rx : rx;
        const y = isRelative ? curY + ry : ry;
        appendQuadraticBezier(points, curX, curY, x1, y1, x, y, curveSegments);
        lastQuadCtrlX = x1;
        lastQuadCtrlY = y1;
        curX = x;
        curY = y;
        pos = read.nextPos;
        prevCmd = cmd;
        break;
      }
      case "T":
      case "t": {
        const read = readArgs(d, pos, 2, isImplicitRepeat);
        if (!read) {
          return [];
        }
        const [rx = 0, ry = 0] = read.values;
        const hasPrevQuad =
          prevCmd === "Q" || prevCmd === "q" || prevCmd === "T" || prevCmd === "t";
        const x1 = hasPrevQuad ? 2 * curX - lastQuadCtrlX : curX;
        const y1 = hasPrevQuad ? 2 * curY - lastQuadCtrlY : curY;
        const x = isRelative ? curX + rx : rx;
        const y = isRelative ? curY + ry : ry;
        appendQuadraticBezier(points, curX, curY, x1, y1, x, y, curveSegments);
        lastQuadCtrlX = x1;
        lastQuadCtrlY = y1;
        curX = x;
        curY = y;
        pos = read.nextPos;
        prevCmd = cmd;
        break;
      }
      case "Z":
      case "z": {
        curX = subpathStartX;
        curY = subpathStartY;
        appendPoint(points, curX, curY);
        prevCmd = cmd;
        cmd = "";
        break;
      }
      default:
        return [];
    }

    pos = skipSvgWhitespace(d, pos);
    if (cmd !== "" && pos < d.length && d[pos] === ",") {
      const afterComma = skipSvgWhitespace(d, pos + 1);
      if (canReadAnotherNumber(d, afterComma)) {
        // Defer comma consumption to readArgs so implicit repeated parameters stay valid.
      } else {
        return [];
      }
    }
  }

  return points;
}

/**
 * Computes the total Euclidean arc length of a polyline.
 * Returns `0` for fewer than two points or if any point is non-finite.
 */
export function polylineLength(points: readonly StrokePoint[]): number {
  if (points.length < 2) {
    return 0;
  }
  const first = points[0];
  if (!first || !isFiniteStrokePoint(first)) {
    return 0;
  }
  let total = 0;
  for (let i = 1; i < points.length; i++) {
    const prev = points[i - 1];
    const curr = points[i];
    if (!prev || !curr || !isFiniteStrokePoint(curr)) {
      return 0;
    }
    total += Math.hypot(curr.x - prev.x, curr.y - prev.y);
  }
  return total;
}

function clonePoint(point: StrokePoint): StrokePoint {
  if (point.pressure !== undefined) {
    return { x: point.x, y: point.y, pressure: point.pressure };
  }
  return { x: point.x, y: point.y };
}

function interpolatePoint(a: StrokePoint, b: StrokePoint, t: number): StrokePoint {
  const x = a.x + (b.x - a.x) * t;
  const y = a.y + (b.y - a.y) * t;
  if (a.pressure !== undefined && b.pressure !== undefined) {
    return { x, y, pressure: a.pressure + (b.pressure - a.pressure) * t };
  }
  return { x, y };
}

/**
 * Uniformly resamples a polyline by arc length to exactly `sampleCount` points.
 *
 * Returns `[]` for empty input, non-positive `sampleCount`, or non-finite coordinates.
 * For a single-point or zero-length polyline, repeats the first point `sampleCount` times
 * so downstream shape comparisons always receive uniform-length arrays.
 */
export function resamplePolyline(
  points: readonly StrokePoint[],
  sampleCount: number,
): StrokePoint[] {
  if (points.length === 0 || !Number.isFinite(sampleCount)) {
    return [];
  }
  const count = Math.floor(sampleCount);
  if (count <= 0) {
    return [];
  }
  const first = points[0];
  if (!first) {
    return [];
  }
  for (const pt of points) {
    if (!isFiniteStrokePoint(pt)) {
      return [];
    }
  }
  if (count === 1) {
    return [clonePoint(first)];
  }
  const totalLength = polylineLength(points);
  if (points.length === 1 || totalLength <= POINT_EPSILON) {
    return Array.from({ length: count }, () => clonePoint(first));
  }

  const cumulative: number[] = [0];
  for (let i = 1; i < points.length; i++) {
    const prev = points[i - 1] as StrokePoint;
    const curr = points[i] as StrokePoint;
    const prevDist = cumulative[i - 1] ?? 0;
    cumulative.push(prevDist + Math.hypot(curr.x - prev.x, curr.y - prev.y));
  }

  const resampled: StrokePoint[] = [clonePoint(first)];
  let segIndex = 1;
  const stepLength = totalLength / (count - 1);

  for (let i = 1; i < count - 1; i++) {
    const targetDist = i * stepLength;
    while (segIndex < cumulative.length - 1 && (cumulative[segIndex] ?? 0) < targetDist) {
      segIndex++;
    }
    const segStart = cumulative[segIndex - 1] ?? 0;
    const segEnd = cumulative[segIndex] ?? segStart;
    const segLen = segEnd - segStart;
    const p0 = points[segIndex - 1] as StrokePoint;
    const p1 = points[segIndex] as StrokePoint;
    const t = segLen > 0 ? Math.min(1, Math.max(0, (targetDist - segStart) / segLen)) : 0;
    resampled.push(interpolatePoint(p0, p1, t));
  }

  const last = points[points.length - 1] as StrokePoint;
  resampled.push(clonePoint(last));
  return resampled;
}

/**
 * Parses and uniformly resamples an ordered list of canonical SVG stroke paths.
 * Empty or unparseable path entries are skipped; returned `index` values stay sequential
 * and aligned with the returned array.
 */
export function prepareCanonicalStrokes(
  paths: readonly string[],
  options?: PrepareCanonicalStrokesOptions,
): CanonicalStroke[] {
  const sampleCount =
    options?.sampleCount !== undefined && Number.isFinite(options.sampleCount)
      ? Math.max(2, Math.floor(options.sampleCount))
      : DEFAULT_SAMPLE_COUNT;

  const strokes: CanonicalStroke[] = [];
  for (const rawPath of paths) {
    const path = rawPath.trim();
    if (path.length === 0) {
      continue;
    }
    const rawPoints = parseSvgPathToPoints(path, options);
    if (rawPoints.length === 0) {
      continue;
    }
    const length = polylineLength(rawPoints);
    const points = resamplePolyline(rawPoints, sampleCount);
    if (points.length === 0) {
      continue;
    }
    strokes.push({
      index: strokes.length,
      path,
      points,
      length,
    });
  }
  return strokes;
}
