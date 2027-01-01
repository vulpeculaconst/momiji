import { cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { HttpResponse, http } from "msw";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { setupMswServer } from "../../__tests__/mswServer";
import {
  apiRichDoc,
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

function makeSakuraVocab(parentEntryId: string | null = "k_sakura") {
  return makeItem({
    position: 1,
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
          reading: "さくらんぼ",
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
      id: "voc_sakuranbo",
      kind: "vocab",
      character: null,
      displayName: "cherry",
      strokeCount: null,
      jlptLevel: 3,
      positions: [],
      meanings: [{ text: "cherry", isPrimary: true, sortOrder: 0 }],
      readings: [
        {
          type: "vocab",
          reading: "さくらんぼ",
          okurigana: "",
          isPrimary: true,
          isJoyo: true,
          sortOrder: 0,
        },
      ],
      vocab: {
        displayForm: "桜ん坊",
        primaryReading: "さくらんぼ",
        isCommon: true,
        usuallyKana: false,
        jlptLevel: 3,
        frequencyRank: 3200,
        pos: ["n"],
        primaryGlosses: ["cherry"],
        kanjiIds: ["k_sakura"],
      },
    },
  });
}

describe("CollectionViewPage", () => {
  beforeEach(() => {
    installCollectionsMatchMediaStub();
  });

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  it("renders calm Learner View with breadcrumb, primary Enroll, secondary Practice deck and Edit, unified expandable All list, filter tabs, and sibling footer nav", async () => {
    const childDetail = makeDetail({
      id: "col_ch4",
      title: "Chapter 4",
      parentId: "col_genki",
      depth: 1,
      position: 1,
      itemCount: 3,
      ancestors: [{ id: "col_genki", title: "Genki I", depth: 0 }],
      prevSibling: { id: "col_ch3", title: "Chapter 3", depth: 1 },
      nextSibling: { id: "col_ch5", title: "Chapter 5", depth: 1 },
      children: [
        {
          id: "col_ch4_vocab",
          title: "Week 1 Kanji",
          description: apiRichDoc("Core trees"),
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

    const items = [
      makeItem(),
      makeSakuraVocab("k_sakura"),
      makeItem({
        position: 2,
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
    ];

    let isEnrolled = false;
    let enrolledRootPath = "";
    let enrolledBody: unknown = null;
    const baseSrsEnrollment = {
      rootCollectionId: "col_genki",
      title: "Genki I",
      accessible: true,
      primaryLocale: "en",
      enabledLocales: ["en"],
      status: "active",
      priority: 0,
      overrideCardTypes: false,
      enabledCardTypes: [],
      effectiveCardTypes: ["kanji_meaning", "kanji_reading"],
      dailyNewFacetsLimit: null,
      localeOverride: null,
      createdAt: "2026-12-20T00:00:00Z",
      updatedAt: "2026-12-20T00:00:00Z",
    };

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        const method = init?.method ?? (input instanceof Request ? input.method : "GET");
        const parsed = new URL(url, "http://localhost");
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
        if (url.includes("/api/v1/srs/decks/col_ch4/summary")) {
          return jsonResponse({
            collectionId: "col_ch4",
            collectionTitle: "Chapter 4",
            activeLocale: "en",
            enrolled: isEnrolled,
            enrollmentStatus: isEnrolled ? "active" : null,
            totalEntries: 3,
            newEntries: 3,
            inProgressEntries: 0,
            learnedEntries: 0,
            knownEntries: 0,
            suspendedEntries: 0,
            totalActiveFacets: 6,
            newFacets: 6,
            dueReviewFacets: 0,
            learningFacets: 0,
            reviewFacets: 0,
            relearningFacets: 0,
            knownFacets: 0,
            suspendedFacets: 0,
            uniqueActiveCardCount: 0,
            dailyNewFacetsLimit: null,
            dailyNewFacetsUsed: 0,
            dailyNewFacetsRemaining: null,
          });
        }
        if (url.includes("/api/v1/srs/enrollments/col_genki") && method === "PUT") {
          enrolledRootPath = "col_genki";
          enrolledBody =
            input instanceof Request
              ? await input.clone().json()
              : init?.body
                ? JSON.parse(String(init.body))
                : null;
          isEnrolled = true;
          return jsonResponse(baseSrsEnrollment);
        }
        if (url.endsWith("/api/v1/srs/enrollments")) {
          return jsonResponse({ items: isEnrolled ? [baseSrsEnrollment] : [] });
        }
        if (url.includes("/api/v1/collections/col_ch4/items")) {
          const kind = parsed.searchParams.get("kind");
          const filtered = kind ? items.filter((entry) => entry.entry.kind === kind) : items;
          return jsonResponse({ items: filtered, total: filtered.length });
        }
        if (url.includes("/api/v1/collections/col_ch4") && method === "DELETE") {
          return jsonResponse({ code: "rate_limited", message: "Delete blocked" }, 429);
        }
        if (url.includes("/api/v1/collections/col_ch4")) {
          return jsonResponse(childDetail);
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

    // Header actions (unenrolled): Enroll is primary, Practice deck/Edit/Share are secondary (<= 4 direct controls; Enroll disappears once enrolled).
    const headerActions = container.querySelector(".collections-head-actions") as HTMLElement;
    const enrollBtn = await within(headerActions).findByRole("button", { name: "Add to Study" });
    expect(
      headerActions.querySelectorAll(":scope > a, :scope > button").length,
    ).toBeLessThanOrEqual(4);
    expect(headerActions.querySelectorAll(".btn-primary")).toHaveLength(1);
    expect(enrollBtn).toHaveClass("btn-primary");
    const practiceBtn = within(headerActions).getByRole("button", { name: "Practice deck" });
    expect(practiceBtn).toHaveClass("btn-secondary");
    expect(practiceBtn.querySelector("svg.icon-sm")).not.toBeNull();
    const editLink = within(headerActions).getByRole("link", { name: "Edit" });
    expect(editLink).toHaveAttribute("href", "/decks/col_ch4/edit");
    expect(editLink).toHaveClass("btn-secondary");
    expect(editLink.querySelector("svg")).not.toBeNull();
    expect(within(headerActions).getByRole("button", { name: "Share" })).toBeInTheDocument();
    expect(container.querySelector(".srs-deck-panel")).toBeNull();

    // Learner View omits all per-row edit chrome.
    expect(screen.queryByRole("button", { name: /^Edit card\b/ })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /^Actions for\b/ })).not.toBeInTheDocument();

    // Child deck row stays neutral.
    const childDeckLink = screen.getByRole("link", { name: /Week 1 Kanji/ });
    expect(childDeckLink).toHaveAttribute("href", "/decks/col_ch4_vocab");
    expect(childDeckLink).not.toHaveAttribute("data-entity");
    expect(childDeckLink.querySelector(".entity-stamp")).toBeNull();

    // All tab renders expandable kanji group with trailing seal, direct kanji specimen link, and sibling disclosure controls.
    const expandBtn = await screen.findByRole("button", { name: "Expand 桜" });
    expect(expandBtn).toHaveAttribute("aria-expanded", "false");
    const kanjiSpecimenLink = screen.getByRole("link", { name: "Open 桜 in Lexicon" });
    expect(kanjiSpecimenLink).toHaveAttribute("href", "/lexicon/kanji/k_sakura?deck=col_ch4");
    expect(expandBtn.contains(kanjiSpecimenLink)).toBe(false);
    expect(screen.getByText("1 vocab")).toBeInTheDocument();
    expect(screen.getByText("オウ、はな.びら")).toBeInTheDocument();
    const radicalLink = screen.getByRole("link", { name: /Bottom water/ });
    expect(radicalLink.closest("[data-entity]")).toHaveAttribute("data-entity", "radical");
    expect(radicalLink.querySelector(".collection-radical-slug")).toHaveTextContent("bottom-water");
    expect(container.querySelectorAll(".deck-trail-seal .entity-stamp").length).toBeGreaterThan(0);
    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();

    // Clicking the line (readings/title area) expands the attached vocab subrow, and chevron collapses it.
    fireEvent.click(screen.getByText("オウ、はな.びら"));
    expect(expandBtn).toHaveAttribute("aria-expanded", "true");
    const subLink = await screen.findByRole("link", { name: /cherry/ });
    expect(subLink).toHaveAttribute("href", "/lexicon/vocab/voc_sakuranbo?deck=col_ch4");
    fireEvent.click(expandBtn);
    expect(expandBtn).toHaveAttribute("aria-expanded", "false");
    fireEvent.click(screen.getByText("cherry blossom"));
    expect(expandBtn).toHaveAttribute("aria-expanded", "true");

    // Filter bar: homogeneous Kanji tab omits trailing seals and uses flat links.
    const filterGroup = screen.getByRole("group", { name: "Filter deck items" });
    fireEvent.click(within(filterGroup).getByRole("button", { name: "Kanji" }));
    const kanjiLink = await screen.findByRole("link", { name: /cherry blossom/ });
    expect(kanjiLink).toHaveAttribute("href", "/lexicon/kanji/k_sakura?deck=col_ch4");
    expect(container.querySelectorAll(".deck-trail-seal")).toHaveLength(0);

    // Filter bar: homogeneous Vocab tab omits trailing seals and displays "Under 桜" chip.
    fireEvent.click(within(filterGroup).getByRole("button", { name: "Vocab" }));
    const vocabLink = await screen.findByRole("link", { name: /cherry/ });
    expect(vocabLink).toHaveAttribute("href", "/lexicon/vocab/voc_sakuranbo?deck=col_ch4");
    expect(within(vocabLink).getByText("Under 桜")).toBeInTheDocument();
    expect(container.querySelectorAll(".deck-trail-seal")).toHaveLength(0);

    // Prev / Next sibling footer nav
    expect(screen.getByRole("link", { name: /Previous: Chapter 3/ })).toHaveAttribute(
      "href",
      "/decks/col_ch3",
    );
    expect(screen.getByRole("link", { name: /Next: Chapter 5/ })).toHaveAttribute(
      "href",
      "/decks/col_ch5",
    );

    // Enrolling from the header targets the root deck, shows toast, removes Enroll (<= 3 direct controls), and displays the enrolled SRS panel.
    fireEvent.click(enrollBtn);
    await waitFor(() => {
      expect(enrolledRootPath).toBe("col_genki");
    });
    expect(enrolledBody).toEqual({ status: "active" });
    const toastRegion = screen.getByRole("region", { name: "Notifications" });
    expect(await within(toastRegion).findByText("Added Genki I to Study")).toBeInTheDocument();
    await waitFor(() => {
      expect(
        within(headerActions).queryByRole("button", { name: "Add to Study" }),
      ).not.toBeInTheDocument();
    });
    expect(
      headerActions.querySelectorAll(":scope > a, :scope > button").length,
    ).toBeLessThanOrEqual(3);
    expect(container.querySelector(".srs-deck-panel")).not.toBeNull();
    const mastheadMeta = container.querySelector(".collection-card-meta") as HTMLElement;
    const srsPanel = container.querySelector(".srs-deck-panel") as HTMLElement;
    const deckDesc = container.querySelector(".collection-view-description") as HTMLElement;
    expect(
      mastheadMeta.compareDocumentPosition(srsPanel) & Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy();
    expect(
      srsPanel.compareDocumentPosition(deckDesc) & Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy();
    expect(await screen.findByText("Studying")).toHaveClass("badge", "badge-success");
    expect(await screen.findByRole("button", { name: "Learn" })).toHaveClass("btn-primary");

    // Open More actions overflow menu -> verify Remove from Study (neutral) and divider precede Delete, then trigger Delete error inside ConfirmDialog
    fireEvent.click(within(headerActions).getByRole("button", { name: "More actions" }));
    const overflowMenu = screen.getByRole("menu", { name: "More actions" });
    const removeFromStudy = within(overflowMenu).getByRole("menuitem", {
      name: "Remove from Study",
    });
    expect(removeFromStudy).not.toHaveAttribute("data-variant", "danger");
    const menuDivider = overflowMenu.querySelector("hr.momiji-menu-divider");
    const deleteItem = within(overflowMenu).getByRole("menuitem", { name: "Delete" });
    expect(menuDivider).not.toBeNull();
    expect(
      (menuDivider?.compareDocumentPosition(deleteItem) ?? 0) & Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy();
    fireEvent.click(deleteItem);
    const confirmDialog = await screen.findByRole("dialog", { name: "Delete deck?" });
    fireEvent.click(within(confirmDialog).getByRole("button", { name: "Delete" }));
    expect(await within(confirmDialog).findByRole("alert")).toHaveTextContent(
      "Too many attempts. Please wait a moment and try again.",
    );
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

  it("renders XSS title, description, and entry name strictly as text, withholds edit UI when canEdit=false, and passes axe", async () => {
    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/study/sessions", () => HttpResponse.json({ items: [], total: 0 })),
      http.get("*/api/v1/collections/col_ro", () =>
        HttpResponse.json(
          makeDetail({
            id: "col_ro",
            title: XSS.title,
            description: apiRichDoc(XSS.description),
            permissions: { ...READ_ONLY_PERMISSIONS },
          }),
        ),
      ),
      http.get("*/api/v1/collections/col_ro/items", () =>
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

  it("renders kana-first vocab deck items with duplicate reading suppressed and passes axe", async () => {
    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/study/sessions", () => HttpResponse.json({ items: [], total: 0 })),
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
                effectiveMeanings: [],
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
    );

    const { container } = await renderDecksRoutes("/decks/col_vocab");
    expect(await screen.findByRole("button", { name: "Vocab" })).toBeInTheDocument();
    const link = await screen.findByRole("link", { name: /delicious/ });
    expect(link).toHaveAttribute("href", "/lexicon/vocab/voc_oishii?deck=col_vocab");
    // Kana-first reading omitted from subtitle.
    expect(link.querySelector(".deck-vocab-reading-plain")).toBeNull();
    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();
  });

  it("keeps Load more visible and shows partial count when paginated Vocab filter has 0 vocab on page 1", async () => {
    const page1Kanji = makeItem({
      position: 0,
      entry: {
        ...makeItem().entry,
        id: "k_sakura",
        character: "桜",
        displayName: "cherry blossom",
      },
    });
    const page2Vocab = makeSakuraVocab("k_sakura");

    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/study/sessions", () => HttpResponse.json({ items: [], total: 0 })),
      http.get("*/api/v1/collections/col_paged", () =>
        HttpResponse.json(makeDetail({ id: "col_paged", title: "Paged Deck", itemCount: 2 })),
      ),
      http.get("*/api/v1/collections/col_paged/items", ({ request }) => {
        const url = new URL(request.url);
        const cursor = url.searchParams.get("cursor");
        if (cursor === "page_2") {
          return HttpResponse.json({ items: [page2Vocab], total: 2 });
        }
        return HttpResponse.json({ items: [page1Kanji], total: 2, nextCursor: "page_2" });
      }),
    );

    await renderDecksRoutes("/decks/col_paged");
    const filterGroup = await screen.findByRole("group", { name: "Filter deck items" });
    fireEvent.click(within(filterGroup).getByRole("button", { name: "Vocab" }));

    expect(await screen.findByText("0 vocab found in 1 of 2 entries")).toBeInTheDocument();
    expect(screen.queryByText("No entries yet")).not.toBeInTheDocument();
    expect(screen.queryByText("Showing 0 of 0")).not.toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "Load more" }));
    const vocabLink = await screen.findByRole("link", { name: /cherry/ });
    expect(within(vocabLink).getByText("Under 桜")).toBeInTheDocument();
    expect(screen.getByText("Showing 1 of 1")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Load more" })).not.toBeInTheDocument();
  });

  it("hides Practice deck for empty decks, shows active resume bar without deck title, and opens StudyLaunchDialog with empty_cards error", async () => {
    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/collections/col_empty", () =>
        HttpResponse.json(
          makeDetail({
            id: "col_empty",
            title: "Empty Deck",
            itemCount: 0,
            totalItemCount: 0,
            childCount: 0,
            children: [],
          }),
        ),
      ),
      http.get("*/api/v1/collections/col_empty/items", () =>
        HttpResponse.json({ items: [], total: 0 }),
      ),
      http.get("*/api/v1/study/sessions", () => HttpResponse.json({ items: [], total: 0 })),
    );

    await renderDecksRoutes("/decks/col_empty");
    expect(await screen.findByRole("heading", { name: "Empty Deck" })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Practice deck" })).not.toBeInTheDocument();
    expect(
      screen.queryByRole("heading", { name: "Practice session in progress" }),
    ).not.toBeInTheDocument();

    cleanup();

    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/collections/col_rad", () =>
        HttpResponse.json(
          makeDetail({
            id: "col_rad",
            title: "Radicals Only",
            itemCount: 1,
            totalItemCount: 1,
            childCount: 0,
            children: [],
          }),
        ),
      ),
      http.get("*/api/v1/collections/col_rad/items", () =>
        HttpResponse.json({ items: [], total: 0 }),
      ),
      http.get("*/api/v1/study/sessions", () =>
        HttpResponse.json({
          items: [
            {
              id: "ses_col_rad",
              kind: "adhoc",
              status: "active",
              order: "deck_interleaved",
              retryMissed: true,
              cardTypes: ["kanji_meaning"],
              settings: {
                modality: "typed",
                meaningStrictness: "any_one",
                readingStrictness: "count_shown",
                okuriganaMode: "guided",
              },
              source: {
                kind: "collection",
                collectionId: "col_rad",
                collectionTitle: "Hidden Title On View",
                includeSubcollections: false,
                activeLocale: "en",
              },
              progress: {
                totalCards: 8,
                clearedCards: 2,
                failedCards: 0,
                remainingCards: 6,
                firstTryCorrectCards: 2,
                totalAttempts: 2,
                accuracy: 1,
              },
              createdAt: "2026-12-22T10:00:00Z",
              updatedAt: "2026-12-22T10:05:00Z",
              lastActivityAt: "2026-12-22T10:05:00Z",
              completedAt: null,
              expiresAt: "2026-12-29T10:00:00Z",
            },
          ],
          total: 1,
        }),
      ),
      http.post("*/api/v1/study/sessions", () =>
        HttpResponse.json(
          {
            code: "validation.failed",
            message: "Validation failed",
            issues: [{ field: "source", code: "study.session.empty_cards" }],
          },
          { status: 422 },
        ),
      ),
    );

    const { container } = await renderDecksRoutes("/decks/col_rad");
    expect(await screen.findByRole("heading", { name: "Radicals Only" })).toBeInTheDocument();
    const resumeBar = await screen.findByRole("region", { name: "Practice session in progress" });
    expect(within(resumeBar).getByText("02 / 08 completed")).toBeInTheDocument();
    expect(within(resumeBar).queryByText("Hidden Title On View")).not.toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "Practice deck" }));
    const dialog = await screen.findByRole("dialog", { name: "Practice deck" });
    expect(within(dialog).queryByLabelText("Include nested decks")).not.toBeInTheDocument();
    fireEvent.click(within(dialog).getByRole("button", { name: "Start practice" }));
    expect(await within(dialog).findByRole("alert")).toHaveTextContent(
      "No eligible practice cards could be generated from this source.",
    );
    expect(await axe(container)).toHaveNoViolations();
  });

  it("renders Built from vs Vocabulary sub-bands in All tab and In <kanji> radical chips in Radicals tab", async () => {
    const standaloneRad = makeItem({
      position: 0,
      parentEntryId: null,
      parentRole: null,
      entry: {
        id: "r_ki",
        kind: "radical",
        character: "木",
        slug: "tree",
        displayName: "Tree",
        strokeCount: 4,
        jlptLevel: null,
        positions: [],
        meanings: [{ text: "Tree", isPrimary: true, sortOrder: 0 }],
        readings: [],
      },
    });
    const parentKanji = makeItem({
      position: 1,
      parentEntryId: null,
      parentRole: null,
      entry: {
        ...makeItem().entry,
        id: "k_sakura",
        character: "桜",
        displayName: "cherry blossom",
      },
    });
    const attachedRad = makeItem({
      position: 2,
      parentEntryId: "k_sakura",
      parentRole: "component",
      entry: {
        id: "r_woman",
        kind: "radical",
        character: "女",
        slug: "woman",
        displayName: "Woman",
        strokeCount: 3,
        jlptLevel: null,
        positions: [],
        meanings: [{ text: "Woman", isPrimary: true, sortOrder: 0 }],
        readings: [],
      },
    });
    const attachedVocab = makeSakuraVocab("k_sakura");

    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/study/sessions", () => HttpResponse.json({ items: [], total: 0 })),
      http.get("*/api/v1/collections/col_comp", () =>
        HttpResponse.json(
          makeDetail({
            id: "col_comp",
            title: "Component Nesting Deck",
            itemCount: 4,
            totalItemCount: 4,
            childCount: 0,
            children: [],
          }),
        ),
      ),
      http.get("*/api/v1/collections/col_comp/items", () =>
        HttpResponse.json({
          items: [standaloneRad, parentKanji, attachedRad, attachedVocab],
          total: 4,
        }),
      ),
    );

    const { container } = await renderDecksRoutes("/decks/col_comp");
    const expandBtn = await screen.findByRole("button", { name: "Expand 桜" });
    expect(screen.getByText("1 component")).toBeInTheDocument();
    expect(screen.getByText("1 vocab")).toBeInTheDocument();

    fireEvent.click(expandBtn);
    const panel = document.getElementById("learner-kanji-panel-k_sakura") as HTMLElement;
    const subbands = panel.querySelectorAll<HTMLElement>(".deck-subband");
    expect(subbands).toHaveLength(2);
    expect(within(subbands[0] as HTMLElement).getByText("Built from")).toBeInTheDocument();
    expect(within(subbands[0] as HTMLElement).getByRole("link", { name: /Woman/ })).toHaveAttribute(
      "href",
      "/lexicon/radicals/r_woman?deck=col_comp",
    );
    expect(within(subbands[1] as HTMLElement).getByText("Vocabulary")).toBeInTheDocument();
    expect(
      within(subbands[1] as HTMLElement).getByRole("link", { name: /cherry/ }),
    ).toHaveAttribute("href", "/lexicon/vocab/voc_sakuranbo?deck=col_comp");
    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();

    // Radicals tab shows standalone Tree (no badge) and nested Woman with "In 桜" badge, no trailing seals
    const filterGroup = screen.getByRole("group", { name: "Filter deck items" });
    fireEvent.click(within(filterGroup).getByRole("button", { name: "Radicals" }));
    const treeLink = await screen.findByRole("link", { name: /Tree/ });
    expect(within(treeLink).queryByText(/In /)).not.toBeInTheDocument();
    const womanLink = screen.getByRole("link", { name: /Woman/ });
    expect(womanLink).toHaveAttribute("href", "/lexicon/radicals/r_woman?deck=col_comp");
    expect(within(womanLink).getByText("In 桜")).toBeInTheDocument();
    expect(container.querySelectorAll(".deck-trail-seal")).toHaveLength(0);
    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();
  });

  it("renders deck-resolved effectiveDisplayName and effectiveMeanings across kanji, radical, component, and vocab rows", async () => {
    const baseOverlay = makeItem().overlaySummary;
    const standaloneRad = makeItem({
      position: 0,
      parentEntryId: null,
      parentRole: null,
      entry: {
        id: "r_ki",
        kind: "radical",
        character: "木",
        slug: "tree",
        displayName: "Canonical Tree",
        strokeCount: 4,
        jlptLevel: null,
        positions: [],
        meanings: [{ text: "Canonical Tree", isPrimary: true, sortOrder: 0 }],
        readings: [],
      },
      overlaySummary: {
        ...baseOverlay,
        hasOverlay: true,
        effectiveDisplayName: "Deck Baum",
        effectiveMeanings: ["Deck Baum"],
      },
    });
    const parentKanji = makeItem({
      position: 1,
      parentEntryId: null,
      parentRole: null,
      entry: {
        ...makeItem().entry,
        id: "k_sakura",
        character: "桜",
        displayName: "Canonical Cherry Blossom",
      },
      overlaySummary: {
        ...baseOverlay,
        hasOverlay: true,
        effectiveDisplayName: "Deck Kirschblüte",
        effectiveMeanings: ["Deck Kirschblüte"],
      },
    });
    const attachedRad = makeItem({
      position: 2,
      parentEntryId: "k_sakura",
      parentRole: "component",
      entry: {
        id: "r_woman",
        kind: "radical",
        character: "女",
        slug: "woman",
        displayName: "Canonical Woman",
        strokeCount: 3,
        jlptLevel: null,
        positions: [],
        meanings: [{ text: "Canonical Woman", isPrimary: true, sortOrder: 0 }],
        readings: [],
      },
      overlaySummary: {
        ...baseOverlay,
        hasOverlay: true,
        effectiveDisplayName: "Deck Frau",
        effectiveMeanings: ["Deck Frau"],
      },
    });
    const baseVocab = makeSakuraVocab("k_sakura");
    const attachedVocab = makeItem({
      ...baseVocab,
      overlaySummary: {
        ...baseVocab.overlaySummary,
        hasOverlay: true,
        effectiveDisplayName: "Deck Kirsche",
        effectiveMeanings: ["Deck Kirsche", "Süßkirsche"],
      },
    });

    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/study/sessions", () => HttpResponse.json({ items: [], total: 0 })),
      http.get("*/api/v1/collections/col_override", () =>
        HttpResponse.json(
          makeDetail({
            id: "col_override",
            title: "Override Deck",
            itemCount: 4,
            totalItemCount: 4,
            childCount: 0,
            children: [],
          }),
        ),
      ),
      http.get("*/api/v1/collections/col_override/items", () =>
        HttpResponse.json({
          items: [standaloneRad, parentKanji, attachedRad, attachedVocab],
          total: 4,
        }),
      ),
    );

    await renderDecksRoutes("/decks/col_override");

    // All tab: standalone radical + parent kanji group row use effectiveDisplayName
    expect(await screen.findByText("Deck Baum")).toBeInTheDocument();
    expect(screen.queryByText("Canonical Tree")).not.toBeInTheDocument();
    expect(screen.getByText("Deck Kirschblüte")).toBeInTheDocument();
    expect(screen.queryByText("Canonical Cherry Blossom")).not.toBeInTheDocument();

    // Expanding parent kanji reveals Built from component and Vocabulary sub-rows with deck overrides
    fireEvent.click(screen.getByRole("button", { name: "Expand 桜" }));
    const panel = document.getElementById("learner-kanji-panel-k_sakura") as HTMLElement;
    expect(within(panel).getByText("Deck Frau")).toBeInTheDocument();
    expect(within(panel).queryByText("Canonical Woman")).not.toBeInTheDocument();
    expect(within(panel).getByText("Deck Kirsche; Süßkirsche")).toBeInTheDocument();
    expect(within(panel).queryByText("cherry")).not.toBeInTheDocument();

    // Homogeneous Kanji tab uses DeckLearnerKanjiFlatRow with effectiveDisplayName
    const filterGroup = screen.getByRole("group", { name: "Filter deck items" });
    fireEvent.click(within(filterGroup).getByRole("button", { name: "Kanji" }));
    expect(await screen.findByRole("link", { name: /Deck Kirschblüte/ })).toBeInTheDocument();
    expect(screen.queryByText("Canonical Cherry Blossom")).not.toBeInTheDocument();

    // Homogeneous Vocab tab uses DeckStandaloneVocabRow with effectiveMeanings
    fireEvent.click(within(filterGroup).getByRole("button", { name: "Vocab" }));
    expect(
      await screen.findByRole("link", { name: /Deck Kirsche; Süßkirsche/ }),
    ).toBeInTheDocument();
    expect(screen.queryByText("cherry")).not.toBeInTheDocument();

    // Homogeneous Radicals tab uses DeckRadicalRow with effectiveDisplayName
    fireEvent.click(within(filterGroup).getByRole("button", { name: "Radicals" }));
    expect(await screen.findByRole("link", { name: /Deck Baum/ })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: /Deck Frau/ })).toBeInTheDocument();
    expect(screen.queryByText("Canonical Tree")).not.toBeInTheDocument();
    expect(screen.queryByText("Canonical Woman")).not.toBeInTheDocument();
  });

  it("exports deck JSON from the overflow menu and gates Import nested deck by edit permission and maxDepth", async () => {
    const createObjectURL = vi
      .spyOn(URL, "createObjectURL")
      .mockReturnValue("blob:https://example.test/exported");
    vi.spyOn(URL, "revokeObjectURL").mockImplementation(() => {});
    let clickedDownload = "";
    const anchorClick = vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(function (
      this: HTMLAnchorElement,
    ) {
      clickedDownload = this.download;
    });

    let exportedRequests = 0;
    let shouldFailExport = false;
    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/study/sessions", () => HttpResponse.json({ items: [], total: 0 })),
      http.get("*/api/v1/collections/col_export", () =>
        HttpResponse.json(
          makeDetail({
            id: "col_export",
            title: "JLPT N5: Core",
            depth: 0,
            itemCount: 0,
            totalItemCount: 0,
            childCount: 0,
            children: [],
          }),
        ),
      ),
      http.get("*/api/v1/collections/col_export/items", () =>
        HttpResponse.json({ items: [], total: 0 }),
      ),
      http.get("*/api/v1/collections/col_export/export", () => {
        exportedRequests += 1;
        if (shouldFailExport) {
          return HttpResponse.json({ code: "internal_error", message: "Boom" }, { status: 500 });
        }
        return HttpResponse.json({
          format: "momiji.deck.v1",
          exportedAt: "2026-12-30T00:00:00Z",
          deck: { title: "JLPT N5: Core", items: [], children: [] },
        });
      }),
    );

    await renderDecksRoutes("/decks/col_export");
    expect(await screen.findByRole("heading", { name: "JLPT N5: Core" })).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "More actions" }));
    const exportItem = await screen.findByRole("menuitem", { name: "Export JSON" });
    expect(screen.getByRole("menuitem", { name: "Import nested deck" })).toBeInTheDocument();

    fireEvent.click(exportItem);
    await waitFor(() => {
      expect(exportedRequests).toBe(1);
    });
    expect(createObjectURL).toHaveBeenCalledTimes(1);
    expect(anchorClick).toHaveBeenCalledTimes(1);
    expect(clickedDownload).toBe("JLPT-N5-Core.momiji-deck.json");
    const toastRegion = screen.getByRole("region", { name: "Notifications" });
    expect(await within(toastRegion).findByText('Exported "JLPT N5: Core".')).toBeInTheDocument();

    // Failed export surfaces export_failed_toast.
    shouldFailExport = true;
    fireEvent.click(screen.getByRole("button", { name: "More actions" }));
    fireEvent.click(await screen.findByRole("menuitem", { name: "Export JSON" }));
    expect(await within(toastRegion).findByText("Could not export deck.")).toBeInTheDocument();

    // Opening Import nested deck launches sub-deck ImportCollectionDialog.
    fireEvent.click(screen.getByRole("button", { name: "More actions" }));
    fireEvent.click(await screen.findByRole("menuitem", { name: "Import nested deck" }));
    expect(
      await screen.findByRole("dialog", { name: 'Import deck into "JLPT N5: Core"' }),
    ).toBeInTheDocument();

    // At depth === 5 (maxDepth), Import nested deck is hidden.
    cleanup();
    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/study/sessions", () => HttpResponse.json({ items: [], total: 0 })),
      http.get("*/api/v1/collections/col_deep", () =>
        HttpResponse.json(
          makeDetail({
            id: "col_deep",
            title: "Deep Leaf",
            depth: 5,
            itemCount: 0,
            totalItemCount: 0,
            childCount: 0,
            children: [],
          }),
        ),
      ),
      http.get("*/api/v1/collections/col_deep/items", () =>
        HttpResponse.json({ items: [], total: 0 }),
      ),
    );

    await renderDecksRoutes("/decks/col_deep");
    expect(await screen.findByRole("heading", { name: "Deep Leaf" })).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "More actions" }));
    expect(await screen.findByRole("menuitem", { name: "Export JSON" })).toBeInTheDocument();
    expect(screen.queryByRole("menuitem", { name: "Import nested deck" })).not.toBeInTheDocument();

    // Permission gating: canClone=false hides Export JSON; canEdit=false hides Import nested deck.
    cleanup();
    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/study/sessions", () => HttpResponse.json({ items: [], total: 0 })),
      http.get("*/api/v1/collections/col_no_clone", () =>
        HttpResponse.json(
          makeDetail({
            id: "col_no_clone",
            title: "Editor No Clone",
            depth: 0,
            itemCount: 0,
            totalItemCount: 0,
            childCount: 0,
            children: [],
            permissions: {
              canEdit: true,
              canDelete: false,
              canManageMembers: false,
              canChangeVisibility: false,
              canSubscribe: false,
              canClone: false,
            },
          }),
        ),
      ),
      http.get("*/api/v1/collections/col_no_clone/items", () =>
        HttpResponse.json({ items: [], total: 0 }),
      ),
    );

    await renderDecksRoutes("/decks/col_no_clone");
    expect(await screen.findByRole("heading", { name: "Editor No Clone" })).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "More actions" }));
    expect(await screen.findByRole("menuitem", { name: "Import nested deck" })).toBeInTheDocument();
    expect(screen.queryByRole("menuitem", { name: "Export JSON" })).not.toBeInTheDocument();

    cleanup();
    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/study/sessions", () => HttpResponse.json({ items: [], total: 0 })),
      http.get("*/api/v1/collections/col_clone_only", () =>
        HttpResponse.json(
          makeDetail({
            id: "col_clone_only",
            title: "Viewer Clone Only",
            depth: 0,
            itemCount: 0,
            totalItemCount: 0,
            childCount: 0,
            children: [],
            permissions: {
              canEdit: false,
              canDelete: false,
              canManageMembers: false,
              canChangeVisibility: false,
              canSubscribe: true,
              canClone: true,
            },
          }),
        ),
      ),
      http.get("*/api/v1/collections/col_clone_only/items", () =>
        HttpResponse.json({ items: [], total: 0 }),
      ),
    );

    await renderDecksRoutes("/decks/col_clone_only");
    expect(await screen.findByRole("heading", { name: "Viewer Clone Only" })).toBeInTheDocument();
    expect(
      screen.getByRole("button", { name: "Subscribe" }).querySelector("svg.icon-sm"),
    ).not.toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "More actions" }));
    expect(await screen.findByRole("menuitem", { name: "Export JSON" })).toBeInTheDocument();
    expect(screen.queryByRole("menuitem", { name: "Import nested deck" })).not.toBeInTheDocument();
  });
});
