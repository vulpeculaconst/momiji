import { createI18nInstance } from "@momiji/core/i18n";
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { setupMswServer } from "../../__tests__/mswServer";
import { ShortcutProvider, useShortcut } from "../../lib/shortcuts/ShortcutProvider";
import { RichTextEditor } from "../../ui";
import {
  apiRichDoc,
  installCollectionsMatchMediaStub,
  jsonResponse,
  makeDetail,
  makeItem,
  makeSummary,
  mswApiError,
  mswAuthHandlers,
  READ_ONLY_PERMISSIONS,
  renderDecksRoutes,
  XSS,
} from "./collectionsTestHarness";

const server = setupMswServer();

function installProseMirrorJsdomStubs(): void {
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
}

function SlashShortcutProbe({ onTrigger }: { onTrigger: () => void }) {
  useShortcut({
    id: "test-quick-search",
    binding: "/",
    scope: "global",
    handler: onTrigger,
  });
  return null;
}

describe("CollectionEditPage", () => {
  beforeEach(() => {
    installCollectionsMatchMediaStub();
    installProseMirrorJsdomStubs();
  });

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  it("enforces 404 parity and canEdit=false read-only guardrail on CollectionEditPage", async () => {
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
            id: "usr_2",
            username: "ken",
            displayName: "Ken",
            globalRole: "user",
            mustChangePassword: false,
            capabilities: ["lexicon.read"],
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        if (url.includes("/api/v1/collections/col_missing")) {
          return jsonResponse({ code: "collection.not_found", message: "Not found" }, 404);
        }
        if (url.includes("/api/v1/collections/col_readonly")) {
          return jsonResponse(
            makeDetail({
              id: "col_readonly",
              title: "Readonly Deck",
              myRole: "viewer",
              permissions: {
                canEdit: false,
                canDelete: false,
                canManageMembers: false,
                canChangeVisibility: false,
                canSubscribe: true,
                canClone: true,
              },
            }),
          );
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    await renderDecksRoutes("/decks/col_missing/edit");
    expect(await screen.findByRole("heading", { name: "Deck was not found." })).toBeInTheDocument();

    cleanup();
    await renderDecksRoutes("/decks/col_readonly/edit");
    expect(
      await screen.findByRole("heading", {
        name: "You do not have permission to perform this action.",
      }),
    ).toBeInTheDocument();
  });

  it("supports CollectionEditPage 2-tab workbench: QuickAddBar (Enter+select, multi-kanji paste, Components popover), ReorderControls, Customize overlay modal, Move modal, and Settings inheritance", async () => {
    const detail = makeDetail({
      id: "col_ch4",
      title: "Chapter 4",
      parentId: "col_genki",
      depth: 1,
      ancestors: [{ id: "col_genki", title: "Genki I", depth: 0 }],
      settings: {
        defaultIncludeComponents: null,
        defaultSkipEarlierItems: null,
      },
      effectiveSettings: {
        defaultIncludeComponents: "direct",
        defaultSkipEarlierItems: true,
        enabledLocales: ["en"],
        primaryLocale: "en",
      },
    });
    const addPayloads: Array<Record<string, unknown>> = [];
    const putOverlayPayloads: Array<Record<string, unknown>> = [];
    const movePayloads: Array<Record<string, unknown>> = [];
    const updatePayloads: Array<Record<string, unknown>> = [];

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
            globalRole: "curator",
            mustChangePassword: false,
            capabilities: ["lexicon.read", "collections.publish"],
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        if (url.includes("/api/v1/lexicon/entries")) {
          const parsedUrl = new URL(url, "http://localhost");
          const q = parsedUrl.searchParams.get("q") ?? "";
          if (q === "火") {
            return jsonResponse({
              total: 1,
              items: [
                {
                  kind: "kanji",
                  id: "k_hi",
                  character: "火",
                  kanji: {
                    id: "k_hi",
                    character: "火",
                    strokeCount: 4,
                    jlptLevel: 5,
                    resolvedLocale: "en",
                    meanings: [{ text: "fire", isPrimary: true, sortOrder: 0 }],
                    readings: [],
                  },
                },
              ],
            });
          }
          if (q === "水") {
            return jsonResponse({
              total: 1,
              items: [
                {
                  kind: "kanji",
                  id: "k_mizu",
                  character: "水",
                  kanji: {
                    id: "k_mizu",
                    character: "水",
                    strokeCount: 4,
                    jlptLevel: 5,
                    resolvedLocale: "en",
                    meanings: [{ text: "water", isPrimary: true, sortOrder: 0 }],
                    readings: [],
                  },
                },
              ],
            });
          }
          if (q === "木") {
            return jsonResponse({
              total: 1,
              items: [
                {
                  kind: "kanji",
                  id: "k_ki",
                  character: "木",
                  kanji: {
                    id: "k_ki",
                    character: "木",
                    strokeCount: 4,
                    jlptLevel: 5,
                    resolvedLocale: "en",
                    meanings: [{ text: "tree", isPrimary: true, sortOrder: 0 }],
                    readings: [],
                  },
                },
              ],
            });
          }
          return jsonResponse({ total: 0, items: [] });
        }
        if (url.includes("/api/v1/collections?") && method === "GET") {
          return jsonResponse({
            items: [
              makeSummary({ id: "col_genki", title: "Genki I", childCount: 1, itemCount: 5 }),
              makeSummary({ id: "col_other", title: "Kanji Review", childCount: 0, itemCount: 2 }),
            ],
            total: 2,
          });
        }
        if (url.includes("/api/v1/collections/col_ch4/items/presence") && method === "POST") {
          return jsonResponse({ presentIds: [], coveredByEarlier: {} });
        }
        if (
          url.includes("/api/v1/collections/col_ch4/items/k_sakura/effective") &&
          method === "GET"
        ) {
          return jsonResponse({
            applyPersonalOverlays: true,
            courseMeaningMnemonic: "",
            courseReadingMnemonic: "",
            deckNote: apiRichDoc("Spring tree"),
            deckOverlay: {
              meaningMnemonic: null,
              readingMnemonic: null,
              note: apiRichDoc("Spring tree"),
              synonyms: [],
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
              meaningSelectionMode: "all_except_hidden",
              meaningRules: [],
            },
            effectivePolicy: {
              allowOverlays: true,
              allowReadings: true,
              allowMeanings: true,
              allowMnemonics: true,
            },
            entry: {
              entryId: "k_sakura",
              kind: "kanji",
              character: "桜",
              slug: "",
              displayName: "cherry blossom",
              strokeCount: 10,
              jlptLevel: 2,
            },
            hiddenCanonicalMeanings: [],
            hiddenCanonicalReadings: [],
            lockedCategories: [],
            meaningMnemonic: "",
            meaningMnemonicSource: "base",
            meanings: [
              {
                isPrimary: true,
                locale: "en",
                meaning: "cherry blossom",
                sortOrder: 0,
                source: "base",
              },
            ],
            personalNote: "",
            readingMnemonic: "",
            readingMnemonicSource: "base",
            readings: [],
          });
        }
        if (
          url.includes("/api/v1/collections/col_ch4/items/k_sakura/overlay") &&
          method === "PUT"
        ) {
          const rawBody =
            input instanceof Request ? await input.clone().text() : String(init?.body ?? "{}");
          putOverlayPayloads.push(JSON.parse(rawBody) as Record<string, unknown>);
          return jsonResponse(makeItem());
        }
        if (url.includes("/api/v1/collections/col_ch4/items/k_sakura/move") && method === "POST") {
          const rawBody =
            input instanceof Request ? await input.clone().text() : String(init?.body ?? "{}");
          movePayloads.push(JSON.parse(rawBody) as Record<string, unknown>);
          return jsonResponse({ moved: true });
        }
        if (url.includes("/api/v1/collections/col_ch4/items") && method === "POST") {
          const rawBody =
            input instanceof Request ? await input.clone().text() : String(init?.body ?? "{}");
          const parsed = JSON.parse(rawBody) as Record<string, unknown>;
          addPayloads.push(parsed);
          return jsonResponse({
            added: [
              { entryId: "k_mizu", kind: "kanji", addedAsComponent: false },
              { entryId: "k_comp_1", kind: "kanji", addedAsComponent: true },
              { entryId: "k_comp_2", kind: "radical", addedAsComponent: true },
            ],
            addedCount: 3,
            skippedAlreadyPresentCount: 0,
            skippedEarlierCount: 1,
            skippedAlreadyPresent: [],
            skippedCoveredByEarlierItems: [
              {
                entryId: "k_prev",
                coveredByCollection: { id: "col_prev", title: "Chapter 3", depth: 1 },
              },
            ],
          });
        }
        if (url.includes("/api/v1/collections/col_ch4/items") && method === "GET") {
          return jsonResponse({ items: [makeItem()], total: 1 });
        }
        if (url.includes("/api/v1/collections/col_ch4") && method === "PATCH") {
          const rawBody =
            input instanceof Request ? await input.clone().text() : String(init?.body ?? "{}");
          updatePayloads.push(JSON.parse(rawBody) as Record<string, unknown>);
          return jsonResponse(detail);
        }
        if (url.includes("/api/v1/collections/col_ch4")) {
          return jsonResponse(detail);
        }
        if (url.includes("/api/v1/collections/col_genki")) {
          return jsonResponse(
            makeDetail({
              id: "col_genki",
              title: "Genki I",
              children: [
                {
                  id: "col_ch4",
                  title: "Chapter 4",
                  description: null,
                  position: 0,
                  itemCount: 1,
                  totalItemCount: 1,
                  childCount: 0,
                  settings: detail.settings,
                  effectiveSettings: detail.effectiveSettings,
                  updatedAt: "2026-12-13T09:00:00Z",
                },
              ],
            }),
          );
        }
        if (url.includes("/api/v1/collections/col_other")) {
          return jsonResponse(makeDetail({ id: "col_other", title: "Kanji Review", children: [] }));
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    await renderDecksRoutes("/decks/col_ch4/edit");
    expect(await screen.findByRole("link", { name: "Back to Chapter 4" })).toHaveAttribute(
      "href",
      "/decks/col_ch4",
    );

    // 2 tabs: Content (default) and Settings
    const contentTab = screen.getByRole("tab", { name: "Content" });
    const settingsTab = screen.getByRole("tab", { name: "Settings" });
    expect(contentTab).toHaveAttribute("aria-selected", "true");
    expect(settingsTab).toHaveAttribute("aria-selected", "false");

    // Components popover defaults to effectiveSettings.defaultIncludeComponents ("Direct")
    expect(screen.getByRole("button", { name: /Components: Direct/ })).toBeInTheDocument();

    // Quick-Add: paste multiple kanji triggers "Add 2 matches" option + Enter selects query text
    const quickInput = screen.getByRole("combobox", {
      name: "Add kanji, radicals, vocabulary, or decks",
    }) as HTMLInputElement;
    quickInput.focus();
    const selectSpy = vi.spyOn(quickInput, "select");
    fireEvent.change(quickInput, { target: { value: "水木" } });

    const batchOption = await screen.findByRole(
      "option",
      { name: /Add 2 matches/ },
      { timeout: 3000 },
    );
    await waitFor(() => expect(batchOption).toHaveAttribute("aria-selected", "true"));

    // Batch add is the first keyboard-reachable option, fires toast, keeps focus, selects text
    fireEvent.keyDown(quickInput, { key: "Enter" });
    await waitFor(() => {
      expect(addPayloads).toContainEqual(
        expect.objectContaining({
          entries: [{ entryId: "k_mizu" }, { entryId: "k_ki" }],
        }),
      );
    });
    expect(selectSpy).toHaveBeenCalled();
    expect(
      (await screen.findAllByText(/Added 2 entries \(\+2 components, 1 skipped\)/)).length,
    ).toBeGreaterThanOrEqual(1);

    // Item row shows plain kanji reading + inline readings trigger + Vocab CTA + single ⋮ menu.
    expect(screen.getByText("オウ")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Edit active readings for 桜" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Actions for 桜" })).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "Actions for 桜" }));
    const editRowMenu = await screen.findByRole("menu", { name: "Actions for 桜" });
    fireEvent.click(within(editRowMenu).getByRole("menuitem", { name: "Edit card overlay…" }));
    const overlayModal = await screen.findByRole("dialog", {
      name: "cherry blossom",
    });
    expect(overlayModal).toHaveAttribute("data-mobile-presentation", "sheet");
    expect(within(overlayModal).getByText('Shared defaults in "Chapter 4"')).toBeInTheDocument();
    const lexiconLink = within(overlayModal).getByRole("link", { name: /Open in Lexicon/ });
    expect(lexiconLink).toHaveAttribute("href", "/lexicon/kanji/k_sakura?deck=col_ch4");
    expect(lexiconLink).toHaveAttribute("target", "_blank");
    expect(lexiconLink).toHaveAttribute("rel", "noopener noreferrer");
    const overlayFooter = overlayModal.querySelector(".modal-dialog-footer") as HTMLElement;
    expect(overlayFooter).toBeInTheDocument();
    expect(overlayFooter.closest("form")).toBeInTheDocument();
    expect(
      within(overlayFooter).getByRole("button", { name: "Reset to defaults" }),
    ).toBeInTheDocument();
    expect(within(overlayFooter).getByRole("button", { name: "Save" })).toBeInTheDocument();
    expect(within(overlayFooter).getByRole("button", { name: "Cancel" })).toBeInTheDocument();
    fireEvent.click(await within(overlayModal).findByText("Mnemonics & study note"));
    const user = userEvent.setup();
    const noteEditor = await within(overlayModal).findByRole("textbox", { name: "Study note" });
    await user.click(await within(overlayModal).findByRole("button", { name: "Clear study note" }));
    await user.type(noteEditor, "Deck tree note");
    fireEvent.click(within(overlayFooter).getByRole("button", { name: "Save" }));
    await waitFor(() => {
      expect(putOverlayPayloads).toHaveLength(1);
    });
    expect(putOverlayPayloads[0]).toMatchObject({ note: apiRichDoc("Deck tree note") });

    fireEvent.click(screen.getByRole("button", { name: "Actions for 桜" }));
    const rowMenu = await screen.findByRole("menu", { name: "Actions for 桜" });
    expect(within(rowMenu).getByRole("menuitem", { name: "Open in Lexicon" })).toBeInTheDocument();
    fireEvent.click(within(rowMenu).getByRole("menuitem", { name: "Move to deck…" }));
    const moveDialog = await screen.findByRole("dialog", { name: "Move 桜 to another deck" });
    fireEvent.click(await within(moveDialog).findByRole("button", { name: /Kanji Review/ }));
    fireEvent.click(within(moveDialog).getByRole("button", { name: "Move" }));
    await waitFor(() => {
      expect(movePayloads).toEqual([{ targetCollectionId: "col_other" }]);
    });

    // Switch to Settings tab and verify child inheritance toggles + save
    fireEvent.click(settingsTab);
    const settingsPanel = screen.getByRole("tabpanel");
    expect(await within(settingsPanel).findByLabelText("Title")).toHaveValue("Chapter 4");
    const inheritCheckboxes = within(settingsPanel).getAllByRole("checkbox", {
      name: /Inherit from parent deck/,
    });
    expect(inheritCheckboxes).toHaveLength(1);
    expect(inheritCheckboxes[0]).toBeChecked();

    fireEvent.change(within(settingsPanel).getByLabelText("Title"), {
      target: { value: "Chapter 4 Revised" },
    });
    fireEvent.click(within(settingsPanel).getByRole("button", { name: "Save settings" }));

    await waitFor(() => {
      expect(updatePayloads).toHaveLength(1);
    });
    expect(updatePayloads[0]).toMatchObject({
      title: "Chapter 4 Revised",
      settings: {
        defaultIncludeComponents: null,
        defaultSkipEarlierItems: null,
      },
    });
  });

  it("covers ReorderControls PUT /children/order & /items/order + aria-live, QuickAddBar Components popover / batch / exact kanji priority / Decks scope / attach, and Settings tab", async () => {
    const childOrderPayloads: string[][] = [];
    const itemOrderPayloads: string[][] = [];
    const addPayloads: Array<Record<string, unknown>> = [];
    const attachPayloads: Array<Record<string, unknown>> = [];
    const createChildPayloads: Array<Record<string, unknown>> = [];
    const updatePayloads: Array<Record<string, unknown>> = [];
    const presentIds = new Set<string>(["k_sakura"]);

    const item1 = makeItem({
      position: 0,
      entry: {
        id: "k_sakura",
        kind: "kanji",
        character: "桜",
        slug: null,
        displayName: "cherry blossom",
        strokeCount: 10,
        jlptLevel: 2,
        positions: [],
        meanings: [{ text: "cherry blossom", isPrimary: true, sortOrder: 0 }],
        readings: [],
      },
    });
    const item2 = makeItem({
      position: 1,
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
        readings: [],
      },
    });

    const childDeckDetail = makeDetail({
      id: "col_ch4",
      title: "Chapter 4",
      parentId: "col_genki",
      depth: 1,
      earlierCollectionCount: 2,
      ancestors: [{ id: "col_genki", title: "Genki I", depth: 0 }],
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
    });

    const rootDeckDetail = makeDetail({
      id: "col_root_edit",
      title: "Root Curriculum",
      parentId: null,
      depth: 0,
      children: [],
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
            globalRole: "curator",
            mustChangePassword: false,
            capabilities: ["lexicon.read", "collections.publish"],
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        if (url.includes("/api/v1/lexicon/entries")) {
          const parsedUrl = new URL(url, "http://localhost");
          const q = parsedUrl.searchParams.get("q") ?? "";
          if (q === "食") {
            // Return radical first and kanji second to verify QuickAddBar exact kanji priority.
            return jsonResponse({
              total: 2,
              items: [
                {
                  kind: "radical",
                  id: "rad_shoku",
                  character: "食",
                  radical: {
                    slug: "eat",
                    japaneseName: "しょく",
                    name: "Eat",
                    kangxiNumber: 184,
                  },
                },
                {
                  kind: "kanji",
                  id: "k_taberu",
                  character: "食",
                  kanji: {
                    id: "k_taberu",
                    character: "食",
                    strokeCount: 9,
                    jlptLevel: 5,
                    resolvedLocale: "en",
                    meanings: [{ text: "eat", isPrimary: true, sortOrder: 0 }],
                    readings: [],
                  },
                },
              ],
            });
          }
          if (q === "火") {
            return jsonResponse({
              total: 1,
              items: [
                {
                  kind: "kanji",
                  id: "k_hi",
                  character: "火",
                  kanji: {
                    id: "k_hi",
                    character: "火",
                    strokeCount: 4,
                    jlptLevel: 5,
                    resolvedLocale: "en",
                    meanings: [{ text: "fire", isPrimary: true, sortOrder: 0 }],
                    readings: [],
                  },
                },
              ],
            });
          }
          if (q === "水") {
            return jsonResponse({
              total: 1,
              items: [
                {
                  kind: "kanji",
                  id: "k_mizu",
                  character: "水",
                  kanji: {
                    id: "k_mizu",
                    character: "水",
                    strokeCount: 4,
                    jlptLevel: 5,
                    resolvedLocale: "en",
                    meanings: [{ text: "water", isPrimary: true, sortOrder: 0 }],
                    readings: [],
                  },
                },
              ],
            });
          }
          if (q === "木") {
            return jsonResponse({
              total: 1,
              items: [
                {
                  kind: "kanji",
                  id: "k_ki",
                  character: "木",
                  kanji: {
                    id: "k_ki",
                    character: "木",
                    strokeCount: 4,
                    jlptLevel: 5,
                    resolvedLocale: "en",
                    meanings: [{ text: "tree", isPrimary: true, sortOrder: 0 }],
                    readings: [],
                  },
                },
              ],
            });
          }
          return jsonResponse({ total: 0, items: [] });
        }
        if (url.includes("/api/v1/collections?") && method === "GET") {
          return jsonResponse({
            items: [
              makeSummary({
                id: "col_owned_attach",
                title: "Grammar Drills",
                owner: { id: "usr_1", username: "hana", displayName: "Hana" },
              }),
              makeSummary({
                id: "col_other_attach",
                title: "Grammar Public",
                owner: { id: "usr_2", username: "ken", displayName: "Ken" },
              }),
            ],
            total: 2,
          });
        }
        if (url.includes("/api/v1/collections/col_ch4/children/order") && method === "PUT") {
          const rawBody =
            input instanceof Request ? await input.clone().text() : String(init?.body ?? "{}");
          const parsed = JSON.parse(rawBody) as { childIds: string[] };
          childOrderPayloads.push(parsed.childIds);
          return jsonResponse(childDeckDetail);
        }
        if (url.includes("/api/v1/collections/col_ch4/items/order") && method === "PUT") {
          const rawBody =
            input instanceof Request ? await input.clone().text() : String(init?.body ?? "{}");
          const parsed = JSON.parse(rawBody) as { entryIds: string[] };
          itemOrderPayloads.push(parsed.entryIds);
          return jsonResponse({ items: [item2, item1], total: 2 });
        }
        if (url.includes("/api/v1/collections/col_ch4/items/presence") && method === "POST") {
          return jsonResponse({ presentIds: [...presentIds], coveredByEarlier: {} });
        }
        if (url.includes("/api/v1/collections/col_ch4/items") && method === "POST") {
          const rawBody =
            input instanceof Request ? await input.clone().text() : String(init?.body ?? "{}");
          const parsed = JSON.parse(rawBody) as {
            entries: Array<{ entryId: string }>;
          };
          addPayloads.push(parsed as unknown as Record<string, unknown>);
          for (const entry of parsed.entries) {
            presentIds.add(entry.entryId);
          }
          return jsonResponse({
            added: parsed.entries.map((e) => ({
              entryId: e.entryId,
              kind: "kanji",
              addedAsComponent: false,
            })),
            addedCount: parsed.entries.length,
            skippedAlreadyPresentCount: 0,
            skippedEarlierCount: 0,
            skippedAlreadyPresent: [],
            skippedCoveredByEarlierItems: [],
          });
        }
        if (url.includes("/api/v1/collections/col_ch4/items") && method === "GET") {
          return jsonResponse({ items: [item1, item2], total: 2 });
        }
        if (url.includes("/api/v1/collections/col_ch4/children/attach") && method === "POST") {
          const rawBody =
            input instanceof Request ? await input.clone().text() : String(init?.body ?? "{}");
          attachPayloads.push(JSON.parse(rawBody) as Record<string, unknown>);
          return jsonResponse(childDeckDetail);
        }
        if (url.includes("/api/v1/collections/col_ch4/children") && method === "POST") {
          const rawBody =
            input instanceof Request ? await input.clone().text() : String(init?.body ?? "{}");
          const parsed = JSON.parse(rawBody) as { title: string };
          createChildPayloads.push(parsed);
          return jsonResponse(
            makeDetail({ id: "col_inline_child", title: parsed.title, parentId: "col_ch4" }),
            201,
          );
        }
        if (url.includes("/api/v1/collections/col_ch4") && method === "PATCH") {
          const rawBody =
            input instanceof Request ? await input.clone().text() : String(init?.body ?? "{}");
          updatePayloads.push(JSON.parse(rawBody) as Record<string, unknown>);
          return jsonResponse(childDeckDetail);
        }
        if (url.includes("/api/v1/collections/col_ch4")) {
          return jsonResponse(childDeckDetail);
        }
        if (url.includes("/api/v1/collections/col_root_edit/items")) {
          return jsonResponse({ items: [], total: 0 });
        }
        if (url.includes("/api/v1/collections/col_root_edit")) {
          return jsonResponse(rootDeckDetail);
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    const { container } = await renderDecksRoutes("/decks/col_ch4/edit");
    await screen.findByRole("heading", { name: "Chapter 4" });

    // 1. ReorderControls Move down on child deck + Move up on second item + aria-live announcement.
    const moveChildDown = await screen.findByRole("button", { name: "Move down: Nature Radicals" });
    fireEvent.click(moveChildDown);
    await waitFor(() => {
      expect(childOrderPayloads).toEqual([["col_child_2", "col_child_1"]]);
    });
    expect(
      container.querySelector('[aria-live="polite"]')?.textContent ||
        screen.getByText("Moved Nature Radicals to position 2 of 2."),
    ).toBeTruthy();

    const moveItemUp = screen.getByRole("button", { name: "Move up: pine" });
    fireEvent.click(moveItemUp);
    await waitFor(() => {
      expect(itemOrderPayloads).toEqual([["k_matsu", "k_sakura"]]);
    });
    expect(screen.getByText("Moved pine to position 1 of 2.")).toBeInTheDocument();

    // 2. QuickAddBar Components menu: toggle mode to recursive & uncheck Skip earlier items.
    fireEvent.click(screen.getByRole("button", { name: /Components:/ }));
    const compPopover = await screen.findByRole("menu", { name: "Component kanji & radicals" });
    fireEvent.click(
      within(compPopover).getByRole("menuitemradio", { name: "All nested components" }),
    );
    fireEvent.click(screen.getByRole("button", { name: /Components: All nested components/ }));
    const reopenedPopover = await screen.findByRole("menu", {
      name: "Component kanji & radicals",
    });
    const skipCheckbox = within(reopenedPopover).getByRole("menuitemcheckbox", {
      name: "Skip entries already in earlier decks",
    });
    expect(skipCheckbox).toHaveAttribute("aria-checked", "true");
    fireEvent.click(skipCheckbox);
    expect(skipCheckbox).toHaveAttribute("aria-checked", "false");

    // 3. Single kanji "食" prioritizes kind="kanji" over kind="radical" on Enter, and sends toggled popover settings.
    const quickInput = screen.getByRole("combobox", {
      name: "Add kanji, radicals, vocabulary, or decks",
    });
    fireEvent.change(quickInput, { target: { value: "食" } });
    expect(await screen.findByText("eat", {}, { timeout: 3000 })).toBeInTheDocument();
    const eatOption = screen.getByText("eat").closest('[role="option"]') as HTMLElement;
    await waitFor(() => expect(eatOption).toHaveAttribute("aria-selected", "true"));
    fireEvent.keyDown(quickInput, { key: "Enter" });
    await waitFor(() => {
      expect(addPayloads).toHaveLength(1);
    });
    expect(addPayloads[0]).toEqual({
      entries: [{ entryId: "k_taberu" }],
      includeComponents: "recursive",
      skipEarlierItems: false,
    });

    // 4. Selecting a row closes the popup.
    fireEvent.change(quickInput, { target: { value: "火" } });
    expect(await screen.findByText("fire", {}, { timeout: 3000 })).toBeInTheDocument();
    expect(container.querySelector(".collection-quick-results")).toBeNull();
    const resultsBox = container.querySelector(".collection-quick-popover") as HTMLElement;
    const fireOption = within(resultsBox).getByRole("option", { name: /fire/ });
    fireEvent.click(fireOption);
    expect(quickInput).toHaveAttribute("aria-expanded", "false");
    await waitFor(() => {
      expect(addPayloads).toContainEqual(
        expect.objectContaining({ entries: [{ entryId: "k_hi" }] }),
      );
    });

    // 5. Multi-kanji "水木": activating "Add 2 matches" sends batch payload containing both IDs.
    fireEvent.change(quickInput, { target: { value: "水木" } });
    const batchOption = await screen.findByRole(
      "option",
      { name: /Add 2 matches/ },
      { timeout: 3000 },
    );
    fireEvent.click(batchOption);
    await waitFor(() => {
      expect(addPayloads).toContainEqual(
        expect.objectContaining({
          entries: [{ entryId: "k_mizu" }, { entryId: "k_ki" }],
        }),
      );
    });

    // 6. Decks scope: Move here, Clone here, and inline deck creation (each closes the popup).
    const scopeGroup = screen.getByRole("group", { name: "Quick-add scope" });
    fireEvent.click(within(scopeGroup).getByRole("button", { name: "Decks" }));
    fireEvent.change(quickInput, { target: { value: "Grammar" } });
    expect(
      await screen.findByRole("option", { name: /Grammar Drills.*Move here/ }, { timeout: 3000 }),
    ).toBeInTheDocument();

    fireEvent.click(screen.getByRole("option", { name: /Move here/ }));
    await waitFor(() => {
      expect(attachPayloads).toContainEqual({
        sourceCollectionId: "col_owned_attach",
        mode: "move",
      });
    });
    expect(quickInput).toHaveAttribute("aria-expanded", "false");
    expect(
      (await screen.findAllByText(/Moved "Grammar Drills" into this deck\./)).length,
    ).toBeGreaterThan(0);
    fireEvent.focus(quickInput);
    await waitFor(() => expect(quickInput).toHaveAttribute("aria-expanded", "true"));

    fireEvent.click(screen.getByRole("option", { name: /Grammar Public.*Clone here/ }));
    await waitFor(() => {
      expect(attachPayloads).toContainEqual({
        sourceCollectionId: "col_other_attach",
        mode: "clone",
      });
    });
    expect(quickInput).toHaveAttribute("aria-expanded", "false");
    expect(
      (await screen.findAllByText(/Cloned "Grammar Public" into this deck\./)).length,
    ).toBeGreaterThan(0);
    fireEvent.focus(quickInput);
    await waitFor(() => expect(quickInput).toHaveAttribute("aria-expanded", "true"));
    await waitFor(() =>
      expect(screen.getByRole("option", { name: /Create deck "Grammar"/ })).not.toHaveAttribute(
        "aria-disabled",
      ),
    );
    fireEvent.click(screen.getByRole("option", { name: /Create deck "Grammar"/ }));
    await waitFor(() => {
      expect(createChildPayloads).toEqual([{ title: "Grammar" }]);
    });

    // 6. Settings tab: uncheck "Inherit from parent deck" for study defaults and save override.
    fireEvent.click(screen.getByRole("tab", { name: "Settings" }));
    const settingsPanel = screen.getByRole("tabpanel");
    const inheritCheckboxes = within(settingsPanel).getAllByRole("checkbox", {
      name: /Inherit from parent deck/,
    });
    expect(inheritCheckboxes).toHaveLength(1);
    fireEvent.click(inheritCheckboxes[0] as HTMLInputElement);
    const skipEarlierCheckbox = within(settingsPanel).getByRole("checkbox", {
      name: /Skip entries already in earlier decks/,
    });
    expect(skipEarlierCheckbox).toBeEnabled();
    fireEvent.click(skipEarlierCheckbox);

    fireEvent.click(within(settingsPanel).getByRole("button", { name: "Save settings" }));
    await waitFor(() => {
      expect(updatePayloads).toHaveLength(1);
    });
    expect(updatePayloads[0]).toMatchObject({
      settings: {
        defaultSkipEarlierItems: false,
      },
    });

    // 7. Root deck Settings tab omits "Inherit from parent deck" and exposes Visibility radio group.
    cleanup();
    await renderDecksRoutes("/decks/col_root_edit/edit");
    fireEvent.click(await screen.findByRole("tab", { name: "Settings" }));
    const rootPanel = screen.getByRole("tabpanel");
    expect(
      within(rootPanel).queryByRole("checkbox", { name: /Inherit from parent deck/ }),
    ).not.toBeInTheDocument();
    expect(within(rootPanel).getByRole("radiogroup", { name: "Visibility" })).toBeInTheDocument();
  });
});

describe("CollectionEditPage accessibility & security", () => {
  beforeEach(() => {
    installCollectionsMatchMediaStub();
  });

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("has no axe violations on Content and Settings tabs; XSS title, description, and item note render as text", async () => {
    const user = userEvent.setup();
    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/collections/col_xss_edit", () =>
        HttpResponse.json(
          makeDetail({
            id: "col_xss_edit",
            title: XSS.title,
            description: apiRichDoc(XSS.description),
          }),
        ),
      ),
      http.get("*/api/v1/collections/col_xss_edit/items", () =>
        HttpResponse.json({
          items: [
            makeItem({
              note: apiRichDoc(XSS.note),
              entry: {
                ...makeItem().entry,
                displayName: XSS.note,
              },
            }),
          ],
          total: 1,
        }),
      ),
    );

    const { container } = await renderDecksRoutes("/decks/col_xss_edit/edit");
    expect(await screen.findByRole("heading", { name: XSS.title })).toBeInTheDocument();
    expect(await screen.findByText((text) => text.includes(XSS.note))).toBeInTheDocument();
    expect(container.querySelector('img[src="x"]')).toBeNull();
    expect(container.querySelector("script")).toBeNull();
    expect(container.querySelector("[onerror]")).toBeNull();
    expect(await axe(container)).toHaveNoViolations();

    await user.click(screen.getByRole("tab", { name: "Settings" }));
    const settingsPanel = await screen.findByRole("tabpanel");
    expect(within(settingsPanel).getByLabelText("Title")).toHaveValue(XSS.title);
    expect(
      await within(settingsPanel).findByRole("textbox", { name: "Description (optional)" }),
    ).toHaveTextContent(XSS.description);
    expect(container.querySelector('img[src="x"]')).toBeNull();
    expect(container.querySelector("script")).toBeNull();
    expect(container.querySelector("[onerror]")).toBeNull();
    expect(await axe(container)).toHaveNoViolations();
  });

  // SortableListItem in web/src/ui/SortableList.tsx sets inline style="--dnd-transition: ..." for dnd-kit.
  it.todo(
    "emits zero inline [style] attributes on CollectionEditPage (SortableListItem sets inline --dnd-transition style)",
  );

  it("fails closed when canEdit=false: withholds edit UI and passes axe", async () => {
    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/collections/col_ro_edit", () =>
        HttpResponse.json(
          makeDetail({
            id: "col_ro_edit",
            title: "Read Only Deck",
            permissions: { ...READ_ONLY_PERMISSIONS },
          }),
        ),
      ),
    );

    const { container } = await renderDecksRoutes("/decks/col_ro_edit/edit");
    expect(
      await screen.findByRole("heading", {
        name: "You do not have permission to perform this action.",
      }),
    ).toBeInTheDocument();
    expect(screen.queryByRole("tab", { name: "Settings" })).not.toBeInTheDocument();
    expect(screen.queryByRole("combobox")).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Save settings" })).not.toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
  });

  it("opens CollectionItemOverlayDialog from QuickAddBar toast action after refetch and navigates via More actions -> Open in Lexicon", async () => {
    let items: ReturnType<typeof makeItem>[] = [makeItem()];
    const hiItem = makeItem({
      position: 1,
      note: null,
      entry: {
        id: "k_hi",
        kind: "kanji",
        character: "火",
        slug: null,
        displayName: "fire",
        strokeCount: 4,
        jlptLevel: 5,
        positions: [],
        meanings: [{ text: "fire", isPrimary: true, sortOrder: 0 }],
        readings: [],
      },
      overlaySummary: {
        hasOverlay: false,
        readingSelectionMode: "all_except_hidden",
        activeReadingCount: 0,
        totalReadingCount: 0,
        activeReadings: [],
        customReadings: [],
        effectiveMeanings: [],
        hasMnemonic: false,
        hasNote: false,
      },
    });

    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/collections", () => HttpResponse.json({ items: [], total: 0 })),
      http.get("*/api/v1/collections/col_toast_edit", () =>
        HttpResponse.json(makeDetail({ id: "col_toast_edit", title: "Toast Deck", children: [] })),
      ),
      http.get("*/api/v1/collections/col_toast_edit/items", () =>
        HttpResponse.json({ items, total: items.length }),
      ),
      http.post("*/api/v1/collections/col_toast_edit/items/presence", () =>
        HttpResponse.json({ presentIds: ["k_sakura"], coveredByEarlier: {} }),
      ),
      http.get("*/api/v1/lexicon/entries", () =>
        HttpResponse.json({
          total: 1,
          items: [
            {
              kind: "kanji",
              id: "k_hi",
              character: "火",
              kanji: {
                id: "k_hi",
                character: "火",
                strokeCount: 4,
                jlptLevel: 5,
                resolvedLocale: "en",
                meanings: [{ text: "fire", isPrimary: true, sortOrder: 0 }],
                readings: [],
              },
            },
          ],
        }),
      ),
      http.post("*/api/v1/collections/col_toast_edit/items", () => {
        items = [makeItem(), hiItem];
        return HttpResponse.json({
          added: [{ entryId: "k_hi", kind: "kanji", addedAsComponent: false }],
          addedCount: 1,
          skippedAlreadyPresentCount: 0,
          skippedEarlierCount: 0,
          skippedAlreadyPresent: [],
          skippedCoveredByEarlierItems: [],
        });
      }),
      http.get("*/api/v1/collections/col_toast_edit/items/k_hi/effective", () =>
        HttpResponse.json({
          applyPersonalOverlays: true,
          courseMeaningMnemonic: "",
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
            entryId: "k_hi",
            kind: "kanji",
            character: "火",
            slug: "",
            displayName: "fire",
            strokeCount: 4,
            jlptLevel: 5,
          },
          hiddenCanonicalMeanings: [],
          hiddenCanonicalReadings: [],
          lockedCategories: [],
          meaningMnemonic: "",
          meaningMnemonicSource: "base",
          meanings: [
            { isPrimary: true, locale: "en", meaning: "fire", sortOrder: 0, source: "base" },
          ],
          personalNote: "",
          readingMnemonic: "",
          readingMnemonicSource: "base",
          readings: [],
        }),
      ),
    );

    await renderDecksRoutes("/decks/col_toast_edit/edit");
    const quickInput = await screen.findByRole("combobox", {
      name: "Add kanji, radicals, vocabulary, or decks",
    });
    fireEvent.change(quickInput, { target: { value: "火" } });
    const fireOption = await screen.findByRole("option", { name: /fire/ }, { timeout: 3000 });
    fireEvent.click(fireOption);

    const toastRegion = await screen.findByRole("region", { name: "Notifications" });
    const quickEditAction = await within(toastRegion).findByRole("button", { name: "Edit card" });
    fireEvent.click(quickEditAction);

    const hiDialog = await screen.findByRole("dialog", { name: "fire" });
    expect(hiDialog).toHaveAttribute("data-mobile-presentation", "sheet");
    expect(within(hiDialog).getByText('Shared defaults in "Toast Deck"')).toBeInTheDocument();
    expect(await axe(hiDialog)).toHaveNoViolations();
    fireEvent.click(within(hiDialog).getByRole("button", { name: "Cancel" }));
    await waitFor(() => {
      expect(screen.queryByRole("dialog", { name: "fire" })).not.toBeInTheDocument();
    });

    fireEvent.click(screen.getByRole("button", { name: "Actions for 桜" }));
    const rowMenu = await screen.findByRole("menu", { name: "Actions for 桜" });
    fireEvent.click(within(rowMenu).getByRole("menuitem", { name: "Open in Lexicon" }));
    await waitFor(() => {
      expect(screen.getByTestId("router-location")).toHaveTextContent(
        "/lexicon/kanji/k_sakura?deck=col_toast_edit",
      );
    });
  });

  it("fails closed on 403 and 401 loading the deck", async () => {
    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/collections/col_403", () => mswApiError(403, "auth.forbidden")),
    );

    const { container } = await renderDecksRoutes("/decks/col_403/edit");
    expect(await screen.findByRole("alert")).toBeInTheDocument();
    expect(screen.queryByRole("tab", { name: "Settings" })).not.toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();

    cleanup();
    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/collections/col_401", () => mswApiError(401, "auth.unauthorized")),
    );
    await renderDecksRoutes("/decks/col_401/edit");
    await waitFor(() => {
      expect(screen.getByTestId("router-location")).toHaveTextContent(/^\/login/);
    });
  });

  it("commits custom meanings with Enter inside CollectionItemOverlayDialog without closing or submitting PUT /overlay, and toggles canonical radical meaning off", async () => {
    const user = userEvent.setup();
    const putOverlayPayloads: Array<Record<string, unknown>> = [];
    const radicalItem = makeItem({
      position: 0,
      note: null,
      entry: {
        id: "rad_hand",
        kind: "radical",
        character: "手",
        slug: "hand",
        displayName: "Hand",
        strokeCount: 4,
        jlptLevel: null,
        positions: [],
        meanings: [{ text: "Hand", isPrimary: true, sortOrder: 0 }],
        readings: [],
      },
      overlaySummary: {
        hasOverlay: false,
        readingSelectionMode: "all_except_hidden",
        activeReadingCount: 0,
        totalReadingCount: 0,
        activeReadings: [],
        customReadings: [],
        effectiveMeanings: [],
        hasMnemonic: false,
        hasNote: false,
      },
    });

    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/collections", () => HttpResponse.json({ items: [], total: 0 })),
      http.get("*/api/v1/collections/col_rad_edit", () =>
        HttpResponse.json(
          makeDetail({
            id: "col_rad_edit",
            title: "Radical Deck",
            children: [],
            effectiveSettings: {
              defaultIncludeComponents: "none",
              defaultSkipEarlierItems: false,
              enabledLocales: ["en"],
              primaryLocale: "en",
            },
          }),
        ),
      ),
      http.get("*/api/v1/collections/col_rad_edit/items", () =>
        HttpResponse.json({ items: [radicalItem], total: 1 }),
      ),
      http.get("*/api/v1/me/overlays/rad_hand", () => HttpResponse.json(null, { status: 404 })),
      http.get("*/api/v1/collections/col_rad_edit/items/rad_hand/effective", () =>
        HttpResponse.json({
          activeLocale: "en",
          enabledLocales: ["en"],
          applyPersonalOverlays: true,
          courseMeaningMnemonic: "",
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
            entryId: "rad_hand",
            kind: "radical",
            character: "手",
            slug: "hand",
            displayName: "Hand",
            strokeCount: 4,
            jlptLevel: null,
            meanings: [{ text: "Hand", isPrimary: true, sortOrder: 0 }],
          },
          hiddenCanonicalMeanings: [],
          hiddenCanonicalReadings: [],
          lockedCategories: [],
          meaningMnemonic: "",
          meaningMnemonicSource: "base",
          meanings: [
            { isPrimary: true, locale: "en", meaning: "Hand", sortOrder: 0, source: "base" },
          ],
          personalNote: "",
          readingMnemonic: "",
          readingMnemonicSource: "base",
          readings: [],
        }),
      ),
      http.put("*/api/v1/collections/col_rad_edit/items/rad_hand/overlay", async ({ request }) => {
        putOverlayPayloads.push((await request.json()) as Record<string, unknown>);
        return HttpResponse.json(radicalItem);
      }),
    );

    await renderDecksRoutes("/decks/col_rad_edit/edit");
    const rowActions = await screen.findByRole("button", { name: "Actions for 手" });
    await user.click(rowActions);
    const menu = await screen.findByRole("menu", { name: "Actions for 手" });
    await user.click(within(menu).getByRole("menuitem", { name: "Edit card overlay…" }));

    const dialog = await screen.findByRole("dialog", { name: "Hand" });
    const meaningsRegion = within(dialog).getByRole("region", { name: "Meanings" });

    // Canonical radical name renders as a toggleable pill in the default locale tab.
    const canonicalPill = within(meaningsRegion).getByRole("button", { name: "Hand" });
    expect(canonicalPill).toHaveAttribute("aria-pressed", "true");
    await user.click(canonicalPill);
    expect(canonicalPill).toHaveAttribute("aria-pressed", "false");

    // Typing a custom meaning and pressing Enter adds the chip without closing dialog or firing PUT /overlay.
    await user.click(within(meaningsRegion).getByRole("button", { name: "Add custom meaning" }));
    const customInput = within(meaningsRegion).getByRole("textbox", { name: "Custom meanings" });
    await user.type(customInput, "rechte Hand{Enter}");

    expect(within(meaningsRegion).getByText("rechte Hand")).toBeInTheDocument();
    expect(screen.getByRole("dialog", { name: "Hand" })).toBeInTheDocument();
    expect(putOverlayPayloads).toHaveLength(0);

    // Explicit Save sends selected_only with empty meaningRules and the custom synonym.
    const footer = dialog.querySelector(".modal-dialog-footer") as HTMLElement;
    await user.click(within(footer).getByRole("button", { name: "Save" }));
    await waitFor(() => expect(putOverlayPayloads).toHaveLength(1));
    expect(putOverlayPayloads[0]).toMatchObject({
      translations: {
        en: {
          meaningSelectionMode: "selected_only",
          meaningRules: [],
          synonyms: ["rechte Hand"],
        },
      },
    });
  });

  it("edits canonical and custom vocab meanings across en and de tabs in a bilingual deck without leaking fallback senses", async () => {
    const user = userEvent.setup();
    const putOverlayPayloads: Array<Record<string, unknown>> = [];
    const vocabItem = makeItem({
      position: 0,
      note: null,
      entry: {
        id: "voc_taberu",
        kind: "vocab",
        character: null,
        slug: null,
        displayName: "to eat",
        strokeCount: null,
        jlptLevel: 5,
        positions: [],
        meanings: [
          { text: "to eat", isPrimary: true, sortOrder: 0 },
          { text: "to consume", isPrimary: false, sortOrder: 1 },
        ],
        readings: [
          {
            type: "vocab",
            reading: "たべる",
            okurigana: "",
            isPrimary: true,
            isJoyo: true,
            sortOrder: 0,
          },
        ],
        vocab: {
          displayForm: "食べる",
          primaryReading: "たべる",
          isCommon: true,
          usuallyKana: false,
          jlptLevel: 5,
          frequencyRank: 120,
          pos: ["v1", "vt"],
          primaryGlosses: ["to eat"],
          kanjiIds: [],
        },
      },
      overlaySummary: {
        hasOverlay: false,
        readingSelectionMode: "all_except_hidden",
        activeReadingCount: 1,
        totalReadingCount: 1,
        activeReadings: [
          {
            readingType: "vocab",
            reading: "たべる",
            okurigana: "",
            isPrimary: true,
            isJoyo: true,
            sortOrder: 0,
            source: "base",
          },
        ],
        customReadings: [],
        effectiveMeanings: [],
        hasMnemonic: false,
        hasNote: false,
      },
    });

    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/collections", () => HttpResponse.json({ items: [], total: 0 })),
      http.get("*/api/v1/collections/col_vocab_bi", () =>
        HttpResponse.json(
          makeDetail({
            id: "col_vocab_bi",
            title: "Bilingual Vocab Deck",
            children: [],
            effectiveSettings: {
              defaultIncludeComponents: "none",
              defaultSkipEarlierItems: false,
              enabledLocales: ["en", "de"],
              primaryLocale: "en",
            },
          }),
        ),
      ),
      http.get("*/api/v1/collections/col_vocab_bi/items", () =>
        HttpResponse.json({ items: [vocabItem], total: 1 }),
      ),
      http.get("*/api/v1/me/overlays/voc_taberu", () => HttpResponse.json(null, { status: 404 })),
      http.get("*/api/v1/collections/col_vocab_bi/items/voc_taberu/effective", () =>
        HttpResponse.json({
          activeLocale: "en",
          enabledLocales: ["en", "de"],
          applyPersonalOverlays: true,
          courseMeaningMnemonic: "",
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
            entryId: "voc_taberu",
            kind: "vocab",
            character: null,
            slug: null,
            displayName: "to eat",
            strokeCount: null,
            jlptLevel: 5,
            meanings: [
              { text: "to eat", isPrimary: true, sortOrder: 0 },
              { text: "to consume", isPrimary: false, sortOrder: 1 },
            ],
          },
          hiddenCanonicalMeanings: [],
          hiddenCanonicalReadings: [],
          lockedCategories: [],
          meaningMnemonic: "",
          meaningMnemonicSource: "base",
          meanings: [
            { isPrimary: true, locale: "en", meaning: "to eat", sortOrder: 0, source: "base" },
            { isPrimary: false, locale: "en", meaning: "to consume", sortOrder: 1, source: "base" },
          ],
          personalNote: "",
          readingMnemonic: "",
          readingMnemonicSource: "base",
          readings: [
            {
              readingType: "vocab",
              reading: "たべる",
              okurigana: "",
              isPrimary: true,
              isJoyo: true,
              sortOrder: 0,
              source: "base",
            },
          ],
        }),
      ),
      http.get("*/api/v1/vocab/voc_taberu", ({ request }) => {
        const reqLocale = new URL(request.url).searchParams.get("locale");
        expect(reqLocale).toBe("de");
        return HttpResponse.json({
          id: "voc_taberu",
          displayForm: "食べる",
          primaryReading: "たべる",
          isCommon: true,
          usuallyKana: false,
          frequencyRank: 120,
          jlptLevel: 5,
          resolvedLocale: "de",
          meaningMnemonic: null,
          readingMnemonic: null,
          usageNote: null,
          forms: [],
          readings: [
            {
              text: "たべる",
              isPrimary: true,
              isCommon: true,
              isSearchOnly: false,
              noKanji: false,
              appliesToForms: [],
              infoTags: [],
              priorityTags: [],
              sortOrder: 0,
            },
          ],
          senses: [
            {
              sortOrder: 0,
              pos: ["v1", "vt"],
              misc: [],
              field: [],
              dialect: [],
              appliesToForms: [],
              appliesToReadings: [],
              resolvedLocale: "de",
              glosses: [{ text: "essen", isExpl: false, sortOrder: 0 }],
              glossesByLocale: { de: [{ text: "essen", isExpl: false, sortOrder: 0 }] },
            },
            {
              sortOrder: 1,
              pos: ["v1", "vt"],
              misc: [],
              field: [],
              dialect: [],
              appliesToForms: [],
              appliesToReadings: [],
              resolvedLocale: "en",
              glosses: [{ text: "to swallow", isExpl: false, sortOrder: 0 }],
              glossesByLocale: { en: [{ text: "to swallow", isExpl: false, sortOrder: 0 }] },
            },
            {
              sortOrder: 2,
              pos: ["v1", "vt"],
              misc: [],
              field: [],
              dialect: [],
              appliesToForms: [],
              appliesToReadings: [],
              resolvedLocale: "de",
              glosses: [{ text: "speisen", isExpl: false, sortOrder: 0 }],
              glossesByLocale: { de: [{ text: "speisen", isExpl: false, sortOrder: 0 }] },
            },
          ],
          kanji: [],
          tags: [],
          translations: {},
          createdAt: "2026-12-21T00:00:00Z",
          updatedAt: "2026-12-21T00:00:00Z",
        });
      }),
      http.put(
        "*/api/v1/collections/col_vocab_bi/items/voc_taberu/overlay",
        async ({ request }) => {
          putOverlayPayloads.push((await request.json()) as Record<string, unknown>);
          return HttpResponse.json(vocabItem);
        },
      ),
    );

    await renderDecksRoutes("/decks/col_vocab_bi/edit");
    const rowActions = await screen.findByRole("button", { name: "Actions for 食べる" });
    await user.click(rowActions);
    const menu = await screen.findByRole("menu", { name: "Actions for 食べる" });
    await user.click(within(menu).getByRole("menuitem", { name: "Edit card overlay…" }));

    const dialog = await screen.findByRole("dialog", { name: "to eat" });
    const enMeaningsRegion = within(dialog).getByRole("region", { name: "Meanings" });

    // Default en tab renders canonical vocab meaning pills and Primary only / All quick buttons.
    expect(within(enMeaningsRegion).getByRole("button", { name: "All" })).toBeInTheDocument();
    expect(
      within(enMeaningsRegion).getByRole("button", { name: "Primary only" }),
    ).toBeInTheDocument();

    const enEatPill = within(enMeaningsRegion).getByRole("button", { name: "to eat" });
    const enConsumePill = within(enMeaningsRegion).getByRole("button", { name: "to consume" });
    expect(enEatPill).toHaveAttribute("aria-pressed", "true");
    expect(enConsumePill).toHaveAttribute("aria-pressed", "true");

    await user.click(enConsumePill);
    expect(enConsumePill).toHaveAttribute("aria-pressed", "false");

    await user.click(within(enMeaningsRegion).getByRole("button", { name: "Add custom meaning" }));
    const enCustomInput = within(enMeaningsRegion).getByRole("textbox", {
      name: "Custom meanings",
    });
    await user.type(enCustomInput, "to dine{Enter}");
    expect(within(enMeaningsRegion).getByText("to dine")).toBeInTheDocument();

    // Switch to German tab: mixed de + en fallback senses render ONLY German canonical glosses.
    const localeTabs = within(dialog).getByRole("radiogroup", { name: "Card language" });
    await user.click(within(localeTabs).getByRole("radio", { name: /German/ }));

    const deMeaningsRegion = await within(dialog).findByRole("region", { name: "Meanings" });
    const deEssenPill = await within(deMeaningsRegion).findByRole("button", { name: "essen" });
    const deSpeisenPill = within(deMeaningsRegion).getByRole("button", { name: "speisen" });
    expect(deEssenPill).toHaveAttribute("aria-pressed", "true");
    expect(deSpeisenPill).toHaveAttribute("aria-pressed", "true");
    expect(
      within(deMeaningsRegion).queryByRole("button", { name: "to swallow" }),
    ).not.toBeInTheDocument();
    expect(within(deMeaningsRegion).queryByText("to swallow")).not.toBeInTheDocument();

    await user.click(deSpeisenPill);
    expect(deSpeisenPill).toHaveAttribute("aria-pressed", "false");

    await user.click(within(deMeaningsRegion).getByRole("button", { name: "Add custom meaning" }));
    const deCustomInput = within(deMeaningsRegion).getByRole("textbox", {
      name: "Custom meanings",
    });
    await user.type(deCustomInput, "futtern{Enter}");
    expect(within(deMeaningsRegion).getByText("futtern")).toBeInTheDocument();

    // Save sends both en and de translations.
    const footer = dialog.querySelector(".modal-dialog-footer") as HTMLElement;
    await user.click(within(footer).getByRole("button", { name: "Save" }));
    await waitFor(() => expect(putOverlayPayloads).toHaveLength(1));
    expect(putOverlayPayloads[0]).toMatchObject({
      translations: {
        en: {
          meaningSelectionMode: "selected_only",
          meaningRules: ["to eat"],
          synonyms: ["to dine"],
        },
        de: {
          meaningSelectionMode: "selected_only",
          meaningRules: ["essen"],
          synonyms: ["futtern"],
        },
      },
    });
  });

  it("ignores global '/' shortcut when focus or target is inside TipTap RichTextEditor", async () => {
    const onQuickSearch = vi.fn();
    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    render(
      <I18nextProvider i18n={i18n}>
        <ShortcutProvider>
          <SlashShortcutProbe onTrigger={onQuickSearch} />
          <RichTextEditor value={null} onChange={vi.fn()} maxRunes={2000} ariaLabel="Description" />
        </ShortcutProvider>
      </I18nextProvider>,
    );

    const editor = await screen.findByRole("textbox", { name: "Description" });
    editor.focus();
    fireEvent.keyDown(editor, { key: "/" });
    expect(onQuickSearch).not.toHaveBeenCalled();

    editor.blur();
    fireEvent.keyDown(window, { key: "/" });
    expect(onQuickSearch).toHaveBeenCalledTimes(1);
  });
});
