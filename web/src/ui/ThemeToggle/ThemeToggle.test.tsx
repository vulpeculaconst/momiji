import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { COLOR_SCHEME_STORAGE_KEY } from "@momiji/core/theme";
import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { ThemeToggle } from "./ThemeToggle";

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

describe("ThemeToggle", () => {
  beforeEach(() => {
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
    vi.restoreAllMocks();
    for (const m of document.head.querySelectorAll('meta[name="color-scheme"]')) {
      m.remove();
    }
  });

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

    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    render(
      <I18nextProvider i18n={i18n}>
        <ThemeToggle />
      </I18nextProvider>,
    );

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

  it("passes vitest-axe in light and dark states", async () => {
    Object.defineProperty(window, "matchMedia", {
      writable: true,
      value: vi.fn().mockImplementation((query: string) => ({
        matches: false,
        media: query,
        addEventListener: vi.fn(),
        removeEventListener: vi.fn(),
      })),
    });

    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    const { container } = render(
      <I18nextProvider i18n={i18n}>
        <ThemeToggle />
      </I18nextProvider>,
    );

    expect(await axe(container)).toHaveNoViolations();

    fireEvent.click(screen.getByRole("button", { name: "Dark theme" }));
    expect(await axe(container)).toHaveNoViolations();
  });
});
