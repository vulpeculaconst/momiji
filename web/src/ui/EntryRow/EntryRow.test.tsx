import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { BookmarkShubunBadge } from "../BookmarkButton/BookmarkShubunBadge";
import { EntitySpecimen } from "../EntitySpecimen/EntitySpecimen";
import { EntryRow } from "./EntryRow";

const XSS_PAYLOAD = "<img src=x onerror=alert(1)>";

describe("EntryRow", () => {
  afterEach(() => {
    cleanup();
  });

  it("renders as a router Link with emblem, body slots, meta, and top-aligned layout", () => {
    render(
      <MemoryRouter>
        <EntryRow
          to="/lexicon/kanji/k_taberu"
          emblem={<EntitySpecimen kind="kanji" character="食" size="sm" />}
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
    const kanjiGlyph = screen.getByText("食");
    expect(kanjiGlyph).toHaveClass("entity-specimen-glyph");
    expect(kanjiGlyph.closest(".entity-specimen")).toHaveAttribute("data-entity", "kanji");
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
          emblem={<EntitySpecimen kind="radical" character="氵" size="sm" compact />}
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
        emblem={<EntitySpecimen kind="kanji" character="木" size="sm" />}
        title="tree"
        trailingSlot={<button type="button">Edit</button>}
      />,
    );

    expect(screen.queryByRole("link")).not.toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Grip" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Edit" })).toBeInTheDocument();
  });

  it("renders HTML payloads in title, subtitle, and summary strictly as text without inline styles", () => {
    const { container } = render(
      <MemoryRouter>
        <EntryRow
          to="/lexicon/kanji/k_xss"
          emblem={<EntitySpecimen kind="kanji" character={XSS_PAYLOAD} size="sm" />}
          title={`Title ${XSS_PAYLOAD}`}
          subtitle={`Sub ${XSS_PAYLOAD}`}
          summary={`Summary ${XSS_PAYLOAD}`}
        />
      </MemoryRouter>,
    );

    expect(screen.getByText(XSS_PAYLOAD)).toBeInTheDocument();
    expect(screen.getByText(`Title ${XSS_PAYLOAD}`)).toBeInTheDocument();
    expect(screen.getByText(`Sub ${XSS_PAYLOAD}`)).toBeInTheDocument();
    expect(screen.getByText(`Summary ${XSS_PAYLOAD}`)).toBeInTheDocument();
    expect(container.querySelector("img")).toBeNull();
    expect(container.querySelector("[style]")).toBeNull();
  });

  it("passes vitest-axe across link, option, and control-hosting variants", async () => {
    const { container } = render(
      <MemoryRouter>
        <EntryRow
          to="/lexicon/kanji/k_taberu"
          emblem={<EntitySpecimen kind="kanji" character="食" size="sm" />}
          title="eat, food"
          subtitle="ショク · た.べる"
          subtitleLang="ja"
          summary="2/5 readings"
          meta={<span className="badge">9 strokes</span>}
        />
        <div role="listbox" aria-label="Results">
          <EntryRow
            role="option"
            tabIndex={0}
            aria-selected
            active
            density="compact"
            emblem={<EntitySpecimen kind="radical" character="氵" size="sm" compact />}
            title="Three-drop Water"
            onClick={() => {}}
          />
        </div>
        <EntryRow
          leadingSlot={<button type="button">Grip</button>}
          emblem={<EntitySpecimen kind="kanji" character="木" size="sm" />}
          title="tree"
          trailingSlot={<button type="button">Edit</button>}
        />
      </MemoryRouter>,
    );

    expect(await axe(container)).toHaveNoViolations();
  });

  it("emits data-entity and renders flush-end entity seal with or without meta pills", async () => {
    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    const { container } = render(
      <I18nextProvider i18n={i18n}>
        <MemoryRouter>
          <EntryRow
            to="/lexicon/kanji/k_umi"
            entity="kanji"
            entitySeal
            emblem={<span>海</span>}
            title="sea"
            meta={<span className="badge">9 strokes</span>}
          />
          <EntryRow
            to="/lexicon/radicals/r_water"
            entity="radical"
            entitySeal
            emblem={<span>氵</span>}
            title="water"
          />
          <EntryRow
            to="/lexicon/kanji/k_beni"
            entity="kanji"
            entitySeal
            emblem={<span>紅</span>}
            title="crimson"
            meta={<BookmarkShubunBadge size="sm" />}
          />
        </MemoryRouter>
      </I18nextProvider>,
    );

    const links = screen.getAllByRole("link");
    expect(links[0]).toHaveAttribute("data-entity", "kanji");
    expect(links[1]).toHaveAttribute("data-entity", "radical");
    expect(links[2]).toHaveAttribute("data-entity", "kanji");

    // Reserved seal slot renders even when meta prop is absent.
    expect(links[1]?.querySelector(".entry-row-meta")).not.toBeNull();
    expect(container.querySelectorAll(".entry-row-entity-seal")).toHaveLength(3);
    expect(links[2]?.querySelector(".bookmark-shubun-badge")).not.toBeNull();
    expect(container.querySelector("[style]")).toBeNull();
    expect(await axe(container)).toHaveNoViolations();
  });
});
