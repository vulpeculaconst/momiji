import "@testing-library/jest-dom/vitest";
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { RadicalEmblem } from "./RadicalEmblem";

describe("RadicalEmblem", () => {
  afterEach(() => {
    cleanup();
  });

  it("renders the Japanese glyph with lang='ja' and charClassName when character is present", () => {
    render(
      <RadicalEmblem
        character="氵"
        slug="three-drop-water"
        charClassName="index-row-char"
        slugClassName="radical-slug-emblem"
      />,
    );

    const glyph = screen.getByText("氵");
    expect(glyph).toHaveClass("index-row-char");
    expect(glyph).toHaveAttribute("lang", "ja");
    expect(screen.queryByText("three-drop-water")).not.toBeInTheDocument();
  });

  it("falls back to slug with slugClassName and no lang attribute when character is absent", () => {
    render(
      <RadicalEmblem
        character={null}
        slug="bottom-water"
        charClassName="index-row-char"
        slugClassName="radical-slug-emblem"
      />,
    );

    const emblem = screen.getByText("bottom-water");
    expect(emblem).toHaveClass("radical-slug-emblem");
    expect(emblem).not.toHaveAttribute("lang");
  });
});
