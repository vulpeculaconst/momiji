import "@testing-library/jest-dom/vitest";
import { cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  getRequestMethod,
  getRequestUrl,
  jsonResponse,
  renderAuthApp,
  setupAuthTestDom,
  teardownAuthTestDom,
} from "./authTestHarness";

describe("AuthProvider", () => {
  beforeEach(setupAuthTestDom);
  afterEach(teardownAuthTestDom);

  it("keeps session on 403 invalid_current_password, clears queryClient on logout & 401 unauthorized", async () => {
    let signedIn = true;
    let expireSession = false;

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url = getRequestUrl(input);
        if (url.endsWith("/api/v1/auth/status")) {
          return jsonResponse({
            setupRequired: false,
            registrationMode: "invite",
            publicLexiconRead: false,
          });
        }
        if (url.endsWith("/api/v1/me")) {
          if (!signedIn || expireSession) {
            return jsonResponse(
              { code: "auth.unauthorized", message: "Authentication required." },
              401,
            );
          }
          return jsonResponse({
            id: "usr_akari",
            username: "akari",
            displayName: "Akari",
            globalRole: "user",
            mustChangePassword: false,
            capabilities: ["lexicon.read"],
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        if (url.endsWith("/api/v1/me/sessions")) {
          if (expireSession) {
            return jsonResponse(
              { code: "auth.unauthorized", message: "Authentication required." },
              401,
            );
          }
          return jsonResponse({
            total: 1,
            items: [
              {
                id: "ses_1",
                kind: "web",
                label: "Firefox",
                authMethod: "password",
                current: true,
                lastSeenAt: "2026-12-13T12:00:00Z",
                createdAt: "2026-12-13T10:00:00Z",
                idleExpiresAt: "2026-12-20T10:00:00Z",
                expiresAt: "2026-12-27T10:00:00Z",
              },
            ],
          });
        }
        if (url.endsWith("/api/v1/me/password")) {
          return jsonResponse(
            { code: "auth.invalid_current_password", message: "Current password is incorrect." },
            403,
          );
        }
        if (url.endsWith("/api/v1/auth/logout")) {
          signedIn = false;
          return new Response(null, { status: 204 });
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    const { queryClient } = await renderAuthApp(["/settings/account"]);

    expect(
      await screen.findByRole("heading", { name: "Account & active sessions" }),
    ).toBeInTheDocument();
    expect(await screen.findByText("Firefox")).toBeInTheDocument();

    queryClient.setQueryData(["kanji", "list"], { total: 99, items: [] });

    fireEvent.change(screen.getByLabelText("Current password"), { target: { value: "wrong-pw" } });
    fireEvent.change(screen.getByLabelText("New password"), {
      target: { value: "valid-new-password-123" },
    });
    fireEvent.change(screen.getByLabelText("Confirm new password"), {
      target: { value: "valid-new-password-123" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Change password" }));

    expect(await screen.findByText("Current password is incorrect.")).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "Account & active sessions" })).toBeInTheDocument();
    expect(queryClient.getQueryData(["kanji", "list"])).toBeDefined();

    // Signing out clears React Query cache and navigates to /login.
    fireEvent.click(screen.getByRole("button", { name: /Account menu/i }));
    const [signOutBtn] = screen.getAllByRole("button", { name: "Sign out" });
    if (!signOutBtn) {
      throw new Error("Expected Sign out button");
    }
    fireEvent.click(signOutBtn);

    expect(await screen.findByRole("heading", { name: "Sign in to Momiji" })).toBeInTheDocument();
    expect(queryClient.getQueryData(["kanji", "list"])).toBeUndefined();

    // Verify 401 auth.unauthorized while signed in clears cached queries too.
    cleanup();
    signedIn = true;
    const secondRender = await renderAuthApp(["/settings/account"]);
    expect(await screen.findByText("Firefox")).toBeInTheDocument();
    secondRender.queryClient.setQueryData(["kanji", "list"], { total: 42, items: [] });

    expireSession = true;
    await secondRender.queryClient.invalidateQueries({ queryKey: ["me", "sessions"] });

    await waitFor(() => {
      expect(secondRender.queryClient.getQueryData(["kanji", "list"])).toBeUndefined();
    });
  });

  it("preserves dirty AccountSettingsPage edits across refetches, validates fields accessibly, and handles AdminUsersPage pagination + dirty patches", async () => {
    const patchBodies: Array<Record<string, unknown>> = [];
    let fetchCount = 0;

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url = getRequestUrl(input);
        const method = getRequestMethod(input, init);
        if (url.endsWith("/api/v1/auth/status")) {
          return jsonResponse({
            setupRequired: false,
            registrationMode: "invite",
            publicLexiconRead: false,
          });
        }
        if (url.endsWith("/api/v1/me") && method === "GET") {
          fetchCount += 1;
          return jsonResponse({
            id: "usr_admin",
            username: "akari",
            displayName: fetchCount > 1 ? "Server Name" : "Akari",
            email: "akari@example.org",
            globalRole: "admin",
            mustChangePassword: false,
            capabilities: ["lexicon.read", "lexicon.write", "admin.users", "admin.invites"],
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        if (url.endsWith("/api/v1/me") && method === "PATCH") {
          return jsonResponse(
            {
              code: "validation.failed",
              message: "Invalid input.",
              issues: [{ field: "email", code: "validation.invalid_email" }],
            },
            422,
          );
        }
        if (url.endsWith("/api/v1/me/sessions")) {
          return jsonResponse({ total: 0, items: [] });
        }
        if (url.includes("/api/v1/admin/users?") && method === "GET") {
          if (url.includes("cursor=page2")) {
            return jsonResponse({
              total: 2,
              items: [
                {
                  id: "usr_two",
                  username: "ren",
                  displayName: "Ren",
                  globalRole: "curator",
                  mustChangePassword: false,
                  createdAt: "2026-12-13T00:00:00Z",
                  updatedAt: "2026-12-13T00:00:00Z",
                },
              ],
            });
          }
          return jsonResponse({
            total: 2,
            nextCursor: "page2",
            items: [
              {
                id: "usr_one",
                username: "kenji",
                displayName: "Kenji",
                email: "kenji@example.org",
                globalRole: "user",
                mustChangePassword: false,
                createdAt: "2026-12-13T00:00:00Z",
                updatedAt: "2026-12-13T00:00:00Z",
              },
            ],
          });
        }
        if (url.endsWith("/api/v1/admin/users/usr_one") && method === "PATCH") {
          const rawBody =
            input instanceof Request ? await input.clone().text() : String(init?.body ?? "{}");
          const body = JSON.parse(rawBody) as Record<string, unknown>;
          patchBodies.push(body);
          return jsonResponse({
            id: "usr_one",
            username: "kenji",
            displayName: body.displayName ?? "Kenji",
            email: "kenji@example.org",
            globalRole: "user",
            mustChangePassword: false,
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    const { queryClient } = await renderAuthApp(["/settings/account"]);
    const displayNameInput = await screen.findByLabelText("Display name (optional)");
    fireEvent.change(displayNameInput, { target: { value: "Unsaved Draft" } });

    await queryClient.refetchQueries({ queryKey: ["me"] });
    expect((screen.getByLabelText("Display name (optional)") as HTMLInputElement).value).toBe(
      "Unsaved Draft",
    );

    fireEvent.change(screen.getByLabelText("Email (optional)"), {
      target: { value: "taken@example.org" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Save profile" }));

    await waitFor(() => {
      const emailInput = screen.getByLabelText("Email (optional)");
      expect(emailInput).toHaveAttribute("aria-invalid", "true");
      expect(emailInput).toHaveAttribute("aria-describedby");
    });
    const main = screen.getByRole("main");
    const emailFieldAlert = within(main).getByRole("alert");
    expect(emailFieldAlert).toHaveClass("field-error");
    expect(
      within(main).queryByText("Please check the highlighted fields."),
    ).not.toBeInTheDocument();
    expect(main.querySelector('.momiji-alert-banner[data-tone="error"]')).toBeNull();

    cleanup();
    await renderAuthApp(["/settings/admin/users"]);
    expect(await screen.findByText("@kenji")).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "Load more users" }));
    expect(await screen.findByText("@ren")).toBeInTheDocument();

    const [editFirstBtn] = screen.getAllByRole("button", { name: "Edit" });
    if (!editFirstBtn) {
      throw new Error("Expected Edit button");
    }
    fireEvent.click(editFirstBtn);
    const editDialog = screen.getByRole("dialog", { name: "Edit kenji" });
    const editName = within(editDialog).getByLabelText("Display name (optional)");
    fireEvent.change(editName, { target: { value: "Kenji Updated" } });
    fireEvent.click(within(editDialog).getByRole("button", { name: "Save changes" }));

    await waitFor(() => {
      expect(patchBodies).toEqual([{ displayName: "Kenji Updated" }]);
    });
  });
});
