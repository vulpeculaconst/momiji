import "@testing-library/jest-dom/vitest";
import type { KanjiDetail } from "@momiji/core/api";
import { cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import {
  jsonResponse,
  registerLexiconTestLifecycle,
  renderLexicon,
  renderLexiconWithAuth,
  SAMPLE_KANJI_FALLBACK,
  SAMPLE_KANJI_HIBIKI,
} from "./lexiconTestHarness";

registerLexiconTestLifecycle();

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

    // Primary indicator dot appears only for >1 reading group, never on single-reading group.
    const kyouKana = screen.getByText("キョウ");
    const keiKana = screen.getByText("ケイ");
    const hibikuKana = screen.getByText("ひび.く");
    expect(kyouKana).toHaveAttribute("data-primary", "true");
    expect(keiKana).not.toHaveAttribute("data-primary");
    expect(kyouKana.closest("li")?.querySelector(".reading-primary-dot")).toBeInTheDocument();
    expect(hibikuKana.closest("li")?.querySelector(".reading-primary-dot")).not.toBeInTheDocument();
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

    // Used-in preview.
    expect(await screen.findByText("banquet")).toBeInTheDocument();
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
            applyPersonalOverlays: true,
            courseMeaningMnemonic: "Deck echo mnemonic",
            courseReadingMnemonic: "",
            deckNote: "Introduced in Lesson 4",
            deckOverlay: {
              meaningMnemonic: "Deck echo mnemonic",
              readingMnemonic: "",
              note: "Introduced in Lesson 4",
              synonyms: [],
              readingSelectionMode: "all_except_hidden",
              readingRules: [],
              customReadings: [],
              meaningSelectionMode: "all_except_hidden",
              meaningRules: [],
            },
            effectivePolicy: {
              allowOverlays: true,
              allowReadings: false,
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
            hiddenCanonicalReadings: [{ readingType: "kun", reading: "ひび", okurigana: "く" }],
            lockedByDeckTitle: "Genki I",
            lockedCategories: ["readings"],
            meaningMnemonic: "My personal echo note",
            meaningMnemonicSource: "user",
            meanings: [
              { isPrimary: true, locale: "en", meaning: "echo", sortOrder: 0, source: "base" },
            ],
            personalNote: "",
            readingMnemonic: "",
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
            ownerUserId: "usr_1",
            ownerUsername: "hana",
            ownerDisplayName: "Hana",
            callerRole: "owner",
            isSubscribed: false,
            subscribedCount: 0,
            itemCount: 1,
            childCount: 0,
            parentCollectionId: null,
            position: 0,
            depth: 0,
            rootCollectionId: "col_genki",
            ancestors: [],
            children: [],
            settings: {
              defaultIncludeComponents: "none",
              defaultSkipEarlierItems: true,
              learnerOverlayPolicy: {
                allowOverlays: true,
                allowReadings: false,
                allowMeanings: true,
                allowMnemonics: true,
              },
            },
            effectiveSettings: {
              defaultIncludeComponents: "none",
              defaultSkipEarlierItems: true,
              learnerOverlayPolicy: {
                allowOverlays: true,
                allowReadings: false,
                allowMeanings: true,
                allowMnemonics: true,
              },
            },
            applyPersonalOverlays: true,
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
    expect(screen.getByRole("link", { name: "Back to Genki I" })).toHaveAttribute(
      "href",
      "/decks/col_genki",
    );
    expect(await screen.findAllByText("My personal echo note")).toHaveLength(2);
    expect(screen.getByText("Introduced in Lesson 4")).toBeInTheDocument();

    // Readings are locked by deck policy, so Manage readings button is omitted.
    expect(screen.queryByRole("button", { name: "Manage readings" })).not.toBeInTheDocument();

    // Peek at Deck and Base mnemonics works.
    fireEvent.click(screen.getByRole("button", { name: "Show deck mnemonic" }));
    expect(screen.getByText("Deck echo mnemonic")).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Show base mnemonic" }));
    expect(screen.getByText("Sound returning from the hometown valley.")).toBeInTheDocument();
  });

  it("handles ?deck= allowOverlays=false, allowMnemonics=false, and split deckTitle vs lockedByDeckTitle in Customize modal", async () => {
    let effectiveMode: "all_locked" | "mnemonics_locked" | "split_child" = "all_locked";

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
          if (effectiveMode === "all_locked") {
            return jsonResponse({
              applyPersonalOverlays: false,
              courseMeaningMnemonic: "Deck echo mnemonic",
              courseReadingMnemonic: "",
              deckNote: "",
              deckOverlay: null,
              effectivePolicy: {
                allowOverlays: false,
                allowReadings: false,
                allowMeanings: false,
                allowMnemonics: false,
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
              lockedByDeckTitle: "Genki I",
              lockedCategories: ["readings", "meanings", "mnemonics"],
              meaningMnemonic: "Deck echo mnemonic",
              meaningMnemonicSource: "collection",
              meanings: [
                { isPrimary: true, locale: "en", meaning: "echo", sortOrder: 0, source: "base" },
              ],
              personalNote: "",
              readingMnemonic: "",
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
          if (effectiveMode === "mnemonics_locked") {
            return jsonResponse({
              applyPersonalOverlays: true,
              courseMeaningMnemonic: "Deck echo mnemonic",
              courseReadingMnemonic: "",
              deckNote: "",
              deckOverlay: null,
              effectivePolicy: {
                allowOverlays: true,
                allowReadings: true,
                allowMeanings: true,
                allowMnemonics: false,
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
              lockedByDeckTitle: "Genki I",
              lockedCategories: ["mnemonics"],
              meaningMnemonic: "Deck echo mnemonic",
              meaningMnemonicSource: "collection",
              meanings: [
                { isPrimary: true, locale: "en", meaning: "echo", sortOrder: 0, source: "base" },
              ],
              personalNote: "",
              readingMnemonic: "",
              readingMnemonicSource: "base",
              readings: [],
            });
          }
          return jsonResponse({
            applyPersonalOverlays: true,
            courseMeaningMnemonic: "Lesson 4 echo cue",
            courseReadingMnemonic: "",
            deckNote: "Lesson 4 note",
            deckOverlay: null,
            effectivePolicy: {
              allowOverlays: true,
              allowReadings: false,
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
            lockedByDeckTitle: "Genki I",
            lockedCategories: ["readings"],
            meaningMnemonic: "My personal echo note",
            meaningMnemonicSource: "user",
            meanings: [
              { isPrimary: true, locale: "en", meaning: "echo", sortOrder: 0, source: "base" },
            ],
            personalNote: "",
            readingMnemonic: "",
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
                allowOverlays: effectiveMode !== "all_locked",
                allowReadings: effectiveMode === "mnemonics_locked",
                allowMeanings: effectiveMode !== "all_locked",
                allowMnemonics: effectiveMode === "split_child",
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

    // 1. allowOverlays === false hides Customize, Edit, Manage readings, Add synonym and shows locked notices.
    await renderLexiconWithAuth("/lexicon/kanji/k_hibiki?deck=col_lesson4");
    expect(
      await screen.findByText('Personal customizations are disabled by "Lesson 4".'),
    ).toBeInTheDocument();
    expect(await screen.findByText("Locked by Genki I")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Customize" })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Edit" })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Manage readings" })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Add synonym" })).not.toBeInTheDocument();

    cleanup();

    // 2. allowMnemonics === false hides inline Edit while keeping Customize modal with locked Mnemonics section.
    effectiveMode = "mnemonics_locked";
    await renderLexiconWithAuth("/lexicon/kanji/k_hibiki?deck=col_lesson4");
    await screen.findByRole("complementary", { name: 'Studying in "Lesson 4"' });
    await waitFor(() => {
      expect(screen.queryByRole("button", { name: "Edit" })).not.toBeInTheDocument();
    });
    const customizeBtn = await screen.findByRole("button", { name: "Customize" });
    fireEvent.click(customizeBtn);
    const mnemonicsModal = await screen.findByRole("dialog", {
      name: "Customize echo",
    });
    const mnemonicsSection = within(mnemonicsModal).getByRole("region", {
      name: "Mnemonics & Study Note",
    });
    expect(within(mnemonicsSection).getByText("Locked by Genki I")).toBeInTheDocument();
    expect(within(mnemonicsSection).queryByLabelText("Meaning mnemonic")).not.toBeInTheDocument();

    cleanup();

    // 3. Split deckTitle ("Lesson 4") vs lockedByDeckTitle ("Genki I") in Customize modal + sticky footer.
    effectiveMode = "split_child";
    await renderLexiconWithAuth("/lexicon/kanji/k_hibiki?deck=col_lesson4");
    fireEvent.click(await screen.findByRole("button", { name: "Customize" }));
    const splitModal = await screen.findByRole("dialog", { name: "Customize echo" });
    expect(
      within(within(splitModal).getByRole("region", { name: "Readings" })).getByText(
        "Locked by Genki I",
      ),
    ).toBeInTheDocument();
    expect(within(splitModal).getByText("From Lesson 4")).toBeInTheDocument();
    expect(within(splitModal).getByText("Lesson 4 echo cue")).toBeInTheDocument();

    const modalFooter = splitModal.querySelector(".modal-dialog-footer") as HTMLElement;
    expect(modalFooter).toBeInTheDocument();
    expect(modalFooter.closest("form")).toBeInTheDocument();
    expect(within(modalFooter).getByRole("button", { name: "Save" })).toBeInTheDocument();
    expect(within(modalFooter).getByRole("button", { name: "Cancel" })).toBeInTheDocument();
  });
});
