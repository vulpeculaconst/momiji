import "@testing-library/jest-dom/vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { useState } from "react";
import { afterEach, describe, expect, it } from "vitest";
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

  it("updates CSSOM range variables, clamps crossing bounds, and collapses full bounds to undefined", () => {
    const { container } = render(<StrokeRangeHarness />);
    const trackWrap = container.querySelector(".stroke-range-track-wrap") as HTMLElement;
    const minInput = screen.getByRole("slider", { name: "Minimum strokes" });
    const maxInput = screen.getByRole("slider", { name: "Maximum strokes" });

    expect(trackWrap.style.getPropertyValue("--range-start")).toBe("0%");
    expect(trackWrap.style.getPropertyValue("--range-end")).toBe("100%");
    expect(screen.getByText("1–30 strokes")).toBeInTheDocument();

    // Narrow min to 5 and max to 15.
    fireEvent.change(minInput, { target: { value: "5" } });
    fireEvent.change(maxInput, { target: { value: "15" } });
    expect(screen.getByText("5–15 strokes")).toBeInTheDocument();

    // Attempting to drag min past max clamps to 15.
    fireEvent.change(minInput, { target: { value: "22" } });
    expect(screen.getByText("15–15 strokes")).toBeInTheDocument();

    // Resetting both ends back to minBound/maxBound restores full range.
    fireEvent.change(minInput, { target: { value: "1" } });
    fireEvent.change(maxInput, { target: { value: "30" } });
    expect(screen.getByText("1–30 strokes")).toBeInTheDocument();
    expect(trackWrap.style.getPropertyValue("--range-start")).toBe("0%");
    expect(trackWrap.style.getPropertyValue("--range-end")).toBe("100%");
  });
});
