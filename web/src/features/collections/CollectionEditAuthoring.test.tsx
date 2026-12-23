import { cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { HttpResponse, http } from "msw";
import { afterEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { setupMswServer } from "../../__tests__/mswServer";
import {
  installCollectionsMatchMediaStub,
  makeDetail,
  makeItem,
  mswAuthHandlers,
  renderDecksRoutes,
} from "./collectionsTestHarness";

const server = setupMswServer();

function installWideViewportMatchMedia(matchesWide: boolean) {
  Object.defineProperty(window, "matchMedia", {
    writable: true,
    configurable: true,
    value: vi.fn((query: string) => ({
      matches: query.includes("74rem") ? matchesWide : false,
      media: query,
      onchange: null,
      addListener: vi.fn(),
      removeListener: vi.fn(),
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      dispatchEvent: vi.fn(() => false),
    })),
  });
}

function makeSeiKanji() {
  return makeItem({
    position: 0,
    entry: {
      id: "k_sei",
      kind: "kanji",
      character: "生",
      slug: null,
      displayName: "life",
      strokeCount: 5,
      jlptLevel: 5,
      positions: [],
      meanings: [{ text: "life", isPrimary: true, sortOrder: 0 }],
      readings: [
        {
          type: "on",
          reading: "セイ",
          okurigana: "",
          isPrimary: true,
          isJoyo: true,
          sortOrder: 0,
        },
        {
          type: "kun",
          reading: "い",
          okurigana: "きる",
          isPrimary: false,
          isJoyo: true,
          sortOrder: 1,
        },
        {
          type: "nanori",
          reading: "いく",
          okurigana: "",
          isPrimary: false,
          isJoyo: false,
          sortOrder: 2,
        },
      ],
    },
    overlaySummary: {
      hasOverlay: false,
      readingSelectionMode: "all_except_hidden",
      activeReadingCount: 2,
      totalReadingCount: 2,
      activeReadings: [
        {
          readingType: "on",
          reading: "セイ",
          okurigana: "",
          isPrimary: true,
          isJoyo: true,
          sortOrder: 0,
          source: "base",
        },
        {
          readingType: "kun",
          reading: "い",
          okurigana: "きる",
          isPrimary: false,
          isJoyo: true,
          sortOrder: 1,
          source: "base",
        },
      ],
      customReadings: [],
      effectiveMeanings: [],
      hasMnemonic: false,
      hasNote: false,
    },
  });
}

function makeVocabItem(
  id: string,
  displayForm: string,
  reading: string,
  gloss: string,
  parentEntryId: string | null,
  kanjiIds: string[],
  position: number,
) {
  return makeItem({
    position,
    parentEntryId,
    parentRole: parentEntryId ? "vocab" : null,
    overlaySummary: {
      hasOverlay: false,
      readingSelectionMode: "all_except_hidden",
      activeReadingCount: 1,
      totalReadingCount: 1,
      activeReadings: [
        {
          readingType: "vocab",
          reading,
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
    entry: {
      id,
      kind: "vocab",
      character: null,
      displayName: gloss,
      strokeCount: null,
      jlptLevel: 5,
      positions: [],
      meanings: [{ text: gloss, isPrimary: true, sortOrder: 0 }],
      readings: [
        {
          type: "vocab",
          reading,
          okurigana: "",
          isPrimary: true,
          isJoyo: true,
          sortOrder: 0,
        },
      ],
      vocab: {
        displayForm,
        primaryReading: reading,
        isCommon: true,
        usuallyKana: false,
        jlptLevel: 5,
        frequencyRank: 120,
        pos: ["n"],
        primaryGlosses: [gloss],
        kanjiIds,
      },
    },
  });
}

describe("CollectionEditPage deck authoring flows", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("opens inline Readings Popover (also via row menu), toggles On/Kun, and switches to Via vocab only (0)", async () => {
    installCollectionsMatchMediaStub();
    const patchPayloads: Array<Record<string, unknown>> = [];
    let currentSei = makeSeiKanji();
    let currentDeckRules: Array<{
      readingType: "on" | "kun" | "nanori";
      reading: string;
      okurigana: string;
    }> = [{ readingType: "nanori", reading: "いく", okurigana: "" }];

    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/collections/col_read", () =>
        HttpResponse.json(makeDetail({ id: "col_read", title: "Readings Deck", children: [] })),
      ),
      http.get("*/api/v1/collections/col_read/items", () =>
        HttpResponse.json({ items: [currentSei], total: 1 }),
      ),
      http.get("*/api/v1/collections/col_read/items/k_sei/effective", () =>
        HttpResponse.json({
          enabledLocales: ["en"],
          primaryLocale: "en",
          activeLocale: "en",
          resolvedMeaningLocale: "en",
          canonicalMeaningMnemonic: "",
          canonicalReadingMnemonic: "",
          deckNote: "",
          deckOverlay: {
            note: "",
            readingSelectionMode: currentSei.overlaySummary.readingSelectionMode,
            readingRules: currentDeckRules,
            customReadings: [],
            translations: {},
          },
          entry: currentSei.entry,
          hiddenCanonicalMeanings: [],
          hiddenCanonicalReadings: [],
          meaningMnemonic: "",
          meaningMnemonicSource: "base",
          meaningMnemonicLocale: "en",
          meanings: currentSei.entry.meanings.map((m) => ({
            isPrimary: m.isPrimary,
            locale: "en",
            meaning: m.text,
            sortOrder: m.sortOrder,
            source: "base",
          })),
          readingMnemonic: "",
          readingMnemonicSource: "base",
          readingMnemonicLocale: "en",
          readings: [],
        }),
      ),
      http.patch("*/api/v1/collections/col_read/items/k_sei/overlay", async ({ request }) => {
        const body = (await request.json()) as {
          readingSelectionMode: "all_except_hidden" | "selected_only";
          readingRules: Array<{
            readingType: "on" | "kun" | "nanori";
            reading: string;
            okurigana: string;
          }>;
        };
        patchPayloads.push(body);
        currentDeckRules = body.readingRules;
        const activeReadings =
          body.readingSelectionMode === "selected_only" &&
          body.readingRules.every((r) => r.readingType === "nanori")
            ? []
            : [
                {
                  readingType: "on" as const,
                  reading: "セイ",
                  okurigana: "",
                  isPrimary: true,
                  isJoyo: true,
                  sortOrder: 0,
                  source: "base" as const,
                },
              ];
        currentSei = {
          ...currentSei,
          overlaySummary: {
            ...currentSei.overlaySummary,
            hasOverlay: true,
            readingSelectionMode: body.readingSelectionMode,
            activeReadingCount: activeReadings.length,
            activeReadings,
          },
        };
        return HttpResponse.json(currentSei);
      }),
    );

    const { container } = await renderDecksRoutes("/decks/col_read/edit");
    const editReadingsBtn = await screen.findByRole("button", {
      name: "Edit active readings for 生",
    });
    fireEvent.click(editReadingsBtn);

    const popover = await screen.findByRole("dialog", { name: "Toggle active kanji readings" });
    expect(await within(popover).findByText("Active readings (2/2)")).toBeInTheDocument();
    expect(
      within(popover).getByText(/Additional nanori or custom readings are preserved/),
    ).toBeInTheDocument();
    expect(await axe(popover)).toHaveNoViolations();

    // Toggle Kun reading off -> PATCH /overlay normalizes to selected_only with remaining On and nanori rules
    fireEvent.click(within(popover).getByRole("button", { name: "い.きる" }));
    await waitFor(() => expect(patchPayloads).toHaveLength(1));
    expect(patchPayloads[0]).toEqual({
      readingSelectionMode: "selected_only",
      readingRules: [
        { readingType: "on", reading: "セイ", okurigana: "" },
        { readingType: "nanori", reading: "いく", okurigana: "" },
      ],
    });

    // Click Via vocab only (0) -> PATCH selected_only preserving nanori rule -> subtle + Readings button
    fireEvent.click(within(popover).getByRole("button", { name: "Via vocab only (0)" }));
    await waitFor(() => expect(patchPayloads).toHaveLength(2));
    expect(patchPayloads[1]).toEqual({
      readingSelectionMode: "selected_only",
      readingRules: [{ readingType: "nanori", reading: "いく", okurigana: "" }],
    });

    fireEvent.click(within(popover).getByRole("button", { name: "Done" }));
    expect(await screen.findByText("Via vocab only")).toBeInTheDocument();
    expect(
      screen.getByRole("button", { name: "Add isolated readings for 生" }),
    ).toBeInTheDocument();
    expect(popover.querySelectorAll("[style]")).toHaveLength(0);
    const listStyles = Array.from(
      container.querySelectorAll(
        '.deck-group-list [style]:not([style*="--dnd-transform"]):not([style*="--dnd-transition"])',
      ),
    ).filter((el) => Boolean(el.getAttribute("style")?.trim()));
    expect(listStyles).toEqual([]);

    // Also reachable from row ⋮ menu
    fireEvent.click(screen.getByRole("button", { name: "Actions for 生" }));
    const menu = await screen.findByRole("menu", { name: "Actions for 生" });
    fireEvent.click(within(menu).getByRole("menuitem", { name: "Edit active readings…" }));
    expect(
      await screen.findByRole("dialog", { name: "Toggle active kanji readings" }),
    ).toBeInTheDocument();
  });

  it("reverts optimistic Readings Popover state immediately when PATCH /overlay fails", async () => {
    installCollectionsMatchMediaStub();
    const seiKanji = makeSeiKanji();
    let rejectPatch!: () => void;
    const patchGate = new Promise<void>((resolve) => {
      rejectPatch = resolve;
    });

    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/collections/col_read_err", () =>
        HttpResponse.json(makeDetail({ id: "col_read_err", title: "Error Deck", children: [] })),
      ),
      http.get("*/api/v1/collections/col_read_err/items", () =>
        HttpResponse.json({ items: [seiKanji], total: 1 }),
      ),
      http.get("*/api/v1/collections/col_read_err/items/k_sei/effective", () =>
        HttpResponse.json({
          enabledLocales: ["en"],
          primaryLocale: "en",
          activeLocale: "en",
          resolvedMeaningLocale: "en",
          canonicalMeaningMnemonic: "",
          canonicalReadingMnemonic: "",
          deckNote: "",
          deckOverlay: {
            note: "",
            readingSelectionMode: "all_except_hidden",
            readingRules: [],
            customReadings: [],
            translations: {},
          },
          entry: seiKanji.entry,
          hiddenCanonicalMeanings: [],
          hiddenCanonicalReadings: [],
          meaningMnemonic: "",
          meaningMnemonicSource: "base",
          meaningMnemonicLocale: "en",
          meanings: seiKanji.entry.meanings.map((m) => ({
            isPrimary: m.isPrimary,
            locale: "en",
            meaning: m.text,
            sortOrder: m.sortOrder,
            source: "base",
          })),
          readingMnemonic: "",
          readingMnemonicSource: "base",
          readingMnemonicLocale: "en",
          readings: [],
        }),
      ),
      http.patch("*/api/v1/collections/col_read_err/items/k_sei/overlay", async () => {
        await patchGate;
        return HttpResponse.json({ code: "internal.error", message: "boom" }, { status: 500 });
      }),
    );

    const { container } = await renderDecksRoutes("/decks/col_read_err/edit");
    fireEvent.click(await screen.findByRole("button", { name: "Edit active readings for 生" }));

    const popover = await screen.findByRole("dialog", { name: "Toggle active kanji readings" });
    const kunBtn = await within(popover).findByRole("button", { name: "い.きる" });
    expect(kunBtn).toHaveAttribute("aria-pressed", "true");

    // Optimistically toggled while PATCH is in flight.
    fireEvent.click(kunBtn);
    expect(within(popover).getByRole("button", { name: "い.きる" })).toHaveAttribute(
      "aria-pressed",
      "false",
    );
    expect(within(popover).getByText("Active readings (1/2)")).toBeInTheDocument();

    // Rejecting PATCH clears optimisticPatch while popover remains open.
    rejectPatch();
    await waitFor(() => {
      expect(within(popover).getByRole("button", { name: "い.きる" })).toHaveAttribute(
        "aria-pressed",
        "true",
      );
      expect(within(popover).getByText("Active readings (2/2)")).toBeInTheDocument();
      expect(container.querySelector(".momiji-alert-banner")).toBeInTheDocument();
    });
  });

  it("attaches standalone vocab under a kanji and detaches attached vocab via the ⋮ row menu", async () => {
    installCollectionsMatchMediaStub();
    const patchCalls: Array<{ entryId: string; body: Record<string, unknown> }> = [];
    const kanji = makeSeiKanji();
    let standalone = makeVocabItem("v_gakusei", "学生", "がくせい", "student", null, ["k_sei"], 1);
    let attached = makeVocabItem("v_sensei", "先生", "せんせい", "teacher", "k_sei", ["k_sei"], 2);

    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/collections/col_attach", () =>
        HttpResponse.json(makeDetail({ id: "col_attach", title: "Attach Deck", children: [] })),
      ),
      http.get("*/api/v1/collections/col_attach/items", () =>
        HttpResponse.json({ items: [kanji, standalone, attached], total: 3 }),
      ),
      http.patch("*/api/v1/collections/col_attach/items/:entryId", async ({ params, request }) => {
        const entryId = String(params.entryId);
        const body = (await request.json()) as { parentEntryId: string | null };
        patchCalls.push({ entryId, body });
        if (entryId === "v_gakusei") {
          standalone = { ...standalone, parentEntryId: body.parentEntryId };
          return HttpResponse.json(standalone);
        }
        attached = { ...attached, parentEntryId: body.parentEntryId };
        return HttpResponse.json(attached);
      }),
    );

    await renderDecksRoutes("/decks/col_attach/edit");
    expect(await screen.findByRole("button", { name: "Actions for 学生" })).toBeInTheDocument();

    // Attach standalone 学生 under 生
    fireEvent.click(screen.getByRole("button", { name: "Actions for 学生" }));
    const studentMenu = await screen.findByRole("menu", { name: "Actions for 学生" });
    fireEvent.click(within(studentMenu).getByRole("menuitem", { name: "Attach under 生" }));
    await waitFor(() => {
      expect(patchCalls).toContainEqual({
        entryId: "v_gakusei",
        body: { parentEntryId: "k_sei" },
      });
    });

    // Attaching auto-expands 生 so attached 先生 is immediately accessible to detach to top-level
    const collapseSei = await screen.findByRole("button", { name: "Collapse 生" });
    expect(collapseSei).toHaveAttribute("aria-expanded", "true");
    const seiSpecimenLink = screen.getByRole("link", { name: "Open 生 in Lexicon" });
    expect(seiSpecimenLink).toHaveAttribute("href", "/lexicon/kanji/k_sei?deck=col_attach");
    expect(collapseSei.contains(seiSpecimenLink)).toBe(false);
    // Clicking the title line collapses and clicking the chevron re-expands without navigating.
    fireEvent.click(screen.getByText("life"));
    expect(screen.getByRole("button", { name: "Expand 生" })).toHaveAttribute(
      "aria-expanded",
      "false",
    );
    fireEvent.click(screen.getByRole("button", { name: "Expand 生" }));
    expect(screen.getByRole("button", { name: "Collapse 生" })).toHaveAttribute(
      "aria-expanded",
      "true",
    );
    fireEvent.click(await screen.findByRole("button", { name: "Actions for 先生" }));
    const teacherMenu = await screen.findByRole("menu", { name: "Actions for 先生" });
    fireEvent.click(within(teacherMenu).getByRole("menuitem", { name: "Detach to top-level" }));
    await waitFor(() => {
      expect(patchCalls).toContainEqual({
        entryId: "v_sensei",
        body: { parentEntryId: null },
      });
    });
  });

  it("opens docked Smart Vocab Picker at >= 74rem with rapid multi-add, learned fallback notice, missing-kanji atomic add, and widen-to-all", async () => {
    installWideViewportMatchMedia(true);
    const addBodies: Array<Record<string, unknown>> = [];
    const requestedScopes: string[] = [];
    const kanji = makeSeiKanji();
    let items = [kanji];

    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/collections/col_dock", () =>
        HttpResponse.json(makeDetail({ id: "col_dock", title: "Dock Deck", children: [] })),
      ),
      http.get("*/api/v1/collections/col_dock/items", () =>
        HttpResponse.json({ items, total: items.length }),
      ),
      http.get("*/api/v1/collections/col_dock/kanji/k_sei/vocab-suggestions", ({ request }) => {
        const url = new URL(request.url);
        const scope = url.searchParams.get("scope") ?? "deck";
        const reading = url.searchParams.get("reading");
        requestedScopes.push(scope);

        if (reading === "い.きる" && scope !== "all") {
          return HttpResponse.json({
            items: [],
            total: 0,
            readingFacets: [
              { readingType: "on", label: "セイ", filterValue: "セイ", count: 2 },
              { readingType: "kun", label: "い.きる", filterValue: "い.きる", count: 1 },
            ],
            scopeMeta: {
              requestedScope: scope,
              effectiveScope: scope === "learned" ? "deck" : scope,
              learnedScopeAvailable: false,
              deckKanjiCount: 1,
              externalLearnedKanjiCount: 0,
            },
          });
        }

        return HttpResponse.json({
          items: [
            {
              entryId: "v_seikatsu",
              displayForm: "生活",
              primaryReading: "せいかつ",
              glosses: ["daily life"],
              pos: ["n", "vs"],
              frequencyRank: 340,
              usuallyKana: false,
              isCommon: true,
              jlptLevel: 4,
              alreadyInDeck: false,
              attachedUnderKanjiId: null,
              coveredByEarlier: null,
              matchedReadings: [{ readingType: "on", label: "セイ", filterValue: "セイ" }],
              missingKanji: [{ entryId: "k_katsu", literal: "活", isLearnedOutsideDeck: false }],
            },
            {
              entryId: "v_nama",
              displayForm: "生",
              primaryReading: "なま",
              glosses: ["raw"],
              pos: ["n"],
              frequencyRank: 900,
              usuallyKana: false,
              isCommon: true,
              jlptLevel: 3,
              alreadyInDeck: false,
              attachedUnderKanjiId: null,
              coveredByEarlier: null,
              matchedReadings: [{ readingType: "kun", label: "なま", filterValue: "なま" }],
              missingKanji: [],
            },
          ],
          total: 2,
          readingFacets: [
            { readingType: "on", label: "セイ", filterValue: "セイ", count: 2 },
            { readingType: "kun", label: "い.きる", filterValue: "い.きる", count: 1 },
          ],
          scopeMeta: {
            requestedScope: scope,
            effectiveScope: scope === "learned" ? "deck" : scope,
            learnedScopeAvailable: false,
            deckKanjiCount: 1,
            externalLearnedKanjiCount: 0,
          },
        });
      }),
      http.post("*/api/v1/collections/col_dock/items", async ({ request }) => {
        const body = (await request.json()) as Record<string, unknown>;
        addBodies.push(body);
        const entries = body.entries as Array<{ entryId: string; parentEntryId?: string | null }>;
        if (entries.some((e) => e.entryId === "v_nama")) {
          items = [kanji, makeVocabItem("v_nama", "生", "なま", "raw", "k_sei", ["k_sei"], 1)];
        }
        return HttpResponse.json({
          added: entries.map((e) => ({
            entryId: e.entryId,
            kind: e.entryId.startsWith("k_") ? "kanji" : "vocab",
            addedAsComponent: false,
          })),
          addedCount: entries.length,
          skippedAlreadyPresentCount: 0,
          skippedEarlierCount: 0,
          skippedAlreadyPresent: [],
          skippedCoveredByEarlierItems: [],
        });
      }),
    );

    const { container } = await renderDecksRoutes("/decks/col_dock/edit");
    fireEvent.click(await screen.findByRole("button", { name: "Vocab" }));

    const dock = await screen.findByRole("complementary", { name: "Add vocab for 生" });
    expect(await within(dock).findByText("daily life")).toBeInTheDocument();
    expect(container.querySelector(".deck-workbench--split")).not.toBeNull();
    expect(dock.querySelectorAll("[style]")).toHaveLength(0);
    const listStyles = Array.from(container.querySelectorAll(".deck-group-list [style]")).filter(
      (el) => Boolean(el.getAttribute("style")?.trim()),
    );
    expect(listStyles).toEqual([]);
    expect(await axe(container)).toHaveNoViolations();

    // Missing kanji warning -> Cancel -> Add word + 活 (atomic payload)
    const dailyLifeRow = within(dock).getByText("daily life").closest("li") as HTMLElement;
    fireEvent.click(within(dailyLifeRow).getByRole("button", { name: "Add" }));
    const warningBox = await within(dailyLifeRow).findByRole("alert");
    expect(warningBox).toHaveTextContent("Uses kanji not yet in this deck: 活");
    fireEvent.click(within(warningBox).getByRole("button", { name: "Cancel" }));
    expect(within(dailyLifeRow).queryByRole("alert")).not.toBeInTheDocument();

    fireEvent.click(within(dailyLifeRow).getByRole("button", { name: "Add" }));
    fireEvent.click(await within(dailyLifeRow).findByRole("button", { name: "Add word + 活" }));
    await waitFor(() => expect(addBodies).toHaveLength(1));
    expect(addBodies[0]).toMatchObject({
      entries: [
        { entryId: "k_katsu", insertBeforeEntryId: "k_sei" },
        { entryId: "v_seikatsu", parentEntryId: "k_sei" },
      ],
    });

    // Rapid add without warning keeps picker open and auto-expands target kanji
    const rawRow = within(dock).getByText("raw").closest("li") as HTMLElement;
    fireEvent.click(within(rawRow).getByRole("button", { name: "Add" }));
    await waitFor(() => expect(addBodies).toHaveLength(2));
    expect(dock).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Collapse 生" })).toHaveAttribute(
      "aria-expanded",
      "true",
    );

    // Learned scope shows pre-SRS fallback notice
    const scopeGroup = within(dock).getByRole("group", { name: "Known kanji scope" });
    fireEvent.click(within(scopeGroup).getByRole("button", { name: "Learned" }));
    expect(
      await within(dock).findByText(/Personal learned-kanji tracking is not available yet/),
    ).toBeInTheDocument();
    expect(requestedScopes).toContain("learned");

    // Empty state on reading filter offers 1-click widen to All
    fireEvent.click(within(dock).getByRole("button", { name: "い.きる" }));
    fireEvent.click(
      await within(dock).findByRole("button", { name: "Show all words for this reading" }),
    );
    await waitFor(() => expect(requestedScopes.at(-1)).toBe("all"));
  });

  it("opens carved modal Smart Vocab Picker below 74rem and passes axe", async () => {
    installWideViewportMatchMedia(false);
    const kanji = makeSeiKanji();

    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/collections/col_modal", () =>
        HttpResponse.json(makeDetail({ id: "col_modal", title: "Modal Deck", children: [] })),
      ),
      http.get("*/api/v1/collections/col_modal/items", () =>
        HttpResponse.json({ items: [kanji], total: 1 }),
      ),
      http.get("*/api/v1/collections/col_modal/kanji/k_sei/vocab-suggestions", () =>
        HttpResponse.json({
          items: [
            {
              entryId: "v_nama",
              displayForm: "生",
              primaryReading: "なま",
              glosses: ["raw"],
              pos: ["n"],
              frequencyRank: 900,
              usuallyKana: false,
              isCommon: true,
              jlptLevel: 3,
              alreadyInDeck: false,
              attachedUnderKanjiId: null,
              coveredByEarlier: null,
              matchedReadings: [],
              missingKanji: [],
            },
          ],
          total: 1,
          readingFacets: [],
          scopeMeta: {
            requestedScope: "deck",
            effectiveScope: "deck",
            learnedScopeAvailable: false,
            deckKanjiCount: 1,
            externalLearnedKanjiCount: 0,
          },
        }),
      ),
    );

    await renderDecksRoutes("/decks/col_modal/edit");
    fireEvent.click(await screen.findByRole("button", { name: "Vocab" }));

    const dialog = await screen.findByRole("dialog", { name: "Add vocab for 生" });
    expect(dialog).toHaveAttribute("data-mobile-presentation", "sheet");
    expect(await within(dialog).findByText("raw")).toBeInTheDocument();
    expect(dialog.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(dialog)).toHaveNoViolations();
  });

  it("renders separate Built from and Vocabulary sub-bands under parent kanji and detaches components to top-level", async () => {
    installCollectionsMatchMediaStub();
    const patchCalls: Array<{ entryId: string; body: Record<string, unknown> }> = [];
    const reorderCalls: string[][] = [];
    const kSea = makeItem({
      position: 0,
      parentEntryId: null,
      parentRole: null,
      entry: {
        id: "k_umi",
        kind: "kanji",
        character: "海",
        slug: null,
        displayName: "sea",
        strokeCount: 9,
        jlptLevel: 4,
        positions: [],
        meanings: [{ text: "sea", isPrimary: true, sortOrder: 0 }],
        readings: [
          {
            type: "on",
            reading: "カイ",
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
            reading: "カイ",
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
    let rWaterLeft = makeItem({
      position: 1,
      parentEntryId: "k_umi",
      parentRole: "component",
      entry: {
        id: "r_sanzui",
        kind: "radical",
        character: "氵",
        slug: "water-left",
        displayName: "Three-dot water",
        strokeCount: 3,
        jlptLevel: null,
        positions: [],
        meanings: [{ text: "Three-dot water", isPrimary: true, sortOrder: 0 }],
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
    const rEveryPart = makeItem({
      position: 2,
      parentEntryId: "k_umi",
      parentRole: "component",
      entry: {
        id: "r_every",
        kind: "radical",
        character: null,
        slug: "every-part",
        displayName: "Every part",
        strokeCount: 6,
        jlptLevel: null,
        positions: [],
        meanings: [{ text: "Every part", isPrimary: true, sortOrder: 0 }],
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
    const vOverseas = makeVocabItem(
      "v_kaigai",
      "海外",
      "かいがい",
      "overseas",
      "k_umi",
      ["k_umi"],
      3,
    );

    let serverOrder = [kSea, rWaterLeft, rEveryPart, vOverseas];

    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/collections/col_nest", () =>
        HttpResponse.json(makeDetail({ id: "col_nest", title: "Nested Deck", children: [] })),
      ),
      http.get("*/api/v1/collections/col_nest/items", () =>
        HttpResponse.json({ items: serverOrder, total: serverOrder.length }),
      ),
      http.patch("*/api/v1/collections/col_nest/items/:entryId", async ({ params, request }) => {
        const entryId = String(params.entryId);
        const body = (await request.json()) as { parentEntryId: string | null };
        patchCalls.push({ entryId, body });
        if (entryId === "r_sanzui") {
          rWaterLeft = {
            ...rWaterLeft,
            parentEntryId: body.parentEntryId,
            parentRole: body.parentEntryId ? "component" : null,
          };
          serverOrder = serverOrder.map((it) => (it.entry.id === "r_sanzui" ? rWaterLeft : it));
          return HttpResponse.json(rWaterLeft);
        }
        return HttpResponse.json(rEveryPart);
      }),
      http.put("*/api/v1/collections/col_nest/items/order", async ({ request }) => {
        const body = (await request.json()) as { entryIds: string[] };
        reorderCalls.push(body.entryIds);
        const byId = new Map(serverOrder.map((it) => [it.entry.id, it]));
        serverOrder = body.entryIds
          .map((id, idx) => {
            const found = byId.get(id);
            return found ? { ...found, position: idx } : null;
          })
          .filter((it): it is NonNullable<typeof it> => it !== null);
        return HttpResponse.json({ total: serverOrder.length });
      }),
    );

    const { container } = await renderDecksRoutes("/decks/col_nest/edit");
    expect(await screen.findByText("2 radicals · 1 kanji · 1 vocab")).toBeInTheDocument();
    expect(screen.getByText("2 components")).toBeInTheDocument();
    expect(screen.getByText("1 vocab")).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "Expand 海" }));
    const panel = document.getElementById("deck-kanji-panel-k_umi") as HTMLElement;
    expect(panel).not.toHaveAttribute("hidden");

    const subbands = panel.querySelectorAll<HTMLElement>(".deck-subband");
    expect(subbands).toHaveLength(2);
    expect(subbands[0]).toHaveAttribute("data-entity", "radical");
    expect(within(subbands[0] as HTMLElement).getByText("Built from")).toBeInTheDocument();
    expect(within(subbands[0] as HTMLElement).getByText("Three-dot water")).toBeInTheDocument();
    expect(within(subbands[0] as HTMLElement).getByText("every-part")).toBeInTheDocument();

    expect(subbands[1]).toHaveAttribute("data-entity", "vocab");
    expect(within(subbands[1] as HTMLElement).getByText("Vocabulary")).toBeInTheDocument();
    expect(within(subbands[1] as HTMLElement).getByText("overseas")).toBeInTheDocument();

    const listStyles = Array.from(
      container.querySelectorAll(
        '.deck-group-list [style]:not([style*="--dnd-transform"]):not([style*="--dnd-transition"])',
      ),
    ).filter((el) => Boolean(el.getAttribute("style")?.trim()));
    expect(listStyles).toEqual([]);
    expect(await axe(container)).toHaveNoViolations();

    // Detach component radical 氵 to top-level via row ⋮ menu -> placed immediately before parent 海
    fireEvent.click(screen.getByRole("button", { name: "Actions for 氵" }));
    const compMenu = await screen.findByRole("menu", { name: "Actions for 氵" });
    fireEvent.click(within(compMenu).getByRole("menuitem", { name: "Detach to top-level" }));
    await waitFor(() => {
      expect(patchCalls).toContainEqual({
        entryId: "r_sanzui",
        body: { parentEntryId: null },
      });
      expect(reorderCalls).toContainEqual(["r_sanzui", "k_umi", "r_every", "v_kaigai"]);
    });
    expect(await screen.findByText("1 component")).toBeInTheDocument();
    const topRadicalRow = container.querySelector('.deck-flat-row[data-entity="radical"]');
    expect(topRadicalRow?.querySelector(".deck-flat-lead .deck-rail-spacer")).not.toBeNull();
  });

  it("renders deck-resolved effectiveDisplayName and effectiveMeanings in rows and reorder labels", async () => {
    installWideViewportMatchMedia(false);
    const overriddenKanji = makeItem({
      position: 0,
      entry: {
        id: "k_life",
        kind: "kanji",
        character: "生",
        slug: null,
        displayName: "canonical life",
        strokeCount: 5,
        jlptLevel: 5,
        positions: [],
        meanings: [{ text: "canonical life", isPrimary: true, sortOrder: 0 }],
        readings: [],
      },
      overlaySummary: {
        hasOverlay: true,
        readingSelectionMode: "all_except_hidden",
        activeReadingCount: 0,
        totalReadingCount: 0,
        activeReadings: [],
        customReadings: [],
        effectiveDisplayName: "Leben",
        effectiveMeanings: ["Leben", "Geburt"],
        hasMnemonic: false,
        hasNote: false,
      },
    });
    const overriddenRadical = makeItem({
      position: 1,
      entry: {
        id: "r_hand",
        kind: "radical",
        character: "又",
        slug: "again",
        displayName: "canonical again",
        strokeCount: 2,
        jlptLevel: null,
        positions: [],
        meanings: [{ text: "canonical again", isPrimary: true, sortOrder: 0 }],
        readings: [],
      },
      overlaySummary: {
        hasOverlay: true,
        readingSelectionMode: "all_except_hidden",
        activeReadingCount: 0,
        totalReadingCount: 0,
        activeReadings: [],
        customReadings: [],
        effectiveDisplayName: "Rechte Hand",
        effectiveMeanings: ["Rechte Hand"],
        hasMnemonic: false,
        hasNote: false,
      },
    });
    const overriddenVocab = makeItem({
      position: 2,
      entry: {
        id: "v_live",
        kind: "vocab",
        character: "生きる",
        slug: null,
        displayName: "canonical to live",
        strokeCount: null,
        jlptLevel: 5,
        positions: [],
        meanings: [{ text: "canonical to live", isPrimary: true, sortOrder: 0 }],
        readings: [],
        vocab: {
          id: "v_live",
          displayForm: "生きる",
          primaryReading: "いきる",
          isCommon: true,
          usuallyKana: false,
          jlptLevel: 5,
          frequencyRank: 10,
          pos: ["v1"],
          primaryGlosses: ["canonical to live"],
          kanjiForms: ["生きる"],
        },
      },
      overlaySummary: {
        hasOverlay: true,
        readingSelectionMode: "all_except_hidden",
        activeReadingCount: 0,
        totalReadingCount: 0,
        activeReadings: [],
        customReadings: [],
        effectiveDisplayName: "am Leben bleiben",
        effectiveMeanings: ["am Leben bleiben", "wohnen"],
        hasMnemonic: false,
        hasNote: false,
      },
    });

    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/collections/col_eff", () =>
        HttpResponse.json(
          makeDetail({
            id: "col_eff",
            title: "Effective Deck",
            itemCount: 3,
            canEdit: true,
            primaryLocale: "de",
            enabledLocales: ["de"],
            effectiveSettings: {
              defaultIncludeComponents: "none",
              defaultSkipEarlierItems: false,
              lockedOverlayCategories: [],
            },
          }),
        ),
      ),
      http.get("*/api/v1/collections/col_eff/items", () =>
        HttpResponse.json({
          items: [overriddenKanji, overriddenRadical, overriddenVocab],
          total: 3,
          resolvedLocale: "de",
        }),
      ),
    );

    await renderDecksRoutes("/decks/col_eff/edit");

    expect(await screen.findByText("Leben")).toBeInTheDocument();
    expect(screen.getByText("Rechte Hand")).toBeInTheDocument();
    expect(screen.getByText("am Leben bleiben; wohnen")).toBeInTheDocument();
    expect(screen.queryByText("canonical life")).not.toBeInTheDocument();
    expect(screen.queryByText("canonical again")).not.toBeInTheDocument();
    expect(screen.queryByText("canonical to live")).not.toBeInTheDocument();

    expect(screen.getByRole("button", { name: "Reorder Leben" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Reorder Rechte Hand" })).toBeInTheDocument();
    expect(
      screen.getByRole("button", { name: "Reorder am Leben bleiben; wohnen" }),
    ).toBeInTheDocument();
  });
});
