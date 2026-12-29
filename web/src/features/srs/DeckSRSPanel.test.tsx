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
import { ToastProvider } from "../../ui";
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
                      rootCollectionId="col_root"
                      collectionTitle="Chapter 1"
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

  it("enrolls the root collection when clicking Enroll in SRS", async () => {
    let enrolledPath = "";
    let enrolledBody: unknown = null;
    server.use(
      http.put("*/api/v1/srs/enrollments/:collectionId", async ({ params, request }) => {
        enrolledPath = String(params.collectionId);
        enrolledBody = await request.json();
        return HttpResponse.json(baseEnrollment);
      }),
    );

    const { container } = await renderPanel(baseSummary);
    const enrollBtn = screen.getByRole("button", { name: "Enroll in SRS" });
    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();

    fireEvent.click(enrollBtn);
    await waitFor(() => {
      expect(enrolledPath).toBe("col_root");
    });
    expect(enrolledBody).toEqual({ status: "active" });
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

    expect(screen.getByRole("link", { name: "Review this deck" })).toHaveAttribute(
      "href",
      "/srs/reviews?collectionId=col_ch1",
    );
    expect(screen.getByRole("link", { name: "Lesson picker" })).toHaveAttribute(
      "href",
      "/srs/lessons/picker?collectionId=col_ch1",
    );
    expect(screen.getByRole("button", { name: "Configure Genki I" })).toBeInTheDocument();
    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();

    fireEvent.click(screen.getByRole("button", { name: "Learn this deck" }));
    await waitFor(() => {
      expect(screen.getByTestId("location-echo")).toHaveTextContent("/srs/lessons/lsess_deck");
    });
    expect(lessonBody).toEqual({ collectionId: "col_ch1" });
  });
});
