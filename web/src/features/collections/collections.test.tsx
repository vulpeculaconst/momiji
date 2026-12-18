import "@testing-library/jest-dom/vitest";
import {
  ApiError,
  type CollectionDetailDTO,
  type CollectionItemDTO,
  type CollectionSummaryDTO,
} from "@momiji/core/api";
import { createI18nInstance } from "@momiji/core/i18n";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter, Route, Routes, useLocation } from "react-router";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ApiErrorBanner } from "../../lib/ApiErrorBanner";
import { ToastProvider } from "../../ui";
import { AuthProvider, RequireAuth } from "../auth";
import { AddToCollectionDialog } from "./AddToCollectionDialog";
import { CloneCollectionDialog } from "./CloneCollectionDialog";
import { CollectionEditPage } from "./CollectionEditPage";
import { CollectionsHubPage } from "./CollectionsHubPage";
import { CollectionViewPage } from "./CollectionViewPage";
import { QuickAddBar } from "./QuickAddBar";
import { ShareCollectionDialog } from "./ShareCollectionDialog";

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

function makeRadicalSearchEntry(id: string, character: string, name: string, japaneseName = "") {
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
}: {
  existingEntryIds?: string[];
  collectionOverrides?: Partial<CollectionDetailDTO>;
} = {}) {
  const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
  const qc = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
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
  const renderQuickAdd = (collection: CollectionDetailDTO) => (
    <I18nextProvider i18n={i18n}>
      <QueryClientProvider client={qc}>
        <ToastProvider>
          <QuickAddBar
            collection={collection}
            currentUserId="usr_1"
            existingEntryIds={new Set(existingEntryIds)}
            onOpenNewDeckDialog={() => {}}
          />
        </ToastProvider>
      </QueryClientProvider>
    </I18nextProvider>
  );
  const result = render(renderQuickAdd(detail));

  return {
    detail,
    ...result,
    rerenderQuickAdd: (overrides?: Partial<CollectionDetailDTO>) => {
      const next = makeCollection(overrides);
      result.rerender(renderQuickAdd(next));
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
        return jsonResponse({
          added: entries.map((entry) => ({
            entryId: entry.entryId,
            kind: "kanji",
            addedAsComponent: false,
          })),
          addedCount: entries.length,
          skippedAlreadyPresentCount: 0,
          skippedEarlierCount: 0,
          skippedAlreadyPresent: [],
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

    // Quick-Add: paste multiple kanji triggers "Add 2 matches" option + Enter selects query text
    const quickInput = screen.getByRole("combobox", {
      name: "Add kanji, radicals, or decks",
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
    const quickInput = screen.getByRole("combobox", {
      name: "Add kanji, radicals, or decks",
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
    await screen.findByText(/Moved "Grammar Drills" into this deck\./);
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
    await screen.findByText(/Cloned "Grammar Public" into this deck\./);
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
          makeKanjiSearchEntry("k_taberu", "食", "eat"),
        ],
        火: [makeKanjiSearchEntry("k_hi", "火", "fire")],
      },
      coveredByEarlier: { k_taberu: { title: "Earlier Deck", depth: 0 } },
    });
    const { container } = await renderQuickAddBar();
    const input = screen.getByRole("combobox", { name: "Add kanji, radicals, or decks" });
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
    expect(within(listbox).getAllByRole("option")[0]).toBe(kanjiOption);
    await waitFor(() =>
      expect(within(kanjiOption).getByText("In Earlier Deck")).toBeInTheDocument(),
    );
    await waitFor(() => expect(kanjiOption).toHaveAttribute("data-active", "true"));
    expect(input).toHaveAttribute("aria-activedescendant", kanjiOption.id);
    expect(kanjiOption).toHaveAttribute("aria-selected", "true");
    await waitFor(() => expect(screen.getByRole("status")).toHaveTextContent("2 results"));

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
    const input = screen.getByRole("combobox", { name: "Add kanji, radicals, or decks" });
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
    const input = screen.getByRole("combobox", { name: "Add kanji, radicals, or decks" });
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
    await screen.findByText(/Moved "Grammar Drills" into this deck\./);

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
    await screen.findByText(/Cloned "Grammar Drills" into this deck\./);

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
    const input = screen.getByRole("combobox", { name: "Add kanji, radicals, or decks" });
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
      within(listbox).queryByText("No matching kanji, radicals, or decks found."),
    ).not.toBeInTheDocument();

    await act(async () => {
      resolveEntries();
    });
    await waitFor(
      () =>
        expect(screen.getByRole("status")).toHaveTextContent(
          "No matching kanji, radicals, or decks found.",
        ),
      { timeout: 3000 },
    );
    expect(container.querySelector(".collection-quick-loading")).toBeNull();
    const emptyState = within(popover).getByText("No matching kanji, radicals, or decks found.");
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
    const input = screen.getByRole("combobox", { name: "Add kanji, radicals, or decks" });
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
      screen.queryByText("No matching kanji, radicals, or decks found."),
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
    const input = screen.getByRole("combobox", { name: "Add kanji, radicals, or decks" });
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
    const input = screen.getByRole("combobox", { name: "Add kanji, radicals, or decks" });
    fireEvent.change(input, { target: { value: "火" } });
    await waitFor(
      () => expect(document.querySelector(".momiji-alert-banner")).toHaveAttribute("role", "alert"),
      { timeout: 3000 },
    );
    expect(
      screen.queryByText("No matching kanji, radicals, or decks found."),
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
    const secondInput = screen.getByRole("combobox", { name: "Add kanji, radicals, or decks" });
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
    const input = screen.getByRole("combobox", { name: "Add kanji, radicals, or decks" });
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
      name: "Add kanji, radicals, or decks",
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
    const input = screen.getByRole("combobox", { name: "Add kanji, radicals, or decks" });
    input.focus();
    fireEvent.change(input, { target: { value: "Grammar" } });
    const moveOption = await screen.findByRole(
      "option",
      { name: /Grammar Drills.*Move here/ },
      { timeout: 3000 },
    );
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
    const input = screen.getByRole("combobox", { name: "Add kanji, radicals, or decks" });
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
});
