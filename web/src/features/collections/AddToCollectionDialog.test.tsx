import { cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { setupMswServer } from "../../__tests__/mswServer";
import { AddToCollectionDialog } from "./AddToCollectionDialog";
import {
  expectNoInjectedMarkup,
  installCollectionsMatchMediaStub,
  jsonResponse,
  makeDetail,
  makeSummary,
  mswApiError,
  renderCollectionsHarness,
  XSS,
} from "./collectionsTestHarness";

const server = setupMswServer();

describe("AddToCollectionDialog", () => {
  beforeEach(() => {
    installCollectionsMatchMediaStub();
  });

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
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
                  description: null,
                  position: 0,
                  itemCount: 0,
                  totalItemCount: 0,
                  childCount: 0,
                  settings: {
                    defaultIncludeComponents: "recursive",
                    defaultSkipEarlierItems: true,
                  },
                  effectiveSettings: {
                    defaultIncludeComponents: "recursive",
                    defaultSkipEarlierItems: true,
                    enabledLocales: ["en"],
                    primaryLocale: "en",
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

    const onClose = vi.fn();
    await renderCollectionsHarness(
      <AddToCollectionDialog
        open={true}
        onClose={onClose}
        entryId="k_sakura"
        entryKind="kanji"
        entryLabel="桜 (cherry blossom)"
      />,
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
});

describe("AddToCollectionDialog accessibility & security", () => {
  beforeEach(() => {
    installCollectionsMatchMediaStub();
  });

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("requests editable-only decks, renders XSS titles and notes as text, and passes axe", async () => {
    const user = userEvent.setup();
    const listUrls: URL[] = [];
    const addBodies: unknown[] = [];
    server.use(
      http.get("*/api/v1/collections", ({ request }) => {
        listUrls.push(new URL(request.url));
        return HttpResponse.json({
          items: [makeSummary({ id: "col_xss", title: XSS.title, childCount: 0 })],
          total: 1,
        });
      }),
      http.post("*/api/v1/collections/col_xss/items", async ({ request }) => {
        addBodies.push(await request.json());
        return mswApiError(403, "auth.forbidden");
      }),
    );

    const { container } = await renderCollectionsHarness(
      <AddToCollectionDialog
        open={true}
        onClose={vi.fn()}
        entryId="k_sakura"
        entryKind="kanji"
        entryLabel={XSS.description}
      />,
    );

    const dialog = await screen.findByRole("dialog", { name: "Add to deck" });
    expect(await within(dialog).findByText(XSS.title)).toBeInTheDocument();
    expect(within(dialog).getByText(XSS.description)).toBeInTheDocument();
    expect(listUrls[0]?.searchParams.get("editableOnly")).toBe("true");
    expectNoInjectedMarkup(container);
    expect(await axe(container)).toHaveNoViolations();

    await user.type(within(dialog).getByLabelText("Shared note (optional)"), XSS.note);
    await user.click(within(dialog).getByRole("button", { name: "Add" }));

    // 403 on the mutation fails closed: alert shown, dialog stays open, nothing injected.
    expect(await within(dialog).findByRole("alert")).toBeInTheDocument();
    expect(addBodies).toHaveLength(1);
    expect(addBodies[0]).toMatchObject({ entries: [{ entryId: "k_sakura", note: XSS.note }] });
    expect(screen.getByRole("dialog", { name: "Add to deck" })).toBeInTheDocument();
    expectNoInjectedMarkup(container);
    expect(await axe(container)).toHaveNoViolations();
  });

  it("fails closed on 403 loading editable decks: alert, no deck targets, Add disabled, passes axe", async () => {
    server.use(http.get("*/api/v1/collections", () => mswApiError(403, "auth.forbidden")));

    const { container } = await renderCollectionsHarness(
      <AddToCollectionDialog
        open={true}
        onClose={vi.fn()}
        entryId="k_sakura"
        entryKind="kanji"
        entryLabel="桜"
      />,
    );

    const dialog = await screen.findByRole("dialog", { name: "Add to deck" });
    expect(await within(dialog).findByRole("alert")).toBeInTheDocument();
    expect(within(dialog).queryByText("JLPT N5 Foundation")).not.toBeInTheDocument();
    expect(within(dialog).getByRole("button", { name: "Add" })).toBeDisabled();
    expect(await axe(container)).toHaveNoViolations();
  });

  it("enables IncludeComponentsPicker for vocabulary entries and sends includeComponents", async () => {
    const user = userEvent.setup();
    const addBodies: Array<Record<string, unknown>> = [];
    server.use(
      http.get("*/api/v1/collections", () =>
        HttpResponse.json({
          items: [
            makeSummary({
              id: "col_v",
              title: "Vocab Deck",
              effectiveSettings: {
                defaultIncludeComponents: "direct",
                defaultSkipEarlierItems: true,
                enabledLocales: ["en"],
                primaryLocale: "en",
              },
            }),
          ],
          total: 1,
        }),
      ),
      http.get("*/api/v1/collections/col_v", () =>
        HttpResponse.json(
          makeDetail({
            id: "col_v",
            title: "Vocab Deck",
            effectiveSettings: {
              defaultIncludeComponents: "direct",
              defaultSkipEarlierItems: true,
              enabledLocales: ["en"],
              primaryLocale: "en",
            },
          }),
        ),
      ),
      http.post("*/api/v1/collections/col_v/items", async ({ request }) => {
        addBodies.push((await request.json()) as Record<string, unknown>);
        return HttpResponse.json({
          added: [{ entryId: "voc_taberu", kind: "vocab", addedAsComponent: false }],
          skippedAlreadyPresent: [],
          skippedCoveredByEarlierItems: [],
          totalItems: 1,
        });
      }),
    );

    await renderCollectionsHarness(
      <AddToCollectionDialog
        open={true}
        onClose={vi.fn()}
        entryId="voc_taberu"
        entryKind="vocab"
        entryLabel="食べる"
      />,
    );

    const dialog = await screen.findByRole("dialog", { name: "Add to deck" });
    expect(await within(dialog).findByText("Vocab Deck")).toBeInTheDocument();
    expect(within(dialog).getByText(/Components:/)).toBeInTheDocument();

    await user.click(within(dialog).getByRole("button", { name: "Add" }));
    await waitFor(() => {
      expect(addBodies).toHaveLength(1);
    });
    expect(addBodies[0]).toMatchObject({
      entries: [{ entryId: "voc_taberu" }],
      includeComponents: "direct",
    });
  });
});
