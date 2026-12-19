import "@testing-library/jest-dom/vitest";
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { axe } from "vitest-axe";
import { EmptyState } from "./EmptyState";

describe("EmptyState", () => {
  afterEach(() => {
    cleanup();
  });

  it("renders fallen-leaves illustration, title, description, and action with status role", () => {
    const { container } = render(
      <EmptyState
        illustration="fallen-leaves"
        title="No matching kanji"
        description="Try clearing your stroke count filter."
        action={<button type="button">Clear filters</button>}
      />,
    );

    const status = screen.getByRole("status");
    expect(status).toHaveClass("momiji-empty-state");
    expect(container.querySelector(".momiji-empty-inner")).toHaveAttribute(
      "data-density",
      "spacious",
    );
    expect(container.querySelector(".momiji-empty-inner")).toHaveAttribute(
      "data-has-illustration",
      "true",
    );
    expect(container.querySelector(".momiji-fallen-leaves")).toBeInTheDocument();
    expect(
      screen.getByRole("heading", { level: 2, name: "No matching kanji" }),
    ).toBeInTheDocument();
    expect(screen.getByText("Try clearing your stroke count filter.")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Clear filters" })).toBeInTheDocument();
  });

  it("supports custom illustration node, compact density, and alert role", () => {
    const { container } = render(
      <EmptyState
        illustration={<span data-testid="custom-art">Art</span>}
        title="Could not load decks"
        density="compact"
        role="alert"
        className="decks-empty"
      />,
    );

    const alert = screen.getByRole("alert");
    expect(alert).toHaveClass("momiji-empty-state", "decks-empty");
    expect(container.querySelector(".momiji-empty-inner")).toHaveAttribute(
      "data-density",
      "compact",
    );
    expect(screen.getByTestId("custom-art")).toBeInTheDocument();
  });

  it("passes vitest-axe for status and alert empty states", async () => {
    const { container } = render(
      <>
        <EmptyState
          illustration="fallen-leaves"
          title="No matching kanji"
          description="Try clearing your stroke count filter."
          action={<button type="button">Clear filters</button>}
        />
        <EmptyState
          illustration={<span>Art</span>}
          title="Could not load decks"
          density="compact"
          role="alert"
        />
      </>,
    );

    expect(await axe(container)).toHaveNoViolations();
  });
});
