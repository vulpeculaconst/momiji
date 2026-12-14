import "@testing-library/jest-dom/vitest";
import { ApiError, type CollectionDetailDTO, type CollectionSummaryDTO } from "@momiji/core/api";
import { createI18nInstance } from "@momiji/core/i18n";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter, Route, Routes, useLocation } from "react-router";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ToastProvider } from "../../ui";
import { AuthProvider, RequireAuth } from "../auth";
import { OverlayErrorBanner } from "../overlays/OverlayErrorBanner";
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
    id: "col_course",
    kind: "course",
    title: "JLPT N5 Foundation",
    description: "Core beginner path",
    visibility: "published",
    publishedAt: "2026-12-13T00:00:00Z",
    owner: { id: "usr_1", username: "hana", displayName: "Hana Sato" },
    myRole: "",
    isSubscribed: false,
    itemCount: 48,
    unitCount: 4,
    subscriberCount: 3,
    units: [],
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
    id: "col_course",
    kind: "course",
    title: "JLPT N5 Foundation",
    description: "Core beginner path",
    visibility: "private",
    publishedAt: null,
    owner: { id: "usr_1", username: "hana", displayName: "Hana Sato" },
    myRole: "",
    isSubscribed: false,
    itemCount: 2,
    unitCount: 2,
    subscriberCount: 0,
    earlierUnitCount: 0,
    units: [
      {
        id: "unit_1",
        title: "Nature Radicals",
        description: "Elements",
        position: 0,
        itemCount: 1,
        updatedAt: "2026-12-13T09:00:00Z",
      },
      {
        id: "unit_2",
        title: "Motion Kanji",
        description: "",
        position: 1,
        itemCount: 1,
        updatedAt: "2026-12-13T09:00:00Z",
      },
    ],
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

function LocationProbe() {
  const location = useLocation();
  return <output data-testid="router-location">{`${location.pathname}${location.search}`}</output>;
}

async function renderCollectionsRoutes(initialEntry: string) {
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
                  <Route path="/collections" element={<CollectionsHubPage />} />
                  <Route path="/collections/:collectionId" element={<CollectionViewPage />} />
                  <Route path="/collections/:collectionId/edit" element={<CollectionEditPage />} />
                </Route>
              </Routes>
            </AuthProvider>
          </ToastProvider>
        </MemoryRouter>
      </QueryClientProvider>
    </I18nextProvider>,
  );
}

describe("Collections Feature UI", () => {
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

  it("renders CollectionsHubPage SegmentedControl filters, concise Clear button, compound create modal, and gates publish visibility on capability", async () => {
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
            publicLexiconRead: false,
          });
        }
        if (url.endsWith("/api/v1/me")) {
          return jsonResponse({
            id: "usr_1",
            username: "hana",
            displayName: "Hana Sato",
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
            total: 1,
            items: [makeSummary()],
          });
        }
        if (url.endsWith("/api/v1/collections") && method === "POST") {
          const rawBody =
            input instanceof Request ? await input.clone().text() : String(init?.body ?? "{}");
          createPayloads.push(JSON.parse(rawBody) as Record<string, unknown>);
          return jsonResponse(
            makeDetail({ id: "col_new", kind: "deck", title: "Spring Deck" }),
            201,
          );
        }
        if (url.includes("/api/v1/collections/col_new")) {
          return jsonResponse(makeDetail({ id: "col_new", kind: "deck", title: "Spring Deck" }));
        }
        if (url.includes("/api/v1/collections/col_new/items")) {
          return jsonResponse({ total: 0, items: [] });
        }
        if (url.includes("/api/v1/kanji")) {
          return jsonResponse({ total: 0, items: [] });
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    const { container } = await renderCollectionsRoutes("/collections");

    expect(await screen.findByRole("heading", { name: "Collections" })).toBeInTheDocument();
    expect(await screen.findByText("JLPT N5 Foundation")).toBeInTheDocument();
    expect(screen.getByText("4 units · 48 items")).toBeInTheDocument();
    expect(container.querySelector(".collection-owner-inline .user-avatar")).toHaveAttribute(
      "data-size",
      "xs",
    );
    expect(screen.queryByRole("button", { name: "Clone" })).not.toBeInTheDocument();

    // Search-clear button uses distinct "Clear search" accessible name alongside "Clear filters"
    const hubSearchInput = screen.getByRole("searchbox", { name: "Search collections" });
    fireEvent.change(hubSearchInput, { target: { value: "N5" } });
    const clearSearchBtn = screen.getByRole("button", { name: "Clear search" });
    expect(clearSearchBtn).toBeInTheDocument();
    fireEvent.click(clearSearchBtn);
    expect(hubSearchInput).toHaveValue("");

    // Concise "Clear" button keeps "Clear filters" aria-label and filter SegmentedControl toggles
    const clearBtn = screen.getByRole("button", { name: "Clear filters" });
    expect(clearBtn).toHaveTextContent("Clear");
    expect(clearBtn).toBeDisabled();
    fireEvent.click(screen.getByRole("button", { name: "Decks" }));
    expect(clearBtn).toBeEnabled();
    fireEvent.click(clearBtn);
    expect(clearBtn).toBeDisabled();

    // Regular user: visibility SegmentedControl hidden in New collection dialog
    fireEvent.click(screen.getByRole("button", { name: "New collection" }));
    const dialog = await screen.findByRole("dialog", { name: "Create collection" });
    expect(within(dialog).getByRole("radiogroup", { name: "Collection type" })).toBeInTheDocument();
    expect(
      within(dialog).queryByRole("radiogroup", { name: "Visibility" }),
    ).not.toBeInTheDocument();

    // Compound ModalDialog.Body / ModalDialog.Footer inside <form> (no hardcoded form="...")
    const createSubmit = within(dialog).getByRole("button", { name: "Create collection" });
    expect(createSubmit).not.toHaveAttribute("form");
    expect(createSubmit.closest("form")).toBeInstanceOf(HTMLFormElement);

    // Switch to curator with collections.publish capability -> visibility SegmentedControl appears
    cleanup();
    role = "curator";
    await renderCollectionsRoutes("/collections");
    fireEvent.click(await screen.findByRole("button", { name: "New collection" }));
    const curatorDialog = await screen.findByRole("dialog", { name: "Create collection" });
    const visGroup = within(curatorDialog).getByRole("radiogroup", { name: "Visibility" });
    expect(visGroup).toBeInTheDocument();
    fireEvent.click(within(visGroup).getByRole("radio", { name: "Published" }));

    fireEvent.change(within(curatorDialog).getByLabelText("Title"), {
      target: { value: "Spring Deck" },
    });
    fireEvent.click(within(curatorDialog).getByRole("button", { name: "Create collection" }));

    await waitFor(() => {
      expect(createPayloads[0]).toEqual({
        kind: "deck",
        title: "Spring Deck",
        visibility: "published",
      });
    });
  });

  it("enforces 404 parity and canEdit=false read-only guardrail on CollectionEditPage", async () => {
    const mutationCalls: string[] = [];

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        const method = init?.method ?? (input instanceof Request ? input.method : "GET");
        if (method !== "GET") {
          mutationCalls.push(`${method} ${url}`);
        }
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
        if (url.includes("/api/v1/collections/col_readonly")) {
          return jsonResponse(
            makeDetail({
              id: "col_readonly",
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
        return jsonResponse({ code: "collection.not_found", message: "Not found" }, 404);
      }),
    );

    await renderCollectionsRoutes("/collections/missing_id");
    expect(
      await screen.findByRole("heading", { name: "Collection was not found." }),
    ).toBeInTheDocument();

    cleanup();
    await renderCollectionsRoutes("/collections/missing_id/edit");
    expect(
      await screen.findByRole("heading", { name: "Collection was not found." }),
    ).toBeInTheDocument();

    cleanup();
    await renderCollectionsRoutes("/collections/col_readonly/edit");
    expect(
      await screen.findByRole("heading", {
        name: "You do not have permission to perform this action.",
      }),
    ).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Save" })).not.toBeInTheDocument();
    expect(mutationCalls).toEqual([]);
  });

  it("handles CollectionViewPage, dirty-tracked Edit Workbench Save with SegmentedControl & field errors, ReorderControls, and quiet second-line notes", async () => {
    let courseState = makeDetail();
    const unit1Items = [
      {
        entry: {
          id: "k_umi",
          kind: "kanji" as const,
          character: "海",
          slug: "",
          displayName: "sea",
          strokeCount: 9,
          jlptLevel: 4,
          joyoGrade: 2,
        },
        note: "Ocean radical + every",
        position: 0,
        addedAt: "2026-12-13T08:00:00Z",
      },
      {
        entry: {
          id: "k_kawa",
          kind: "kanji" as const,
          character: "川",
          slug: "",
          displayName: "river",
          strokeCount: 3,
          jlptLevel: 5,
          joyoGrade: 1,
        },
        note: "",
        position: 1,
        addedAt: "2026-12-13T08:00:00Z",
      },
    ];
    const unitReorderBodies: string[][] = [];
    const itemReorderBodies: string[][] = [];
    const patchBodies: Array<Record<string, unknown>> = [];
    let rejectNextUnitCreate = true;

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
            capabilities: ["lexicon.read", "collections.publish"],
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        if (url.includes("/api/v1/collections/col_course/units/order") && method === "PUT") {
          const rawBody =
            input instanceof Request ? await input.clone().text() : String(init?.body ?? "{}");
          const body = JSON.parse(rawBody) as { unitIds: string[] };
          unitReorderBodies.push(body.unitIds);
          return jsonResponse({ total: body.unitIds.length });
        }
        if (url.includes("/api/v1/collections/col_course/units") && method === "POST") {
          if (rejectNextUnitCreate) {
            rejectNextUnitCreate = false;
            return jsonResponse(
              {
                code: "validation.failed",
                message: "Invalid input.",
                issues: [{ field: "title", code: "collection.title.required" }],
              },
              422,
            );
          }
          return jsonResponse(
            makeDetail({ id: "unit_3", title: "New Unit", kind: "deck", units: [] }),
            201,
          );
        }
        if (url.includes("/api/v1/collections/col_course") && method === "PATCH") {
          const rawBody =
            input instanceof Request ? await input.clone().text() : String(init?.body ?? "{}");
          const body = JSON.parse(rawBody) as Record<string, unknown>;
          patchBodies.push(body);
          courseState = { ...courseState, ...(body as Partial<CollectionDetailDTO>) };
          return jsonResponse(courseState);
        }
        if (url.includes("/api/v1/collections/col_course") && method === "GET") {
          return jsonResponse(courseState);
        }
        if (url.includes("/api/v1/collections/unit_1/items/order") && method === "PUT") {
          const rawBody =
            input instanceof Request ? await input.clone().text() : String(init?.body ?? "{}");
          const body = JSON.parse(rawBody) as { entryIds: string[] };
          itemReorderBodies.push(body.entryIds);
          return jsonResponse({ total: body.entryIds.length });
        }
        if (url.includes("/api/v1/collections/unit_1/items") && method === "GET") {
          return jsonResponse({ total: unit1Items.length, items: unit1Items });
        }
        if (url.includes("/api/v1/collections/unit_1") && method === "GET") {
          return jsonResponse(
            makeDetail({
              id: "unit_1",
              kind: "deck",
              title: "Nature Radicals",
              parent: {
                id: "col_course",
                title: "JLPT N5 Foundation",
                visibility: "private",
                unitCount: 2,
              },
              position: 0,
              units: [],
              nextUnit: { id: "unit_2", title: "Motion Kanji", position: 1 },
            }),
          );
        }
        if (url.endsWith("/api/v1/me/overlays/lookup")) {
          return jsonResponse({
            items: [{ entryId: "k_umi", bookmarked: true, hasNotes: false, hiddenReadingCount: 0 }],
          });
        }
        if (url.includes("/api/v1/kanji")) {
          return jsonResponse({ total: 0, items: [] });
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    await renderCollectionsRoutes("/collections/unit_1");
    expect(await screen.findByRole("heading", { name: "Nature Radicals" })).toBeInTheDocument();
    expect(await screen.findByText("Ocean radical + every")).toHaveClass("collection-item-note");
    expect(await screen.findByRole("img", { name: "Bookmarked" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Edit" })).toHaveAttribute(
      "href",
      "/collections/unit_1/edit",
    );

    cleanup();
    await renderCollectionsRoutes("/collections/col_course/edit");
    expect(await screen.findByRole("heading", { name: "JLPT N5 Foundation" })).toBeInTheDocument();

    // Visibility uses SegmentedControl on CollectionEditPage
    expect(screen.getByRole("radiogroup", { name: "Visibility" })).toBeInTheDocument();

    const saveBtn = screen.getByRole("button", { name: "Save" });
    expect(saveBtn).toBeDisabled();
    fireEvent.change(screen.getByLabelText("Title"), {
      target: { value: "JLPT N5 Updated" },
    });
    expect(saveBtn).not.toBeDisabled();
    fireEvent.click(saveBtn);

    await waitFor(() => {
      expect(patchBodies[0]).toEqual({ title: "JLPT N5 Updated" });
    });
    expect(await screen.findByText("Saved")).toBeInTheDocument();

    // New Unit form highlights invalid field on 422
    const unitTitleInput = screen.getByLabelText("Unit title");
    fireEvent.change(unitTitleInput, { target: { value: "   bad" } });
    fireEvent.click(screen.getByRole("button", { name: "Add unit" }));
    await waitFor(() => {
      expect(unitTitleInput).toHaveAttribute("aria-invalid", "true");
      expect(unitTitleInput).toHaveAttribute("aria-describedby");
    });

    fireEvent.click(screen.getByRole("button", { name: "Move down: Nature Radicals" }));
    await waitFor(() => {
      expect(unitReorderBodies[0]).toEqual(["unit_2", "unit_1"]);
    });

    cleanup();
    await renderCollectionsRoutes("/collections/unit_1/edit");
    expect(await screen.findByText("sea")).toBeInTheDocument();
    expect(
      screen.getByRole("radiogroup", { name: "Component kanji & radicals" }),
    ).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Move down: sea" }));
    await waitFor(() => {
      expect(itemReorderBodies[0]).toEqual(["k_kawa", "k_umi"]);
    });
  });

  it("renders AddToCollectionDialog with compound ModalDialog, SegmentedControl, Course -> Units, skipEarlierUnits default checked, and outcome feedback", async () => {
    const addItemBodies: Array<Record<string, unknown>> = [];

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        const method = init?.method ?? (input instanceof Request ? input.method : "GET");
        if (url.includes("/api/v1/collections?") && method === "GET") {
          return jsonResponse({
            total: 1,
            items: [
              makeSummary({
                id: "col_course",
                kind: "course",
                title: "Kanji Course",
                units: [
                  {
                    id: "unit_1",
                    title: "Unit A",
                    position: 0,
                    itemCount: 3,
                    containsEntry: false,
                    updatedAt: "2026-12-13T00:00:00Z",
                  },
                  {
                    id: "unit_2",
                    title: "Unit B",
                    position: 1,
                    itemCount: 1,
                    containsEntry: false,
                    updatedAt: "2026-12-13T00:00:00Z",
                  },
                ],
              }),
            ],
          });
        }
        if (url.includes("/api/v1/collections/unit_2/items") && method === "POST") {
          const rawBody =
            input instanceof Request ? await input.clone().text() : String(init?.body ?? "{}");
          addItemBodies.push(JSON.parse(rawBody) as Record<string, unknown>);
          return jsonResponse({
            added: [
              {
                entryId: "k_umi",
                kind: "kanji",
                character: "海",
                slug: "",
                displayName: "sea",
                addedAsComponent: false,
                position: 1,
              },
            ],
            skippedAlreadyPresent: [],
            skippedCoveredByEarlierUnits: [
              {
                entryId: "rad_sanzui",
                kind: "radical",
                character: "氵",
                slug: "three-drop-water",
                displayName: "Three-drop Water",
                coveredByUnit: { id: "unit_1", title: "Unit A", position: 0 },
              },
            ],
            totalItems: 2,
          });
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });

    render(
      <I18nextProvider i18n={i18n}>
        <QueryClientProvider client={qc}>
          <MemoryRouter>
            <ToastProvider>
              <AddToCollectionDialog
                open={true}
                onClose={() => {}}
                entryId="k_umi"
                entryKind="kanji"
                entryLabel="海 sea"
              />
            </ToastProvider>
          </MemoryRouter>
        </QueryClientProvider>
      </I18nextProvider>,
    );

    const unit2Btn = await screen.findByRole("button", { name: /Unit 2: Unit B/ });
    fireEvent.click(unit2Btn);

    const compGroup = screen.getByRole("radiogroup", { name: "Component kanji & radicals" });
    fireEvent.click(within(compGroup).getByRole("radio", { name: "Direct components" }));

    const skipCheckbox = screen.getByRole("checkbox", {
      name: "Skip entries already covered in earlier units",
    });
    expect(skipCheckbox).toBeChecked();

    const addBtn = screen.getByRole("button", { name: "Add" });
    expect(addBtn).not.toHaveAttribute("form");
    expect(addBtn.closest("form")).toBeInstanceOf(HTMLFormElement);
    fireEvent.click(addBtn);

    await waitFor(() => {
      expect(addItemBodies[0]).toEqual({
        entries: [{ entryId: "k_umi" }],
        includeComponents: "direct",
        skipEarlierUnits: true,
      });
    });

    expect(await screen.findByText(/1 skipped \(covered in earlier units\)/)).toBeInTheDocument();
    expect(screen.getByText(/In Unit 1: Unit A/)).toBeInTheDocument();
  });

  it("renders ShareCollectionDialog with SegmentedControl role pickers, highlights 422 username errors without duplicate banner text, suppresses false headline on unhighlighted 422, and resets on reopen", async () => {
    let postBehavior: "username_422" | "role_422" = "username_422";
    const patchPayloads: Array<Record<string, unknown>> = [];

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        const method = init?.method ?? (input instanceof Request ? input.method : "GET");
        if (url.endsWith("/api/v1/collections/col_1/members") && method === "GET") {
          return jsonResponse({
            total: 1,
            items: [
              {
                userId: "usr_ren",
                username: "ren",
                displayName: "Ren Takahashi",
                role: "editor",
                createdAt: "2026-12-13T00:00:00Z",
              },
            ],
          });
        }
        if (url.endsWith("/api/v1/collections/col_1/members/usr_ren") && method === "PATCH") {
          const rawBody =
            input instanceof Request ? await input.clone().text() : String(init?.body ?? "{}");
          patchPayloads.push(JSON.parse(rawBody) as Record<string, unknown>);
          return jsonResponse({
            userId: "usr_ren",
            username: "ren",
            displayName: "Ren Takahashi",
            role: "viewer",
            createdAt: "2026-12-13T00:00:00Z",
          });
        }
        if (url.endsWith("/api/v1/collections/col_1/members") && method === "POST") {
          if (postBehavior === "username_422") {
            return jsonResponse(
              {
                code: "validation.failed",
                message: "Invalid input.",
                issues: [{ field: "username", code: "collection.member.user_unavailable" }],
              },
              422,
            );
          }
          return jsonResponse(
            {
              code: "validation.failed",
              message: "Invalid input.",
              issues: [{ field: "role", code: "collection.member.invalid_role" }],
            },
            422,
          );
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });

    const tree = (open: boolean) => (
      <I18nextProvider i18n={i18n}>
        <QueryClientProvider client={qc}>
          <MemoryRouter>
            <ToastProvider>
              <ShareCollectionDialog
                open={open}
                onClose={() => {}}
                collectionId="col_1"
                collectionTitle="Shared Deck"
              />
            </ToastProvider>
          </MemoryRouter>
        </QueryClientProvider>
      </I18nextProvider>
    );

    const { container, rerender } = render(tree(true));

    expect(await screen.findByText("Ren Takahashi")).toBeInTheDocument();
    const avatar = container.querySelector(".collection-member-identity .user-avatar");
    expect(avatar).toHaveAttribute("data-size", "sm");
    expect(avatar).toHaveTextContent("RT");

    // Add member + member row both use SegmentedControl
    expect(screen.getByRole("radiogroup", { name: "Role" })).toBeInTheDocument();
    const rowRoleGroup = screen.getByRole("radiogroup", { name: "Role — ren" });
    expect(rowRoleGroup).toHaveAttribute("data-size", "sm");
    fireEvent.click(within(rowRoleGroup).getByRole("radio", { name: "Viewer" }));
    await waitFor(() => {
      expect(patchPayloads[0]).toEqual({ role: "viewer" });
    });

    // 422 on highlighted username field: highlights input + shows inline field-error role="alert" + suppresses redundant banner completely
    const usernameInput = screen.getByLabelText("Username");
    fireEvent.change(usernameInput, { target: { value: "ghost" } });
    fireEvent.click(screen.getByRole("button", { name: "Add member" }));

    await waitFor(() => {
      expect(usernameInput).toHaveAttribute("aria-invalid", "true");
      expect(usernameInput).toHaveAttribute("aria-describedby");
    });
    const dialog = screen.getByRole("dialog", { name: "Share collection" });
    const alert = await within(dialog).findByRole("alert");
    expect(alert).toHaveClass("field-error");
    expect(alert).toHaveTextContent("No active user was found with that username.");
    expect(
      within(dialog).queryByText("Please check the highlighted fields."),
    ).not.toBeInTheDocument();
    expect(dialog.querySelector(".overlay-alert-error")).toBeNull();
    expect(screen.getAllByText("No active user was found with that username.")).toHaveLength(1);

    // Close & reopen resets mutation errors and username draft
    rerender(tree(false));
    rerender(tree(true));
    const reopenedDialog = screen.getByRole("dialog", { name: "Share collection" });
    expect(within(reopenedDialog).queryByRole("alert")).not.toBeInTheDocument();
    expect((screen.getByLabelText("Username") as HTMLInputElement).value).toBe("");

    // Unhighlighted 422 issue (role) suppresses "Please check the highlighted fields." and shows issue directly
    postBehavior = "role_422";
    fireEvent.change(screen.getByLabelText("Username"), { target: { value: "akari" } });
    fireEvent.click(screen.getByRole("button", { name: "Add member" }));

    const unhighlightedAlert = await within(reopenedDialog).findByRole("alert");
    expect(
      within(unhighlightedAlert).queryByText("Please check the highlighted fields."),
    ).not.toBeInTheDocument();
    expect(
      within(unhighlightedAlert).getByText("Member role must be viewer or editor."),
    ).toBeInTheDocument();
    expect(screen.getByLabelText("Username")).not.toHaveAttribute("aria-invalid", "true");
  });

  it("splits highlighted vs unhighlighted validation issues in OverlayErrorBanner and supports CloneCollectionDialog field errors", async () => {
    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });

    const partialErr = new ApiError({
      status: 422,
      code: "validation.failed",
      message: "Invalid input.",
      issues: [
        { field: "title", code: "collection.title.required" },
        { field: "kind", code: "collection.kind.invalid" },
      ],
    });

    const { rerender } = render(
      <I18nextProvider i18n={i18n}>
        <OverlayErrorBanner
          error={partialErr}
          namespace="collections"
          highlightedFields={["title"]}
        />
      </I18nextProvider>,
    );

    const alert = screen.getByRole("alert");
    expect(
      within(alert).queryByText("Please check the highlighted fields."),
    ).not.toBeInTheDocument();
    expect(within(alert).queryByText("Title is required.")).not.toBeInTheDocument();
    expect(within(alert).getByText("Collection type must be deck or course.")).toBeInTheDocument();

    // When all issues match highlightedFields, the banner returns null
    rerender(
      <I18nextProvider i18n={i18n}>
        <OverlayErrorBanner
          error={partialErr}
          namespace="collections"
          highlightedFields={["title", "kind"]}
        />
      </I18nextProvider>,
    );
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();

    // When zero issues match highlightedFields, headline is suppressed
    rerender(
      <I18nextProvider i18n={i18n}>
        <OverlayErrorBanner
          error={partialErr}
          namespace="collections"
          highlightedFields={["description"]}
        />
      </I18nextProvider>,
    );
    const suppressedAlert = screen.getByRole("alert");
    expect(
      within(suppressedAlert).queryByText("Please check the highlighted fields."),
    ).not.toBeInTheDocument();
    expect(within(suppressedAlert).getByText("Title is required.")).toBeInTheDocument();
    expect(
      within(suppressedAlert).getByText("Collection type must be deck or course."),
    ).toBeInTheDocument();

    // CloneCollectionDialog compound ModalDialog + 422 title highlight
    cleanup();
    vi.stubGlobal(
      "fetch",
      vi.fn(async () =>
        jsonResponse(
          {
            code: "validation.failed",
            message: "Invalid input.",
            issues: [{ field: "title", code: "collection.title.required" }],
          },
          422,
        ),
      ),
    );
    const qc = new QueryClient({
      defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
    });
    render(
      <I18nextProvider i18n={i18n}>
        <QueryClientProvider client={qc}>
          <MemoryRouter>
            <CloneCollectionDialog
              open={true}
              onClose={() => {}}
              collectionId="col_1"
              initialTitle="Base"
              initialDescription=""
            />
          </MemoryRouter>
        </QueryClientProvider>
      </I18nextProvider>,
    );

    const cloneBtn = screen.getByRole("button", { name: "Clone" });
    expect(cloneBtn).not.toHaveAttribute("form");
    expect(cloneBtn.closest("form")).toBeInstanceOf(HTMLFormElement);
    fireEvent.click(cloneBtn);

    const titleInput = screen.getByLabelText("New title");
    await waitFor(() => {
      expect(titleInput).toHaveAttribute("aria-invalid", "true");
      expect(titleInput).toHaveAttribute("aria-describedby");
    });
    expect(screen.getByText("Title is required.")).toBeInTheDocument();
  });

  it("does not infinite-loop fetchNextPage on >200-item CollectionEditPage when page 2 fails", async () => {
    let page2Attempts = 0;
    const page1Items = Array.from({ length: 200 }, (_, i) => ({
      entry: {
        id: `k_${String(i).padStart(3, "0")}`,
        kind: "kanji" as const,
        character: "日",
        slug: "",
        displayName: `Item ${i}`,
        strokeCount: 4,
        jlptLevel: 5,
        joyoGrade: 1,
      },
      note: "",
      position: i,
      addedAt: "2026-12-13T08:00:00Z",
    }));

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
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
        if (url.includes("/api/v1/collections/col_big/items")) {
          if (url.includes("cursor=page_2")) {
            page2Attempts += 1;
            return jsonResponse({ code: "internal_error", message: "Page 2 failed" }, 500);
          }
          return jsonResponse({
            total: 220,
            items: page1Items,
            nextCursor: "page_2",
          });
        }
        if (url.includes("/api/v1/collections/col_big")) {
          return jsonResponse(
            makeDetail({
              id: "col_big",
              kind: "deck",
              title: "Big Deck",
              itemCount: 220,
              unitCount: 0,
              units: [],
            }),
          );
        }
        if (url.includes("/api/v1/kanji")) {
          return jsonResponse({ total: 0, items: [] });
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    await renderCollectionsRoutes("/collections/col_big/edit");
    expect(await screen.findByText("Item 0")).toBeInTheDocument();
    expect(await screen.findByText("Server error. Please try again.")).toBeInTheDocument();

    await new Promise((resolve) => setTimeout(resolve, 50));
    expect(page2Attempts).toBe(1);
  });

  it("renders confirm-dialog errors inside open ConfirmDialog, localizes view badges, supports tablist keyboard navigation, and resets AddToCollectionDialog selection", async () => {
    let availableCollections = [
      makeSummary({ id: "col_a", kind: "deck", title: "Deck A", itemCount: 2, unitCount: 0 }),
      makeSummary({ id: "col_b", kind: "deck", title: "Deck B", itemCount: 1, unitCount: 0 }),
    ];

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
        if (url.includes("/api/v1/collections?") && method === "GET") {
          return jsonResponse({
            total: availableCollections.length,
            items: availableCollections,
          });
        }
        if (url.includes("/api/v1/collections/col_course") && method === "GET") {
          return jsonResponse(makeDetail());
        }
        if (url.includes("/api/v1/collections/unit_1") && method === "DELETE") {
          return jsonResponse({ code: "rate_limited", message: "Too many requests" }, 429);
        }
        if (url.includes("/api/v1/collections/col_a/items") && method === "GET") {
          return jsonResponse({
            total: 1,
            items: [
              {
                entry: {
                  id: "k_mizu",
                  kind: "kanji",
                  character: "水",
                  slug: "",
                  displayName: "water",
                  strokeCount: 4,
                  jlptLevel: 5,
                  joyoGrade: 1,
                },
                note: "",
                position: 0,
                addedAt: "2026-12-13T08:00:00Z",
              },
            ],
          });
        }
        if (url.includes("/api/v1/collections/col_a") && method === "GET") {
          return jsonResponse(
            makeDetail({ id: "col_a", kind: "deck", title: "Deck A", units: [], unitCount: 0 }),
          );
        }
        if (url.includes("/api/v1/collections/col_a") && method === "DELETE") {
          return jsonResponse({ code: "rate_limited", message: "Too many requests" }, 429);
        }
        if (url.endsWith("/api/v1/me/overlays/lookup")) {
          return jsonResponse({ items: [] });
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    await renderCollectionsRoutes("/collections");
    const tablist = await screen.findByRole("tablist", { name: "Collection views" });
    const tabpanel = screen.getByRole("tabpanel");
    const allTab = within(tablist).getByRole("tab", { name: /All/ });
    const mineTab = within(tablist).getByRole("tab", { name: /Mine/ });
    expect(tablist).toHaveClass("mode-tabs");
    expect(allTab).toHaveClass("mode-tab", "tabs-tab");
    expect(allTab).not.toHaveClass("collection-tab-btn");
    expect(allTab).toHaveAttribute("aria-selected", "true");
    expect(allTab).toHaveAttribute("aria-controls", tabpanel.id);
    expect(tabpanel).toHaveAttribute("aria-labelledby", allTab.id);

    // Kind filter SegmentedControl is mounted in the Tabs endSlot outside role="tablist"
    const kindFilterGroup = screen.getByRole("group", { name: "Type" });
    expect(tablist.contains(kindFilterGroup)).toBe(false);
    expect(tablist.closest(".tabs-bar")).toHaveAttribute("data-bordered", "true");
    expect(tablist.closest(".tabs-bar")?.contains(kindFilterGroup)).toBe(true);

    allTab.focus();
    fireEvent.keyDown(allTab, { key: "ArrowRight" });
    expect(mineTab).toHaveAttribute("aria-selected", "true");
    expect(document.activeElement).toBe(mineTab);

    fireEvent.keyDown(mineTab, { key: "ArrowLeft" });
    expect(allTab).toHaveAttribute("aria-selected", "true");

    cleanup();
    await renderCollectionsRoutes("/collections/col_a");
    expect(await screen.findByText("N5")).toBeInTheDocument();
    expect(screen.getByText("4 strokes")).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "Delete" }));
    const deleteDialog = await screen.findByRole("dialog", { name: "Delete collection?" });
    fireEvent.click(within(deleteDialog).getByRole("button", { name: "Delete" }));
    expect(await within(deleteDialog).findByRole("alert")).toBeInTheDocument();

    cleanup();
    await renderCollectionsRoutes("/collections/col_course/edit");
    fireEvent.click(await screen.findByRole("button", { name: "Delete Nature Radicals" }));
    const unitDialog = await screen.findByRole("dialog", { name: "Delete unit?" });
    fireEvent.click(within(unitDialog).getByRole("button", { name: "Delete" }));
    expect(await within(unitDialog).findByRole("alert")).toBeInTheDocument();

    cleanup();
    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const { rerender } = render(
      <I18nextProvider i18n={i18n}>
        <QueryClientProvider client={qc}>
          <MemoryRouter>
            <ToastProvider>
              <AddToCollectionDialog
                open={true}
                onClose={() => {}}
                entryId="k_mizu"
                entryKind="kanji"
                entryLabel="水 water"
              />
            </ToastProvider>
          </MemoryRouter>
        </QueryClientProvider>
      </I18nextProvider>,
    );

    const deckBBtn = await screen.findByRole("button", { name: /Deck B/ });
    fireEvent.click(deckBBtn);
    expect(deckBBtn).toHaveAttribute("aria-pressed", "true");

    rerender(
      <I18nextProvider i18n={i18n}>
        <QueryClientProvider client={qc}>
          <MemoryRouter>
            <ToastProvider>
              <AddToCollectionDialog
                open={false}
                onClose={() => {}}
                entryId="k_mizu"
                entryKind="kanji"
                entryLabel="水 water"
              />
            </ToastProvider>
          </MemoryRouter>
        </QueryClientProvider>
      </I18nextProvider>,
    );
    availableCollections = [
      makeSummary({ id: "col_a", kind: "deck", title: "Deck A", itemCount: 2, unitCount: 0 }),
    ];
    await qc.invalidateQueries();
    rerender(
      <I18nextProvider i18n={i18n}>
        <QueryClientProvider client={qc}>
          <MemoryRouter>
            <ToastProvider>
              <AddToCollectionDialog
                open={true}
                onClose={() => {}}
                entryId="k_mizu"
                entryKind="kanji"
                entryLabel="水 water"
              />
            </ToastProvider>
          </MemoryRouter>
        </QueryClientProvider>
      </I18nextProvider>,
    );

    await waitFor(() => {
      expect(screen.getByRole("button", { name: /Deck A/ })).toHaveAttribute(
        "aria-pressed",
        "true",
      );
    });
  });

  it("defaults CollectionsHubPage to All (scope=accessible) with clean URL, switches across all 5 tabs, and preserves active tab on Clear", async () => {
    const requestedUrls: string[] = [];

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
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
        if (url.includes("/api/v1/collections?") && !url.includes("/items")) {
          requestedUrls.push(url);
          return jsonResponse({ total: 0, items: [] });
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    await renderCollectionsRoutes("/collections");

    const tablist = await screen.findByRole("tablist", { name: "Collection views" });
    const tabs = within(tablist).getAllByRole("tab");
    expect(tabs.map((tab) => tab.textContent?.replace(/\d+$/, ""))).toEqual([
      "All",
      "Mine",
      "Shared",
      "Subscribed",
      "Published",
    ]);

    const allTab = within(tablist).getByRole("tab", { name: /All/ });
    expect(allTab).toHaveAttribute("aria-selected", "true");
    expect(screen.getByTestId("router-location")).toHaveTextContent("/collections");
    expect(await screen.findByRole("heading", { name: "No collections yet" })).toBeInTheDocument();
    expect(
      screen.getByText("Create a deck or course, or follow collections shared with you."),
    ).toBeInTheDocument();

    await waitFor(() => {
      expect(
        requestedUrls.some(
          (u) => new URL(u, "http://localhost").searchParams.get("scope") === "accessible",
        ),
      ).toBe(true);
    });

    // Apply type filter on All tab, then Clear keeps clean /collections URL and All active
    fireEvent.click(screen.getByRole("button", { name: "Decks" }));
    expect(screen.getByTestId("router-location")).toHaveTextContent("/collections?kind=deck");
    fireEvent.click(screen.getByRole("button", { name: "Clear filters" }));
    expect(screen.getByTestId("router-location")).toHaveTextContent("/collections");
    expect(within(tablist).getByRole("tab", { name: /All/ })).toHaveAttribute(
      "aria-selected",
      "true",
    );

    // Switch cleanly across Mine / Shared / Subscribed / Published
    for (const [label, scope] of [
      ["Mine", "mine"],
      ["Shared", "shared"],
      ["Subscribed", "subscribed"],
      ["Published", "published"],
    ] as const) {
      const tab = within(tablist).getByRole("tab", { name: new RegExp(`^${label}`) });
      fireEvent.click(tab);
      expect(tab).toHaveAttribute("aria-selected", "true");
      expect(screen.getByTestId("router-location")).toHaveTextContent(
        `/collections?scope=${scope}`,
      );
      await waitFor(() => {
        expect(
          requestedUrls.some(
            (u) => new URL(u, "http://localhost").searchParams.get("scope") === scope,
          ),
        ).toBe(true);
      });
    }

    // Clear preserves non-default active tab (Published)
    fireEvent.click(screen.getByRole("button", { name: "Courses" }));
    expect(screen.getByTestId("router-location")).toHaveTextContent(
      "/collections?scope=published&kind=course",
    );
    fireEvent.click(screen.getByRole("button", { name: "Clear filters" }));
    expect(screen.getByTestId("router-location")).toHaveTextContent("/collections?scope=published");
    expect(within(tablist).getByRole("tab", { name: /Published/ })).toHaveAttribute(
      "aria-selected",
      "true",
    );

    // Switching back to All cleans URL back to /collections
    fireEvent.click(within(tablist).getByRole("tab", { name: /All/ }));
    expect(screen.getByTestId("router-location")).toHaveTextContent("/collections");
  });

  it("renders subtle tab icons, per-tab stationery empty illustrations when unfiltered, and FallenLeavesIllustration when filtered", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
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
        if (url.includes("/api/v1/collections?") && !url.includes("/items")) {
          return jsonResponse({ total: 0, items: [] });
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    const { container } = await renderCollectionsRoutes("/collections");

    // All 5 tabs render decorative .icon-sm SVG icons
    const tablist = await screen.findByRole("tablist", { name: "Collection views" });
    const tabs = within(tablist).getAllByRole("tab");
    expect(tabs).toHaveLength(5);
    for (const tab of tabs) {
      const icon = tab.querySelector("svg");
      expect(icon).toBeInTheDocument();
      expect(icon).toHaveClass("icon", "icon-sm");
      expect(icon).toHaveAttribute("aria-hidden", "true");
    }

    // Per-tab unfiltered stationery illustrations
    const expectedByTab = [
      { label: "All", illustration: "wahon", heading: "No collections yet" },
      { label: "Mine", illustration: "wahon", heading: "No personal collections yet" },
      { label: "Shared", illustration: "shared", heading: "Nothing shared with you yet" },
      { label: "Subscribed", illustration: "subscribed", heading: "No subscriptions yet" },
      { label: "Published", illustration: "published", heading: "No published collections yet" },
    ] as const;

    for (const { label, illustration, heading } of expectedByTab) {
      fireEvent.click(within(tablist).getByRole("tab", { name: new RegExp(`^${label}`) }));
      expect(await screen.findByRole("heading", { name: heading })).toBeInTheDocument();
      const emptySection = container.querySelector(".collections-empty");
      expect(emptySection).toHaveClass("collections-empty--illustrated");
      const art = container.querySelector(".collections-empty-art");
      expect(art).toBeInTheDocument();
      expect(art).toHaveAttribute("data-illustration", illustration);
      expect(art).toHaveAttribute("aria-hidden", "true");
      expect(container.querySelector(".momiji-fallen-leaves")).toBeNull();
    }

    // Filtered empty state (activeFilterCount > 0) switches to FallenLeavesIllustration
    fireEvent.click(screen.getByRole("button", { name: "Decks" }));
    expect(
      await screen.findByRole("heading", { name: "No matching collections" }),
    ).toBeInTheDocument();
    expect(container.querySelector(".momiji-fallen-leaves")).toBeInTheDocument();
    expect(container.querySelector(".collections-empty-art")).toBeNull();

    // Clearing filters from empty-state action restores the active tab's stationery illustration
    const emptyActions = container.querySelector(".collections-empty-actions");
    expect(emptyActions).toBeInTheDocument();
    fireEvent.click(
      within(emptyActions as HTMLElement).getByRole("button", { name: "Clear filters" }),
    );
    expect(
      await screen.findByRole("heading", { name: "No published collections yet" }),
    ).toBeInTheDocument();
    expect(container.querySelector(".collections-empty-art")).toHaveAttribute(
      "data-illustration",
      "published",
    );
    expect(container.querySelector(".momiji-fallen-leaves")).toBeNull();
  });
});
