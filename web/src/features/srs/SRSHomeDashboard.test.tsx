import "@testing-library/jest-dom/vitest";
import type {
  SRSDeckCoverageSummaryDTO,
  SRSEnrollmentDTO,
  SRSGlobalSummaryDTO,
  SRSLessonSessionSummaryDTO,
} from "@momiji/core/api";
import { createI18nInstance } from "@momiji/core/i18n";
import { ApiClientProvider } from "@momiji/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { HttpResponse, http } from "msw";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter, Route, Routes, useLocation } from "react-router";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { setupMswServer } from "../../__tests__/mswServer";
import { apiClient } from "../../lib/api";
import { ToastProvider } from "../../ui/Toast/ToastProvider";
import { SRSHomeDashboard } from "./SRSHomeDashboard";

const server = setupMswServer();

function LocationEcho() {
  const location = useLocation();
  return <div data-testid="location-echo">{`${location.pathname}${location.search}`}</div>;
}

async function renderDashboard() {
  const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });

  return render(
    <I18nextProvider i18n={i18n}>
      <QueryClientProvider client={queryClient}>
        <ApiClientProvider client={apiClient}>
          <MemoryRouter initialEntries={["/"]}>
            <ToastProvider>
              <Routes>
                <Route path="/" element={<SRSHomeDashboard />} />
                <Route path="/srs/reviews" element={<LocationEcho />} />
                <Route path="/srs/lessons/:sessionId" element={<LocationEcho />} />
                <Route path="/srs/lessons/picker" element={<LocationEcho />} />
                <Route path="/decks" element={<LocationEcho />} />
                <Route path="/decks/:id" element={<LocationEcho />} />
              </Routes>
            </ToastProvider>
          </MemoryRouter>
        </ApiClientProvider>
      </QueryClientProvider>
    </I18nextProvider>,
  );
}

function makeEnrollment(overrides: Partial<SRSEnrollmentDTO> = {}): SRSEnrollmentDTO {
  return {
    rootCollectionId: "col_n5",
    title: "JLPT N5 Core",
    accessible: true,
    primaryLocale: "en",
    enabledLocales: ["en"],
    status: "active",
    priority: 1,
    overrideCardTypes: false,
    enabledCardTypes: [],
    effectiveCardTypes: ["kanji_meaning", "kanji_reading", "kanji_writing"],
    dailyNewFacetsLimit: 10,
    localeOverride: null,
    createdAt: "2026-12-20T00:00:00Z",
    updatedAt: "2026-12-20T00:00:00Z",
    ...overrides,
  };
}

function makeCoverage(
  overrides: Partial<SRSDeckCoverageSummaryDTO> = {},
): SRSDeckCoverageSummaryDTO {
  return {
    collectionId: "col_n5",
    collectionTitle: "JLPT N5 Core",
    activeLocale: "en",
    enrolled: true,
    enrollmentStatus: "active",
    totalEntries: 40,
    newEntries: 20,
    inProgressEntries: 8,
    learnedEntries: 10,
    knownEntries: 2,
    suspendedEntries: 0,
    totalActiveFacets: 120,
    newFacets: 60,
    dueReviewFacets: 14,
    learningFacets: 4,
    reviewFacets: 10,
    relearningFacets: 0,
    knownFacets: 6,
    suspendedFacets: 0,
    uniqueActiveCardCount: 9,
    dailyNewFacetsLimit: 10,
    dailyNewFacetsUsed: 2,
    dailyNewFacetsRemaining: 8,
    ...overrides,
  };
}

function makeSummary(overrides: Partial<SRSGlobalSummaryDTO> = {}): SRSGlobalSummaryDTO {
  return {
    availableLessonsCount: 12,
    dueReviewsCount: 14,
    buriedDueCount: 0,
    dueLearningCount: 4,
    dueRelearningCount: 0,
    dueReviewCount: 10,
    totalLearnedCards: 36,
    knownCards: 6,
    suspendedCards: 0,
    reviewsTodayCount: 18,
    lessonsTodayCount: 6,
    nextReviewDueAt: "2026-12-29T18:00:00Z",
    activeLessonSessionCount: 1,
    enrolledDecks: [makeCoverage()],
    asOf: "2026-12-29T12:00:00Z",
    ...overrides,
  };
}

function makeActiveSession(
  overrides: Partial<SRSLessonSessionSummaryDTO> = {},
): SRSLessonSessionSummaryDTO {
  return {
    id: "lsess_1",
    status: "active",
    phase: "intro",
    sourceCollectionId: "col_n5",
    facetBudget: 10,
    locale: "en",
    introIndex: 1,
    entryCount: 3,
    settings: {
      modality: "typed",
      meaningStrictness: "all_shown",
      readingStrictness: "count_shown",
      okuriganaMode: "guided",
    },
    progress: {
      totalCards: 9,
      clearedCards: 0,
      firstTryCorrectCards: 0,
      remainingCards: 9,
      totalAttempts: 0,
    },
    createdAt: "2026-12-29T11:00:00Z",
    updatedAt: "2026-12-29T11:30:00Z",
    lastActivityAt: "2026-12-29T11:30:00Z",
    completedAt: null,
    expiresAt: "2027-01-05T11:00:00Z",
    ...overrides,
  };
}

describe("SRSHomeDashboard", () => {
  beforeEach(() => {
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

  it("renders enrolled dashboard with due/ready actions, Resume strip, Ledger, SVG CoverageBar, zero inline styles, and zero axe violations", async () => {
    server.use(
      http.get("*/api/v1/srs/summary", () => HttpResponse.json(makeSummary())),
      http.get("*/api/v1/srs/enrollments", () =>
        HttpResponse.json({ items: [makeEnrollment()], total: 1 }),
      ),
      http.get("*/api/v1/srs/lessons/sessions", () =>
        HttpResponse.json({ items: [makeActiveSession()], total: 1 }),
      ),
    );

    const { container } = await renderDashboard();

    expect(await screen.findByRole("link", { name: /Review 14 due/ })).toHaveAttribute(
      "href",
      "/srs/reviews",
    );
    expect(screen.getByRole("button", { name: /Learn 12 ready/ })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Lesson picker" })).toHaveAttribute(
      "href",
      "/srs/lessons/picker",
    );
    expect(screen.getByText("Resume active lesson")).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Resume" })).toHaveAttribute(
      "href",
      "/srs/lessons/lsess_1",
    );
    expect(screen.getByText("Today’s Ledger")).toBeInTheDocument();
    expect(screen.getByText("36")).toBeInTheDocument();
    expect(screen.getByText("12 known · 8 learning · 20 new")).toBeInTheDocument();
    expect(
      screen.getByRole("img", { name: "12 known or learned, 8 in progress, 20 new" }),
    ).toBeInTheDocument();
    expect(container.querySelectorAll("[style]:not(.toast)")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();
  });

  it("handles R and L shortcuts while ignoring IME composition", async () => {
    let lessonBody: unknown = null;
    server.use(
      http.get("*/api/v1/srs/summary", () => HttpResponse.json(makeSummary())),
      http.get("*/api/v1/srs/enrollments", () =>
        HttpResponse.json({ items: [makeEnrollment()], total: 1 }),
      ),
      http.get("*/api/v1/srs/lessons/sessions", () => HttpResponse.json({ items: [], total: 0 })),
      http.post("*/api/v1/srs/lessons/sessions", async ({ request }) => {
        lessonBody = await request.json();
        return HttpResponse.json({ id: "lsess_auto" }, { status: 201 });
      }),
    );

    await renderDashboard();
    await screen.findByRole("link", { name: /Review 14 due/ });

    // IME composition must not trigger shortcuts.
    fireEvent.keyDown(window, { key: "r", isComposing: true });
    expect(screen.queryByTestId("location-echo")).not.toBeInTheDocument();

    fireEvent.keyDown(window, { key: "r" });
    await waitFor(() => {
      expect(screen.getByTestId("location-echo")).toHaveTextContent("/srs/reviews");
    });

    cleanup();
    await renderDashboard();
    await screen.findByRole("link", { name: /Review 14 due/ });

    fireEvent.keyDown(window, { key: "l" });
    await waitFor(() => {
      expect(screen.getByTestId("location-echo")).toHaveTextContent("/srs/lessons/lsess_auto");
    });
    expect(lessonBody).toEqual({});
  });

  it("renders Configure popover with Writing first, disables last facet & controls on revoked decks, keeps Un-enroll enabled, and sends suspendUnique", async () => {
    let patchBody: unknown = null;
    let deletedUrl = "";
    const revoked = makeEnrollment({
      rootCollectionId: "col_revoked",
      title: "",
      accessible: false,
      effectiveCardTypes: ["kanji_writing"],
    });
    server.use(
      http.get("*/api/v1/srs/summary", () =>
        HttpResponse.json(
          makeSummary({
            enrolledDecks: [
              makeCoverage({ collectionId: "col_revoked", uniqueActiveCardCount: 4 }),
            ],
          }),
        ),
      ),
      http.get("*/api/v1/srs/enrollments", () => HttpResponse.json({ items: [revoked], total: 1 })),
      http.get("*/api/v1/srs/lessons/sessions", () => HttpResponse.json({ items: [], total: 0 })),
      http.patch("*/api/v1/srs/enrollments/col_revoked", async ({ request }) => {
        patchBody = await request.json();
        return HttpResponse.json(revoked);
      }),
      http.delete("*/api/v1/srs/enrollments/col_revoked", ({ request }) => {
        deletedUrl = request.url;
        return new HttpResponse(null, { status: 204 });
      }),
    );

    const { container } = await renderDashboard();
    expect(
      await screen.findByText("Revoked shared deck", { selector: ".srs-deck-title-revoked" }),
    ).toBeInTheDocument();

    const configureBtn = screen.getByRole("button", { name: "Configure Revoked shared deck" });
    fireEvent.click(configureBtn);

    const dialog = await screen.findByRole("dialog", { name: "Configure Revoked shared deck" });
    const checkboxes = within(dialog).getAllByRole("checkbox");
    expect(checkboxes[0]).toBe(within(dialog).getByLabelText("Writing"));
    expect(checkboxes[0]).toBeChecked();
    expect(within(dialog).getByLabelText("Writing")).toBeDisabled();
    expect(within(dialog).getByRole("radio", { name: "Active" })).toBeDisabled();
    expect(within(dialog).getByRole("button", { name: "Increase priority" })).toBeDisabled();
    expect(within(dialog).getByRole("button", { name: "Increase daily cap" })).toBeDisabled();
    expect(patchBody).toBeNull();

    fireEvent.click(within(dialog).getByRole("button", { name: "Remove from Study" }));

    const confirmDialog = await screen.findByRole("dialog", { name: "Remove from Study?" });
    const suspendBox = within(confirmDialog).getByRole("checkbox", {
      name: "Also suspend 4 unique cards",
    });
    fireEvent.click(suspendBox);
    fireEvent.click(within(confirmDialog).getByRole("button", { name: "Remove from Study" }));

    await waitFor(() => {
      expect(deletedUrl).toContain("suspendUnique=true");
    });
    expect(container.querySelectorAll("[style]:not(.toast)")).toHaveLength(0);
  });

  it("renders All caught up state when zero due and zero ready", async () => {
    server.use(
      http.get("*/api/v1/srs/summary", () =>
        HttpResponse.json(
          makeSummary({
            availableLessonsCount: 0,
            dueReviewsCount: 0,
            activeLessonSessionCount: 0,
          }),
        ),
      ),
      http.get("*/api/v1/srs/enrollments", () =>
        HttpResponse.json({ items: [makeEnrollment()], total: 1 }),
      ),
      http.get("*/api/v1/srs/lessons/sessions", () => HttpResponse.json({ items: [], total: 0 })),
    );

    const { container } = await renderDashboard();
    expect(await screen.findByText("All caught up")).toBeInTheDocument();
    expect(container.querySelector(".momiji-fallen-leaves")).not.toBeNull();
    expect(await axe(container)).toHaveNoViolations();
  });

  it("renders Empty frontispiece when no decks are enrolled and escapes XSS deck titles", async () => {
    server.use(
      http.get("*/api/v1/srs/summary", () => HttpResponse.json(makeSummary({ enrolledDecks: [] }))),
      http.get("*/api/v1/srs/enrollments", () => HttpResponse.json({ items: [], total: 0 })),
      http.get("*/api/v1/srs/lessons/sessions", () => HttpResponse.json({ items: [], total: 0 })),
    );

    const { container } = await renderDashboard();
    expect(
      await screen.findByRole("heading", { name: "Begin your study shelf" }),
    ).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Browse decks" })).toHaveAttribute("href", "/decks");
    expect(container.querySelectorAll("[style]:not(.toast)")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();

    cleanup();

    const xssTitle = '<img src=x onerror=alert("xss")>';
    server.use(
      http.get("*/api/v1/srs/summary", () => HttpResponse.json(makeSummary())),
      http.get("*/api/v1/srs/enrollments", () =>
        HttpResponse.json({ items: [makeEnrollment({ title: xssTitle })], total: 1 }),
      ),
      http.get("*/api/v1/srs/lessons/sessions", () => HttpResponse.json({ items: [], total: 0 })),
    );

    const second = await renderDashboard();
    expect(await screen.findByRole("link", { name: xssTitle })).toBeInTheDocument();
    expect(second.container.querySelector('img[src="x"]')).toBeNull();
  });
});
