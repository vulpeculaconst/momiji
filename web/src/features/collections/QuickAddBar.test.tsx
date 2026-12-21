import type { CollectionDetailDTO, CollectionSummaryDTO } from "@momiji/core/api";
import { act, cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import {
  jsonResponse,
  makeDetail,
  makeSummary,
  renderCollectionsHarness,
} from "./collectionsTestHarness";
import { QuickAddBar } from "./QuickAddBar";

function makeKanjiSearchEntry(id: string, character: string, meaning: string) {
  return {
    kind: "kanji",
    id,
    character,
    kanji: {
      id,
      character,
      strokeCount: 4,
      jlptLevel: 5,
      resolvedLocale: "en",
      meanings: [{ text: meaning, isPrimary: true, sortOrder: 0 }],
      readings: [],
    },
  };
}

function makeRadicalSearchEntry(
  id: string,
  character: string | null,
  name: string,
  japaneseName = "",
) {
  return {
    kind: "radical",
    id,
    character,
    radical: { slug: name.toLowerCase(), japaneseName, name, kangxiNumber: 1 },
  };
}

async function renderQuickAddBar({
  existingEntryIds = [],
  collectionOverrides,
  onQuickEditEntry,
}: {
  existingEntryIds?: string[];
  collectionOverrides?: Partial<CollectionDetailDTO>;
  onQuickEditEntry?: (entryId: string) => void;
} = {}) {
  const makeCollection = (overrides?: Partial<CollectionDetailDTO>) =>
    makeDetail({
      id: "col_quick",
      title: "Quick Deck",
      depth: 0,
      parentId: null,
      children: [],
      earlierCollectionCount: 0,
      ...collectionOverrides,
      ...overrides,
    });
  const detail = makeCollection();
  const buildQuickAdd = (collection: CollectionDetailDTO) => (
    <QuickAddBar
      collection={collection}
      currentUserId="usr_1"
      existingEntryIds={new Set(existingEntryIds)}
      onOpenNewDeckDialog={() => {}}
      onQuickEditEntry={onQuickEditEntry}
    />
  );
  const result = await renderCollectionsHarness(buildQuickAdd(detail));

  return {
    detail,
    ...result,
    rerenderQuickAdd: (overrides?: Partial<CollectionDetailDTO>) => {
      const next = makeCollection(overrides);
      result.rerenderWithHarness(buildQuickAdd(next));
    },
  };
}

function stubQuickAddFetch({
  entriesByQuery = {},
  presentIds = new Set<string>(),
  coveredByEarlier = {},
  decks = [],
  addDelay,
  attachDelay,
  createDelay,
  entriesDelay,
  entriesError = false,
  decksError = false,
  extraComponentAdded,
  skipDirectEntries = false,
}: {
  entriesByQuery?: Record<string, unknown[]>;
  presentIds?: Set<string>;
  coveredByEarlier?: Record<string, { title: string; depth: number }>;
  decks?: CollectionSummaryDTO[];
  addDelay?: () => Promise<void>;
  attachDelay?: () => Promise<void>;
  createDelay?: () => Promise<void>;
  entriesDelay?: () => Promise<void>;
  entriesError?: boolean;
  decksError?: boolean;
  extraComponentAdded?: Array<{ entryId: string; kind: "kanji" | "radical" }>;
  skipDirectEntries?: boolean;
}) {
  const addCalls: Array<Record<string, unknown>> = [];
  const attachCalls: Array<Record<string, unknown>> = [];
  const createChildCalls: Array<Record<string, unknown>> = [];
  const entriesCalls: string[] = [];

  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
      const method = init?.method ?? (input instanceof Request ? input.method : "GET");
      const readBody = async () => {
        const rawBody =
          input instanceof Request ? await input.clone().text() : String(init?.body ?? "{}");
        return JSON.parse(rawBody) as Record<string, unknown>;
      };

      if (url.includes("/api/v1/lexicon/entries")) {
        if (entriesError) {
          return jsonResponse({ code: "internal_error", message: "Search failed" }, 500);
        }
        const parsedUrl = new URL(url, "http://localhost");
        const q = parsedUrl.searchParams.get("q") ?? "";
        entriesCalls.push(q);
        if (entriesDelay) {
          await entriesDelay();
        }
        const kind = parsedUrl.searchParams.get("kind");
        const allItems = entriesByQuery[q] ?? [];
        const items = kind
          ? allItems.filter((item) => (item as { kind?: string }).kind === kind)
          : allItems;
        return jsonResponse({ items, total: items.length });
      }
      if (url.includes("/api/v1/collections?") && method === "GET") {
        if (decksError) {
          return jsonResponse({ code: "internal_error", message: "Search failed" }, 500);
        }
        const q = new URL(url, "http://localhost").searchParams.get("q") ?? "";
        const filtered = q
          ? decks.filter((deck) => deck.title.toLowerCase().includes(q.toLowerCase()))
          : decks;
        return jsonResponse({ items: filtered, total: filtered.length });
      }
      if (url.includes("/api/v1/collections/col_quick/items/presence") && method === "POST") {
        return jsonResponse({ presentIds: [...presentIds], coveredByEarlier });
      }
      if (url.includes("/api/v1/collections/col_quick/items") && method === "POST") {
        const body = await readBody();
        addCalls.push(body);
        const entries = (body.entries ?? []) as Array<{ entryId: string }>;
        if (addDelay) {
          await addDelay();
        }
        for (const entry of entries) {
          presentIds.add(entry.entryId);
        }
        const componentEntries = (extraComponentAdded ?? []).map((comp) => ({
          entryId: comp.entryId,
          kind: comp.kind,
          addedAsComponent: true,
        }));
        const directEntries = skipDirectEntries
          ? []
          : entries.map((entry) => ({
              entryId: entry.entryId,
              kind: "kanji",
              addedAsComponent: false,
            }));
        const skippedAlreadyPresent = skipDirectEntries
          ? entries.map((entry) => ({ entryId: entry.entryId, kind: "kanji" }))
          : [];
        return jsonResponse({
          added: [...directEntries, ...componentEntries],
          addedCount: directEntries.length + componentEntries.length,
          skippedAlreadyPresentCount: skippedAlreadyPresent.length,
          skippedEarlierCount: 0,
          skippedAlreadyPresent,
          skippedCoveredByEarlierItems: [],
        });
      }
      if (url.includes("/api/v1/collections/col_quick/children/attach") && method === "POST") {
        const body = await readBody();
        attachCalls.push(body);
        if (attachDelay) {
          await attachDelay();
        }
        return jsonResponse(makeDetail({ id: "col_quick", title: "Quick Deck" }));
      }
      if (url.includes("/api/v1/collections/col_quick/children") && method === "POST") {
        const body = await readBody();
        createChildCalls.push(body);
        if (createDelay) {
          await createDelay();
        }
        return jsonResponse(makeDetail({ id: "col_inline", title: String(body.title ?? "") }), 201);
      }
      return jsonResponse({ code: "not_found", message: "Not found" }, 404);
    }),
  );

  return { addCalls, attachCalls, createChildCalls, entriesCalls, presentIds };
}

describe("QuickAddBar Combobox integration", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  it("renders an anchored Combobox popup with hover sync, pointerdown focus retention, outside dismissal, two-stage Escape, badges, and concise status", async () => {
    stubQuickAddFetch({
      entriesByQuery: {
        食: [
          makeRadicalSearchEntry("rad_shoku", "食", "Food", "しょく"),
          makeRadicalSearchEntry("rad_no_char", null, "Bottom-water", ""),
          makeKanjiSearchEntry("k_taberu", "食", "eat"),
        ],
        火: [makeKanjiSearchEntry("k_hi", "火", "fire")],
      },
      coveredByEarlier: { k_taberu: { title: "Earlier Deck", depth: 0 } },
    });
    const { container } = await renderQuickAddBar();
    const input = screen.getByRole("combobox", {
      name: "Add kanji, radicals, vocabulary, or decks",
    });
    const panel = container.querySelector(".collection-quick-popover") as HTMLElement;
    expect(container.querySelector(".collection-quick-results")).toBeNull();
    expect(panel).toHaveAttribute("hidden");

    input.focus();
    fireEvent.change(input, { target: { value: "食" } });
    expect(input).toHaveAttribute("aria-expanded", "true");
    expect(panel).not.toHaveAttribute("hidden");
    const listbox = screen.getByRole("listbox", { name: "Quick-add results" });
    expect(within(listbox).queryAllByRole("button")).toHaveLength(0);

    await waitFor(
      () => expect(within(listbox).getByRole("option", { name: /Food/ })).toBeInTheDocument(),
      { timeout: 3000 },
    );
    const kanjiOption = within(listbox).getByRole("option", { name: /\beat\b/ });
    const radicalOption = within(listbox).getByRole("option", { name: /Food/ });
    expect(kanjiOption.querySelector(".entry-row")).toHaveAttribute("data-entity", "kanji");
    expect(within(kanjiOption).getByRole("img", { name: "Kanji" })).toBeInTheDocument();
    expect(radicalOption.querySelector(".entry-row")).toHaveAttribute("data-entity", "radical");
    expect(within(radicalOption).getByRole("img", { name: "Radical" })).toBeInTheDocument();
    const glyphlessRadicalOption = within(listbox).getByRole("option", { name: /Bottom-water/ });
    expect(glyphlessRadicalOption.querySelector(".entity-specimen-mark")).not.toBeNull();
    expect(glyphlessRadicalOption.querySelector(".collection-radical-slug")).toHaveTextContent(
      "bottom-water",
    );
    expect(within(listbox).getAllByRole("option")[0]).toBe(kanjiOption);
    await waitFor(() =>
      expect(within(kanjiOption).getByText("In Earlier Deck")).toBeInTheDocument(),
    );
    await waitFor(() => expect(kanjiOption).toHaveAttribute("data-active", "true"));
    expect(input).toHaveAttribute("aria-activedescendant", kanjiOption.id);
    expect(kanjiOption).toHaveAttribute("aria-selected", "true");
    await waitFor(() => expect(screen.getByRole("status")).toHaveTextContent("3 results"));

    fireEvent(
      radicalOption,
      new MouseEvent("pointermove", {
        bubbles: true,
        cancelable: true,
        clientX: 10,
        clientY: 20,
      }),
    );
    expect(radicalOption).toHaveAttribute("data-active", "true");
    expect(radicalOption).toHaveAttribute("aria-selected", "true");
    expect(kanjiOption).not.toHaveAttribute("data-active");
    expect(input).toHaveAttribute("aria-activedescendant", radicalOption.id);

    expect(fireEvent.pointerDown(radicalOption)).toBe(false);

    fireEvent.change(input, { target: { value: "火" } });
    const fireOption = await screen.findByRole("option", { name: /fire/ }, { timeout: 3000 });
    expect(fireOption).toBeInTheDocument();
    await waitFor(() => expect(screen.getByRole("status")).toHaveTextContent("1 result"));

    fireEvent.pointerDown(screen.getByRole("button", { name: "New deck" }));
    expect(input).toHaveAttribute("aria-expanded", "false");
    expect(input).toHaveValue("火");
    expect(panel).toHaveAttribute("hidden");
    fireEvent.focus(input);
    expect(input).toHaveAttribute("aria-expanded", "true");

    fireEvent.keyDown(input, { key: "Escape" });
    expect(input).toHaveAttribute("aria-expanded", "false");
    expect(input).toHaveValue("火");
    fireEvent.keyDown(input, { key: "Escape" });
    expect(input).toHaveValue("");
    expect(input).toHaveAttribute("aria-expanded", "false");
  });

  it("closes after batch add, exposes batch add first without redundant Add pills, and keeps pending guards when reopened", async () => {
    let resolveAdd: () => void = () => {};
    const addGate = new Promise<void>((resolve) => {
      resolveAdd = resolve;
    });
    const { addCalls, createChildCalls, presentIds } = stubQuickAddFetch({
      entriesByQuery: {
        水: [makeKanjiSearchEntry("k_mizu", "水", "water")],
        木: [makeKanjiSearchEntry("k_ki", "木", "tree")],
        火: [makeKanjiSearchEntry("k_hi", "火", "fire")],
      },
      presentIds: new Set(["k_hi"]),
      addDelay: () => addGate,
    });
    await renderQuickAddBar();
    const input = screen.getByRole("combobox", {
      name: "Add kanji, radicals, vocabulary, or decks",
    });
    input.focus();
    fireEvent.change(input, { target: { value: "水木" } });

    const batchOption = await screen.findByRole(
      "option",
      { name: /Add 2 matches/ },
      { timeout: 3000 },
    );
    const listbox = screen.getByRole("listbox", { name: "Quick-add results" });
    await waitFor(
      () => expect(within(listbox).getByRole("option", { name: /water/ })).toBeInTheDocument(),
      { timeout: 3000 },
    );
    const waterOption = within(listbox).getByRole("option", { name: /water/ });
    expect(within(listbox).getAllByRole("option")[0]).toBe(batchOption);
    expect(batchOption.querySelector(".entry-row")).not.toHaveAttribute("data-entity");
    expect(batchOption.querySelector(".entity-stamp")).toBeNull();
    expect(within(waterOption).queryByText("Add")).not.toBeInTheDocument();
    expect(waterOption.querySelector(".collection-quick-pill")).toBeNull();
    await waitFor(() => expect(batchOption).toHaveAttribute("aria-selected", "true"));
    expect(input).toHaveAttribute("aria-activedescendant", batchOption.id);
    await waitFor(() => expect(screen.getByRole("status")).toHaveTextContent("2 results"));

    expect(fireEvent.pointerDown(batchOption)).toBe(false);
    fireEvent.click(batchOption);
    expect(input).toHaveAttribute("aria-expanded", "false");
    await waitFor(() => expect(addCalls).toHaveLength(1));

    fireEvent.focus(input);
    expect(input).toHaveAttribute("aria-expanded", "true");
    await waitFor(() => expect(batchOption).toHaveAttribute("aria-disabled", "true"));
    expect(batchOption).toHaveAttribute("aria-busy", "true");
    expect(batchOption.querySelector(".collection-quick-spinner")).not.toBeNull();
    const pendingWaterOption = within(listbox).getByRole("option", { name: /water/ });
    expect(pendingWaterOption).toHaveAttribute("aria-disabled", "true");
    expect(pendingWaterOption.querySelector(".collection-quick-spinner")).not.toBeNull();
    const pendingCreateOption = within(listbox).getByRole("option", {
      name: /Create deck "水木"/,
    });
    await waitFor(() => expect(pendingCreateOption).toHaveAttribute("aria-disabled", "true"));
    expect(input).not.toHaveAttribute("aria-activedescendant");
    expect(pendingCreateOption).not.toHaveAttribute("data-active");
    fireEvent.keyDown(input, { key: "Enter" });
    expect(addCalls).toHaveLength(1);
    expect(createChildCalls).toHaveLength(0);
    expect(fireEvent.pointerDown(batchOption)).toBe(false);
    fireEvent.click(batchOption);
    expect(addCalls).toHaveLength(1);

    await act(async () => {
      resolveAdd();
    });
    await waitFor(() => expect(input).toHaveAttribute("aria-expanded", "false"));
    expect(presentIds.has("k_mizu")).toBe(true);
    expect(presentIds.has("k_ki")).toBe(true);
    expect(input).toHaveValue("水木");

    fireEvent.change(input, { target: { value: "火" } });
    const fireOption = await screen.findByRole("option", { name: /fire/ }, { timeout: 3000 });
    await waitFor(() =>
      expect(within(listbox).getByRole("option", { name: /fire/ })).toHaveAttribute(
        "aria-disabled",
        "true",
      ),
    );
    expect(fireOption).toHaveTextContent("In deck");
    expect(within(fireOption).queryByText("Add")).not.toBeInTheDocument();
    const createFireOption = await screen.findByRole(
      "option",
      { name: /Create deck "火"/ },
      { timeout: 3000 },
    );
    await waitFor(() => expect(createFireOption).toHaveAttribute("data-active", "true"));
    expect(input).toHaveAttribute("aria-activedescendant", createFireOption.id);
  });

  it("keeps an active query open across scope switching and makes deck Move/Clone and create-deck options keyboard reachable", async () => {
    const { attachCalls, createChildCalls } = stubQuickAddFetch({
      entriesByQuery: { 水: [makeKanjiSearchEntry("k_mizu", "水", "water")] },
      decks: [
        makeSummary({
          id: "col_owned",
          title: "Grammar Drills",
          owner: { id: "usr_1", username: "hana", displayName: "Hana" },
        }),
        makeSummary({
          id: "col_other",
          title: "Grammar Public",
          owner: { id: "usr_2", username: "ken", displayName: "Ken" },
        }),
        makeSummary({
          id: "col_water",
          title: "水 Deck",
          owner: { id: "usr_1", username: "hana", displayName: "Hana" },
        }),
      ],
    });
    await renderQuickAddBar();
    const input = screen.getByRole("combobox", {
      name: "Add kanji, radicals, vocabulary, or decks",
    });
    input.focus();
    fireEvent.change(input, { target: { value: "水" } });
    await screen.findByRole("option", { name: /water/ }, { timeout: 3000 });

    const scopeGroup = screen.getByRole("group", { name: "Quick-add scope" });
    const decksScope = within(scopeGroup).getByRole("button", { name: "Decks" });
    fireEvent.pointerDown(decksScope);
    decksScope.focus();
    expect(input).toHaveAttribute("aria-expanded", "false");
    expect(input).toHaveValue("水");
    expect(document.activeElement).toBe(decksScope);

    fireEvent.click(decksScope);
    expect(input).toHaveAttribute("aria-expanded", "true");
    expect(document.activeElement).toBe(input);
    await waitFor(() =>
      expect(screen.queryByRole("option", { name: /water/ })).not.toBeInTheDocument(),
    );
    await screen.findByRole("option", { name: /水 Deck.*Clone here/ }, { timeout: 3000 });

    fireEvent.change(input, { target: { value: "Grammar" } });
    const moveOption = await screen.findByRole(
      "option",
      { name: /Grammar Drills.*Move here/ },
      { timeout: 3000 },
    );
    expect(moveOption.querySelector(".entry-row")).not.toHaveAttribute("data-entity");
    expect(moveOption.querySelector(".entity-stamp")).toBeNull();
    await waitFor(() => expect(moveOption).toHaveAttribute("data-active", "true"));
    expect(input).toHaveAttribute("aria-activedescendant", moveOption.id);
    fireEvent.keyDown(input, { key: "Enter" });
    await waitFor(() =>
      expect(attachCalls).toContainEqual({
        sourceCollectionId: "col_owned",
        mode: "move",
      }),
    );
    expect(input).toHaveAttribute("aria-expanded", "false");
    expect(
      (await screen.findAllByText(/Moved "Grammar Drills" into this deck\./)).length,
    ).toBeGreaterThanOrEqual(1);

    fireEvent.focus(input);
    await waitFor(() => expect(input).toHaveAttribute("aria-expanded", "true"));
    await waitFor(() =>
      expect(
        screen.getByRole("option", { name: /Grammar Drills.*Clone here/ }),
      ).not.toHaveAttribute("aria-disabled"),
    );
    expect(input).toHaveAttribute(
      "aria-activedescendant",
      screen.getByRole("option", { name: /Grammar Drills.*Move here/ }).id,
    );
    fireEvent.keyDown(input, { key: "ArrowDown" });
    const ownedCloneOption = screen.getByRole("option", {
      name: /Grammar Drills.*Clone here/,
    });
    expect(input).toHaveAttribute("aria-activedescendant", ownedCloneOption.id);
    fireEvent.keyDown(input, { key: "Enter" });
    await waitFor(() =>
      expect(attachCalls).toContainEqual({
        sourceCollectionId: "col_owned",
        mode: "clone",
      }),
    );
    expect(input).toHaveAttribute("aria-expanded", "false");
    expect(
      (await screen.findAllByText(/Cloned "Grammar Drills" into this deck\./)).length,
    ).toBeGreaterThanOrEqual(1);

    fireEvent.focus(input);
    await waitFor(() => expect(input).toHaveAttribute("aria-expanded", "true"));
    await waitFor(() =>
      expect(screen.getByRole("option", { name: /Create deck "Grammar"/ })).not.toHaveAttribute(
        "aria-disabled",
      ),
    );
    fireEvent.keyDown(input, { key: "ArrowUp" });
    const createOption = screen.getByRole("option", { name: /Create deck "Grammar"/ });
    expect(input).toHaveAttribute("aria-activedescendant", createOption.id);
    fireEvent.keyDown(input, { key: "Enter" });
    await waitFor(() => expect(createChildCalls).toEqual([{ title: "Grammar" }]));
    expect(input).toHaveAttribute("aria-expanded", "false");
    await waitFor(() => expect(input).toHaveValue(""));
  });

  it("shows a visible loading indicator during debounce/fetch and delays the no-match empty state", async () => {
    let resolveEntries: () => void = () => {};
    const entriesGate = new Promise<void>((resolve) => {
      resolveEntries = resolve;
    });
    const { entriesCalls } = stubQuickAddFetch({
      entriesByQuery: {},
      decks: [],
      entriesDelay: () => entriesGate,
    });
    const { container } = await renderQuickAddBar();
    const input = screen.getByRole("combobox", {
      name: "Add kanji, radicals, vocabulary, or decks",
    });
    fireEvent.change(input, { target: { value: "火" } });

    expect(screen.getByRole("status")).toHaveAttribute("aria-live", "polite");
    expect(screen.getByRole("status")).toHaveTextContent("Searching…");
    expect(input).toHaveAttribute("aria-expanded", "true");
    const listbox = screen.getByRole("listbox", { name: "Quick-add results" });
    const popover = container.querySelector(".collection-quick-popover") as HTMLElement;
    const initialLoading = container.querySelector(".collection-quick-loading") as HTMLElement;
    expect(initialLoading).toBeInTheDocument();
    expect(listbox.contains(initialLoading)).toBe(false);
    expect(popover.contains(initialLoading)).toBe(true);
    expect(within(initialLoading).getByText("Searching…")).toBeInTheDocument();
    expect(initialLoading.querySelector(".collection-quick-spinner")).not.toBeNull();
    expect(container.querySelector(".momiji-combobox-empty")).toBeNull();

    await waitFor(() => expect(entriesCalls).toContain("火"), { timeout: 3000 });
    expect(container.querySelector(".collection-quick-loading")).not.toBeNull();
    expect(container.querySelector(".momiji-combobox-empty")).toBeNull();
    expect(
      within(listbox).queryByText("No matching kanji, radicals, vocabulary, or decks found."),
    ).not.toBeInTheDocument();

    await act(async () => {
      resolveEntries();
    });
    await waitFor(
      () =>
        expect(screen.getByRole("status")).toHaveTextContent(
          "No matching kanji, radicals, vocabulary, or decks found.",
        ),
      { timeout: 3000 },
    );
    expect(container.querySelector(".collection-quick-loading")).toBeNull();
    const emptyState = within(popover).getByText(
      "No matching kanji, radicals, vocabulary, or decks found.",
    );
    expect(emptyState).toHaveClass("momiji-combobox-empty");
    expect(listbox.contains(emptyState)).toBe(false);
    expect(popover.contains(emptyState)).toBe(true);
    expect(within(listbox).getByRole("option", { name: /Create deck "火"/ })).toBeInTheDocument();
  });

  it("hides the Decks scope at max nesting depth and falls back to All from an existing Decks scope", async () => {
    stubQuickAddFetch({
      entriesByQuery: { 水: [makeKanjiSearchEntry("k_mizu", "水", "water")] },
      decks: [],
    });
    const { rerenderQuickAdd } = await renderQuickAddBar({
      collectionOverrides: { depth: 1 },
    });
    const input = screen.getByRole("combobox", {
      name: "Add kanji, radicals, vocabulary, or decks",
    });
    fireEvent.change(input, { target: { value: "水" } });
    await screen.findByRole("option", { name: /water/ }, { timeout: 3000 });

    const scopeGroup = screen.getByRole("group", { name: "Quick-add scope" });
    fireEvent.click(within(scopeGroup).getByRole("button", { name: "Decks" }));
    await waitFor(() =>
      expect(screen.queryByRole("option", { name: /water/ })).not.toBeInTheDocument(),
    );

    rerenderQuickAdd({ depth: 5 });
    expect(within(scopeGroup).queryByRole("button", { name: "Decks" })).not.toBeInTheDocument();
    expect(
      await screen.findByRole("option", { name: /water/ }, { timeout: 3000 }),
    ).toBeInTheDocument();
    expect(
      screen.queryByText("No matching kanji, radicals, vocabulary, or decks found."),
    ).not.toBeInTheDocument();
  });

  it("keeps deck results scoped out of Kanji and Radical scopes with the same query", async () => {
    stubQuickAddFetch({
      entriesByQuery: {
        水: [
          makeKanjiSearchEntry("k_mizu", "水", "water"),
          makeRadicalSearchEntry("rad_mizu", "水", "Water Radical", "すい"),
        ],
      },
      decks: [
        makeSummary({
          id: "col_water",
          title: "水 Deck",
          owner: { id: "usr_1", username: "hana", displayName: "Hana" },
        }),
      ],
    });
    await renderQuickAddBar();
    const input = screen.getByRole("combobox", {
      name: "Add kanji, radicals, vocabulary, or decks",
    });
    input.focus();
    fireEvent.change(input, { target: { value: "水" } });
    await screen.findByRole("option", { name: /water/ }, { timeout: 3000 });
    expect(
      await screen.findByRole("option", { name: /水 Deck.*Move here/ }, { timeout: 3000 }),
    ).toBeInTheDocument();
    expect(screen.getByRole("group", { name: "Matching decks" })).toBeInTheDocument();
    await waitFor(() => expect(screen.getByRole("status")).toHaveTextContent("3 results"));

    const scopeGroup = screen.getByRole("group", { name: "Quick-add scope" });
    fireEvent.click(within(scopeGroup).getByRole("button", { name: "Kanji" }));
    await waitFor(() => expect(screen.getByRole("status")).toHaveTextContent("1 result"));
    expect(screen.queryByRole("group", { name: "Matching decks" })).not.toBeInTheDocument();
    expect(screen.queryByRole("option", { name: /Move here/ })).not.toBeInTheDocument();
    expect(screen.queryByRole("option", { name: /Clone here/ })).not.toBeInTheDocument();
    expect(screen.queryByRole("option", { name: /Water Radical/ })).not.toBeInTheDocument();
    expect(screen.getByRole("option", { name: /water/ })).toBeInTheDocument();

    fireEvent.click(within(scopeGroup).getByRole("button", { name: "Radicals" }));
    await waitFor(() => expect(screen.getByRole("status")).toHaveTextContent("1 result"));
    expect(screen.queryByRole("group", { name: "Matching decks" })).not.toBeInTheDocument();
    expect(screen.queryByRole("option", { name: /Move here/ })).not.toBeInTheDocument();
    expect(screen.queryByRole("option", { name: /Clone here/ })).not.toBeInTheDocument();
    expect(screen.queryByRole("option", { name: /water/ })).not.toBeInTheDocument();
    expect(screen.getByRole("option", { name: /Water Radical/ })).toBeInTheDocument();
  });

  it("reports entry and deck search errors instead of no-match or result-count messaging", async () => {
    stubQuickAddFetch({ entriesError: true, decksError: true });
    await renderQuickAddBar();
    const input = screen.getByRole("combobox", {
      name: "Add kanji, radicals, vocabulary, or decks",
    });
    fireEvent.change(input, { target: { value: "火" } });
    await waitFor(
      () => expect(document.querySelector(".momiji-alert-banner")).toHaveAttribute("role", "alert"),
      { timeout: 3000 },
    );
    expect(
      screen.queryByText("No matching kanji, radicals, vocabulary, or decks found."),
    ).not.toBeInTheDocument();
    expect(document.querySelector(".momiji-combobox-empty")).toBeNull();
    expect(document.querySelector(".collection-quick-loading")).toBeNull();
    expect(screen.getByRole("status")).not.toHaveTextContent(/No matching|result/);

    cleanup();
    stubQuickAddFetch({
      entriesByQuery: { 水: [makeKanjiSearchEntry("k_mizu", "水", "water")] },
      decksError: true,
    });
    await renderQuickAddBar();
    const secondInput = screen.getByRole("combobox", {
      name: "Add kanji, radicals, vocabulary, or decks",
    });
    fireEvent.change(secondInput, { target: { value: "水" } });
    expect(
      await screen.findByRole("option", { name: /water/ }, { timeout: 3000 }),
    ).toBeInTheDocument();
    await waitFor(
      () => expect(document.querySelector(".momiji-alert-banner")).toHaveAttribute("role", "alert"),
      { timeout: 3000 },
    );
    await waitFor(() =>
      expect(screen.getByRole("status")).not.toHaveTextContent(/No matching|result/),
    );
    expect(document.querySelector(".momiji-combobox-empty")).toBeNull();
  });

  it("hides stale results and create-deck actions while raw input is debouncing", async () => {
    const { addCalls, createChildCalls } = stubQuickAddFetch({
      entriesByQuery: {
        水: [makeKanjiSearchEntry("k_mizu", "水", "water")],
        木: [makeKanjiSearchEntry("k_ki", "木", "tree")],
      },
    });
    await renderQuickAddBar();
    // Loading is visible and Empty is absent during the stale debounce window.
    const input = screen.getByRole("combobox", {
      name: "Add kanji, radicals, vocabulary, or decks",
    });
    input.focus();
    fireEvent.change(input, { target: { value: "水" } });
    const waterOption = await screen.findByRole("option", { name: /water/ }, { timeout: 3000 });
    await screen.findByRole("option", { name: /Create deck "水"/ }, { timeout: 3000 });
    await waitFor(() => expect(waterOption).toHaveAttribute("data-active", "true"));

    fireEvent.change(input, { target: { value: "木" } });
    expect(screen.queryByRole("option", { name: /water/ })).not.toBeInTheDocument();
    expect(screen.queryByRole("option", { name: /Create deck "水"/ })).not.toBeInTheDocument();
    expect(screen.getByRole("status")).toHaveTextContent("Searching…");
    expect(document.querySelector(".collection-quick-loading")).not.toBeNull();
    expect(document.querySelector(".momiji-combobox-empty")).toBeNull();
    expect(input).toHaveAttribute("aria-expanded", "true");
    fireEvent.keyDown(input, { key: "Enter" });
    expect(addCalls).toHaveLength(0);
    expect(createChildCalls).toHaveLength(0);

    const treeOption = await screen.findByRole("option", { name: /tree/ }, { timeout: 3000 });
    await screen.findByRole("option", { name: /Create deck "木"/ }, { timeout: 3000 });
    await waitFor(() => expect(treeOption).toHaveAttribute("data-active", "true"));
  });

  it("closes after add and selects the query for keyboard activation but not pointer activation", async () => {
    let resolveAdd: () => void = () => {};
    const addGate = new Promise<void>((resolve) => {
      resolveAdd = resolve;
    });
    const { addCalls } = stubQuickAddFetch({
      entriesByQuery: {
        火: [makeKanjiSearchEntry("k_hi", "火", "fire")],
        水: [makeKanjiSearchEntry("k_mizu", "水", "water")],
      },
      addDelay: () => addGate,
    });
    await renderQuickAddBar();
    const input = screen.getByRole("combobox", {
      name: "Add kanji, radicals, vocabulary, or decks",
    }) as HTMLInputElement;
    input.focus();
    const selectSpy = vi.spyOn(input, "select");
    fireEvent.change(input, { target: { value: "火" } });
    const fireOption = await screen.findByRole("option", { name: /fire/ }, { timeout: 3000 });
    await waitFor(() => expect(fireOption).toHaveAttribute("data-active", "true"));
    expect(fireEvent.pointerDown(fireOption)).toBe(false);
    fireEvent.click(fireOption);
    expect(input).toHaveAttribute("aria-expanded", "false");
    await waitFor(() => expect(addCalls).toHaveLength(1));

    fireEvent.focus(input);
    expect(input).toHaveAttribute("aria-expanded", "true");
    await act(async () => {
      resolveAdd();
    });
    await waitFor(() => expect(input).toHaveAttribute("aria-expanded", "false"));
    await act(async () => {
      await new Promise((resolve) => setTimeout(resolve, 0));
    });
    expect(selectSpy).not.toHaveBeenCalled();

    selectSpy.mockClear();
    fireEvent.change(input, { target: { value: "水" } });
    const waterOption = await screen.findByRole("option", { name: /water/ }, { timeout: 3000 });
    await waitFor(() => expect(waterOption).toHaveAttribute("data-active", "true"));
    fireEvent.keyDown(input, { key: "Enter" });
    expect(input).toHaveAttribute("aria-expanded", "false");
    await waitFor(() => expect(addCalls).toHaveLength(2));
    await waitFor(() => expect(selectSpy).toHaveBeenCalled());
    expect(input).toHaveValue("水");
    expect(input).toHaveAttribute("aria-expanded", "false");
  });

  it("clears active highlight and disables create-deck while a deck mutation is pending", async () => {
    let resolveAttach: () => void = () => {};
    const attachGate = new Promise<void>((resolve) => {
      resolveAttach = resolve;
    });
    const { attachCalls, createChildCalls } = stubQuickAddFetch({
      entriesByQuery: {},
      decks: [
        makeSummary({
          id: "col_owned",
          title: "Grammar Drills",
          owner: { id: "usr_1", username: "hana", displayName: "Hana" },
        }),
      ],
      attachDelay: () => attachGate,
    });
    await renderQuickAddBar();
    const input = screen.getByRole("combobox", {
      name: "Add kanji, radicals, vocabulary, or decks",
    });
    input.focus();
    fireEvent.change(input, { target: { value: "Grammar" } });
    const moveOption = await screen.findByRole(
      "option",
      { name: /Grammar Drills.*Move here/ },
      { timeout: 3000 },
    );
    expect(moveOption.querySelector(".entry-row")).not.toHaveAttribute("data-entity");
    expect(moveOption.querySelector(".entity-stamp")).toBeNull();
    await waitFor(() => expect(moveOption).toHaveAttribute("data-active", "true"));
    fireEvent.keyDown(input, { key: "Enter" });
    await waitFor(() => expect(attachCalls).toHaveLength(1));
    expect(input).toHaveAttribute("aria-expanded", "false");

    fireEvent.focus(input);
    expect(input).toHaveAttribute("aria-expanded", "true");
    const listbox = screen.getByRole("listbox", { name: "Quick-add results" });
    const createOption = within(listbox).getByRole("option", {
      name: /Create deck "Grammar"/,
    });
    await waitFor(() => expect(createOption).toHaveAttribute("aria-disabled", "true"));
    expect(createOption.querySelector(".collection-quick-spinner")).not.toBeNull();
    expect(moveOption).not.toHaveAttribute("data-active");
    expect(input).not.toHaveAttribute("aria-activedescendant");
    expect(createOption).not.toHaveAttribute("data-active");
    fireEvent.keyDown(input, { key: "Enter" });
    expect(attachCalls).toHaveLength(1);
    expect(createChildCalls).toHaveLength(0);

    await act(async () => {
      resolveAttach();
    });
    await waitFor(() => expect(input).toHaveAttribute("aria-expanded", "false"));

    fireEvent.focus(input);
    await waitFor(() => expect(input).toHaveAttribute("aria-expanded", "true"));
    await waitFor(() =>
      expect(screen.getByRole("option", { name: /Create deck "Grammar"/ })).not.toHaveAttribute(
        "aria-disabled",
      ),
    );
    await waitFor(() =>
      expect(screen.getByRole("option", { name: /Grammar Drills.*Move here/ })).toHaveAttribute(
        "data-active",
        "true",
      ),
    );
  });

  it("closes the popup when inline create resolves after being reopened during pending", async () => {
    let resolveCreate: () => void = () => {};
    const createGate = new Promise<void>((resolve) => {
      resolveCreate = resolve;
    });
    const { createChildCalls } = stubQuickAddFetch({
      entriesByQuery: {},
      decks: [],
      createDelay: () => createGate,
    });
    await renderQuickAddBar();
    const input = screen.getByRole("combobox", {
      name: "Add kanji, radicals, vocabulary, or decks",
    });
    input.focus();
    fireEvent.change(input, { target: { value: "New Deck" } });
    const createOption = await screen.findByRole(
      "option",
      { name: /Create deck "New Deck"/ },
      { timeout: 3000 },
    );
    await waitFor(() => expect(createOption).toHaveAttribute("data-active", "true"));
    fireEvent.keyDown(input, { key: "Enter" });
    await waitFor(() => expect(createChildCalls).toHaveLength(1));
    expect(input).toHaveAttribute("aria-expanded", "false");

    fireEvent.focus(input);
    expect(input).toHaveAttribute("aria-expanded", "true");
    const reopenedCreateOption = screen.getByRole("option", {
      name: /Create deck "New Deck"/,
    });
    expect(reopenedCreateOption).toHaveAttribute("aria-disabled", "true");
    expect(reopenedCreateOption).not.toHaveAttribute("data-active");
    expect(reopenedCreateOption.querySelector(".collection-quick-spinner")).not.toBeNull();

    await act(async () => {
      resolveCreate();
    });
    await waitFor(() => expect(input).toHaveValue(""));
    expect(input).toHaveAttribute("aria-expanded", "false");
    expect(screen.queryByRole("option", { name: /Create deck/ })).not.toBeInTheDocument();
  });

  it("exposes Edit card toast action for single-item add (including with components) and omits it for multi-item batch add", async () => {
    const onQuickEditEntry = vi.fn();
    stubQuickAddFetch({
      entriesByQuery: {
        火: [makeKanjiSearchEntry("k_hi", "火", "fire")],
        水: [makeKanjiSearchEntry("k_mizu", "水", "water")],
        木: [makeKanjiSearchEntry("k_ki", "木", "tree")],
      },
      extraComponentAdded: [{ entryId: "rad_water", kind: "radical" }],
    });

    await renderQuickAddBar({ onQuickEditEntry });
    const input = screen.getByRole("combobox", {
      name: "Add kanji, radicals, vocabulary, or decks",
    });
    input.focus();

    fireEvent.change(input, { target: { value: "火" } });
    const fireOption = await screen.findByRole("option", { name: /fire/ }, { timeout: 3000 });
    fireEvent.click(fireOption);

    const toastRegion = await screen.findByRole("region", { name: "Notifications" });
    const editCardAction = await within(toastRegion).findByRole("button", { name: "Edit card" });
    fireEvent.click(editCardAction);
    expect(onQuickEditEntry).toHaveBeenCalledTimes(1);
    expect(onQuickEditEntry).toHaveBeenCalledWith("k_hi");

    onQuickEditEntry.mockClear();
    fireEvent.change(input, { target: { value: "水木" } });
    const batchOption = await screen.findByRole(
      "option",
      { name: /Add 2 matches/ },
      { timeout: 3000 },
    );
    fireEvent.click(batchOption);
    await within(toastRegion).findByText(/Added 2 entries/);
    expect(within(toastRegion).queryByRole("button", { name: "Edit card" })).toBeNull();
    expect(onQuickEditEntry).not.toHaveBeenCalled();
  });

  it("omits Edit card toast action when the requested entry is skipped and only a component is added", async () => {
    const onQuickEditEntry = vi.fn();
    stubQuickAddFetch({
      entriesByQuery: {
        火: [makeKanjiSearchEntry("k_hi", "火", "fire")],
      },
      extraComponentAdded: [{ entryId: "rad_fire", kind: "radical" }],
      skipDirectEntries: true,
    });

    await renderQuickAddBar({ onQuickEditEntry });
    const input = screen.getByRole("combobox", {
      name: "Add kanji, radicals, vocabulary, or decks",
    });
    input.focus();
    fireEvent.change(input, { target: { value: "火" } });
    const fireOption = await screen.findByRole("option", { name: /fire/ }, { timeout: 3000 });
    fireEvent.click(fireOption);

    const toastRegion = await screen.findByRole("region", { name: "Notifications" });
    await within(toastRegion).findByText(/Added 火 \(\+1 component, 1 skipped\)/);
    expect(within(toastRegion).queryByRole("button", { name: "Edit card" })).toBeNull();
    expect(onQuickEditEntry).not.toHaveBeenCalled();
  });
});
