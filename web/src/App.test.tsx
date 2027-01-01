import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter, useLocation } from "react-router";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { App } from "./App";
import { ToastProvider } from "./ui/Toast/ToastProvider";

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

function LocationEcho() {
  const location = useLocation();
  return <div data-testid="app-location">{`${location.pathname}${location.search}`}</div>;
}

async function renderApp(initialEntries: string[] = ["/"], showLocation = false) {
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
            {showLocation && <LocationEcho />}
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

    if (url.includes("/api/v1/lexicon/entries")) {
      const items = [];
      if (kanjiTotal > 0) {
        items.push({
          id: "k_hibiki",
          kind: "kanji",
          character: "響",
          strokeCount: 20,
          resolvedLocale: "en",
          tags: [],
          createdAt: "2026-12-13T00:00:00Z",
          updatedAt: "2026-12-13T00:00:00Z",
          kanji: {
            codepoint: "U+97FF",
            jlptLevel: 1,
            joyoGrade: 8,
            frequencyRank: 1120,
            compositionType: "phono_semantic",
            kangxiRadicalId: "rad_oto",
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
          },
        });
      }
      if (radicalsTotal > 0) {
        items.push({
          id: "rad_oto",
          kind: "radical",
          character: "音",
          strokeCount: 9,
          resolvedLocale: "en",
          tags: [],
          createdAt: "2026-12-13T00:00:00Z",
          updatedAt: "2026-12-13T00:00:00Z",
          radical: {
            slug: "sound",
            japaneseName: "おと",
            kangxiNumber: 180,
            canonicalRadicalId: null,
            positions: ["hen", "ashi"],
            name: "Sound",
            mnemonic: "",
          },
        });
      }
      return jsonResponse({
        total: kanjiTotal + radicalsTotal,
        kanjiTotal,
        radicalTotal: radicalsTotal,
        items,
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
    expect(lexiconLink).toHaveAttribute("href", "/lexicon");

    fireEvent.click(lexiconLink);
    expect(await screen.findByText("2136 kanji · 214 radicals")).toBeInTheDocument();
    expect(
      within(screen.getByRole("radiogroup", { name: "Scope" })).getByRole("radio", { name: "All" }),
    ).toBeChecked();
    expect(lexiconLink).toHaveAttribute("aria-current", "page");

    const footerLink = within(screen.getByRole("contentinfo")).getByRole("link", {
      name: "Sources & Licenses",
    });
    fireEvent.click(footerLink);

    expect(await screen.findByRole("heading", { name: "Sources & Licenses" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Back to Lexicon" })).toHaveAttribute(
      "href",
      "/lexicon",
    );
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
    expect(screen.getByRole("link", { name: "Browse all kanji" })).toHaveAttribute(
      "href",
      "/lexicon?kind=kanji",
    );
    expect(screen.getByRole("link", { name: "Browse all radicals" })).toHaveAttribute(
      "href",
      "/lexicon?kind=radical",
    );
    expect(screen.getByRole("link", { name: "N5" })).toHaveAttribute(
      "href",
      "/lexicon?kind=kanji&jlpt=5",
    );
    expect(screen.getByRole("link", { name: "1–8 strokes" })).toHaveAttribute(
      "href",
      "/lexicon?kind=kanji&minStrokes=1&maxStrokes=8",
    );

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
      name: "Search kanji, radicals, and vocabulary",
    });
    expect(document.activeElement).toBe(combobox);
    expect(combobox).toHaveAttribute("inputmode", "search");
    expect(combobox).toHaveAttribute("enterkeyhint", "search");

    vi.useFakeTimers();
    fireEvent.change(combobox, { target: { value: "響" } });
    act(() => {
      vi.advanceTimersByTime(200);
    });
    vi.useRealTimers();

    expect(await within(dialog).findByText("echo")).toBeInTheDocument();
    expect(within(dialog).getByText("Sound")).toBeInTheDocument();
    expect(
      within(dialog).getByRole("option", { name: "Open all 2136 in Kanji" }),
    ).toBeInTheDocument();
    expect(
      within(dialog).getByRole("option", { name: "Open all 214 in Radicals" }),
    ).toBeInTheDocument();
    expect(within(dialog).getByRole("option", { name: "Open all in Lexicon" })).toBeInTheDocument();
    expect(
      requestedUrls.some(
        (u) => u.includes("/api/v1/lexicon/entries") && u.includes("sort=relevance"),
      ),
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

  it("focuses the Spotlight search input from header and mobile bottom-nav triggers and restores focus", async () => {
    vi.stubGlobal("fetch", mockLexiconFetch());

    await renderApp();
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();

    const headerTrigger = await screen.findByRole("button", { name: /Open quick search/ });
    headerTrigger.focus();
    fireEvent.click(headerTrigger);
    const headerDialog = await screen.findByRole("dialog");
    const headerCombobox = within(headerDialog).getByRole("combobox", {
      name: "Search kanji, radicals, and vocabulary",
    });
    expect(document.activeElement).toBe(headerCombobox);
    expect(headerCombobox).toHaveAttribute("inputmode", "search");
    expect(headerCombobox).toHaveAttribute("enterkeyhint", "search");

    fireEvent.keyDown(window, { key: "Escape" });
    await waitFor(() => {
      expect(headerDialog).not.toHaveAttribute("open");
      expect(document.activeElement).toBe(headerTrigger);
    });

    const mobileNav = screen.getByRole("navigation", { name: "Mobile navigation" });
    const mobileSearch = within(mobileNav).getByRole("button", { name: "Search" });
    mobileSearch.focus();
    fireEvent.click(mobileSearch);
    const mobileDialog = await screen.findByRole("dialog");
    const mobileCombobox = within(mobileDialog).getByRole("combobox", {
      name: "Search kanji, radicals, and vocabulary",
    });
    expect(document.activeElement).toBe(mobileCombobox);

    fireEvent.keyDown(window, { key: "Escape" });
    await waitFor(() => {
      expect(mobileDialog).not.toHaveAttribute("open");
      expect(document.activeElement).toBe(mobileSearch);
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

  it("redirects legacy /lexicon/kanji and /lexicon/radicals routes while preserving query params", async () => {
    vi.stubGlobal("fetch", mockLexiconFetch());

    await renderApp(["/lexicon/kanji?jlpt=N5&q=water"], true);
    await waitFor(() => {
      expect(screen.getByTestId("app-location")).toHaveTextContent(
        "/lexicon?kind=kanji&jlpt=N5&q=water",
      );
    });
    expect(await screen.findByText("Showing 1 of 2136")).toBeInTheDocument();
    expect(
      within(screen.getByRole("radiogroup", { name: "Scope" })).getByRole("radio", {
        name: "Kanji",
      }),
    ).toBeChecked();

    cleanup();

    await renderApp(["/lexicon/radicals?minStrokes=3"], true);
    await waitFor(() => {
      expect(screen.getByTestId("app-location")).toHaveTextContent(
        "/lexicon?kind=radical&minStrokes=3",
      );
    });
    expect(await screen.findByText("Showing 1 of 214")).toBeInTheDocument();
    expect(
      within(screen.getByRole("radiogroup", { name: "Scope" })).getByRole("radio", {
        name: "Radicals",
      }),
    ).toBeChecked();
  });

  it("redirects unauthenticated /decks to /login and renders Decks nav link and /decks, /decks/:id, /decks/:id/edit routes when authenticated", async () => {
    vi.stubGlobal("fetch", mockLexiconFetch());

    await renderApp(["/decks"], true);
    await waitFor(() => {
      expect(screen.getByTestId("app-location")).toHaveTextContent("/login");
    });

    cleanup();

    const deckDetail = {
      id: "col_1",
      title: "Core N5",
      description: "Foundations",
      visibility: "private",
      publishedAt: null,
      owner: { id: "usr_1", username: "hana", displayName: "Hana" },
      myRole: "",
      isSubscribed: false,
      applyPersonalOverlays: true,
      parentId: null,
      depth: 0,
      position: null,
      ancestors: [],
      itemCount: 0,
      totalItemCount: 0,
      childCount: 0,
      totalChildCount: 0,
      earlierCollectionCount: 0,
      subscriberCount: 0,
      children: [],
      settings: {
        defaultIncludeComponents: "none",
        defaultSkipEarlierItems: true,
        learnerOverlayPolicy: {
          allowOverlays: true,
          allowReadings: true,
          allowMeanings: true,
          allowMnemonics: true,
        },
      },
      effectiveSettings: {
        defaultIncludeComponents: "none",
        defaultSkipEarlierItems: true,
        learnerOverlayPolicy: {
          allowOverlays: true,
          allowReadings: true,
          allowMeanings: true,
          allowMnemonics: true,
        },
      },
      permissions: {
        canEdit: true,
        canDelete: true,
        canManageMembers: true,
        canChangeVisibility: true,
        canSubscribe: false,
        canClone: true,
      },
      createdAt: "2026-12-13T00:00:00Z",
      updatedAt: "2026-12-13T00:00:00Z",
    };

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        if (url.endsWith("/api/v1/auth/status")) {
          return jsonResponse({
            setupRequired: false,
            registrationMode: "invite",
            publicLexiconRead: true,
          });
        }
        if (url.endsWith("/api/v1/me")) {
          return jsonResponse({
            id: "usr_1",
            username: "hana",
            displayName: "Hana",
            globalRole: "user",
            mustChangePassword: false,
            capabilities: ["lexicon.read"],
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        if (url.includes("/api/v1/collections?")) {
          return jsonResponse({
            items: [
              {
                ...deckDetail,
              },
            ],
            total: 1,
          });
        }
        if (url.includes("/api/v1/collections/col_1/items")) {
          return jsonResponse({ items: [], total: 0 });
        }
        if (url.includes("/api/v1/collections/col_1")) {
          return jsonResponse(deckDetail);
        }
        if (url.includes("/api/v1/me/settings/srs")) {
          return jsonResponse({ isDefault: false, timezone: "UTC" });
        }
        return jsonResponse({ items: [], total: 0 });
      }),
    );

    await renderApp(["/"], true);
    const primaryNav = await screen.findByRole("navigation", { name: "Primary navigation" });
    const decksLink = await within(primaryNav).findByRole("link", { name: "Decks" });
    expect(decksLink).toHaveAttribute("href", "/decks");

    fireEvent.click(decksLink);
    expect(await screen.findByRole("heading", { name: "Decks" })).toBeInTheDocument();
    expect(screen.getByTestId("app-location")).toHaveTextContent("/decks");

    fireEvent.click(await screen.findByRole("link", { name: /^Core N5/ }));
    expect(await screen.findByRole("heading", { name: "Core N5" })).toBeInTheDocument();
    expect(screen.getByTestId("app-location")).toHaveTextContent("/decks/col_1");

    fireEvent.click(screen.getByRole("link", { name: "Edit" }));
    expect(await screen.findByRole("tab", { name: "Content" })).toBeInTheDocument();
    expect(screen.getByTestId("app-location")).toHaveTextContent("/decks/col_1/edit");
  });

  it("redirects /lexicon/vocab to /lexicon?kind=vocab", async () => {
    vi.stubGlobal("fetch", mockLexiconFetch());
    await renderApp(["/lexicon/vocab"], true);
    await waitFor(() => {
      expect(screen.getByTestId("app-location")).toHaveTextContent("/lexicon?kind=vocab");
    });
  });

  it("redirects unauthenticated /study/:sessionId to /login", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        if (url.endsWith("/api/v1/auth/status")) {
          return jsonResponse({
            setupRequired: false,
            registrationMode: "invite",
            publicLexiconRead: true,
          });
        }
        if (url.endsWith("/api/v1/me")) {
          return jsonResponse({ code: "auth.unauthorized", message: "Unauthorized" }, 401);
        }
        return jsonResponse({}, 404);
      }),
    );

    await renderApp(["/study/sess_private"], true);
    await waitFor(() => {
      expect(screen.getByTestId("app-location")).toHaveTextContent("/login");
    });
  });

  it("redirects unauthenticated SRS routes to /login and keeps /srs/lessons/picker inside AppShell", async () => {
    const authOnlyFetch = (authenticated: boolean) =>
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        if (url.endsWith("/api/v1/auth/status")) {
          return jsonResponse({
            setupRequired: false,
            registrationMode: "invite",
            publicLexiconRead: true,
          });
        }
        if (url.endsWith("/api/v1/me")) {
          return authenticated
            ? jsonResponse({
                id: "usr_1",
                username: "hana",
                displayName: "Hana",
                globalRole: "user",
                mustChangePassword: false,
                capabilities: ["lexicon.read"],
                createdAt: "2026-12-13T00:00:00Z",
                updatedAt: "2026-12-13T00:00:00Z",
              })
            : jsonResponse({ code: "auth.unauthorized", message: "Unauthorized" }, 401);
        }
        if (url.includes("/api/v1/me/settings/srs")) {
          return jsonResponse({ isDefault: false, timezone: "UTC" });
        }
        if (url.includes("/api/v1/srs/lessons/candidates")) {
          return jsonResponse({
            recommendedBatch: [],
            recommendedFacetCount: 0,
            eligibleEntryCount: 0,
            eligibleFacetCount: 0,
            lockedEntryCount: 0,
            lockedEntries: [],
            facetBudget: 10,
            dailyNewFacetsRemaining: null,
            asOf: "2026-12-29T12:00:00Z",
          });
        }
        return jsonResponse({}, 404);
      });

    for (const path of ["/srs/lessons/picker", "/srs/lessons/lsess_1", "/srs/reviews"]) {
      vi.stubGlobal("fetch", authOnlyFetch(false));
      await renderApp([path], true);
      await waitFor(() => {
        expect(screen.getByTestId("app-location")).toHaveTextContent("/login");
      });
      cleanup();
    }

    vi.stubGlobal("fetch", authOnlyFetch(true));
    await renderApp(["/srs/lessons/picker"], true);
    expect(
      await screen.findByRole("navigation", { name: "Primary navigation" }),
    ).toBeInTheDocument();
  });
});
