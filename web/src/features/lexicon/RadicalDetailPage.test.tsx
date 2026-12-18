import "@testing-library/jest-dom/vitest";
import { cleanup, fireEvent, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import {
  jsonResponse,
  registerLexiconTestLifecycle,
  renderLexicon,
  renderLexiconWithAuth,
  SAMPLE_RADICAL_CANONICAL,
  SAMPLE_RADICAL_SANZUI,
} from "./lexiconTestHarness";

registerLexiconTestLifecycle();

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
    expect(await screen.findByRole("link", { name: /水.*Water/ })).toHaveAttribute(
      "href",
      "/lexicon/radicals/rad_mizu",
    );
    expect(screen.getByRole("link", { name: /水.*4 strokes/ })).toHaveAttribute(
      "href",
      "/lexicon/kanji/k_mizu",
    );
    expect(await screen.findByText("sea")).toBeInTheDocument();
    expect(
      screen.getByRole("link", { name: "Browse all kanji with this radical" }),
    ).toHaveAttribute("href", "/lexicon?kind=kanji&radicalId=rad_sanzui");

    cleanup();

    // Canonical radical showing variants including character === null slug emblem.
    await renderLexicon("/lexicon/radicals/rad_mizu");
    expect(await screen.findByRole("heading", { name: "Variant Forms" })).toBeInTheDocument();
    expect(screen.getByText("Three-drop Water")).toBeInTheDocument();
    expect(screen.getByText("bottom-water")).toHaveClass("radical-slug-emblem");
    expect(screen.getByRole("link", { name: "Back to Radicals" })).toHaveAttribute(
      "href",
      "/lexicon?kind=radical",
    );

    cleanup();

    // Radical without character glyph omits bottom Slug colophon (slug is already hero emblem).
    const noCharRender = await renderLexicon("/lexicon/radicals/rad_shita_mizu");
    expect(await screen.findByRole("heading", { name: "Bottom Water" })).toBeInTheDocument();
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
            applyPersonalOverlays: true,
            courseMeaningMnemonic: "Deck water mnemonic",
            courseReadingMnemonic: "",
            deckNote: "Radical deck note",
            deckOverlay: null,
            effectivePolicy: {
              allowOverlays: true,
              allowReadings: true,
              allowMeanings: false,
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
            lockedByDeckTitle: "Genki I",
            lockedCategories: ["meanings"],
            meaningMnemonic: "Personal droplet note",
            meaningMnemonicSource: "user",
            meanings: [
              { isPrimary: true, locale: "en", meaning: "Water", sortOrder: 0, source: "base" },
            ],
            personalNote: "",
            readingMnemonic: "",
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
            applyPersonalOverlays: true,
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
                allowMeanings: false,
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
          });
        }
        return jsonResponse({ items: [], total: 0 });
      }),
    );

    await renderLexiconWithAuth("/lexicon/radicals/rad_sanzui?deck=col_lesson4");
    expect(
      await screen.findByRole("complementary", { name: 'Studying in "Lesson 4"' }),
    ).toBeInTheDocument();
    expect(await screen.findByText("Radical deck note")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Add synonym" })).not.toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "Show deck mnemonic" }));
    expect(screen.getByText("Deck water mnemonic")).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Show base mnemonic" }));
    expect(screen.getByText("Three droplets splashing beside a river bank.")).toBeInTheDocument();
  });
});
