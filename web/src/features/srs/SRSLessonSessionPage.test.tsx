import "@testing-library/jest-dom/vitest";
import type { SRSLessonSessionDetailDTO } from "@momiji/core/api";
import { createI18nInstance } from "@momiji/core/i18n";
import { toApiRichDoc } from "@momiji/core/overlays";
import { plainTextToRichDoc } from "@momiji/core/richtext";
import { ApiClientProvider } from "@momiji/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { HttpResponse, http } from "msw";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter, Route, Routes } from "react-router";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { setupMswServer } from "../../__tests__/mswServer";
import { apiClient } from "../../lib/api";
import { ToastProvider } from "../../ui/Toast/ToastProvider";
import { SRSLessonSessionPage } from "./SRSLessonSessionPage";

const server = setupMswServer();

const baseKanjiIntro: SRSLessonSessionDetailDTO["introEntries"][number] = {
  position: 0,
  entryId: "kan_hi",
  entryKind: "kanji",
  originCollectionId: "col_n5",
  originLocale: "en",
  targetFacets: [
    { cardType: "kanji_meaning", facetKey: "meaning" },
    { cardType: "kanji_reading", facetKey: "reading:on" },
  ],
  payload: {
    entryKind: "kanji",
    character: "火",
    strokeCount: 4,
    strokePaths: [
      "M 22 30 L 32 45",
      "M 80 28 L 68 46",
      "M 52 15 L 48 65 L 22 88",
      "M 50 55 L 82 88",
    ],
    components: [],
    activeLocale: "en",
    resolvedMeaningLocale: "en",
    meanings: [{ text: "Fire", isPrimary: true, source: "base" }],
    userSynonyms: [],
    readings: [
      {
        reading: "カ",
        okurigana: "",
        isPrimary: true,
        isJoyo: true,
        source: "base",
      },
    ],
    meaningMnemonic: toApiRichDoc(plainTextToRichDoc("A flickering campfire.")),
    meaningMnemonicLocale: "en",
    meaningMnemonicSource: "base",
    userMeaningMnemonic: null,
    readingMnemonic: null,
    readingMnemonicLocale: "en",
    readingMnemonicSource: "base",
    userReadingMnemonic: null,
    deckNote: null,
    attachedVocab: [
      {
        entryId: "voc_kaji",
        displayForm: "火事",
        primaryReading: "かじ",
        primaryMeaning: "fire (incident)",
        readings: [],
      },
    ],
  },
};

function makeSession(
  overrides: Partial<SRSLessonSessionDetailDTO> = {},
): SRSLessonSessionDetailDTO {
  return {
    id: "lsess_1",
    status: "active",
    phase: "intro",
    sourceCollectionId: "col_n5",
    facetBudget: 10,
    locale: "en",
    introIndex: 0,
    entryCount: 1,
    settings: {
      modality: "typed",
      meaningStrictness: "any_one",
      readingStrictness: "count_shown",
      okuriganaMode: "guided",
    },
    progress: {
      totalCards: 1,
      clearedCards: 0,
      remainingCards: 1,
      firstTryCorrectCards: 0,
      totalAttempts: 0,
    },
    createdAt: "2026-12-29T11:00:00Z",
    updatedAt: "2026-12-29T11:00:00Z",
    lastActivityAt: "2026-12-29T11:00:00Z",
    completedAt: null,
    expiresAt: "2027-01-05T11:00:00Z",
    introEntries: [baseKanjiIntro],
    currentCard: {
      id: "lcard_1",
      facetKey: "meaning",
      entryId: "kan_hi",
      entryKind: "kanji",
      originCollectionId: "col_n5",
      status: "pending",
      attemptCount: 0,
      wrongCount: 0,
      lastOutcome: null,
      lastOverridden: false,
      cardType: "kanji_meaning",
      payload: {
        character: "火",
        strokeCount: 4,
        components: [],
        activeLocale: "en",
        resolvedMeaningLocale: "en",
        meanings: [{ text: "Fire", isPrimary: true, source: "base" }],
        userSynonyms: [],
        meaningMnemonic: null,
        meaningMnemonicLocale: "en",
        meaningMnemonicSource: "base",
        userMeaningMnemonic: null,
        deckNote: null,
      },
    },
    upcomingCards: [],
    ...overrides,
  };
}

async function renderLessonPage() {
  const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });

  return render(
    <I18nextProvider i18n={i18n}>
      <QueryClientProvider client={queryClient}>
        <ApiClientProvider client={apiClient}>
          <MemoryRouter initialEntries={["/srs/lessons/lsess_1"]}>
            <ToastProvider>
              <Routes>
                <Route path="/srs/lessons/:sessionId" element={<SRSLessonSessionPage />} />
                <Route path="/" element={<div data-testid="home-route">Home</div>} />
              </Routes>
            </ToastProvider>
          </MemoryRouter>
        </ApiClientProvider>
      </QueryClientProvider>
    </I18nextProvider>,
  );
}

describe("SRSLessonSessionPage", () => {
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

  it("walks Intro (omitting Back on step 1, skipping optional Vocab) directly into Quiz and Graduation", async () => {
    let quizStarted = false;
    let recordedBody: unknown = null;

    const quizSession = makeSession({ phase: "quiz" });
    const completedSession = makeSession({
      status: "completed",
      phase: "quiz",
      currentCard: null,
      completedAt: "2026-12-29T11:10:00Z",
      progress: {
        totalCards: 1,
        clearedCards: 1,
        remainingCards: 0,
        firstTryCorrectCards: 1,
        totalAttempts: 1,
      },
      graduation: {
        graduatedCount: 1,
        skippedCount: 0,
        firstDueAt: "2026-12-29T11:20:00Z",
        cards: [
          {
            cardId: "scard_1",
            entryId: "kan_hi",
            facetKey: "meaning",
            cardType: "kanji_meaning",
            dueAt: "2026-12-29T11:20:00Z",
            skippedAlreadyLearned: false,
          },
        ],
      },
    });

    server.use(
      http.get("*/api/v1/srs/lessons/sessions/lsess_1", () =>
        HttpResponse.json(quizStarted ? quizSession : makeSession()),
      ),
      http.post("*/api/v1/srs/lessons/sessions/lsess_1/start-quiz", () => {
        quizStarted = true;
        return HttpResponse.json(quizSession);
      }),
      http.post(
        "*/api/v1/srs/lessons/sessions/lsess_1/cards/lcard_1/result",
        async ({ request }) => {
          recordedBody = await request.json();
          return HttpResponse.json(completedSession);
        },
      ),
    );

    const { container } = await renderLessonPage();

    // Step 1 omits ← Back button and opens Meaning tab.
    expect(await screen.findByText("Fire")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Back" })).not.toBeInTheDocument();
    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();

    // Next advances Meaning → Reading → Strokes (optional Vocab skipped) with Start quiz → directly on Strokes!
    fireEvent.click(screen.getByRole("button", { name: "Next" }));
    expect(screen.getByRole("tab", { name: /Reading/ })).toHaveAttribute("aria-selected", "true");
    expect(screen.getByRole("button", { name: "Back" })).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "Next" }));
    expect(screen.getByRole("tab", { name: "Strokes" })).toHaveAttribute("aria-selected", "true");
    expect(screen.getByRole("tab", { name: "Vocab" })).toBeInTheDocument();

    // Direct quiz launch — zero interstitial screen!
    fireEvent.click(screen.getByRole("button", { name: "Start quiz" }));
    const input = await screen.findByRole("textbox");
    expect(quizStarted).toBe(true);

    // Submit correct answer and advance straight to Graduation summary.
    fireEvent.change(input, { target: { value: "Fire" } });
    fireEvent.submit(input.closest("form") as HTMLFormElement);

    const nextCardBtn = await screen.findByRole("button", { name: /Next card/ });
    fireEvent.click(nextCardBtn);

    expect(await screen.findByRole("heading", { name: "Lesson graduated" })).toBeInTheDocument();
    expect(recordedBody).toMatchObject({ outcome: "correct", overridden: false });
    expect(container.querySelector(".momiji-fallen-leaves")).not.toBeNull();
    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();
  });

  it("opens incremental writing-only lesson straight on Strokes with New badge", async () => {
    const writingOnlyIntro: SRSLessonSessionDetailDTO["introEntries"][number] = {
      ...baseKanjiIntro,
      targetFacets: [{ cardType: "kanji_writing", facetKey: "writing" }],
    };
    server.use(
      http.get("*/api/v1/srs/lessons/sessions/lsess_1", () =>
        HttpResponse.json(makeSession({ introEntries: [writingOnlyIntro] })),
      ),
    );

    await renderLessonPage();
    expect(await screen.findByRole("tab", { name: /Strokes.*New/ })).toHaveAttribute(
      "aria-selected",
      "true",
    );
    expect(screen.getByRole("button", { name: "Start quiz" })).toBeInTheDocument();
  });

  it("persists introIndex via PATCH across multiple entries, ignores IME arrow keys, and renders 404/abandoned states", async () => {
    const patchedIndices: number[] = [];
    const secondIntro: SRSLessonSessionDetailDTO["introEntries"][number] = {
      position: 1,
      entryId: "rad_sun",
      entryKind: "radical",
      originCollectionId: "col_n5",
      originLocale: "en",
      targetFacets: [{ cardType: "radical_naming", facetKey: "name" }],
      payload: {
        entryKind: "radical",
        character: "",
        slug: "no-char-rad",
        japaneseName: "",
        strokeCount: 2,
        kangxiNumber: null,
        positions: ["hen"],
        originKanji: undefined,
        activeLocale: "en",
        resolvedMeaningLocale: "en",
        meanings: [{ text: "Test radical", isPrimary: true, source: "base" }],
        userSynonyms: [],
        meaningMnemonic: null,
        meaningMnemonicLocale: "en",
        meaningMnemonicSource: "base",
        userMeaningMnemonic: null,
        deckNote: null,
      },
    };
    const writingOnlyFirst: SRSLessonSessionDetailDTO["introEntries"][number] = {
      ...baseKanjiIntro,
      targetFacets: [{ cardType: "kanji_writing", facetKey: "writing" }],
    };

    server.use(
      http.get("*/api/v1/srs/lessons/sessions/lsess_1", () =>
        HttpResponse.json(
          makeSession({
            entryCount: 2,
            introEntries: [writingOnlyFirst, secondIntro],
          }),
        ),
      ),
      http.patch("*/api/v1/srs/lessons/sessions/lsess_1", async ({ request }) => {
        const body = (await request.json()) as { introIndex?: number };
        if (typeof body.introIndex === "number") {
          patchedIndices.push(body.introIndex);
        }
        return HttpResponse.json(
          makeSession({
            entryCount: 2,
            introIndex: body.introIndex ?? 0,
            introEntries: [writingOnlyFirst, secondIntro],
          }),
        );
      }),
    );

    await renderLessonPage();
    expect(await screen.findByText("1 / 2")).toBeInTheDocument();

    // IME ArrowRight must not advance.
    fireEvent.keyDown(window, { key: "ArrowRight", isComposing: true });
    expect(screen.getByText("1 / 2")).toBeInTheDocument();

    // Advance from entry 0 (Strokes tab) to entry 1 (characterless radical).
    fireEvent.click(screen.getByRole("button", { name: "Next" }));
    expect(await screen.findByText("2 / 2")).toBeInTheDocument();
    expect(screen.getByText("no-char-rad")).toBeInTheDocument();
    expect(patchedIndices).toContain(1);

    cleanup();

    server.use(
      http.get("*/api/v1/srs/lessons/sessions/lsess_1", () =>
        HttpResponse.json({ code: "srs.lesson_not_found", message: "missing" }, { status: 404 }),
      ),
    );
    await renderLessonPage();
    expect(await screen.findByText("No lessons available")).toBeInTheDocument();
  });

  it("renders translated labels inside the Study options popover (no raw i18n keys)", async () => {
    server.use(
      http.get("*/api/v1/srs/lessons/sessions/lsess_1", () =>
        HttpResponse.json(makeSession({ introEntries: [baseKanjiIntro] })),
      ),
    );

    await renderLessonPage();
    await screen.findByRole("button", { name: "Study options" });
    fireEvent.click(screen.getByRole("button", { name: "Study options" }));
    const dialog = await screen.findByRole("dialog", { name: "Study options" });

    expect(dialog).toHaveTextContent("Meaning grading");
    expect(dialog).toHaveTextContent("Any 1");
    expect(dialog).toHaveTextContent("All shown");
    expect(dialog).toHaveTextContent("All hidden (Hard)");
    expect(dialog).toHaveTextContent("Reading count");
    expect(dialog).toHaveTextContent("Count shown");
    expect(dialog).toHaveTextContent("Count hidden (Hard)");
    expect(dialog).toHaveTextContent("Kun'yomi okurigana");
    expect(dialog).toHaveTextContent("Guided");
    expect(dialog).toHaveTextContent("Strict");
    expect(dialog.textContent).not.toMatch(/settings\./);
  });
});
