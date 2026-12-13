import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter } from "react-router";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { App } from "../App";
import { AppShell, ToastProvider, useToast } from "../ui";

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

function TriggerHarness() {
  const toast = useToast();
  return (
    <button type="button" onClick={() => toast.show("Saved entry", "success")}>
      Trigger toast
    </button>
  );
}

async function renderApp(initialEntries: string[] = ["/"]) {
  const i18n = await createI18nInstance({
    lng: "en",
    plugins: [initReactI18next],
  });
  const qc = new QueryClient({
    defaultOptions: {
      queries: { retry: false },
      mutations: { retry: false },
    },
  });

  return render(
    <I18nextProvider i18n={i18n}>
      <QueryClientProvider client={qc}>
        <MemoryRouter initialEntries={initialEntries}>
          <ToastProvider>
            <App />
          </ToastProvider>
        </MemoryRouter>
      </QueryClientProvider>
    </I18nextProvider>,
  );
}

function createMemoryStorage(): Storage {
  const store = new Map<string, string>();
  return {
    get length() {
      return store.size;
    },
    clear() {
      store.clear();
    },
    getItem(key: string) {
      return store.get(key) ?? null;
    },
    key(index: number) {
      return [...store.keys()][index] ?? null;
    },
    removeItem(key: string) {
      store.delete(key);
    },
    setItem(key: string, value: string) {
      store.set(key, String(value));
    },
  };
}

function jsonResponse(payload: unknown, status = 200): Response {
  return new Response(JSON.stringify(payload), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

function mockLexiconFetch({
  kanjiTotal = 2136,
  radicalsTotal = 214,
  requestedUrls,
}: {
  kanjiTotal?: number;
  radicalsTotal?: number;
  requestedUrls?: string[];
} = {}) {
  return vi.fn(async (input: RequestInfo | URL) => {
    const url = typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
    requestedUrls?.push(url);

    if (url.includes("/api/v1/auth/status")) {
      return jsonResponse({
        setupRequired: false,
        registrationMode: "invite",
        publicLexiconRead: true,
      });
    }

    if (url.includes("/api/v1/me")) {
      return jsonResponse({ code: "auth.unauthorized", message: "Authentication required." }, 401);
    }

    if (url.includes("/api/v1/lexicon/attributions")) {
      return jsonResponse({
        total: 2,
        items: [
          {
            key: "kanjidic2",
            name: "KANJIDIC2",
            holder: "Electronic Dictionary Research and Development Group",
            license: "CC BY-SA 4.0",
            licenseUrl: "https://creativecommons.org/licenses/by-sa/4.0/",
            sourceUrl: "https://www.edrdg.org/wiki/index.php/KANJIDIC_Project",
            notice: "Derived from KANJIDIC2.",
            adaptations: ["Normalized JLPT and Joyo metadata"],
            active: true,
            syncedAt: "2026-12-13T00:00:00Z",
          },
          {
            key: "radicals_catalog",
            name: "Momiji Radicals Catalog",
            holder: "Momiji Contributors",
            license: "CC BY-SA 4.0",
            licenseUrl: "https://creativecommons.org/licenses/by-sa/4.0/",
            sourceUrl: "embedded://radicals_catalog.json",
            notice: "Curated Kangxi radical names and variants.",
            adaptations: [],
            active: true,
            syncedAt: "2026-12-13T00:00:00Z",
          },
          {
            key: "kradfile",
            name: "KRADFILE",
            holder: "Electronic Dictionary Research and Development Group",
            license: "CC BY-SA 4.0",
            licenseUrl: "https://creativecommons.org/licenses/by-sa/4.0/",
            sourceUrl: "https://www.edrdg.org/wiki/index.php/KANJIDIC_Project",
            notice: "Unused decomposition source.",
            adaptations: [],
            active: false,
            syncedAt: null,
          },
        ],
      });
    }

    if (url.includes("/api/v1/kanji")) {
      return jsonResponse({
        total: kanjiTotal,
        items:
          kanjiTotal > 0
            ? [
                {
                  id: "k_hibiki",
                  character: "響",
                  codepoint: "U+97FF",
                  strokeCount: 20,
                  jlptLevel: 1,
                  joyoGrade: 8,
                  frequencyRank: 1120,
                  compositionType: "phono_semantic",
                  kangxiRadicalId: "rad_oto",
                  resolvedLocale: "en",
                  createdAt: "2026-12-13T00:00:00Z",
                  updatedAt: "2026-12-13T00:00:00Z",
                  meanings: [{ text: "echo", isPrimary: true, sortOrder: 0 }],
                  readings: [
                    {
                      type: "on",
                      reading: "キョウ",
                      okurigana: "",
                      isPrimary: true,
                      isJoyo: true,
                      sortOrder: 0,
                    },
                  ],
                  tags: [],
                },
              ]
            : [],
      });
    }

    if (url.includes("/api/v1/radicals")) {
      return jsonResponse({
        total: radicalsTotal,
        items:
          radicalsTotal > 0
            ? [
                {
                  id: "rad_oto",
                  slug: "sound",
                  character: "音",
                  japaneseName: "おと",
                  kangxiNumber: 180,
                  strokeCount: 9,
                  canonicalRadicalId: null,
                  positions: ["hen", "ashi"],
                  resolvedLocale: "en",
                  name: "Sound",
                  mnemonic: "",
                  tags: [],
                  createdAt: "2026-12-13T00:00:00Z",
                  updatedAt: "2026-12-13T00:00:00Z",
                },
              ]
            : [],
      });
    }

    return jsonResponse({ code: "not_found", message: "Not found" }, 404);
  });
}

describe("Momiji React App", () => {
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
    document.head.innerHTML = `<meta name="color-scheme" content="light dark" />`;
    Object.defineProperty(window, "matchMedia", {
      writable: true,
      value: vi.fn().mockImplementation((query: string) => ({
        matches: false,
        media: query,
        addEventListener: vi.fn(),
        removeEventListener: vi.fn(),
      })),
    });
  });

  afterEach(() => {
    cleanup();
    vi.useRealTimers();
    vi.restoreAllMocks();
  });

  it("toggles color scheme override and updates meta tag", async () => {
    vi.stubGlobal("fetch", mockLexiconFetch());

    await renderApp();

    const toggle = await screen.findByRole("button", { name: "Dark theme" });
    expect(toggle).toHaveAttribute("aria-pressed", "false");

    fireEvent.click(toggle);
    expect(toggle).toHaveAttribute("aria-pressed", "true");
    expect(localStorage.getItem("color-scheme")).toBe("dark");
    expect(document.querySelector('meta[name="color-scheme"]')?.getAttribute("content")).toBe(
      "dark",
    );

    fireEvent.click(toggle);
    expect(toggle).toHaveAttribute("aria-pressed", "false");
    expect(localStorage.getItem("color-scheme")).toBeNull();
    expect(document.querySelector('meta[name="color-scheme"]')?.getAttribute("content")).toBe(
      "light dark",
    );
  });

  it("switches UI locale instantaneously between EN and DE", async () => {
    vi.stubGlobal("fetch", mockLexiconFetch());

    await renderApp();
    expect(await screen.findByRole("heading", { name: "Lexicon Index" })).toBeInTheDocument();

    const deButton = screen.getByRole("button", { name: "DE (Deutsch)" });
    fireEvent.click(deButton);

    expect(await screen.findByRole("heading", { name: "Lexikon-Bestand" })).toBeInTheDocument();
    expect(deButton).toHaveAttribute("aria-current", "true");
  });

  it("navigates via AppShell Home/Lexicon links and /attributions route", async () => {
    vi.stubGlobal("fetch", mockLexiconFetch());

    await renderApp();

    const primaryNav = await screen.findByRole("navigation", { name: "Primary navigation" });
    const homeLink = within(primaryNav).getByRole("link", { name: "Home" });
    const lexiconLink = within(primaryNav).getByRole("link", { name: "Lexicon" });
    expect(homeLink).toHaveAttribute("aria-current", "page");

    fireEvent.click(lexiconLink);
    expect(await screen.findByText("Showing 1 of 2136")).toBeInTheDocument();
    expect(lexiconLink).toHaveAttribute("aria-current", "page");

    const footerLink = within(screen.getByRole("contentinfo")).getByRole("link", {
      name: "Sources & Licenses",
    });
    fireEvent.click(footerLink);

    expect(await screen.findByRole("heading", { name: "Sources & Licenses" })).toBeInTheDocument();
    expect(await screen.findByRole("heading", { name: "KANJIDIC2" })).toBeInTheDocument();
    expect(screen.queryByRole("heading", { name: "KRADFILE" })).not.toBeInTheDocument();
    expect(screen.queryByText("KRADFILE")).not.toBeInTheDocument();
    expect(screen.queryByText("Unused decomposition source.")).not.toBeInTheDocument();
    expect(screen.getAllByText("CC BY-SA 4.0")).toHaveLength(2);
    expect(screen.getByRole("link", { name: "Source documentation" })).toHaveAttribute(
      "href",
      "https://www.edrdg.org/wiki/index.php/KANJIDIC_Project",
    );
    expect(screen.getByText("Bundled locally in Momiji")).toBeInTheDocument();
    expect(screen.queryByText("embedded://radicals_catalog.json")).not.toBeInTheDocument();
  });

  it("renders HomePage counts, quick search navigation, and unsynced state", async () => {
    const requestedUrls: string[] = [];
    const fetchMock = mockLexiconFetch({ kanjiTotal: 2136, radicalsTotal: 214, requestedUrls });
    vi.stubGlobal("fetch", fetchMock);

    await renderApp();

    expect(await screen.findByText("2,136")).toBeInTheDocument();
    expect(screen.getByText("214")).toBeInTheDocument();

    const searchInput = screen.getByLabelText("Quick lexicon lookup");
    fireEvent.change(searchInput, { target: { value: "響" } });
    fireEvent.submit(searchInput.closest("form") as HTMLFormElement);

    await waitFor(() => {
      expect(requestedUrls.some((u) => u.includes("q=%E9%9F%BF"))).toBe(true);
    });

    cleanup();

    vi.stubGlobal("fetch", mockLexiconFetch({ kanjiTotal: 0, radicalsTotal: 0 }));
    await renderApp();

    expect(await screen.findByText("Lexicon not synced yet")).toBeInTheDocument();
    expect(screen.getByText("momiji sync").tagName).toBe("CODE");
  });

  it("handles SpotlightDialog Mod+K, IME composition guard, debounced search, clear button, and Escape focus restore", async () => {
    const requestedUrls: string[] = [];
    const fetchMock = mockLexiconFetch({ requestedUrls });
    vi.stubGlobal("fetch", fetchMock);

    await renderApp();
    const triggerBtn = await screen.findByRole("button", { name: /Open quick search/ });
    triggerBtn.focus();

    // IME composing Mod+K must be ignored.
    fireEvent.keyDown(window, { key: "k", ctrlKey: true, isComposing: true });
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    fireEvent.keyDown(window, { key: "k", ctrlKey: true, keyCode: 229 });
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();

    // Non-IME Mod+K opens SpotlightDialog.
    fireEvent.keyDown(window, { key: "k", ctrlKey: true });
    const dialog = await screen.findByRole("dialog");
    expect(dialog).toHaveAttribute("open");

    const combobox = within(dialog).getByRole("combobox", {
      name: "Search kanji and radicals",
    });

    vi.useFakeTimers();
    fireEvent.change(combobox, { target: { value: "響" } });
    act(() => {
      vi.advanceTimersByTime(200);
    });
    vi.useRealTimers();

    expect(await within(dialog).findByText("echo")).toBeInTheDocument();
    expect(within(dialog).getByText("Sound")).toBeInTheDocument();
    expect(within(dialog).getByText('View all kanji for "響"')).toBeInTheDocument();
    expect(
      requestedUrls.some((u) => u.includes("/api/v1/kanji") && u.includes("sort=frequency")),
    ).toBe(true);

    // Clear button resets query and refocuses search input.
    const clearBtn = within(dialog).getByRole("button", { name: "Clear search" });
    fireEvent.click(clearBtn);
    expect(combobox).toHaveValue("");
    expect(document.activeElement).toBe(combobox);
    expect(within(dialog).queryByRole("button", { name: "Clear search" })).not.toBeInTheDocument();

    // IME Enter inside combobox must not activate option or close dialog.
    fireEvent.keyDown(combobox, { key: "Enter", keyCode: 229 });
    expect(dialog).toHaveAttribute("open");

    // Escape closes dialog and restores focus to trigger element.
    fireEvent.keyDown(window, { key: "Escape" });
    await waitFor(() => {
      expect(dialog).not.toHaveAttribute("open");
      expect(document.activeElement).toBe(triggerBtn);
    });
  });

  it("announces offline status and satisfies Label in Name for PWA updates", async () => {
    mockNeedRefresh = true;
    vi.stubGlobal("fetch", mockLexiconFetch());

    await renderApp();

    const updateBtn = await screen.findByRole("button", { name: /^Reload/ });
    expect(updateBtn).toHaveTextContent("Reload");
    fireEvent.click(updateBtn);
    expect(mockUpdateServiceWorker).toHaveBeenCalledWith(true);

    fireEvent(window, new Event("offline"));
    expect(await screen.findByText("Offline")).toBeInTheDocument();
  });

  it("restores focus cleanly when dismissing a focused toast", async () => {
    const i18n = await createI18nInstance({
      lng: "en",
      plugins: [initReactI18next],
    });

    render(
      <I18nextProvider i18n={i18n}>
        <ToastProvider>
          <TriggerHarness />
        </ToastProvider>
      </I18nextProvider>,
    );

    const trigger = screen.getByRole("button", { name: "Trigger toast" });
    trigger.focus();
    fireEvent.click(trigger);

    const closeBtn = await screen.findByRole("button", {
      name: "Dismiss notification: Saved entry",
    });
    closeBtn.focus();
    fireEvent.click(closeBtn);

    await waitFor(() => {
      expect(
        screen.queryByRole("button", { name: "Dismiss notification: Saved entry" }),
      ).not.toBeInTheDocument();
      expect(document.activeElement).toBe(trigger);
    });
  });

  it("renders subtle footer version metadata from buildInfo prop", async () => {
    const i18n = await createI18nInstance({
      lng: "en",
      plugins: [initReactI18next],
    });

    render(
      <I18nextProvider i18n={i18n}>
        <MemoryRouter>
          <AppShell
            buildInfo={{
              version: "0.1.0-alpha.0",
              commit: "39b84b1abcdef",
              buildDate: "2026-12-13T01:00:00Z",
            }}
          >
            <p>Content</p>
          </AppShell>
        </MemoryRouter>
      </I18nextProvider>,
    );

    const visibleVersion = screen.getByText("v0.1.0-alpha.0");
    expect(visibleVersion).toHaveAttribute("aria-hidden", "true");
    expect(visibleVersion.parentElement).toHaveAttribute(
      "title",
      "v0.1.0-alpha.0 (39b84b1, 2026-12-13T01:00:00Z)",
    );
    expect(screen.getByText("Version 0.1.0-alpha.0")).toHaveClass("visually-hidden");
  });

  it("checks for service worker updates on online and throttled visibilitychange", async () => {
    const updateMock = vi.fn(async () => {});
    mockRegistration = { update: updateMock } as unknown as ServiceWorkerRegistration;
    let now = 1_000_000;
    vi.spyOn(Date, "now").mockImplementation(() => now);

    vi.stubGlobal("fetch", mockLexiconFetch());

    const { unmount } = await renderApp();
    expect(updateMock).not.toHaveBeenCalled();

    Object.defineProperty(document, "visibilityState", {
      configurable: true,
      value: "visible",
    });
    document.dispatchEvent(new Event("visibilitychange"));
    expect(updateMock).not.toHaveBeenCalled();

    now += 15 * 60 * 1000;
    document.dispatchEvent(new Event("visibilitychange"));
    expect(updateMock).toHaveBeenCalledTimes(1);

    window.dispatchEvent(new Event("online"));
    expect(updateMock).toHaveBeenCalledTimes(2);

    unmount();
    now += 15 * 60 * 1000;
    window.dispatchEvent(new Event("online"));
    document.dispatchEvent(new Event("visibilitychange"));
    expect(updateMock).toHaveBeenCalledTimes(2);
  });

  it("provides accessible account popover menu attributes and closes fallback menu on Escape and outside click", async () => {
    const i18n = await createI18nInstance({
      lng: "en",
      plugins: [initReactI18next],
    });

    render(
      <I18nextProvider i18n={i18n}>
        <MemoryRouter>
          <AppShell
            account={{
              username: "akari",
              displayName: "Akari",
              canManageUsers: true,
              canManageInvites: false,
            }}
            onLogout={() => {}}
          >
            <button type="button">Outside target</button>
          </AppShell>
        </MemoryRouter>
      </I18nextProvider>,
    );

    const trigger = screen.getByRole("button", { name: "Akari — Account menu" });
    expect(trigger).toHaveAttribute("aria-haspopup", "menu");
    expect(trigger).toHaveAttribute("aria-expanded", "false");

    // Trigger opens fallback menu in jsdom (where showPopover/togglePopover is absent).
    fireEvent.click(trigger);
    expect(trigger).toHaveAttribute("aria-expanded", "true");

    fireEvent.keyDown(window, { key: "Escape" });
    expect(trigger).toHaveAttribute("aria-expanded", "false");

    fireEvent.click(trigger);
    expect(trigger).toHaveAttribute("aria-expanded", "true");

    const outside = screen.getByRole("button", { name: "Outside target" });
    fireEvent.pointerDown(outside);
    expect(trigger).toHaveAttribute("aria-expanded", "false");
  });
});
