import "@testing-library/jest-dom/vitest";
import { cleanup, fireEvent, render } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import * as momijiBurst from "../BookmarkButton/momijiBurst";
import { FallenLeavesIllustration } from "./FallenLeavesIllustration";

describe("FallenLeavesIllustration", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("renders a decorative aria-hidden illustration with no interactive semantics or inline styles", () => {
    const { container } = render(<FallenLeavesIllustration />);

    const wrapper = container.querySelector(".momiji-fallen-leaves");
    expect(wrapper).not.toBeNull();
    expect(wrapper).toHaveAttribute("aria-hidden", "true");
    expect(wrapper).not.toHaveAttribute("role");
    expect(wrapper).not.toHaveAttribute("tabindex");
    expect(wrapper).not.toHaveAttribute("style");

    const svg = wrapper?.querySelector("svg.momiji-fallen-leaves-svg");
    expect(svg).not.toBeNull();
    expect(svg).toHaveAttribute("aria-hidden", "true");
    expect(svg).toHaveAttribute("focusable", "false");
  });

  it("merges an optional className onto the outer wrapper", () => {
    const { container } = render(<FallenLeavesIllustration className="custom-leaves" />);

    const wrapper = container.querySelector(".momiji-fallen-leaves");
    expect(wrapper).toHaveClass("momiji-fallen-leaves", "custom-leaves");
  });

  it("fires triggerMomijiBurst with center origin on click", () => {
    const burstSpy = vi.spyOn(momijiBurst, "triggerMomijiBurst").mockImplementation(() => {});

    const { container } = render(<FallenLeavesIllustration />);
    const wrapper = container.querySelector(".momiji-fallen-leaves") as HTMLElement;

    fireEvent.click(wrapper);

    expect(burstSpy).toHaveBeenCalledTimes(1);
    expect(burstSpy).toHaveBeenCalledWith(wrapper, { origin: "center" });
  });

  it("passes vitest-axe as a decorative illustration", async () => {
    const { container } = render(<FallenLeavesIllustration />);
    expect(await axe(container)).toHaveNoViolations();
  });
});
