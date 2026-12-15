import "@testing-library/jest-dom/vitest";
import {
  ApiError,
  type CollectionDetailDTO,
  type CollectionItemDTO,
  type CollectionSummaryDTO,
} from "@momiji/core/api";
import { createI18nInstance } from "@momiji/core/i18n";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter, Route, Routes, useLocation } from "react-router";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ApiErrorBanner } from "../../lib/ApiErrorBanner";
import { ToastProvider } from "../../ui";
import { AuthProvider, RequireAuth } from "../auth";
import {
  AddToCollectionDialog,
  CloneCollectionDialog,
  CollectionEditPage,
  CollectionsHubPage,
  CollectionViewPage,
  ShareCollectionDialog,
} from "./index";

function jsonResponse(payload: unknown, status = 200): Response {
  return new Response(JSON.stringify(payload), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

function makeSummary(overrides: Partial<CollectionSummaryDTO> = {}): CollectionSummaryDTO {
  return {
    id: "col_root",
    title: "JLPT N5 Foundation",
    description: "Core beginner path",
    visibility: "published",
    publishedAt: "2026-12-13T00:00:00Z",
    owner: { id: "usr_1", username: "hana", displayName: "Hana Sato" },
    myRole: "",
    isSubscribed: false,
    itemCount: 48,
    childCount: 4,
    subscriberCount: 3,
    settings: {
      defaultIncludeComponents: "none",
      defaultSkipEarlierItems: true,
      learnerOverlayPolicy: {
        allowOverlays: true,
        allowReadings: true,
        allowMeanings: true,
        allowMnemonics: true,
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
      canManageMembers: true,
      canChangeVisibility: true,
      canSubscribe: false,
      canClone: true,
    },
    createdAt: "2026-12-13T00:00:00Z",
    updatedAt: "2026-12-13T09:00:00Z",
    ...overrides,
  };
}

function makeDetail(overrides: Partial<CollectionDetailDTO> = {}): CollectionDetailDTO {
  return {
    id: "col_root",
    title: "JLPT N5 Foundation",
    description: "Core beginner path",
    visibility: "private",
    publishedAt: null,
    owner: { id: "usr_1", username: "hana", displayName: "Hana Sato" },
    myRole: "",
    isSubscribed: false,
    applyPersonalOverlays: true,
    parentId: null,
    depth: 0,
    position: null,
    ancestors: [],
    itemCount: 1,
    totalItemCount: 3,
    childCount: 2,
    totalChildCount: 2,
    earlierCollectionCount: 0,
    subscriberCount: 0,
    children: [
      {
        id: "col_child_1",
        title: "Nature Radicals",
        description: "Elements",
        position: 0,
        itemCount: 1,
        totalItemCount: 1,
        childCount: 0,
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
        updatedAt: "2026-12-13T09:00:00Z",
      },
      {
        id: "col_child_2",
        title: "Motion Kanji",
        description: "",
        position: 1,
        itemCount: 1,
        totalItemCount: 1,
        childCount: 0,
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
        updatedAt: "2026-12-13T09:00:00Z",
      },
    ],
    settings: {
      defaultIncludeComponents: "none",
      defaultSkipEarlierItems: true,
      learnerOverlayPolicy: {
        allowOverlays: true,
        allowReadings: true,
        allowMeanings: true,
        allowMnemonics: true,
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
      canManageMembers: true,
      canChangeVisibility: true,
      canSubscribe: false,
      canClone: true,
    },
    createdAt: "2026-12-13T00:00:00Z",
    updatedAt: "2026-12-13T09:00:00Z",
    ...overrides,
  };
}

function makeItem(overrides: Partial<CollectionItemDTO> = {}): CollectionItemDTO {
  return {
    position: 0,
    note: "Spring tree",
    createdAt: "2026-12-13T08:00:00Z",
    updatedAt: "2026-12-13T09:00:00Z",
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
      readings: [
        { type: "on", reading: "オウ", okurigana: "", isPrimary: true, isJoyo: true, sortOrder: 0 },
        {
          type: "kun",
          reading: "さくら",
          okurigana: "",
          isPrimary: true,
          isJoyo: true,
          sortOrder: 1,
        },
      ],
    },
    overlaySummary: {
      hasOverlay: true,
      activeReadingCount: 1,
      totalReadingCount: 2,
      customReadings: [
        { readingType: "kun", reading: "はな", okurigana: "びら", isPrimary: false, sortOrder: 0 },
      ],
      hasMnemonic: false,
      hasNote: true,
    },
    ...overrides,
  };
}

function LocationProbe() {
  const location = useLocation();
  return <output data-testid="router-location">{`${location.pathname}${location.search}`}</output>;
}

async function renderDecksRoutes(initialEntry: string) {
  const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
  const qc = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });

  return render(
    <I18nextProvider i18n={i18n}>
      <QueryClientProvider client={qc}>
        <MemoryRouter initialEntries={[initialEntry]}>
          <ToastProvider>
            <AuthProvider>
              <LocationProbe />
              <Routes>
                <Route element={<RequireAuth />}>
                  <Route path="/decks" element={<CollectionsHubPage />} />
                  <Route path="/decks/:collectionId" element={<CollectionViewPage />} />
                  <Route path="/decks/:collectionId/edit" element={<CollectionEditPage />} />
                </Route>
              </Routes>
            </AuthProvider>
          </ToastProvider>
        </MemoryRouter>
      </QueryClientProvider>
    </I18nextProvider>,
  );
}

describe("Decks Feature UI", () => {
  beforeEach(() => {
    Object.defineProperty(window, "matchMedia", {
      writable: true,
      value: vi.fn().mockImplementation((query: string) => ({
        matches: false,
        media: query,
        addEventListener: vi.fn(),
        removeEventListener: vi.fn(),
      })),
    });
  });

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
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

  it("renders CollectionViewPage with ancestor breadcrumb, <=3 header controls, More actions Popover, child decks, ?deck= links, and sibling footer nav", async () => {
    const preferenceCalls: boolean[] = [];

    const childDetail = makeDetail({
      id: "col_ch4",
      title: "Chapter 4",
      parentId: "col_genki",
      depth: 1,
      position: 1,
      ancestors: [{ id: "col_genki", title: "Genki I", depth: 0 }],
      prevSibling: { id: "col_ch3", title: "Chapter 3", depth: 1 },
      nextSibling: { id: "col_ch5", title: "Chapter 5", depth: 1 },
      children: [
        {
          id: "col_ch4_vocab",
          title: "Week 1 Kanji",
          description: "Core trees",
          position: 0,
          itemCount: 3,
          totalItemCount: 3,
          childCount: 0,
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
          updatedAt: "2026-12-13T09:00:00Z",
        },
      ],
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
            globalRole: "user",
            mustChangePassword: false,
            capabilities: ["lexicon.read"],
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        if (url.includes("/api/v1/collections/col_ch4/preferences") && method === "PATCH") {
          const rawBody =
            input instanceof Request ? await input.clone().text() : String(init?.body ?? "{}");
          const parsed = JSON.parse(rawBody) as { applyPersonalOverlays: boolean };
          preferenceCalls.push(parsed.applyPersonalOverlays);
          childDetail.applyPersonalOverlays = parsed.applyPersonalOverlays;
          return jsonResponse({ applyPersonalOverlays: parsed.applyPersonalOverlays });
        }
        if (url.includes("/api/v1/collections/col_ch4/items")) {
          return jsonResponse({ items: [makeItem()], total: 1 });
        }
        if (url.includes("/api/v1/collections/col_ch4") && method === "DELETE") {
          return jsonResponse({ code: "rate_limited", message: "Delete blocked" }, 429);
        }
        if (url.includes("/api/v1/collections/col_ch4")) {
          return jsonResponse(childDetail);
        }
        if (url.endsWith("/api/v1/me/overlays/lookup")) {
          return jsonResponse({ items: [] });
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

    // Header actions: Edit + Share + More actions (overflow popover), <= 3 direct buttons/links.
    const headerActions = container.querySelector(".collections-head-actions") as HTMLElement;
    expect(
      headerActions.querySelectorAll(":scope > a, :scope > button").length,
    ).toBeLessThanOrEqual(3);
    expect(within(headerActions).getByRole("link", { name: "Edit" })).toHaveAttribute(
      "href",
      "/decks/col_ch4/edit",
    );
    expect(within(headerActions).getByRole("button", { name: "Share" })).toBeInTheDocument();

    // Child deck row + ?deck= item link
    expect(screen.getByRole("link", { name: /Week 1 Kanji/ })).toHaveAttribute(
      "href",
      "/decks/col_ch4_vocab",
    );
    expect(screen.getByRole("link", { name: /cherry blossom/ })).toHaveAttribute(
      "href",
      "/lexicon/kanji/k_sakura?deck=col_ch4",
    );

    // Prev / Next sibling footer nav
    expect(screen.getByRole("link", { name: /Previous: Chapter 3/ })).toHaveAttribute(
      "href",
      "/decks/col_ch3",
    );
    expect(screen.getByRole("link", { name: /Next: Chapter 5/ })).toHaveAttribute(
      "href",
      "/decks/col_ch5",
    );

    // Open More actions overflow menu -> toggle Apply my personal overlays & trigger Delete error inside ConfirmDialog
    fireEvent.click(within(headerActions).getByRole("button", { name: "More actions" }));
    const personalToggle = await screen.findByRole("checkbox", {
      name: "Apply my personal overlays",
    });
    expect(personalToggle).toBeChecked();
    fireEvent.click(personalToggle);
    await waitFor(() => {
      expect(preferenceCalls).toEqual([false]);
    });

    fireEvent.click(screen.getByRole("button", { name: "Delete" }));
    const confirmDialog = await screen.findByRole("dialog", { name: "Delete deck?" });
    fireEvent.click(within(confirmDialog).getByRole("button", { name: "Delete" }));
    expect(await within(confirmDialog).findByRole("alert")).toHaveTextContent(
      "Too many attempts. Please wait a moment and try again.",
    );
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
        learnerOverlayPolicy: {
          allowOverlays: null,
          allowReadings: null,
          allowMeanings: null,
          allowMnemonics: null,
        },
      },
      effectiveSettings: {
        defaultIncludeComponents: "direct",
        defaultSkipEarlierItems: true,
        learnerOverlayPolicy: {
          allowOverlays: true,
          allowReadings: true,
          allowMeanings: true,
          allowMnemonics: true,
        },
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
            deckNote: "Spring tree",
            deckOverlay: {
              meaningMnemonic: "",
              readingMnemonic: "",
              note: "Spring tree",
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
                  description: "",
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

    // Quick-Add: paste multiple kanji triggers "Add 2 matches" + Enter quick-add selects query text
    const quickInput = screen.getByRole("searchbox", {
      name: "Add kanji, radicals, or decks",
    }) as HTMLInputElement;
    const selectSpy = vi.spyOn(quickInput, "select");
    fireEvent.change(quickInput, { target: { value: "水木" } });

    expect(
      await screen.findByRole("button", { name: "Add 2 matches" }, { timeout: 3000 }),
    ).toBeInTheDocument();

    // Keyboard Enter adds highlighted item, fires toast, keeps focus, selects text
    fireEvent.keyDown(quickInput, { key: "Enter" });
    await waitFor(() => {
      expect(addPayloads.length).toBeGreaterThanOrEqual(1);
    });
    expect(selectSpy).toHaveBeenCalled();
    expect(
      (await screen.findAllByText(/Added 水 \(\+2 components, 1 skipped\)/)).length,
    ).toBeGreaterThanOrEqual(1);

    // Item row shows quiet overlay micro-summary + Customize modal + Move to deck modal
    expect(screen.getByText(/1\/2 readings · \+はな\.びら · Note/)).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: /^Customize\b/ }));
    const overlayModal = await screen.findByRole("dialog", {
      name: "Customize 桜 (cherry blossom) in deck",
    });
    const overlayFooter = overlayModal.querySelector(".modal-dialog-footer") as HTMLElement;
    expect(overlayFooter).toBeInTheDocument();
    expect(overlayFooter.closest("form")).toBeInTheDocument();
    expect(within(overlayFooter).getByRole("button", { name: "Save" })).toBeInTheDocument();
    expect(within(overlayFooter).getByRole("button", { name: "Cancel" })).toBeInTheDocument();
    fireEvent.change(await within(overlayModal).findByLabelText("Study note"), {
      target: { value: "Deck tree note" },
    });
    fireEvent.click(within(overlayFooter).getByRole("button", { name: "Save" }));
    await waitFor(() => {
      expect(putOverlayPayloads).toHaveLength(1);
    });
    expect(putOverlayPayloads[0]).toMatchObject({ note: "Deck tree note" });

    fireEvent.click(screen.getByRole("button", { name: /^Move to deck…/ }));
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
    expect(inheritCheckboxes).toHaveLength(2);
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
        learnerOverlayPolicy: {
          allowOverlays: null,
          allowReadings: null,
          allowMeanings: null,
          allowMnemonics: null,
        },
      },
    });
  });

  it("renders AddToCollectionDialog with indented tree decks, deck-defaulted Components popover, and toast-only outcome", async () => {
    const addRequests: Array<{ deckId: string; body: Record<string, unknown> }> = [];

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
            globalRole: "user",
            mustChangePassword: false,
            capabilities: ["lexicon.read"],
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        if (url.includes("/api/v1/collections?") && method === "GET") {
          return jsonResponse({
            items: [makeSummary({ id: "col_genki", title: "Genki I", childCount: 1 })],
            total: 1,
          });
        }
        if (url.includes("/api/v1/collections/col_genki") && method === "GET") {
          return jsonResponse(
            makeDetail({
              id: "col_genki",
              title: "Genki I",
              children: [
                {
                  id: "col_lesson1",
                  title: "Lesson 1",
                  description: "",
                  position: 0,
                  itemCount: 0,
                  totalItemCount: 0,
                  childCount: 0,
                  settings: {
                    defaultIncludeComponents: "recursive",
                    defaultSkipEarlierItems: true,
                    learnerOverlayPolicy: {
                      allowOverlays: null,
                      allowReadings: null,
                      allowMeanings: null,
                      allowMnemonics: null,
                    },
                  },
                  effectiveSettings: {
                    defaultIncludeComponents: "recursive",
                    defaultSkipEarlierItems: true,
                    learnerOverlayPolicy: {
                      allowOverlays: true,
                      allowReadings: true,
                      allowMeanings: true,
                      allowMnemonics: true,
                    },
                  },
                  updatedAt: "2026-12-13T09:00:00Z",
                },
              ],
            }),
          );
        }
        if (url.includes("/api/v1/collections/col_lesson1/items") && method === "POST") {
          const rawBody =
            input instanceof Request ? await input.clone().text() : String(init?.body ?? "{}");
          addRequests.push({
            deckId: "col_lesson1",
            body: JSON.parse(rawBody) as Record<string, unknown>,
          });
          return jsonResponse({
            added: [
              { entryId: "k_sakura", kind: "kanji", addedAsComponent: false },
              { entryId: "k_comp_1", kind: "kanji", addedAsComponent: true },
              { entryId: "rad_comp_2", kind: "radical", addedAsComponent: true },
            ],
            addedCount: 3,
            skippedAlreadyPresentCount: 0,
            skippedEarlierCount: 0,
            skippedAlreadyPresent: [],
            skippedCoveredByEarlierItems: [],
          });
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    const qc = new QueryClient({
      defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
    });

    const onClose = vi.fn();
    render(
      <I18nextProvider i18n={i18n}>
        <QueryClientProvider client={qc}>
          <ToastProvider>
            <AddToCollectionDialog
              open={true}
              onClose={onClose}
              entryId="k_sakura"
              entryKind="kanji"
              entryLabel="桜 (cherry blossom)"
            />
          </ToastProvider>
        </QueryClientProvider>
      </I18nextProvider>,
    );

    const dialog = await screen.findByRole("dialog", { name: "Add to deck" });
    fireEvent.click(within(dialog).getByRole("button", { name: "New deck" }));
    expect(dialog.querySelectorAll(".btn-primary")).toHaveLength(1);
    const inlineCreateForm = dialog.querySelector(".collection-add-child-form") as HTMLElement;
    fireEvent.click(within(inlineCreateForm).getByRole("button", { name: "Cancel" }));

    const lessonBtn = await within(dialog).findByRole("button", { name: /Lesson 1/ });
    fireEvent.click(lessonBtn);

    // Default component inclusion updates to the chosen deck's effectiveSettings ("All nested")
    expect(
      within(dialog).getByRole("button", { name: /Components: All nested/ }),
    ).toBeInTheDocument();

    fireEvent.click(within(dialog).getByRole("button", { name: "Add" }));
    await waitFor(() => {
      expect(addRequests).toHaveLength(1);
    });
    expect(addRequests[0]).toEqual({
      deckId: "col_lesson1",
      body: {
        entries: [{ entryId: "k_sakura" }],
        includeComponents: "recursive",
        skipEarlierItems: true,
      },
    });
    expect(onClose).toHaveBeenCalled();
    expect(
      (await screen.findAllByText(/Added 桜 \(cherry blossom\)/)).length,
    ).toBeGreaterThanOrEqual(1);
  });

  it("renders ShareCollectionDialog role pickers, field-level username error handling, and resets on reopen", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        const method = init?.method ?? (input instanceof Request ? input.method : "GET");
        if (url.endsWith("/api/v1/collections/col_1/members") && method === "GET") {
          return jsonResponse({
            items: [
              {
                userId: "usr_2",
                username: "ken",
                displayName: "Ken",
                role: "viewer",
                createdAt: "2026-12-13T00:00:00Z",
              },
            ],
          });
        }
        if (url.endsWith("/api/v1/collections/col_1/members") && method === "POST") {
          return jsonResponse(
            {
              code: "validation.failed",
              message: "Invalid member input",
              issues: [
                {
                  field: "username",
                  code: "collection.member.user_unavailable",
                },
              ],
            },
            422,
          );
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    const qc = new QueryClient({
      defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
    });

    const onClose = vi.fn();
    const { rerender } = render(
      <I18nextProvider i18n={i18n}>
        <QueryClientProvider client={qc}>
          <ToastProvider>
            <ShareCollectionDialog
              open={true}
              onClose={onClose}
              collectionId="col_1"
              collectionTitle="Genki I"
            />
          </ToastProvider>
        </QueryClientProvider>
      </I18nextProvider>,
    );

    const dialog = await screen.findByRole("dialog", { name: "Share deck" });
    expect(await within(dialog).findByText("@ken")).toBeInTheDocument();

    fireEvent.change(within(dialog).getByLabelText("Username"), { target: { value: "ghost" } });
    const inviteButton = within(dialog).getByRole("button", { name: "Add member" });
    expect(inviteButton.querySelector("svg")).toBeNull();
    fireEvent.click(inviteButton);

    expect(
      await within(dialog).findByText("No active user was found with that username."),
    ).toBeInTheDocument();

    rerender(
      <I18nextProvider i18n={i18n}>
        <QueryClientProvider client={qc}>
          <ToastProvider>
            <ShareCollectionDialog
              open={false}
              onClose={onClose}
              collectionId="col_1"
              collectionTitle="Genki I"
            />
          </ToastProvider>
        </QueryClientProvider>
      </I18nextProvider>,
    );
    rerender(
      <I18nextProvider i18n={i18n}>
        <QueryClientProvider client={qc}>
          <ToastProvider>
            <ShareCollectionDialog
              open={true}
              onClose={onClose}
              collectionId="col_1"
              collectionTitle="Genki I"
            />
          </ToastProvider>
        </QueryClientProvider>
      </I18nextProvider>,
    );

    const reopened = await screen.findByRole("dialog", { name: "Share deck" });
    expect(
      within(reopened).queryByText("No active user was found with that username."),
    ).not.toBeInTheDocument();
  });

  it("splits highlighted vs unhighlighted validation issues in ApiErrorBanner and supports CloneCollectionDialog field errors", async () => {
    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    const qc = new QueryClient({
      defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
    });

    const err = new ApiError({
      status: 422,
      code: "validation.failed",
      message: "Raw backend fallback",
      issues: [
        { field: "title", code: "collection.title.required" },
        { field: "unknownField", code: "collection.text.invalid" },
      ],
    });

    vi.stubGlobal(
      "fetch",
      vi.fn(async () =>
        jsonResponse(
          {
            code: err.code,
            message: err.message,
            details: { errors: err.issues },
          },
          422,
        ),
      ),
    );

    render(
      <I18nextProvider i18n={i18n}>
        <QueryClientProvider client={qc}>
          <MemoryRouter>
            <ApiErrorBanner error={err} namespace="collections" highlightedFields={["title"]} />
            <CloneCollectionDialog
              open={true}
              onClose={vi.fn()}
              collectionId="col_1"
              initialTitle="Source Deck"
              initialDescription=""
            />
          </MemoryRouter>
        </QueryClientProvider>
      </I18nextProvider>,
    );

    expect(screen.queryByText("Title is required.")).not.toBeInTheDocument();
    expect(screen.getByText(/Text contains unsupported control/)).toBeInTheDocument();
    expect(await screen.findByRole("dialog", { name: "Clone deck" })).toBeInTheDocument();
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

  it("covers ReorderControls PUT /children/order & /items/order + aria-live, QuickAddBar Components popover / +Add / batch / exact kanji priority / Decks scope / attach, and Settings tab", async () => {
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

    // 2. QuickAddBar Components popover: toggle mode to recursive & uncheck Skip earlier items.
    fireEvent.click(screen.getByRole("button", { name: /Components:/ }));
    const compPopover = await screen.findByRole("region", { name: "Component kanji & radicals" });
    fireEvent.click(within(compPopover).getByRole("button", { name: "All nested components" }));
    fireEvent.click(screen.getByRole("button", { name: /Components: All nested components/ }));
    const reopenedPopover = await screen.findByRole("region", {
      name: "Component kanji & radicals",
    });
    const skipCheckbox = within(reopenedPopover).getByRole("checkbox", {
      name: "Skip entries already in earlier decks",
    });
    expect(skipCheckbox).toBeChecked();
    fireEvent.click(skipCheckbox);
    expect(skipCheckbox).not.toBeChecked();

    // 3. Single kanji "食" prioritizes kind="kanji" over kind="radical" on Enter, and sends toggled popover settings.
    const quickInput = screen.getByRole("searchbox", {
      name: "Add kanji, radicals, or decks",
    });
    fireEvent.change(quickInput, { target: { value: "食" } });
    expect(await screen.findByText("eat", {}, { timeout: 3000 })).toBeInTheDocument();
    fireEvent.keyDown(quickInput, { key: "Enter" });
    await waitFor(() => {
      expect(addPayloads).toHaveLength(1);
    });
    expect(addPayloads[0]).toEqual({
      entries: [{ entryId: "k_taberu" }],
      includeComponents: "recursive",
      skipEarlierItems: false,
    });

    // 4. Single row "+ Add" keeps results panel open and transitions row to "In deck".
    fireEvent.change(quickInput, { target: { value: "火" } });
    expect(await screen.findByText("fire", {}, { timeout: 3000 })).toBeInTheDocument();
    const resultsBox = container.querySelector(".collection-quick-results") as HTMLElement;
    const singleAddBtn = within(resultsBox).getByRole("button", { name: "Add" });
    fireEvent.click(singleAddBtn);
    await waitFor(() => {
      expect(within(resultsBox).getByText("In deck")).toBeInTheDocument();
    });
    expect(resultsBox).toBeInTheDocument();

    // 5. Multi-kanji "水木": clicking "Add 2 matches" sends batch payload containing both IDs.
    fireEvent.change(quickInput, { target: { value: "水木" } });
    const batchBtn = await screen.findByRole(
      "button",
      { name: "Add 2 matches" },
      { timeout: 3000 },
    );
    fireEvent.click(batchBtn);
    await waitFor(() => {
      expect(addPayloads).toContainEqual(
        expect.objectContaining({
          entries: [{ entryId: "k_mizu" }, { entryId: "k_ki" }],
        }),
      );
    });

    // 6. Decks scope: Move here, Clone here, and inline deck creation.
    const scopeGroup = screen.getByRole("group", { name: "Quick-add scope" });
    fireEvent.click(within(scopeGroup).getByRole("button", { name: "Decks" }));
    fireEvent.change(quickInput, { target: { value: "Grammar" } });
    const createInlineBtn = await screen.findByRole(
      "button",
      { name: 'Create deck "Grammar"' },
      { timeout: 3000 },
    );
    expect(await screen.findByText("Grammar Drills", {}, { timeout: 3000 })).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "Move here" }));
    await waitFor(() => {
      expect(attachPayloads).toContainEqual({
        sourceCollectionId: "col_owned_attach",
        mode: "move",
      });
    });

    const cloneButtons = screen.getAllByRole("button", { name: "Clone here" });
    fireEvent.click(cloneButtons[1] as HTMLButtonElement);
    await waitFor(() => {
      expect(attachPayloads).toContainEqual({
        sourceCollectionId: "col_other_attach",
        mode: "clone",
      });
    });

    fireEvent.click(createInlineBtn);
    await waitFor(() => {
      expect(createChildPayloads).toEqual([{ title: "Grammar" }]);
    });

    // 6. Settings tab: uncheck "Inherit from parent deck", toggle master allowOverlays=false -> disables categories + shows hint.
    fireEvent.click(screen.getByRole("tab", { name: "Settings" }));
    const settingsPanel = screen.getByRole("tabpanel");
    const inheritCheckboxes = within(settingsPanel).getAllByRole("checkbox", {
      name: /Inherit from parent deck/,
    });
    expect(inheritCheckboxes).toHaveLength(2);
    // Uncheck policy inheritance (second checkbox).
    fireEvent.click(inheritCheckboxes[1] as HTMLInputElement);
    const allowOverlaysCheckbox = within(settingsPanel).getByRole("checkbox", {
      name: "Allow learner overlays",
    });
    expect(allowOverlaysCheckbox).toBeEnabled();
    expect(allowOverlaysCheckbox).toBeChecked();

    fireEvent.click(allowOverlaysCheckbox);
    expect(allowOverlaysCheckbox).not.toBeChecked();
    expect(within(settingsPanel).getByRole("checkbox", { name: "Readings" })).toBeDisabled();
    expect(
      within(settingsPanel).getByRole("checkbox", { name: "Meanings & synonyms" }),
    ).toBeDisabled();
    expect(
      within(settingsPanel).getByRole("checkbox", { name: "Mnemonics & notes" }),
    ).toBeDisabled();
    expect(
      within(settingsPanel).getByText(
        'Turn on "Allow learner overlays" to configure individual categories.',
      ),
    ).toBeInTheDocument();

    fireEvent.click(within(settingsPanel).getByRole("button", { name: "Save settings" }));
    await waitFor(() => {
      expect(updatePayloads).toHaveLength(1);
    });
    expect(updatePayloads[0]).toMatchObject({
      settings: {
        learnerOverlayPolicy: {
          allowOverlays: false,
          allowReadings: true,
          allowMeanings: true,
          allowMnemonics: true,
        },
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
