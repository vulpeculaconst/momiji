import "@testing-library/jest-dom/vitest";
import type { SRSDeckCoverageSummaryDTO, SRSEnrollmentDTO } from "@momiji/core/api";
import { createI18nInstance } from "@momiji/core/i18n";
import { ApiClientProvider } from "@momiji/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { HttpResponse, http } from "msw";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter, Route, Routes, useLocation } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { setupMswServer } from "../../__tests__/mswServer";
import { apiClient } from "../../lib/api";
import { ToastProvider } from "../../ui/Toast/ToastProvider";
import { DeckSRSPanel } from "./DeckSRSPanel";

const server = setupMswServer();

function LocationEcho() {
  const location = useLocation();
  return <div data-testid="location-echo">{`${location.pathname}${location.search}`}</div>;
}

const baseSummary: SRSDeckCoverageSummaryDTO = {
  collectionId: "col_ch1",
  collectionTitle: "Chapter 1",
  activeLocale: "en",
  enrolled: false,
  enrollmentStatus: null,
  totalEntries: 25,
  newEntries: 15,
  inProgressEntries: 5,
  learnedEntries: 4,
  knownEntries: 1,
  suspendedEntries: 0,
  totalActiveFacets: 75,
  newFacets: 45,
  dueReviewFacets: 6,
  learningFacets: 2,
  reviewFacets: 4,
  relearningFacets: 0,
  knownFacets: 3,
  suspendedFacets: 0,
  uniqueActiveCardCount: 7,
  dailyNewFacetsLimit: null,
  dailyNewFacetsUsed: 0,
  dailyNewFacetsRemaining: null,
};

const baseEnrollment: SRSEnrollmentDTO = {
  rootCollectionId: "col_root",
  title: "Genki I",
  accessible: true,
  primaryLocale: "en",
  enabledLocales: ["en"],
  status: "active",
  priority: 0,
  overrideCardTypes: false,
  enabledCardTypes: [],
  effectiveCardTypes: ["kanji_meaning", "kanji_reading"],
  dailyNewFacetsLimit: null,
  localeOverride: null,
  createdAt: "2026-12-20T00:00:00Z",
  updatedAt: "2026-12-20T00:00:00Z",
};

async function renderPanel(summary: SRSDeckCoverageSummaryDTO, enrollment?: SRSEnrollmentDTO) {
  const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });

  return render(
    <I18nextProvider i18n={i18n}>
      <QueryClientProvider client={queryClient}>
        <ApiClientProvider client={apiClient}>
          <MemoryRouter initialEntries={["/decks/col_ch1"]}>
            <ToastProvider>
              <Routes>
                <Route
                  path="/decks/col_ch1"
                  element={
                    <DeckSRSPanel
                      collectionId="col_ch1"
                      summary={summary}
                      enrollment={enrollment}
                    />
                  }
                />
                <Route path="/srs/reviews" element={<LocationEcho />} />
                <Route path="/srs/lessons/:sessionId" element={<LocationEcho />} />
                <Route path="/srs/lessons/picker" element={<LocationEcho />} />
              </Routes>
            </ToastProvider>
          </MemoryRouter>
        </ApiClientProvider>
      </QueryClientProvider>
    </I18nextProvider>,
  );
}

describe("DeckSRSPanel", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("renders nothing when unenrolled with zero prior progress", async () => {
    const { container } = await renderPanel({
      ...baseSummary,
      inProgressEntries: 0,
      learnedEntries: 0,
      knownEntries: 0,
      suspendedEntries: 0,
    });
    expect(container.querySelector(".srs-deck-panel")).toBeNull();
    expect(screen.queryByRole("button")).not.toBeInTheDocument();
  });

  it("renders read-only coverage summary without Enroll button when unenrolled with prior progress", async () => {
    const { container } = await renderPanel(baseSummary);
    expect(screen.getByText("5 known · 5 learning · 15 new")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Add to Study" })).not.toBeInTheDocument();
    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();
  });

  it("renders enrolled stats, Review/Learn/Lesson picker actions, and Configure popover", async () => {
    let lessonBody: unknown = null;
    server.use(
      http.post("*/api/v1/srs/lessons/sessions", async ({ request }) => {
        lessonBody = await request.json();
        return HttpResponse.json({ id: "lsess_deck" }, { status: 201 });
      }),
    );

    const { container } = await renderPanel(
      { ...baseSummary, enrolled: true, enrollmentStatus: "active" },
      baseEnrollment,
    );

    const reviewLink = screen.getByRole("link", { name: "Review" });
    expect(reviewLink).toHaveAttribute("href", "/srs/reviews?collectionId=col_ch1");
    expect(reviewLink).toHaveClass("btn-primary");
    const learnBtn = screen.getByRole("button", { name: "Learn" });
    expect(learnBtn).toHaveClass("btn-secondary");
    expect(screen.getByRole("link", { name: "Lesson picker" })).toHaveAttribute(
      "href",
      "/srs/lessons/picker?collectionId=col_ch1",
    );
    expect(screen.getByRole("button", { name: "Configure Genki I" })).toBeInTheDocument();
    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();

    fireEvent.click(learnBtn);
    await waitFor(() => {
      expect(screen.getByTestId("location-echo")).toHaveTextContent("/srs/lessons/lsess_deck");
    });
    expect(lessonBody).toEqual({ collectionId: "col_ch1" });
  });

  it("promotes Learn to primary when enrolled with no due reviews and new facets available", async () => {
    const { container } = await renderPanel(
      {
        ...baseSummary,
        enrolled: true,
        enrollmentStatus: "active",
        dueReviewFacets: 0,
        newFacets: 12,
      },
      baseEnrollment,
    );

    const reviewBtn = screen.getByRole("button", { name: "Review" });
    expect(reviewBtn).toBeDisabled();
    expect(reviewBtn).toHaveClass("btn-secondary");
    const learnBtn = screen.getByRole("button", { name: "Learn" });
    expect(learnBtn).toHaveClass("btn-primary");
    expect(container.querySelectorAll(".btn-primary")).toHaveLength(1);
    expect(await axe(container)).toHaveNoViolations();
  });
});
