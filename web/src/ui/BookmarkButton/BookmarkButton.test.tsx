import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import { type ReactElement, useState } from "react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { BookmarkButton } from "./BookmarkButton";
import { BookmarkShubunBadge } from "./BookmarkShubunBadge";

function mockMatchMedia(reducedMotion: boolean) {
  Object.defineProperty(window, "matchMedia", {
    writable: true,
    value: vi.fn().mockImplementation((query: string) => ({
      matches: query.includes("prefers-reduced-motion") ? reducedMotion : false,
      media: query,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
    })),
  });
}

async function renderWithI18n(ui: ReactElement) {
  const i18n = await createI18nInstance({
    lng: "en",
    plugins: [initReactI18next],
  });
  return render(<I18nextProvider i18n={i18n}>{ui}</I18nextProvider>);
}

function BookmarkToggleHarness({ initial = false }: { initial?: boolean }) {
  const [bookmarked, setBookmarked] = useState(initial);
  return <BookmarkButton bookmarked={bookmarked} onToggle={() => setBookmarked((prev) => !prev)} />;
}

describe("BookmarkButton & BookmarkShubunBadge", () => {
  beforeEach(() => {
    mockMatchMedia(false);
  });

  afterEach(() => {
    cleanup();
    vi.useRealTimers();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
    for (const canvas of document.querySelectorAll(".momiji-confetti-canvas")) {
      canvas.remove();
    }
  });

  it("animates Hanko stamp and no-ops Canvas 2D burst safely when Path2D is absent", async () => {
    vi.useFakeTimers();

    const { container } = await renderWithI18n(<BookmarkToggleHarness initial={false} />);
    const btn = screen.getByRole("button", { name: "Bookmark" });
    expect(btn).toHaveAttribute("aria-pressed", "false");
    expect(container.querySelector(".hanko-stamped-anim")).toBeNull();
    expect(document.querySelector(".momiji-confetti-canvas")).toBeNull();

    const iconWrapBefore = container.querySelector(".bookmark-button-icon");
    // Toggle false -> true triggers stamp animation and leaves no inline styles without remounting the icon span.
    fireEvent.click(btn);
    expect(container.querySelector(".bookmark-button-icon")).toBe(iconWrapBefore);
    expect(btn).toHaveAttribute("aria-pressed", "true");
    expect(btn).toHaveTextContent("Bookmarked");
    expect(container.querySelector(".hanko-stamped-anim")).not.toBeNull();
    expect(container.querySelector("[style]")).toBeNull();

    act(() => {
      vi.advanceTimersByTime(300);
    });
    expect(container.querySelector(".hanko-stamped-anim")).toBeNull();
  });

  it("mounts shared Canvas 2D momiji confetti without inline styles and unmounts when idle", async () => {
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

    const fillSpy = vi.fn();
    vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockImplementation(
      () =>
        ({
          setTransform: vi.fn(),
          clearRect: vi.fn(),
          save: vi.fn(),
          restore: vi.fn(),
          translate: vi.fn(),
          rotate: vi.fn(),
          scale: vi.fn(),
          fill: fillSpy,
          fillStyle: "",
          globalAlpha: 1,
        }) as unknown as CanvasRenderingContext2D,
    );

    await renderWithI18n(<BookmarkToggleHarness initial={false} />);
    fireEvent.click(screen.getByRole("button", { name: "Bookmark" }));

    const canvas = document.querySelector(".momiji-confetti-canvas");
    expect(canvas).not.toBeNull();
    expect(canvas).toHaveAttribute("aria-hidden", "true");
    expect(canvas).not.toHaveAttribute("style");
    expect(rafCallback).not.toBeNull();

    // First animation frame draws 14-18 maple leaf Path2D shapes.
    nowMs = 1120;
    act(() => {
      rafCallback?.(nowMs);
    });
    expect(fillSpy.mock.calls.length).toBeGreaterThanOrEqual(14);
    expect(fillSpy.mock.calls.length).toBeLessThanOrEqual(18);
    expect(document.querySelector(".momiji-confetti-canvas")).not.toBeNull();

    // Advance past ~1.25s lifetime so burst cleans up and unmounts canvas.
    nowMs = 2400;
    act(() => {
      rafCallback?.(nowMs);
    });
    expect(document.querySelector(".momiji-confetti-canvas")).toBeNull();
  });

  it("never animates on initial mount when already bookmarked and skips burst under prefers-reduced-motion", async () => {
    const first = await renderWithI18n(<BookmarkToggleHarness initial />);
    expect(first.container.querySelector(".hanko-stamped-anim")).toBeNull();
    expect(document.querySelector(".momiji-confetti-canvas")).toBeNull();
    cleanup();

    mockMatchMedia(true);
    vi.stubGlobal(
      "Path2D",
      class MockPath2D {
        d: string;
        constructor(d = "") {
          this.d = d;
        }
      },
    );
    const second = await renderWithI18n(<BookmarkToggleHarness initial={false} />);
    fireEvent.click(screen.getByRole("button", { name: "Bookmark" }));
    expect(screen.getByRole("button", { name: "Bookmarked" })).toHaveAttribute(
      "aria-pressed",
      "true",
    );
    expect(second.container.querySelector(".hanko-stamped-anim")).toBeNull();
    expect(document.querySelector(".momiji-confetti-canvas")).toBeNull();
  });

  it("does not trigger Hanko stamp or Canvas 2D burst when external bookmarked prop hydrates false -> true without user click", async () => {
    const rafSpy = vi.fn();
    vi.stubGlobal("requestAnimationFrame", rafSpy);
    vi.stubGlobal(
      "Path2D",
      class MockPath2D {
        d: string;
        constructor(d = "") {
          this.d = d;
        }
      },
    );

    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    const onToggle = vi.fn();
    const { container, rerender } = render(
      <I18nextProvider i18n={i18n}>
        <BookmarkButton bookmarked={false} onToggle={onToggle} />
      </I18nextProvider>,
    );

    rerender(
      <I18nextProvider i18n={i18n}>
        <BookmarkButton bookmarked={true} onToggle={onToggle} />
      </I18nextProvider>,
    );

    expect(screen.getByRole("button", { name: "Bookmarked" })).toHaveAttribute(
      "aria-pressed",
      "true",
    );
    expect(container.querySelector(".hanko-stamped-anim")).toBeNull();
    expect(document.querySelector(".momiji-confetti-canvas")).toBeNull();
    expect(rafSpy).not.toHaveBeenCalled();
  });

  it("handles negative dt, pre-birth staggered particles, dark theme detection, and caps rapid-click particles safely", async () => {
    Object.defineProperty(window, "matchMedia", {
      writable: true,
      value: vi.fn().mockImplementation((query: string) => ({
        matches: query.includes("prefers-color-scheme: dark"),
        media: query,
        addEventListener: vi.fn(),
        removeEventListener: vi.fn(),
      })),
    });

    let rafCallback: FrameRequestCallback | null = null;
    let nowMs = 1000;
    vi.spyOn(performance, "now").mockImplementation(() => nowMs);
    const rafSpy = vi.fn((cb: FrameRequestCallback) => {
      rafCallback = cb;
      return 1;
    });
    vi.stubGlobal("requestAnimationFrame", rafSpy);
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

    const fillStyles: string[] = [];
    const fillSpy = vi.fn();
    const ctxMock = {
      setTransform: vi.fn(),
      clearRect: vi.fn(),
      save: vi.fn(),
      restore: vi.fn(),
      translate: vi.fn(),
      rotate: vi.fn(),
      scale: vi.fn(),
      fill: () => {
        fillStyles.push(ctxMock.fillStyle);
        fillSpy();
      },
      fillStyle: "",
      globalAlpha: 1,
    };
    vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockImplementation(
      () => ctxMock as unknown as CanvasRenderingContext2D,
    );

    await renderWithI18n(<BookmarkToggleHarness initial={false} />);
    const btn = screen.getByRole("button");
    fireEvent.click(btn);

    // Frame timestamp slightly leads/lags behind performance.now() (negative dt) and precedes bornAt (age < 0).
    act(() => {
      rafCallback?.(995);
    });
    expect(fillSpy).not.toHaveBeenCalled();
    expect(document.querySelector(".momiji-confetti-canvas")).not.toBeNull();
    expect(rafSpy).toHaveBeenCalledTimes(2);

    // Once bornAt passes, dark pigments draw cleanly.
    act(() => {
      rafCallback?.(1120);
    });
    expect(fillSpy.mock.calls.length).toBeGreaterThanOrEqual(14);
    expect(fillSpy.mock.calls.length).toBeLessThanOrEqual(18);
    expect(
      fillStyles.every((c) => ["#F06E65", "#F2845C", "#D94B43", "#E06C80", "#C97A57"].includes(c)),
    ).toBe(true);

    // Rapid toggle bursts cap total active particles at 96.
    fillSpy.mockClear();
    nowMs = 1150;
    for (let i = 0; i < 8; i++) {
      fireEvent.click(btn); // -> false
      fireEvent.click(btn); // -> true (triggers burst)
    }

    act(() => {
      rafCallback?.(1250);
    });
    expect(fillSpy).toHaveBeenCalledTimes(96);

    // Advancing past lifetime tears down the canvas cleanly with no further rAF scheduling.
    const rafCallsBeforeCleanup = rafSpy.mock.calls.length;
    act(() => {
      rafCallback?.(2600);
    });
    expect(document.querySelector(".momiji-confetti-canvas")).toBeNull();
    expect(rafSpy).toHaveBeenCalledTimes(rafCallsBeforeCleanup);
  });

  it("renders BookmarkShubunBadge sizes, decorative mode, and visually-hidden label", async () => {
    const { container } = await renderWithI18n(
      <>
        <BookmarkShubunBadge size="sm" />
        <BookmarkShubunBadge size="xs" decorative label="Bookmarked" />
      </>,
    );

    expect(screen.getByRole("img", { name: "Bookmarked" })).toBeInTheDocument();
    const badges = container.querySelectorAll(".bookmark-shubun-badge");
    expect(badges).toHaveLength(2);
    expect(badges[0]).toHaveAttribute("data-size", "sm");
    expect(badges[1]).toHaveAttribute("data-size", "xs");
    expect(badges[1]?.querySelector("svg")).toHaveAttribute("aria-hidden", "true");
    expect(container.querySelector(".visually-hidden")).toHaveTextContent("Bookmarked");
    expect(container.querySelector("[style]")).toBeNull();
  });

  it("passes vitest-axe for unbookmarked, bookmarked, and BookmarkShubunBadge states", async () => {
    const { container } = await renderWithI18n(
      <>
        <BookmarkButton bookmarked={false} onToggle={vi.fn()} />
        <BookmarkButton bookmarked onToggle={vi.fn()} />
        <BookmarkShubunBadge size="sm" />
        <BookmarkShubunBadge size="xs" decorative label="Bookmarked" />
      </>,
    );

    expect(await axe(container)).toHaveNoViolations();
  });
});
