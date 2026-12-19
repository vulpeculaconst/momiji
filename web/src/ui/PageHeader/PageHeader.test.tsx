import "@testing-library/jest-dom/vitest";
import { cleanup, render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { afterEach, describe, expect, it } from "vitest";
import { axe } from "vitest-axe";
import { PageHeader } from "./PageHeader";

describe("PageHeader", () => {
  afterEach(() => {
    cleanup();
  });

  it("renders title, bilingual titleJa, eyebrow, lead, backLink, and actions without divider by default", () => {
    const { container } = render(
      <MemoryRouter>
        <PageHeader
          backLink={{ to: "/collections", label: "All decks" }}
          eyebrow="Collection"
          title="JLPT N5 Core"
          titleJa="基礎"
          titleId="deck-heading"
          lead="Starter kanji and radicals for daily study."
          actions={<button type="button">Edit</button>}
        />
      </MemoryRouter>,
    );

    const back = screen.getByRole("link", { name: "All decks" });
    expect(back).toHaveAttribute("href", "/collections");

    const heading = screen.getByRole("heading", { level: 1 });
    expect(heading).toHaveAttribute("id", "deck-heading");
    expect(heading).toHaveTextContent("JLPT N5 Core");

    const ja = container.querySelector(".heading-ja");
    expect(ja).toHaveAttribute("lang", "ja");
    expect(ja).toHaveTextContent("基礎");

    expect(screen.getByText("Collection")).toHaveClass("eyebrow");
    expect(screen.getByText("Starter kanji and radicals for daily study.")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Edit" })).toBeInTheDocument();
    expect(container.querySelector("hr.momiji-divider")).toBeNull();
  });

  it("renders tapered section divider when divider=true", () => {
    const { container } = render(<PageHeader title="Attributions" divider />);
    const hr = container.querySelector("hr.momiji-divider");
    expect(hr).toBeInTheDocument();
    expect(hr).toHaveAttribute("data-variant", "section");
    expect(hr).toHaveAttribute("data-spacing", "none");
  });

  it("passes vitest-axe with backLink, bilingual titleJa, actions, and divider", async () => {
    const { container } = render(
      <MemoryRouter>
        <PageHeader
          backLink={{ to: "/collections", label: "All decks" }}
          eyebrow="Collection"
          title="JLPT N5 Core"
          titleJa="基礎"
          lead="Starter kanji and radicals for daily study."
          actions={<button type="button">Edit</button>}
          divider
        />
      </MemoryRouter>,
    );

    expect(await axe(container)).toHaveNoViolations();
  });
});
