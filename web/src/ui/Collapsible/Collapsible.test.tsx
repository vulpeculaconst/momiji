import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import type { ReactNode } from "react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { Collapsible } from "./Collapsible";

async function renderWithI18n(ui: ReactNode) {
  const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
  return render(<I18nextProvider i18n={i18n}>{ui}</I18nextProvider>);
}

function stubScrollHeight(height: number) {
  Object.defineProperty(HTMLElement.prototype, "scrollHeight", {
    configurable: true,
    get() {
      return this.classList.contains("momiji-collapsible-content") ? height : 0;
    },
  });
}

describe("Collapsible", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
    Reflect.deleteProperty(HTMLElement.prototype, "scrollHeight");
    Reflect.deleteProperty(HTMLElement.prototype, "clientHeight");
    Reflect.deleteProperty(HTMLElement.prototype, "getBoundingClientRect");
  });

  it("omits toggle and collapsed state when content fits within cap + hysteresis", async () => {
    stubScrollHeight(200); // <= 176 (md) + 48 (hysteresis) = 224
    const { container } = await renderWithI18n(
      <Collapsible>
        <p>Short deck description.</p>
      </Collapsible>,
    );
    expect(screen.queryByRole("button", { name: "Show more" })).not.toBeInTheDocument();
    expect(container.querySelector("[data-overflow]")).not.toBeInTheDocument();
    expect(container.querySelector("[data-collapsed]")).not.toBeInTheDocument();
    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();
  });

  it("collapses overflowing content, toggles expanded state, and resets on resetKey change", async () => {
    stubScrollHeight(420);
    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    const { container, rerender } = render(
      <I18nextProvider i18n={i18n}>
        <Collapsible resetKey="deck-1">
          <p>Long syllabus description.</p>
        </Collapsible>
      </I18nextProvider>,
    );

    const content = container.querySelector(".momiji-collapsible-content") as HTMLElement;
    expect(content).toHaveAttribute("data-overflow", "true");
    expect(content).toHaveAttribute("data-collapsed", "true");

    const toggle = screen.getByRole("button", { name: "Show more" });
    expect(toggle).toHaveAttribute("aria-expanded", "false");
    expect(toggle).toHaveAttribute("aria-controls", content.id);
    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();

    fireEvent.click(toggle);
    expect(content).toHaveAttribute("data-overflow", "true");
    expect(content).not.toHaveAttribute("data-collapsed");
    expect(screen.getByRole("button", { name: "Show less" })).toHaveAttribute(
      "aria-expanded",
      "true",
    );
    expect(await axe(container)).toHaveNoViolations();

    // Changing resetKey collapses back to default.
    rerender(
      <I18nextProvider i18n={i18n}>
        <Collapsible resetKey="deck-2">
          <p>Different syllabus description.</p>
        </Collapsible>
      </I18nextProvider>,
    );
    expect(content).toHaveAttribute("data-collapsed", "true");
    expect(screen.getByRole("button", { name: "Show more" })).toHaveAttribute(
      "aria-expanded",
      "false",
    );
  });

  it("auto-expands when focus lands on a clipped descendant link", async () => {
    stubScrollHeight(420);
    Object.defineProperty(HTMLElement.prototype, "clientHeight", {
      configurable: true,
      get() {
        return this.classList.contains("momiji-collapsible-content") ? 176 : 0;
      },
    });
    const { container } = await renderWithI18n(
      <Collapsible>
        <p>Intro</p>
        <a href="/lexicon/kanji/k_1">Clipped link</a>
      </Collapsible>,
    );
    const content = container.querySelector(".momiji-collapsible-content") as HTMLElement;
    const link = screen.getByRole("link", { name: "Clipped link" });
    Object.defineProperty(link, "offsetTop", { configurable: true, value: 260 });
    Object.defineProperty(link, "offsetHeight", { configurable: true, value: 24 });

    expect(content).toHaveAttribute("data-collapsed", "true");
    fireEvent.focus(link);
    expect(content).not.toHaveAttribute("data-collapsed");
    expect(screen.getByRole("button", { name: "Show less" })).toHaveAttribute(
      "aria-expanded",
      "true",
    );
  });

  it("auto-expands when focus lands inside the bottom 48px fade zone", async () => {
    stubScrollHeight(420);
    Object.defineProperty(HTMLElement.prototype, "clientHeight", {
      configurable: true,
      get() {
        return this.classList.contains("momiji-collapsible-content") ? 176 : 0;
      },
    });
    const { container } = await renderWithI18n(
      <Collapsible>
        <p>Intro</p>
        <a href="/lexicon/kanji/k_2">Faded link</a>
      </Collapsible>,
    );
    const content = container.querySelector(".momiji-collapsible-content") as HTMLElement;
    const link = screen.getByRole("link", { name: "Faded link" });
    // Bottom edge is 164px, inside the 128..176px mask fade zone (176 - 48 = 128).
    Object.defineProperty(link, "offsetTop", { configurable: true, value: 140 });
    Object.defineProperty(link, "offsetHeight", { configurable: true, value: 24 });

    expect(content).toHaveAttribute("data-collapsed", "true");
    fireEvent.focus(link);
    expect(content).not.toHaveAttribute("data-collapsed");
    expect(screen.getByRole("button", { name: "Show less" })).toHaveAttribute(
      "aria-expanded",
      "true",
    );
  });

  it("supports custom toggleLabel, renderToggle, and controlled expanded state", async () => {
    stubScrollHeight(420);
    const onExpandedChange = vi.fn();

    const { unmount } = await renderWithI18n(
      <Collapsible
        toggleLabel={({ expanded }) => (expanded ? "Collapse notes" : "Read all notes")}
        expanded={false}
        onExpandedChange={onExpandedChange}
      >
        <p>Notes</p>
      </Collapsible>,
    );
    fireEvent.click(screen.getByRole("button", { name: "Read all notes" }));
    expect(onExpandedChange).toHaveBeenCalledWith(true);
    unmount();

    await renderWithI18n(
      <Collapsible
        renderToggle={({ expanded, contentId, toggle }) => (
          <button
            type="button"
            className="custom-toggle"
            aria-expanded={expanded}
            aria-controls={contentId}
            onClick={toggle}
          >
            {expanded ? "Custom less" : "Custom more"}
          </button>
        )}
      >
        <p>Body</p>
      </Collapsible>,
    );
    const custom = screen.getByRole("button", { name: "Custom more" });
    expect(custom).toHaveClass("custom-toggle");
    fireEvent.click(custom);
    expect(screen.getByRole("button", { name: "Custom less" })).toHaveAttribute(
      "aria-expanded",
      "true",
    );
  });

  it("uses WAAPI progressive fallback when interpolate-size is unsupported", async () => {
    stubScrollHeight(420);
    vi.stubGlobal("CSS", {
      supports: vi.fn((prop: string, value: string) => {
        if (prop === "interpolate-size" && value === "allow-keywords") {
          return false;
        }
        return false;
      }),
    });
    const originalGetBoundingClientRect = HTMLElement.prototype.getBoundingClientRect;
    Object.defineProperty(HTMLElement.prototype, "getBoundingClientRect", {
      configurable: true,
      value(this: HTMLElement) {
        if (this.classList.contains("momiji-collapsible-content")) {
          const height = this.getAttribute("data-collapsed") === "true" ? 176 : 420;
          return { height, width: 320, top: 0, left: 0, right: 320, bottom: height, x: 0, y: 0 };
        }
        return originalGetBoundingClientRect.call(this);
      },
    });

    const { container } = await renderWithI18n(
      <Collapsible>
        <p>Long syllabus description.</p>
      </Collapsible>,
    );
    const content = container.querySelector(".momiji-collapsible-content") as HTMLElement;
    const animateMock = vi.fn(
      () => ({ cancel: vi.fn(), onfinish: null, oncancel: null }) as unknown as Animation,
    );
    content.animate = animateMock;

    fireEvent.click(screen.getByRole("button", { name: "Show more" }));
    expect(animateMock).toHaveBeenCalledTimes(1);
    expect(animateMock).toHaveBeenLastCalledWith([{ blockSize: "176px" }, { blockSize: "420px" }], {
      duration: 260,
      easing: "cubic-bezier(0.22, 1, 0.36, 1)",
    });
    expect(container.querySelectorAll("[style]")).toHaveLength(0);

    fireEvent.click(screen.getByRole("button", { name: "Show less" }));
    expect(animateMock).toHaveBeenCalledTimes(2);
    expect(animateMock).toHaveBeenLastCalledWith([{ blockSize: "420px" }, { blockSize: "176px" }], {
      duration: 180,
      easing: "cubic-bezier(0.22, 1, 0.36, 1)",
    });
    expect(container.querySelectorAll("[style]")).toHaveLength(0);
  });

  it("skips WAAPI fallback when prefers-reduced-motion matches or interpolate-size is supported", async () => {
    stubScrollHeight(420);
    const originalGetBoundingClientRect = HTMLElement.prototype.getBoundingClientRect;
    Object.defineProperty(HTMLElement.prototype, "getBoundingClientRect", {
      configurable: true,
      value(this: HTMLElement) {
        if (this.classList.contains("momiji-collapsible-content")) {
          const height = this.getAttribute("data-collapsed") === "true" ? 176 : 420;
          return { height, width: 320, top: 0, left: 0, right: 320, bottom: height, x: 0, y: 0 };
        }
        return originalGetBoundingClientRect.call(this);
      },
    });

    vi.stubGlobal("CSS", { supports: vi.fn(() => false) });
    const matchMediaMock = vi.fn(() => ({ matches: true }));
    vi.stubGlobal("matchMedia", matchMediaMock);

    const { container, unmount } = await renderWithI18n(
      <Collapsible>
        <p>Long syllabus description.</p>
      </Collapsible>,
    );
    const content = container.querySelector(".momiji-collapsible-content") as HTMLElement;
    const animateMock = vi.fn(
      () => ({ cancel: vi.fn(), onfinish: null, oncancel: null }) as unknown as Animation,
    );
    content.animate = animateMock;

    fireEvent.click(screen.getByRole("button", { name: "Show more" }));
    expect(animateMock).not.toHaveBeenCalled();
    unmount();

    vi.stubGlobal(
      "matchMedia",
      vi.fn(() => ({ matches: false })),
    );
    vi.stubGlobal("CSS", {
      supports: vi.fn((prop: string, value: string) => {
        return prop === "interpolate-size" && value === "allow-keywords";
      }),
    });

    const second = await renderWithI18n(
      <Collapsible>
        <p>Long syllabus description.</p>
      </Collapsible>,
    );
    const secondContent = second.container.querySelector(
      ".momiji-collapsible-content",
    ) as HTMLElement;
    const secondAnimateMock = vi.fn(
      () => ({ cancel: vi.fn(), onfinish: null, oncancel: null }) as unknown as Animation,
    );
    secondContent.animate = secondAnimateMock;

    fireEvent.click(screen.getByRole("button", { name: "Show more" }));
    expect(secondAnimateMock).not.toHaveBeenCalled();
  });
});
