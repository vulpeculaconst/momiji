import "@testing-library/jest-dom/vitest";
import { cleanup, fireEvent, screen } from "@testing-library/react";
import { HttpResponse, http } from "msw";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { setupMswServer } from "../../__tests__/mswServer";
import {
  apiErrorResponse,
  authBootstrapHandlers,
  dumpWebStorage,
  EMPTY_SRS_SETTINGS,
  EMPTY_SRS_SUMMARY,
  getRequestMethod,
  getRequestUrl,
  installMemoryWebStorage,
  jsonResponse,
  meFixture,
  renderAuthApp,
  setupAuthTestDom,
  teardownAuthTestDom,
} from "./authTestHarness";

describe("RouteGuards", () => {
  beforeEach(setupAuthTestDom);
  afterEach(teardownAuthTestDom);

  it("gates lexicon behind /login when publicLexiconRead is false and honors login flow", async () => {
    let signedIn = false;
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url = getRequestUrl(input);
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
        const url = getRequestUrl(input);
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
        if (url.includes("/api/v1/me/settings/srs")) {
          return jsonResponse(EMPTY_SRS_SETTINGS);
        }
        if (url.includes("/api/v1/srs/summary")) {
          return jsonResponse(EMPTY_SRS_SUMMARY);
        }
        if (
          url.includes("/api/v1/srs/enrollments") ||
          url.includes("/api/v1/srs/lessons/sessions")
        ) {
          return jsonResponse({ items: [] });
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

    expect(
      await screen.findByRole("heading", { name: "Begin your study shelf" }),
    ).toBeInTheDocument();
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
        const url = getRequestUrl(input);
        const method = getRequestMethod(input, init);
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
        if (url.includes("/api/v1/admin/invites") && method === "GET") {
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
        const url = getRequestUrl(input);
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
});

const server = setupMswServer();

describe("RouteGuards security", () => {
  beforeEach(() => {
    vi.unstubAllGlobals();
    setupAuthTestDom();
    installMemoryWebStorage();
  });
  afterEach(teardownAuthTestDom);

  it("fails closed on 401 for protected routes without leaking protected UI or web storage PII", async () => {
    server.use(...authBootstrapHandlers({ me: null }));

    await renderAuthApp(["/settings/account"]);

    expect(await screen.findByRole("heading", { name: "Sign in to Momiji" })).toBeInTheDocument();
    expect(
      screen.queryByRole("heading", { name: "Account & active sessions" }),
    ).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /Account menu/i })).not.toBeInTheDocument();
    expect(dumpWebStorage()).toBe("");
  });

  it("clears protected UI and redirects to /login when an active session expires with 401", async () => {
    let sessionValid = true;
    server.use(
      http.get("*/api/v1/auth/status", () =>
        HttpResponse.json({
          setupRequired: false,
          registrationMode: "invite",
          publicLexiconRead: false,
        }),
      ),
      http.get("*/api/v1/me", () =>
        sessionValid
          ? HttpResponse.json(
              meFixture({
                username: "akari",
                displayName: "Akari",
                email: "akari@example.edu",
              }),
            )
          : apiErrorResponse(401, "auth.unauthorized", "Session expired."),
      ),
      http.get("*/api/v1/me/sessions", () => {
        sessionValid = false;
        return apiErrorResponse(401, "auth.unauthorized", "Session expired.");
      }),
    );

    await renderAuthApp(["/settings/account"]);

    expect(await screen.findByRole("heading", { name: "Sign in to Momiji" })).toBeInTheDocument();
    expect(
      screen.queryByRole("heading", { name: "Account & active sessions" }),
    ).not.toBeInTheDocument();
    const storage = dumpWebStorage();
    expect(storage).not.toContain("akari@example.edu");
    expect(storage).not.toContain("usr_actor");
  });

  it("fails closed on 403 capability denial and withholds admin UI", async () => {
    server.use(
      ...authBootstrapHandlers({
        me: meFixture({
          globalRole: "user",
          capabilities: ["lexicon.read"],
        }),
      }),
      http.get("*/api/v1/admin/users", () =>
        apiErrorResponse(403, "auth.forbidden", "Administrator access required."),
      ),
      http.get("*/api/v1/admin/invites", () =>
        apiErrorResponse(403, "auth.forbidden", "Administrator access required."),
      ),
    );

    await renderAuthApp(["/settings/admin/users"]);

    expect(
      await screen.findByRole("heading", {
        name: "You do not have permission to perform this action.",
      }),
    ).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Create user" })).not.toBeInTheDocument();
    expect(screen.queryByRole("heading", { name: "Users" })).not.toBeInTheDocument();
    const storage = dumpWebStorage();
    expect(storage).not.toContain("akari@example.edu");
  });
});
