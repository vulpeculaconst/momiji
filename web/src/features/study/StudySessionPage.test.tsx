import "@testing-library/jest-dom/vitest";
import type {
  KanjiMeaningCardDTO,
  KanjiReadingCardDTO,
  KanjiWritingCardDTO,
  OverlayDTO,
  RadicalNamingCardDTO,
  StudyCardDTO,
  StudySessionDetailDTO,
  VocabMeaningCardDTO,
  VocabReadingCardDTO,
} from "@momiji/core/api";
import { createI18nInstance } from "@momiji/core/i18n";
import type { ApiRichDoc } from "@momiji/core/overlays";
import { plainTextToRichDoc } from "@momiji/core/richtext";
import { ApiClientProvider } from "@momiji/react";

function rt(text: string): ApiRichDoc {
  const doc = plainTextToRichDoc(text);
  if (!doc) {
    throw new Error(`Expected non-empty RichDoc for "${text}"`);
  }
  return doc as unknown as ApiRichDoc;
}

import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
  cleanup,
  createEvent,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter, Route, Routes, useLocation } from "react-router";
import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { setupMswServer } from "../../__tests__/mswServer";
import { App } from "../../App";
import { apiClient, subscribeAuthError } from "../../lib/api";
import { RichTextEditor, ToastProvider } from "../../ui";
import { AuthProvider, RequireAuth, SetupGate } from "../auth";
import { StudyFuriganaText } from "./StudyFuriganaText";
import { StudySessionPage } from "./StudySessionPage";

const server = setupMswServer();

function mswAuthHandlers() {
  return [
    http.get("*/api/v1/auth/status", () =>
      HttpResponse.json({
        setupRequired: false,
        registrationMode: "invite",
        publicLexiconRead: true,
      }),
    ),
    http.get("*/api/v1/me", () =>
      HttpResponse.json({
        id: "usr_1",
        username: "hana",
        displayName: "Hana",
        globalRole: "user",
        mustChangePassword: false,
        capabilities: ["lexicon.read"],
        createdAt: "2026-12-20T00:00:00Z",
        updatedAt: "2026-12-20T00:00:00Z",
      }),
    ),
    http.get("*/api/v1/me/settings/srs", () =>
      HttpResponse.json({ isDefault: false, timezone: "UTC" }),
    ),
  ];
}

function makeVocabReadingCard(overrides: Partial<VocabReadingCardDTO> = {}): VocabReadingCardDTO {
  return {
    id: "card_vr_1",
    entryId: "voc_jido",
    entryKind: "vocab",
    cardType: "vocab_reading",
    facetKey: "reading:vocab",
    sourceCollectionId: "col_1",
    status: "pending",
    attemptCount: 0,
    wrongCount: 0,
    lastOutcome: null,
    lastOverridden: false,
    payload: {
      activeLocale: "en",
      displayForm: "自動販売機",
      primaryReading: "じどうはんばいき",
      furiganaSegments: [
        { text: "自", ruby: "じ" },
        { text: "動", ruby: "どう" },
        { text: "販", ruby: "はん" },
        { text: "売", ruby: "ばい" },
        { text: "機", ruby: "き" },
      ],
      readings: [
        {
          reading: "じどうはんばいき",
          okurigana: "",
          isPrimary: true,
          isJoyo: true,
          source: "base",
        },
      ],
      meanings: ["vending machine"],
      senses: [
        {
          sortOrder: 0,
          pos: ["n", "v1", "v1"],
          glosses: ["vending machine"],
        },
      ],
      kanji: [
        { entryId: "k_self", character: "自", primaryMeaning: "self" },
        { entryId: "k_move", character: "動", primaryMeaning: "move" },
      ],
      readingMnemonic: rt("Automatically selling goods from a machine."),
      readingMnemonicLocale: "en",
      readingMnemonicSource: "base",
      userReadingMnemonic: null,
      deckNote: rt("Remember ばい has dakuten."),
      sourceCollectionId: "col_1",
      sourceCollectionTitle: "Genki I",
    },
    ...overrides,
  };
}

function makeVocabMeaningCard(overrides: Partial<VocabMeaningCardDTO> = {}): VocabMeaningCardDTO {
  return {
    id: "card_vm_1",
    entryId: "voc_gakusei",
    entryKind: "vocab",
    cardType: "vocab_meaning",
    facetKey: "meaning",
    sourceCollectionId: "col_1",
    status: "pending",
    attemptCount: 0,
    wrongCount: 0,
    lastOutcome: null,
    lastOverridden: false,
    payload: {
      activeLocale: "de",
      displayForm: "学生",
      primaryReading: "がくせい",
      usuallyKana: false,
      furiganaSegments: [
        { text: "学", ruby: "がく" },
        { text: "生", ruby: "せい" },
      ],
      meanings: [
        { text: "student", isPrimary: true, source: "base" },
        { text: "college student", isPrimary: false, source: "collection" },
        { text: "student", isPrimary: false, source: "collection" },
      ],
      userSynonyms: [],
      resolvedMeaningLocale: "en",
      senses: [{ sortOrder: 0, pos: ["n"], glosses: ["student"] }],
      kanji: [{ entryId: "k_life", character: "生", primaryMeaning: "life" }],
      meaningMnemonic: rt("Someone learning life."),
      meaningMnemonicLocale: "en",
      meaningMnemonicSource: "base",
      userMeaningMnemonic: null,
      deckNote: null,
      sourceCollectionId: "col_1",
      sourceCollectionTitle: "Genki I",
    },
    ...overrides,
  };
}

function makeKanjiMeaningCard(overrides: Partial<KanjiMeaningCardDTO> = {}): KanjiMeaningCardDTO {
  return {
    id: "card_km_1",
    entryId: "k_bright",
    entryKind: "kanji",
    cardType: "kanji_meaning",
    facetKey: "meaning",
    sourceCollectionId: "col_1",
    status: "pending",
    attemptCount: 0,
    wrongCount: 0,
    lastOutcome: null,
    lastOverridden: false,
    payload: {
      activeLocale: "en",
      character: "明",
      strokeCount: 8,
      jlptLevel: 4,
      joyoGrade: 2,
      meanings: [
        { text: "bright", isPrimary: true, source: "base" },
        { text: "light", isPrimary: false, source: "base" },
      ],
      userSynonyms: [],
      resolvedMeaningLocale: "en",
      components: [
        {
          componentId: "rad_sun",
          kind: "radical",
          character: "日",
          displayName: "Sun",
          role: "semantic",
          sortOrder: 0,
        },
        {
          componentId: "rad_nochar",
          kind: "radical",
          character: null,
          slug: "k-no-char",
          displayName: "Unknown",
          role: "component",
          sortOrder: 1,
        },
        {
          componentId: "k_moon",
          kind: "kanji",
          character: "月",
          displayName: "Moon",
          role: "phonetic",
          sortOrder: 2,
        },
      ],
      meaningMnemonic: rt("Sun and moon make it bright."),
      meaningMnemonicLocale: "en",
      meaningMnemonicSource: "base",
      userMeaningMnemonic: null,
      deckNote: null,
    },
    ...overrides,
  };
}

function makeKanjiReadingCard(
  readingType: "on" | "kun" | "nanori" = "on",
  overrides: Partial<KanjiReadingCardDTO> = {},
): KanjiReadingCardDTO {
  return {
    id: "card_kr_1",
    entryId: "k_bright",
    entryKind: "kanji",
    cardType: "kanji_reading",
    facetKey: `reading:${readingType}`,
    sourceCollectionId: "col_1",
    status: "pending",
    attemptCount: 0,
    wrongCount: 0,
    lastOutcome: null,
    lastOverridden: false,
    payload: {
      activeLocale: "en",
      character: "明",
      readingType,
      readings:
        readingType === "on"
          ? [
              { reading: "メイ", okurigana: "", isPrimary: true, isJoyo: true, source: "base" },
              { reading: "ミョウ", okurigana: "", isPrimary: false, isJoyo: true, source: "base" },
            ]
          : readingType === "kun"
            ? [
                {
                  reading: "あか",
                  okurigana: "るい",
                  isPrimary: true,
                  isJoyo: true,
                  source: "base",
                },
              ]
            : [
                {
                  reading: "あきら",
                  okurigana: "",
                  isPrimary: true,
                  isJoyo: false,
                  source: "base",
                },
              ],
      meanings: ["bright", "light"],
      components: [
        {
          componentId: "k_moon",
          kind: "kanji",
          character: "月",
          displayName: "Moon",
          role: "phonetic",
          sortOrder: 0,
        },
      ],
      readingMnemonic: rt("Bright light mnemonic."),
      readingMnemonicLocale: "en",
      readingMnemonicSource: "base",
      userReadingMnemonic: null,
      deckNote: null,
    },
    ...overrides,
  };
}

function makeRadicalNamingCard(
  overrides: Partial<RadicalNamingCardDTO> = {},
): RadicalNamingCardDTO {
  return {
    id: "card_rad_1",
    entryId: "rad_water",
    entryKind: "radical",
    cardType: "radical_naming",
    facetKey: "name",
    sourceCollectionId: "col_1",
    status: "pending",
    attemptCount: 0,
    wrongCount: 0,
    lastOutcome: null,
    lastOverridden: false,
    payload: {
      activeLocale: "en",
      resolvedMeaningLocale: "en",
      character: "氵",
      slug: "sanzui",
      japaneseName: "さんずい",
      kangxiNumber: 85,
      strokeCount: 3,
      positions: ["hen"],
      originKanji: {
        entryId: "k_water",
        character: "水",
        primaryMeaning: "water",
      },
      meanings: [{ text: "water", isPrimary: true, source: "base" }],
      userSynonyms: [],
      meaningMnemonic: rt("Three drops of water."),
      meaningMnemonicLocale: "en",
      meaningMnemonicSource: "base",
      userMeaningMnemonic: null,
      deckNote: null,
      sourceCollectionId: "col_1",
      sourceCollectionTitle: "Genki I",
    },
    ...overrides,
  };
}

function makeKanjiWritingCard(overrides: Partial<KanjiWritingCardDTO> = {}): KanjiWritingCardDTO {
  return {
    id: "card_kw_1",
    entryId: "k_ten",
    entryKind: "kanji",
    cardType: "kanji_writing",
    facetKey: "writing",
    sourceCollectionId: "col_1",
    status: "pending",
    attemptCount: 0,
    wrongCount: 0,
    lastOutcome: null,
    lastOverridden: false,
    payload: {
      activeLocale: "en",
      resolvedMeaningLocale: "en",
      character: "十",
      jlptLevel: 5,
      joyoGrade: 1,
      strokeCount: 2,
      strokePaths: ["M19.5,39.86L87.12,36.65", "M51.75,10.5L53.5,98.75"],
      meanings: ["ten"],
      readings: [{ reading: "ジュウ", okurigana: "", readingType: "on" }],
      components: [
        {
          componentId: "rad_one",
          kind: "radical",
          character: "一",
          displayName: "one",
          role: "semantic",
          sortOrder: 0,
        },
      ],
      meaningMnemonic: rt("Crossed lines make ten."),
      meaningMnemonicLocale: "en",
      meaningMnemonicSource: "base",
      userMeaningMnemonic: null,
      deckNote: rt("Horizontal first."),
      sourceCollectionId: "col_1",
      sourceCollectionTitle: "Genki I",
    },
    ...overrides,
  };
}

function makeSession(
  currentCard: StudyCardDTO | null,
  overrides: Partial<StudySessionDetailDTO> = {},
): StudySessionDetailDTO {
  return {
    id: "sess_1",
    kind: "adhoc",
    status: currentCard ? "active" : "completed",
    order: "deck_interleaved",
    retryMissed: true,
    cardTypes: ["kanji_meaning", "kanji_reading", "vocab_meaning", "vocab_reading"],
    source: {
      kind: "collection",
      collectionId: "col_1",
      collectionTitle: "Genki I",
      includeSubcollections: false,
      activeLocale: "en",
    },
    settings: {
      modality: "typed",
      meaningStrictness: "any_one",
      readingStrictness: "count_shown",
      okuriganaMode: "guided",
    },
    progress: {
      totalCards: 10,
      clearedCards: 2,
      failedCards: 1,
      remainingCards: currentCard ? 7 : 0,
      firstTryCorrectCards: 2,
      totalAttempts: 4,
      accuracy: 0.67,
    },
    currentCard,
    upcomingCards: [],
    createdAt: "2026-12-22T10:00:00Z",
    updatedAt: "2026-12-22T10:05:00Z",
    lastActivityAt: "2026-12-22T10:05:00Z",
    completedAt: currentCard ? null : "2026-12-22T10:10:00Z",
    expiresAt: "2026-12-29T10:00:00Z",
    ...overrides,
  };
}

function makeOverlayDTO(
  entryId: string,
  entryKind: OverlayDTO["entryKind"],
  overrides: Partial<OverlayDTO> = {},
): OverlayDTO {
  return {
    entryId,
    entryKind,
    exists: true,
    bookmarked: false,
    tags: [],
    readingSelectionMode: "all_except_hidden",
    readingRules: [],
    customReadings: [],
    meaningSelectionMode: "all_except_hidden",
    meaningRules: [],
    synonyms: [],
    meaningMnemonic: null,
    readingMnemonic: null,
    note: null,
    createdAt: "2026-12-22T12:00:00Z",
    updatedAt: "2026-12-22T12:00:00Z",
    ...overrides,
  };
}

function LocationEcho() {
  const location = useLocation();
  return <div data-testid="location-echo">{`${location.pathname}${location.search}`}</div>;
}

async function renderStudyRoute(initialEntry = "/study/sess_1", useFullApp = false) {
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
        <MemoryRouter initialEntries={[initialEntry]}>
          <ToastProvider>
            {useFullApp ? (
              <App />
            ) : (
              <ApiClientProvider client={apiClient}>
                <AuthProvider onLogoutNavigate={vi.fn()} subscribeAuthError={subscribeAuthError}>
                  <Routes>
                    <Route element={<SetupGate />}>
                      <Route element={<RequireAuth />}>
                        <Route path="/study/:sessionId" element={<StudySessionPage />} />
                      </Route>
                    </Route>
                    <Route path="/" element={<div data-testid="home-route">Home</div>} />
                  </Routes>
                </AuthProvider>
              </ApiClientProvider>
            )}
            <LocationEcho />
          </ToastProvider>
        </MemoryRouter>
      </QueryClientProvider>
    </I18nextProvider>,
  );
}

function expectNoInjectedOrInlineStyles(root: ParentNode = document.body) {
  expect(root.querySelector('img[src="x"]')).toBeNull();
  expect(root.querySelector("script")).toBeNull();
  expect(root.querySelector("[style]")).toBeNull();
}

describe("StudyFuriganaText", () => {
  afterEach(() => {
    cleanup();
  });

  it("never puts answer <rt> readings in Front DOM and reveals <ruby> on Back", () => {
    const segments = [{ text: "生", ruby: "う" }, { text: "まれる" }];
    const { container, rerender } = render(
      <StudyFuriganaText segments={segments} displayForm="生まれる" revealed={false} />,
    );
    expect(container.querySelector("ruby")).toBeNull();
    expect(container.querySelector("rt")).toBeNull();
    expect(container.textContent).toBe("生まれる");

    rerender(<StudyFuriganaText segments={segments} displayForm="生まれる" revealed={true} />);
    expect(container.querySelector("ruby")).not.toBeNull();
    expect(container.querySelector("rt")?.textContent).toBe("う");
  });

  it("omits <ruby> for pure-kana words even when revealed", () => {
    const { container } = render(
      <StudyFuriganaText segments={[{ text: "ありがとう" }]} displayForm="ありがとう" revealed />,
    );
    expect(container.querySelector("ruby")).toBeNull();
    expect(container.textContent).toBe("ありがとう");
  });
});

describe("StudySessionPage", () => {
  beforeAll(() => {
    const emptyRect = {
      x: 0,
      y: 0,
      top: 0,
      left: 0,
      right: 0,
      bottom: 0,
      width: 0,
      height: 0,
      toJSON: () => ({}),
    } as DOMRect;
    if (typeof Range !== "undefined") {
      if (!Range.prototype.getClientRects) {
        Range.prototype.getClientRects = () =>
          ({
            length: 0,
            item: () => null,
            [Symbol.iterator]: function* () {},
          }) as DOMRectList;
      }
      if (!Range.prototype.getBoundingClientRect) {
        Range.prototype.getBoundingClientRect = () => emptyRect;
      }
    }
    if (typeof Text !== "undefined" && !("getClientRects" in Text.prototype)) {
      Object.defineProperty(Text.prototype, "getClientRects", {
        value: () =>
          ({
            length: 0,
            item: () => null,
            [Symbol.iterator]: function* () {},
          }) as DOMRectList,
      });
    }
    if (typeof Element !== "undefined" && !Element.prototype.scrollIntoView) {
      Element.prototype.scrollIntoView = () => {};
    }
    if (typeof document !== "undefined" && !("elementFromPoint" in document)) {
      Object.defineProperty(document, "elementFromPoint", {
        configurable: true,
        value: () => null,
      });
    }
  });
  beforeEach(() => {
    server.use(...mswAuthHandlers());
  });

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("mounts /study/:sessionId outside AppShell without global header, footer, or mobile nav", async () => {
    server.use(
      http.get("*/api/v1/study/sessions/sess_1", () =>
        HttpResponse.json(makeSession(makeVocabReadingCard())),
      ),
    );

    await renderStudyRoute("/study/sess_1", true);

    await screen.findByText("自動販売機");
    expect(document.querySelector(".site-header")).toBeNull();
    expect(document.querySelector(".site-footer")).toBeNull();
    expect(document.querySelector(".mobile-bottom-nav")).toBeNull();
    expect(screen.getByText("03 / 10")).toBeInTheDocument();
    expectNoInjectedOrInlineStyles();
  });

  it("renders vocab reading Front without <rt>, guards wrong script, grades correct, and shows clean Back", async () => {
    const user = userEvent.setup();
    const recordSpy = vi.fn();
    const session = makeSession(makeVocabReadingCard());

    server.use(
      http.get("*/api/v1/study/sessions/sess_1", () => HttpResponse.json(session)),
      http.post("*/api/v1/study/sessions/sess_1/cards/card_vr_1/result", async ({ request }) => {
        const body = await request.json();
        recordSpy(body);
        return HttpResponse.json(makeSession(makeKanjiMeaningCard()));
      }),
    );

    const { container } = await renderStudyRoute();

    await screen.findByText("自動販売機");
    // No answer <rt> on Front
    expect(container.querySelector("rt")).toBeNull();
    // Unambiguous Hiragana placeholder
    const input = screen.getByPlaceholderText("ひらがな");
    expect(input).toHaveFocus();
    // Borderless top-right cue
    expect(container.querySelector(".study-cap-cue")?.textContent).toBe("Reading");

    // Accessibility check on Front
    expect(await axe(container)).toHaveNoViolations();

    // Non-penalizing Katakana script guard
    fireEvent.change(input, { target: { value: "ジドウハンバイキ" } });
    await user.click(screen.getByRole("button", { name: "Submit" }));
    expect(screen.getByRole("status")).toHaveTextContent("Type in Hiragana.");
    expect(recordSpy).not.toHaveBeenCalled();

    // Correct submission reveals stationary <ruby> cap & flush Moss Pine bar (no 4th strip)
    fireEvent.change(input, { target: { value: "じどうはんばいき" } });
    await user.click(screen.getByRole("button", { name: "Submit" }));

    expect(container.querySelectorAll("ruby").length).toBe(5);
    expect(container.querySelector(".study-verdict-bar")).toHaveAttribute(
      "data-verdict",
      "correct",
    );
    expect(container.querySelector(".study-verdict-answer")?.textContent).toBe("Correct");
    expect(container.querySelector(".study-diff-list")).toBeNull();
    expect(container.querySelector(".vd-escape-strip")).toBeNull();
    // Inline Mark incorrect beside Next card
    expect(screen.getByRole("button", { name: "Mark incorrect" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Next card" })).toBeInTheDocument();

    // Deduplicated POS chips, zero inline entity seals, zero Parent badge, zero alt readings
    expect(container.querySelectorAll(".study-cap-chip")).toHaveLength(2);
    expect(container.querySelector(".study-cap-alt-readings")).toBeNull();
    expect(container.querySelector(".kanji-parent-tag")).toBeNull();
    const kanjiLink = screen.getByRole("link", { name: /自 self/i });
    expect(kanjiLink).toHaveAttribute("href", "/lexicon/kanji/k_self?deck=col_1");
    expect(kanjiLink).toHaveAttribute("target", "_blank");
    expect(kanjiLink).toHaveAttribute("rel", "noopener noreferrer");
    expect(kanjiLink.querySelector("svg")).toBeNull();

    // Accessibility check on Back
    expect(await axe(container)).toHaveNoViolations();
    expectNoInjectedOrInlineStyles();

    // Advance card commits result
    await user.click(screen.getByRole("button", { name: "Next card" }));
    await screen.findByText("明");
    expect(recordSpy).toHaveBeenCalledTimes(1);
    expect(recordSpy.mock.calls[0]?.[0]).toMatchObject({
      outcome: "correct",
      overridden: false,
    });
  });

  it("supports Vocab Meaning personal synonym write-back without mutating deck overlays or showing Active echo", async () => {
    const user = userEvent.setup();
    let patchPayload: unknown = null;

    server.use(
      http.get("*/api/v1/study/sessions/sess_1", () =>
        HttpResponse.json(makeSession(makeVocabMeaningCard())),
      ),
      http.patch("*/api/v1/me/overlays/voc_gakusei", async ({ request }) => {
        patchPayload = await request.json();
        return HttpResponse.json(
          makeOverlayDTO("voc_gakusei", "vocab", {
            synonyms: ["pupil"],
          }),
        );
      }),
    );

    const { container } = await renderStudyRoute();
    const input = await screen.findByPlaceholderText("Meaning");
    await user.type(input, "pupil");
    await user.click(screen.getByRole("button", { name: "Submit" }));

    // Oxblood verdict bar + escape controls inside desk (not beige 4th strip)
    expect(container.querySelector(".study-verdict-bar")).toHaveAttribute("data-verdict", "wrong");
    expect(container.querySelector(".study-verdict-answer")?.textContent).toBe("pupil");
    expect(screen.getByRole("button", { name: "Mark correct" })).toBeInTheDocument();

    // Zero Active: echo; clearly labels read-only Deck synonyms & EN fallback pill
    expect(container.textContent).not.toContain("Active:");
    expect(screen.getByText("Deck synonyms: college student")).toBeInTheDocument();
    expect(screen.getByText("Showing EN")).toBeInTheDocument();
    // Single-sense POS chips live strictly under the cap, not duplicated in the sense item
    expect(container.querySelectorAll(".study-cap-chip").length).toBeGreaterThan(0);
    expect(container.querySelector(".study-sense-badges")).toBeNull();

    // Add synonym saves to personal user_overlays, auto-flips to overridden correct & restores focus to Next card
    await user.click(screen.getByRole("button", { name: /Add "pupil" as synonym/i }));
    await waitFor(() => {
      expect(patchPayload).toEqual({ synonyms: ["pupil"] });
    });
    await waitFor(() => {
      expect(container.querySelector(".study-verdict-bar")).toHaveAttribute(
        "data-verdict",
        "correct",
      );
    });
    expect(screen.getByRole("button", { name: "Next card" })).toHaveFocus();
    expect(screen.getByText("Marked correct")).toBeInTheDocument();
    expect(screen.getByText("Your synonyms")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Remove synonym pupil" })).toBeInTheDocument();
    await waitFor(() => {
      expect(document.querySelector(".toast-message")).toHaveTextContent(
        'Added "pupil" as a personal synonym.',
      );
    });
  });

  it("renders Kanji On'yomi readings once with middot separator, katakana placeholder, and phonetic-only icon", async () => {
    const user = userEvent.setup();
    server.use(
      http.get("*/api/v1/study/sessions/sess_1", () =>
        HttpResponse.json(makeSession(makeKanjiReadingCard("on"))),
      ),
    );

    const { container } = await renderStudyRoute();
    await screen.findByText("明");
    expect(container.querySelector(".study-cap-cue")?.textContent).toBe("On'yomi");
    expect(screen.getAllByPlaceholderText("カタカナ")).toHaveLength(2);
    expect(await axe(container)).toHaveNoViolations();

    await user.click(screen.getByRole("button", { name: "I don't know" }));
    expect(screen.getByText("Shown answer")).toBeInTheDocument();
    expect(container.querySelector(".study-kanji-readings-line")?.textContent).toBe("メイ·ミョウ");

    const phoneticChip = screen.getByRole("link", { name: /月 Moon/i });
    expect(phoneticChip).toHaveClass("study-ref-chip--phonetic");
    expect(phoneticChip.querySelector("svg")).not.toBeNull();
    expect(await axe(container)).toHaveNoViolations();
  });

  it("renders Kanji Meaning component chips without entity seals and with radical mark for characterless radical", async () => {
    const user = userEvent.setup();
    server.use(
      http.get("*/api/v1/study/sessions/sess_1", () =>
        HttpResponse.json(makeSession(makeKanjiMeaningCard())),
      ),
    );

    const { container } = await renderStudyRoute();
    const input = await screen.findByPlaceholderText("Meaning");
    expect(await axe(container)).toHaveNoViolations();
    await user.type(input, "brght"); // 1-char typo -> close match
    await user.click(screen.getByRole("button", { name: "Submit" }));

    expect(container.querySelector(".study-verdict-answer")?.textContent).toBe("brght");
    expect(screen.getByText("Close enough")).toBeInTheDocument();
    const sunChip = screen.getByRole("link", { name: /日 Sun/i });
    expect(sunChip.querySelector("svg")).toBeNull();
    const noCharChip = screen.getByRole("link", { name: /Unknown/i });
    expect(noCharChip.querySelector("svg")).not.toBeNull();
    expect(await axe(container)).toHaveNoViolations();
  });

  it("supports Flip mode reveal and self-grade Missed/Got it", async () => {
    const user = userEvent.setup();
    const flipSession = makeSession(makeVocabReadingCard(), {
      settings: {
        modality: "flip",
        meaningStrictness: "any_one",
        readingStrictness: "count_shown",
        okuriganaMode: "guided",
      },
    });
    server.use(
      http.get("*/api/v1/study/sessions/sess_1", () => HttpResponse.json(flipSession)),
      http.post("*/api/v1/study/sessions/sess_1/cards/card_vr_1/result", () =>
        HttpResponse.json(makeSession(null, { status: "completed" })),
      ),
    );

    const { container } = await renderStudyRoute();
    await user.click(await screen.findByRole("button", { name: "Reveal answer" }));
    expect(screen.getByRole("button", { name: "Missed it" })).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
    await user.click(screen.getByRole("button", { name: "Got it" }));
    expect(screen.getByRole("button", { name: "Next card" })).toHaveFocus();
    await user.click(screen.getByRole("button", { name: "Next card" }));
    await screen.findByText("Practice complete");
  });

  it("supports Hard-mode chip entry with Add button and renders diff chips on submit", async () => {
    const user = userEvent.setup();
    const hardSession = makeSession(makeKanjiMeaningCard(), {
      settings: {
        modality: "typed",
        meaningStrictness: "all_hidden",
        readingStrictness: "count_shown",
        okuriganaMode: "guided",
      },
    });
    server.use(http.get("*/api/v1/study/sessions/sess_1", () => HttpResponse.json(hardSession)));

    const { container } = await renderStudyRoute();
    const field = await screen.findByPlaceholderText("Add a meaning");
    await user.type(field, "bright");
    await user.click(screen.getByRole("button", { name: "Add" }));
    await user.type(field, "shiny");
    await user.click(screen.getByRole("button", { name: "Add" }));
    await user.click(screen.getByRole("button", { name: "Submit" }));

    expect(container.querySelector(".study-verdict-answer")?.textContent).toBe("Not quite");
    const diffChips = container.querySelectorAll(".study-diff-chip");
    expect(diffChips).toHaveLength(3);
    expect(container.querySelector('[data-diff="hit"]')?.textContent).toContain("bright");
    expect(container.querySelector('[data-diff="wrong"]')?.textContent).toContain("shiny");
    expect(container.querySelector('[data-diff="missing"]')?.textContent).toContain("light");
    expect(await axe(container)).toHaveNoViolations();
  });

  it("omits duplicate verdict text and all-hit diff chips on exact-correct multi-reading Kanji On'yomi", async () => {
    const user = userEvent.setup();
    server.use(
      http.get("*/api/v1/study/sessions/sess_1", () =>
        HttpResponse.json(makeSession(makeKanjiReadingCard("on"))),
      ),
    );

    const { container } = await renderStudyRoute();
    const slots = await screen.findAllByPlaceholderText("カタカナ");
    fireEvent.change(slots[0] as HTMLElement, { target: { value: "メイ" } });
    fireEvent.change(slots[1] as HTMLElement, { target: { value: "ミョウ" } });
    await user.click(screen.getByRole("button", { name: "Submit" }));

    expect(container.querySelector(".study-verdict-bar")).toHaveAttribute(
      "data-verdict",
      "correct",
    );
    expect(container.querySelector(".study-verdict-answer")?.textContent).toBe("Correct");
    expect(container.querySelector(".study-diff-list")).toBeNull();
    expect(container.querySelector(".study-kanji-readings-line")?.textContent).toBe("メイ·ミョウ");
  });

  it("keeps Skipped label and partial diff chips on multi-reading I don't know", async () => {
    const user = userEvent.setup();
    server.use(
      http.get("*/api/v1/study/sessions/sess_1", () =>
        HttpResponse.json(makeSession(makeKanjiReadingCard("on"))),
      ),
    );

    const { container } = await renderStudyRoute();
    const slots = await screen.findAllByPlaceholderText("カタカナ");
    fireEvent.change(slots[0] as HTMLElement, { target: { value: "メイ" } });
    await user.click(screen.getByRole("button", { name: "I don't know" }));

    expect(container.querySelector(".study-verdict-answer")?.textContent).toBe("Shown answer");
    const diffChips = container.querySelectorAll(".study-diff-chip");
    expect(diffChips).toHaveLength(2);
    expect(container.querySelector('[data-diff="hit"]')?.textContent).toContain("メイ");
    expect(container.querySelector('[data-diff="missing"]')?.textContent).toContain("ミョウ");
  });

  it("persists Settings PATCH, ignores IME keydown, and opens End practice ConfirmDialog -> Summary", async () => {
    const user = userEvent.setup();
    const patchSpy = vi.fn();
    const session = makeSession(makeVocabReadingCard());

    server.use(
      http.get("*/api/v1/study/sessions/sess_1", () => HttpResponse.json(session)),
      http.patch("*/api/v1/study/sessions/sess_1", async ({ request }) => {
        const body = await request.json();
        patchSpy(body);
        return HttpResponse.json({
          ...session,
          settings: { ...session.settings, ...(body as { settings: object }).settings },
        });
      }),
      http.post("*/api/v1/study/sessions/sess_1/abandon", () =>
        HttpResponse.json(makeSession(null, { status: "abandoned" })),
      ),
    );

    await renderStudyRoute();
    await screen.findByText("自動販売機");

    // IME composing Enter calls preventDefault() so native browsers never submit the form mid-composition
    const input = screen.getByPlaceholderText("ひらがな");
    const imeEvent = createEvent.keyDown(input, { key: "Enter", keyCode: 229, isComposing: true });
    fireEvent(input, imeEvent);
    expect(imeEvent.defaultPrevented).toBe(true);
    expect(screen.queryByRole("status")).toBeNull();

    const keyCodeOnlyIme = createEvent.keyDown(input, { key: "Enter", keyCode: 229 });
    fireEvent(input, keyCodeOnlyIme);
    expect(keyCodeOnlyIme.defaultPrevented).toBe(true);
    expect(screen.queryByRole("status")).toBeNull();

    // Open settings popover & toggle modality
    await user.click(screen.getByRole("button", { name: "Settings" }));
    const flipRadios = screen.getAllByRole("radio", { name: "Flip" });
    await user.click(flipRadios[0] as HTMLElement);
    await waitFor(() => {
      expect(patchSpy).toHaveBeenCalledWith({ settings: { modality: "flip" } });
    });

    // End practice flow
    await user.click(screen.getByRole("button", { name: "End practice" }));
    const dialog = await screen.findByRole("dialog", { name: "End this practice session?" });
    await user.click(within(dialog).getByRole("button", { name: "End practice" }));
    await screen.findByText("Practice ended");
  });

  it("renders neutral Summary card with Practice again creating a fresh session", async () => {
    const user = userEvent.setup();
    server.use(
      http.get("*/api/v1/study/sessions/sess_1", () =>
        HttpResponse.json(makeSession(null, { status: "completed" })),
      ),
      http.post("*/api/v1/study/sessions", () =>
        HttpResponse.json(makeSession(makeKanjiMeaningCard(), { id: "sess_2" }), { status: 201 }),
      ),
      http.get("*/api/v1/study/sessions/sess_2", () =>
        HttpResponse.json(makeSession(makeKanjiMeaningCard(), { id: "sess_2" })),
      ),
    );

    const { container } = await renderStudyRoute();
    await screen.findByText("Practice complete");
    // Settings & Modality controls are absent on completed Summary
    expect(screen.queryByRole("button", { name: "Settings" })).toBeNull();
    expect(screen.queryByRole("button", { name: /Answer mode:/i })).toBeNull();
    expect(container.querySelector(".study-summary-card")).not.toHaveAttribute("data-entity");
    expect(screen.getByText("67%")).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Back to deck" })).toHaveAttribute(
      "href",
      "/decks/col_1",
    );
    expect(await axe(container)).toHaveNoViolations();

    await user.click(screen.getByRole("button", { name: "Practice again" }));
    await waitFor(() => {
      expect(screen.getByTestId("location-echo")).toHaveTextContent("/study/sess_2");
    });
  });

  it("renders 404 not-found state cleanly", async () => {
    server.use(
      http.get("*/api/v1/study/sessions/missing", () =>
        HttpResponse.json(
          { code: "study.session_not_found", message: "Not found" },
          { status: 404 },
        ),
      ),
    );

    const { container } = await renderStudyRoute("/study/missing");
    await screen.findByText("Practice session was not found.");
    expect(within(screen.getByRole("main")).getByRole("link", { name: "Home" })).toHaveAttribute(
      "href",
      "/",
    );
    expect(await axe(container)).toHaveNoViolations();
  });

  it("toggles (i) legend popover with I hotkey only when focus is outside inputs", async () => {
    server.use(
      http.get("*/api/v1/study/sessions/sess_1", () =>
        HttpResponse.json(makeSession(makeVocabReadingCard())),
      ),
    );

    await renderStudyRoute();
    await screen.findByText("自動販売機");
    const input = screen.getByPlaceholderText("ひらがな");
    fireEvent.keyDown(input, { key: "i" });
    expect(screen.queryByRole("dialog", { name: "Legend & shortcuts" })).toBeNull();

    fireEvent.keyDown(window, { key: "i" });
    expect(screen.getByRole("dialog", { name: "Legend & shortcuts" })).toBeInTheDocument();
  });

  it("offers escape-hatch Add synonym on read-only decks while displaying existing userSynonyms pills", async () => {
    const user = userEvent.setup();
    const cardWithUserSyn = makeVocabMeaningCard({
      payload: {
        ...makeVocabMeaningCard().payload,
        userSynonyms: ["pupil"],
      },
    });
    server.use(
      http.get("*/api/v1/study/sessions/sess_1", () =>
        HttpResponse.json(makeSession(cardWithUserSyn)),
      ),
    );

    await renderStudyRoute();
    const input = await screen.findByPlaceholderText("Meaning");
    await user.type(input, "otherword");
    await user.click(screen.getByRole("button", { name: "Submit" }));
    expect(screen.getByRole("button", { name: "Mark correct" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /Add "otherword" as synonym/i })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Remove synonym pupil" })).toBeInTheDocument();
  });

  it("shows alternate vocab readings only when multiple active readings exist", async () => {
    const user = userEvent.setup();
    const multiCard = makeVocabReadingCard({
      payload: {
        ...makeVocabReadingCard().payload,
        displayForm: "今日",
        primaryReading: "きょう",
        furiganaSegments: [{ text: "今日", ruby: "きょう" }],
        readings: [
          { reading: "きょう", okurigana: "", isPrimary: true, isJoyo: true, source: "base" },
          { reading: "こんにち", okurigana: "", isPrimary: false, isJoyo: true, source: "base" },
        ],
      },
    });
    server.use(
      http.get("*/api/v1/study/sessions/sess_1", () => HttpResponse.json(makeSession(multiCard))),
    );

    const { container } = await renderStudyRoute();
    await screen.findByText("今日");
    await user.click(screen.getByRole("button", { name: "I don't know" }));
    expect(container.querySelector(".study-cap-alt-readings")?.textContent).toBe("こんにち");
  });

  it("renders guided Kun'yomi okurigana suffix and enforces dot guard in strict mode", async () => {
    const user = userEvent.setup();
    const kunCard = makeKanjiReadingCard("kun");
    const strictSession = makeSession(kunCard, {
      settings: {
        modality: "typed",
        meaningStrictness: "any_one",
        readingStrictness: "count_shown",
        okuriganaMode: "strict",
      },
    });
    server.use(http.get("*/api/v1/study/sessions/sess_1", () => HttpResponse.json(strictSession)));

    const { container, unmount } = await renderStudyRoute();
    const input = await screen.findByPlaceholderText("ひらがな");
    expect(container.querySelector(".study-okurigana-suffix")).toBeNull();
    fireEvent.change(input, { target: { value: "あかるい" } });
    await user.click(screen.getByRole("button", { name: "Submit" }));
    expect(screen.getByRole("status")).toHaveTextContent(
      "Use a dot to separate stem and okurigana",
    );
    unmount();

    const guidedSession = makeSession(kunCard);
    server.use(http.get("*/api/v1/study/sessions/sess_1", () => HttpResponse.json(guidedSession)));
    const { container: guidedContainer } = await renderStudyRoute();
    await screen.findByPlaceholderText("ひらがな");
    expect(guidedContainer.querySelector(".study-okurigana-suffix")?.textContent).toBe("るい");
  });

  it("supports subcollection cards: preserves ?deck= links and saves personal synonyms via /api/v1/me/overlays", async () => {
    const user = userEvent.setup();
    let patchUrl = "";
    const subCard = makeVocabMeaningCard({
      sourceCollectionId: "col_sub",
      payload: {
        ...makeVocabMeaningCard().payload,
        sourceCollectionId: "col_sub",
        sourceCollectionTitle: "Nested Chapter",
      },
    });
    server.use(
      http.get("*/api/v1/study/sessions/sess_1", () => HttpResponse.json(makeSession(subCard))),
      http.patch("*/api/v1/me/overlays/voc_gakusei", async ({ request }) => {
        patchUrl = request.url;
        return HttpResponse.json(makeOverlayDTO("voc_gakusei", "vocab", { synonyms: ["pupil"] }));
      }),
    );

    await renderStudyRoute();
    const input = await screen.findByPlaceholderText("Meaning");
    await user.type(input, "pupil");
    await user.click(screen.getByRole("button", { name: "Submit" }));

    // Constituent kanji link targets the subcollection deck ID
    expect(screen.getByRole("link", { name: /生 life/i })).toHaveAttribute(
      "href",
      "/lexicon/kanji/k_life?deck=col_sub",
    );

    await user.click(await screen.findByRole("button", { name: /Add "pupil" as synonym/i }));
    await waitFor(() => {
      expect(patchUrl).toContain("/api/v1/me/overlays/voc_gakusei");
    });
  });

  it("recovers silently on 409 card_not_current and surfaces ApiErrorBanner on 500", async () => {
    const user = userEvent.setup();
    let mode: "conflict" | "error" = "conflict";
    let sessionCall = 0;

    server.use(
      http.get("*/api/v1/study/sessions/sess_1", () => {
        sessionCall += 1;
        return HttpResponse.json(
          makeSession(sessionCall === 1 ? makeVocabReadingCard() : makeKanjiMeaningCard()),
        );
      }),
      http.post("*/api/v1/study/sessions/sess_1/cards/:cardId/result", () => {
        if (mode === "conflict") {
          return HttpResponse.json(
            { code: "study.card_not_current", message: "Stale card" },
            { status: 409 },
          );
        }
        return HttpResponse.json({ code: "internal_error", message: "Boom" }, { status: 500 });
      }),
    );

    await renderStudyRoute();
    const readingInput = await screen.findByPlaceholderText("ひらがな");
    fireEvent.change(readingInput, { target: { value: "じどうはんばいき" } });
    await user.click(screen.getByRole("button", { name: "Submit" }));
    await user.click(screen.getByRole("button", { name: "Next card" }));

    // Conflict suppressed banner and refetched next card
    await screen.findByText("明");
    expect(within(screen.getByRole("main")).queryByRole("alert")).toBeNull();

    mode = "error";
    const meaningInput = await screen.findByPlaceholderText("Meaning");
    await user.type(meaningInput, "bright");
    await user.click(screen.getByRole("button", { name: "Submit" }));
    await user.click(screen.getByRole("button", { name: "Next card" }));
    expect(await within(screen.getByRole("main")).findByRole("alert")).toHaveTextContent(
      "Server error. Please try again.",
    );
  });

  it("prevents double-submit while card result request is pending", async () => {
    const user = userEvent.setup();
    let postCount = 0;
    let resolvePost!: () => void;
    const pendingPromise = new Promise<void>((resolve) => {
      resolvePost = resolve;
    });

    server.use(
      http.get("*/api/v1/study/sessions/sess_1", () =>
        HttpResponse.json(makeSession(makeVocabReadingCard())),
      ),
      http.post("*/api/v1/study/sessions/sess_1/cards/card_vr_1/result", async () => {
        postCount += 1;
        await pendingPromise;
        return HttpResponse.json(makeSession(makeKanjiMeaningCard()));
      }),
    );

    await renderStudyRoute();
    const input = await screen.findByPlaceholderText("ひらがな");
    fireEvent.change(input, { target: { value: "じどうはんばいき" } });
    await user.click(screen.getByRole("button", { name: "Submit" }));

    const nextBtn = screen.getByRole("button", { name: "Next card" });
    await user.click(nextBtn);
    await waitFor(() => {
      expect(nextBtn).toBeDisabled();
    });
    await user.click(nextBtn);
    fireEvent.keyDown(window, { key: "Enter" });
    expect(postCount).toBe(1);

    resolvePost();
    await screen.findByText("明");
  });

  it("keeps Flip self-grade controls when switching Flip -> Typed mid-reveal", async () => {
    const user = userEvent.setup();
    const session = makeSession(makeVocabReadingCard(), {
      settings: {
        modality: "flip",
        meaningStrictness: "any_one",
        readingStrictness: "count_shown",
        okuriganaMode: "guided",
      },
    });
    server.use(
      http.get("*/api/v1/study/sessions/sess_1", () => HttpResponse.json(session)),
      http.patch("*/api/v1/study/sessions/sess_1", async () =>
        HttpResponse.json({
          ...session,
          settings: { ...session.settings, modality: "typed" },
        }),
      ),
    );

    await renderStudyRoute();
    await user.click(await screen.findByRole("button", { name: "Reveal answer" }));
    expect(screen.getByRole("button", { name: "Got it" })).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: /Answer mode: Flip/i }));
    await waitFor(() => {
      expect(screen.getByRole("button", { name: /Answer mode: Typed/i })).toBeInTheDocument();
    });
    // Still shows self-grade controls instead of dead Next card button
    expect(screen.getByRole("button", { name: "Got it" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Missed it" })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Next card" })).toBeNull();
  });

  it("disables inline Add synonym and omits doomed escape button when 20 personal synonyms exist", async () => {
    const user = userEvent.setup();
    const fullSynonyms = Array.from({ length: 20 }, (_, i) => `syn-${String(i)}`);
    const fullCard = makeVocabMeaningCard({
      payload: {
        ...makeVocabMeaningCard().payload,
        userSynonyms: fullSynonyms,
      },
    });
    server.use(
      http.get("*/api/v1/study/sessions/sess_1", () => HttpResponse.json(makeSession(fullCard))),
    );

    await renderStudyRoute();
    const input = await screen.findByPlaceholderText("Meaning");
    await user.type(input, "scholar");
    await user.click(screen.getByRole("button", { name: "Submit" }));
    expect(screen.queryByRole("button", { name: /Add "scholar" as synonym/i })).toBeNull();
    expect(screen.getByRole("button", { name: "Add synonym" })).toBeDisabled();
  });

  it("supports always-available inline personal synonyms: add, validate, dedupe escape hatch, remove, suppress Enter advance, and local API error", async () => {
    const user = userEvent.setup();
    let storedSynonyms: string[] = [];
    let failNextPatch = false;
    let nextCardCalls = 0;

    server.use(
      http.get("*/api/v1/study/sessions/sess_1", () =>
        HttpResponse.json(makeSession(makeKanjiMeaningCard())),
      ),
      http.post("*/api/v1/study/sessions/sess_1/cards/:cardId/result", () => {
        nextCardCalls += 1;
        return HttpResponse.json(makeSession(makeKanjiMeaningCard()));
      }),
      http.patch("*/api/v1/me/overlays/k_bright", async ({ request }) => {
        if (failNextPatch) {
          failNextPatch = false;
          return HttpResponse.json(
            { code: "internal_error", message: "Save failed" },
            { status: 500 },
          );
        }
        const body = (await request.json()) as { synonyms?: string[] };
        storedSynonyms = body.synonyms ?? [];
        return HttpResponse.json(makeOverlayDTO("k_bright", "kanji", { synonyms: storedSynonyms }));
      }),
    );

    const { container } = await renderStudyRoute();
    const input = await screen.findByPlaceholderText("Meaning");
    await user.type(input, "shiny");
    await user.click(screen.getByRole("button", { name: "Submit" }));

    // Initially no "Your synonyms" heading until at least one exists (progressive disclosure).
    expect(screen.queryByText("Your synonyms")).toBeNull();
    expect(screen.getByRole("button", { name: /Add "shiny" as synonym/i })).toBeInTheDocument();

    // Open inline synonym composer -> global Enter must NOT advance card even when blurred.
    await user.click(screen.getByRole("button", { name: "Add synonym" }));
    const synInput = screen.getByRole("textbox", { name: "Add custom synonym" });
    expect(synInput).toHaveFocus();
    fireEvent.keyDown(container.querySelector(".study-card") as Element, { key: "Enter" });
    expect(nextCardCalls).toBe(0);

    // Add "shiny" via inline composer -> dismisses duplicate escape-hatch button cleanly.
    await user.type(synInput, "shiny{Enter}");
    await waitFor(() => {
      expect(storedSynonyms).toEqual(["shiny"]);
    });
    expect(screen.getByText("Your synonyms")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Remove synonym shiny" })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /Add "shiny" as synonym/i })).toBeNull();
    expect(screen.getByRole("button", { name: "Add synonym" })).toHaveFocus();
    expect(await axe(container)).toHaveNoViolations();

    // Duplicate validation error renders locally.
    await user.click(screen.getByRole("button", { name: "Add synonym" }));
    await user.type(screen.getByRole("textbox", { name: "Add custom synonym" }), "SHINY{Enter}");
    expect(
      await within(container.querySelector(".study-synonyms-region") as HTMLElement).findByRole(
        "alert",
      ),
    ).toHaveTextContent("Already added.");

    // API error renders locally inside synonyms region, keeping composer open.
    failNextPatch = true;
    const retryInput = screen.getByRole("textbox", { name: "Add custom synonym" });
    await user.clear(retryInput);
    await user.type(retryInput, "radiant{Enter}");
    expect(
      await within(container.querySelector(".study-synonyms-region") as HTMLElement).findByRole(
        "alert",
      ),
    ).toBeInTheDocument();
    expect(screen.getByRole("textbox", { name: "Add custom synonym" })).toBeInTheDocument();

    // Escape closes inline composer and restores focus to trigger.
    fireEvent.keyDown(screen.getByRole("textbox", { name: "Add custom synonym" }), {
      key: "Escape",
    });
    expect(screen.getByRole("button", { name: "Add synonym" })).toHaveFocus();

    // Remove synonym pill cleanly.
    await user.click(screen.getByRole("button", { name: "Remove synonym shiny" }));
    await waitFor(() => {
      expect(storedSynonyms).toEqual([]);
    });
    expect(screen.queryByText("Your synonyms")).toBeNull();
  });

  it("supports always-available mnemonics: empty add, Add yours, personal-first switch with fallback lang, clear, decoupled Deck note, and axe", async () => {
    const user = userEvent.setup();
    let savedMnemonic: ApiRichDoc | null = null;
    let nextCardCalls = 0;

    // 1. Empty mnemonic card (neither personal nor reference): no empty .study-notes-well.
    const emptyCard = makeKanjiMeaningCard({
      payload: {
        ...makeKanjiMeaningCard().payload,
        meaningMnemonic: null,
        userMeaningMnemonic: null,
        deckNote: rt("Author note stays visible"),
      },
    });
    server.use(
      http.get("*/api/v1/study/sessions/sess_1", () => HttpResponse.json(makeSession(emptyCard))),
      http.post("*/api/v1/study/sessions/sess_1/cards/:cardId/result", () => {
        nextCardCalls += 1;
        return HttpResponse.json(makeSession(emptyCard));
      }),
      http.patch("*/api/v1/me/overlays/k_bright", async ({ request }) => {
        const body = (await request.json()) as { meaningMnemonic?: ApiRichDoc | null };
        savedMnemonic = body.meaningMnemonic ?? null;
        return HttpResponse.json(
          makeOverlayDTO("k_bright", "kanji", { meaningMnemonic: savedMnemonic }),
        );
      }),
    );

    const { container, unmount } = await renderStudyRoute();
    await screen.findByPlaceholderText("Meaning");
    await user.click(screen.getByRole("button", { name: "I don't know" }));

    // Only Deck note has a well when mnemonic is empty.
    expect(container.querySelectorAll(".study-notes-well")).toHaveLength(1);
    expect(screen.getByText("Author note stays visible")).toBeInTheDocument();

    // Open empty mnemonic editor -> Deck note remains visible, Enter suppressed, Save is secondary (not primary).
    await user.click(screen.getByRole("button", { name: "Add mnemonic" }));
    const editor = await screen.findByRole("textbox", { name: "Meaning mnemonic" });
    await waitFor(() => expect(editor).toHaveFocus());
    expect(screen.getByText("Author note stays visible")).toBeInTheDocument();
    const saveBtn = screen.getByRole("button", { name: "Save" });
    expect(saveBtn).toHaveClass("btn-secondary");
    expect(saveBtn).not.toHaveClass("btn-primary");

    fireEvent.keyDown(editor, { key: "i" });
    expect(screen.queryByRole("dialog", { name: "Legend & shortcuts" })).toBeNull();
    fireEvent.keyDown(container.querySelector(".study-card") as Element, { key: "Enter" });
    expect(nextCardCalls).toBe(0);

    // Save via Ctrl+Enter.
    await user.type(editor, "Sun beside moon shines bright.");
    fireEvent.keyDown(editor, { key: "Enter", ctrlKey: true });
    await waitFor(() => {
      expect(savedMnemonic).toEqual(rt("Sun beside moon shines bright."));
    });
    expect(screen.getByText("Sun beside moon shines bright.")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Edit" })).toHaveFocus();

    // Clear personal mnemonic -> returns to empty Add mnemonic state.
    await user.click(screen.getByRole("button", { name: "Edit" }));
    const reopenedEditor = await screen.findByRole("textbox", { name: "Meaning mnemonic" });
    reopenedEditor.focus();
    fireEvent.keyDown(reopenedEditor, { key: "Enter" });
    expect(nextCardCalls).toBe(0);
    await user.click(await screen.findByRole("button", { name: "Clear meaning mnemonic" }));
    await user.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() => {
      expect(savedMnemonic).toBeNull();
    });
    expect(screen.getByRole("button", { name: "Add mnemonic" })).toHaveFocus();
    unmount();

    // 2. Card with fallback deck/base mnemonic -> shows "Add yours", personal-first + Show base/Show yours toggle.
    let savedReadingMnemonic: ApiRichDoc | null = null;
    const refReadingCard = makeVocabReadingCard({
      payload: {
        ...makeVocabReadingCard().payload,
        activeLocale: "de",
        readingMnemonic: rt("Automatically selling goods from a machine."),
        readingMnemonicLocale: "en",
        readingMnemonicSource: "collection",
        userReadingMnemonic: null,
        deckNote: rt("Remember ばい has dakuten."),
      },
    });
    server.use(
      http.get("*/api/v1/study/sessions/sess_1", () =>
        HttpResponse.json(makeSession(refReadingCard)),
      ),
      http.patch("*/api/v1/me/overlays/voc_jido", async ({ request }) => {
        const body = (await request.json()) as { readingMnemonic?: ApiRichDoc | null };
        savedReadingMnemonic = body.readingMnemonic ?? null;
        return HttpResponse.json(
          makeOverlayDTO("voc_jido", "vocab", { readingMnemonic: savedReadingMnemonic }),
        );
      }),
    );

    const { container: refContainer } = await renderStudyRoute();
    await screen.findByText("自動販売機");
    await user.click(screen.getByRole("button", { name: "I don't know" }));

    expect(screen.getByRole("button", { name: "Add yours" })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Edit" })).toBeNull();
    expect(
      screen.getByText("Automatically selling goods from a machine.").closest("[lang]"),
    ).toHaveAttribute("lang", "en");

    // Add personal reading mnemonic -> keeps curated deck mnemonic visible as calm reference while editing,
    // then displays ONLY personal by default with footer Show deck toggle after saving.
    await user.click(screen.getByRole("button", { name: "Add yours" }));
    const editingReference = refContainer.querySelector(".study-mnemonic-reference") as HTMLElement;
    expect(editingReference).not.toBeNull();
    expect(
      within(editingReference)
        .getByText("Automatically selling goods from a machine.")
        .closest("[lang]"),
    ).toHaveAttribute("lang", "en");
    expect(within(editingReference).getByText("Deck")).toBeInTheDocument();
    expect(within(editingReference).getByText("Showing EN")).toBeInTheDocument();
    const readingEditor = await screen.findByRole("textbox", { name: "Reading mnemonic" });
    await user.click(readingEditor);
    await user.type(readingEditor, "My own jido story.");
    expect(await axe(refContainer)).toHaveNoViolations();
    await user.click(screen.getByRole("button", { name: "Save" }));

    await waitFor(() => {
      expect(savedReadingMnemonic).toEqual(rt("My own jido story."));
    });
    expect(screen.getByText("My own jido story.")).toBeInTheDocument();
    expect(screen.queryByText("Automatically selling goods from a machine.")).toBeNull();
    expect(screen.getByText("Yours")).toBeInTheDocument();

    // Switch to Deck mnemonic, enter Edit, Cancel -> preserves Deck view & restores focus to Edit.
    await user.click(screen.getByRole("button", { name: "Show deck" }));
    expect(
      screen.getByText("Automatically selling goods from a machine.").closest("[lang]"),
    ).toHaveAttribute("lang", "en");
    expect(screen.getByText("Deck")).toBeInTheDocument();
    expect(screen.getByText("Showing EN")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Edit" }));
    await screen.findByRole("textbox", { name: "Reading mnemonic" });
    await user.click(screen.getByRole("button", { name: "Cancel" }));
    expect(screen.getByText("Automatically selling goods from a machine.")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Edit" })).toHaveFocus();

    await user.click(screen.getByRole("button", { name: "Show yours" }));
    expect(screen.getByText("My own jido story.")).toBeInTheDocument();
    expect(await axe(refContainer)).toHaveNoViolations();
  });

  it("localizes escape-hatch overlay errors using the overlays i18n namespace", async () => {
    const user = userEvent.setup();
    server.use(
      http.get("*/api/v1/study/sessions/sess_1", () =>
        HttpResponse.json(makeSession(makeVocabMeaningCard())),
      ),
      http.patch("*/api/v1/me/overlays/voc_gakusei", () =>
        HttpResponse.json(
          {
            code: "validation_error",
            message: "Invalid input",
            issues: [{ field: "synonyms", code: "overlay.synonyms.too_many", params: { max: 20 } }],
          },
          { status: 422 },
        ),
      ),
    );

    await renderStudyRoute();
    const input = await screen.findByPlaceholderText("Meaning");
    await user.type(input, "pupil");
    await user.click(screen.getByRole("button", { name: "Submit" }));
    await user.click(screen.getByRole("button", { name: /Add "pupil" as synonym/i }));
    expect(await within(screen.getByRole("main")).findByRole("alert")).toHaveTextContent(
      "You can add at most 20 custom synonyms.",
    );
  });

  it("supports double-Enter I don't know with partial multi-slot diff, IME guards, and dot-notation kanji readings", async () => {
    const user = userEvent.setup();
    const kunCard = makeKanjiReadingCard("kun", {
      payload: {
        ...makeKanjiReadingCard("kun").payload,
        readings: [
          { reading: "あか", okurigana: "るい", isPrimary: true, isJoyo: true, source: "base" },
          { reading: "あき", okurigana: "らか", isPrimary: false, isJoyo: true, source: "base" },
        ],
      },
    });
    server.use(
      http.get("*/api/v1/study/sessions/sess_1", () => HttpResponse.json(makeSession(kunCard))),
    );

    const { container } = await renderStudyRoute();
    const slots = await screen.findAllByPlaceholderText("ひらがな");
    expect(slots).toHaveLength(2);

    // IME Enter on multi-slot calls preventDefault()
    const slotIme = createEvent.keyDown(slots[0] as HTMLElement, {
      key: "Enter",
      keyCode: 229,
      isComposing: true,
    });
    fireEvent(slots[0] as HTMLElement, slotIme);
    expect(slotIme.defaultPrevented).toBe(true);

    // Fill slot 0, press Enter -> advances focus to slot 1
    fireEvent.change(slots[0] as HTMLElement, { target: { value: "あか" } });
    fireEvent.keyDown(slots[0] as HTMLElement, { key: "Enter" });
    expect(slots[1]).toHaveFocus();

    // 1st Enter with slot 1 empty -> guard hint mentioning double-Enter
    await user.click(screen.getByRole("button", { name: "Submit" }));
    expect(screen.getByRole("status")).toHaveTextContent(
      "Enter an answer, or press Enter again for I don't know.",
    );

    // 2nd Enter -> reveals Shown answer with partial diff & dot-notation back readings
    await user.click(screen.getByRole("button", { name: "Submit" }));
    expect(screen.getByText("Shown answer")).toBeInTheDocument();
    expect(container.querySelector('[data-diff="hit"]')?.textContent).toContain("あか");
    expect(container.querySelector('[data-diff="missing"]')?.textContent).toContain("あき.らか");
    expect(container.querySelector(".study-kanji-readings-line")?.textContent).toBe(
      "あか.るい·あき.らか",
    );
  });

  it("supports Hard-mode chip Enter add, chip removal, IME preventDefault, and avoids duplicating collection-only kanji meanings", async () => {
    const user = userEvent.setup();
    const colOnlyKanji = makeKanjiMeaningCard({
      payload: {
        ...makeKanjiMeaningCard().payload,
        meanings: [
          { text: "radiant", isPrimary: true, source: "collection" },
          { text: "luminous", isPrimary: false, source: "collection" },
        ],
      },
    });
    server.use(
      http.get("*/api/v1/study/sessions/sess_1", () =>
        HttpResponse.json(
          makeSession(colOnlyKanji, {
            settings: {
              modality: "typed",
              meaningStrictness: "all_hidden",
              readingStrictness: "count_shown",
              okuriganaMode: "guided",
            },
          }),
        ),
      ),
    );

    const { container } = await renderStudyRoute();
    const field = await screen.findByPlaceholderText("Add a meaning");

    const chipIme = createEvent.keyDown(field, { key: "Enter", keyCode: 229, isComposing: true });
    fireEvent(field, chipIme);
    expect(chipIme.defaultPrevented).toBe(true);

    await user.type(field, "radiant{Enter}");
    expect(screen.getByRole("button", { name: "Remove radiant" })).toBeInTheDocument();
    await user.type(field, "mistake{Enter}");
    await user.click(screen.getByRole("button", { name: "Remove mistake" }));
    expect(screen.queryByRole("button", { name: "Remove mistake" })).toBeNull();

    await user.type(field, "luminous");
    await user.click(screen.getByRole("button", { name: "Submit" }));
    expect(container.querySelector(".study-kanji-meaning-text")?.textContent).toBe(
      "radiant, luminous",
    );
    expect(container.querySelector(".study-deck-synonyms")).toBeNull();
  });

  it("dispatches radical_naming and saves personal synonym + meaning mnemonic via /api/v1/me/overlays", async () => {
    const user = userEvent.setup();
    const patches: unknown[] = [];
    server.use(
      http.get("*/api/v1/study/sessions/sess_1", () =>
        HttpResponse.json(
          makeSession(makeRadicalNamingCard(), {
            cardTypes: ["radical_naming"],
          }),
        ),
      ),
      http.patch("*/api/v1/me/overlays/rad_water", async ({ request }) => {
        const body = (await request.json()) as {
          synonyms?: string[];
          meaningMnemonic?: ApiRichDoc | null;
        };
        patches.push(body);
        return HttpResponse.json(
          makeOverlayDTO("rad_water", "radical", {
            synonyms: body.synonyms ?? [],
            meaningMnemonic: body.meaningMnemonic ?? null,
          }),
        );
      }),
    );

    const { container } = await renderStudyRoute();
    const input = await screen.findByPlaceholderText("Radical name");
    await user.type(input, "droplet");
    await user.click(screen.getByRole("button", { name: "Submit" }));
    expect(container.querySelector(".study-card")).toHaveAttribute("data-entity", "radical");

    await user.click(screen.getByRole("button", { name: /Add "droplet" as synonym/i }));
    await waitFor(() => {
      expect(patches[0]).toEqual({ synonyms: ["droplet"] });
    });

    await user.click(screen.getByRole("button", { name: "Add yours" }));
    const radEditor = await screen.findByRole("textbox", { name: "Meaning mnemonic" });
    await user.click(radEditor);
    await user.type(radEditor, "Splashes left.");
    await user.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() => {
      expect(patches[1]).toEqual({ meaningMnemonic: rt("Splashes left.") });
    });
    expect(await axe(container)).toHaveNoViolations();
  });

  it("dispatches kanji_writing, toggles Focus Canvas with F/Esc, inerts topbar, shows writing shortcuts & Snap strokes setting, and saves meaningMnemonic", async () => {
    localStorage.clear();
    const user = userEvent.setup();
    let savedMnemonic: ApiRichDoc | null = null;
    let nextCardCalls = 0;
    server.use(
      http.get("*/api/v1/study/sessions/sess_1", () =>
        HttpResponse.json(
          makeSession(makeKanjiWritingCard(), {
            cardTypes: ["kanji_writing"],
          }),
        ),
      ),
      http.post("*/api/v1/study/sessions/sess_1/cards/:cardId/result", () => {
        nextCardCalls += 1;
        return HttpResponse.json(makeSession(null, { status: "completed" }));
      }),
      http.patch("*/api/v1/me/overlays/k_ten", async ({ request }) => {
        const body = (await request.json()) as { meaningMnemonic?: ApiRichDoc | null };
        savedMnemonic = body.meaningMnemonic ?? null;
        return HttpResponse.json(
          makeOverlayDTO("k_ten", "kanji", { meaningMnemonic: savedMnemonic }),
        );
      }),
    );

    const { container } = await renderStudyRoute();
    await screen.findByText("ten");

    // Legend shows writing shortcuts when session includes kanji_writing
    await user.click(screen.getByRole("button", { name: "Legend & shortcuts" }));
    expect(screen.getByText("Toggle focus canvas")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Close" }));

    // Settings shows Snap strokes toggle & persists to localStorage
    await user.click(screen.getByRole("button", { name: "Settings" }));
    const snapToggle = screen.getByLabelText("Snap strokes");
    expect(snapToggle).toBeChecked();
    await user.click(snapToggle);
    expect(snapToggle).not.toBeChecked();
    await waitFor(() => {
      expect(localStorage.getItem("momiji:writing-prefs:v1")).toContain(
        '"snapAcceptedStrokes":false',
      );
    });
    await user.click(screen.getByRole("button", { name: "Close" }));

    // F toggles Focus Canvas and marks topbar inert; I is ignored; Esc exits Focus Canvas
    fireEvent.keyDown(window, { key: "f" });
    await waitFor(() => {
      expect(container.querySelector(".study-writing--focus")).not.toBeNull();
    });
    expect(container.querySelector(".study-topbar")).toHaveAttribute("inert");

    fireEvent.keyDown(window, { key: "i" });
    expect(screen.queryByRole("dialog", { name: "Legend & shortcuts" })).toBeNull();

    fireEvent.keyDown(window, { key: "Escape" });
    await waitFor(() => {
      expect(container.querySelector(".study-writing--focus")).toBeNull();
    });
    expect(container.querySelector(".study-topbar")).not.toHaveAttribute("inert");

    // Pressing F while focus/target is inside a TipTap RichTextEditor (contenteditable) must NOT toggle Focus Canvas
    const i18nProbe = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    const probe = render(
      <I18nextProvider i18n={i18nProbe}>
        <RichTextEditor value={null} onChange={vi.fn()} maxRunes={2000} ariaLabel="Probe note" />
      </I18nextProvider>,
    );
    const probeEditor = await probe.findByRole("textbox", { name: "Probe note" });
    probeEditor.focus();
    fireEvent.keyDown(probeEditor, { key: "f" });
    expect(container.querySelector(".study-writing--focus")).toBeNull();
    probe.unmount();

    // Pressing F while focus is inside the topbar moves focus into Focus Canvas (not document.body)
    const legendBtn = screen.getByRole("button", { name: "Legend & shortcuts" });
    legendBtn.focus();
    expect(legendBtn).toHaveFocus();
    fireEvent.keyDown(legendBtn, { key: "f" });
    await waitFor(() => {
      expect(container.querySelector(".study-writing--focus")).not.toBeNull();
    });
    expect(screen.getByRole("button", { name: "Exit focus" })).toHaveFocus();
    fireEvent.keyDown(window, { key: "Escape" });
    await waitFor(() => {
      expect(container.querySelector(".study-writing--focus")).toBeNull();
    });

    // Reveal via I don't know, expand Back Write practice well (inherits snap=false & suppresses Enter/ArrowRight advance)
    await user.click(screen.getByRole("button", { name: "I don't know" }));
    await user.click(screen.getByRole("button", { name: "Write" }));
    const well = container.querySelector(".kanji-write-well") as HTMLElement;
    expect(well).not.toBeNull();
    expect(within(well).getByRole("checkbox", { name: "Snap strokes" })).not.toBeChecked();
    fireEvent.keyDown(window, { key: "Enter" });
    fireEvent.keyDown(window, { key: "ArrowRight" });
    expect(nextCardCalls).toBe(0);
    fireEvent.keyDown(well, { key: "Escape" });
    expect(container.querySelector(".kanji-write-well")).toBeNull();

    await user.click(screen.getByRole("button", { name: "Add yours" }));
    const writeEditor = await screen.findByRole("textbox", { name: "Meaning mnemonic" });
    await user.click(writeEditor);
    await user.type(writeEditor, "Plus sign shape.");
    await user.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() => {
      expect(savedMnemonic).toEqual(rt("Plus sign shape."));
    });
    expect(await axe(container)).toHaveNoViolations();
    localStorage.clear();
  });

  it("does not duplicate synonym-only vocab_meaning entries under Deck synonyms", async () => {
    const user = userEvent.setup();
    const synonymOnlyCard = makeVocabMeaningCard({
      payload: {
        ...makeVocabMeaningCard().payload,
        senses: [],
        meanings: [{ text: "learner", isPrimary: false, source: "collection" }],
      },
    });
    server.use(
      http.get("*/api/v1/study/sessions/sess_1", () =>
        HttpResponse.json(makeSession(synonymOnlyCard)),
      ),
    );

    const { container } = await renderStudyRoute();
    await screen.findByPlaceholderText("Meaning");
    await user.click(screen.getByRole("button", { name: "I don't know" }));

    expect(container.querySelector(".study-kanji-meaning-text")?.textContent).toBe("learner");
    expect(container.querySelector(".study-senses-list")).toBeNull();
    expect(container.querySelector(".study-deck-synonyms")).toBeNull();
    expect(screen.getAllByText("learner")).toHaveLength(1);
    expect(await axe(container)).toHaveNoViolations();
  });

  it("omits the Senses section on zero-meaning vocab_reading card backs", async () => {
    const user = userEvent.setup();
    const zeroMeaningCard = makeVocabReadingCard({
      payload: {
        ...makeVocabReadingCard().payload,
        senses: [],
        meanings: [],
      },
    });
    server.use(
      http.get("*/api/v1/study/sessions/sess_1", () =>
        HttpResponse.json(makeSession(zeroMeaningCard)),
      ),
    );

    const { container } = await renderStudyRoute();
    await screen.findByText("自動販売機");
    await user.click(screen.getByRole("button", { name: "I don't know" }));

    expect(screen.queryByRole("heading", { name: "Senses" })).toBeNull();
    expect(container.querySelector(".study-kanji-meaning-text")).toBeNull();
    expect(await axe(container)).toHaveNoViolations();
  });
});
