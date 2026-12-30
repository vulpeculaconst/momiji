import "@testing-library/jest-dom/vitest";
import type { StudySessionDetailDTO, StudySessionSummaryDTO } from "@momiji/core/api";
import { createI18nInstance } from "@momiji/core/i18n";
import { studyKeys } from "@momiji/core/study";
import { ApiClientProvider } from "@momiji/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { setupMswServer } from "../../__tests__/mswServer";
import { apiClient } from "../../lib/api";
import { ToastProvider } from "../../ui/Toast/ToastProvider";
import { ActivePracticeSessionsBar } from "./ActivePracticeSessionsBar";

const server = setupMswServer();

function makeSession(overrides: Partial<StudySessionSummaryDTO> = {}): StudySessionSummaryDTO {
  return {
    id: "ses_1",
    kind: "adhoc",
    status: "active",
    order: "deck_interleaved",
    retryMissed: true,
    cardTypes: ["kanji_meaning", "kanji_reading"],
    settings: {
      modality: "typed",
      meaningStrictness: "any_one",
      readingStrictness: "count_shown",
      okuriganaMode: "guided",
    },
    source: {
      kind: "collection",
      collectionId: "col_1",
      collectionTitle: "JLPT N5 Verbs",
      includeSubcollections: false,
      activeLocale: "en",
    },
    progress: {
      totalCards: 12,
      clearedCards: 4,
      failedCards: 0,
      remainingCards: 8,
      firstTryCorrectCards: 4,
      totalAttempts: 4,
      accuracy: 1,
    },
    createdAt: "2026-12-22T10:00:00Z",
    updatedAt: "2026-12-22T10:05:00Z",
    lastActivityAt: "2026-12-22T10:05:00Z",
    completedAt: null,
    expiresAt: "2026-12-29T10:00:00Z",
    ...overrides,
  };
}

function makeAbandonedDetail(session: StudySessionSummaryDTO): StudySessionDetailDTO {
  return {
    ...session,
    status: "abandoned",
    completedAt: "2026-12-22T10:10:00Z",
    currentCard: null,
    upcomingCards: [],
  };
}

async function renderBar(sessions: readonly StudySessionSummaryDTO[], showDeckTitle = false) {
  const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });

  const view = render(
    <I18nextProvider i18n={i18n}>
      <QueryClientProvider client={queryClient}>
        <ToastProvider>
          <ApiClientProvider client={apiClient}>
            <MemoryRouter>
              <ActivePracticeSessionsBar sessions={sessions} showDeckTitle={showDeckTitle} />
            </MemoryRouter>
          </ApiClientProvider>
        </ToastProvider>
      </QueryClientProvider>
    </I18nextProvider>,
  );

  return { ...view, queryClient };
}

describe("ActivePracticeSessionsBar", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("returns null when sessions is empty", async () => {
    const { container } = await renderBar([]);
    expect(container.querySelector(".study-active-bar")).toBeNull();
    expect(screen.queryByRole("region", { name: "Practice session in progress" })).toBeNull();
  });

  it("renders progress, resume link, optional deck title, and discards safely with axe compliance", async () => {
    const user = userEvent.setup();
    const session = makeSession();
    const abandonedIds: string[] = [];

    server.use(
      http.post("*/api/v1/study/sessions/:sessionId/abandon", ({ params }) => {
        abandonedIds.push(String(params.sessionId));
        return HttpResponse.json(makeAbandonedDetail(session));
      }),
    );

    const { container, queryClient } = await renderBar([session], true);
    const invalidateSpy = vi.spyOn(queryClient, "invalidateQueries");

    expect(
      screen.getByRole("heading", { name: "Practice session in progress" }),
    ).toBeInTheDocument();
    expect(screen.getByText("JLPT N5 Verbs")).toBeInTheDocument();
    expect(screen.getByText("04 / 12 completed")).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Resume practice" })).toHaveAttribute(
      "href",
      "/study/ses_1",
    );
    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();

    await user.click(screen.getByRole("button", { name: "Discard session" }));
    await waitFor(() => {
      expect(abandonedIds).toEqual(["ses_1"]);
    });
    expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: studyKeys.lists() });
  });

  it("omits deck title when showDeckTitle is false and renders inline error if discard fails", async () => {
    const user = userEvent.setup();
    const xssTitle = '<img src=x onerror=alert("xss")>';
    const session = makeSession({
      source: {
        kind: "collection",
        collectionId: "col_1",
        collectionTitle: xssTitle,
        includeSubcollections: false,
        activeLocale: "en",
      },
    });

    server.use(
      http.post("*/api/v1/study/sessions/:sessionId/abandon", () =>
        HttpResponse.json({ code: "study.session_not_active", message: "Closed" }, { status: 409 }),
      ),
    );

    const { container } = await renderBar([session], false);
    expect(screen.queryByText(xssTitle)).not.toBeInTheDocument();
    expect(container.querySelector('img[src="x"]')).toBeNull();

    await user.click(screen.getByRole("button", { name: "Discard session" }));
    const bar = screen.getByRole("region", { name: "Practice session in progress" });
    expect(await within(bar).findByRole("alert")).toHaveTextContent(
      "This practice session is no longer active.",
    );
    expect(await axe(container)).toHaveNoViolations();
  });
});
