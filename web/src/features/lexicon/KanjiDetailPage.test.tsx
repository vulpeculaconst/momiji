import "@testing-library/jest-dom/vitest";
import type { KanjiDetail } from "@momiji/core/api";
import { cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { setupMswServer } from "../../__tests__/mswServer";
import {
  AUTH_STATUS_PUBLIC,
  expectNoInjectedMarkup,
  FORBIDDEN_BODY,
  jsonResponse,
  ME_HANA,
  registerLexiconTestLifecycle,
  renderLexicon,
  renderLexiconWithAuth,
  SAMPLE_KANJI_FALLBACK,
  SAMPLE_KANJI_HIBIKI,
  UNAUTHORIZED_BODY,
  XSS_IMG_PAYLOAD,
  XSS_SCRIPT_PAYLOAD,
  XSS_STYLE_PAYLOAD,
} from "./lexiconTestHarness";

registerLexiconTestLifecycle();

const server = setupMswServer();

describe("KanjiDetailPage", () => {
  it("renders KanjiDetailPage with unboxed readings, visible Readings heading, bottom Unicode colophon, phonetic link, and used-in preview", async () => {
    const kanjiWithMixedReadings: KanjiDetail = {
      ...SAMPLE_KANJI_HIBIKI,
      readings: [
        {
          type: "on",
          reading: "キョウ",
          okurigana: "",
          isPrimary: true,
          isJoyo: true,
          sortOrder: 0,
        },
        {
          type: "on",
          reading: "ケイ",
          okurigana: "",
          isPrimary: false,
          isJoyo: false,
          sortOrder: 1,
        },
        {
          type: "kun",
          reading: "ひび",
          okurigana: "く",
          isPrimary: true,
          isJoyo: true,
          sortOrder: 0,
        },
        {
          type: "nanori",
          reading: "おと",
          okurigana: "",
          isPrimary: false,
          isJoyo: false,
          sortOrder: 0,
        },
      ],
    };

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        if (url.includes("/api/v1/kanji/k_hibiki")) {
          return jsonResponse(kanjiWithMixedReadings);
        }
        if (url.includes("/api/v1/kanji?") && url.includes("componentId=k_hibiki")) {
          return jsonResponse({
            items: [
              {
                id: "k_kyou",
                character: "饗",
                codepoint: "U+9957",
                strokeCount: 22,
                jlptLevel: null,
                joyoGrade: null,
                frequencyRank: null,
                compositionType: null,
                kangxiRadicalId: null,
                resolvedLocale: "en",
                createdAt: "2026-12-13T00:00:00Z",
                updatedAt: "2026-12-13T00:00:00Z",
                meanings: [{ text: "banquet", isPrimary: true, sortOrder: 0 }],
                readings: [],
                tags: [],
              },
            ],
            total: 1,
          });
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    const { container } = await renderLexicon("/lexicon/kanji/k_hibiki");

    expect(await screen.findByRole("heading", { name: "echo, resound" })).toBeInTheDocument();
    expect(screen.getByText("reverberate")).toBeInTheDocument();

    // Codepoint moved out of hero chips into quiet bottom colophon.
    expect(container.querySelector(".monograph-chips-row")).not.toHaveTextContent("U+97FF");
    expect(container.querySelector(".monograph-colophon")).toHaveTextContent("Unicode U+97FF");

    // Readings heading is visible and unboxed readings drop repeating Joyo badge.
    const readingsHeading = screen.getByRole("heading", { name: "Readings" });
    expect(readingsHeading).not.toHaveClass("visually-hidden");
    expect(screen.queryByText("Joyo")).not.toBeInTheDocument();
    expect(screen.getByText("Non-Jōyō")).toHaveClass("reading-non-joyo-tag");

    // Misleading positional reading primary dot is removed (KANJIDIC2 orders alphabetically).
    const kyouKana = screen.getByText("キョウ");
    const keiKana = screen.getByText("ケイ");
    expect(kyouKana).toHaveAttribute("data-primary", "true");
    expect(keiKana).not.toHaveAttribute("data-primary");
    expect(container.querySelector(".reading-primary-dot")).toBeNull();
    expect(container.querySelector(".kanji-reading-pill-managing")).toBeNull();
    expect(screen.getByText("おと")).toBeInTheDocument();

    // Rikusho composition metadata chip renders matching Rikusho icon.
    const compositionChip = screen.getByText("Phono-Semantic").closest(".chip");
    expect(compositionChip).not.toBeNull();
    expect(compositionChip?.querySelector("svg.icon")).toBeInTheDocument();

    // Phonetic chip & quick filter link.
    expect(screen.getByText("Phonetic")).toBeInTheDocument();
    const phoneticFilterLink = screen.getByRole("link", { name: "Kanji with this phonetic" });
    expect(phoneticFilterLink).toHaveAttribute("href", "/lexicon?kind=kanji&phoneticId=k_kyo");

    // Component position badges include position diagram SVGs.
    const kanmuriBadge = screen.getByText("Top").closest(".badge");
    expect(kanmuriBadge?.querySelector("svg.icon")).toBeInTheDocument();
    const ashiBadge = screen.getByText("Bottom").closest(".badge");
    expect(ashiBadge?.querySelector("svg.icon")).toBeInTheDocument();

    // Hero EntitySpecimen, structure EntityStamp seals, and used-in preview.
    expect(container.querySelector(".monograph-hero-box .entity-specimen")).toHaveAttribute(
      "data-entity",
      "kanji",
    );
    const componentRows = container.querySelectorAll(".kanji-component-row");
    expect(componentRows).toHaveLength(2);
    expect(
      within(componentRows[0] as HTMLElement).getByRole("img", { name: "Kanji" }),
    ).toBeInTheDocument();
    expect(
      within(componentRows[1] as HTMLElement).getByRole("img", { name: "Radical" }),
    ).toBeInTheDocument();
    expect(await screen.findByText("banquet")).toBeInTheDocument();
    const usedInCard = screen.getByRole("link", { name: /饗.*banquet/ });
    expect(usedInCard).toHaveAttribute("data-entity", "kanji");
    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(screen.getByRole("link", { name: "Browse all kanji containing 響" })).toHaveAttribute(
      "href",
      "/lexicon?kind=kanji&componentId=k_hibiki",
    );

    // NO Klee One font toggle.
    expect(screen.queryByText(/Klee One/i)).not.toBeInTheDocument();
    expect(screen.queryByText(/Zen Old Mincho/i)).not.toBeInTheDocument();

    // Stroke Order section stays omitted when strokePaths is empty.
    expect(screen.queryByRole("heading", { name: "Stroke Order" })).not.toBeInTheDocument();
  });

  it("renders StrokeOrderDiagram above Structure & Decomposition when strokePaths are present", async () => {
    const kanjiWithStrokes: KanjiDetail = {
      ...SAMPLE_KANJI_FALLBACK,
      id: "k_ki",
      character: "木",
      codepoint: "U+6728",
      strokeCount: 4,
      strokePaths: [
        "M19.75,38.11L86.5,34.76",
        "M52.5,11.5V89.5",
        "M51.75,38.25L16,77",
        "M55.25,38.25L94.75,74.75",
      ],
    };
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => jsonResponse(kanjiWithStrokes)),
    );

    await renderLexicon("/lexicon/kanji/k_ki");

    const strokeHeading = await screen.findByRole("heading", { name: "Stroke Order" });
    const structureHeading = screen.getByRole("heading", { name: "Structure & Decomposition" });
    expect(
      Boolean(
        strokeHeading.compareDocumentPosition(structureHeading) & Node.DOCUMENT_POSITION_FOLLOWING,
      ),
    ).toBe(true);

    const stepList = screen.getByRole("list", { name: "Step-by-step stroke order for 木" });
    expect(within(stepList).getAllByRole("listitem")).toHaveLength(4);
    expect(
      screen.getByRole("link", { name: "KanjiVG stroke order attribution (CC BY-SA 3.0)" }),
    ).toHaveAttribute("href", "/attributions");
  });

  it("renders Vocabulary using preview section and supports retrying when vocab preview fails", async () => {
    const user = userEvent.setup();
    let vocabAttempts = 0;

    server.use(
      http.get("*/api/v1/kanji/k_hibiki", () =>
        HttpResponse.json({
          ...SAMPLE_KANJI_HIBIKI,
          usedInKanjiCount: 0,
          usedInVocabCount: 1,
        }),
      ),
      http.get("*/api/v1/vocab", () => {
        vocabAttempts += 1;
        if (vocabAttempts === 1) {
          return HttpResponse.json({ code: "internal.error", message: "boom" }, { status: 500 });
        }
        return HttpResponse.json({
          items: [
            {
              id: "voc_hibiku",
              displayForm: "響く",
              primaryReading: "ひびく",
              isCommon: true,
              usuallyKana: false,
              kanjiForms: ["響く"],
              pos: ["v5k", "vi"],
              primaryGlosses: ["to resound", "to echo"],
              jlptLevel: 1,
              frequencyRank: 2800,
              resolvedLocale: "en",
              tags: [],
              createdAt: "2026-12-21T00:00:00Z",
              updatedAt: "2026-12-21T00:00:00Z",
            },
          ],
          total: 1,
        });
      }),
    );

    const { container } = await renderLexicon("/lexicon/kanji/k_hibiki");

    const vocabHeading = await screen.findByRole("heading", { name: "Vocabulary using 響" });
    const vocabSection = vocabHeading.closest("section") as HTMLElement;
    expect(within(vocabSection).getByRole("link", { name: "View all 1 words" })).toHaveAttribute(
      "href",
      "/lexicon?kind=vocab&kanjiId=k_hibiki",
    );

    expect(await within(vocabSection).findByRole("alert")).toBeInTheDocument();
    await user.click(within(vocabSection).getByRole("button", { name: "Try again" }));

    expect(await within(vocabSection).findByText("to resound; to echo")).toBeVisible();
    expect(within(vocabSection).getByText("ひびく")).toBeVisible();
    expect(vocabAttempts).toBe(2);
    expect(await axe(container)).toHaveNoViolations();
  });

  it("shows localized de->en fallback notice on KanjiDetailPage when German entry is missing", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => jsonResponse(SAMPLE_KANJI_FALLBACK)),
    );

    await renderLexicon("/lexicon/kanji/k_kurenai", "de");

    expect(await screen.findByRole("heading", { name: "crimson" })).toBeInTheDocument();
    expect(
      screen.getByText(
        "Für diesen Eintrag liegt noch keine deutsche Übersetzung vor. Es wird Englisch angezeigt.",
      ),
    ).toBeInTheDocument();
  });

  it("renders ?deck= study context on KanjiDetailPage with effective layers, mnemonic peek, and locked readings", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        if (url.endsWith("/api/v1/auth/status")) {
          return jsonResponse({
            setupRequired: false,
            registrationMode: "invite",
            publicLexiconRead: true,
          });
        }
        if (url.endsWith("/api/v1/me")) {
          return jsonResponse({
            id: "usr_1",
            username: "hana",
            displayName: "Hana",
            globalRole: "user",
            mustChangePassword: false,
            capabilities: ["lexicon.read"],
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        if (url.includes("/api/v1/kanji/k_hibiki")) {
          return jsonResponse(SAMPLE_KANJI_HIBIKI);
        }
        if (url.endsWith("/api/v1/me/overlays/k_hibiki")) {
          return jsonResponse({
            exists: true,
            entryId: "k_hibiki",
            entryKind: "kanji",
            bookmarked: false,
            meaningMnemonic: "My personal echo note",
            readingMnemonic: "",
            note: "",
            synonyms: [],
            tags: [],
            readingSelectionMode: "all_except_hidden",
            readingRules: [],
            customReadings: [],
            meaningSelectionMode: "all_except_hidden",
            meaningRules: [],
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        if (url.endsWith("/api/v1/me/overlay-tags")) {
          return jsonResponse({ items: [] });
        }
        if (url.includes("/api/v1/collections/col_genki/items/k_hibiki/effective")) {
          return jsonResponse({
            activeLocale: "en",
            enabledLocales: ["en"],
            primaryLocale: "en",
            resolvedMeaningLocale: "en",
            deckNote: "Introduced in Lesson 4",
            deckOverlay: {
              note: "Introduced in Lesson 4",
              readingSelectionMode: "all_except_hidden",
              readingRules: [],
              customReadings: [],
              translations: {
                en: {
                  meaningSelectionMode: "all_except_hidden",
                  meaningRules: [],
                  synonyms: [],
                  meaningMnemonic: "Deck echo mnemonic",
                  readingMnemonic: "",
                },
              },
            },
            entry: {
              id: "k_hibiki",
              kind: "kanji",
              character: "響",
              slug: "",
              displayName: "echo",
              strokeCount: 20,
              jlptLevel: 1,
            },
            hiddenCanonicalMeanings: [],
            hiddenCanonicalReadings: [{ readingType: "kun", reading: "ひび", okurigana: "く" }],
            meaningMnemonic: "Deck echo mnemonic",
            meaningMnemonicLocale: "en",
            meaningMnemonicSource: "collection",
            meanings: [
              { isPrimary: true, locale: "en", meaning: "echo", sortOrder: 0, source: "base" },
            ],
            readingMnemonic: "",
            readingMnemonicLocale: "en",
            readingMnemonicSource: "base",
            readings: [
              {
                isJoyo: true,
                isPrimary: true,
                okurigana: "",
                reading: "キョウ",
                readingType: "on",
                sortOrder: 0,
                source: "base",
              },
            ],
          });
        }
        if (url.includes("/api/v1/collections/col_genki")) {
          return jsonResponse({
            id: "col_genki",
            title: "Genki I",
            description: "",
            visibility: "private",
            owner: { id: "usr_1", username: "hana", displayName: "Hana" },
            myRole: "owner",
            isSubscribed: false,
            itemCount: 1,
            totalItemCount: 1,
            childCount: 0,
            totalChildCount: 0,
            earlierCollectionCount: 0,
            subscriberCount: 0,
            parentId: null,
            position: 0,
            depth: 0,
            ancestors: [],
            children: [],
            settings: {
              defaultIncludeComponents: "none",
              defaultSkipEarlierItems: true,
              enabledLocales: ["en"],
              primaryLocale: "en",
            },
            effectiveSettings: {
              defaultIncludeComponents: "none",
              defaultSkipEarlierItems: true,
              enabledLocales: ["en"],
              primaryLocale: "en",
            },
            permissions: {
              canEdit: true,
              canDelete: true,
              canManageMembers: false,
              canChangeVisibility: false,
              canSubscribe: false,
              canClone: true,
            },
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        return jsonResponse({ items: [], total: 0 });
      }),
    );

    await renderLexiconWithAuth("/lexicon/kanji/k_hibiki?deck=col_genki");

    expect(
      await screen.findByRole("complementary", { name: 'Studying in "Genki I"' }),
    ).toBeInTheDocument();
    expect(
      await screen.findByText(
        "Showing this deck's version. Personal bookmarks, tags, and notes remain private to your account.",
      ),
    ).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Back to Genki I" })).toHaveAttribute(
      "href",
      "/decks/col_genki",
    );
    expect(screen.getByRole("link", { name: "Open in Lexicon" })).toHaveAttribute(
      "href",
      "/lexicon/kanji/k_hibiki",
    );
    expect(screen.getByRole("button", { name: "Edit deck card" })).toBeInTheDocument();
    // Deck context shows deck mnemonic strictly (personal mnemonic does not bleed into deck).
    expect(await screen.findByText("Deck echo mnemonic")).toBeInTheDocument();
    expect(screen.queryByText("My personal echo note")).not.toBeInTheDocument();
    expect(screen.getByText("Introduced in Lesson 4")).toBeInTheDocument();

    // Personal overlay editing controls are hidden in deck context.
    expect(screen.queryByRole("button", { name: "Manage readings" })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Add synonym" })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Customize" })).not.toBeInTheDocument();

    // Peek at Base mnemonic works.
    fireEvent.click(screen.getByRole("button", { name: "Show base mnemonic" }));
    expect(screen.getByText("Sound returning from the hometown valley.")).toBeInTheDocument();
  });

  it("handles ?deck= read-only viewer permissions, fallback locale badge, and Edit deck card modal", async () => {
    let canEdit = false;

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        if (url.endsWith("/api/v1/auth/status")) {
          return jsonResponse({
            setupRequired: false,
            registrationMode: "invite",
            publicLexiconRead: true,
          });
        }
        if (url.endsWith("/api/v1/me")) {
          return jsonResponse({
            id: "usr_1",
            username: "hana",
            displayName: "Hana",
            globalRole: "user",
            mustChangePassword: false,
            capabilities: ["lexicon.read"],
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        if (url.includes("/api/v1/kanji/k_hibiki")) {
          return jsonResponse(SAMPLE_KANJI_HIBIKI);
        }
        if (url.endsWith("/api/v1/me/overlays/k_hibiki")) {
          return jsonResponse({
            exists: true,
            entryId: "k_hibiki",
            entryKind: "kanji",
            bookmarked: false,
            meaningMnemonic: "My personal echo note",
            readingMnemonic: "",
            note: "",
            synonyms: ["Personal syn"],
            tags: [],
            readingSelectionMode: "all_except_hidden",
            readingRules: [],
            customReadings: [],
            meaningSelectionMode: "all_except_hidden",
            meaningRules: [],
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        if (url.endsWith("/api/v1/me/overlay-tags")) {
          return jsonResponse({ items: [] });
        }
        if (url.includes("/api/v1/collections/col_lesson4/items/k_hibiki/effective")) {
          return jsonResponse({
            activeLocale: "de",
            enabledLocales: ["en", "de"],
            primaryLocale: "en",
            resolvedMeaningLocale: "de",
            deckNote: "Lesson 4 note",
            deckOverlay: {
              note: "Lesson 4 note",
              readingSelectionMode: "all_except_hidden",
              readingRules: [],
              customReadings: [],
              translations: {
                en: {
                  meaningSelectionMode: "all_except_hidden",
                  meaningRules: [],
                  synonyms: [],
                  meaningMnemonic: "Deck English fallback mnemonic",
                  readingMnemonic: "",
                },
              },
            },
            entry: {
              id: "k_hibiki",
              kind: "kanji",
              character: "響",
              slug: "",
              displayName: "echo",
              strokeCount: 20,
              jlptLevel: 1,
            },
            hiddenCanonicalMeanings: [],
            hiddenCanonicalReadings: [],
            meaningMnemonic: "Deck English fallback mnemonic",
            meaningMnemonicLocale: "en",
            meaningMnemonicSource: "collection",
            meanings: [
              { isPrimary: true, locale: "de", meaning: "Echo", sortOrder: 0, source: "base" },
            ],
            readingMnemonic: "",
            readingMnemonicLocale: "de",
            readingMnemonicSource: "base",
            readings: [
              {
                isJoyo: true,
                isPrimary: true,
                okurigana: "",
                reading: "キョウ",
                readingType: "on",
                sortOrder: 0,
                source: "base",
              },
            ],
          });
        }
        if (url.includes("/api/v1/collections/col_lesson4")) {
          return jsonResponse({
            id: "col_lesson4",
            title: "Lesson 4",
            description: "",
            visibility: "private",
            owner: { id: "usr_1", username: "hana", displayName: "Hana" },
            myRole: canEdit ? "owner" : "viewer",
            isSubscribed: false,
            parentId: "col_genki",
            depth: 1,
            position: 0,
            ancestors: [{ id: "col_genki", title: "Genki I", depth: 0 }],
            itemCount: 1,
            totalItemCount: 1,
            childCount: 0,
            totalChildCount: 0,
            earlierCollectionCount: 0,
            subscriberCount: 0,
            children: [],
            settings: {
              defaultIncludeComponents: null,
              defaultSkipEarlierItems: null,
              enabledLocales: ["en", "de"],
              primaryLocale: "en",
            },
            effectiveSettings: {
              defaultIncludeComponents: "none",
              defaultSkipEarlierItems: true,
              enabledLocales: ["en", "de"],
              primaryLocale: "en",
            },
            permissions: {
              canEdit,
              canDelete: canEdit,
              canManageMembers: false,
              canChangeVisibility: false,
              canSubscribe: false,
              canClone: true,
            },
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        return jsonResponse({ items: [], total: 0 });
      }),
    );

    // 1. Read-only viewer sees banner + fallback locale badge, but no Edit deck card button.
    await renderLexiconWithAuth("/lexicon/kanji/k_hibiki?deck=col_lesson4");
    await screen.findByRole("complementary", { name: 'Studying in "Lesson 4"' });
    expect(screen.queryByRole("button", { name: "Edit deck card" })).not.toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Open in Lexicon" })).toHaveAttribute(
      "href",
      "/lexicon/kanji/k_hibiki",
    );
    expect(await screen.findByText("Deck English fallback mnemonic")).toBeInTheDocument();
    expect(screen.getByText("EN")).toBeInTheDocument();

    cleanup();

    // 2. Editor sees Edit deck card button and can open CollectionItemOverlayDialog with personal synonym suggestion.
    canEdit = true;
    await renderLexiconWithAuth("/lexicon/kanji/k_hibiki?deck=col_lesson4");
    fireEvent.click(await screen.findByRole("button", { name: "Edit deck card" }));
    const deckModal = await screen.findByRole("dialog", { name: "echo" });
    expect(within(deckModal).getByRole("radio", { name: /English/ })).toBeInTheDocument();
    expect(within(deckModal).getByRole("radio", { name: /German/ })).toBeInTheDocument();
    expect(
      await within(deckModal).findByRole("button", { name: /Personal syn/ }),
    ).toBeInTheDocument();
  });

  describe("accessibility (vitest-axe)", () => {
    it("canonical KanjiDetailPage has no axe violations", async () => {
      server.use(
        http.get("*/api/v1/kanji/k_hibiki", () => HttpResponse.json(SAMPLE_KANJI_HIBIKI)),
        http.get("*/api/v1/kanji", () => HttpResponse.json({ items: [], total: 0 })),
      );

      const { container } = await renderLexicon("/lexicon/kanji/k_hibiki");

      expect(await screen.findByRole("heading", { name: "echo, resound" })).toBeInTheDocument();
      expect(await axe(container)).toHaveNoViolations();
    });

    it("KanjiDetailPage with ?deck= study context has no axe violations", async () => {
      server.use(
        http.get("*/api/v1/auth/status", () => HttpResponse.json(AUTH_STATUS_PUBLIC)),
        http.get("*/api/v1/me", () => HttpResponse.json(ME_HANA)),
        http.get("*/api/v1/kanji/k_hibiki", () => HttpResponse.json(SAMPLE_KANJI_HIBIKI)),
        http.get("*/api/v1/kanji", () => HttpResponse.json({ items: [], total: 0 })),
        http.get("*/api/v1/collections/col_lesson4", () =>
          HttpResponse.json({
            id: "col_lesson4",
            title: "Lesson 4",
            description: "",
            visibility: "private",
            owner: { id: "usr_1", username: "hana", displayName: "Hana" },
            myRole: "",
            isSubscribed: false,
            applyPersonalOverlays: true,
            parentId: null,
            depth: 0,
            position: 0,
            ancestors: [],
            itemCount: 1,
            totalItemCount: 1,
            childCount: 0,
            totalChildCount: 0,
            earlierCollectionCount: 0,
            subscriberCount: 0,
            children: [],
            settings: {
              defaultIncludeComponents: null,
              defaultSkipEarlierItems: null,
              learnerOverlayPolicy: {
                allowOverlays: null,
                allowReadings: null,
                allowMeanings: null,
                allowMnemonics: null,
              },
            },
            effectiveSettings: {
              defaultIncludeComponents: "none",
              defaultSkipEarlierItems: true,
              learnerOverlayPolicy: {
                allowOverlays: true,
                allowReadings: true,
                allowMeanings: true,
                allowMnemonics: true,
              },
            },
            permissions: {
              canEdit: true,
              canDelete: true,
              canManageMembers: false,
              canChangeVisibility: false,
              canSubscribe: false,
              canClone: true,
            },
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          }),
        ),
        http.get("*/api/v1/me/overlays/k_hibiki", () =>
          HttpResponse.json({ code: "not_found", message: "Not found" }, { status: 404 }),
        ),
        http.get("*/api/v1/collections/col_lesson4/items/k_hibiki/effective", () =>
          HttpResponse.json({
            applyPersonalOverlays: true,
            courseMeaningMnemonic: "Deck echo mnemonic",
            courseReadingMnemonic: "",
            deckNote: "",
            deckOverlay: null,
            effectivePolicy: {
              allowOverlays: true,
              allowReadings: true,
              allowMeanings: true,
              allowMnemonics: true,
            },
            entry: {
              entryId: "k_hibiki",
              kind: "kanji",
              character: "響",
              slug: "",
              displayName: "echo",
              strokeCount: 20,
              jlptLevel: 1,
            },
            hiddenCanonicalMeanings: [],
            hiddenCanonicalReadings: [],
            lockedByDeckTitle: "",
            lockedCategories: [],
            meaningMnemonic: "Deck echo mnemonic",
            meaningMnemonicSource: "collection",
            meanings: [
              { isPrimary: true, locale: "en", meaning: "echo", sortOrder: 0, source: "base" },
            ],
            personalNote: "",
            readingMnemonic: "",
            readingMnemonicSource: "base",
            readings: [],
          }),
        ),
      );

      const { container } = await renderLexiconWithAuth("/lexicon/kanji/k_hibiki?deck=col_lesson4");

      expect(
        await screen.findByRole("complementary", { name: 'Studying in "Lesson 4"' }),
      ).toBeInTheDocument();
      expect(await axe(container)).toHaveNoViolations();
    });

    it("KanjiDetailPage while managing readings has no axe violations", async () => {
      const user = userEvent.setup();
      server.use(
        http.get("*/api/v1/auth/status", () => HttpResponse.json(AUTH_STATUS_PUBLIC)),
        http.get("*/api/v1/me", () => HttpResponse.json(ME_HANA)),
        http.get("*/api/v1/kanji/k_hibiki", () => HttpResponse.json(SAMPLE_KANJI_HIBIKI)),
        http.get("*/api/v1/kanji", () => HttpResponse.json({ items: [], total: 0 })),
        http.get("*/api/v1/me/overlays/k_hibiki", () =>
          HttpResponse.json({ code: "not_found", message: "Not found" }, { status: 404 }),
        ),
        http.get("*/api/v1/me/study-items/kanji/k_hibiki/custom", () =>
          HttpResponse.json({
            entryId: "k_hibiki",
            kind: "kanji",
            meanings: [],
            readings: [],
            hiddenCanonicalMeanings: [],
            hiddenCanonicalReadings: [],
            meaningMnemonic: "",
            readingMnemonic: "",
            note: "",
          }),
        ),
      );

      const { container } = await renderLexiconWithAuth("/lexicon/kanji/k_hibiki");

      const manageBtn = await screen.findByRole("button", { name: "Manage readings" });
      await user.click(manageBtn);
      expect(await screen.findByRole("button", { name: "Done" })).toBeInTheDocument();
      expect(await axe(container)).toHaveNoViolations();
    });
  });

  it("allows toggling a nanori reading on and off in Manage readings mode", async () => {
    const user = userEvent.setup();
    const patchPayloads: Array<Record<string, unknown>> = [];
    let overlayState = {
      exists: false,
      entryId: "k_hibiki",
      entryKind: "kanji",
      bookmarked: false,
      meaningMnemonic: "",
      readingMnemonic: "",
      note: "",
      synonyms: [],
      tags: [],
      readingSelectionMode: "all_except_hidden",
      readingRules: [] as Array<{ readingType: string; reading: string; okurigana: string }>,
      customReadings: [],
      meaningSelectionMode: "all_except_hidden",
      meaningRules: [],
      createdAt: null as string | null,
      updatedAt: null as string | null,
    };

    server.use(
      http.get("*/api/v1/auth/status", () => HttpResponse.json(AUTH_STATUS_PUBLIC)),
      http.get("*/api/v1/me", () => HttpResponse.json(ME_HANA)),
      http.get("*/api/v1/kanji/k_hibiki", () => HttpResponse.json(SAMPLE_KANJI_HIBIKI)),
      http.get("*/api/v1/kanji", () => HttpResponse.json({ items: [], total: 0 })),
      http.get("*/api/v1/me/overlays/k_hibiki", () => HttpResponse.json(overlayState)),
      http.patch("*/api/v1/me/overlays/k_hibiki", async ({ request }) => {
        const body = (await request.json()) as Record<string, unknown>;
        patchPayloads.push(body);
        overlayState = {
          ...overlayState,
          ...(body as Partial<typeof overlayState>),
          exists: true,
        };
        return HttpResponse.json(overlayState);
      }),
    );

    await renderLexiconWithAuth("/lexicon/kanji/k_hibiki");

    const manageBtn = await screen.findByRole("button", { name: "Manage readings" });
    await waitFor(() => {
      expect(screen.getByText("おと").closest("li")).toHaveClass("kanji-reading-pill-nanori-muted");
    });

    await user.click(manageBtn);
    const enableNanoriBtn = await screen.findByRole("button", { name: "Show reading おと" });
    expect(enableNanoriBtn).toHaveAttribute("aria-pressed", "true");
    await user.click(enableNanoriBtn);

    await waitFor(() => {
      expect(patchPayloads).toEqual([
        {
          readingSelectionMode: "all_except_hidden",
          readingRules: [{ readingType: "nanori", reading: "おと", okurigana: "" }],
        },
      ]);
    });

    await user.click(screen.getByRole("button", { name: "Done" }));
    await waitFor(() => {
      expect(screen.getByText("おと").closest("li")).toHaveClass(
        "kanji-reading-pill-nanori-active",
      );
    });
  });

  describe("security", () => {
    it("renders XSS strings in mnemonics, etymology notes, and deck reference titles strictly as text", async () => {
      server.use(
        http.get("*/api/v1/auth/status", () => HttpResponse.json(AUTH_STATUS_PUBLIC)),
        http.get("*/api/v1/me", () => HttpResponse.json(ME_HANA)),
        http.get("*/api/v1/kanji/k_hibiki", () =>
          HttpResponse.json({
            ...SAMPLE_KANJI_HIBIKI,
            meaningMnemonic: XSS_IMG_PAYLOAD,
            readingMnemonic: XSS_SCRIPT_PAYLOAD,
            etymologyNote: XSS_STYLE_PAYLOAD,
          }),
        ),
        http.get("*/api/v1/kanji", () => HttpResponse.json({ items: [], total: 0 })),
        http.get("*/api/v1/collections/col_xss", () =>
          HttpResponse.json({
            id: "col_xss",
            title: XSS_IMG_PAYLOAD,
            description: "",
            visibility: "private",
            owner: { id: "usr_1", username: "hana", displayName: "Hana" },
            myRole: "",
            isSubscribed: false,
            applyPersonalOverlays: true,
            parentId: null,
            depth: 0,
            position: 0,
            ancestors: [],
            itemCount: 1,
            totalItemCount: 1,
            childCount: 0,
            totalChildCount: 0,
            earlierCollectionCount: 0,
            subscriberCount: 0,
            children: [],
            settings: {
              defaultIncludeComponents: null,
              defaultSkipEarlierItems: null,
              learnerOverlayPolicy: {
                allowOverlays: null,
                allowReadings: null,
                allowMeanings: null,
                allowMnemonics: null,
              },
            },
            effectiveSettings: {
              defaultIncludeComponents: "none",
              defaultSkipEarlierItems: true,
              learnerOverlayPolicy: {
                allowOverlays: false,
                allowReadings: false,
                allowMeanings: false,
                allowMnemonics: false,
              },
            },
            permissions: {
              canEdit: true,
              canDelete: true,
              canManageMembers: false,
              canChangeVisibility: false,
              canSubscribe: false,
              canClone: true,
            },
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          }),
        ),
        http.get("*/api/v1/me/overlays/k_hibiki", () =>
          HttpResponse.json({ code: "not_found", message: "Not found" }, { status: 404 }),
        ),
        http.get("*/api/v1/collections/col_xss/items/k_hibiki/effective", () =>
          HttpResponse.json({
            activeLocale: "en",
            enabledLocales: ["en"],
            primaryLocale: "en",
            resolvedMeaningLocale: "en",
            deckNote: "",
            deckOverlay: {
              note: "",
              readingSelectionMode: "all_except_hidden",
              readingRules: [],
              customReadings: [],
              translations: {
                en: {
                  meaningSelectionMode: "all_except_hidden",
                  meaningRules: [],
                  synonyms: [],
                  meaningMnemonic: XSS_IMG_PAYLOAD,
                  readingMnemonic: XSS_SCRIPT_PAYLOAD,
                },
              },
            },
            entry: {
              id: "k_hibiki",
              kind: "kanji",
              character: "響",
              slug: "",
              displayName: "echo",
              strokeCount: 20,
              jlptLevel: 1,
            },
            hiddenCanonicalMeanings: [],
            hiddenCanonicalReadings: [],
            meaningMnemonic: XSS_IMG_PAYLOAD,
            meaningMnemonicLocale: "en",
            meaningMnemonicSource: "collection",
            meanings: [
              { isPrimary: true, locale: "en", meaning: "echo", sortOrder: 0, source: "base" },
            ],
            readingMnemonic: XSS_SCRIPT_PAYLOAD,
            readingMnemonicLocale: "en",
            readingMnemonicSource: "collection",
            readings: [],
          }),
        ),
      );

      const { container } = await renderLexiconWithAuth("/lexicon/kanji/k_hibiki?deck=col_xss");

      expect(await screen.findByText(XSS_IMG_PAYLOAD)).toBeInTheDocument();
      expect(screen.getByText(XSS_SCRIPT_PAYLOAD)).toBeInTheDocument();
      expect(screen.getByText(XSS_STYLE_PAYLOAD)).toBeInTheDocument();
      expect(
        await screen.findByRole("complementary", { name: `Studying in "${XSS_IMG_PAYLOAD}"` }),
      ).toBeInTheDocument();
      expectNoInjectedMarkup(container);
    });

    it.each([
      [401, UNAUTHORIZED_BODY],
      [403, FORBIDDEN_BODY],
    ])(
      "withholds personal overlays and deck study context cleanly when auth/me returns %i",
      async (status, body) => {
        server.use(
          http.get("*/api/v1/auth/status", () => HttpResponse.json(AUTH_STATUS_PUBLIC)),
          http.get("*/api/v1/me", () => HttpResponse.json(body, { status })),
          http.get("*/api/v1/kanji/k_hibiki", () => HttpResponse.json(SAMPLE_KANJI_HIBIKI)),
          http.get("*/api/v1/kanji", () => HttpResponse.json({ items: [], total: 0 })),
          http.get("*/api/v1/collections/col_lesson4", () =>
            HttpResponse.json({ title: "Secret Deck" }),
          ),
          http.get("*/api/v1/me/overlays/k_hibiki", () =>
            HttpResponse.json({ code: "not_found", message: "Not found" }, { status: 404 }),
          ),
          http.get("*/api/v1/collections/col_lesson4/items/k_hibiki/effective", () =>
            HttpResponse.json({
              meaningMnemonic: "Secret personal mnemonic",
              lockedByDeckTitle: "Secret Parent",
            }),
          ),
        );

        const { container } = await renderLexiconWithAuth(
          "/lexicon/kanji/k_hibiki?deck=col_lesson4",
        );

        expect(await screen.findByRole("heading", { name: "echo, resound" })).toBeInTheDocument();
        expect(screen.queryByRole("complementary")).not.toBeInTheDocument();
        expect(screen.queryByText(/Secret Deck/)).not.toBeInTheDocument();
        expect(screen.queryByText(/Secret personal mnemonic/)).not.toBeInTheDocument();
        expect(screen.queryByRole("button", { name: "Customize" })).not.toBeInTheDocument();
        expect(screen.queryByRole("button", { name: "Manage readings" })).not.toBeInTheDocument();
        expectNoInjectedMarkup(container);
      },
    );

    it.each([
      [401, UNAUTHORIZED_BODY],
      [403, FORBIDDEN_BODY],
    ])(
      "fails closed with an alert and no kanji details when kanji detail returns %i",
      async (status, body) => {
        server.use(http.get("*/api/v1/kanji/k_hibiki", () => HttpResponse.json(body, { status })));

        const { container } = await renderLexicon("/lexicon/kanji/k_hibiki");

        expect(await screen.findByRole("alert")).toBeInTheDocument();
        expect(screen.queryByRole("heading", { name: "echo, resound" })).not.toBeInTheDocument();
        expect(screen.queryByText(body.message)).not.toBeInTheDocument();
        expectNoInjectedMarkup(container);
      },
    );
  });
});
