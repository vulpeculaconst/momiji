import "@testing-library/jest-dom/vitest";
import { cleanup, fireEvent, screen } from "@testing-library/react";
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
  makeKanjiListItem,
  registerLexiconTestLifecycle,
  renderLexicon,
  renderLexiconWithAuth,
  SAMPLE_RADICAL_CANONICAL,
  SAMPLE_RADICAL_SANZUI,
  UNAUTHORIZED_BODY,
  XSS_IMG_PAYLOAD,
  XSS_SCRIPT_PAYLOAD,
  XSS_STYLE_PAYLOAD,
} from "./lexiconTestHarness";

registerLexiconTestLifecycle();

const server = setupMswServer();

describe("RadicalDetailPage", () => {
  it("renders RadicalDetailPage with variants, origin kanji, and related kanji grid", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        if (url.includes("/api/v1/radicals/rad_mizu")) {
          return jsonResponse(SAMPLE_RADICAL_CANONICAL);
        }
        if (url.includes("/api/v1/radicals/rad_sanzui")) {
          return jsonResponse(SAMPLE_RADICAL_SANZUI);
        }
        if (url.includes("/api/v1/radicals/rad_shita_mizu")) {
          return jsonResponse({
            ...SAMPLE_RADICAL_SANZUI,
            id: "rad_shita_mizu",
            slug: "bottom-water",
            character: null,
            canonicalRadicalId: null,
            originKanji: undefined,
            usedInKanjiCount: 0,
            name: "Bottom Water",
          });
        }
        if (url.includes("/api/v1/kanji?") && url.includes("radicalId=rad_sanzui")) {
          return jsonResponse({
            items: [
              {
                id: "k_umi",
                character: "海",
                codepoint: "U+6D77",
                strokeCount: 9,
                jlptLevel: 4,
                joyoGrade: 2,
                frequencyRank: 200,
                compositionType: "phono_semantic",
                kangxiRadicalId: "rad_sanzui",
                resolvedLocale: "en",
                createdAt: "2026-12-13T00:00:00Z",
                updatedAt: "2026-12-13T00:00:00Z",
                meanings: [{ text: "sea", isPrimary: true, sortOrder: 0 }],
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

    // Variant radical with origin kanji + canonical link + related kanji grid + slug colophon.
    const sanzuiRender = await renderLexicon("/lexicon/radicals/rad_sanzui");

    expect(await screen.findByRole("heading", { name: "Water" })).toBeInTheDocument();
    expect(screen.getByText("Kangxi #85")).toBeInTheDocument();
    expect(sanzuiRender.container.querySelector(".monograph-chips-row")).not.toHaveTextContent(
      "three-drop-water",
    );
    expect(sanzuiRender.container.querySelector(".monograph-colophon")).toHaveTextContent(
      "Slug three-drop-water",
    );
    const detailPosBadge = screen.getByText("Left").closest(".badge");
    expect(detailPosBadge?.querySelector("svg.icon")).toBeInTheDocument();
    const canonicalLink = await screen.findByRole("link", { name: /水.*Water/ });
    expect(canonicalLink).toHaveAttribute("href", "/lexicon/radicals/rad_mizu");
    expect(canonicalLink).toHaveAttribute("data-entity", "radical");
    const originKanjiLink = screen.getByRole("link", { name: /水.*4 strokes/ });
    expect(originKanjiLink).toHaveAttribute("href", "/lexicon/kanji/k_mizu");
    expect(originKanjiLink).toHaveAttribute("data-entity", "kanji");
    const usedInCard = await screen.findByRole("link", { name: /海.*sea/ });
    expect(usedInCard).toHaveAttribute("data-entity", "kanji");
    expect(
      sanzuiRender.container.querySelector(".monograph-hero-box .entity-specimen"),
    ).toHaveAttribute("data-entity", "radical");
    expect(sanzuiRender.container.querySelectorAll("[style]")).toHaveLength(0);
    expect(
      screen.getByRole("link", { name: "Browse all kanji with this radical" }),
    ).toHaveAttribute("href", "/lexicon?kind=kanji&radicalId=rad_sanzui");

    cleanup();

    // Canonical radical showing variants including character === null slug summary + EntitySpecimen.
    const canonicalRender = await renderLexicon("/lexicon/radicals/rad_mizu");
    expect(await screen.findByRole("heading", { name: "Variant Forms" })).toBeInTheDocument();
    expect(screen.getByText("Three-drop Water")).toBeInTheDocument();
    expect(screen.getByText("bottom-water")).toHaveClass("lexicon-radical-slug");
    expect(
      canonicalRender.container.querySelectorAll('.radical-variant-link[data-entity="radical"]'),
    ).toHaveLength(2);
    expect(screen.getByRole("link", { name: "Back to Radicals" })).toHaveAttribute(
      "href",
      "/lexicon?kind=radical",
    );

    cleanup();

    // Radical without character glyph omits bottom Slug colophon and surfaces slug in header.
    const noCharRender = await renderLexicon("/lexicon/radicals/rad_shita_mizu");
    expect(await screen.findByRole("heading", { name: "Bottom Water" })).toBeInTheDocument();
    expect(noCharRender.container.querySelector(".lexicon-radical-slug")).toHaveTextContent(
      "bottom-water",
    );
    expect(noCharRender.container.querySelector(".monograph-colophon")).toBeNull();
  });

  it("renders RadicalDetailPage ?deck= study context banner, mnemonic peek, deck note, and locked meanings notice", async () => {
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
        if (url.includes("/api/v1/radicals/rad_sanzui")) {
          return jsonResponse(SAMPLE_RADICAL_SANZUI);
        }
        if (url.includes("/api/v1/radicals/rad_mizu")) {
          return jsonResponse(SAMPLE_RADICAL_CANONICAL);
        }
        if (url.endsWith("/api/v1/me/overlays/rad_sanzui")) {
          return jsonResponse({
            exists: true,
            entryId: "rad_sanzui",
            entryKind: "radical",
            bookmarked: false,
            meaningMnemonic: "Personal droplet note",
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
        if (url.includes("/api/v1/collections/col_lesson4/items/rad_sanzui/effective")) {
          return jsonResponse({
            activeLocale: "en",
            enabledLocales: ["en"],
            primaryLocale: "en",
            resolvedMeaningLocale: "en",
            deckNote: "Radical deck note",
            deckOverlay: {
              note: "Radical deck note",
              readingSelectionMode: "all_except_hidden",
              readingRules: [],
              customReadings: [],
              translations: {
                en: {
                  meaningSelectionMode: "all_except_hidden",
                  meaningRules: [],
                  synonyms: [],
                  meaningMnemonic: "Deck water mnemonic",
                  readingMnemonic: "",
                },
              },
            },
            entry: {
              id: "rad_sanzui",
              kind: "radical",
              character: "氵",
              slug: "three-drop-water",
              displayName: "Water",
              strokeCount: 3,
              jlptLevel: null,
            },
            hiddenCanonicalMeanings: [],
            hiddenCanonicalReadings: [],
            meaningMnemonic: "Deck water mnemonic",
            meaningMnemonicLocale: "en",
            meaningMnemonicSource: "collection",
            meanings: [
              { isPrimary: true, locale: "en", meaning: "Water", sortOrder: 0, source: "base" },
            ],
            readingMnemonic: "",
            readingMnemonicLocale: "en",
            readingMnemonicSource: "base",
            readings: [],
          });
        }
        if (url.includes("/api/v1/collections/col_lesson4")) {
          return jsonResponse({
            id: "col_lesson4",
            title: "Lesson 4",
            description: "",
            visibility: "private",
            owner: { id: "usr_1", username: "hana", displayName: "Hana" },
            myRole: "",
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

    await renderLexiconWithAuth("/lexicon/radicals/rad_sanzui?deck=col_lesson4");
    expect(
      await screen.findByRole("complementary", { name: 'Studying in "Lesson 4"' }),
    ).toBeInTheDocument();
    expect(
      await screen.findByText(
        "Showing this deck's version. Personal bookmarks, tags, and notes remain private to your account.",
      ),
    ).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Edit deck card" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Open in Lexicon" })).toHaveAttribute(
      "href",
      "/lexicon/radicals/rad_sanzui",
    );
    expect(await screen.findByText("Deck water mnemonic")).toBeInTheDocument();
    expect(screen.queryByText("Personal droplet note")).not.toBeInTheDocument();
    expect(await screen.findByText("Radical deck note")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Add synonym" })).not.toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "Show base mnemonic" }));
    expect(screen.getByText("Three droplets splashing beside a river bank.")).toBeInTheDocument();
  });

  describe("accessibility (vitest-axe)", () => {
    it("variant and canonical RadicalDetailPage views have no axe violations", async () => {
      server.use(
        http.get("*/api/v1/radicals/rad_sanzui", () => HttpResponse.json(SAMPLE_RADICAL_SANZUI)),
        http.get("*/api/v1/radicals/rad_mizu", () => HttpResponse.json(SAMPLE_RADICAL_CANONICAL)),
        http.get("*/api/v1/radicals/rad_mizu", () => HttpResponse.json(SAMPLE_RADICAL_CANONICAL)),
        http.get("*/api/v1/kanji", () =>
          HttpResponse.json({ items: [makeKanjiListItem("k_umi", "海", "sea")], total: 1 }),
        ),
      );

      const sanzui = await renderLexicon("/lexicon/radicals/rad_sanzui");
      expect(await screen.findByRole("heading", { name: "Water" })).toBeInTheDocument();
      expect(await screen.findByText("sea")).toBeInTheDocument();
      expect(await axe(sanzui.container)).toHaveNoViolations();
      cleanup();

      const canonical = await renderLexicon("/lexicon/radicals/rad_mizu");
      expect(await screen.findByRole("heading", { name: "Variant Forms" })).toBeInTheDocument();
      expect(await axe(canonical.container)).toHaveNoViolations();
    });

    it("RadicalDetailPage with ?deck= study context has no axe violations", async () => {
      server.use(
        http.get("*/api/v1/auth/status", () => HttpResponse.json(AUTH_STATUS_PUBLIC)),
        http.get("*/api/v1/me", () => HttpResponse.json(ME_HANA)),
        http.get("*/api/v1/radicals/rad_sanzui", () => HttpResponse.json(SAMPLE_RADICAL_SANZUI)),
        http.get("*/api/v1/radicals/rad_mizu", () => HttpResponse.json(SAMPLE_RADICAL_CANONICAL)),
        http.get("*/api/v1/kanji", () => HttpResponse.json({ items: [], total: 0 })),
        http.get("*/api/v1/me/overlays/rad_sanzui", () =>
          HttpResponse.json({ code: "not_found", message: "Not found" }, { status: 404 }),
        ),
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
        http.get("*/api/v1/collections/col_lesson4/items/rad_sanzui/effective", () =>
          HttpResponse.json({
            applyPersonalOverlays: true,
            courseMeaningMnemonic: "Deck water mnemonic",
            courseReadingMnemonic: "",
            deckNote: "Radical deck note",
            deckOverlay: null,
            effectivePolicy: {
              allowOverlays: true,
              allowReadings: true,
              allowMeanings: true,
              allowMnemonics: true,
            },
            entry: {
              entryId: "rad_sanzui",
              kind: "radical",
              character: "氵",
              slug: "three-drop-water",
              displayName: "Water",
              strokeCount: 3,
              jlptLevel: null,
            },
            hiddenCanonicalMeanings: [],
            hiddenCanonicalReadings: [],
            lockedByDeckTitle: "",
            lockedCategories: [],
            meaningMnemonic: "Deck water mnemonic",
            meaningMnemonicSource: "collection",
            meanings: [
              { isPrimary: true, locale: "en", meaning: "Water", sortOrder: 0, source: "base" },
            ],
            personalNote: "",
            readingMnemonic: "",
            readingMnemonicSource: "base",
            readings: [],
          }),
        ),
      );

      const { container } = await renderLexiconWithAuth(
        "/lexicon/radicals/rad_sanzui?deck=col_lesson4",
      );

      expect(
        await screen.findByRole("complementary", { name: 'Studying in "Lesson 4"' }),
      ).toBeInTheDocument();
      expect(await axe(container)).toHaveNoViolations();
    });
  });

  describe("security", () => {
    it("renders XSS strings in radical mnemonic, name, and deck reference title strictly as text", async () => {
      server.use(
        http.get("*/api/v1/auth/status", () => HttpResponse.json(AUTH_STATUS_PUBLIC)),
        http.get("*/api/v1/me", () => HttpResponse.json(ME_HANA)),
        http.get("*/api/v1/radicals/rad_mizu", () => HttpResponse.json(SAMPLE_RADICAL_CANONICAL)),
        http.get("*/api/v1/radicals/rad_sanzui", () =>
          HttpResponse.json({
            ...SAMPLE_RADICAL_SANZUI,
            name: XSS_IMG_PAYLOAD,
            mnemonic: XSS_STYLE_PAYLOAD,
          }),
        ),
        http.get("*/api/v1/kanji", () => HttpResponse.json({ items: [], total: 0 })),
        http.get("*/api/v1/me/overlays/rad_sanzui", () =>
          HttpResponse.json({ code: "not_found", message: "Not found" }, { status: 404 }),
        ),
        http.get("*/api/v1/collections/col_xss", () =>
          HttpResponse.json({
            id: "col_xss",
            title: XSS_SCRIPT_PAYLOAD,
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
        http.get("*/api/v1/collections/col_xss/items/rad_sanzui/effective", () =>
          HttpResponse.json({
            applyPersonalOverlays: true,
            courseMeaningMnemonic: XSS_STYLE_PAYLOAD,
            courseReadingMnemonic: "",
            deckNote: XSS_IMG_PAYLOAD,
            deckOverlay: null,
            effectivePolicy: {
              allowOverlays: true,
              allowReadings: true,
              allowMeanings: true,
              allowMnemonics: true,
            },
            entry: {
              entryId: "rad_sanzui",
              kind: "radical",
              character: "氵",
              slug: "three-drop-water",
              displayName: XSS_IMG_PAYLOAD,
              strokeCount: 3,
              jlptLevel: null,
            },
            hiddenCanonicalMeanings: [],
            hiddenCanonicalReadings: [],
            lockedByDeckTitle: "",
            lockedCategories: [],
            meaningMnemonic: XSS_STYLE_PAYLOAD,
            meaningMnemonicSource: "collection",
            meanings: [
              {
                isPrimary: true,
                locale: "en",
                meaning: XSS_IMG_PAYLOAD,
                sortOrder: 0,
                source: "base",
              },
            ],
            personalNote: "",
            readingMnemonic: "",
            readingMnemonicSource: "base",
            readings: [],
          }),
        ),
      );

      const { container } = await renderLexiconWithAuth(
        "/lexicon/radicals/rad_sanzui?deck=col_xss",
      );

      expect(await screen.findByRole("heading", { name: XSS_IMG_PAYLOAD })).toBeInTheDocument();
      expect(screen.getByText(XSS_STYLE_PAYLOAD)).toBeInTheDocument();
      expect(
        await screen.findByRole("complementary", { name: `Studying in "${XSS_SCRIPT_PAYLOAD}"` }),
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
          http.get("*/api/v1/radicals/rad_sanzui", () => HttpResponse.json(SAMPLE_RADICAL_SANZUI)),
          http.get("*/api/v1/radicals/rad_mizu", () => HttpResponse.json(SAMPLE_RADICAL_CANONICAL)),
          http.get("*/api/v1/kanji", () => HttpResponse.json({ items: [], total: 0 })),
          http.get("*/api/v1/collections/col_lesson4", () =>
            HttpResponse.json({ title: "Secret Deck" }),
          ),
          http.get("*/api/v1/collections/col_lesson4/items/rad_sanzui/effective", () =>
            HttpResponse.json({ meaningMnemonic: "Secret radical note" }),
          ),
        );

        const { container } = await renderLexiconWithAuth(
          "/lexicon/radicals/rad_sanzui?deck=col_lesson4",
        );

        expect(await screen.findByRole("heading", { name: "Water" })).toBeInTheDocument();
        expect(screen.queryByRole("complementary")).not.toBeInTheDocument();
        expect(screen.queryByText(/Secret Deck/)).not.toBeInTheDocument();
        expect(screen.queryByText(/Secret radical note/)).not.toBeInTheDocument();
        expect(screen.queryByRole("button", { name: "Customize" })).not.toBeInTheDocument();
        expectNoInjectedMarkup(container);
      },
    );

    it.each([
      [401, UNAUTHORIZED_BODY],
      [403, FORBIDDEN_BODY],
    ])(
      "fails closed with an alert and no radical details when radical detail returns %i",
      async (status, body) => {
        server.use(
          http.get("*/api/v1/radicals/rad_sanzui", () => HttpResponse.json(body, { status })),
        );

        const { container } = await renderLexicon("/lexicon/radicals/rad_sanzui");

        expect(await screen.findByRole("alert")).toBeInTheDocument();
        expect(screen.queryByRole("heading", { name: "Water" })).not.toBeInTheDocument();
        expect(screen.queryByText(body.message)).not.toBeInTheDocument();
        expectNoInjectedMarkup(container);
      },
    );
  });
});
