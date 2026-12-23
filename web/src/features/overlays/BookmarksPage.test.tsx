import "@testing-library/jest-dom/vitest";
import { plainTextToRichDoc } from "@momiji/core/richtext";
import { cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { HttpResponse, http } from "msw";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { setupMswServer } from "../../__tests__/mswServer";
import {
  expectNoInjectedMarkup,
  installOverlayTestEnvironment,
  jsonResponse,
  mswOverlayApiError,
  mswOverlayAuthHandlers,
  OVERLAY_XSS,
  renderOverlayRoutes,
} from "./overlaysTestHarness";

const server = setupMswServer();

describe("BookmarksPage", () => {
  beforeEach(() => {
    installOverlayTestEnvironment();
  });

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  it("renders BookmarksPage with Bookmarks default tab, removes unbookmarked entries with notes, preserves view=all across filters/clear, and shows empty hanko state", async () => {
    const requestedUrls: string[] = [];
    let emptyMode = false;
    const entries = [
      {
        entry: {
          entryId: "k_sakura",
          kind: "kanji" as const,
          character: "桜",
          slug: "",
          displayName: "cherry blossom",
          strokeCount: 10,
          jlptLevel: 2,
        },
        bookmarked: true,
        meaningMnemonic: plainTextToRichDoc("Tree with blossoms"),
        readingMnemonic: null,
        note: null,
        synonyms: ["sakura"],
        tags: ["seminar-week-4", "spring-vocab"],
        readingSelectionMode: "all_except_hidden" as const,
        readingRules: [],
        customReadings: [],
        meaningSelectionMode: "all_except_hidden" as const,
        meaningRules: [],
        createdAt: "2026-12-13T08:00:00Z",
        updatedAt: "2026-12-13T09:00:00Z",
      },
      {
        entry: {
          entryId: "rad_ki",
          kind: "radical" as const,
          character: "木",
          slug: "tree",
          displayName: "Tree",
          strokeCount: 4,
          jlptLevel: null,
        },
        bookmarked: true,
        meaningMnemonic: plainTextToRichDoc("Four branches of a tree."),
        readingMnemonic: null,
        note: plainTextToRichDoc("Keep in study archive"),
        synonyms: [] as string[],
        tags: [] as string[],
        readingSelectionMode: "all_except_hidden" as const,
        readingRules: [],
        customReadings: [],
        meaningSelectionMode: "all_except_hidden" as const,
        meaningRules: [],
        createdAt: "2026-12-13T08:00:00Z",
        updatedAt: "2026-12-13T09:30:00Z",
      },
    ];

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        const method = init?.method ?? (input instanceof Request ? input.method : "GET");
        requestedUrls.push(url);
        if (url.endsWith("/api/v1/auth/status")) {
          return jsonResponse({
            setupRequired: false,
            registrationMode: "invite",
            publicLexiconRead: false,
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
        if (url.endsWith("/api/v1/me/overlay-tags")) {
          return jsonResponse({
            items: [{ tag: "spring-vocab", count: 1 }],
          });
        }
        if (url.endsWith("/api/v1/me/overlays/rad_ki") && method === "PATCH") {
          const rawBody =
            input instanceof Request ? await input.clone().text() : String(init?.body ?? "{}");
          const body = JSON.parse(rawBody) as { bookmarked?: boolean };
          const radEntry = entries[1];
          if (radEntry && typeof body.bookmarked === "boolean") {
            radEntry.bookmarked = body.bookmarked;
          }
          return jsonResponse({
            exists: true,
            entryId: "rad_ki",
            entryKind: "radical",
            bookmarked: radEntry?.bookmarked ?? false,
            meaningMnemonic: radEntry?.meaningMnemonic ?? null,
            readingMnemonic: null,
            note: radEntry?.note ?? null,
            synonyms: [],
            tags: [],
            readingSelectionMode: "all_except_hidden",
            readingRules: [],
            customReadings: [],
            meaningSelectionMode: "all_except_hidden",
            meaningRules: [],
            createdAt: radEntry?.createdAt ?? null,
            updatedAt: radEntry?.updatedAt ?? null,
          });
        }
        if (url.includes("/api/v1/me/overlays?")) {
          if (emptyMode) {
            return jsonResponse({ total: 0, items: [] });
          }
          const parsedUrl = new URL(url, "http://localhost");
          const bookmarkedParam = parsedUrl.searchParams.get("bookmarked");
          const tagParam = parsedUrl.searchParams.get("tag");
          const kindParam = parsedUrl.searchParams.get("kind");
          const filtered = entries.filter((item) => {
            if (bookmarkedParam === "true" && !item.bookmarked) {
              return false;
            }
            if (bookmarkedParam === "false" && item.bookmarked) {
              return false;
            }
            if (tagParam && !item.tags.includes(tagParam)) {
              return false;
            }
            if (kindParam && item.entry.kind !== kindParam) {
              return false;
            }
            return true;
          });
          return jsonResponse({ total: filtered.length, items: filtered });
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    const { container } = await renderOverlayRoutes("/bookmarks");

    expect(await screen.findByRole("heading", { name: "Bookmarks" })).toBeInTheDocument();
    expect(await screen.findByText("cherry blossom")).toBeInTheDocument();
    expect(screen.getByText("Tree")).toBeInTheDocument();

    // Default /bookmarks renders <Tabs> with "Bookmarks" selected and requests bookmarked=true
    const tablist = screen.getByRole("tablist", { name: "Archive view" });
    const bookmarksTab = within(tablist).getByRole("tab", { name: "Bookmarks" });
    const allTab = within(tablist).getByRole("tab", { name: "Bookmarks & notes" });
    const tabpanel = screen.getByRole("tabpanel");
    expect(bookmarksTab).toHaveAttribute("aria-selected", "true");
    expect(allTab).toHaveAttribute("aria-selected", "false");
    expect(bookmarksTab).toHaveAttribute("aria-controls", tabpanel.id);
    expect(tabpanel).toHaveAttribute("aria-labelledby", bookmarksTab.id);

    const listRequests = () => requestedUrls.filter((u) => u.includes("/api/v1/me/overlays?"));
    expect(listRequests().some((u) => u.includes("bookmarked=true"))).toBe(true);

    // Non-nested Link + BookmarkButton siblings inside li.bookmark-row
    const row = container.querySelector("li.bookmark-row") as HTMLElement;
    expect(row).toBeInTheDocument();
    const rowLink = row.querySelector(":scope > a.bookmark-row-link") as HTMLAnchorElement;
    const rowBtn = row.querySelector(":scope > button.bookmark-button") as HTMLButtonElement;
    expect(rowLink).toBeInTheDocument();
    expect(rowBtn).toBeInTheDocument();
    expect(rowLink.contains(rowBtn)).toBe(false);
    expect(rowBtn).toHaveAttribute("aria-pressed", "true");

    // Separate .quiet-tag items, singular EntityStamp, and zero plural kind chip
    const quietTags = row.querySelectorAll(".quiet-tag");
    expect(quietTags).toHaveLength(2);
    expect(quietTags[0]).toHaveTextContent("#seminar-week-4");
    expect(quietTags[1]).toHaveTextContent("#spring-vocab");
    expect(rowLink).toHaveAttribute("data-entity", "kanji");
    expect(rowLink.querySelector(".entity-specimen")).toHaveAttribute("data-entity", "kanji");
    expect(within(rowLink).getByRole("img", { name: "Kanji" })).toBeInTheDocument();
    expect(rowLink.querySelector(".chip")).toBeNull();
    const radicalRowLink = container.querySelector(
      'a.bookmark-row-link[data-entity="radical"]',
    ) as HTMLAnchorElement;
    expect(radicalRowLink).toBeInTheDocument();
    expect(radicalRowLink.querySelector(".entity-specimen")).toHaveAttribute(
      "data-entity",
      "radical",
    );
    expect(within(radicalRowLink).getByRole("img", { name: "Radical" })).toBeInTheDocument();
    expect(radicalRowLink.querySelector(".chip")).toBeNull();
    expect(container.querySelector(".bookmark-row-slug")).toBeNull();
    expect(container.querySelectorAll("[style]")).toHaveLength(0);

    // Unbookmarking an entry with notes immediately removes it from the default "Bookmarks" tab
    fireEvent.click(screen.getByRole("button", { name: "Remove bookmark for Tree" }));
    await waitFor(() => {
      expect(screen.queryByText("Tree")).not.toBeInTheDocument();
    });
    expect(screen.getByText("cherry blossom")).toBeInTheDocument();

    // Switching to "Bookmarks & notes" (view=all) omits bookmarked=true and shows unbookmarked noted entry
    const beforeAllCount = listRequests().length;
    fireEvent.click(allTab);
    await waitFor(() => {
      expect(allTab).toHaveAttribute("aria-selected", "true");
      expect(listRequests().length).toBeGreaterThan(beforeAllCount);
    });
    expect(listRequests().at(-1)).not.toContain("bookmarked=");
    expect(await screen.findByText("Tree")).toBeInTheDocument();
    const treeBookmarkBtn = screen.getByRole("button", { name: "Bookmark Tree" });
    expect(treeBookmarkBtn).toHaveAttribute("aria-pressed", "false");

    // Filtering and clicking Clear preserves the "Bookmarks & notes" tab
    fireEvent.click(screen.getByRole("combobox", { name: "Tag" }));
    fireEvent.click(screen.getByRole("option", { name: "spring-vocab (1)" }));
    await waitFor(() => {
      const latest = listRequests().at(-1) ?? "";
      expect(latest).toContain("tag=spring-vocab");
      expect(latest).not.toContain("bookmarked=");
    });
    expect(allTab).toHaveAttribute("aria-selected", "true");
    await waitFor(() => {
      expect(screen.queryByText("Tree")).not.toBeInTheDocument();
    });

    // Search-clear button uses distinct "Clear search" accessible name alongside "Clear filters"
    const searchInput = screen.getByRole("searchbox", { name: "Search bookmarks and notes" });
    expect(searchInput.closest("search.momiji-field.bookmarks-search-field")).toBeInTheDocument();
    fireEvent.change(searchInput, { target: { value: "sakura" } });
    const clearSearchBtn = screen.getByRole("button", { name: "Clear search" });
    expect(clearSearchBtn).toHaveClass("field-clear-btn");
    fireEvent.click(clearSearchBtn);
    expect(searchInput).toHaveValue("");
    expect(searchInput).toHaveFocus();

    // Concise "Clear" filter reset button preserves "Clear filters" aria-label and active view=all tab
    const clearFilterBtn = screen.getByRole("button", { name: "Clear filters" });
    expect(clearFilterBtn).toHaveTextContent("Clear");
    fireEvent.click(clearFilterBtn);
    await waitFor(() => {
      const latest = listRequests().at(-1) ?? "";
      expect(latest).not.toContain("tag=");
      expect(latest).not.toContain("bookmarked=");
    });
    expect(allTab).toHaveAttribute("aria-selected", "true");
    expect(await screen.findByText("Tree")).toBeInTheDocument();

    // Empty state on default "Bookmarks" shows "No bookmarks yet" with 76px bookmark-hanko-empty left of copy and Browse lexicon CTA underneath
    cleanup();
    emptyMode = true;
    const emptyRender = await renderOverlayRoutes("/bookmarks");
    expect(await screen.findByRole("heading", { name: "No bookmarks yet" })).toBeInTheDocument();
    expect(
      screen.getByText(
        "Bookmark a kanji or radical while browsing the lexicon to collect it here.",
      ),
    ).toBeInTheDocument();
    const emptySection = emptyRender.container.querySelector("section.momiji-empty-state");
    const emptyTop = emptySection?.querySelector(".momiji-empty-top");
    const emptyIcon = emptyTop?.querySelector("svg.bookmarks-empty-hanko");
    const emptyCopy = emptyTop?.querySelector(".momiji-empty-copy");
    const emptyActions = emptySection?.querySelector(".momiji-empty-actions");
    expect(emptySection).toBeInTheDocument();
    expect(emptyTop).toBeInTheDocument();
    expect(emptyIcon).toBeInTheDocument();
    expect(emptyIcon).toHaveAttribute("viewBox", "0 0 80 80");
    expect(emptyCopy).toBeInTheDocument();
    expect(emptyActions).toBeInTheDocument();
    expect(
      Boolean(
        emptyIcon &&
          emptyCopy &&
          emptyIcon.compareDocumentPosition(emptyCopy) & Node.DOCUMENT_POSITION_FOLLOWING,
      ),
    ).toBe(true);
    expect(
      Boolean(
        emptyTop &&
          emptyActions &&
          emptyTop.compareDocumentPosition(emptyActions) & Node.DOCUMENT_POSITION_FOLLOWING,
      ),
    ).toBe(true);
    const browseLink = screen.getByRole("link", { name: "Browse lexicon" });
    expect(browseLink).toHaveAttribute("href", "/lexicon");
    expect(emptyActions?.contains(browseLink)).toBe(true);

    // Empty state on "Bookmarks & notes" (?view=all) uses empty_title
    cleanup();
    await renderOverlayRoutes("/bookmarks?view=all");
    expect(
      await screen.findByRole("heading", { name: "No bookmarks or notes yet" }),
    ).toBeInTheDocument();
    expect(screen.getByRole("tab", { name: "Bookmarks & notes" })).toHaveAttribute(
      "aria-selected",
      "true",
    );
  });
});

describe("BookmarksPage accessibility & security", () => {
  beforeEach(() => {
    installOverlayTestEnvironment();
  });

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  it("renders XSS in note, meaningMnemonic, readingMnemonic, synonyms, and tags strictly as text and passes axe", async () => {
    server.use(
      ...mswOverlayAuthHandlers(),
      http.get("*/api/v1/me/overlay-tags", () =>
        HttpResponse.json({
          items: [{ tag: OVERLAY_XSS.tag, count: 1 }],
        }),
      ),
      http.get("*/api/v1/me/overlays", () =>
        HttpResponse.json({
          total: 4,
          items: [
            {
              entry: {
                entryId: "k_sakura",
                kind: "kanji",
                character: "桜",
                slug: "",
                displayName: "cherry blossom",
                strokeCount: 10,
                jlptLevel: 2,
              },
              bookmarked: true,
              meaningMnemonic: plainTextToRichDoc(OVERLAY_XSS.meaningMnemonic),
              readingMnemonic: plainTextToRichDoc(OVERLAY_XSS.readingMnemonic),
              note: plainTextToRichDoc(OVERLAY_XSS.note),
              synonyms: [OVERLAY_XSS.synonym],
              tags: [OVERLAY_XSS.tag, OVERLAY_XSS.styled],
              readingSelectionMode: "all_except_hidden",
              readingRules: [],
              customReadings: [],
              meaningSelectionMode: "all_except_hidden",
              meaningRules: [],
              createdAt: "2026-12-13T08:00:00Z",
              updatedAt: "2026-12-13T09:00:00Z",
            },
            {
              entry: {
                entryId: "rad_ki",
                kind: "radical",
                character: "木",
                slug: "tree",
                displayName: "Tree",
                strokeCount: 4,
                jlptLevel: null,
              },
              bookmarked: true,
              meaningMnemonic: null,
              readingMnemonic: null,
              note: plainTextToRichDoc(OVERLAY_XSS.note),
              synonyms: [],
              tags: [],
              readingSelectionMode: "all_except_hidden",
              readingRules: [],
              customReadings: [],
              meaningSelectionMode: "all_except_hidden",
              meaningRules: [],
              createdAt: "2026-12-13T08:00:00Z",
              updatedAt: "2026-12-13T09:10:00Z",
            },
            {
              entry: {
                entryId: "k_mizu",
                kind: "kanji",
                character: "水",
                slug: "",
                displayName: "water",
                strokeCount: 4,
                jlptLevel: 5,
              },
              bookmarked: true,
              meaningMnemonic: null,
              readingMnemonic: plainTextToRichDoc(OVERLAY_XSS.readingMnemonic),
              note: null,
              synonyms: [],
              tags: [],
              readingSelectionMode: "all_except_hidden",
              readingRules: [],
              customReadings: [],
              meaningSelectionMode: "all_except_hidden",
              meaningRules: [],
              createdAt: "2026-12-13T08:00:00Z",
              updatedAt: "2026-12-13T09:20:00Z",
            },
            {
              entry: {
                entryId: "rad_bottom_water",
                kind: "radical",
                character: null,
                slug: "bottom-water",
                displayName: "Bottom water",
                strokeCount: 5,
                jlptLevel: null,
              },
              bookmarked: true,
              meaningMnemonic: plainTextToRichDoc("Water drops beneath."),
              readingMnemonic: null,
              note: null,
              synonyms: [],
              tags: [],
              readingSelectionMode: "all_except_hidden",
              readingRules: [],
              customReadings: [],
              meaningSelectionMode: "all_except_hidden",
              meaningRules: [],
              createdAt: "2026-12-13T08:00:00Z",
              updatedAt: "2026-12-13T09:25:00Z",
            },
          ],
        }),
      ),
    );

    const { container } = await renderOverlayRoutes("/bookmarks");
    expect(await screen.findByText("cherry blossom")).toBeInTheDocument();
    expect(screen.getByText(OVERLAY_XSS.meaningMnemonic)).toBeInTheDocument();
    expect(screen.getByText(OVERLAY_XSS.note)).toBeInTheDocument();
    expect(screen.getByText(OVERLAY_XSS.readingMnemonic)).toBeInTheDocument();
    expect(screen.getByText(OVERLAY_XSS.synonym)).toBeInTheDocument();
    expect(screen.getByText((text) => text.includes(OVERLAY_XSS.styled))).toBeInTheDocument();
    expect(
      screen.getAllByText((text) => text.includes(OVERLAY_XSS.tag)).length,
    ).toBeGreaterThanOrEqual(1);
    const charlessLink = screen.getByRole("link", { name: /Bottom water/ });
    expect(charlessLink).toHaveAttribute("data-entity", "radical");
    expect(charlessLink.querySelector(".entity-specimen-mark")).not.toBeNull();
    expect(charlessLink.querySelector(".bookmark-row-slug")).toBeNull();
    expect(within(charlessLink).getByText("bottom-water")).toHaveClass("bookmark-row-meta-slug");
    expect(within(charlessLink).getByRole("img", { name: "Radical" })).toBeInTheDocument();
    expectNoInjectedMarkup(container);
    expect(await axe(container)).toHaveNoViolations();
  });

  it("fails closed on 403 and 401 loading bookmarks", async () => {
    server.use(
      ...mswOverlayAuthHandlers(),
      http.get("*/api/v1/me/overlay-tags", () => HttpResponse.json({ items: [] })),
      http.get("*/api/v1/me/overlays", () => mswOverlayApiError(403, "auth.forbidden")),
    );

    const { container } = await renderOverlayRoutes("/bookmarks");
    expect(await screen.findByRole("alert")).toBeInTheDocument();
    expect(screen.queryByText("cherry blossom")).not.toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();

    cleanup();
    server.use(
      ...mswOverlayAuthHandlers(),
      http.get("*/api/v1/me/overlay-tags", () => HttpResponse.json({ items: [] })),
      http.get("*/api/v1/me/overlays", () => mswOverlayApiError(401, "auth.unauthorized")),
    );

    await renderOverlayRoutes("/bookmarks");
    await waitFor(() => {
      expect(screen.queryByText("cherry blossom")).not.toBeInTheDocument();
    });
  });

  it("renders bookmarked vocabulary entries linking to /lexicon/vocab/:id with primaryMeaning title, reading subtitle, and ?kind=vocab round-trip", async () => {
    const requestedUrls: string[] = [];

    server.use(
      ...mswOverlayAuthHandlers(),
      http.get("*/api/v1/me/overlay-tags", () => HttpResponse.json({ items: [] })),
      http.get("*/api/v1/me/overlays", ({ request }) => {
        requestedUrls.push(request.url);
        return HttpResponse.json({
          items: [
            {
              entry: {
                entryId: "voc_oishii",
                kind: "vocab",
                character: null,
                slug: "",
                displayName: "おいしい",
                primaryMeaning: "delicious",
                strokeCount: null,
                jlptLevel: 5,
                vocab: {
                  displayForm: "おいしい",
                  primaryReading: "おいしい",
                  isCommon: true,
                  usuallyKana: true,
                  jlptLevel: 5,
                  frequencyRank: 450,
                },
              },
              bookmarked: true,
              meaningMnemonic: null,
              readingMnemonic: null,
              note: plainTextToRichDoc("Core adjective"),
              synonyms: [],
              tags: ["food"],
              readingSelectionMode: "all_except_hidden",
              readingRules: [],
              customReadings: [],
              meaningSelectionMode: "all_except_hidden",
              meaningRules: [],
              createdAt: "2026-12-21T08:00:00Z",
              updatedAt: "2026-12-21T09:00:00Z",
            },
            {
              entry: {
                entryId: "voc_taberu",
                kind: "vocab",
                character: null,
                slug: "",
                displayName: "to eat",
                primaryMeaning: "to eat",
                strokeCount: null,
                jlptLevel: 5,
                vocab: {
                  displayForm: "食べる",
                  primaryReading: "たべる",
                  isCommon: true,
                  usuallyKana: false,
                  jlptLevel: 5,
                  frequencyRank: 120,
                },
              },
              bookmarked: true,
              meaningMnemonic: null,
              readingMnemonic: null,
              note: plainTextToRichDoc("Core verb"),
              synonyms: [],
              tags: ["food"],
              readingSelectionMode: "all_except_hidden",
              readingRules: [],
              customReadings: [],
              meaningSelectionMode: "all_except_hidden",
              meaningRules: [],
              createdAt: "2026-12-21T08:00:00Z",
              updatedAt: "2026-12-21T08:30:00Z",
            },
          ],
          total: 2,
        });
      }),
    );

    const { container } = await renderOverlayRoutes("/bookmarks?kind=vocab");

    const oishiiLink = await screen.findByRole("link", { name: /delicious/ });
    expect(oishiiLink).toHaveAttribute("href", "/lexicon/vocab/voc_oishii");
    expect(oishiiLink.querySelector(".entry-row-title")).toHaveTextContent("delicious");
    expect(oishiiLink.querySelector(".entity-specimen-glyph")).toHaveTextContent("おいしい");

    const taberuLink = screen.getByRole("link", { name: /to eat/ });
    expect(taberuLink).toHaveAttribute("href", "/lexicon/vocab/voc_taberu");
    expect(taberuLink).toHaveAttribute("data-entity", "vocab");
    expect(within(taberuLink).getByText("食べる")).toBeInTheDocument();
    expect(within(taberuLink).getByText("たべる")).toBeInTheDocument();

    expect(requestedUrls.some((u) => u.includes("kind=vocab"))).toBe(true);
    expect(await axe(container)).toHaveNoViolations();
  });
});
