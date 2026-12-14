import "@testing-library/jest-dom/vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { EntryRow } from "./EntryRow";

describe("EntryRow", () => {
  afterEach(() => {
    cleanup();
  });

  it("renders as a router Link with emblem, body slots, meta, and top-aligned layout", () => {
    render(
      <MemoryRouter>
        <EntryRow
          to="/lexicon/kanji/k_taberu"
          emblem={
            <span className="entry-row-kanji" lang="ja">
              食
            </span>
          }
          title="eat, food"
          titleBadges={<span className="badge">Bookmarked</span>}
          subtitle="ショク · た.べる"
          subtitleLang="ja"
          summary="2/5 readings · +た.べます · Note"
          footerSlot={<span className="chip chip-phonetic">Phono-Semantic</span>}
          meta={<span className="badge">9 strokes</span>}
        />
      </MemoryRouter>,
    );

    const link = screen.getByRole("link");
    expect(link).toHaveAttribute("href", "/lexicon/kanji/k_taberu");
    expect(link).toHaveAttribute("data-density", "default");
    expect(link).toHaveAttribute("data-align", "start");
    expect(link).toHaveAttribute("data-interactive", "true");
    expect(screen.getByText("食")).toHaveClass("entry-row-kanji");
    expect(screen.getByText("eat, food")).toHaveClass("entry-row-title");
    expect(screen.getByText("ショク · た.べる")).toHaveAttribute("lang", "ja");
    expect(screen.getByText("2/5 readings · +た.べます · Note")).toHaveClass("entry-row-summary");
    expect(screen.getByText("Phono-Semantic")).toBeInTheDocument();
    expect(screen.getByText("9 strokes")).toBeInTheDocument();
  });

  it("renders as an interactive option button in compact density with active state", () => {
    const onClick = vi.fn();
    render(
      <div role="listbox" aria-label="Results">
        <EntryRow
          id="opt-1"
          role="option"
          tabIndex={-1}
          aria-selected
          active
          density="compact"
          emblem={
            <span className="entry-row-radical-frame" lang="ja">
              氵
            </span>
          }
          title="Three-drop Water"
          subtitle="さんずい"
          subtitleLang="ja"
          meta={<span className="badge">3 strokes</span>}
          onClick={onClick}
        />
      </div>,
    );

    const option = screen.getByRole("option");
    expect(option).toHaveAttribute("data-density", "compact");
    expect(option).toHaveAttribute("data-active", "true");
    expect(option).toHaveAttribute("aria-selected", "true");
    fireEvent.click(option);
    expect(onClick).toHaveBeenCalledTimes(1);
  });

  it("renders as a container div when hosting leading and trailing interactive controls", () => {
    render(
      <EntryRow
        leadingSlot={<button type="button">Grip</button>}
        emblem={<span className="entry-row-kanji">木</span>}
        title="tree"
        trailingSlot={<button type="button">Edit</button>}
      />,
    );

    expect(screen.queryByRole("link")).not.toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Grip" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Edit" })).toBeInTheDocument();
  });
});
