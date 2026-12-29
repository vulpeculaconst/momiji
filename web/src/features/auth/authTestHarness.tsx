import "@testing-library/jest-dom/vitest";
import type { AuthStatus, MeProfile } from "@momiji/core/auth";
import { createI18nInstance } from "@momiji/core/i18n";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render } from "@testing-library/react";
import { type HttpHandler, HttpResponse, http } from "msw";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter } from "react-router";
import { vi } from "vitest";
import { App } from "../../App";
import { ToastProvider } from "../../ui";

export function jsonResponse(payload: unknown, status = 200): Response {
  return new Response(JSON.stringify(payload), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

export function getRequestUrl(input: RequestInfo | URL): string {
  return typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
}

export function getRequestMethod(input: RequestInfo | URL, init?: RequestInit): string {
  return init?.method ?? (input instanceof Request ? input.method : "GET");
}

export const USER_CAPABILITIES: MeProfile["capabilities"] = ["lexicon.read"];
export const ADMIN_CAPABILITIES: MeProfile["capabilities"] = [
  "lexicon.read",
  "lexicon.write",
  "admin.users",
  "admin.invites",
];

/** Builds a signed-in `/api/v1/me` profile fixture. */
export function meFixture(overrides: Partial<MeProfile> = {}): MeProfile {
  return {
    id: "usr_actor",
    username: "akari",
    displayName: "Akari",
    email: "akari@example.edu",
    globalRole: "user",
    mustChangePassword: false,
    capabilities: USER_CAPABILITIES,
    createdAt: "2026-12-13T00:00:00Z",
    updatedAt: "2026-12-13T00:00:00Z",
    ...overrides,
  };
}

export function apiErrorResponse(status: number, code: string, message: string) {
  return HttpResponse.json({ code, message }, { status });
}

/**
 * MSW handlers for auth bootstrap (`/auth/status` + `/me`) and the home ledger
 * counts. Pass `me: null` for an anonymous visitor (`401` from `/me`).
 */
export const EMPTY_SRS_SUMMARY = {
  availableLessonsCount: 0,
  dueReviewsCount: 0,
  buriedDueCount: 0,
  dueLearningCount: 0,
  dueRelearningCount: 0,
  dueReviewCount: 0,
  totalLearnedCards: 0,
  knownCards: 0,
  suspendedCards: 0,
  reviewsTodayCount: 0,
  lessonsTodayCount: 0,
  nextReviewDueAt: null,
  activeLessonSessionCount: 0,
  enrolledDecks: [],
  asOf: "2026-12-29T12:00:00Z",
};

export const EMPTY_SRS_SETTINGS = {
  fsrsVersion: 6,
  fsrsWeights: Array.from({ length: 21 }, () => 0.1),
  weightsOptimizedAt: null,
  desiredRetention: 0.9,
  maxIntervalDays: 36500,
  enableFuzz: true,
  learningStepMinutes: 15,
  defaultLessonFacetBudget: 10,
  prereqThresholdDays: 0,
  enabledCardTypes: ["kanji_meaning"],
  burySiblings: false,
  showGradeTuning: false,
  flipFourButtons: false,
  rolloverHour: 4,
  timezone: "UTC",
  createdAt: null,
  updatedAt: null,
  isDefault: false,
};

export function authBootstrapHandlers(options: {
  status?: Partial<AuthStatus>;
  me: MeProfile | null;
  ledgerTotal?: number;
}): HttpHandler[] {
  const status: AuthStatus = {
    setupRequired: false,
    registrationMode: "invite",
    publicLexiconRead: false,
    ...options.status,
  };
  const ledgerTotal = options.ledgerTotal ?? 10;
  return [
    http.get("*/api/v1/auth/status", () => HttpResponse.json(status)),
    http.get("*/api/v1/me", () =>
      options.me
        ? HttpResponse.json(options.me)
        : apiErrorResponse(401, "auth.unauthorized", "Authentication required."),
    ),
    http.get("*/api/v1/me/settings/srs", () => HttpResponse.json(EMPTY_SRS_SETTINGS)),
    http.get("*/api/v1/kanji", () => HttpResponse.json({ total: ledgerTotal, items: [] })),
    http.get("*/api/v1/radicals", () => HttpResponse.json({ total: ledgerTotal, items: [] })),
    http.get("*/api/v1/srs/summary", () => HttpResponse.json(EMPTY_SRS_SUMMARY)),
    http.get("*/api/v1/srs/enrollments", () => HttpResponse.json({ items: [] })),
    http.get("*/api/v1/srs/lessons/sessions", () => HttpResponse.json({ items: [] })),
  ];
}

function createMemoryStorage(): Storage {
  const values = new Map<string, string>();
  return {
    get length() {
      return values.size;
    },
    clear: () => values.clear(),
    getItem: (key) => values.get(key) ?? null,
    key: (index) => Array.from(values.keys())[index] ?? null,
    removeItem: (key) => {
      values.delete(key);
    },
    setItem: (key, value) => {
      values.set(key, String(value));
    },
  };
}

/** Installs fresh in-memory `localStorage` / `sessionStorage` so persistence can be audited. */
export function installMemoryWebStorage(): void {
  for (const name of ["localStorage", "sessionStorage"] as const) {
    const storage = createMemoryStorage();
    Object.defineProperty(globalThis, name, { configurable: true, writable: true, value: storage });
    Object.defineProperty(window, name, { configurable: true, writable: true, value: storage });
  }
}

/** Serializes every key and value in `localStorage` and `sessionStorage`. */
export function dumpWebStorage(): string {
  const parts: string[] = [];
  for (const storage of [window.localStorage, window.sessionStorage]) {
    for (let i = 0; i < storage.length; i++) {
      const key = storage.key(i);
      if (key !== null) {
        parts.push(`${key}=${storage.getItem(key) ?? ""}`);
      }
    }
  }
  return parts.join("\n");
}

export function setupAuthTestDom(): void {
  document.head.innerHTML = `<meta name="color-scheme" content="light dark" />`;
  window.history.replaceState(null, "", "/");
  Object.defineProperty(window, "matchMedia", {
    writable: true,
    value: vi.fn().mockImplementation((query: string) => ({
      matches: false,
      media: query,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
    })),
  });
}

export function teardownAuthTestDom(): void {
  cleanup();
  vi.restoreAllMocks();
  window.history.replaceState(null, "", "/");
}

export async function renderAuthApp(initialEntries: string[] = ["/"]) {
  const i18n = await createI18nInstance({
    lng: "en",
    plugins: [initReactI18next],
  });
  const queryClient = new QueryClient({
    defaultOptions: {
      queries: { retry: false },
      mutations: { retry: false },
    },
  });

  const view = render(
    <I18nextProvider i18n={i18n}>
      <QueryClientProvider client={queryClient}>
        <MemoryRouter initialEntries={initialEntries}>
          <ToastProvider>
            <App />
          </ToastProvider>
        </MemoryRouter>
      </QueryClientProvider>
    </I18nextProvider>,
  );

  return { queryClient, ...view };
}
