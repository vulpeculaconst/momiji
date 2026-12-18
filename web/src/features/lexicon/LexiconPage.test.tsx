import "@testing-library/jest-dom/vitest";
import { act, cleanup, fireEvent, screen, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { jsonResponse, registerLexiconTestLifecycle, renderLexicon } from "./lexiconTestHarness";

registerLexiconTestLifecycle();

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
});
