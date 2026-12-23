import "@testing-library/jest-dom/vitest";
import type { KanjiList, LexiconEntryList, RadicalList } from "@momiji/core/api";
import { act, cleanup, fireEvent, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { setupMswServer } from "../../__tests__/mswServer";
import {
  expectNoInjectedMarkup,
  FORBIDDEN_BODY,
  jsonResponse,
  makeKanjiListItem,
  registerLexiconTestLifecycle,
  renderLexicon,
  UNAUTHORIZED_BODY,
  XSS_IMG_PAYLOAD,
  XSS_SCRIPT_PAYLOAD,
} from "./lexiconTestHarness";

registerLexiconTestLifecycle();

const server = setupMswServer();

const EMPTY_LIST = { items: [], total: 0 };

const RADICAL_LIST: RadicalList = {
  items: [
    {
      id: "rad_sanzui",
      slug: "three-drop-water",
      character: "氵",
      japaneseName: "さんずい",
      kangxiNumber: 85,
      strokeCount: 3,
      canonicalRadicalId: "rad_mizu",
      positions: ["hen"],
      resolvedLocale: "en",
      name: "Three-drop Water",
      mnemonic: null,
      tags: [],
      createdAt: "2026-12-13T00:00:00Z",
      updatedAt: "2026-12-13T00:00:00Z",
    },
  ],
  total: 1,
};

const KANJI_LIST: KanjiList = {
  items: [makeKanjiListItem("k_mizu", "水", "water"), makeKanjiListItem("k_umi", "海", "sea")],
  total: 2,
};

const ENTRY_LIST: LexiconEntryList = {
  items: [
    {
      id: "k_mizu",
      kind: "kanji",
      character: "水",
      strokeCount: 4,
      resolvedLocale: "en",
      tags: [],
      createdAt: "2026-12-13T00:00:00Z",
      updatedAt: "2026-12-13T00:00:00Z",
      kanji: {
        codepoint: "U+6C34",
        jlptLevel: 5,
        joyoGrade: 1,
        frequencyRank: 223,
        compositionType: "pictograph",
        kangxiRadicalId: null,
        meanings: [{ text: "water", isPrimary: true, sortOrder: 0 }],
        readings: [
          {
            type: "on",
            reading: "スイ",
            okurigana: "",
            isPrimary: true,
            isJoyo: true,
            sortOrder: 0,
          },
        ],
      },
    },
    {
      id: "rad_sanzui",
      kind: "radical",
      character: "氵",
      strokeCount: 3,
      resolvedLocale: "en",
      tags: [],
      createdAt: "2026-12-13T00:00:00Z",
      updatedAt: "2026-12-13T00:00:00Z",
      radical: {
        slug: "three-drop-water",
        japaneseName: "さんずい",
        kangxiNumber: 85,
        canonicalRadicalId: "rad_mizu",
        positions: ["hen"],
        name: "Three-drop Water",
        mnemonic: "",
      },
    },
  ],
  total: 2,
  kanjiTotal: 1,
  radicalTotal: 1,
  vocabTotal: 0,
};

function useLexiconListHandlers({
  entries = ENTRY_LIST,
  kanji = KANJI_LIST,
  radicals = RADICAL_LIST,
}: {
  entries?: LexiconEntryList | typeof EMPTY_LIST;
  kanji?: KanjiList;
  radicals?: RadicalList;
} = {}) {
  server.use(
    http.get("*/api/v1/lexicon/entries", () => HttpResponse.json(entries)),
    http.get("*/api/v1/kanji", () => HttpResponse.json(kanji)),
    http.get("*/api/v1/radicals", () => HttpResponse.json(radicals)),
  );
}

describe("LexiconPage", () => {
  it("flips ThemedSelect listbox upward when near the viewport bottom", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => jsonResponse({ items: [], total: 0 })),
    );

    await renderLexicon("/lexicon?kind=kanji");
    await screen.findByText("Lexicon not synced yet");

    fireEvent.click(screen.getByText("More filters"));
    const combobox = screen.getByRole("combobox", { name: "Composition" });
    vi.spyOn(combobox, "getBoundingClientRect").mockReturnValue({
      top: 600,
      bottom: 644,
      left: 0,
      right: 200,
      width: 200,
      height: 44,
      x: 0,
      y: 600,
      toJSON: () => ({}),
    });

    fireEvent.click(combobox);
    expect(screen.getByRole("listbox", { name: "Composition" })).toHaveAttribute(
      "data-placement",
      "top",
    );
  });

  it("redirects legacy /lexicon/kanji and /lexicon/radicals URLs while preserving all query params", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => jsonResponse({ items: [], total: 0 })),
    );

    await renderLexicon("/lexicon/kanji?jlpt=N5&q=water");
    await screen.findByRole("heading", { name: "No matching kanji" });
    expect(screen.getByTestId("lexicon-location")).toHaveTextContent(
      "/lexicon?kind=kanji&jlpt=N5&q=water",
    );
    expect(
      within(screen.getByRole("radiogroup", { name: "Scope" })).getByRole("radio", {
        name: "Kanji",
      }),
    ).toBeChecked();

    cleanup();

    await renderLexicon("/lexicon/radicals?minStrokes=3");
    await screen.findByText("Lexicon not synced yet");
    expect(screen.getByTestId("lexicon-location")).toHaveTextContent(
      "/lexicon?kind=radical&minStrokes=3",
    );
    expect(
      within(screen.getByRole("radiogroup", { name: "Scope" })).getByRole("radio", {
        name: "Radicals",
      }),
    ).toBeChecked();
  });

  it("scopes SearchSyntaxHelp filter reference accurately per route (omits meaning: on radicals and includes ja:)", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => jsonResponse({ items: [], total: 0 })),
    );

    // Radicals route: shows ja:, omits meaning:.
    await renderLexicon("/lexicon?kind=radical");
    await screen.findByText("Lexicon not synced yet");
    fireEvent.click(screen.getByRole("button", { name: "Search syntax and romaji help" }));
    expect(screen.getByRole("button", { name: "Insert ja: filter" })).toBeInTheDocument();
    expect(
      screen.queryByRole("button", { name: "Insert meaning: filter" }),
    ).not.toBeInTheDocument();

    cleanup();

    // Kanji route: shows meaning:, omits ja:.
    await renderLexicon("/lexicon?kind=kanji");
    await screen.findByText("Lexicon not synced yet");
    fireEvent.click(screen.getByRole("button", { name: "Search syntax and romaji help" }));
    expect(screen.getByRole("button", { name: "Insert meaning: filter" })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Insert ja: filter" })).not.toBeInTheDocument();

    cleanup();

    // All route: shows both meaning: and ja:.
    await renderLexicon("/lexicon");
    await screen.findByText("Lexicon not synced yet");
    fireEvent.click(screen.getByRole("button", { name: "Search syntax and romaji help" }));
    expect(screen.getByRole("button", { name: "Insert meaning: filter" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Insert ja: filter" })).toBeInTheDocument();
  });

  it("renders horizontal LexiconNoMatchesEmpty and triggers center-origin Momiji burst on decorative fallen-leaves click", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => jsonResponse({ items: [], total: 0 })),
    );

    const { container } = await renderLexicon("/lexicon?kind=kanji&q=zzzzzz");

    expect(await screen.findByRole("heading", { name: "No matching kanji" })).toBeInTheDocument();
    const emptySection = container.querySelector("section.momiji-empty-state");
    expect(emptySection).toHaveAttribute("role", "status");
    expect(emptySection?.querySelector(".momiji-empty-top .momiji-empty-copy")).toBeInTheDocument();
    expect(
      emptySection?.querySelector(".momiji-empty-actions button.btn-secondary"),
    ).toHaveTextContent("Clear all filters");

    const leaves = container.querySelector(".momiji-fallen-leaves") as HTMLElement | null;
    expect(leaves).not.toBeNull();
    expect(leaves).toHaveAttribute("aria-hidden", "true");
    expect(leaves).not.toHaveAttribute("role");
    expect(leaves).not.toHaveAttribute("tabindex");
    expect(leaves).not.toHaveAttribute("style");
    expect(getComputedStyle(leaves as HTMLElement).cursor).not.toBe("pointer");

    // Clicking when Path2D is absent no-ops safely without throwing or mounting a canvas.
    fireEvent.click(leaves as HTMLElement);
    expect(document.querySelector(".momiji-confetti-canvas")).toBeNull();

    let rafCallback: FrameRequestCallback | null = null;
    let nowMs = 1000;
    vi.spyOn(performance, "now").mockImplementation(() => nowMs);
    vi.stubGlobal(
      "requestAnimationFrame",
      vi.fn((cb: FrameRequestCallback) => {
        rafCallback = cb;
        return 1;
      }),
    );
    vi.stubGlobal("cancelAnimationFrame", vi.fn());
    vi.stubGlobal(
      "Path2D",
      class MockPath2D {
        d: string;
        constructor(d = "") {
          this.d = d;
        }
      },
    );

    const translateCalls: Array<[number, number]> = [];
    const fillSpy = vi.fn();
    vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockImplementation(
      () =>
        ({
          setTransform: vi.fn(),
          clearRect: vi.fn(),
          save: vi.fn(),
          restore: vi.fn(),
          translate: (x: number, y: number) => {
            translateCalls.push([x, y]);
          },
          rotate: vi.fn(),
          scale: vi.fn(),
          fill: fillSpy,
          fillStyle: "",
          globalAlpha: 1,
        }) as unknown as CanvasRenderingContext2D,
    );

    vi.spyOn(leaves as HTMLElement, "getBoundingClientRect").mockReturnValue({
      left: 100,
      top: 200,
      right: 176,
      bottom: 276,
      width: 76,
      height: 76,
      x: 100,
      y: 200,
      toJSON: () => ({}),
    });

    fireEvent.click(leaves as HTMLElement);

    const canvas = document.querySelector(".momiji-confetti-canvas");
    expect(canvas).not.toBeNull();
    expect(canvas).toHaveAttribute("aria-hidden", "true");
    expect(canvas).not.toHaveAttribute("style");
    expect(rafCallback).not.toBeNull();

    // Advance one short frame so particles remain close to the center origin (138, 238).
    nowMs = 1065;
    act(() => {
      rafCallback?.(nowMs);
    });
    expect(fillSpy.mock.calls.length).toBeGreaterThanOrEqual(14);
    expect(fillSpy.mock.calls.length).toBeLessThanOrEqual(18);
    const particleOrigins = translateCalls.filter(([x, y]) => x !== -16 || y !== -16);
    expect(particleOrigins.length).toBe(fillSpy.mock.calls.length);
    for (const [px] of particleOrigins) {
      expect(px).toBeGreaterThan(110);
      expect(px).toBeLessThan(166);
    }

    nowMs = 2400;
    act(() => {
      rafCallback?.(nowMs);
    });
    expect(document.querySelector(".momiji-confetti-canvas")).toBeNull();
  });

  it("keeps the shared LexiconSearchHeader input mounted and preserves typed query when switching All -> Kanji -> Radicals", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => jsonResponse({ items: [], total: 0 })),
    );

    const { container } = await renderLexicon("/lexicon");
    await screen.findByText("Lexicon not synced yet");

    const initialInput = screen.getByLabelText("Search lexicon");
    fireEvent.change(initialInput, { target: { value: "water" } });
    expect(initialInput).toHaveValue("water");

    const scopeGroup = screen.getByRole("radiogroup", { name: "Scope" });

    // Switch All -> Kanji: same input DOM element stays mounted with typed value, unified top bar stays single-column.
    fireEvent.click(within(scopeGroup).getByRole("radio", { name: "Kanji" }));
    const kanjiInput = screen.getByLabelText("Search kanji");
    expect(kanjiInput).toBe(initialInput);
    expect(kanjiInput).toHaveValue("water");
    expect(screen.getByTestId("lexicon-location")).toHaveTextContent("/lexicon?kind=kanji&q=water");
    expect(container.querySelector("aside")).toBeNull();
    expect(container.querySelector(".lexicon-filter-bar")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "JLPT N1" })).toBeInTheDocument();

    // Switch Kanji -> Radicals: same input DOM element stays mounted with typed value, unified top bar stays single-column.
    fireEvent.click(within(scopeGroup).getByRole("radio", { name: "Radicals" }));
    const radicalsInput = screen.getByLabelText("Search radicals");
    expect(radicalsInput).toBe(initialInput);
    expect(radicalsInput).toHaveValue("water");
    expect(screen.getByTestId("lexicon-location")).toHaveTextContent(
      "/lexicon?kind=radical&q=water",
    );
    expect(container.querySelector("aside")).toBeNull();
    expect(container.querySelector(".lexicon-filter-bar")).toBeInTheDocument();
    expect(screen.getByRole("checkbox", { name: "Kangxi 214 only" })).toBeInTheDocument();

    // Clearing all filters inside Radicals resets search input while preserving kind=radical.
    expect(
      await screen.findByRole("heading", { name: "No matching radicals" }),
    ).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Clear all filters" }));
    expect(screen.getByTestId("lexicon-location")).toHaveTextContent("/lexicon?kind=radical");
    expect(radicalsInput).toBe(initialInput);
    expect(radicalsInput).toHaveValue("");
  });

  describe("accessibility (vitest-axe)", () => {
    it("All view with mixed results has no axe violations", async () => {
      useLexiconListHandlers();
      const { container } = await renderLexicon("/lexicon");

      expect(await screen.findByText("water")).toBeInTheDocument();
      expect(screen.getByText("Three-drop Water")).toBeInTheDocument();
      expect(await axe(container)).toHaveNoViolations();
    });

    it("Kanji view with results and expanded More filters has no axe violations", async () => {
      const user = userEvent.setup();
      useLexiconListHandlers();
      const { container } = await renderLexicon("/lexicon?kind=kanji");

      expect(await screen.findByText("sea")).toBeInTheDocument();
      const moreToggle = screen.getByRole("button", { name: /More filters/ });
      await user.click(moreToggle);
      expect(moreToggle).toHaveAttribute("aria-expanded", "true");
      expect(screen.getByRole("combobox", { name: "Composition" })).toBeInTheDocument();
      expect(await axe(container)).toHaveNoViolations();
    });

    it("Radicals view with results and Kangxi filter toggled has no axe violations", async () => {
      const user = userEvent.setup();
      useLexiconListHandlers();
      const { container } = await renderLexicon("/lexicon?kind=radical");

      expect(await screen.findByText("Three-drop Water")).toBeInTheDocument();
      await user.click(screen.getByRole("checkbox", { name: "Kangxi 214 only" }));
      expect(screen.getByRole("checkbox", { name: "Kangxi 214 only" })).toBeChecked();
      expect(await axe(container)).toHaveNoViolations();
    });

    it("unsynced and no-matches empty states have no axe violations", async () => {
      useLexiconListHandlers({ entries: EMPTY_LIST, kanji: EMPTY_LIST, radicals: EMPTY_LIST });

      const unsynced = await renderLexicon("/lexicon");
      expect(await screen.findByText("Lexicon not synced yet")).toBeInTheDocument();
      expect(await axe(unsynced.container)).toHaveNoViolations();
      cleanup();

      const noKanji = await renderLexicon("/lexicon?kind=kanji&q=zzzz");
      expect(await screen.findByRole("heading", { name: "No matching kanji" })).toBeInTheDocument();
      expect(await axe(noKanji.container)).toHaveNoViolations();
      cleanup();

      const noRadicals = await renderLexicon("/lexicon?kind=radical&q=zzzz");
      expect(
        await screen.findByRole("heading", { name: "No matching radicals" }),
      ).toBeInTheDocument();
      expect(await axe(noRadicals.container)).toHaveNoViolations();
    });

    it("open search syntax help popover has no axe violations", async () => {
      const user = userEvent.setup();
      useLexiconListHandlers();
      const { container } = await renderLexicon("/lexicon");

      await screen.findByText("water");
      await user.click(screen.getByRole("button", { name: "Search syntax and romaji help" }));
      expect(screen.getByRole("heading", { name: "Search Syntax & Romaji" })).toBeVisible();
      expect(await axe(container)).toHaveNoViolations();
    });
  });

  describe("security", () => {
    it("renders XSS search queries from the URL and from typing strictly as text and sends them verbatim", async () => {
      const user = userEvent.setup();
      const requestedQueries: string[] = [];
      server.use(
        http.get("*/api/v1/kanji", ({ request }) => {
          const q = new URL(request.url).searchParams.get("q");
          if (q !== null) {
            requestedQueries.push(q);
          }
          return HttpResponse.json(EMPTY_LIST);
        }),
      );

      const { container } = await renderLexicon(
        `/lexicon?kind=kanji&q=${encodeURIComponent(XSS_IMG_PAYLOAD)}`,
      );

      expect(await screen.findByRole("heading", { name: "No matching kanji" })).toBeInTheDocument();
      const input = screen.getByLabelText("Search kanji");
      expect(input).toHaveValue(XSS_IMG_PAYLOAD);
      expect(requestedQueries).toContain(XSS_IMG_PAYLOAD);
      expectNoInjectedMarkup(container);

      await user.clear(input);
      await user.type(input, XSS_SCRIPT_PAYLOAD);
      await user.keyboard("{Enter}");
      expect(input).toHaveValue(XSS_SCRIPT_PAYLOAD);
      expect(await screen.findByTestId("lexicon-location")).toHaveTextContent(
        new URLSearchParams([["q", XSS_SCRIPT_PAYLOAD]]).toString(),
      );
      await vi.waitFor(() => {
        expect(requestedQueries).toContain(XSS_SCRIPT_PAYLOAD);
      });
      expectNoInjectedMarkup(container);
    });

    it("renders XSS-shaped meanings and radical names from list payloads strictly as text", async () => {
      useLexiconListHandlers({
        entries: {
          ...ENTRY_LIST,
          items: ENTRY_LIST.items.map((item) =>
            item.kind === "kanji"
              ? {
                  ...item,
                  kanji: {
                    ...item.kanji,
                    meanings: [{ text: XSS_IMG_PAYLOAD, isPrimary: true, sortOrder: 0 }],
                  },
                }
              : item.kind === "radical"
                ? { ...item, radical: { ...item.radical, name: XSS_SCRIPT_PAYLOAD } }
                : item,
          ),
        },
      });

      const { container } = await renderLexicon("/lexicon");

      expect(await screen.findByText(XSS_IMG_PAYLOAD)).toBeInTheDocument();
      expect(screen.getByText(XSS_SCRIPT_PAYLOAD)).toBeInTheDocument();
      expectNoInjectedMarkup(screen.getByRole("list"));
      expect(container.querySelectorAll("[style]:not(.stroke-range-track-wrap)")).toHaveLength(0);
    });

    it.each([
      [401, UNAUTHORIZED_BODY],
      [403, FORBIDDEN_BODY],
    ])(
      "fails closed with an alert and no list rows when the lexicon list returns %i",
      async (status, body) => {
        server.use(http.get("*/api/v1/lexicon/entries", () => HttpResponse.json(body, { status })));

        const { container } = await renderLexicon("/lexicon");

        const alert = await screen.findByRole("alert");
        expect(alert).toBeInTheDocument();
        expect(screen.queryByText("water")).not.toBeInTheDocument();
        expect(screen.queryByText("Lexicon not synced yet")).not.toBeInTheDocument();
        expect(screen.queryByText(body.message)).not.toBeInTheDocument();
        expectNoInjectedMarkup(alert);
        expect(container.querySelectorAll("[style]:not(.stroke-range-track-wrap)")).toHaveLength(0);
        expect(await axe(container)).toHaveNoViolations();
      },
    );
  });
});
