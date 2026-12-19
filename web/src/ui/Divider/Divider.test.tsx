import "@testing-library/jest-dom/vitest";
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { axe } from "vitest-axe";
import { Divider } from "./Divider";

describe("Divider", () => {
  afterEach(() => {
    cleanup();
  });

  it("renders a decorative tapered separator by default", () => {
    const { container } = render(<Divider />);

    const hr = container.querySelector("hr.momiji-divider");
    expect(hr).toBeInTheDocument();
    expect(hr).toHaveAttribute("data-variant", "section");
    expect(hr).toHaveAttribute("data-spacing", "md");
    expect(hr).toHaveAttribute("aria-hidden", "true");
    expect(screen.queryByRole("separator")).not.toBeInTheDocument();
  });

  it("supports inset/subtle variants, spacing, custom class, and semantic separator mode", () => {
    render(<Divider variant="inset" spacing="lg" decorative={false} className="custom-rule" />);

    const separator = screen.getByRole("separator");
    expect(separator).toHaveClass("momiji-divider", "custom-rule");
    expect(separator).toHaveAttribute("data-variant", "inset");
    expect(separator).toHaveAttribute("data-spacing", "lg");
    expect(separator).not.toHaveAttribute("aria-hidden");
  });

  it("passes vitest-axe in decorative and semantic separator modes", async () => {
    const { container } = render(
      <>
        <Divider />
        <Divider variant="inset" spacing="lg" decorative={false} />
      </>,
    );

    expect(await axe(container)).toHaveNoViolations();
  });
});
