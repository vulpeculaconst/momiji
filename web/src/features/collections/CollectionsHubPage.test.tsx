import { cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { setupMswServer } from "../../__tests__/mswServer";
import {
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
      http.get("*/api/v1/collections", () =>
        HttpResponse.json({
          items: [makeSummary({ id: "col_xss", title: XSS.title, description: XSS.description })],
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
      http.get("*/api/v1/collections", () => mswApiError(401, "auth.unauthorized")),
    );

    await renderDecksRoutes("/decks");
    await waitFor(() => {
      expect(screen.getByTestId("router-location")).toHaveTextContent(/^\/login/);
    });
    expect(screen.queryByRole("heading", { name: "Decks" })).not.toBeInTheDocument();
    expect(screen.queryByText("JLPT N5 Foundation")).not.toBeInTheDocument();
  });
});
