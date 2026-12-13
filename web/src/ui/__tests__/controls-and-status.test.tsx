import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { COLOR_SCHEME_STORAGE_KEY } from "@momiji/core/theme";
import { act, cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { type ReactElement, useState } from "react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  Icon,
  LocaleSwitcher,
  PwaStatus,
  StrokeRangeSlider,
  ThemeToggle,
  ToastProvider,
  useToast,
} from "../index";

let mockNeedRefresh = false;
const mockUpdateServiceWorker = vi.fn(async () => {});
let mockRegistration: ServiceWorkerRegistration | undefined;

vi.mock("virtual:pwa-register/react", () => ({
  useRegisterSW: (options?: {
    onRegisteredSW?: (swUrl: string, registration: ServiceWorkerRegistration | undefined) => void;
  }) => {
    options?.onRegisteredSW?.("/sw.js", mockRegistration);
    return {
      needRefresh: [mockNeedRefresh, vi.fn()],
      offlineReady: [false, vi.fn()],
      updateServiceWorker: mockUpdateServiceWorker,
    };
  },
}));

async function renderWithI18n(ui: ReactElement, lng: "en" | "de" = "en") {
  const i18n = await createI18nInstance({
    lng,
    plugins: [initReactI18next],
  });
  return {
    i18n,
    ...render(<I18nextProvider i18n={i18n}>{ui}</I18nextProvider>),
  };
}

function StrokeRangeHarness() {
  const [min, setMin] = useState<number | undefined>(undefined);
  const [max, setMax] = useState<number | undefined>(undefined);
  return (
    <StrokeRangeSlider
      minBound={1}
      maxBound={30}
      minValue={min}
      maxValue={max}
      minAriaLabel="Minimum strokes"
      maxAriaLabel="Maximum strokes"
      rangeSummary={`${min ?? 1}–${max ?? 30} strokes`}
      onChange={(nextMin, nextMax) => {
        setMin(nextMin);
        setMax(nextMax);
      }}
    />
  );
}

function ToastHarness() {
  const toast = useToast();
  return (
    <>
      <button type="button" onClick={() => toast.show("Saved entry", "success")}>
        Show success
      </button>
      <button type="button" onClick={() => toast.show("Failed sync", "error")}>
        Show error
      </button>
      <button type="button" onClick={() => toast.show("Notice", "info")}>
        Show info
      </button>
    </>
  );
}

function BadToastConsumer() {
  useToast();
  return null;
}

function createMemoryStorage(): Storage {
  const store = new Map<string, string>();
  return {
    get length() {
      return store.size;
    },
    clear: () => store.clear(),
    getItem: (key) => store.get(key) ?? null,
    key: (index) => Array.from(store.keys())[index] ?? null,
    removeItem: (key) => {
      store.delete(key);
    },
    setItem: (key, value) => {
      store.set(key, value);
    },
  };
}

describe("Additional UI Primitives (ThemeToggle, LocaleSwitcher, StrokeRangeSlider, Toast, PwaStatus, Icon)", () => {
  beforeEach(() => {
    mockNeedRefresh = false;
    mockRegistration = undefined;
    mockUpdateServiceWorker.mockClear();
    const storage = createMemoryStorage();
    Object.defineProperty(globalThis, "localStorage", {
      configurable: true,
      writable: true,
      value: storage,
    });
    Object.defineProperty(window, "localStorage", {
      configurable: true,
      writable: true,
      value: storage,
    });
  });

  afterEach(() => {
    cleanup();
    vi.useRealTimers();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
    for (const m of document.head.querySelectorAll('meta[name="color-scheme"]')) {
      m.remove();
    }
  });

  describe("ThemeToggle", () => {
    it("toggles color scheme override, persists to localStorage, syncs meta tag, and responds to OS media changes", async () => {
      const meta = document.createElement("meta");
      meta.name = "color-scheme";
      meta.content = "light dark";
      document.head.appendChild(meta);

      let mediaListener: ((e: MediaQueryListEvent) => void) | undefined;
      Object.defineProperty(window, "matchMedia", {
        writable: true,
        value: vi.fn().mockImplementation((query: string) => ({
          matches: false,
          media: query,
          addEventListener: (_type: string, cb: (e: MediaQueryListEvent) => void) => {
            mediaListener = cb;
          },
          removeEventListener: vi.fn(),
        })),
      });

      await renderWithI18n(<ThemeToggle />);
      const btn = screen.getByRole("button", { name: "Dark theme" });
      expect(btn).toHaveAttribute("aria-pressed", "false");
      expect(btn).toHaveAttribute("data-scheme", "light");

      // Click switches from light -> dark override.
      fireEvent.click(btn);
      expect(btn).toHaveAttribute("aria-pressed", "true");
      expect(btn).toHaveAttribute("data-scheme", "dark");
      expect(localStorage.getItem(COLOR_SCHEME_STORAGE_KEY)).toBe("dark");
      expect(meta.content).toBe("dark");

      // Click again switches back to light override (or null when OS is light).
      fireEvent.click(btn);
      expect(btn).toHaveAttribute("aria-pressed", "false");
      expect(btn).toHaveAttribute("data-scheme", "light");

      // OS switches to dark while no override is stored -> ThemeToggle follows OS.
      act(() => {
        mediaListener?.({ matches: true } as MediaQueryListEvent);
      });
      expect(btn).toHaveAttribute("aria-pressed", "true");
      expect(btn).toHaveAttribute("data-scheme", "dark");
    });
  });

  describe("LocaleSwitcher", () => {
    it("switches active locale and updates aria-current", async () => {
      const { i18n } = await renderWithI18n(<LocaleSwitcher />, "en");
      const changeSpy = vi.spyOn(i18n, "changeLanguage");

      const group = screen.getByRole("group", { name: "Language" });
      expect(group).toBeInTheDocument();

      const enBtn = screen.getByRole("button", { name: "EN (English)" });
      const deBtn = screen.getByRole("button", { name: "DE (Deutsch)" });
      expect(enBtn).toHaveAttribute("aria-current", "true");
      expect(deBtn).not.toHaveAttribute("aria-current");

      // Clicking already-active EN does not re-trigger changeLanguage.
      fireEvent.click(enBtn);
      expect(changeSpy).not.toHaveBeenCalled();

      // Clicking DE switches language.
      fireEvent.click(deBtn);
      expect(changeSpy).toHaveBeenCalledWith("de");
      await waitFor(() => {
        expect(deBtn).toHaveAttribute("aria-current", "true");
      });
    });
  });

  describe("StrokeRangeSlider", () => {
    it("updates CSSOM range variables, clamps crossing bounds, and collapses full bounds to undefined", () => {
      const { container } = render(<StrokeRangeHarness />);
      const trackWrap = container.querySelector(".stroke-range-track-wrap") as HTMLElement;
      const minInput = screen.getByRole("slider", { name: "Minimum strokes" });
      const maxInput = screen.getByRole("slider", { name: "Maximum strokes" });

      expect(trackWrap.style.getPropertyValue("--range-start")).toBe("0%");
      expect(trackWrap.style.getPropertyValue("--range-end")).toBe("100%");
      expect(screen.getByText("1–30 strokes")).toBeInTheDocument();

      // Narrow min to 5 and max to 15.
      fireEvent.change(minInput, { target: { value: "5" } });
      fireEvent.change(maxInput, { target: { value: "15" } });
      expect(screen.getByText("5–15 strokes")).toBeInTheDocument();

      // Attempting to drag min past max clamps to 15.
      fireEvent.change(minInput, { target: { value: "22" } });
      expect(screen.getByText("15–15 strokes")).toBeInTheDocument();

      // Resetting both ends back to minBound/maxBound restores full range.
      fireEvent.change(minInput, { target: { value: "1" } });
      fireEvent.change(maxInput, { target: { value: "30" } });
      expect(screen.getByText("1–30 strokes")).toBeInTheDocument();
      expect(trackWrap.style.getPropertyValue("--range-start")).toBe("0%");
      expect(trackWrap.style.getPropertyValue("--range-end")).toBe("100%");
    });
  });

  describe("ToastProvider & useToast", () => {
    it("throws when useToast is called outside ToastProvider", () => {
      expect(() => render(<BadToastConsumer />)).toThrow(
        "useToast must be used within ToastProvider",
      );
    });

    it("shows, announces, caps at 4, and dismisses toasts via button and Escape while respecting open dialogs", async () => {
      await renderWithI18n(
        <ToastProvider>
          <ToastHarness />
        </ToastProvider>,
      );

      fireEvent.click(screen.getByRole("button", { name: "Show success" }));
      const region = screen.getByRole("region", { name: "Notifications" });
      expect(region).toBeInTheDocument();
      expect(screen.getByText("Saved entry")).toBeInTheDocument();
      expect(document.querySelector(".toast")).toHaveAttribute("data-level", "success");

      // Error toast triggers alert live region.
      fireEvent.click(screen.getByRole("button", { name: "Show error" }));
      expect(screen.getByText("Failed sync")).toBeInTheDocument();

      // Escape dismisses newest toast ("Failed sync").
      fireEvent.keyDown(document, { key: "Escape" });
      expect(screen.queryByText("Failed sync")).not.toBeInTheDocument();
      expect(screen.getByText("Saved entry")).toBeInTheDocument();

      // Open dialog blocks global Escape dismissal of toasts.
      const dialog = document.createElement("dialog");
      dialog.setAttribute("open", "");
      document.body.appendChild(dialog);
      fireEvent.keyDown(document, { key: "Escape" });
      expect(screen.getByText("Saved entry")).toBeInTheDocument();
      dialog.remove();

      // Dismiss via close button.
      fireEvent.click(screen.getByRole("button", { name: "Dismiss notification: Saved entry" }));
      expect(screen.queryByText("Saved entry")).not.toBeInTheDocument();

      // Enqueue > 4 toasts caps active count at 4.
      for (let i = 0; i < 5; i++) {
        fireEvent.click(screen.getByRole("button", { name: "Show info" }));
      }
      expect(document.querySelectorAll(".toast")).toHaveLength(4);
    });
  });

  describe("PwaStatus", () => {
    it("tracks offline/online status, throttles SW update checks on visibilitychange, and triggers updateServiceWorker", async () => {
      const updateSpy = vi.fn(async () => {});
      mockRegistration = { update: updateSpy } as unknown as ServiceWorkerRegistration;

      Object.defineProperty(navigator, "onLine", { configurable: true, value: true });
      const { container, rerender } = await renderWithI18n(<PwaStatus />);
      expect(container).toBeEmptyDOMElement();

      // Going offline shows status badge.
      act(() => {
        window.dispatchEvent(new Event("offline"));
      });
      expect(screen.getByRole("status")).toHaveTextContent("Offline");

      // Going online hides badge and forces SW update check.
      act(() => {
        window.dispatchEvent(new Event("online"));
      });
      expect(screen.queryByRole("status")).not.toBeInTheDocument();
      expect(updateSpy).toHaveBeenCalledTimes(1);

      // Immediate visibilitychange is throttled (< 15 min).
      Object.defineProperty(document, "visibilityState", {
        configurable: true,
        value: "visible",
      });
      act(() => {
        document.dispatchEvent(new Event("visibilitychange"));
      });
      expect(updateSpy).toHaveBeenCalledTimes(1);

      // needRefresh renders update button and invokes updateServiceWorker(true).
      mockNeedRefresh = true;
      const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
      rerender(
        <I18nextProvider i18n={i18n}>
          <PwaStatus />
        </I18nextProvider>,
      );

      const updateBtn = screen.getByRole("button", { name: /Reload/i });
      fireEvent.click(updateBtn);
      expect(mockUpdateServiceWorker).toHaveBeenCalledWith(true);
    });
  });

  describe("Icon", () => {
    it("renders decorative icons as aria-hidden and labeled icons with role='img'", () => {
      const { container } = render(
        <>
          <Icon name="search" className="icon-sm" />
          <Icon name="bookmark-hanko-empty" label="No bookmarks" />
        </>,
      );

      const svgs = container.querySelectorAll("svg");
      expect(svgs).toHaveLength(2);
      expect(svgs[0]).toHaveAttribute("aria-hidden", "true");
      expect(svgs[0]).not.toHaveAttribute("role");
      expect(screen.getByRole("img", { name: "No bookmarks" })).toHaveAttribute(
        "viewBox",
        "0 0 72 72",
      );
    });
  });
});
