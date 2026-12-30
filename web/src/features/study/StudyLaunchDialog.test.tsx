import "@testing-library/jest-dom/vitest";
import type { StudySessionDetailDTO, StudySessionSummaryDTO } from "@momiji/core/api";
import { createI18nInstance } from "@momiji/core/i18n";
import { ApiClientProvider } from "@momiji/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter, Route, Routes, useLocation } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { setupMswServer } from "../../__tests__/mswServer";
import { apiClient } from "../../lib/api";
import { ToastProvider } from "../../ui/Toast/ToastProvider";
import { StudyLaunchDialog } from "./StudyLaunchDialog";

const server = setupMswServer();

function makeSessionSummary(
  overrides: Partial<StudySessionSummaryDTO> = {},
): StudySessionSummaryDTO {
  return {
    id: "ses_active",
    kind: "adhoc",
    status: "active",
    order: "deck_interleaved",
    retryMissed: true,
    cardTypes: [
      "radical_naming",
      "kanji_meaning",
      "kanji_reading",
      "kanji_writing",
      "vocab_meaning",
      "vocab_reading",
    ],
    settings: {
      modality: "typed",
      meaningStrictness: "any_one",
      readingStrictness: "count_shown",
      okuriganaMode: "guided",
    },
    source: {
      kind: "collection",
      collectionId: "col_1",
      collectionTitle: "Genki I",
      includeSubcollections: false,
      activeLocale: "en",
    },
    progress: {
      totalCards: 10,
      clearedCards: 3,
      failedCards: 0,
      remainingCards: 7,
      firstTryCorrectCards: 3,
      totalAttempts: 3,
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

function makeSessionDetail(overrides: Partial<StudySessionDetailDTO> = {}): StudySessionDetailDTO {
  return {
    ...makeSessionSummary(),
    currentCard: null,
    upcomingCards: [],
    ...overrides,
  };
}

function LocationProbe() {
  const location = useLocation();
  return <output data-testid="router-location">{`${location.pathname}${location.search}`}</output>;
}

async function renderDialog({
  collection = { id: "col_1", title: "Genki I", childCount: 0 },
  activeSessions,
  onClose = vi.fn(),
}: {
  collection?: { id: string; title: string; childCount: number };
  activeSessions?: readonly StudySessionSummaryDTO[];
  onClose?: () => void;
} = {}) {
  const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });

  const view = render(
    <I18nextProvider i18n={i18n}>
      <QueryClientProvider client={queryClient}>
        <ToastProvider>
          <ApiClientProvider client={apiClient}>
            <MemoryRouter initialEntries={["/decks/col_1"]}>
              <LocationProbe />
              <Routes>
                <Route
                  path="/decks/:collectionId"
                  element={
                    <StudyLaunchDialog
                      open
                      onClose={onClose}
                      collection={collection}
                      activeSessions={activeSessions}
                    />
                  }
                />
                <Route path="/study/:sessionId" element={<div>Study runner</div>} />
              </Routes>
            </MemoryRouter>
          </ApiClientProvider>
        </ToastProvider>
      </QueryClientProvider>
    </I18nextProvider>,
  );

  return { ...view, onClose };
}

describe("StudyLaunchDialog", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("renders defaults, hides subcollections when childCount=0, validates 0 card types, and passes axe", async () => {
    const user = userEvent.setup();
    const { container } = await renderDialog({
      collection: { id: "col_leaf", title: "Leaf Deck", childCount: 0 },
      activeSessions: [],
    });

    const dialog = await screen.findByRole("dialog", { name: "Practice deck" });
    expect(dialog).toHaveAttribute("data-size", "md");
    const pairRow = dialog.querySelector(".study-launch-pair") as HTMLElement;
    expect(pairRow).not.toBeNull();
    expect(within(pairRow).getByRole("radiogroup", { name: "Card order" })).toBeInTheDocument();
    expect(within(pairRow).getByRole("radiogroup", { name: "Answer mode" })).toBeInTheDocument();
    expect(within(dialog).getByLabelText("Radical name")).toBeChecked();
    expect(within(dialog).getByLabelText("Kanji meaning")).toBeChecked();
    expect(within(dialog).getByLabelText("Kanji reading")).toBeChecked();
    expect(within(dialog).getByLabelText("Kanji writing")).toBeChecked();
    expect(within(dialog).getByLabelText("Vocab meaning")).toBeChecked();
    expect(within(dialog).getByLabelText("Vocab reading")).toBeChecked();
    const orderGroup = within(dialog).getByRole("radiogroup", { name: "Card order" });
    const orderRadios = within(orderGroup).getAllByRole("radio");
    expect(orderRadios.map((radio) => radio.textContent)).toEqual(["Shuffled", "Deck order"]);
    expect(within(orderGroup).getByRole("radio", { name: "Shuffled" })).toHaveAttribute(
      "aria-checked",
      "true",
    );
    const modalityGroup = within(dialog).getByRole("radiogroup", { name: "Answer mode" });
    expect(within(modalityGroup).getByRole("radio", { name: "Typed" })).toHaveAttribute(
      "aria-checked",
      "true",
    );
    const disclosure = dialog.querySelector("details.study-launch-advanced") as HTMLDetailsElement;
    expect(disclosure).not.toBeNull();
    expect(disclosure.open).toBe(false);
    expect(within(dialog).getByLabelText("Retry missed cards until cleared")).toBeChecked();
    expect(within(dialog).queryByLabelText("Include nested decks")).not.toBeInTheDocument();
    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();

    // Unchecking all card types disables Start practice and displays inline hint.
    await user.click(within(dialog).getByLabelText("Radical name"));
    await user.click(within(dialog).getByLabelText("Kanji meaning"));
    await user.click(within(dialog).getByLabelText("Kanji reading"));
    await user.click(within(dialog).getByLabelText("Kanji writing"));
    await user.click(within(dialog).getByLabelText("Vocab meaning"));
    await user.click(within(dialog).getByLabelText("Vocab reading"));

    expect(within(dialog).getByText("Select at least one card type.")).toBeInTheDocument();
    expect(within(dialog).getByRole("button", { name: "Start practice" })).toBeDisabled();
  });

  it("shows recessed resume strip for active sessions, shows subcollections when childCount>0, and submits payload", async () => {
    const user = userEvent.setup();
    const capturedBodies: unknown[] = [];

    server.use(
      http.post("*/api/v1/study/sessions", async ({ request }) => {
        capturedBodies.push(await request.json());
        return HttpResponse.json(makeSessionDetail({ id: "ses_new" }), { status: 201 });
      }),
    );

    const onClose = vi.fn();
    const { container } = await renderDialog({
      collection: { id: "col_1", title: "Genki I", childCount: 2 },
      activeSessions: [makeSessionSummary({ id: "ses_active" })],
      onClose,
    });

    const dialog = await screen.findByRole("dialog", { name: "Practice deck" });
    expect(within(dialog).getByText("Practice session in progress")).toBeInTheDocument();
    expect(within(dialog).getByText("03 / 10 completed")).toBeInTheDocument();
    expect(within(dialog).getByRole("link", { name: "Resume practice" })).toHaveAttribute(
      "href",
      "/study/ses_active",
    );

    const subCheckbox = within(dialog).getByLabelText("Include nested decks");
    expect(subCheckbox).toBeChecked();

    // Toggle options and submit.
    await user.click(within(dialog).getByLabelText("Vocab reading"));
    await user.click(within(dialog).getByRole("radio", { name: "Deck order" }));
    await user.click(within(dialog).getByLabelText("Retry missed cards until cleared"));

    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();

    await user.click(within(dialog).getByRole("button", { name: "Start practice" }));

    await waitFor(() => {
      expect(capturedBodies).toHaveLength(1);
    });
    expect(capturedBodies[0]).toEqual({
      source: {
        kind: "collection",
        collectionId: "col_1",
        includeSubcollections: true,
      },
      options: {
        cardTypes: [
          "radical_naming",
          "kanji_meaning",
          "kanji_reading",
          "kanji_writing",
          "vocab_meaning",
        ],
        order: "deck_interleaved",
        retryMissed: false,
        locale: "en",
        settings: {
          modality: "typed",
          meaningStrictness: "any_one",
          readingStrictness: "count_shown",
          okuriganaMode: "guided",
        },
      },
    });
    await waitFor(() => {
      expect(onClose).toHaveBeenCalledTimes(1);
    });
    expect(screen.getByTestId("router-location")).toHaveTextContent("/study/ses_new");
  });

  it("sends default typed settings on unmodified submit", async () => {
    const user = userEvent.setup();
    const capturedBodies: unknown[] = [];

    server.use(
      http.post("*/api/v1/study/sessions", async ({ request }) => {
        capturedBodies.push(await request.json());
        return HttpResponse.json(makeSessionDetail({ id: "ses_defaults" }), { status: 201 });
      }),
    );

    await renderDialog({ activeSessions: [] });
    const dialog = await screen.findByRole("dialog", { name: "Practice deck" });
    await user.click(within(dialog).getByRole("button", { name: "Start practice" }));

    await waitFor(() => {
      expect(capturedBodies).toHaveLength(1);
    });
    expect(capturedBodies[0]).toMatchObject({
      options: {
        settings: {
          modality: "typed",
          meaningStrictness: "any_one",
          readingStrictness: "count_shown",
          okuriganaMode: "guided",
        },
      },
    });
  });

  it("hides grading disclosure and sends modality=flip when Flip is selected", async () => {
    const user = userEvent.setup();
    const capturedBodies: unknown[] = [];

    server.use(
      http.post("*/api/v1/study/sessions", async ({ request }) => {
        capturedBodies.push(await request.json());
        return HttpResponse.json(makeSessionDetail({ id: "ses_flip" }), { status: 201 });
      }),
    );

    const { container } = await renderDialog({ activeSessions: [] });
    const dialog = await screen.findByRole("dialog", { name: "Practice deck" });

    expect(within(dialog).getByText("Grading & strictness")).toBeInTheDocument();
    await user.click(within(dialog).getByRole("radio", { name: "Flip" }));
    expect(within(dialog).queryByText("Grading & strictness")).not.toBeInTheDocument();
    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();

    await user.click(within(dialog).getByRole("button", { name: "Start practice" }));

    await waitFor(() => {
      expect(capturedBodies).toHaveLength(1);
    });
    expect(capturedBodies[0]).toMatchObject({
      options: {
        settings: {
          modality: "flip",
          meaningStrictness: "any_one",
          readingStrictness: "count_shown",
          okuriganaMode: "guided",
        },
      },
    });
  });

  it("expands grading settings, disables okurigana for count_hidden, passes axe, and submits chosen values", async () => {
    const user = userEvent.setup();
    const capturedBodies: unknown[] = [];

    server.use(
      http.post("*/api/v1/study/sessions", async ({ request }) => {
        capturedBodies.push(await request.json());
        return HttpResponse.json(makeSessionDetail({ id: "ses_hard" }), { status: 201 });
      }),
    );

    const { container } = await renderDialog({ activeSessions: [] });
    const dialog = await screen.findByRole("dialog", { name: "Practice deck" });

    await user.click(within(dialog).getByText("Grading & strictness"));
    const disclosure = dialog.querySelector("details.study-launch-advanced") as HTMLDetailsElement;
    expect(disclosure.open).toBe(true);

    const meaningGroup = within(dialog).getByRole("radiogroup", { name: "Meaning grading" });
    const readingGroup = within(dialog).getByRole("radiogroup", { name: "Reading count" });
    const okuriganaGroup = within(dialog).getByRole("radiogroup", { name: "Kun'yomi okurigana" });

    await user.click(within(meaningGroup).getByRole("radio", { name: "All hidden (Hard)" }));
    await user.click(within(okuriganaGroup).getByRole("radio", { name: "Strict" }));
    expect(within(okuriganaGroup).getByRole("radio", { name: "Guided" })).toBeEnabled();

    await user.click(within(readingGroup).getByRole("radio", { name: "Count hidden (Hard)" }));
    expect(okuriganaGroup).toHaveAttribute("aria-disabled", "true");
    expect(within(okuriganaGroup).getByRole("radio", { name: "Guided" })).toBeDisabled();
    expect(within(okuriganaGroup).getByRole("radio", { name: "Strict" })).toBeDisabled();

    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();

    await user.click(within(dialog).getByRole("button", { name: "Start practice" }));

    await waitFor(() => {
      expect(capturedBodies).toHaveLength(1);
    });
    expect(capturedBodies[0]).toMatchObject({
      options: {
        settings: {
          modality: "typed",
          meaningStrictness: "all_hidden",
          readingStrictness: "count_hidden",
          okuriganaMode: "strict",
        },
      },
    });
  });

  it("renders inline localized ApiErrorBanner for empty_cards and too_large errors", async () => {
    const user = userEvent.setup();
    let mode: "empty" | "too_large" = "empty";

    server.use(
      http.post("*/api/v1/study/sessions", () => {
        if (mode === "empty") {
          return HttpResponse.json(
            {
              code: "validation.failed",
              message: "Validation failed",
              issues: [{ field: "source", code: "study.session.empty_cards" }],
            },
            { status: 422 },
          );
        }
        return HttpResponse.json(
          {
            code: "validation.failed",
            message: "Validation failed",
            issues: [
              {
                field: "source",
                code: "study.session.too_large",
                params: { maxCards: 500, cardCount: 620 },
              },
            ],
          },
          { status: 422 },
        );
      }),
    );

    const onClose = vi.fn();
    const { container } = await renderDialog({ activeSessions: [], onClose });
    const dialog = await screen.findByRole("dialog", { name: "Practice deck" });

    await user.click(within(dialog).getByRole("button", { name: "Start practice" }));
    expect(await within(dialog).findByRole("alert")).toHaveTextContent(
      "No eligible practice cards could be generated from this source.",
    );
    expect(dialog).toBeVisible();
    expect(onClose).not.toHaveBeenCalled();

    mode = "too_large";
    await user.click(within(dialog).getByRole("button", { name: "Start practice" }));
    expect(await within(dialog).findByRole("alert")).toHaveTextContent(
      "This source exceeds the maximum session size of 500 cards (620 generated).",
    );
    expect(dialog).toBeVisible();
    expect(onClose).not.toHaveBeenCalled();
    expect(await axe(container)).toHaveNoViolations();
  });
});
