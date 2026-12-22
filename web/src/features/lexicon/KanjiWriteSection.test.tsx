import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { WRITING_PREFERENCES_STORAGE_KEY } from "@momiji/core/writing";
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter } from "react-router";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { KanjiWriteSection } from "./KanjiWriteSection";

const KI_PATHS = [
  "M19.5,39.86L87.12,36.65",
  "M51.75,10.5L53.5,98.75",
  "M50.75,39.5L15.75,80.25",
  "M54.5,39L93.75,79.25",
] as const;

class MockPointerEvent extends MouseEvent {
  readonly pointerId: number;
  readonly pointerType: string;
  readonly pressure: number;

  constructor(
    type: string,
    init: MouseEventInit & {
      pointerId?: number;
      pointerType?: string;
      pressure?: number;
    } = {},
  ) {
    super(type, init);
    this.pointerId = init.pointerId ?? 1;
    this.pointerType = init.pointerType ?? "mouse";
    this.pressure = init.pressure ?? 0.5;
  }
}

function mockSvgRect(svg: SVGSVGElement) {
  vi.spyOn(svg, "getBoundingClientRect").mockReturnValue({
    x: 0,
    y: 0,
    left: 0,
    top: 0,
    right: 109,
    bottom: 109,
    width: 109,
    height: 109,
    toJSON: () => ({}),
  } as DOMRect);
}

function drawStroke(svg: SVGSVGElement, from: [number, number], to: [number, number]) {
  fireEvent.pointerDown(svg, {
    pointerId: 1,
    pointerType: "mouse",
    button: 0,
    clientX: from[0],
    clientY: from[1],
  });
  fireEvent.pointerMove(svg, {
    pointerId: 1,
    pointerType: "mouse",
    clientX: (from[0] + to[0]) / 2,
    clientY: (from[1] + to[1]) / 2,
  });
  fireEvent.pointerMove(svg, {
    pointerId: 1,
    pointerType: "mouse",
    clientX: to[0],
    clientY: to[1],
  });
  fireEvent.pointerUp(svg, {
    pointerId: 1,
    pointerType: "mouse",
    clientX: to[0],
    clientY: to[1],
  });
}

async function renderWriteSection(
  character: string,
  strokePaths: readonly string[],
  lng: "en" | "de" = "en",
) {
  const i18n = await createI18nInstance({
    lng,
    plugins: [initReactI18next],
  });
  return render(
    <I18nextProvider i18n={i18n}>
      <MemoryRouter>
        <KanjiWriteSection character={character} strokePaths={strokePaths} />
      </MemoryRouter>
    </I18nextProvider>,
  );
}

describe("KanjiWriteSection", () => {
  const backingStore = new Map<string, string>();

  beforeEach(() => {
    backingStore.clear();
    const fakeStorage = {
      getItem: (key: string) => backingStore.get(key) ?? null,
      setItem: (key: string, value: string) => {
        backingStore.set(key, value);
      },
      removeItem: (key: string) => {
        backingStore.delete(key);
      },
      clear: () => {
        backingStore.clear();
      },
      key: (index: number) => [...backingStore.keys()][index] ?? null,
      get length() {
        return backingStore.size;
      },
    } as Storage;
    Object.defineProperty(globalThis, "localStorage", {
      value: fakeStorage,
      configurable: true,
    });
    Object.defineProperty(window, "localStorage", {
      value: fakeStorage,
      configurable: true,
    });
    vi.stubGlobal("PointerEvent", MockPointerEvent);
  });

  afterEach(() => {
    cleanup();
    vi.unstubAllGlobals();
  });

  it("renders nothing when strokePaths is empty", async () => {
    const { container } = await renderWriteSection("木", []);
    expect(container).toBeEmptyDOMElement();
  });

  it("stays collapsed with static StrokeOrderDiagram by default and toggles cleanly with Escape", async () => {
    const user = userEvent.setup();
    await renderWriteSection("木", KI_PATHS);

    const writeButton = screen.getByRole("button", { name: "Write" });
    expect(writeButton).toHaveAttribute("aria-expanded", "false");
    expect(screen.queryByRole("img", { name: "Writing practice canvas for 木" })).toBeNull();

    // Collapsed cells are static list items (no interactive jump buttons, no split wrapper).
    const collapsedList = screen.getByRole("list", { name: "Step-by-step stroke order for 木" });
    expect(within(collapsedList).queryAllByRole("button")).toHaveLength(0);
    expect(document.querySelector(".stroke-order-practice-split")).toBeNull();

    // Expand practice well: single toggle becomes "Close" (no duplicate "Done" button).
    await user.click(writeButton);
    const closeButton = screen.getByRole("button", { name: "Close" });
    expect(closeButton).toHaveAttribute("aria-expanded", "true");
    expect(screen.queryByRole("button", { name: "Done" })).toBeNull();
    expect(document.querySelector(".stroke-order-practice-split")).not.toBeNull();

    const canvas = screen.getByRole("img", { name: "Writing practice canvas for 木" });
    expect(canvas).not.toHaveAttribute("style");

    // Step cells stay static & highlight-only (no buttons), synced to active stroke 1.
    const expandedList = screen.getByRole("list", { name: "Step-by-step stroke order for 木" });
    const items = within(expandedList).getAllByRole("listitem");
    expect(items).toHaveLength(4);
    expect(within(expandedList).queryAllByRole("button")).toHaveLength(0);
    expect(items[0]).toHaveAttribute("aria-current", "step");
    expect(items[0]).toHaveAttribute("data-practice-state", "active");
    expect(items[1]).not.toHaveAttribute("data-practice-state");

    // Escape inside the well collapses it and restores focus to the header toggle.
    const hintButton = screen.getByRole("button", { name: "Hint" });
    hintButton.focus();
    await user.keyboard("{Escape}");
    const reopened = screen.getByRole("button", { name: "Write" });
    expect(reopened).toHaveAttribute("aria-expanded", "false");
    expect(reopened).toHaveFocus();
  });

  it("supports Hint, Clear, Snap strokes persistence, highlight syncing, and completion", async () => {
    const user = userEvent.setup();
    await renderWriteSection("木", KI_PATHS);

    await user.click(screen.getByRole("button", { name: "Write" }));

    const list = screen.getByRole("list", { name: "Step-by-step stroke order for 木" });
    const items = within(list).getAllByRole("listitem");

    // Counter starts at 0 / 4; Hint reveals guide and disables itself.
    expect(screen.getByText("0 / 4")).toBeInTheDocument();
    const hintButton = screen.getByRole("button", { name: "Hint" });
    expect(hintButton).toHaveAttribute("title", "Show the current stroke");
    await user.click(hintButton);
    expect(hintButton).toBeDisabled();
    expect(document.querySelector(".stroke-canvas-guide-next")).not.toBeNull();
    expect(document.querySelector(".stroke-canvas-start-dot")).not.toBeNull();

    // Draw strokes 1 & 2 of 木 to advance highlight states cleanly.
    const canvas = screen.getByRole("img", { name: "Writing practice canvas for 木" });
    const svg = canvas.querySelector("svg") as SVGSVGElement;
    mockSvgRect(svg);

    drawStroke(svg, [19.5, 39.86], [87.12, 36.65]);
    expect(screen.getByText("1 / 4")).toBeInTheDocument();
    expect(items[0]).toHaveAttribute("data-practice-state", "done");
    expect(items[1]).toHaveAttribute("data-practice-state", "active");
    expect(items[1]).toHaveAttribute("aria-current", "step");
    expect(hintButton).not.toBeDisabled();

    drawStroke(svg, [51.75, 10.5], [53.5, 98.75]);
    expect(screen.getByText("2 / 4")).toBeInTheDocument();
    expect(items[1]).toHaveAttribute("data-practice-state", "done");
    expect(items[2]).toHaveAttribute("data-practice-state", "active");

    // Toggle Snap strokes and verify localStorage persistence.
    const snapCheckbox = screen.getByRole("checkbox", { name: "Snap strokes" });
    expect(snapCheckbox).toBeChecked();
    await user.click(snapCheckbox);
    expect(snapCheckbox).not.toBeChecked();
    await waitFor(() =>
      expect(backingStore.get(WRITING_PREFERENCES_STORAGE_KEY)).toBe(
        '{"snapAcceptedStrokes":false,"handedness":"right","focusCanvas":false}',
      ),
    );
    expect(document.querySelectorAll(".stroke-canvas-accepted-freehand")).toHaveLength(2);

    // Draw remaining two strokes (3 & 4) to reach completion.
    drawStroke(svg, [50.75, 39.5], [15.75, 80.25]);
    expect(screen.getByText("3 / 4")).toBeInTheDocument();

    drawStroke(svg, [54.5, 39], [93.75, 79.25]);
    expect(screen.getByText("4 / 4")).toBeInTheDocument();
    expect(screen.getByText("Complete")).toBeInTheDocument();
    expect(items[3]).toHaveAttribute("data-practice-state", "done");

    // Practice again resets cleanly to 0 / 4 and restores step 1 highlight.
    await user.click(screen.getByRole("button", { name: "Practice again" }));
    expect(screen.getByText("0 / 4")).toBeInTheDocument();
    expect(screen.queryByText("Complete")).toBeNull();
    expect(items[0]).toHaveAttribute("data-practice-state", "active");
    expect(items[3]).not.toHaveAttribute("data-practice-state");
  });

  it("switches Try / Guided / Trace presets, disables redundant Hint, and opens mode info popover", async () => {
    const user = userEvent.setup();
    await renderWriteSection("木", KI_PATHS);

    await user.click(screen.getByRole("button", { name: "Write" }));

    const tryRadio = screen.getByRole("radio", { name: "Try" });
    const guidedRadio = screen.getByRole("radio", { name: "Guided" });
    const traceRadio = screen.getByRole("radio", { name: "Trace" });
    const hintButton = screen.getByRole("button", { name: "Hint" });

    // Default Try preset: blank canvas, Hint enabled, tooltips present.
    expect(tryRadio).toHaveAttribute("aria-checked", "true");
    expect(tryRadio).toHaveAttribute("title", "Blank canvas — use Hint when stuck");
    expect(guidedRadio).toHaveAttribute("title", "Shows the next stroke outline and start point");
    expect(traceRadio).toHaveAttribute("title", "Shows all remaining strokes faintly to trace");
    expect(hintButton).not.toBeDisabled();
    expect(document.querySelectorAll(".stroke-canvas-guide")).toHaveLength(0);

    // Guided preset shows only current stroke + disables redundant Hint.
    await user.click(guidedRadio);
    expect(guidedRadio).toHaveAttribute("aria-checked", "true");
    expect(hintButton).toBeDisabled();
    expect(document.querySelectorAll(".stroke-canvas-guide-next")).toHaveLength(1);
    expect(document.querySelectorAll(".stroke-canvas-guide-faint")).toHaveLength(0);
    expect(document.querySelector(".stroke-canvas-start-dot")).not.toBeNull();

    // Trace preset shows current stroke + remaining strokes faintly.
    await user.click(traceRadio);
    expect(traceRadio).toHaveAttribute("aria-checked", "true");
    expect(hintButton).toBeDisabled();
    expect(document.querySelectorAll(".stroke-canvas-guide-next")).toHaveLength(1);
    expect(document.querySelectorAll(".stroke-canvas-guide-faint")).toHaveLength(3);

    // Info popover opens calmly and Escape closes only the popover (well stays expanded).
    const infoTrigger = screen.getByRole("button", { name: "About writing practice modes" });
    await user.click(infoTrigger);
    expect(screen.getByText("Shows all remaining strokes faintly to trace")).toBeInTheDocument();
    await user.keyboard("{Escape}");
    expect(screen.getByRole("button", { name: "Close" })).toHaveAttribute("aria-expanded", "true");
  });

  it("renders German localization strings cleanly", async () => {
    const user = userEvent.setup();
    await renderWriteSection("木", KI_PATHS, "de");

    await user.click(screen.getByRole("button", { name: "Schreiben" }));
    expect(screen.getByRole("button", { name: "Schließen" })).toBeInTheDocument();
    expect(screen.getByRole("radio", { name: "Frei" })).toBeInTheDocument();
    expect(screen.getByRole("radio", { name: "Geführt" })).toBeInTheDocument();
    expect(screen.getByRole("radio", { name: "Nachzeichnen" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Hinweis" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Leeren" })).toBeInTheDocument();
    expect(screen.getByRole("checkbox", { name: "Striche einrasten" })).toBeInTheDocument();
    expect(screen.getByText("Schritt 1 von 4")).toHaveClass("visually-hidden");
    expect(screen.getByRole("button", { name: "Zeichenfläche fokussieren" })).toBeInTheDocument();
  });

  it("toggles icon-only Focus Canvas mode with two-step Escape and resets on close", async () => {
    const user = userEvent.setup();
    const { container } = await renderWriteSection("木", KI_PATHS);

    const writeBtn = screen.getByRole("button", { name: "Write" });
    await user.click(writeBtn);

    const closeBtn = screen.getByRole("button", { name: "Close" });
    const well = container.querySelector(".kanji-write-well") as HTMLElement;
    expect(well).not.toHaveAttribute("data-focus-canvas");
    expect(well).not.toHaveAttribute("role");

    const focusBtn = screen.getByRole("button", { name: "Focus canvas" });
    expect(focusBtn.textContent).toBe("");
    expect(focusBtn).toHaveAttribute("aria-pressed", "false");
    await user.click(focusBtn);

    expect(well).toHaveAttribute("data-focus-canvas", "true");
    expect(well).toHaveAttribute("role", "dialog");
    expect(well).toHaveAttribute("aria-modal", "true");
    expect(well).toHaveAttribute("aria-label", "Write");
    const exitBtn = screen.getByRole("button", { name: "Exit focus" });
    expect(exitBtn).toHaveAttribute("aria-pressed", "true");
    expect(exitBtn).toHaveFocus();

    // Window Escape with focus on document.body exits Focus Canvas cleanly
    exitBtn.blur();
    fireEvent.keyDown(window, { key: "Escape" });
    expect(well).not.toHaveAttribute("data-focus-canvas");
    expect(container.querySelector(".kanji-write-well")).not.toBeNull();
    expect(screen.getByRole("button", { name: "Focus canvas" })).toHaveFocus();

    // Closing the well while Focus Canvas is active resets Focus Canvas on reopen
    await user.click(screen.getByRole("button", { name: "Focus canvas" }));
    expect(well).toHaveAttribute("data-focus-canvas", "true");
    fireEvent.click(closeBtn);
    expect(container.querySelector(".kanji-write-well")).toBeNull();

    await user.click(screen.getByRole("button", { name: "Write" }));
    const reopenedWell = container.querySelector(".kanji-write-well") as HTMLElement;
    expect(reopenedWell).not.toHaveAttribute("data-focus-canvas");

    // Two-step Escape inside well exits Focus Canvas first, then closes well
    await user.click(screen.getByRole("button", { name: "Focus canvas" }));
    expect(reopenedWell).toHaveAttribute("data-focus-canvas", "true");

    fireEvent.keyDown(reopenedWell, { key: "Escape" });
    expect(reopenedWell).not.toHaveAttribute("data-focus-canvas");
    expect(container.querySelector(".kanji-write-well")).not.toBeNull();
    expect(screen.getByRole("button", { name: "Focus canvas" })).toHaveFocus();

    fireEvent.keyDown(reopenedWell, { key: "Escape" });
    expect(container.querySelector(".kanji-write-well")).toBeNull();
    expect(screen.getByRole("button", { name: "Write" })).toHaveFocus();
  });
});
