import "@testing-library/jest-dom/vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { useState } from "react";
import { afterEach, describe, expect, it } from "vitest";
import { axe } from "vitest-axe";
import { StrokeRangeSlider } from "./StrokeRangeSlider";

function StrokeRangeHarness() {
  const [min, setMin] = useState<number | undefined>(undefined);
  const [max, setMax] = useState<number | undefined>(undefined);
  return (
    <StrokeRangeSlider
      minBound={1}
      maxBound={30}
      minValue={min}
      maxValue={max}
      minAriaLabel="Minimum strokes"
      maxAriaLabel="Maximum strokes"
      rangeSummary={`${min ?? 1}–${max ?? 30} strokes`}
      onChange={(nextMin, nextMax) => {
        setMin(nextMin);
        setMax(nextMax);
      }}
    />
  );
}

describe("StrokeRangeSlider", () => {
  afterEach(() => {
    cleanup();
  });

  it("updates CSSOM ratio and percentage range variables, clamps crossing bounds, and collapses full bounds to undefined", () => {
    const { container } = render(<StrokeRangeHarness />);
    const trackWrap = container.querySelector(".stroke-range-track-wrap") as HTMLElement;
    const fill = container.querySelector(".stroke-range-fill") as HTMLElement;
    const minInput = screen.getByRole("slider", { name: "Minimum strokes" });
    const maxInput = screen.getByRole("slider", { name: "Maximum strokes" });

    expect(trackWrap.style.getPropertyValue("--range-start-ratio")).toBe("0");
    expect(trackWrap.style.getPropertyValue("--range-end-ratio")).toBe("1");
    expect(trackWrap.style.getPropertyValue("--range-start")).toBe("0%");
    expect(trackWrap.style.getPropertyValue("--range-end")).toBe("100%");
    expect(fill.getAttribute("style")).toBeNull();
    expect(screen.getByText("1–30 strokes")).toBeInTheDocument();

    // Narrow min to 5 and max to 15.
    fireEvent.change(minInput, { target: { value: "5" } });
    fireEvent.change(maxInput, { target: { value: "15" } });
    expect(screen.getByText("5–15 strokes")).toBeInTheDocument();
    expect(trackWrap.style.getPropertyValue("--range-start-ratio")).toBe(String(4 / 29));
    expect(trackWrap.style.getPropertyValue("--range-end-ratio")).toBe(String(14 / 29));
    expect(trackWrap.style.getPropertyValue("--range-start")).toBe(`${(4 / 29) * 100}%`);
    expect(trackWrap.style.getPropertyValue("--range-end")).toBe(`${(14 / 29) * 100}%`);

    // Attempting to drag min past max clamps to 15.
    fireEvent.change(minInput, { target: { value: "22" } });
    expect(screen.getByText("15–15 strokes")).toBeInTheDocument();
    expect(trackWrap.style.getPropertyValue("--range-start-ratio")).toBe(String(14 / 29));
    expect(trackWrap.style.getPropertyValue("--range-end-ratio")).toBe(String(14 / 29));

    // Attempting to drag max below min clamps to 15.
    fireEvent.change(maxInput, { target: { value: "4" } });
    expect(screen.getByText("15–15 strokes")).toBeInTheDocument();

    // Resetting both ends back to minBound/maxBound restores full range.
    fireEvent.change(minInput, { target: { value: "1" } });
    fireEvent.change(maxInput, { target: { value: "30" } });
    expect(screen.getByText("1–30 strokes")).toBeInTheDocument();
    expect(trackWrap.style.getPropertyValue("--range-start-ratio")).toBe("0");
    expect(trackWrap.style.getPropertyValue("--range-end-ratio")).toBe("1");
    expect(trackWrap.style.getPropertyValue("--range-start")).toBe("0%");
    expect(trackWrap.style.getPropertyValue("--range-end")).toBe("100%");
  });

  it("raises min thumb stacking priority when min crosses the range midpoint", () => {
    render(<StrokeRangeHarness />);
    const minInput = screen.getByRole("slider", { name: "Minimum strokes" });
    const maxInput = screen.getByRole("slider", { name: "Maximum strokes" });

    expect(minInput).not.toHaveAttribute("data-priority");

    // Midpoint for [1, 30] is 15.5; at 15 min stays at normal priority.
    fireEvent.change(minInput, { target: { value: "15" } });
    fireEvent.change(maxInput, { target: { value: "15" } });
    expect(minInput).not.toHaveAttribute("data-priority");

    // In the upper half (16 > 15.5), min thumb elevates so colliding handles can still drag left.
    fireEvent.change(maxInput, { target: { value: "16" } });
    fireEvent.change(minInput, { target: { value: "16" } });
    expect(minInput).toHaveAttribute("data-priority", "high");

    // Returning below midpoint restores normal stacking priority.
    fireEvent.change(minInput, { target: { value: "15" } });
    expect(minInput).not.toHaveAttribute("data-priority");
  });

  it("passes vitest-axe", async () => {
    const { container } = render(<StrokeRangeHarness />);
    expect(await axe(container)).toHaveNoViolations();
  });
});
