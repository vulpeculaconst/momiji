import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter } from "react-router";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { App } from "../../App";
import { ToastProvider } from "../../ui";

vi.mock("virtual:pwa-register/react", () => ({
  useRegisterSW: () => ({
    needRefresh: [false, vi.fn()],
    offlineReady: [false, vi.fn()],
    updateServiceWorker: vi.fn(async () => {}),
  }),
}));

function jsonResponse(payload: unknown, status = 200): Response {
  return new Response(JSON.stringify(payload), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

async function renderAuthApp(initialEntries: string[] = ["/"]) {
  const i18n = await createI18nInstance({
    lng: "en",
    plugins: [initReactI18next],
  });
  const queryClient = new QueryClient({
    defaultOptions: {
      queries: { retry: false },
      mutations: { retry: false },
    },
  });

  const view = render(
    <I18nextProvider i18n={i18n}>
      <QueryClientProvider client={queryClient}>
        <MemoryRouter initialEntries={initialEntries}>
          <ToastProvider>
            <App />
          </ToastProvider>
        </MemoryRouter>
      </QueryClientProvider>
    </I18nextProvider>,
  );

  return { queryClient, ...view };
}

describe("Momiji Auth & Admin UI Flows", () => {
  beforeEach(() => {
    document.head.innerHTML = `<meta name="color-scheme" content="light dark" />`;
    window.history.replaceState(null, "", "/");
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
    window.history.replaceState(null, "", "/");
  });

  it("redirects to /setup when setupRequired is true and bootstraps initial admin", async () => {
    let setupDone = false;
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        if (url.endsWith("/api/v1/auth/status")) {
          return jsonResponse({
            setupRequired: !setupDone,
            registrationMode: "invite",
            publicLexiconRead: false,
          });
        }
        if (url.endsWith("/api/v1/auth/setup") && (init?.method ?? "POST") === "POST") {
          setupDone = true;
          return jsonResponse(
            {
              expiresAt: "2026-12-20T00:00:00Z",
              user: {
                id: "usr_admin",
                username: "admin",
                displayName: "Admin",
                globalRole: "admin",
                mustChangePassword: false,
                capabilities: ["lexicon.read", "lexicon.write", "admin.users", "admin.invites"],
              },
            },
            201,
          );
        }
        if (url.endsWith("/api/v1/me")) {
          return setupDone
            ? jsonResponse({
                id: "usr_admin",
                username: "admin",
                displayName: "Admin",
                globalRole: "admin",
                mustChangePassword: false,
                capabilities: ["lexicon.read", "lexicon.write", "admin.users", "admin.invites"],
                createdAt: "2026-12-13T00:00:00Z",
                updatedAt: "2026-12-13T00:00:00Z",
              })
            : jsonResponse({ code: "auth.unauthorized", message: "Authentication required." }, 401);
        }
        if (url.includes("/api/v1/lexicon/entries")) {
          return jsonResponse({ total: 0, kanjiTotal: 0, radicalTotal: 0, items: [] });
        }
        if (url.includes("/api/v1/kanji") || url.includes("/api/v1/radicals")) {
          return jsonResponse({ total: 0, items: [] });
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    await renderAuthApp(["/"]);

    expect(
      await screen.findByRole("heading", { name: "Create the first administrator" }),
    ).toBeInTheDocument();

    fireEvent.change(screen.getByLabelText("Setup token"), { target: { value: "setup-secret" } });
    fireEvent.change(screen.getByLabelText("Username"), { target: { value: "admin" } });
    fireEvent.change(screen.getByLabelText("Password"), {
      target: { value: "correct horse battery staple" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Create initial admin" }));

    expect(await screen.findByRole("heading", { name: "Lexicon Index" })).toBeInTheDocument();
  });

  it("gates lexicon behind /login when publicLexiconRead is false and honors login flow", async () => {
    let signedIn = false;
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        if (url.endsWith("/api/v1/auth/status")) {
          return jsonResponse({
            setupRequired: false,
            registrationMode: "closed",
            publicLexiconRead: false,
          });
        }
        if (url.endsWith("/api/v1/auth/login")) {
          signedIn = true;
          return jsonResponse({
            expiresAt: "2026-12-20T00:00:00Z",
            user: {
              id: "usr_akari",
              username: "akari",
              displayName: "Akari",
              globalRole: "user",
              mustChangePassword: false,
              capabilities: ["lexicon.read"],
            },
          });
        }
        if (url.endsWith("/api/v1/me")) {
          return signedIn
            ? jsonResponse({
                id: "usr_akari",
                username: "akari",
                displayName: "Akari",
                globalRole: "user",
                mustChangePassword: false,
                capabilities: ["lexicon.read"],
                createdAt: "2026-12-13T00:00:00Z",
                updatedAt: "2026-12-13T00:00:00Z",
              })
            : jsonResponse({ code: "auth.unauthorized", message: "Authentication required." }, 401);
        }
        if (url.includes("/api/v1/lexicon/entries")) {
          return jsonResponse({ total: 0, kanjiTotal: 0, radicalTotal: 0, items: [] });
        }
        if (url.includes("/api/v1/kanji") || url.includes("/api/v1/radicals")) {
          return jsonResponse({ total: 10, items: [] });
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    await renderAuthApp(["/lexicon/kanji"]);

    expect(await screen.findByRole("heading", { name: "Sign in to Momiji" })).toBeInTheDocument();
    expect(screen.getByText(/Self-registration is disabled on this server/)).toBeInTheDocument();

    fireEvent.change(screen.getByLabelText("Username or email"), { target: { value: "akari" } });
    fireEvent.change(screen.getByLabelText("Password"), {
      target: { value: "long-enough-secret-pass" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Sign in" }));

    expect(await screen.findByRole("button", { name: /Account menu/i })).toBeInTheDocument();
  });

  it("forces users with mustChangePassword=true to /account/password-required", async () => {
    let mustChange = true;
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
            id: "usr_temp",
            username: "akari",
            displayName: "Akari",
            globalRole: "user",
            mustChangePassword: mustChange,
            capabilities: ["lexicon.read"],
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        if (url.endsWith("/api/v1/me/password")) {
          mustChange = false;
          return jsonResponse({
            expiresAt: "2026-12-20T00:00:00Z",
            user: {
              id: "usr_temp",
              username: "akari",
              displayName: "Akari",
              globalRole: "user",
              mustChangePassword: false,
              capabilities: ["lexicon.read"],
              createdAt: "2026-12-13T00:00:00Z",
              updatedAt: "2026-12-13T00:00:00Z",
            },
          });
        }
        if (url.includes("/api/v1/lexicon/entries")) {
          return jsonResponse({ total: 0, kanjiTotal: 0, radicalTotal: 0, items: [] });
        }
        if (url.includes("/api/v1/kanji") || url.includes("/api/v1/radicals")) {
          return jsonResponse({ total: 5, items: [] });
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    await renderAuthApp(["/"]);

    expect(
      await screen.findByRole("heading", { name: "Update your temporary password" }),
    ).toBeInTheDocument();

    fireEvent.change(screen.getByLabelText("Current password"), {
      target: { value: "old-temp-pw" },
    });
    fireEvent.change(screen.getByLabelText("New password"), {
      target: { value: "brand-new-passphrase" },
    });
    fireEvent.change(screen.getByLabelText("Confirm new password"), {
      target: { value: "brand-new-passphrase" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Change password" }));

    expect(await screen.findByRole("heading", { name: "Lexicon Index" })).toBeInTheDocument();
  });

  it("reads and immediately scrubs fragment invite and reset tokens", async () => {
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
          return jsonResponse(
            { code: "auth.unauthorized", message: "Authentication required." },
            401,
          );
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    window.history.replaceState(null, "", "/register#inv_tok_secret_123");
    await renderAuthApp(["/register"]);

    const inviteInput = (await screen.findByLabelText("Invite token")) as HTMLInputElement;
    expect(inviteInput.value).toBe("inv_tok_secret_123");
    expect(window.location.hash).toBe("");

    cleanup();

    window.history.replaceState(null, "", "/reset-password#rst_tok_secret_456");
    await renderAuthApp(["/reset-password"]);

    const resetInput = (await screen.findByLabelText("Reset token")) as HTMLInputElement;
    expect(resetInput.value).toBe("rst_tok_secret_456");
    expect(window.location.hash).toBe("");
  });

  it("keeps session on 403 invalid_current_password, clears queryClient on logout & 401 unauthorized", async () => {
    let signedIn = true;
    let expireSession = false;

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

  it("enforces admin capabilities and renders AdminUsersPage & AdminInvitesPage", async () => {
    let role: "user" | "admin" = "user";
    const capabilities = () =>
      role === "admin"
        ? ["lexicon.read", "lexicon.write", "admin.users", "admin.invites"]
        : ["lexicon.read"];

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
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
            id: "usr_actor",
            username: "akari",
            displayName: "Akari",
            globalRole: role,
            mustChangePassword: false,
            capabilities: capabilities(),
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        if (url.includes("/api/v1/admin/users/usr_target/reset-link")) {
          return jsonResponse(
            {
              token: "rst_once_secret",
              path: "/reset-password#rst_once_secret",
              url: "https://momiji.example/reset-password#rst_once_secret",
              expiresAt: "2026-12-13T18:00:00Z",
            },
            201,
          );
        }
        if (url.includes("/api/v1/admin/users")) {
          return jsonResponse({
            total: 1,
            items: [
              {
                id: "usr_target",
                username: "kenji",
                displayName: "Kenji",
                globalRole: "user",
                mustChangePassword: false,
                createdAt: "2026-12-13T00:00:00Z",
                updatedAt: "2026-12-13T00:00:00Z",
              },
            ],
          });
        }
        if (url.includes("/api/v1/admin/invites") && (init?.method ?? "GET") === "GET") {
          return jsonResponse({
            total: 1,
            items: [
              {
                id: "inv_1",
                note: "Fall cohort",
                role: "user",
                maxUses: 5,
                useCount: 1,
                createdByUsername: "akari",
                createdAt: "2026-12-13T00:00:00Z",
              },
            ],
          });
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    await renderAuthApp(["/settings/admin/users"]);
    expect(
      await screen.findByRole("heading", {
        name: "You do not have permission to perform this action.",
      }),
    ).toBeInTheDocument();

    cleanup();
    role = "admin";
    await renderAuthApp(["/settings/admin/users"]);

    expect(await screen.findByText("@kenji")).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Reset link" }));
    expect(
      await screen.findByRole("heading", { name: "Create password reset link" }),
    ).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "Generate reset link" }));
    expect(
      await screen.findByDisplayValue("https://momiji.example/reset-password#rst_once_secret"),
    ).toBeInTheDocument();

    cleanup();
    await renderAuthApp(["/settings/admin/invites"]);
    expect(await screen.findByText("Fall cohort")).toBeInTheDocument();
  });

  it("shows a retry error folio instead of /login when bootstrap fails and blocks public lexicon during mustChangePassword", async () => {
    let statusHealthy = false;
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        if (url.endsWith("/api/v1/auth/status")) {
          if (!statusHealthy) {
            return jsonResponse({ code: "service_unavailable", message: "Backend starting." }, 503);
          }
          return jsonResponse({
            setupRequired: false,
            registrationMode: "invite",
            publicLexiconRead: true,
          });
        }
        if (url.endsWith("/api/v1/me")) {
          return jsonResponse({
            id: "usr_temp",
            username: "akari",
            displayName: "Akari",
            globalRole: "user",
            mustChangePassword: true,
            capabilities: ["lexicon.read"],
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    await renderAuthApp(["/lexicon/kanji"]);

    expect(
      await screen.findByRole("heading", { name: "Unable to connect to Momiji" }),
    ).toBeInTheDocument();
    expect(screen.queryByRole("heading", { name: "Sign in to Momiji" })).not.toBeInTheDocument();

    statusHealthy = true;
    fireEvent.click(screen.getByRole("button", { name: "Try again" }));

    expect(
      await screen.findByRole("heading", { name: "Update your temporary password" }),
    ).toBeInTheDocument();
  });

  it("preserves dirty AccountSettingsPage edits across refetches, validates fields accessibly, and handles AdminUsersPage pagination + dirty patches", async () => {
    const patchBodies: Array<Record<string, unknown>> = [];
    let fetchCount = 0;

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

  it("suppresses redundant validation headline on LoginPage when field errors are highlighted inline and renders unhighlighted issues directly", async () => {
    let loginIssueField: "identifier" | "clientType" = "identifier";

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
          return jsonResponse({ code: "unauthorized", message: "Unauthorized" }, 401);
        }
        if (url.endsWith("/api/v1/auth/login") && method === "POST") {
          return jsonResponse(
            {
              code: "validation.failed",
              message: "Invalid input.",
              issues: [{ field: loginIssueField, code: "validation.required" }],
            },
            422,
          );
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    await renderAuthApp(["/login"]);
    const identifierInput = await screen.findByLabelText("Username or email");
    fireEvent.change(identifierInput, {
      target: { value: "hana" },
    });
    fireEvent.change(screen.getByLabelText("Password"), {
      target: { value: "secret123" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Sign in" }));

    await waitFor(() => {
      expect(identifierInput).toHaveAttribute("aria-invalid", "true");
    });
    const loginMain = screen.getByRole("main");
    const fieldAlert = within(loginMain).getByRole("alert");
    expect(fieldAlert).toHaveClass("field-error");
    expect(
      within(loginMain).queryByText("Please check the highlighted fields."),
    ).not.toBeInTheDocument();
    expect(loginMain.querySelector('.momiji-alert-banner[data-tone="error"]')).toBeNull();

    loginIssueField = "clientType";
    fireEvent.click(screen.getByRole("button", { name: "Sign in" }));

    await waitFor(() => {
      expect(loginMain.querySelector('.momiji-alert-banner[data-tone="error"]')).not.toBeNull();
    });
    const bannerAlert = loginMain.querySelector(
      '.momiji-alert-banner[data-tone="error"]',
    ) as HTMLElement;
    expect(bannerAlert).toHaveAttribute("role", "alert");
    expect(
      within(bannerAlert).queryByText("Please check the highlighted fields."),
    ).not.toBeInTheDocument();
  });
});
