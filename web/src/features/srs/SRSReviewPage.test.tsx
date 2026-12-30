import "@testing-library/jest-dom/vitest";
import type { SRSReviewCardDTO, SRSReviewQueueResponseDTO, SRSSettingsDTO } from "@momiji/core/api";
import { createI18nInstance } from "@momiji/core/i18n";
import { toApiRichDoc } from "@momiji/core/overlays";
import { plainTextToRichDoc } from "@momiji/core/richtext";
import { ApiClientProvider } from "@momiji/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { HttpResponse, http } from "msw";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter, Route, Routes } from "react-router";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { setupMswServer } from "../../__tests__/mswServer";
import { apiClient } from "../../lib/api";
import { ToastProvider } from "../../ui/Toast/ToastProvider";
import { SRSReviewPage } from "./SRSReviewPage";

const server = setupMswServer();

class MockPointerEvent extends MouseEvent {
  readonly pointerId: number;
  readonly pointerType: string;
  readonly pressure: number;

  constructor(
    type: string,
    init: MouseEventInit & {
      pointerId?: number;
      pointerType?: string;
      pressure?: number;
    } = {},
  ) {
    super(type, init);
    this.pointerId = init.pointerId ?? 1;
    this.pointerType = init.pointerType ?? "pen";
    this.pressure = init.pressure ?? 0.5;
  }
}

const defaultSettings: SRSSettingsDTO = {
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

const baseIntervals = {
  again: {
    rating: "again" as const,
    nextState: "relearning" as const,
    dueAt: "2026-12-29T13:10:00Z",
    intervalSeconds: 600,
  },
  hard: {
    rating: "hard" as const,
    nextState: "review" as const,
    dueAt: "2026-12-31T13:00:00Z",
    intervalSeconds: 172_800,
  },
  good: {
    rating: "good" as const,
    nextState: "review" as const,
    dueAt: "2027-01-02T13:00:00Z",
    intervalSeconds: 345_600,
  },
  easy: {
    rating: "easy" as const,
    nextState: "review" as const,
    dueAt: "2027-01-07T13:00:00Z",
    intervalSeconds: 777_600,
  },
};

const kanjiMeaningCard: SRSReviewCardDTO = {
  cardId: "scard_fire",
  entryId: "kan_hi",
  entryKind: "kanji",
  facetKey: "meaning",
  fsrsState: "review",
  stability: 4,
  difficulty: 5,
  reps: 3,
  lapses: 0,
  step: 0,
  dueAt: "2026-12-29T12:00:00Z",
  lastReviewAt: "2026-12-25T12:00:00Z",
  buriedUntil: null,
  version: 2,
  originCollectionId: "col_n5",
  originLocale: "en",
  intervalPreviews: baseIntervals,
  cardType: "kanji_meaning",
  payload: {
    character: "火",
    strokeCount: 4,
    components: [],
    activeLocale: "en",
    resolvedMeaningLocale: "en",
    meanings: [{ text: "Fire", isPrimary: true, source: "base" }],
    userSynonyms: [],
    meaningMnemonic: toApiRichDoc(plainTextToRichDoc("A campfire flame.")),
    meaningMnemonicLocale: "en",
    meaningMnemonicSource: "base",
    userMeaningMnemonic: null,
    deckNote: null,
  },
};

const vocabReadingCard: SRSReviewCardDTO = {
  cardId: "scard_vocab",
  entryId: "voc_nihon",
  entryKind: "vocab",
  facetKey: "reading:vocab",
  fsrsState: "review",
  stability: 4,
  difficulty: 5,
  reps: 2,
  lapses: 0,
  step: 0,
  dueAt: "2026-12-29T12:00:00Z",
  lastReviewAt: "2026-12-25T12:00:00Z",
  buriedUntil: null,
  version: 1,
  originCollectionId: "col_n5",
  originLocale: "en",
  intervalPreviews: baseIntervals,
  cardType: "vocab_reading",
  payload: {
    displayForm: "日本",
    primaryReading: "にほん",
    furiganaSegments: [{ text: "日本", ruby: "にほん" }],
    activeLocale: "en",
    meanings: [],
    senses: [],
    readings: [
      {
        reading: "にほん",
        okurigana: "",
        isPrimary: true,
        isJoyo: true,
        source: "base",
      },
    ],
    kanji: [],
    readingMnemonic: toApiRichDoc(plainTextToRichDoc("Land of the rising sun.")),
    readingMnemonicLocale: "en",
    readingMnemonicSource: "base",
    userReadingMnemonic: null,
    deckNote: null,
  },
};

function makeQueue(items: SRSReviewCardDTO[]): SRSReviewQueueResponseDTO {
  return {
    items,
    total: items.length,
    buriedCount: 0,
    nextDueAt: "2026-12-29T18:00:00Z",
    asOf: "2026-12-29T12:00:00Z",
  };
}

async function renderReviewPage() {
  const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });

  return render(
    <I18nextProvider i18n={i18n}>
      <QueryClientProvider client={queryClient}>
        <ApiClientProvider client={apiClient}>
          <MemoryRouter initialEntries={["/srs/reviews"]}>
            <ToastProvider>
              <Routes>
                <Route path="/srs/reviews" element={<SRSReviewPage />} />
                <Route path="/" element={<div data-testid="home-route">Home</div>} />
              </Routes>
            </ToastProvider>
          </MemoryRouter>
        </ApiClientProvider>
      </QueryClientProvider>
    </I18nextProvider>,
  );
}

describe("SRSReviewPage", () => {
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
    vi.useRealTimers();
    vi.restoreAllMocks();
  });

  it("stages Hard via Tune popover (hotkey T + 2), commits with expectedVersion, and transitions to complete state", async () => {
    let graded = false;
    let gradeBody: Record<string, unknown> | null = null;
    server.use(
      http.get("*/api/v1/me/settings/srs", () => HttpResponse.json(defaultSettings)),
      http.get("*/api/v1/srs/reviews/queue", () =>
        HttpResponse.json(makeQueue(graded ? [] : [kanjiMeaningCard])),
      ),
      http.post("*/api/v1/srs/reviews/scard_fire/grade", async ({ request }) => {
        graded = true;
        gradeBody = (await request.json()) as Record<string, unknown>;
        return HttpResponse.json({
          cardId: "scard_fire",
          reviewLogId: "rlog_1",
          fsrsState: "review",
          stability: 5,
          difficulty: 5,
          elapsedDays: 4,
          scheduledDays: 2,
          reps: 4,
          lapses: 0,
          step: 0,
          dueAt: "2026-12-31T13:00:00Z",
          lastReviewAt: "2026-12-29T13:00:00Z",
          version: 3,
          buriedSiblingCount: 0,
          nextDueAt: "2026-12-29T18:00:00Z",
          replayed: false,
        });
      }),
    );

    const { container } = await renderReviewPage();
    const input = await screen.findByRole("textbox");
    expect(container.querySelectorAll("[style]:not(.toast)")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();

    fireEvent.change(input, { target: { value: "Fire" } });
    fireEvent.submit(input.closest("form") as HTMLFormElement);

    expect(await screen.findByText("Correct")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Mark incorrect" })).toBeInTheDocument();
    expect(container.querySelectorAll("[style]:not(.toast)")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();

    // Open Tune via keyboard T and choose Hard via key 2.
    fireEvent.keyDown(window, { key: "t" });
    await screen.findByRole("dialog", { name: "Tune grade" });
    fireEvent.keyDown(window, { key: "2" });

    expect(await screen.findByText("Correct → Hard")).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: /Next card/ }));
    await waitFor(() => {
      expect(gradeBody).toMatchObject({
        rating: "hard",
        modality: "typed",
        overridden: true,
        expectedVersion: 2,
      });
    });

    expect(
      await screen.findByRole("heading", { name: "Review session complete" }),
    ).toBeInTheDocument();
    expect(container.querySelector(".momiji-fallen-leaves")).not.toBeNull();
  });

  it("enforces Mistake Delay on wrong answer without Tune bypass, allows Mark correct / Undo, and patches personal synonym", async () => {
    let overlayPatch: Record<string, unknown> | null = null;
    server.use(
      http.get("*/api/v1/me/settings/srs", () => HttpResponse.json(defaultSettings)),
      http.get("*/api/v1/srs/reviews/queue", () =>
        HttpResponse.json(makeQueue([kanjiMeaningCard])),
      ),
      http.patch("*/api/v1/me/overlays/kan_hi", async ({ request }) => {
        overlayPatch = (await request.json()) as Record<string, unknown>;
        return HttpResponse.json({
          entryId: "kan_hi",
          synonyms: ["blaze"],
          hiddenBaseMeanings: [],
          hiddenBaseReadings: [],
          customReadings: [],
          meaningMnemonic: null,
          readingMnemonic: null,
          note: null,
          bookmarked: false,
          updatedAt: "2026-12-29T13:00:00Z",
        });
      }),
    );

    await renderReviewPage();
    const input = await screen.findByRole("textbox");

    vi.useFakeTimers();
    fireEvent.change(input, { target: { value: "blaze" } });
    fireEvent.submit(input.closest("form") as HTMLFormElement);

    const nextBtn = screen.getByRole("button", { name: /Next card/ });
    expect(nextBtn).toBeDisabled();

    // Selecting a rating in Tune must NOT bypass Mistake Delay.
    fireEvent.click(screen.getByRole("button", { name: "Tune grade" }));
    const tuneMenu = screen.getByRole("dialog", { name: "Tune grade" });
    fireEvent.click(within(tuneMenu).getByRole("menuitemradio", { name: /Hard/ }));
    expect(screen.getByRole("button", { name: /Next card/ })).toBeDisabled();

    // Advance partway and verify still disabled until full 1.5s completes.
    act(() => {
      vi.advanceTimersByTime(500);
    });
    expect(screen.getByRole("button", { name: /Next card/ })).toBeDisabled();

    act(() => {
      vi.advanceTimersByTime(1100);
    });
    expect(screen.getByRole("button", { name: /Next card/ })).toBeEnabled();
    vi.useRealTimers();

    // Personal synonym button is visible on wrong answer flow.
    const addSynBtn = await screen.findByRole("button", { name: "Add synonym" });
    fireEvent.click(addSynBtn);
    await waitFor(() => {
      expect(overlayPatch).toEqual({ synonyms: ["blaze"] });
    });
    expect(await screen.findByText("Correct")).toBeInTheDocument();
  });

  it("renders zero <rt> on unrevealed Flip Front and omits duplicate ruby lead on Flip Back with 2 neutral buttons", async () => {
    server.use(
      http.get("*/api/v1/me/settings/srs", () => HttpResponse.json(defaultSettings)),
      http.get("*/api/v1/srs/reviews/queue", () =>
        HttpResponse.json(makeQueue([vocabReadingCard])),
      ),
    );

    const { container } = await renderReviewPage();
    await screen.findByText("日本");

    // Switch to Flip modality.
    fireEvent.click(screen.getByRole("button", { name: /Answer mode: Typed/ }));
    expect(container.querySelector("rt")).toBeNull();
    expect(screen.getByRole("button", { name: "Reveal Answer" })).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "Reveal Answer" }));
    // Hero cap shows furigana <rt>, while EntryInfoTabs suppresses duplicate .srs-ruby-lead.
    expect(container.querySelector(".study-cap-hero rt")).toHaveTextContent("にほん");
    expect(container.querySelector(".srs-ruby-lead")).toBeNull();
    expect(screen.getByRole("button", { name: /Missed it/ })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /Got it/ })).toBeInTheDocument();
    expect(container.querySelectorAll("[style]:not(.toast)")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();
  });

  it("expands inline 4-button strip when showGradeTuning is enabled", async () => {
    server.use(
      http.get("*/api/v1/me/settings/srs", () =>
        HttpResponse.json({ ...defaultSettings, showGradeTuning: true }),
      ),
      http.get("*/api/v1/srs/reviews/queue", () =>
        HttpResponse.json(makeQueue([kanjiMeaningCard])),
      ),
    );

    await renderReviewPage();
    const input = await screen.findByRole("textbox");
    fireEvent.change(input, { target: { value: "Fire" } });
    fireEvent.submit(input.closest("form") as HTMLFormElement);

    const strip = await screen.findByRole("group", { name: "Tune grade" });
    expect(within(strip).getByRole("button", { name: /Again/ })).toBeInTheDocument();
    expect(within(strip).getByRole("button", { name: /Hard/ })).toBeInTheDocument();
    expect(within(strip).getByRole("button", { name: /Good/ })).toBeInTheDocument();
    expect(within(strip).getByRole("button", { name: /Easy/ })).toBeInTheDocument();
  });

  it("supports flipFourButtons with Space reveal and keyboard 1–4 commit, while blocking hotkeys when Settings is open", async () => {
    let gradeBody: Record<string, unknown> | null = null;
    server.use(
      http.get("*/api/v1/me/settings/srs", () =>
        HttpResponse.json({ ...defaultSettings, flipFourButtons: true }),
      ),
      http.get("*/api/v1/srs/reviews/queue", () =>
        HttpResponse.json(makeQueue([vocabReadingCard])),
      ),
      http.post("*/api/v1/srs/reviews/scard_vocab/grade", async ({ request }) => {
        gradeBody = (await request.json()) as Record<string, unknown>;
        return HttpResponse.json({
          cardId: "scard_vocab",
          reviewLogId: "rlog_flip",
          fsrsState: "review",
          stability: 5,
          difficulty: 5,
          elapsedDays: 4,
          scheduledDays: 4,
          reps: 3,
          lapses: 0,
          step: 0,
          dueAt: "2027-01-02T13:00:00Z",
          lastReviewAt: "2026-12-29T13:00:00Z",
          version: 2,
          buriedSiblingCount: 0,
          nextDueAt: null,
          replayed: false,
        });
      }),
    );

    await renderReviewPage();
    await screen.findByText("日本");

    fireEvent.click(screen.getByRole("button", { name: /Answer mode: Typed/ }));
    fireEvent.keyDown(window, { key: " " });

    expect(await screen.findByRole("button", { name: /Again/ })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /Hard/ })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /Good/ })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /Easy/ })).toBeInTheDocument();

    // Opening Settings popover blocks keyboard 1–4 grading.
    fireEvent.click(screen.getByRole("button", { name: "Study options" }));
    await screen.findByRole("dialog", { name: "Study options" });
    fireEvent.keyDown(window, { key: "3" });
    expect(gradeBody).toBeNull();

    // Closing Settings allows key 3 commit.
    fireEvent.click(screen.getByRole("button", { name: "Close options" }));
    fireEvent.keyDown(window, { key: "3" });
    await waitFor(() => {
      expect(gradeBody).toMatchObject({ rating: "good", modality: "flip", overridden: false });
    });
  });

  it("renders All caught up when initial queue is empty and ApiErrorBanner on queue error", async () => {
    server.use(
      http.get("*/api/v1/me/settings/srs", () => HttpResponse.json(defaultSettings)),
      http.get("*/api/v1/srs/reviews/queue", () => HttpResponse.json(makeQueue([]))),
    );

    await renderReviewPage();
    expect(await screen.findByRole("heading", { name: "All caught up" })).toBeInTheDocument();

    cleanup();

    server.use(
      http.get("*/api/v1/me/settings/srs", () => HttpResponse.json(defaultSettings)),
      http.get("*/api/v1/srs/reviews/queue", () =>
        HttpResponse.json({ code: "internal_error", message: "boom" }, { status: 500 }),
      ),
    );

    await renderReviewPage();
    expect(await screen.findByRole("alert")).toBeInTheDocument();
  });

  it("caps Easy on kanji_writing after misses or I don't know, hides target kanji on Flip Front, and commits modality writing", async () => {
    const writingCard: SRSReviewCardDTO = {
      cardId: "scard_write",
      entryId: "kan_mizu",
      entryKind: "kanji",
      facetKey: "writing",
      fsrsState: "review",
      stability: 4,
      difficulty: 5,
      reps: 2,
      lapses: 0,
      step: 0,
      dueAt: "2026-12-29T12:00:00Z",
      lastReviewAt: "2026-12-25T12:00:00Z",
      buriedUntil: null,
      version: 3,
      originCollectionId: "col_n5",
      originLocale: "en",
      intervalPreviews: baseIntervals,
      cardType: "kanji_writing",
      payload: {
        character: "水",
        strokeCount: 4,
        strokePaths: [
          "M52.77,15.08c0.98,0.92,1.67,2.49,1.76,5.52",
          "M14.75,46.75c1.5,0.5,3.25,0.5,4.75,0",
          "M81.5,28.75c0.08,0.45-0.15,1.7-0.65,2.28",
          "M56.5,46.5c6.5,11.25,18.25,25.5,27.5,32.75",
        ],
        components: [],
        activeLocale: "en",
        resolvedMeaningLocale: "en",
        meanings: ["water"],
        readings: [{ readingType: "on", reading: "スイ", okurigana: "" }],
        meaningMnemonic: null,
        meaningMnemonicLocale: "en",
        meaningMnemonicSource: "base",
        userMeaningMnemonic: null,
        deckNote: null,
      },
    };

    let gradeBody: Record<string, unknown> | null = null;
    server.use(
      http.get("*/api/v1/me/settings/srs", () => HttpResponse.json(defaultSettings)),
      http.get("*/api/v1/srs/reviews/queue", () => HttpResponse.json(makeQueue([writingCard]))),
      http.post("*/api/v1/srs/reviews/scard_write/grade", async ({ request }) => {
        gradeBody = (await request.json()) as Record<string, unknown>;
        return HttpResponse.json({
          cardId: "scard_write",
          reviewLogId: "rlog_write",
          fsrsState: "review",
          stability: 5,
          difficulty: 5,
          elapsedDays: 4,
          scheduledDays: 2,
          reps: 3,
          lapses: 0,
          step: 0,
          dueAt: "2026-12-31T13:00:00Z",
          lastReviewAt: "2026-12-29T13:00:00Z",
          version: 4,
          buriedSiblingCount: 0,
          nextDueAt: null,
          replayed: false,
        });
      }),
    );

    const { container } = await renderReviewPage();
    await screen.findByText("water");

    // Flip Front must NOT leak the target kanji character.
    fireEvent.click(screen.getByRole("button", { name: /Answer mode: Typed/ }));
    expect(container.querySelector(".study-cap-hero")).not.toHaveTextContent("水");
    expect(screen.getByText("water")).toBeInTheDocument();

    // Switch back to Typed/Writing canvas and trigger I don't know.
    fireEvent.click(screen.getByRole("button", { name: /Answer mode: Flip/ }));
    vi.useFakeTimers();
    fireEvent.click(screen.getByRole("button", { name: "I don't know" }));

    // Verdict bar shows Incorrect and disables Next card during Mistake Delay.
    expect(container.querySelector(".srs-verdict-bar")).toHaveAttribute(
      "data-outcome",
      "incorrect",
    );
    expect(screen.getByRole("button", { name: /Next card/ })).toBeDisabled();

    // Easy must be disabled/capped in Tune menu and key 4 must NOT select Easy.
    fireEvent.click(screen.getByRole("button", { name: "Tune grade" }));
    const tuneMenu = screen.getByRole("dialog", { name: "Tune grade" });
    const easyBtn = within(tuneMenu).getByRole("menuitemradio", { name: /Easy/ });
    expect(easyBtn).toBeDisabled();
    expect(easyBtn).toHaveTextContent("capped");
    fireEvent.keyDown(window, { key: "4" });
    expect(screen.queryByText("Correct → Easy")).not.toBeInTheDocument();

    // Tuning wrong answer up to Hard flips bar tone cleanly to Correct without bypassing Mistake Delay.
    fireEvent.keyDown(window, { key: "2" });
    expect(container.querySelector(".srs-verdict-bar")).toHaveAttribute("data-outcome", "correct");
    expect(screen.getByText("Correct → Hard")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /Next card/ })).toBeDisabled();

    act(() => {
      vi.advanceTimersByTime(1600);
    });
    expect(screen.getByRole("button", { name: /Next card/ })).toBeEnabled();
    vi.useRealTimers();

    fireEvent.click(screen.getByRole("button", { name: /Next card/ }));
    await waitFor(() => {
      expect(gradeBody).toMatchObject({
        rating: "hard",
        modality: "writing",
        overridden: true,
        expectedVersion: 3,
      });
    });
  });

  it("shows miss-count badge and disables Easy when StudyWritingCard completes with misses", async () => {
    const writingCard: SRSReviewCardDTO = {
      cardId: "scard_write_miss",
      entryId: "kan_ichi",
      entryKind: "kanji",
      facetKey: "writing",
      fsrsState: "review",
      stability: 4,
      difficulty: 5,
      reps: 1,
      lapses: 0,
      step: 0,
      dueAt: "2026-12-29T12:00:00Z",
      lastReviewAt: "2026-12-25T12:00:00Z",
      buriedUntil: null,
      version: 1,
      originCollectionId: "col_n5",
      originLocale: "en",
      intervalPreviews: baseIntervals,
      cardType: "kanji_writing",
      payload: {
        character: "一",
        strokeCount: 1,
        strokePaths: ["M10,50L95,50"],
        components: [],
        activeLocale: "en",
        resolvedMeaningLocale: "en",
        meanings: ["one"],
        readings: [{ readingType: "on", reading: "イチ", okurigana: "" }],
        meaningMnemonic: null,
        meaningMnemonicLocale: "en",
        meaningMnemonicSource: "base",
        userMeaningMnemonic: null,
        deckNote: null,
      },
    };

    let gradeBody: Record<string, unknown> | null = null;
    server.use(
      http.get("*/api/v1/me/settings/srs", () => HttpResponse.json(defaultSettings)),
      http.get("*/api/v1/srs/reviews/queue", () => HttpResponse.json(makeQueue([writingCard]))),
      http.post("*/api/v1/srs/reviews/scard_write_miss/grade", async ({ request }) => {
        gradeBody = (await request.json()) as Record<string, unknown>;
        return HttpResponse.json({
          cardId: "scard_write_miss",
          reviewLogId: "rlog_write_miss",
          fsrsState: "review",
          stability: 5,
          difficulty: 5,
          elapsedDays: 4,
          scheduledDays: 4,
          reps: 2,
          lapses: 0,
          step: 0,
          dueAt: "2027-01-02T13:00:00Z",
          lastReviewAt: "2026-12-29T13:00:00Z",
          version: 2,
          buriedSiblingCount: 0,
          nextDueAt: null,
          replayed: false,
        });
      }),
    );

    const prevPointerEvent = globalThis.PointerEvent;
    Object.defineProperty(globalThis, "PointerEvent", {
      configurable: true,
      writable: true,
      value: MockPointerEvent,
    });
    try {
      const { container } = await renderReviewPage();
      await screen.findByText("one");
      const svg = container.querySelector(".stroke-canvas-svg") as SVGSVGElement;
      expect(svg).not.toBeNull();
      vi.spyOn(svg, "getBoundingClientRect").mockReturnValue({
        x: 0,
        y: 0,
        left: 0,
        top: 0,
        width: 109,
        height: 109,
        right: 109,
        bottom: 109,
        toJSON: () => ({}),
      } as DOMRect);

      // Miss once by drawing vertical stroke instead of horizontal.
      fireEvent.pointerDown(svg, {
        pointerId: 1,
        pointerType: "pen",
        button: 0,
        clientX: 50,
        clientY: 10,
        pressure: 0.7,
      });
      fireEvent.pointerMove(svg, {
        pointerId: 1,
        pointerType: "pen",
        button: 0,
        clientX: 50,
        clientY: 95,
        pressure: 0.7,
      });
      fireEvent.pointerUp(svg, {
        pointerId: 1,
        pointerType: "pen",
        button: 0,
        clientX: 50,
        clientY: 95,
        pressure: 0.7,
      });

      // Then draw valid horizontal stroke matching M10,50L95,50 to complete with 1 miss.
      fireEvent.pointerDown(svg, {
        pointerId: 1,
        pointerType: "pen",
        button: 0,
        clientX: 10,
        clientY: 50,
        pressure: 0.7,
      });
      fireEvent.pointerMove(svg, {
        pointerId: 1,
        pointerType: "pen",
        button: 0,
        clientX: 95,
        clientY: 50,
        pressure: 0.7,
      });
      fireEvent.pointerUp(svg, {
        pointerId: 1,
        pointerType: "pen",
        button: 0,
        clientX: 95,
        clientY: 50,
        pressure: 0.7,
      });

      expect(await screen.findByText("1 miss")).toBeInTheDocument();

      fireEvent.click(screen.getByRole("button", { name: "Tune grade" }));
      const tuneMenu = screen.getByRole("dialog", { name: "Tune grade" });
      expect(within(tuneMenu).getByRole("menuitemradio", { name: /Easy/ })).toBeDisabled();
      fireEvent.keyDown(window, { key: "4" });
      expect(screen.queryByText("Correct → Easy")).not.toBeInTheDocument();
      fireEvent.click(screen.getByRole("button", { name: "Tune grade" }));

      fireEvent.click(screen.getByRole("button", { name: /Next card/ }));
      await waitFor(() => {
        expect(gradeBody).toMatchObject({ rating: "good", modality: "writing", overridden: false });
      });
    } finally {
      Object.defineProperty(globalThis, "PointerEvent", {
        configurable: true,
        writable: true,
        value: prevPointerEvent,
      });
    }
  });
});
