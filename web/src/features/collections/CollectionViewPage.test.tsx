import { cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { HttpResponse, http } from "msw";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { setupMswServer } from "../../__tests__/mswServer";
import {
  expectNoInjectedMarkup,
  installCollectionsMatchMediaStub,
  jsonResponse,
  makeDetail,
  makeItem,
  mswApiError,
  mswAuthHandlers,
  READ_ONLY_PERMISSIONS,
  renderDecksRoutes,
  XSS,
} from "./collectionsTestHarness";

const server = setupMswServer();

describe("CollectionViewPage", () => {
  beforeEach(() => {
    installCollectionsMatchMediaStub();
  });

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  it("renders CollectionViewPage with ancestor breadcrumb, <=3 header controls, More actions Popover, child decks, ?deck= links, and sibling footer nav", async () => {
    const childDetail = makeDetail({
      id: "col_ch4",
      title: "Chapter 4",
      parentId: "col_genki",
      depth: 1,
      position: 1,
      ancestors: [{ id: "col_genki", title: "Genki I", depth: 0 }],
      prevSibling: { id: "col_ch3", title: "Chapter 3", depth: 1 },
      nextSibling: { id: "col_ch5", title: "Chapter 5", depth: 1 },
      children: [
        {
          id: "col_ch4_vocab",
          title: "Week 1 Kanji",
          description: "Core trees",
          position: 0,
          itemCount: 3,
          totalItemCount: 3,
          childCount: 0,
          settings: {
            defaultIncludeComponents: null,
            defaultSkipEarlierItems: null,
          },
          effectiveSettings: {
            defaultIncludeComponents: "none",
            defaultSkipEarlierItems: true,
            enabledLocales: ["en"],
            primaryLocale: "en",
          },
          updatedAt: "2026-12-13T09:00:00Z",
        },
      ],
    });

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        const method = init?.method ?? (input instanceof Request ? input.method : "GET");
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
        if (
          url.includes("/api/v1/collections/col_ch4/items/k_sakura/effective") &&
          method === "GET"
        ) {
          return jsonResponse({
            enabledLocales: ["en"],
            primaryLocale: "en",
            activeLocale: "en",
            resolvedMeaningLocale: "en",
            canonicalMeaningMnemonic: "",
            canonicalReadingMnemonic: "",
            deckNote: "Spring tree",
            deckOverlay: {
              note: "Spring tree",
              readingSelectionMode: "all_except_hidden",
              readingRules: [],
              customReadings: [
                {
                  readingType: "kun",
                  reading: "はな",
                  okurigana: "びら",
                  isPrimary: false,
                  sortOrder: 0,
                },
              ],
              translations: {},
            },
            entry: {
              id: "k_sakura",
              kind: "kanji",
              character: "桜",
              slug: null,
              displayName: "cherry blossom",
              strokeCount: 10,
              jlptLevel: 2,
              meanings: [{ text: "cherry blossom", isPrimary: true, sortOrder: 0 }],
              readings: [],
              positions: [],
            },
            hiddenCanonicalMeanings: [],
            hiddenCanonicalReadings: [],
            meaningMnemonic: "",
            meaningMnemonicSource: "base",
            meaningMnemonicLocale: "",
            meanings: [
              {
                isPrimary: true,
                locale: "en",
                meaning: "cherry blossom",
                sortOrder: 0,
                source: "base",
              },
            ],
            readingMnemonic: "",
            readingMnemonicSource: "base",
            readingMnemonicLocale: "",
            readings: [],
          });
        }
        if (url.includes("/api/v1/collections/col_ch4/items")) {
          return jsonResponse({
            items: [
              makeItem(),
              makeItem({
                position: 1,
                entry: {
                  id: "rad_bottom_water",
                  kind: "radical",
                  character: null,
                  slug: "bottom-water",
                  displayName: "Bottom water",
                  strokeCount: 5,
                  jlptLevel: null,
                  positions: [],
                  meanings: [{ text: "Bottom water", isPrimary: true, sortOrder: 0 }],
                  readings: [],
                },
              }),
            ],
            total: 2,
          });
        }
        if (url.includes("/api/v1/collections/col_ch4") && method === "DELETE") {
          return jsonResponse({ code: "rate_limited", message: "Delete blocked" }, 429);
        }
        if (url.includes("/api/v1/collections/col_ch4")) {
          return jsonResponse(childDetail);
        }
        if (url.endsWith("/api/v1/me/overlays/lookup")) {
          return jsonResponse({ items: [] });
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    const { container } = await renderDecksRoutes("/decks/col_ch4");
    expect(await screen.findByRole("heading", { name: "Chapter 4" })).toBeInTheDocument();

    // Ancestor breadcrumb: Decks / Genki I / Chapter 4
    const breadcrumb = screen.getByRole("navigation", { name: "Back to Decks" });
    expect(within(breadcrumb).getByRole("link", { name: "Decks" })).toHaveAttribute(
      "href",
      "/decks",
    );
    expect(within(breadcrumb).getByRole("link", { name: "Genki I" })).toHaveAttribute(
      "href",
      "/decks/col_genki",
    );

    // Header actions: Edit + Share + More actions (overflow popover), <= 3 direct buttons/links.
    const headerActions = container.querySelector(".collections-head-actions") as HTMLElement;
    expect(
      headerActions.querySelectorAll(":scope > a, :scope > button").length,
    ).toBeLessThanOrEqual(3);
    expect(within(headerActions).getByRole("link", { name: "Edit" })).toHaveAttribute(
      "href",
      "/decks/col_ch4/edit",
    );
    expect(within(headerActions).getByRole("button", { name: "Share" })).toBeInTheDocument();

    // Child deck row stays neutral (no data-entity / EntityStamp); item row carries entity + stamp.
    const childDeckLink = screen.getByRole("link", { name: /Week 1 Kanji/ });
    expect(childDeckLink).toHaveAttribute("href", "/decks/col_ch4_vocab");
    expect(childDeckLink).not.toHaveAttribute("data-entity");
    expect(childDeckLink.querySelector(".entity-stamp")).toBeNull();
    const itemLink = screen.getByRole("link", { name: /cherry blossom/ });
    expect(itemLink).toHaveAttribute("href", "/lexicon/kanji/k_sakura?deck=col_ch4");
    expect(itemLink).toHaveAttribute("data-entity", "kanji");
    expect(itemLink.querySelector(".entity-specimen")).toHaveAttribute("data-entity", "kanji");
    expect(within(itemLink).getByRole("img", { name: "Kanji" })).toBeInTheDocument();
    const radicalLink = screen.getByRole("link", { name: /Bottom water/ });
    expect(radicalLink).toHaveAttribute("data-entity", "radical");
    expect(radicalLink.querySelector(".entity-specimen-mark")).not.toBeNull();
    expect(radicalLink.querySelector(".collection-radical-slug")).toHaveTextContent("bottom-water");
    expect(within(radicalLink).getByRole("img", { name: "Radical" })).toBeInTheDocument();
    expect(container.querySelectorAll("[style]")).toHaveLength(0);

    // Editable view renders a sibling "Edit card" button (never nested inside <a>) opening the sheet dialog.
    const editCardButton = screen.getByRole("button", { name: "Edit card 桜" });
    expect(editCardButton.closest("a")).toBeNull();
    expect(await axe(container)).toHaveNoViolations();
    fireEvent.click(editCardButton);
    const overlayDialog = await screen.findByRole("dialog", {
      name: "cherry blossom",
    });
    expect(overlayDialog).toHaveAttribute("data-mobile-presentation", "sheet");
    expect(overlayDialog.querySelector(".entity-specimen")).toHaveAttribute("data-entity", "kanji");
    expect(overlayDialog.querySelector(".entity-stamp")).toHaveAttribute("data-entity", "kanji");
    expect(within(overlayDialog).getByRole("img", { name: "Kanji" })).toBeInTheDocument();
    expect(overlayDialog.querySelector(".collection-overlay-glyph")).toBeNull();
    expect(overlayDialog.querySelectorAll("[style]")).toHaveLength(0);
    expect(within(overlayDialog).getByText('Shared defaults in "Chapter 4"')).toBeInTheDocument();
    const lexiconLink = within(overlayDialog).getByRole("link", { name: /Open in Lexicon/ });
    expect(lexiconLink).toHaveAttribute("href", "/lexicon/kanji/k_sakura?deck=col_ch4");
    expect(lexiconLink).toHaveAttribute("target", "_blank");
    expect(lexiconLink).toHaveAttribute("rel", "noopener noreferrer");
    expect(lexiconLink).toHaveTextContent("(opens in new tab)");
    expect(await axe(overlayDialog)).toHaveNoViolations();
    fireEvent.click(within(overlayDialog).getByRole("button", { name: "Cancel" }));
    await waitFor(() => {
      expect(screen.queryByRole("dialog", { name: "cherry blossom" })).not.toBeInTheDocument();
    });

    // Prev / Next sibling footer nav
    expect(screen.getByRole("link", { name: /Previous: Chapter 3/ })).toHaveAttribute(
      "href",
      "/decks/col_ch3",
    );
    expect(screen.getByRole("link", { name: /Next: Chapter 5/ })).toHaveAttribute(
      "href",
      "/decks/col_ch5",
    );

    // Open More actions overflow menu -> trigger Delete error inside ConfirmDialog
    fireEvent.click(within(headerActions).getByRole("button", { name: "More actions" }));
    fireEvent.click(screen.getByRole("button", { name: "Delete" }));
    const confirmDialog = await screen.findByRole("dialog", { name: "Delete deck?" });
    fireEvent.click(within(confirmDialog).getByRole("button", { name: "Delete" }));
    expect(await within(confirmDialog).findByRole("alert")).toHaveTextContent(
      "Too many attempts. Please wait a moment and try again.",
    );
  });

  it("binds Edit card dialogs independently across multiple rows in CollectionViewPage", async () => {
    const requestedEffectiveIds: string[] = [];
    const pineItem = makeItem({
      position: 1,
      note: "Winter evergreen",
      entry: {
        id: "k_matsu",
        kind: "kanji",
        character: "松",
        slug: null,
        displayName: "pine",
        strokeCount: 8,
        jlptLevel: 2,
        positions: [],
        meanings: [{ text: "pine", isPrimary: true, sortOrder: 0 }],
        readings: [
          {
            type: "on",
            reading: "ショウ",
            okurigana: "",
            isPrimary: true,
            isJoyo: true,
            sortOrder: 0,
          },
        ],
      },
      overlaySummary: {
        hasOverlay: false,
        readingSelectionMode: "all_except_hidden",
        activeReadingCount: 1,
        totalReadingCount: 1,
        activeReadings: [
          {
            readingType: "on",
            reading: "ショウ",
            okurigana: "",
            isPrimary: true,
            isJoyo: true,
            sortOrder: 0,
            source: "base",
          },
        ],
        customReadings: [],
        hasMnemonic: false,
        hasNote: false,
      },
    });

    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/collections/col_multi", () =>
        HttpResponse.json(makeDetail({ id: "col_multi", title: "Multi Deck", children: [] })),
      ),
      http.get("*/api/v1/collections/col_multi/items", () =>
        HttpResponse.json({ items: [makeItem(), pineItem], total: 2 }),
      ),
      http.post("*/api/v1/me/overlays/lookup", () => HttpResponse.json({ items: [] })),
      http.get("*/api/v1/collections/col_multi/items/:entryId/effective", ({ params }) => {
        const entryId = String(params.entryId);
        requestedEffectiveIds.push(entryId);
        const isPine = entryId === "k_matsu";
        return HttpResponse.json({
          activeLocale: "en",
          enabledLocales: ["en"],
          primaryLocale: "en",
          resolvedMeaningLocale: "en",
          deckNote: isPine ? "Pine deck note" : "Sakura deck note",
          deckOverlay: {
            note: isPine ? "Pine deck note" : "Sakura deck note",
            readingSelectionMode: "all_except_hidden",
            readingRules: [],
            customReadings: [],
            translations: {},
          },
          entry: {
            id: entryId,
            kind: "kanji",
            character: isPine ? "松" : "桜",
            slug: "",
            displayName: isPine ? "pine" : "cherry blossom",
            strokeCount: isPine ? 8 : 10,
            jlptLevel: 2,
          },
          hiddenCanonicalMeanings: [],
          hiddenCanonicalReadings: [],
          meaningMnemonic: "",
          meaningMnemonicLocale: "en",
          meaningMnemonicSource: "base",
          meanings: [
            {
              isPrimary: true,
              locale: "en",
              meaning: isPine ? "pine" : "cherry blossom",
              sortOrder: 0,
              source: "base",
            },
          ],
          readingMnemonic: "",
          readingMnemonicLocale: "en",
          readingMnemonicSource: "base",
          readings: [],
        });
      }),
    );

    await renderDecksRoutes("/decks/col_multi");
    const editPineBtn = await screen.findByRole("button", { name: "Edit card 松" });
    fireEvent.click(editPineBtn);
    const pineDialog = await screen.findByRole("dialog", { name: "pine" });
    expect(within(pineDialog).getByRole("link", { name: /Open in Lexicon/ })).toHaveAttribute(
      "href",
      "/lexicon/kanji/k_matsu?deck=col_multi",
    );
    expect(await within(pineDialog).findByLabelText("Study note")).toHaveValue("Pine deck note");
    fireEvent.click(within(pineDialog).getByRole("button", { name: "Cancel" }));
    await waitFor(() => {
      expect(screen.queryByRole("dialog", { name: "pine" })).not.toBeInTheDocument();
    });

    fireEvent.click(screen.getByRole("button", { name: "Edit card 桜" }));
    const sakuraDialog = await screen.findByRole("dialog", {
      name: "cherry blossom",
    });
    expect(within(sakuraDialog).getByRole("link", { name: /Open in Lexicon/ })).toHaveAttribute(
      "href",
      "/lexicon/kanji/k_sakura?deck=col_multi",
    );
    expect(await within(sakuraDialog).findByLabelText("Study note")).toHaveValue(
      "Sakura deck note",
    );
    expect(requestedEffectiveIds).toEqual(["k_matsu", "k_sakura"]);
  });
});

describe("CollectionViewPage accessibility & security", () => {
  beforeEach(() => {
    installCollectionsMatchMediaStub();
  });

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("renders XSS title, description, and item note strictly as text, withholds edit UI when canEdit=false, and passes axe", async () => {
    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/collections/col_ro", () =>
        HttpResponse.json(
          makeDetail({
            id: "col_ro",
            title: XSS.title,
            description: XSS.description,
            permissions: { ...READ_ONLY_PERMISSIONS },
          }),
        ),
      ),
      http.get("*/api/v1/collections/col_ro/items", () =>
        HttpResponse.json({
          items: [makeItem({ note: XSS.note })],
          total: 1,
        }),
      ),
      http.post("*/api/v1/me/overlays/lookup", () => HttpResponse.json({ items: [] })),
    );

    const { container } = await renderDecksRoutes("/decks/col_ro");
    expect(await screen.findByRole("heading", { name: XSS.title })).toBeInTheDocument();
    expect(screen.getByText(XSS.description)).toBeInTheDocument();
    expect(await screen.findByText((text) => text.includes(XSS.note))).toBeInTheDocument();
    expect(screen.queryByRole("link", { name: "Edit" })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /^Edit card\b/ })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Share" })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Delete" })).not.toBeInTheDocument();
    expectNoInjectedMarkup(container);
    expect(await axe(container)).toHaveNoViolations();
  });

  it("fails closed on 403: shows alert without protected deck data and passes axe", async () => {
    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/collections/col_secret", () => mswApiError(403, "auth.forbidden")),
    );

    const { container } = await renderDecksRoutes("/decks/col_secret");
    expect(await screen.findByRole("alert")).toBeInTheDocument();
    expect(screen.queryByRole("heading", { name: /JLPT/ })).not.toBeInTheDocument();
    expect(screen.queryByRole("link", { name: "Edit" })).not.toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
  });

  it("fails closed on 401: redirects to login without rendering protected deck", async () => {
    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/collections/col_secret", () => mswApiError(401, "auth.unauthorized")),
    );

    await renderDecksRoutes("/decks/col_secret");
    await waitFor(() => {
      expect(screen.getByTestId("router-location")).toHaveTextContent(/^\/login/);
    });
    expect(screen.queryByRole("link", { name: "Edit" })).not.toBeInTheDocument();
  });

  it("renders vocab deck items with POS badges, nullable strokeCount omitted, and kana-first reading suppressed", async () => {
    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/collections/col_vocab", () =>
        HttpResponse.json(makeDetail({ id: "col_vocab", title: "Vocab Deck", itemCount: 1 })),
      ),
      http.get("*/api/v1/collections/col_vocab/items", () =>
        HttpResponse.json({
          items: [
            makeItem({
              overlaySummary: {
                hasOverlay: false,
                readingSelectionMode: "all_except_hidden",
                activeReadingCount: 1,
                totalReadingCount: 1,
                activeReadings: [
                  {
                    readingType: "vocab",
                    reading: "おいしい",
                    okurigana: "",
                    isPrimary: true,
                    isJoyo: true,
                    sortOrder: 0,
                    source: "base",
                  },
                ],
                customReadings: [],
                hasMnemonic: false,
                hasNote: false,
              },
              entry: {
                id: "voc_oishii",
                kind: "vocab",
                character: null,
                displayName: "delicious",
                strokeCount: null,
                jlptLevel: 5,
                positions: [],
                meanings: [{ text: "delicious", isPrimary: true, sortOrder: 0 }],
                readings: [
                  {
                    type: "vocab",
                    reading: "おいしい",
                    okurigana: "",
                    isPrimary: true,
                    isJoyo: true,
                    sortOrder: 0,
                  },
                ],
                vocab: {
                  displayForm: "おいしい",
                  primaryReading: "おいしい",
                  isCommon: true,
                  usuallyKana: true,
                  jlptLevel: 5,
                  frequencyRank: 450,
                  pos: ["adj-i"],
                  primaryGlosses: ["delicious"],
                  kanjiIds: [],
                },
              },
            }),
          ],
          total: 1,
        }),
      ),
      http.post("*/api/v1/me/overlays/lookup", () => HttpResponse.json({ items: [] })),
    );

    const { container } = await renderDecksRoutes("/decks/col_vocab");
    expect(await screen.findByRole("button", { name: "Vocabulary" })).toBeInTheDocument();
    const link = await screen.findByRole("link", { name: /delicious/ });
    expect(link).toHaveAttribute("href", "/lexicon/vocab/voc_oishii?deck=col_vocab");
    expect(within(link).getByText("i-adjective")).toBeInTheDocument();
    expect(within(link).getByText("N5")).toBeInTheDocument();
    expect(within(link).queryByText(/strokes/)).not.toBeInTheDocument();
    // Kana-first reading omitted from subtitle.
    expect(link.querySelector(".entry-row-subtitle")).toBeNull();
    expect(await axe(container)).toHaveNoViolations();
  });
});
