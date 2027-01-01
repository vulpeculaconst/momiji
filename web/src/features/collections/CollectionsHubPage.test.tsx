import { cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { setupMswServer } from "../../__tests__/mswServer";
import * as downloadJsonMod from "../../lib/downloadJson";
import {
  apiRichDoc,
  expectNoInjectedMarkup,
  installCollectionsMatchMediaStub,
  jsonResponse,
  makeDetail,
  makeSummary,
  mswApiError,
  mswAuthHandlers,
  renderDecksRoutes,
  XSS,
} from "./collectionsTestHarness";

const server = setupMswServer();

describe("CollectionsHubPage", () => {
  beforeEach(() => {
    installCollectionsMatchMediaStub();
  });

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  it("renders CollectionsHubPage scope tabs, neutral Subscribed badge, concise Clear, 1-step Create Modal with collapsed More options, and capability gating", async () => {
    let role: "user" | "curator" = "user";
    const createPayloads: Array<Record<string, unknown>> = [];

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
            globalRole: role,
            mustChangePassword: false,
            capabilities:
              role === "curator" ? ["lexicon.read", "collections.publish"] : ["lexicon.read"],
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        if (url.includes("/api/v1/collections?") && method === "GET") {
          return jsonResponse({
            items: [
              makeSummary({
                id: "col_sub",
                title: "Genki I",
                isSubscribed: true,
                childCount: 2,
                itemCount: 25,
                permissions: {
                  canEdit: false,
                  canDelete: false,
                  canManageMembers: false,
                  canChangeVisibility: false,
                  canSubscribe: true,
                  canClone: true,
                },
              }),
            ],
            total: 1,
          });
        }
        if (url.endsWith("/api/v1/collections") && method === "POST") {
          const rawBody =
            input instanceof Request ? await input.clone().text() : String(init?.body ?? "{}");
          createPayloads.push(JSON.parse(rawBody) as Record<string, unknown>);
          return jsonResponse(makeDetail({ id: "col_new", title: "Spring Deck" }), 201);
        }
        if (url.includes("/api/v1/collections/col_new/items")) {
          return jsonResponse({ items: [], total: 0 });
        }
        if (url.includes("/api/v1/collections/col_new")) {
          return jsonResponse(makeDetail({ id: "col_new", title: "Spring Deck" }));
        }
        if (url.includes("/api/v1/srs/enrollments")) {
          return jsonResponse({ items: [] });
        }
        if (url.includes("/api/v1/study/sessions")) {
          return jsonResponse({ items: [], total: 0 });
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    const { container } = await renderDecksRoutes("/decks?q=genki");
    expect(await screen.findByRole("heading", { name: "Decks" })).toBeInTheDocument();
    expect(await screen.findByText("Genki I")).toBeInTheDocument();
    expect(screen.getByText("2 decks · 25 entries")).toBeInTheDocument();

    // F9: Subscribed badge must NOT use .chip-phonetic (indigo is reserved for phonetics).
    const cardBadges = container.querySelector(".collection-card-badges") as HTMLElement;
    const subscribedChip = within(cardBadges).getByText("Subscribed");
    expect(subscribedChip.closest(".chip")).not.toHaveClass("chip-phonetic");

    // 5 scope tabs rendered, All selected by default; no All|Decks|Courses filter.
    expect(screen.getByRole("tab", { name: /^All\b/ })).toHaveAttribute("aria-selected", "true");
    expect(screen.queryByRole("tab", { name: "Courses" })).not.toBeInTheDocument();

    // Clear resets query.
    fireEvent.click(screen.getByRole("button", { name: "Clear filters" }));
    expect(screen.getByRole("searchbox", { name: "Search decks" })).toHaveValue("");

    // Normal user without collections.publish does not see Visibility SegmentedControl inside More options.
    fireEvent.click(screen.getByRole("button", { name: "New deck" }));
    let dialog = await screen.findByRole("dialog", { name: "Create deck" });
    expect(within(dialog).getByLabelText("Title")).toBeInTheDocument();
    const details = dialog.querySelector("details") as HTMLDetailsElement;
    expect(details).toBeInTheDocument();
    expect(details.open).toBe(false);
    expect(
      within(dialog).queryByRole("radiogroup", { name: "Visibility" }),
    ).not.toBeInTheDocument();

    fireEvent.click(within(dialog).getByRole("button", { name: "Cancel" }));
    expect(container.querySelector(".dialog")).not.toBeInTheDocument();

    cleanup();
    role = "curator";
    await renderDecksRoutes("/decks");
    await screen.findByRole("heading", { name: "Decks" });

    fireEvent.click(screen.getByRole("button", { name: "New deck" }));
    dialog = await screen.findByRole("dialog", { name: "Create deck" });
    fireEvent.change(within(dialog).getByLabelText("Title"), {
      target: { value: "Spring Deck" },
    });

    // Open collapsed "More options" and pick Published + Direct components.
    const moreToggle = within(dialog).getByText("More options");
    fireEvent.click(moreToggle);
    const visGroup = within(dialog).getByRole("radiogroup", { name: "Visibility" });
    fireEvent.click(within(visGroup).getByRole("radio", { name: "Published" }));
    const compGroup = within(dialog).getByRole("radiogroup", {
      name: "Component kanji & radicals",
    });
    fireEvent.click(within(compGroup).getByRole("radio", { name: /Direct/ }));

    fireEvent.click(within(dialog).getByRole("button", { name: "Create deck" }));

    await waitFor(() => {
      expect(createPayloads).toHaveLength(1);
    });
    expect(createPayloads[0]).toMatchObject({
      title: "Spring Deck",
      visibility: "published",
      settings: {
        defaultIncludeComponents: "direct",
        defaultSkipEarlierItems: true,
      },
    });
    await waitFor(() => {
      expect(screen.getByTestId("router-location")).toHaveTextContent("/decks/col_new");
    });
    expect(screen.queryByText("Study Libraries")).not.toBeInTheDocument();
    expect((await screen.findAllByText('Created "Spring Deck".')).length).toBeGreaterThanOrEqual(1);
  });

  it("renders per-tab stationery empty illustrations when unfiltered and FallenLeavesIllustration when filtered", async () => {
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
        if (url.includes("/api/v1/collections?")) {
          return jsonResponse({ items: [], total: 0 });
        }
        if (url.includes("/api/v1/srs/enrollments")) {
          return jsonResponse({ items: [] });
        }
        if (url.includes("/api/v1/study/sessions")) {
          return jsonResponse({ items: [], total: 0 });
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    const { container } = await renderDecksRoutes("/decks");
    expect(await screen.findByRole("heading", { name: "No decks yet" })).toBeInTheDocument();
    expect(container.querySelector('[data-illustration="wahon"]')).toBeInTheDocument();

    fireEvent.click(screen.getByRole("tab", { name: "Shared" }));
    expect(
      await screen.findByRole("heading", { name: "Nothing shared with you yet" }),
    ).toBeInTheDocument();
    expect(container.querySelector('[data-illustration="shared"]')).toBeInTheDocument();

    fireEvent.click(screen.getByRole("tab", { name: "Subscribed" }));
    expect(
      await screen.findByRole("heading", { name: "No subscriptions yet" }),
    ).toBeInTheDocument();
    expect(container.querySelector('[data-illustration="subscribed"]')).toBeInTheDocument();

    fireEvent.click(screen.getByRole("tab", { name: "Published" }));
    expect(
      await screen.findByRole("heading", { name: "No published decks yet" }),
    ).toBeInTheDocument();
    expect(container.querySelector('[data-illustration="published"]')).toBeInTheDocument();

    cleanup();
    const filteredRender = await renderDecksRoutes("/decks?q=nonexistent");
    expect(await screen.findByRole("heading", { name: "No matching decks" })).toBeInTheDocument();
    expect(filteredRender.container.querySelector(".momiji-fallen-leaves")).toBeInTheDocument();
  });
});

describe("CollectionsHubPage accessibility & security", () => {
  beforeEach(() => {
    installCollectionsMatchMediaStub();
  });

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("has no axe violations for scope tabs with XSS-laden cards and the open Create modal; payloads render as text", async () => {
    const user = userEvent.setup();
    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/study/sessions", () => HttpResponse.json({ items: [], total: 0 })),
      http.get("*/api/v1/srs/enrollments", () => HttpResponse.json({ items: [] })),
      http.get("*/api/v1/collections", () =>
        HttpResponse.json({
          items: [
            makeSummary({
              id: "col_xss",
              title: XSS.title,
              description: apiRichDoc(XSS.description),
            }),
          ],
          total: 1,
        }),
      ),
    );

    const { container } = await renderDecksRoutes("/decks");
    expect(await screen.findByText(XSS.title)).toBeInTheDocument();
    expect(screen.getByText(XSS.description)).toBeInTheDocument();
    expect(screen.getByRole("tablist")).toBeInTheDocument();
    expectNoInjectedMarkup(container);
    expect(await axe(container)).toHaveNoViolations();

    await user.click(screen.getByRole("tab", { name: "Shared" }));
    await waitFor(() => {
      expect(screen.getByRole("tab", { name: /^Shared\b/ })).toHaveAttribute(
        "aria-selected",
        "true",
      );
    });
    expect(await axe(container)).toHaveNoViolations();

    await user.click(screen.getByRole("button", { name: "New deck" }));
    const dialog = await screen.findByRole("dialog", { name: "Create deck" });
    await user.click(within(dialog).getByText("More options"));
    expect(await axe(container)).toHaveNoViolations();
    expectNoInjectedMarkup(container);
  });

  it("fails closed on 403: shows an alert without stale deck data and passes axe", async () => {
    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/study/sessions", () => HttpResponse.json({ items: [], total: 0 })),
      http.get("*/api/v1/srs/enrollments", () => HttpResponse.json({ items: [] })),
      http.get("*/api/v1/collections", () => mswApiError(403, "auth.forbidden")),
    );

    const { container } = await renderDecksRoutes("/decks");
    expect(await screen.findByRole("alert")).toBeInTheDocument();
    expect(screen.queryByText("JLPT N5 Foundation")).not.toBeInTheDocument();
    expect(screen.queryByRole("link", { name: /JLPT/ })).not.toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
  });

  it("fails closed on 401: redirects to login and never renders protected decks", async () => {
    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/study/sessions", () => HttpResponse.json({ items: [], total: 0 })),
      http.get("*/api/v1/srs/enrollments", () => HttpResponse.json({ items: [] })),
      http.get("*/api/v1/collections", () => mswApiError(401, "auth.unauthorized")),
    );

    await renderDecksRoutes("/decks");
    await waitFor(() => {
      expect(screen.getByTestId("router-location")).toHaveTextContent(/^\/login/);
    });
    expect(screen.queryByRole("heading", { name: "Decks" })).not.toBeInTheDocument();
    expect(screen.queryByText("JLPT N5 Foundation")).not.toBeInTheDocument();
  });

  it("renders top ActivePracticeSessionsBar with deck title above tabs and discards cleanly", async () => {
    const user = userEvent.setup();
    let abandoned = false;
    const activeSession = {
      id: "ses_hub_1",
      kind: "adhoc" as const,
      status: "active" as const,
      order: "deck_interleaved" as const,
      retryMissed: true,
      cardTypes: ["kanji_meaning" as const, "kanji_reading" as const],
      settings: {
        modality: "typed" as const,
        meaningStrictness: "any_one" as const,
        readingStrictness: "count_shown" as const,
        okuriganaMode: "guided" as const,
      },
      source: {
        kind: "collection" as const,
        collectionId: "col_root",
        collectionTitle: "Genki I Chapter 3",
        includeSubcollections: false,
        activeLocale: "en",
      },
      progress: {
        totalCards: 16,
        clearedCards: 5,
        failedCards: 0,
        remainingCards: 11,
        firstTryCorrectCards: 4,
        totalAttempts: 6,
        accuracy: 0.8,
      },
      createdAt: "2026-12-22T10:00:00Z",
      updatedAt: "2026-12-22T10:05:00Z",
      lastActivityAt: "2026-12-22T10:05:00Z",
      completedAt: null,
      expiresAt: "2026-12-29T10:00:00Z",
    };

    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/srs/enrollments", () => HttpResponse.json({ items: [] })),
      http.get("*/api/v1/collections", () =>
        HttpResponse.json({
          items: [makeSummary()],
          total: 1,
        }),
      ),
      http.get("*/api/v1/study/sessions", () =>
        HttpResponse.json({
          items: abandoned ? [] : [activeSession],
          total: abandoned ? 0 : 1,
        }),
      ),
      http.post("*/api/v1/study/sessions/ses_hub_1/abandon", () => {
        abandoned = true;
        return HttpResponse.json({
          ...activeSession,
          status: "abandoned",
          completedAt: "2026-12-22T10:10:00Z",
          currentCard: null,
          upcomingCards: [],
        });
      }),
    );

    const { container } = await renderDecksRoutes("/decks");
    const resumeHeading = await screen.findByRole("heading", {
      name: "Practice session in progress",
    });
    const tablist = screen.getByRole("tablist");
    expect(
      resumeHeading.compareDocumentPosition(tablist) & Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy();

    expect(screen.getByText("Genki I Chapter 3")).toBeInTheDocument();
    expect(screen.getByText("05 / 16 completed")).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Resume practice" })).toHaveAttribute(
      "href",
      "/study/ses_hub_1",
    );
    expect(container.querySelectorAll("[style]:not(.toast)")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();

    await user.click(screen.getByRole("button", { name: "Discard session" }));
    await waitFor(() => {
      expect(
        screen.queryByRole("heading", { name: "Practice session in progress" }),
      ).not.toBeInTheDocument();
    });
  });

  it("renders contextual Enroll/Practice/Edit rail by deck state, handles enrolled badges, and launches /study/:sessionId", async () => {
    const user = userEvent.setup();
    const createRequests: Array<Record<string, unknown>> = [];

    const parentDeck = makeSummary({
      id: "col_parent",
      title: "Genki I",
      childCount: 2,
      itemCount: 24,
    });
    const pausedDeck = makeSummary({
      id: "col_paused",
      title: "Core Kana",
      childCount: 0,
      itemCount: 10,
    });
    const unenrolledDeck = makeSummary({
      id: "col_unenrolled",
      title: "JLPT N4",
      childCount: 0,
      itemCount: 12,
    });
    const emptyEditableDeck = makeSummary({
      id: "col_empty",
      title: "Scratchpad",
      childCount: 0,
      itemCount: 0,
    });
    const emptyReadOnlyDeck = makeSummary({
      id: "col_empty_ro",
      title: "Empty ReadOnly",
      childCount: 1,
      itemCount: 0,
      permissions: {
        canEdit: false,
        canDelete: false,
        canManageMembers: false,
        canChangeVisibility: false,
        canSubscribe: false,
        canClone: false,
      },
    });

    const parentActiveSession = {
      id: "ses_parent_1",
      kind: "adhoc" as const,
      status: "active" as const,
      order: "shuffled_interleaved" as const,
      retryMissed: true,
      cardTypes: ["kanji_meaning" as const],
      settings: {
        modality: "typed" as const,
        meaningStrictness: "any_one" as const,
        readingStrictness: "count_shown" as const,
        okuriganaMode: "guided" as const,
      },
      source: {
        kind: "collection" as const,
        collectionId: "col_parent",
        collectionTitle: "Genki I",
        includeSubcollections: true,
        activeLocale: "en",
      },
      progress: {
        totalCards: 10,
        clearedCards: 3,
        failedCards: 0,
        remainingCards: 7,
        firstTryCorrectCards: 3,
        totalAttempts: 3,
        accuracy: 1,
      },
      createdAt: "2026-12-22T10:00:00Z",
      updatedAt: "2026-12-22T10:05:00Z",
      lastActivityAt: "2026-12-22T10:05:00Z",
      completedAt: null,
      expiresAt: "2026-12-29T10:00:00Z",
    };

    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/collections", () =>
        HttpResponse.json({
          items: [parentDeck, pausedDeck, unenrolledDeck, emptyEditableDeck, emptyReadOnlyDeck],
          total: 5,
        }),
      ),
      http.get("*/api/v1/srs/enrollments", () =>
        HttpResponse.json({
          items: [
            {
              rootCollectionId: "col_parent",
              title: "Genki I",
              accessible: true,
              status: "active",
              priority: 0,
              dailyNewFacetsLimit: null,
              localeOverride: null,
              primaryLocale: "en",
              enabledLocales: ["en"],
              overrideCardTypes: false,
              enabledCardTypes: [],
              effectiveCardTypes: ["kanji_meaning"],
              createdAt: "2026-12-22T10:00:00Z",
              updatedAt: "2026-12-22T10:00:00Z",
            },
            {
              rootCollectionId: "col_paused",
              title: "Core Kana",
              accessible: true,
              status: "paused",
              priority: 1,
              dailyNewFacetsLimit: null,
              localeOverride: null,
              primaryLocale: "en",
              enabledLocales: ["en"],
              overrideCardTypes: false,
              enabledCardTypes: [],
              effectiveCardTypes: ["kanji_meaning"],
              createdAt: "2026-12-22T10:00:00Z",
              updatedAt: "2026-12-22T10:00:00Z",
            },
          ],
        }),
      ),
      http.get("*/api/v1/study/sessions", () =>
        HttpResponse.json({
          items: [parentActiveSession],
          total: 1,
        }),
      ),
      http.post("*/api/v1/study/sessions", async ({ request }) => {
        const body = (await request.json()) as Record<string, unknown>;
        createRequests.push(body);
        return HttpResponse.json(
          {
            ...parentActiveSession,
            id: "ses_new_hub",
            currentCard: null,
            upcomingCards: [],
          },
          { status: 201 },
        );
      }),
    );

    const { container } = await renderDecksRoutes("/decks");

    // Enrolled active deck: Enrolled badge + inline Practice; omitted from overflow menu.
    const parentBtn = await screen.findByRole("button", { name: "Practice Genki I" });
    expect(parentBtn).toHaveClass("btn", "btn-secondary");
    expect(parentBtn.closest("a")).toBeNull();
    const parentRow = parentBtn.closest("li") as HTMLElement;
    expect(within(parentRow).getByText("Studying")).toHaveClass("badge", "badge-success");
    await user.click(within(parentRow).getByRole("button", { name: "More actions for Genki I" }));
    expect(screen.queryByRole("menuitem", { name: "Practice" })).not.toBeInTheDocument();
    expect(screen.getByRole("menuitem", { name: "Edit" })).toHaveAttribute(
      "href",
      "/decks/col_parent/edit",
    );
    await user.keyboard("{Escape}");

    // Enrolled paused deck: Paused badge + inline Practice.
    const pausedBtn = screen.getByRole("button", { name: "Practice Core Kana" });
    const pausedRow = pausedBtn.closest("li") as HTMLElement;
    expect(within(pausedRow).getByText("Paused")).toHaveClass("badge");

    // Unenrolled deck: inline Add to Study + Practice inside overflow menu.
    const enrollBtn = screen.getByRole("button", { name: "Add JLPT N4 to Study" });
    expect(enrollBtn).toHaveClass("btn", "btn-secondary");
    const unenrolledRow = enrollBtn.closest("li") as HTMLElement;
    await user.click(
      within(unenrolledRow).getByRole("button", { name: "More actions for JLPT N4" }),
    );
    expect(screen.getByRole("menuitem", { name: "Practice" })).toBeInTheDocument();
    await user.keyboard("{Escape}");

    // Empty editable deck: inline Edit link, no Enroll/Practice, no duplicate Edit in overflow menu.
    const emptyEditLink = screen.getByRole("link", { name: "Edit Scratchpad" });
    expect(emptyEditLink).toHaveAttribute("href", "/decks/col_empty/edit");
    const emptyRow = emptyEditLink.closest("li") as HTMLElement;
    expect(within(emptyRow).queryByRole("button", { name: /Practice/ })).not.toBeInTheDocument();
    expect(within(emptyRow).queryByRole("button", { name: /Enroll/ })).not.toBeInTheDocument();
    await user.click(within(emptyRow).getByRole("button", { name: "More actions for Scratchpad" }));
    expect(screen.queryByRole("menuitem", { name: "Edit" })).not.toBeInTheDocument();
    await user.keyboard("{Escape}");

    // Empty read-only deck: zero inline buttons and no overflow trigger.
    const emptyRoLink = screen.getByRole("link", { name: /Empty ReadOnly/ });
    const emptyRoRow = emptyRoLink.closest("li") as HTMLElement;
    expect(within(emptyRoRow).queryByRole("button")).not.toBeInTheDocument();

    // New deck remains the sole visible primary button on the hub; Import deck is secondary.
    const primaryButtons = screen
      .getAllByRole("button")
      .filter((btn) => btn.classList.contains("btn-primary"));
    expect(primaryButtons).toHaveLength(1);
    expect(primaryButtons[0]).toHaveTextContent("New deck");
    const importBtn = screen.getByRole("button", { name: "Import deck" });
    expect(importBtn).toHaveClass("btn", "btn-secondary");

    await user.click(importBtn);
    const importDialog = await screen.findByRole("dialog", { name: "Import deck" });
    expect(importDialog).toBeInTheDocument();
    await user.click(within(importDialog).getByRole("button", { name: "Cancel" }));
    await waitFor(() => {
      expect(screen.queryByRole("dialog", { name: "Import deck" })).not.toBeInTheDocument();
    });

    expect(container.querySelectorAll("[style]:not(.toast)")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();

    // Clicking Practice opens StudyLaunchDialog without navigating via the row link.
    await user.click(parentBtn);
    const dialog = await screen.findByRole("dialog", { name: "Practice deck" });
    expect(screen.getByTestId("router-location")).toHaveTextContent("/decks");
    expect(within(dialog).getByText("03 / 10 completed")).toBeInTheDocument();
    expect(within(dialog).getByLabelText("Include nested decks")).toBeChecked();
    expect(await axe(container)).toHaveNoViolations();

    // Submitting creates the session and navigates to /study/:sessionId.
    await user.click(within(dialog).getByRole("button", { name: "Start practice" }));
    await waitFor(() => {
      expect(createRequests).toHaveLength(1);
    });
    expect(createRequests[0]).toMatchObject({
      source: {
        kind: "collection",
        collectionId: "col_parent",
        includeSubcollections: true,
      },
    });
    await waitFor(() => {
      expect(screen.getByTestId("router-location")).toHaveTextContent("/study/ses_new_hub");
    });
  });

  it("enrolls a deck inline without disabling siblings, preserves focus, and offers Go to Study toast action", async () => {
    const user = userEvent.setup();
    let enrolledA = false;
    let resolveEnroll!: () => void;
    const enrollGate = new Promise<void>((resolve) => {
      resolveEnroll = resolve;
    });
    const enrollPayloads: Array<{ id: string; body: Record<string, unknown> }> = [];

    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/study/sessions", () => HttpResponse.json({ items: [], total: 0 })),
      http.get("*/api/v1/collections", () =>
        HttpResponse.json({
          items: [
            makeSummary({ id: "col_a", title: "Deck A", itemCount: 10 }),
            makeSummary({ id: "col_b", title: "Deck B", itemCount: 8 }),
          ],
          total: 2,
        }),
      ),
      http.get("*/api/v1/srs/enrollments", () =>
        HttpResponse.json({
          items: enrolledA
            ? [
                {
                  rootCollectionId: "col_a",
                  title: "Deck A",
                  accessible: true,
                  status: "active",
                  priority: 0,
                  dailyNewFacetsLimit: null,
                  localeOverride: null,
                  primaryLocale: "en",
                  enabledLocales: ["en"],
                  overrideCardTypes: false,
                  enabledCardTypes: [],
                  effectiveCardTypes: ["kanji_meaning"],
                  createdAt: "2026-12-22T10:00:00Z",
                  updatedAt: "2026-12-22T10:00:00Z",
                },
              ]
            : [],
        }),
      ),
      http.put("*/api/v1/srs/enrollments/:collectionId", async ({ params, request }) => {
        const body = (await request.json()) as Record<string, unknown>;
        enrollPayloads.push({ id: String(params.collectionId), body });
        await enrollGate;
        enrolledA = true;
        return HttpResponse.json({
          rootCollectionId: String(params.collectionId),
          title: "Deck A",
          accessible: true,
          status: "active",
          priority: 0,
          dailyNewFacetsLimit: null,
          localeOverride: null,
          primaryLocale: "en",
          enabledLocales: ["en"],
          overrideCardTypes: false,
          enabledCardTypes: [],
          effectiveCardTypes: ["kanji_meaning"],
          createdAt: "2026-12-22T10:00:00Z",
          updatedAt: "2026-12-22T10:00:00Z",
        });
      }),
    );

    await renderDecksRoutes("/decks");
    const enrollA = await screen.findByRole("button", { name: "Add Deck A to Study" });
    const enrollB = screen.getByRole("button", { name: "Add Deck B to Study" });

    enrollA.focus();
    await user.click(enrollA);

    // Per-row pending state: Deck A shows Adding… disabled; Deck B stays enabled.
    await waitFor(() => {
      expect(enrollA).toBeDisabled();
      expect(enrollA).toHaveTextContent("Adding…");
    });
    expect(enrollB).not.toBeDisabled();

    resolveEnroll();

    const practiceA = await screen.findByRole("button", { name: "Practice Deck A" });
    expect(enrollPayloads).toEqual([{ id: "col_a", body: { status: "active" } }]);
    const rowA = practiceA.closest("li") as HTMLElement;
    expect(within(rowA).getByText("Studying")).toHaveClass("badge", "badge-success");
    await waitFor(() => {
      expect(document.activeElement).toBe(practiceA);
    });

    const toastRegion = screen.getByRole("region", { name: "Notifications" });
    expect(within(toastRegion).getByText("Added Deck A to Study")).toBeInTheDocument();
    await user.click(within(toastRegion).getByRole("button", { name: "Go to Study" }));
    await waitFor(() => {
      expect(screen.getByTestId("router-location")).toHaveTextContent(/^\/$/);
    });
  });

  it("shows loading placeholder while enrollments load and falls back to inline Practice on enrollment error", async () => {
    let releaseEnrollments!: () => void;
    const enrollmentsGate = new Promise<void>((resolve) => {
      releaseEnrollments = resolve;
    });
    let shouldFail = false;

    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/study/sessions", () => HttpResponse.json({ items: [], total: 0 })),
      http.get("*/api/v1/collections", () =>
        HttpResponse.json({
          items: [makeSummary({ id: "col_load", title: "Loading Deck", itemCount: 5 })],
          total: 1,
        }),
      ),
      http.get("*/api/v1/srs/enrollments", async () => {
        await enrollmentsGate;
        if (shouldFail) {
          return HttpResponse.json({ code: "internal", message: "Oops" }, { status: 500 });
        }
        return HttpResponse.json({ items: [] });
      }),
    );

    const { container } = await renderDecksRoutes("/decks");
    expect(await screen.findByText("Loading Deck")).toBeInTheDocument();
    expect(container.querySelector(".collection-card-action-placeholder")).toBeInTheDocument();
    expect(
      screen.queryByRole("button", { name: /Add Loading Deck to Study/ }),
    ).not.toBeInTheDocument();

    shouldFail = true;
    releaseEnrollments();

    expect(
      await screen.findByRole("button", { name: "Practice Loading Deck" }),
    ).toBeInTheDocument();
    expect(container.querySelector(".collection-card-action-placeholder")).not.toBeInTheDocument();
  });

  it("supports all overflow menu actions on /decks, restores focus on modal close, and preserves filters on delete", async () => {
    const user = userEvent.setup();
    const downloadSpy = vi.spyOn(downloadJsonMod, "downloadJsonFile").mockImplementation(() => {});
    let exportFail = false;
    let deletedA = false;
    let subState = false;
    const srsHits = { enrollments: 0 };

    const deckA = makeSummary({
      id: "col_a",
      title: "Alpha Deck",
      childCount: 1,
      itemCount: 10,
      isSubscribed: false,
      permissions: {
        canEdit: true,
        canDelete: true,
        canManageMembers: true,
        canChangeVisibility: true,
        canSubscribe: true,
        canClone: true,
      },
    });
    const deckB = makeSummary({
      id: "col_b",
      title: "Beta Deck",
      childCount: 0,
      itemCount: 6,
      permissions: {
        canEdit: true,
        canDelete: true,
        canManageMembers: false,
        canChangeVisibility: false,
        canSubscribe: false,
        canClone: false,
      },
    });

    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/study/sessions", () => HttpResponse.json({ items: [], total: 0 })),
      http.get("*/api/v1/srs/enrollments", () => {
        srsHits.enrollments += 1;
        return HttpResponse.json({ items: [] });
      }),
      http.get("*/api/v1/collections", () =>
        HttpResponse.json({
          items: deletedA ? [deckB] : [{ ...deckA, isSubscribed: subState }, deckB],
          total: deletedA ? 1 : 2,
        }),
      ),
      http.get("*/api/v1/collections/col_a/members", () => HttpResponse.json({ items: [] })),
      http.get("*/api/v1/collections/col_a/external-kanji", () =>
        HttpResponse.json({ externalKanjiCount: 0, affectedVocabCount: 0, items: [] }),
      ),
      http.put("*/api/v1/collections/col_a/subscription", () => {
        subState = true;
        return HttpResponse.json({ collectionId: "col_a", subscribedAt: "2027-01-01T00:00:00Z" });
      }),
      http.delete("*/api/v1/collections/col_a/subscription", () => {
        subState = false;
        return new HttpResponse(null, { status: 204 });
      }),
      http.get("*/api/v1/collections/col_a/export", () => {
        if (exportFail) {
          return HttpResponse.json({ code: "internal", message: "Export failed" }, { status: 500 });
        }
        return HttpResponse.json({
          format: "momiji.deck.v1",
          exportedAt: "2027-01-01T00:00:00Z",
          root: { title: "Alpha Deck", description: null, settings: {}, items: [], children: [] },
        });
      }),
      http.delete("*/api/v1/collections/col_a", () => {
        deletedA = true;
        return new Response(null, { status: 204 });
      }),
    );

    const { container } = await renderDecksRoutes("/decks?scope=mine&q=deck");
    const triggerA = await screen.findByRole("button", { name: "More actions for Alpha Deck" });

    // Share modal opens and closing restores focus to Alpha Deck's ⋮ trigger.
    await user.click(triggerA);
    await user.click(screen.getByRole("menuitem", { name: "Share" }));
    const shareDialog = await screen.findByRole("dialog", { name: "Share deck" });
    await user.click(within(shareDialog).getByRole("button", { name: "Done" }));
    await waitFor(() => {
      expect(screen.queryByRole("dialog", { name: "Share deck" })).not.toBeInTheDocument();
      expect(document.activeElement).toBe(triggerA);
    });

    // Subscribe & Unsubscribe toggle with toasts.
    await user.click(triggerA);
    await user.click(screen.getByRole("menuitem", { name: "Subscribe" }));
    const toastRegion = await screen.findByRole("region", { name: "Notifications" });
    expect(await within(toastRegion).findByText('Subscribed to "Alpha Deck".')).toBeInTheDocument();
    await user.click(triggerA);
    await user.click(await screen.findByRole("menuitem", { name: "Unsubscribe" }));
    expect(
      await within(toastRegion).findByText('Unsubscribed from "Alpha Deck".'),
    ).toBeInTheDocument();

    // Clone modal opens.
    await user.click(triggerA);
    await user.click(screen.getByRole("menuitem", { name: "Clone" }));
    const cloneDialog = await screen.findByRole("dialog", { name: "Clone deck" });
    await user.click(within(cloneDialog).getByRole("button", { name: "Cancel" }));
    await waitFor(() => {
      expect(screen.queryByRole("dialog", { name: "Clone deck" })).not.toBeInTheDocument();
    });

    // Export JSON success & failure toasts.
    await user.click(triggerA);
    await user.click(screen.getByRole("menuitem", { name: "Export JSON" }));
    await waitFor(() => {
      expect(downloadSpy).toHaveBeenCalledTimes(1);
    });
    expect(await within(toastRegion).findByText('Exported "Alpha Deck".')).toBeInTheDocument();

    exportFail = true;
    await user.click(triggerA);
    await user.click(screen.getByRole("menuitem", { name: "Export JSON" }));
    expect(await within(toastRegion).findByText("Could not export deck.")).toBeInTheDocument();

    // Import nested deck modal scoped to parentTitle.
    await user.click(triggerA);
    await user.click(screen.getByRole("menuitem", { name: "Import nested deck" }));
    const importSubDialog = await screen.findByRole("dialog", {
      name: 'Import deck into "Alpha Deck"',
    });
    await user.click(within(importSubDialog).getByRole("button", { name: "Cancel" }));
    await waitFor(() => {
      expect(
        screen.queryByRole("dialog", { name: 'Import deck into "Alpha Deck"' }),
      ).not.toBeInTheDocument();
    });

    // Delete nested root deck preserves ?scope=mine&q=deck, invalidates SRS queries, and focuses Beta Deck link.
    const hitsBeforeDelete = srsHits.enrollments;
    await user.click(triggerA);
    await user.click(screen.getByRole("menuitem", { name: "Delete" }));
    const deleteDialog = await screen.findByRole("dialog", { name: "Delete deck?" });
    expect(within(deleteDialog).getByText(/all nested decks/i)).toBeInTheDocument();
    await user.click(within(deleteDialog).getByRole("button", { name: "Delete" }));

    await waitFor(() => {
      expect(screen.queryByRole("link", { name: /Alpha Deck/ })).not.toBeInTheDocument();
    });
    expect(screen.getByTestId("router-location")).toHaveTextContent("/decks?scope=mine&q=deck");
    expect(srsHits.enrollments).toBeGreaterThan(hitsBeforeDelete);
    const betaLink = screen.getByRole("link", { name: /Beta Deck/ });
    await waitFor(() => {
      expect(document.activeElement).toBe(betaLink);
    });
    expect(container.querySelectorAll("[style]:not(.toast)")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();
  });

  it("un-enrolls an enrolled deck from the overflow menu with lazy unique-card count and error fallback", async () => {
    const user = userEvent.setup();
    let isEnrolled = true;
    let releaseSummary!: () => void;
    const summaryGate = new Promise<void>((resolve) => {
      releaseSummary = resolve;
    });
    let summaryHits = 0;
    let summaryShouldFail = false;
    const deleteCalls: string[] = [];

    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/study/sessions", () => HttpResponse.json({ items: [], total: 0 })),
      http.get("*/api/v1/collections", () =>
        HttpResponse.json({
          items: [makeSummary({ id: "col_enr", title: "Enrolled Deck", itemCount: 12 })],
          total: 1,
        }),
      ),
      http.get("*/api/v1/srs/enrollments", () =>
        HttpResponse.json({
          items: isEnrolled
            ? [
                {
                  rootCollectionId: "col_enr",
                  title: "Enrolled Deck",
                  accessible: true,
                  status: "active",
                  priority: 0,
                  dailyNewFacetsLimit: null,
                  localeOverride: null,
                  primaryLocale: "en",
                  enabledLocales: ["en"],
                  overrideCardTypes: false,
                  enabledCardTypes: [],
                  effectiveCardTypes: ["kanji_meaning"],
                  createdAt: "2026-12-22T10:00:00Z",
                  updatedAt: "2026-12-22T10:00:00Z",
                },
              ]
            : [],
        }),
      ),
      http.get("*/api/v1/srs/decks/col_enr/summary", async () => {
        summaryHits += 1;
        await summaryGate;
        if (summaryShouldFail) {
          return HttpResponse.json({ code: "internal", message: "Oops" }, { status: 500 });
        }
        return HttpResponse.json({
          collectionId: "col_enr",
          enrolled: true,
          enrollmentStatus: "active",
          totalEntries: 12,
          knownEntries: 2,
          learnedEntries: 2,
          inProgressEntries: 2,
          newEntries: 6,
          suspendedEntries: 0,
          dueReviewFacets: 3,
          newFacets: 6,
          uniqueActiveCardCount: 4,
        });
      }),
      http.delete("*/api/v1/srs/enrollments/col_enr", ({ request }) => {
        deleteCalls.push(request.url);
        isEnrolled = false;
        return new Response(null, { status: 204 });
      }),
    );

    const { container } = await renderDecksRoutes("/decks");
    const trigger = await screen.findByRole("button", {
      name: "More actions for Enrolled Deck",
    });
    // Zero upfront deck-summary requests before opening Remove from Study.
    expect(summaryHits).toBe(0);

    await user.click(trigger);
    await user.click(screen.getByRole("menuitem", { name: "Remove from Study" }));

    const dialog = await screen.findByRole("dialog", { name: "Remove from Study?" });
    expect(within(dialog).getByRole("status")).toHaveTextContent("Checking unique cards…");
    const confirmBtn = within(dialog).getByRole("button", { name: "Remove from Study" });
    expect(confirmBtn).toBeDisabled();

    releaseSummary();

    const checkbox = await within(dialog).findByRole("checkbox", {
      name: "Also suspend 4 unique cards",
    });
    expect(confirmBtn).not.toBeDisabled();
    await user.click(checkbox);
    await user.click(confirmBtn);

    await waitFor(() => {
      expect(deleteCalls).toHaveLength(1);
    });
    expect(deleteCalls[0]).toContain("suspendUnique=true");
    expect(
      await screen.findByRole("button", { name: "Add Enrolled Deck to Study" }),
    ).toBeInTheDocument();

    // Unenrolled deck no longer shows Remove from Study in ⋮.
    await user.click(trigger);
    expect(screen.queryByRole("menuitem", { name: "Remove from Study" })).not.toBeInTheDocument();
    await user.keyboard("{Escape}");

    // Confirm summary error still keeps Remove from Study usable with reassuring note + Retry.
    summaryShouldFail = true;
    isEnrolled = true;
    cleanup();
    await renderDecksRoutes("/decks");
    const trigger2 = await screen.findByRole("button", {
      name: "More actions for Enrolled Deck",
    });
    await user.click(trigger2);
    await user.click(screen.getByRole("menuitem", { name: "Remove from Study" }));
    const dialog2 = await screen.findByRole("dialog", { name: "Remove from Study?" });
    expect(await within(dialog2).findByRole("alert")).toBeInTheDocument();
    expect(within(dialog2).getByText(/Could not check deck-only cards/)).toBeInTheDocument();
    expect(within(dialog2).getByRole("button", { name: "Retry" })).toBeInTheDocument();
    expect(within(dialog2).getByRole("button", { name: "Remove from Study" })).not.toBeDisabled();
    expect(container.querySelectorAll("[style]:not(.toast)")).toHaveLength(0);
  });

  it("focuses the search input when deleting the last remaining deck and surfaces enroll/subscribe error toasts", async () => {
    const user = userEvent.setup();
    let deleted = false;

    server.use(
      ...mswAuthHandlers(),
      http.get("*/api/v1/study/sessions", () => HttpResponse.json({ items: [], total: 0 })),
      http.get("*/api/v1/srs/enrollments", () => HttpResponse.json({ items: [] })),
      http.get("*/api/v1/collections", () =>
        HttpResponse.json({
          items: deleted
            ? []
            : [
                makeSummary({
                  id: "col_only",
                  title: "Only Deck",
                  itemCount: 5,
                  childCount: 0,
                  permissions: {
                    canEdit: true,
                    canDelete: true,
                    canManageMembers: false,
                    canChangeVisibility: false,
                    canSubscribe: true,
                    canClone: false,
                  },
                }),
              ],
          total: deleted ? 0 : 1,
        }),
      ),
      http.put("*/api/v1/srs/enrollments/col_only", () =>
        HttpResponse.json({ code: "internal", message: "Nope" }, { status: 500 }),
      ),
      http.put("*/api/v1/collections/col_only/subscription", () =>
        HttpResponse.json({ code: "internal", message: "Nope" }, { status: 500 }),
      ),
      http.delete("*/api/v1/collections/col_only", () => {
        deleted = true;
        return new Response(null, { status: 204 });
      }),
    );

    await renderDecksRoutes("/decks");
    await user.click(await screen.findByRole("button", { name: "Add Only Deck to Study" }));
    const toastRegion = await screen.findByRole("region", { name: "Notifications" });
    expect(
      await within(toastRegion).findByText("Could not add deck to Study."),
    ).toBeInTheDocument();

    const trigger = screen.getByRole("button", { name: "More actions for Only Deck" });
    await user.click(trigger);
    await user.click(screen.getByRole("menuitem", { name: "Subscribe" }));
    expect(
      await within(toastRegion).findByText("Could not update subscription."),
    ).toBeInTheDocument();

    await user.click(trigger);
    await user.click(screen.getByRole("menuitem", { name: "Delete" }));
    const deleteDialog = await screen.findByRole("dialog", { name: "Delete deck?" });
    await user.click(within(deleteDialog).getByRole("button", { name: "Delete" }));

    const searchInput = screen.getByRole("searchbox", { name: "Search decks" });
    await waitFor(() => {
      expect(screen.queryByRole("link", { name: /Only Deck/ })).not.toBeInTheDocument();
      expect(document.activeElement).toBe(searchInput);
    });
  });
});
