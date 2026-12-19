import "@testing-library/jest-dom/vitest";
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { axe } from "vitest-axe";
import { Icon } from "./Icon";

describe("Icon", () => {
  afterEach(() => {
    cleanup();
  });

  it("renders decorative icons as aria-hidden and labeled icons with role='img'", () => {
    const { container } = render(
      <>
        <Icon name="search" className="icon-sm" />
        <Icon name="book-wahon" className="icon-sm" />
        <Icon name="bookmark-shiori" className="icon-sm" />
        <Icon name="bookmark-hanko-empty" label="No bookmarks" />
      </>,
    );

    const svgs = container.querySelectorAll("svg");
    expect(svgs).toHaveLength(4);
    expect(svgs[0]).toHaveAttribute("aria-hidden", "true");
    expect(svgs[0]).not.toHaveAttribute("role");
    expect(svgs[0]).toHaveClass("icon-sm");

    expect(svgs[1]).toHaveAttribute("aria-hidden", "true");
    expect(svgs[1]).toHaveAttribute("viewBox", "0 0 24 24");
    expect(svgs[1]).toHaveClass("icon-sm");

    expect(svgs[2]).toHaveAttribute("aria-hidden", "true");
    expect(svgs[2]).toHaveAttribute("viewBox", "0 0 24 24");
    expect(svgs[2]).toHaveClass("icon-sm");

    const labeled = screen.getByRole("img", { name: "No bookmarks" });
    expect(labeled).toHaveAttribute("viewBox", "0 0 80 80");
    expect(labeled).not.toHaveAttribute("aria-hidden");
  });

  it("passes vitest-axe for decorative and labeled icons", async () => {
    const { container } = render(
      <>
        <Icon name="search" className="icon-sm" />
        <Icon name="bookmark-hanko-empty" label="No bookmarks" />
      </>,
    );

    expect(await axe(container)).toHaveNoViolations();
  });
});
