import { cleanup, fireEvent, screen, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  installCollectionsMatchMediaStub,
  jsonResponse,
  renderCollectionsHarness,
} from "./collectionsTestHarness";
import { ShareCollectionDialog } from "./ShareCollectionDialog";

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
