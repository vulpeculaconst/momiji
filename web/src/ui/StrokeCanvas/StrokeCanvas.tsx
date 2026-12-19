import "./StrokeCanvas.css";
import { KANJIVG_VIEWBOX, type StrokePoint, type WritingViewBox } from "@momiji/core/writing";
import {
  type ComponentPropsWithRef,
  type PointerEvent as ReactPointerEvent,
  useEffect,
  useLayoutEffect,
  useMemo,
  useRef,
} from "react";
import { pointsToFreehandPath } from "./freehand";

/** Optional canonical stroke overlay rendered behind active user ink. */
export interface StrokeCanvasGuidePath {
  readonly key: string;
  readonly d: string;
  readonly emphasis?: "faint" | "next";
}

/** Validated stroke passed to {@link StrokeCanvas} with both snapped and raw ink representations. */
export interface StrokeCanvasAcceptedStroke {
  readonly key: string;
  readonly svgPath: string;
  readonly drawnPoints: readonly StrokePoint[];
}

export interface StrokeCanvasProps extends Omit<ComponentPropsWithRef<"div">, "children"> {
  /** Coordinate space shared by guide paths and drawn coordinates. Defaults to `KANJIVG_VIEWBOX`. */
  viewBox?: WritingViewBox;
  /** Optional canonical guide strokes rendered beneath user ink. */
  guidePaths?: readonly StrokeCanvasGuidePath[];
  /** Optional start-point marker rendered for the next expected stroke. */
  startDot?: StrokePoint | null;
  /** Accepted strokes rendered either snapped to `svgPath` or as raw freehand ink. */
  acceptedStrokes: readonly StrokeCanvasAcceptedStroke[];
  /** Render accepted strokes using canonical `svgPath` when `true`, or raw freehand ink when `false`. */
  snapAcceptedStrokes?: boolean;
  /** Points for the currently active in-progress stroke. */
  activePoints: readonly StrokePoint[];
  /** Optional rejected stroke polyline displayed briefly for miss feedback. */
  rejectedPoints?: readonly StrokePoint[] | null;
  /** Counter bumped on each rejection so CSS flash animation replays on consecutive misses. */
  rejectedAttemptId?: number;
  /** Render subtle *genkō yōshi* guide crosshairs scaled to `viewBox`. Defaults to `true`. */
  showGrid?: boolean;
  /** Disable pointer drawing interactions. */
  disabled?: boolean;
  /** Fired on primary pointer down after mapping coordinates into `viewBox`. */
  onBeginStroke?: (point: StrokePoint) => void;
  /** Fired on active pointer move after mapping coordinates into `viewBox`. */
  onAppendPoint?: (point: StrokePoint) => void;
  /** Fired when the active pointer finishes normally. */
  onEndStroke?: () => void;
  /** Fired when the active pointer is cancelled by the OS/browser. */
  onCancelStroke?: () => void;
}

/** Maps client pointer coordinates into SVG `viewBox` space accounting for `xMidYMid meet`. */
export function mapClientPointToViewBox(
  clientX: number,
  clientY: number,
  rect: Pick<DOMRectReadOnly, "left" | "top" | "width" | "height">,
  viewBox: WritingViewBox,
  options?: { readonly pointerType?: string; readonly pressure?: number },
): StrokePoint | null {
  if (
    !Number.isFinite(clientX) ||
    !Number.isFinite(clientY) ||
    !Number.isFinite(rect.width) ||
    !Number.isFinite(rect.height) ||
    rect.width <= 0 ||
    rect.height <= 0 ||
    viewBox.width <= 0 ||
    viewBox.height <= 0
  ) {
    return null;
  }
  const scale = Math.min(rect.width / viewBox.width, rect.height / viewBox.height);
  const renderedWidth = viewBox.width * scale;
  const renderedHeight = viewBox.height * scale;
  const offsetX = (rect.width - renderedWidth) / 2;
  const offsetY = (rect.height - renderedHeight) / 2;

  const x = viewBox.x + (clientX - rect.left - offsetX) / scale;
  const y = viewBox.y + (clientY - rect.top - offsetY) / scale;
  if (!Number.isFinite(x) || !Number.isFinite(y)) {
    return null;
  }

  const rawPressure = options?.pressure;
  if (
    options?.pointerType === "pen" &&
    rawPressure !== undefined &&
    Number.isFinite(rawPressure) &&
    rawPressure > 0
  ) {
    return { x, y, pressure: Math.min(1, rawPressure) };
  }
  return { x, y };
}

function safeSetPointerCapture(target: Element, pointerId: number): void {
  try {
    target.setPointerCapture?.(pointerId);
  } catch {
    // Ignore unsupported synthetic pointer capture calls (e.g. jsdom).
  }
}

function safeReleasePointerCapture(target: Element, pointerId: number): void {
  try {
    if (target.hasPointerCapture?.(pointerId)) {
      target.releasePointerCapture?.(pointerId);
    }
  } catch {
    // Ignore unsupported synthetic pointer capture releases.
  }
}

/**
 * Design-agnostic interactive SVG stroke drawing surface.
 *
 * ```tsx
 * <StrokeCanvas
 *   acceptedStrokes={strokes}
 *   activePoints={activePoints}
 *   onBeginStroke={beginStroke}
 *   onAppendPoint={appendPoint}
 *   onEndStroke={endStroke}
 *   aria-label="Kanji writing canvas"
 * />
 * ```
 */
export function StrokeCanvas({
  viewBox = KANJIVG_VIEWBOX,
  guidePaths,
  startDot = null,
  acceptedStrokes,
  snapAcceptedStrokes = true,
  activePoints,
  rejectedPoints = null,
  rejectedAttemptId,
  showGrid = true,
  disabled = false,
  onBeginStroke,
  onAppendPoint,
  onEndStroke,
  onCancelStroke,
  className,
  ref,
  ...rest
}: StrokeCanvasProps) {
  const activePointerIdRef = useRef<number | null>(null);
  const onCancelStrokeRef = useRef(onCancelStroke);

  useLayoutEffect(() => {
    onCancelStrokeRef.current = onCancelStroke;
  }, [onCancelStroke]);

  useEffect(() => {
    if (disabled && activePointerIdRef.current !== null) {
      activePointerIdRef.current = null;
      onCancelStrokeRef.current?.();
    }
  }, [disabled]);

  const safeViewBoxWidth =
    Number.isFinite(viewBox.width) && viewBox.width > 0 ? viewBox.width : KANJIVG_VIEWBOX.width;
  const unit = safeViewBoxWidth / KANJIVG_VIEWBOX.width;
  const gridStrokeWidth = 1.15 * unit;
  const gridDash = `${2.4 * unit} ${4.2 * unit}`;
  const guideStrokeWidth = 3.8 * unit;
  const snappedStrokeWidth = 3.9 * unit;
  const dotRadius = 3.2 * unit;
  const dotStrokeWidth = 1.2 * unit;
  const padInset = 4 * unit;
  const centerX = viewBox.x + viewBox.width / 2;
  const centerY = viewBox.y + viewBox.height / 2;

  const activeFreehandPath = useMemo(
    () => pointsToFreehandPath(activePoints, viewBox.width),
    [activePoints, viewBox.width],
  );
  const rejectedFreehandPath = useMemo(
    () => (rejectedPoints ? pointsToFreehandPath(rejectedPoints, viewBox.width) : ""),
    [rejectedPoints, viewBox.width],
  );
  const freehandAcceptedPaths = useMemo(() => {
    if (snapAcceptedStrokes) {
      return null;
    }
    return acceptedStrokes.map((stroke) => ({
      key: stroke.key,
      d: pointsToFreehandPath(stroke.drawnPoints, viewBox.width),
    }));
  }, [snapAcceptedStrokes, acceptedStrokes, viewBox.width]);

  const mapEvent = (event: ReactPointerEvent<SVGSVGElement>): StrokePoint | null =>
    mapClientPointToViewBox(
      event.clientX,
      event.clientY,
      event.currentTarget.getBoundingClientRect(),
      viewBox,
      { pointerType: event.pointerType, pressure: event.pressure },
    );

  const handlePointerDown = (event: ReactPointerEvent<SVGSVGElement>) => {
    if (disabled || activePointerIdRef.current !== null) {
      return;
    }
    if (event.pointerType === "mouse" && event.button !== 0) {
      return;
    }
    const point = mapEvent(event);
    if (!point) {
      return;
    }
    activePointerIdRef.current = event.pointerId;
    safeSetPointerCapture(event.currentTarget, event.pointerId);
    onBeginStroke?.(point);
  };

  const handlePointerMove = (event: ReactPointerEvent<SVGSVGElement>) => {
    if (activePointerIdRef.current !== event.pointerId) {
      return;
    }
    const point = mapEvent(event);
    if (!point) {
      return;
    }
    onAppendPoint?.(point);
  };

  const handlePointerUp = (event: ReactPointerEvent<SVGSVGElement>) => {
    if (activePointerIdRef.current !== event.pointerId) {
      return;
    }
    activePointerIdRef.current = null;
    safeReleasePointerCapture(event.currentTarget, event.pointerId);
    onEndStroke?.();
  };

  const handlePointerCancel = (event: ReactPointerEvent<SVGSVGElement>) => {
    if (activePointerIdRef.current !== event.pointerId) {
      return;
    }
    activePointerIdRef.current = null;
    safeReleasePointerCapture(event.currentTarget, event.pointerId);
    onCancelStroke?.();
  };

  const rootClassName = className ? `stroke-canvas ${className}` : "stroke-canvas";
  const viewBoxAttr = `${viewBox.x} ${viewBox.y} ${viewBox.width} ${viewBox.height}`;
  const computedRole =
    rest.role ?? (rest["aria-label"] || rest["aria-labelledby"] ? "img" : undefined);

  return (
    <div
      ref={ref}
      className={rootClassName}
      data-disabled={disabled ? "true" : undefined}
      {...rest}
      role={computedRole}
    >
      <svg
        className="stroke-canvas-svg"
        viewBox={viewBoxAttr}
        preserveAspectRatio="xMidYMid meet"
        aria-hidden="true"
        focusable="false"
        onPointerDown={handlePointerDown}
        onPointerMove={handlePointerMove}
        onPointerUp={handlePointerUp}
        onPointerCancel={handlePointerCancel}
        onLostPointerCapture={handlePointerCancel}
      >
        {showGrid && (
          <g className="stroke-canvas-grid">
            <line
              className="stroke-canvas-grid-line"
              x1={centerX}
              y1={viewBox.y + padInset}
              x2={centerX}
              y2={viewBox.y + viewBox.height - padInset}
              strokeWidth={gridStrokeWidth}
              strokeDasharray={gridDash}
            />
            <line
              className="stroke-canvas-grid-line"
              x1={viewBox.x + padInset}
              y1={centerY}
              x2={viewBox.x + viewBox.width - padInset}
              y2={centerY}
              strokeWidth={gridStrokeWidth}
              strokeDasharray={gridDash}
            />
          </g>
        )}

        {guidePaths?.map((guide) => (
          <path
            key={guide.key}
            className={
              guide.emphasis === "next"
                ? "stroke-canvas-guide stroke-canvas-guide-next"
                : "stroke-canvas-guide stroke-canvas-guide-faint"
            }
            d={guide.d}
            strokeWidth={guideStrokeWidth}
          />
        ))}

        {startDot && (
          <circle
            className="stroke-canvas-start-dot"
            cx={startDot.x}
            cy={startDot.y}
            r={dotRadius}
            strokeWidth={dotStrokeWidth}
          />
        )}

        {snapAcceptedStrokes
          ? acceptedStrokes.map((stroke) => (
              <path
                key={stroke.key}
                className="stroke-canvas-accepted-snapped"
                d={stroke.svgPath}
                strokeWidth={snappedStrokeWidth}
              />
            ))
          : freehandAcceptedPaths?.map((stroke) =>
              stroke.d ? (
                <path key={stroke.key} className="stroke-canvas-accepted-freehand" d={stroke.d} />
              ) : null,
            )}

        {activeFreehandPath && <path className="stroke-canvas-active" d={activeFreehandPath} />}

        {rejectedFreehandPath && (
          <path
            key={rejectedAttemptId ?? "rejected"}
            className="stroke-canvas-rejected"
            d={rejectedFreehandPath}
          />
        )}
      </svg>
    </div>
  );
}
