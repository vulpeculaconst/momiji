import "@testing-library/jest-dom/vitest";
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { Surface } from "./Surface";

describe("Surface", () => {
  afterEach(() => {
    cleanup();
  });

  it("renders default tonal well div with expected data attributes", () => {
    render(<Surface data-testid="well">Well content</Surface>);

    const el = screen.getByTestId("well");
    expect(el.tagName).toBe("DIV");
    expect(el).toHaveClass("momiji-surface");
    expect(el).toHaveAttribute("data-variant", "well");
    expect(el).toHaveAttribute("data-tone", "default");
    expect(el).toHaveAttribute("data-padding", "md");
    expect(el).toHaveAttribute("data-radius", "squircle");
    expect(el).toHaveTextContent("Well content");
  });

  it("supports semantic element tag, recessed tone, carved/interactive variants, padding, and radius", () => {
    render(
      <ul>
        <Surface
          as="li"
          variant="interactive"
          tone="recessed"
          padding="lg"
          radius="squircle-sm"
          className="custom-tile"
          aria-label="Kanji tile"
        >
          木
        </Surface>
      </ul>,
    );

    const tile = screen.getByLabelText("Kanji tile");
    expect(tile.tagName).toBe("LI");
    expect(tile).toHaveClass("momiji-surface", "custom-tile");
    expect(tile).toHaveAttribute("data-variant", "interactive");
    expect(tile).toHaveAttribute("data-tone", "recessed");
    expect(tile).toHaveAttribute("data-padding", "lg");
    expect(tile).toHaveAttribute("data-radius", "squircle-sm");
  });
});
