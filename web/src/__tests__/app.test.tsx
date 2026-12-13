import "@testing-library/jest-dom/vitest";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { I18nextProvider } from "react-i18next";
import { MemoryRouter } from "react-router";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { initReactI18next } from "react-i18next";
import { createI18nInstance } from "@momiji/core/i18n";
import { App } from "../App";
import { ToastProvider, useToast } from "../ui";

let mockNeedRefresh = false;
const mockUpdateServiceWorker = vi.fn(async () => {});

vi.mock("virtual:pwa-register/react", () => ({
  useRegisterSW: () => ({
    needRefresh: [mockNeedRefresh, vi.fn()],
    offlineReady: [false, vi.fn()],
    updateServiceWorker: mockUpdateServiceWorker,
  }),
}));

async function renderApp() {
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
        <MemoryRouter>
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

describe("Momiji React App", () => {
  beforeEach(() => {
    mockNeedRefresh = false;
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
    vi.restoreAllMocks();
  });

  it("toggles color scheme override and updates meta tag", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue(
        new Response(JSON.stringify({ items: [], total: 0 }), {
          status: 200,
          headers: { "Content-Type": "application/json" },
        }),
      ),
    );

    await renderApp();

    const toggle = await screen.findByRole("button", { name: "Dark theme" });
    expect(toggle).toHaveAttribute("aria-pressed", "false");

    fireEvent.click(toggle);
    expect(toggle).toHaveAttribute("aria-pressed", "true");
    expect(localStorage.getItem("color-scheme")).toBe("dark");
    expect(
      document.querySelector('meta[name="color-scheme"]')?.getAttribute("content"),
    ).toBe("dark");

    fireEvent.click(toggle);
    expect(toggle).toHaveAttribute("aria-pressed", "false");
    expect(localStorage.getItem("color-scheme")).toBeNull();
    expect(
      document.querySelector('meta[name="color-scheme"]')?.getAttribute("content"),
    ).toBe("light dark");
  });

  it("switches UI locale instantaneously between EN and DE", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue(
        new Response(JSON.stringify({ items: [], total: 0 }), {
          status: 200,
          headers: { "Content-Type": "application/json" },
        }),
      ),
    );

    await renderApp();
    expect(await screen.findByRole("heading", { name: "Smoke Notes" })).toBeInTheDocument();

    const deButton = screen.getByRole("button", { name: "DE (Deutsch)" });
    fireEvent.click(deButton);

    expect(await screen.findByRole("heading", { name: "Testnotizen" })).toBeInTheDocument();
    expect(deButton).toHaveAttribute("aria-current", "true");
  });

  it("handles smoke note list, 422 inline validation, create, and delete", async () => {
    const notes: Array<{ id: number; body: string; createdAt: string }> = [];

    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
      const method = init?.method ?? (input instanceof Request ? input.method : "GET");

      if (url.endsWith("/api/v1/smoke/notes") && method === "GET") {
        return new Response(JSON.stringify({ items: notes, total: notes.length }), {
          status: 200,
          headers: { "Content-Type": "application/json" },
        });
      }

      if (url.endsWith("/api/v1/smoke/notes") && method === "POST") {
        const rawBody =
          typeof init?.body === "string"
            ? init.body
            : input instanceof Request
              ? await input.text()
              : "{}";
        const parsed = JSON.parse(rawBody) as { body?: string };
        if (!parsed.body || !parsed.body.trim()) {
          return new Response(
            JSON.stringify({
              code: "validation.failed",
              message: "One or more fields failed validation.",
              issues: [{ field: "body", code: "smoke.note.empty" }],
            }),
            { status: 422, headers: { "Content-Type": "application/json" } },
          );
        }
        const created = {
          id: 1,
          body: parsed.body.trim(),
          createdAt: "2026-12-13T00:00:00Z",
        };
        notes.unshift(created);
        return new Response(JSON.stringify(created), {
          status: 201,
          headers: { "Content-Type": "application/json" },
        });
      }

      if (url.endsWith("/api/v1/smoke/notes/1") && method === "DELETE") {
        notes.length = 0;
        return new Response(null, { status: 204 });
      }

      return new Response(JSON.stringify({ code: "not_found", message: "Not found" }), {
        status: 404,
        headers: { "Content-Type": "application/json" },
      });
    });

    vi.stubGlobal("fetch", fetchMock);

    await renderApp();
    expect(await screen.findByText(/No smoke notes yet/)).toBeInTheDocument();

    // Submit empty -> 422 inline field error.
    fireEvent.click(screen.getByRole("button", { name: "Add note" }));
    const errText = await screen.findByText("Please enter a note.");
    expect(errText.closest('[role="alert"]')).toBeInTheDocument();
    const input = screen.getByLabelText("Note entry");
    expect(input).toHaveAttribute("aria-invalid", "true");

    // Submit valid note -> appears in list + toast.
    fireEvent.change(input, { target: { value: "木 radical" } });
    expect(input).not.toHaveAttribute("aria-invalid");
    fireEvent.click(screen.getByRole("button", { name: "Add note" }));

    expect(await screen.findByText("木 radical")).toBeInTheDocument();
    expect(screen.getByText("1 note saved")).toBeInTheDocument();

    // Delete note -> removed from list.
    fireEvent.click(screen.getByRole("button", { name: "Delete note: 木 radical" }));
    await waitFor(() => {
      expect(screen.queryByText("木 radical")).not.toBeInTheDocument();
    });
  });

  it("announces offline status and satisfies Label in Name for PWA updates", async () => {
    mockNeedRefresh = true;
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue(
        new Response(JSON.stringify({ items: [], total: 0 }), {
          status: 200,
          headers: { "Content-Type": "application/json" },
        }),
      ),
    );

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

    function TriggerHarness() {
      const toast = useToast();
      return (
        <button type="button" onClick={() => toast.show("Saved entry", "success")}>
          Trigger toast
        </button>
      );
    }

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
});
