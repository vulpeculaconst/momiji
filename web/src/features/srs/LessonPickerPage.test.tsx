import "@testing-library/jest-dom/vitest";
import type {
  SRSLessonCandidateEntryDTO,
  SRSLessonCandidatesResponseDTO,
  SRSSettingsDTO,
} from "@momiji/core/api";
import { createI18nInstance } from "@momiji/core/i18n";
import { ApiClientProvider } from "@momiji/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { HttpResponse, http } from "msw";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter, Route, Routes, useLocation } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { setupMswServer } from "../../__tests__/mswServer";
import { apiClient } from "../../lib/api";
import { ToastProvider } from "../../ui";
import { LessonPickerPage } from "./LessonPickerPage";

const server = setupMswServer();

function LocationEcho() {
  const location = useLocation();
  return <div data-testid="location-echo">{`${location.pathname}${location.search}`}</div>;
}

const baseSettings: SRSSettingsDTO = {
  fsrsVersion: 6,
  fsrsWeights: Array.from({ length: 21 }, () => 0.1),
  weightsOptimizedAt: null,
  desiredRetention: 0.9,
  maxIntervalDays: 36500,
  enableFuzz: true,
  learningStepMinutes: 10,
  defaultLessonFacetBudget: 10,
  prereqThresholdDays: 3,
  enabledCardTypes: [
    "radical_naming",
    "kanji_meaning",
    "kanji_reading",
    "kanji_writing",
    "vocab_meaning",
    "vocab_reading",
  ],
  burySiblings: true,
  showGradeTuning: false,
  flipFourButtons: false,
  rolloverHour: 4,
  timezone: "UTC",
  createdAt: null,
  updatedAt: null,
  isDefault: true,
};

const radicalEntry: SRSLessonCandidateEntryDTO = {
  entryId: "rad_sun",
  entryKind: "radical",
  display: "日",
  primaryMeaning: "Sun",
  originCollectionId: "col_n5",
  originLocale: "en",
  facets: [{ cardType: "radical_naming", facetKey: "name", status: "active" }],
  locked: false,
  missingPrerequisites: [],
  coveredByIdenticalKanji: false,
};

const kanjiEntry: SRSLessonCandidateEntryDTO = {
  entryId: "kan_hi",
  entryKind: "kanji",
  display: "火",
  primaryMeaning: "Fire",
  originCollectionId: "col_n5",
  originLocale: "en",
  facets: [
    { cardType: "kanji_meaning", facetKey: "meaning", status: "active" },
    { cardType: "kanji_reading", facetKey: "reading:on", status: "active" },
  ],
  locked: false,
  missingPrerequisites: [],
  coveredByIdenticalKanji: false,
};

const lockedVocabEntry: SRSLessonCandidateEntryDTO = {
  entryId: "voc_kazan",
  entryKind: "vocab",
  display: "火山",
  primaryMeaning: "Volcano",
  originCollectionId: "col_n5",
  originLocale: "en",
  facets: [
    { cardType: "vocab_meaning", facetKey: "meaning", status: "active" },
    { cardType: "vocab_reading", facetKey: "reading", status: "active" },
  ],
  locked: true,
  missingPrerequisites: [
    {
      entryId: "kan_hi",
      entryKind: "kanji",
      display: "火",
      reason: "below_stability",
      currentStability: 1.5,
      requiredStability: 3.0,
    },
  ],
  coveredByIdenticalKanji: false,
};

function makeCandidatesResponse(includeLocked: boolean): SRSLessonCandidatesResponseDTO {
  return {
    recommendedBatch: [radicalEntry, kanjiEntry],
    recommendedFacetCount: 3,
    eligibleEntryCount: 2,
    eligibleFacetCount: 3,
    lockedEntryCount: 1,
    lockedEntries: includeLocked ? [lockedVocabEntry] : [],
    facetBudget: 10,
    dailyNewFacetsRemaining: 10,
    asOf: "2026-12-29T12:00:00Z",
  };
}

async function renderPicker(initialEntry = "/srs/lessons/picker") {
  const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });

  return render(
    <I18nextProvider i18n={i18n}>
      <QueryClientProvider client={queryClient}>
        <ApiClientProvider client={apiClient}>
          <MemoryRouter initialEntries={[initialEntry]}>
            <ToastProvider>
              <Routes>
                <Route path="/srs/lessons/picker" element={<LessonPickerPage />} />
                <Route path="/srs/lessons/:sessionId" element={<LocationEcho />} />
              </Routes>
            </ToastProvider>
          </MemoryRouter>
        </ApiClientProvider>
      </QueryClientProvider>
    </I18nextProvider>,
  );
}

describe("LessonPickerPage", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("renders grouped tiles, saves default batch budget, bypasses locked prerequisite, and starts lesson with entryIds only", async () => {
    let settingsPatchBody: unknown = null;
    let startSessionBody: Record<string, unknown> | null = null;
    server.use(
      http.get("*/api/v1/me/settings/srs", () => HttpResponse.json(baseSettings)),
      http.patch("*/api/v1/me/settings/srs", async ({ request }) => {
        settingsPatchBody = await request.json();
        return HttpResponse.json({ ...baseSettings, defaultLessonFacetBudget: 11 });
      }),
      http.get("*/api/v1/srs/lessons/candidates", ({ request }) => {
        const url = new URL(request.url);
        return HttpResponse.json(
          makeCandidatesResponse(url.searchParams.get("includeLocked") === "true"),
        );
      }),
      http.post("*/api/v1/srs/lessons/sessions", async ({ request }) => {
        startSessionBody = (await request.json()) as Record<string, unknown>;
        return HttpResponse.json({ id: "lsess_pick" }, { status: 201 });
      }),
    );

    const { container } = await renderPicker();

    expect(await screen.findByRole("button", { name: /日.*Sun/ })).toHaveAttribute(
      "aria-pressed",
      "true",
    );
    expect(screen.getByRole("button", { name: /火.*Fire/ })).toHaveAttribute(
      "aria-pressed",
      "true",
    );
    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();

    // Bump batch size and Save as default
    fireEvent.click(screen.getByRole("button", { name: "Increase batch size" }));
    fireEvent.click(await screen.findByRole("button", { name: "Save as default" }));
    await waitFor(() => {
      expect(settingsPatchBody).toEqual({ defaultLessonFacetBudget: 11 });
    });

    // Show locked tile and bypass via LockedPrereqDialog
    fireEvent.click(screen.getByRole("checkbox", { name: "Show locked (1)" }));
    const lockedTile = await screen.findByRole("button", { name: "火山 — Volcano (locked)" });
    fireEvent.click(lockedTile);

    const prereqDialog = await screen.findByRole("dialog", { name: "Locked prerequisites" });
    expect(within(prereqDialog).getByText("Stability 1.5d / 3.0d")).toBeInTheDocument();
    expect(prereqDialog.querySelectorAll("[style]")).toHaveLength(0);
    fireEvent.click(
      within(prereqDialog).getByRole("button", { name: "Add to selection (bypass lock)" }),
    );

    // Start lesson sends entryIds and strictly omits facetBudget
    fireEvent.click(screen.getByRole("button", { name: /Start lesson \(5 facets\)/ }));
    await waitFor(() => {
      expect(screen.getByTestId("location-echo")).toHaveTextContent("/srs/lessons/lsess_pick");
    });
    expect(startSessionBody).toEqual({
      entryIds: expect.arrayContaining(["rad_sun", "kan_hi", "voc_kazan"]),
    });
    expect(startSessionBody).not.toHaveProperty("facetBudget");
  });

  it("triages Already know with Undo toast restoring cards and selection", async () => {
    let triageBody: unknown = null;
    let listCardsStatus = "";
    const restoredCardIds: string[] = [];

    server.use(
      http.get("*/api/v1/me/settings/srs", () => HttpResponse.json(baseSettings)),
      http.get("*/api/v1/srs/lessons/candidates", () =>
        HttpResponse.json(makeCandidatesResponse(false)),
      ),
      http.post("*/api/v1/srs/lessons/triage", async ({ request }) => {
        triageBody = await request.json();
        return HttpResponse.json({
          updatedCount: 3,
          skippedGraduatedCount: 0,
          skippedMissingCount: 0,
        });
      }),
      http.get("*/api/v1/srs/cards", ({ request }) => {
        const url = new URL(request.url);
        const limit = Number(url.searchParams.get("limit") ?? "0");
        expect(limit).toBeGreaterThan(0);
        expect(limit).toBeLessThanOrEqual(50);
        listCardsStatus = url.searchParams.get("status") ?? "";
        return HttpResponse.json({
          items: [
            {
              cardId: "card_rad_1",
              entryId: "rad_sun",
              entryKind: "radical",
              display: "日",
              primaryMeaning: "Sun",
              cardType: "radical_naming",
              facetKey: "name",
              status: "known",
              graduated: false,
              fsrsState: "new",
              stability: 0,
              difficulty: 0,
              reps: 0,
              lapses: 0,
              step: 0,
              dueAt: null,
              lastReviewAt: null,
              buriedUntil: null,
              cardGeneration: 1,
              version: 1,
              originCollectionId: "col_n5",
              originCollectionTitle: "JLPT N5 Core",
              originLocale: "en",
              createdAt: "2026-12-29T12:00:00Z",
              updatedAt: "2026-12-29T12:00:00Z",
            },
          ],
          nextCursor: null,
        });
      }),
      http.patch("*/api/v1/srs/cards/:cardId", ({ params }) => {
        restoredCardIds.push(String(params.cardId));
        return HttpResponse.json({ cardId: String(params.cardId), status: "active" });
      }),
    );

    await renderPicker();
    await screen.findByRole("button", { name: /日.*Sun/ });

    // Deselect kanji so only radical is triaged
    fireEvent.click(screen.getByRole("button", { name: /火.*Fire/ }));
    fireEvent.click(screen.getByRole("button", { name: "Already know" }));

    await waitFor(() => {
      expect(triageBody).toEqual({
        items: [{ entryId: "rad_sun", facetKeys: ["name"] }],
        action: "mark_known",
      });
    });

    const undoBtn = await screen.findByRole("button", { name: "Undo" });
    fireEvent.click(undoBtn);

    await waitFor(() => {
      expect(listCardsStatus).toBe("known");
      expect(restoredCardIds).toEqual(["card_rad_1"]);
    });

    await waitFor(() => {
      expect(screen.getByRole("button", { name: /日.*Sun/ })).toHaveAttribute(
        "aria-pressed",
        "true",
      );
    });
  });
});
