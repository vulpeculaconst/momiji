import { cleanup, fireEvent, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { setupMswServer } from "../../__tests__/mswServer";
import {
  expectNoInjectedMarkup,
  installCollectionsMatchMediaStub,
  jsonResponse,
  mswApiError,
  renderCollectionsHarness,
  XSS,
} from "./collectionsTestHarness";
import { ShareCollectionDialog } from "./ShareCollectionDialog";

const server = setupMswServer();

describe("ShareCollectionDialog", () => {
  beforeEach(() => {
    installCollectionsMatchMediaStub();
  });

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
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

    const onClose = vi.fn();
    const { rerenderWithHarness } = await renderCollectionsHarness(
      <ShareCollectionDialog
        open={true}
        onClose={onClose}
        collectionId="col_1"
        collectionTitle="Genki I"
      />,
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

    rerenderWithHarness(
      <ShareCollectionDialog
        open={false}
        onClose={onClose}
        collectionId="col_1"
        collectionTitle="Genki I"
      />,
    );
    rerenderWithHarness(
      <ShareCollectionDialog
        open={true}
        onClose={onClose}
        collectionId="col_1"
        collectionTitle="Genki I"
      />,
    );

    const reopened = await screen.findByRole("dialog", { name: "Share deck" });
    expect(
      within(reopened).queryByText("No active user was found with that username."),
    ).not.toBeInTheDocument();
  });
});

describe("ShareCollectionDialog accessibility & security", () => {
  beforeEach(() => {
    installCollectionsMatchMediaStub();
  });

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("has no axe violations with members loaded; XSS in title and member names renders as text", async () => {
    server.use(
      http.get("*/api/v1/collections/col_1/external-kanji", () =>
        HttpResponse.json({
          collectionId: "col_1",
          externalKanjiCount: 0,
          affectedVocabCount: 0,
          items: [],
        }),
      ),
      http.get("*/api/v1/collections/col_1/members", () =>
        HttpResponse.json({
          items: [
            {
              userId: "usr_2",
              username: "ken",
              displayName: XSS.note,
              role: "viewer",
              createdAt: "2026-12-13T00:00:00Z",
            },
            {
              userId: "usr_3",
              username: "aiko",
              displayName: XSS.styled,
              role: "editor",
              createdAt: "2026-12-13T00:00:00Z",
            },
          ],
        }),
      ),
    );

    const { container } = await renderCollectionsHarness(
      <ShareCollectionDialog
        open={true}
        onClose={vi.fn()}
        collectionId="col_1"
        collectionTitle={XSS.title}
      />,
    );

    const dialog = await screen.findByRole("dialog", { name: "Share deck" });
    expect(await within(dialog).findByText(XSS.note)).toBeInTheDocument();
    expect(within(dialog).getByText(XSS.styled)).toBeInTheDocument();
    expect(within(dialog).getByText(XSS.title)).toBeInTheDocument();
    expectNoInjectedMarkup(container);
    expect(await axe(container)).toHaveNoViolations();
  });

  it("fails closed on 403 listing members: shows an alert, renders no member controls, passes axe", async () => {
    server.use(
      http.get("*/api/v1/collections/col_1/external-kanji", () =>
        HttpResponse.json({
          collectionId: "col_1",
          externalKanjiCount: 0,
          affectedVocabCount: 0,
          items: [],
        }),
      ),
      http.get("*/api/v1/collections/col_1/members", () => mswApiError(403, "auth.forbidden")),
    );

    const { container } = await renderCollectionsHarness(
      <ShareCollectionDialog
        open={true}
        onClose={vi.fn()}
        collectionId="col_1"
        collectionTitle="Genki I"
      />,
    );

    const dialog = await screen.findByRole("dialog", { name: "Share deck" });
    expect(await within(dialog).findByRole("alert")).toBeInTheDocument();
    expect(within(dialog).queryByText(/@ken/)).not.toBeInTheDocument();
    expect(within(dialog).queryByRole("button", { name: /Remove member/ })).not.toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
  });

  it("surfaces a 403 on add-member as an alert without adding the user, and passes axe", async () => {
    const user = userEvent.setup();
    const posted: unknown[] = [];
    server.use(
      http.get("*/api/v1/collections/col_1/external-kanji", () =>
        HttpResponse.json({
          collectionId: "col_1",
          externalKanjiCount: 0,
          affectedVocabCount: 0,
          items: [],
        }),
      ),
      http.get("*/api/v1/collections/col_1/members", () => HttpResponse.json({ items: [] })),
      http.post("*/api/v1/collections/col_1/members", async ({ request }) => {
        posted.push(await request.json());
        return mswApiError(403, "auth.forbidden");
      }),
    );

    const { container } = await renderCollectionsHarness(
      <ShareCollectionDialog
        open={true}
        onClose={vi.fn()}
        collectionId="col_1"
        collectionTitle="Genki I"
      />,
    );

    const dialog = await screen.findByRole("dialog", { name: "Share deck" });
    await user.type(within(dialog).getByLabelText("Username"), "ghost");
    await user.click(within(dialog).getByRole("button", { name: "Add member" }));

    expect(await within(dialog).findByRole("alert")).toBeInTheDocument();
    expect(posted).toEqual([{ username: "ghost", role: "viewer" }]);
    expect(within(dialog).queryByText("@ghost")).not.toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
  });

  it("renders non-blocking external kanji warning banner when externalKanjiCount > 0", async () => {
    server.use(
      http.get("*/api/v1/collections/col_1/members", () => HttpResponse.json({ items: [] })),
      http.get("*/api/v1/collections/col_1/external-kanji", () =>
        HttpResponse.json({
          collectionId: "col_1",
          externalKanjiCount: 1,
          affectedVocabCount: 1,
          items: [
            {
              entryId: "k_katsu",
              character: "活",
              displayName: "lively",
              vocabRefs: [{ entryId: "v_seikatsu", displayForm: "生活", gloss: "daily life" }],
            },
          ],
        }),
      ),
    );

    const { container } = await renderCollectionsHarness(
      <ShareCollectionDialog
        open={true}
        onClose={vi.fn()}
        collectionId="col_1"
        collectionTitle="Genki I"
      />,
    );

    const dialog = await screen.findByRole("dialog", { name: "Share deck" });
    const alert = await within(dialog).findByRole("alert");
    expect(alert).toHaveTextContent("External kanji dependencies");
    expect(alert).toHaveTextContent("活");
    expect(alert).toHaveTextContent("Affects 1 vocabulary word.");
    expect(within(dialog).getByLabelText("Username")).toBeEnabled();
    fireEvent.change(within(dialog).getByLabelText("Username"), { target: { value: "hana" } });
    expect(within(dialog).getByRole("button", { name: "Add member" })).toBeEnabled();
    expect(await axe(container)).toHaveNoViolations();
  });
});
