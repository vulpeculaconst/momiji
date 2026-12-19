import { fireEvent, render } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { mapClientPointToViewBox, StrokeCanvas } from "./StrokeCanvas";

class MockPointerEvent extends MouseEvent {
  readonly pointerId: number;
  readonly pointerType: string;
  readonly pressure: number;

  constructor(
    type: string,
    init: MouseEventInit & {
      pointerId?: number;
      pointerType?: string;
      pressure?: number;
    } = {},
  ) {
    super(type, init);
    this.pointerId = init.pointerId ?? 1;
    this.pointerType = init.pointerType ?? "mouse";
    this.pressure = init.pressure ?? 0.5;
  }
}

function mockSvgRect(
  svg: SVGSVGElement,
  rect: { left: number; top: number; width: number; height: number },
) {
  vi.spyOn(svg, "getBoundingClientRect").mockReturnValue({
    x: rect.left,
    y: rect.top,
    left: rect.left,
    top: rect.top,
    right: rect.left + rect.width,
    bottom: rect.top + rect.height,
    width: rect.width,
    height: rect.height,
    toJSON: () => rect,
  } as DOMRect);
}

describe("mapClientPointToViewBox", () => {
  it("maps coordinates accurately with non-square aspect ratio and non-zero viewBox origin", () => {
    const viewBox = { x: -2, y: -2, width: 113, height: 113 };
    const rect = { left: 10, top: 20, width: 400, height: 200 };
    // Center of the rendered 200x200 square inside 400x200 rect is (210, 120).
    const center = mapClientPointToViewBox(210, 120, rect, viewBox);
    expect(center?.x).toBeCloseTo(54.5, 5);
    expect(center?.y).toBeCloseTo(54.5, 5);

    // Pen pressure is forwarded and clamped; mouse omits pressure.
    const pen = mapClientPointToViewBox(210, 120, rect, viewBox, {
      pointerType: "pen",
      pressure: 1.4,
    });
    expect(pen).toEqual({ x: 54.5, y: 54.5, pressure: 1 });

    // Degenerate 0x0 rect returns null.
    expect(
      mapClientPointToViewBox(10, 10, { left: 0, top: 0, width: 0, height: 0 }, viewBox),
    ).toBeNull();
  });
});

describe("StrokeCanvas", () => {
  beforeEach(() => {
    vi.stubGlobal("PointerEvent", MockPointerEvent);
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("tracks a single active pointer, ignores secondary/right buttons, and handles cancel", () => {
    const onBeginStroke = vi.fn();
    const onAppendPoint = vi.fn();
    const onEndStroke = vi.fn();
    const onCancelStroke = vi.fn();

    const { container } = render(
      <StrokeCanvas
        aria-label="Writing canvas"
        acceptedStrokes={[]}
        activePoints={[]}
        onBeginStroke={onBeginStroke}
        onAppendPoint={onAppendPoint}
        onEndStroke={onEndStroke}
        onCancelStroke={onCancelStroke}
      />,
    );

    const root = container.firstElementChild as HTMLElement;
    expect(root.getAttribute("aria-label")).toBe("Writing canvas");
    expect(root.getAttribute("role")).toBe("img");
    expect(root.getAttribute("style")).toBeNull();

    const svg = container.querySelector("svg") as SVGSVGElement;
    mockSvgRect(svg, { left: 0, top: 0, width: 109, height: 109 });

    // Non-primary mouse button is ignored.
    fireEvent.pointerDown(svg, {
      pointerId: 1,
      pointerType: "mouse",
      button: 2,
      clientX: 10,
      clientY: 10,
    });
    expect(onBeginStroke).not.toHaveBeenCalled();

    // Primary pointer starts stroke.
    fireEvent.pointerDown(svg, {
      pointerId: 1,
      pointerType: "touch",
      button: 0,
      clientX: 20,
      clientY: 30,
    });
    expect(onBeginStroke).toHaveBeenCalledTimes(1);
    expect(onBeginStroke).toHaveBeenLastCalledWith({ x: 20, y: 30 });

    // Secondary palm/multi-touch pointer is ignored.
    fireEvent.pointerDown(svg, {
      pointerId: 2,
      pointerType: "touch",
      button: 0,
      clientX: 80,
      clientY: 80,
    });
    fireEvent.pointerMove(svg, { pointerId: 2, pointerType: "touch", clientX: 85, clientY: 85 });
    fireEvent.pointerUp(svg, { pointerId: 2, pointerType: "touch", clientX: 85, clientY: 85 });
    expect(onBeginStroke).toHaveBeenCalledTimes(1);
    expect(onAppendPoint).not.toHaveBeenCalled();
    expect(onEndStroke).not.toHaveBeenCalled();

    // Active pointer appends and completes cleanly.
    fireEvent.pointerMove(svg, { pointerId: 1, pointerType: "touch", clientX: 50, clientY: 30 });
    fireEvent.pointerUp(svg, { pointerId: 1, pointerType: "touch", clientX: 50, clientY: 30 });
    expect(onAppendPoint).toHaveBeenCalledWith({ x: 50, y: 30 });
    expect(onEndStroke).toHaveBeenCalledTimes(1);

    // Pointer cancel triggers onCancelStroke.
    fireEvent.pointerDown(svg, {
      pointerId: 3,
      pointerType: "touch",
      button: 0,
      clientX: 15,
      clientY: 15,
    });
    fireEvent.pointerCancel(svg, { pointerId: 3, pointerType: "touch" });
    expect(onCancelStroke).toHaveBeenCalledTimes(1);

    // Lost pointer capture releases the active pointer without wedging subsequent strokes.
    fireEvent.pointerDown(svg, {
      pointerId: 4,
      pointerType: "touch",
      button: 0,
      clientX: 18,
      clientY: 18,
    });
    fireEvent(svg, new MockPointerEvent("lostpointercapture", { pointerId: 4, bubbles: true }));
    expect(onCancelStroke).toHaveBeenCalledTimes(2);

    fireEvent.pointerDown(svg, {
      pointerId: 5,
      pointerType: "touch",
      button: 0,
      clientX: 25,
      clientY: 25,
    });
    expect(onBeginStroke).toHaveBeenCalledTimes(4);
  });

  it("renders guide paths, start dot, snapped vs freehand accepted strokes, and rejected stroke", () => {
    const sampleStroke = {
      key: "s0",
      svgPath: "M10,50L90,50",
      drawnPoints: [
        { x: 10, y: 50 },
        { x: 50, y: 48 },
        { x: 90, y: 50 },
      ],
    };

    const { container, rerender } = render(
      <StrokeCanvas
        acceptedStrokes={[sampleStroke]}
        snapAcceptedStrokes
        activePoints={[
          { x: 20, y: 20 },
          { x: 40, y: 20 },
        ]}
        guidePaths={[
          { key: "g0", d: "M10,10L90,10", emphasis: "faint" },
          { key: "g1", d: "M10,30L90,30", emphasis: "next" },
        ]}
        startDot={{ x: 10, y: 30 }}
        rejectedPoints={[
          { x: 80, y: 80 },
          { x: 20, y: 80 },
        ]}
        rejectedAttemptId={1}
      />,
    );

    expect(container.querySelector(".stroke-canvas-grid")).not.toBeNull();
    expect(container.querySelector(".stroke-canvas-guide-faint")).not.toBeNull();
    expect(container.querySelector(".stroke-canvas-guide-next")).not.toBeNull();
    expect(container.querySelector(".stroke-canvas-start-dot")).not.toBeNull();
    expect(container.querySelector(".stroke-canvas-accepted-snapped")?.getAttribute("d")).toBe(
      "M10,50L90,50",
    );
    expect(container.querySelector(".stroke-canvas-accepted-freehand")).toBeNull();
    expect(container.querySelector(".stroke-canvas-active")).not.toBeNull();
    expect(container.querySelector(".stroke-canvas-rejected")).not.toBeNull();

    // Toggling snapAcceptedStrokes renders freehand ink instead of canonical svgPath.
    rerender(
      <StrokeCanvas
        acceptedStrokes={[sampleStroke]}
        snapAcceptedStrokes={false}
        showGrid={false}
        activePoints={[]}
      />,
    );
    expect(container.querySelector(".stroke-canvas-grid")).toBeNull();
    expect(container.querySelector(".stroke-canvas-accepted-snapped")).toBeNull();
    expect(container.querySelector(".stroke-canvas-accepted-freehand")).not.toBeNull();
  });

  it("ignores drawing and cancels an active stroke when disabled", () => {
    const onBeginStroke = vi.fn();
    const onCancelStroke = vi.fn();

    const { container, rerender } = render(
      <StrokeCanvas
        acceptedStrokes={[]}
        activePoints={[]}
        onBeginStroke={onBeginStroke}
        onCancelStroke={onCancelStroke}
      />,
    );

    const svg = container.querySelector("svg") as SVGSVGElement;
    mockSvgRect(svg, { left: 0, top: 0, width: 109, height: 109 });

    fireEvent.pointerDown(svg, {
      pointerId: 1,
      pointerType: "mouse",
      button: 0,
      clientX: 20,
      clientY: 20,
    });
    expect(onBeginStroke).toHaveBeenCalledTimes(1);

    rerender(
      <StrokeCanvas
        disabled
        acceptedStrokes={[]}
        activePoints={[]}
        onBeginStroke={onBeginStroke}
        onCancelStroke={onCancelStroke}
      />,
    );
    expect(onCancelStroke).toHaveBeenCalledTimes(1);

    fireEvent.pointerDown(svg, {
      pointerId: 2,
      pointerType: "mouse",
      button: 0,
      clientX: 30,
      clientY: 30,
    });
    expect(onBeginStroke).toHaveBeenCalledTimes(1);
  });
});
