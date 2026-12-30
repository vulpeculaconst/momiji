import "@testing-library/jest-dom/vitest";
import type { AdminConfigDTO } from "@momiji/core/api";
import { createI18nInstance } from "@momiji/core/i18n";
import { ApiClientProvider } from "@momiji/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter, Route, Routes } from "react-router";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { setupMswServer } from "../../__tests__/mswServer";
import { apiClient, subscribeAuthError } from "../../lib/api";
import { ToastProvider } from "../../ui/Toast/ToastProvider";
import { AuthProvider, RequireCapability } from "../auth";
import {
  ADMIN_CAPABILITIES,
  apiErrorResponse,
  authBootstrapHandlers,
  meFixture,
  setupAuthTestDom,
  teardownAuthTestDom,
} from "../auth/authTestHarness";
import { AdminUsersPage } from "./AdminUsersPage";

function jsonResponse(payload: unknown, status = 200): Response {
  return new Response(JSON.stringify(payload), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

interface FetchCall {
  url: string;
  method: string;
  body: Record<string, unknown> | null;
}

async function renderAdminUsersPage(options?: {
  adminConfig?: AdminConfigDTO;
  fetchOverride?: (
    url: string,
    method: string,
    body: Record<string, unknown> | null,
  ) => Response | null;
}) {
  const calls: FetchCall[] = [];
  const adminConfig: AdminConfigDTO = options?.adminConfig ?? {
    resetLinkDefaultTtlSeconds: 1800,
    resetLinkMaxTtlSeconds: 86_400,
    inviteDefaultTtlSeconds: 604_800,
    registrationMode: "invite",
  };

  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
      const method = init?.method ?? (input instanceof Request ? input.method : "GET");
      let parsedBody: Record<string, unknown> | null = null;
      if (method !== "GET" && method !== "HEAD") {
        const rawBody =
          input instanceof Request ? await input.clone().text() : String(init?.body ?? "");
        if (rawBody) {
          parsedBody = JSON.parse(rawBody) as Record<string, unknown>;
        }
      }

      calls.push({ url, method, body: parsedBody });

      if (options?.fetchOverride) {
        const custom = options.fetchOverride(url, method, parsedBody);
        if (custom) {
          return custom;
        }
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
          displayName: "Hana Sato",
          email: "hana@example.edu",
          globalRole: "admin",
          mustChangePassword: false,
          capabilities: ["lexicon.read", "lexicon.write", "admin.users", "admin.invites"],
          createdAt: "2026-12-13T00:00:00Z",
          updatedAt: "2026-12-13T00:00:00Z",
        });
      }
      if (url.endsWith("/api/v1/admin/config")) {
        return jsonResponse(adminConfig);
      }
      if (url.includes("/api/v1/admin/users")) {
        return jsonResponse({
          total: 2,
          items: [
            {
              id: "usr_1",
              username: "hana",
              displayName: "Hana Sato",
              email: "hana@example.edu",
              globalRole: "admin",
              mustChangePassword: false,
              lastLoginAt: "2026-12-14T08:00:00Z",
              createdAt: "2026-12-13T00:00:00Z",
              updatedAt: "2026-12-13T00:00:00Z",
            },
            {
              id: "usr_2",
              username: "kenji",
              displayName: "Kenji Mori",
              email: "kenji@example.edu",
              globalRole: "curator",
              mustChangePassword: true,
              disabledAt: "2026-12-14T09:00:00Z",
              createdAt: "2026-12-13T00:00:00Z",
              updatedAt: "2026-12-13T00:00:00Z",
            },
          ],
        });
      }
      return jsonResponse({ code: "not_found", message: "Not found" }, 404);
    }),
  );

  const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
  const qc = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });

  const view = render(
    <I18nextProvider i18n={i18n}>
      <QueryClientProvider client={qc}>
        <MemoryRouter initialEntries={["/settings/admin/users"]}>
          <ToastProvider>
            <ApiClientProvider client={apiClient}>
              <AuthProvider subscribeAuthError={subscribeAuthError}>
                <Routes>
                  <Route
                    path="/settings/admin/users"
                    element={<RequireCapability capability="admin.users" />}
                  >
                    <Route index element={<AdminUsersPage />} />
                  </Route>
                </Routes>
              </AuthProvider>
            </ApiClientProvider>
          </ToastProvider>
        </MemoryRouter>
      </QueryClientProvider>
    </I18nextProvider>,
  );

  return { ...view, calls };
}

describe("AdminUsersPage", () => {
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

  it("renders rows with status/must-change badges, disables reset link for disabled users, and filters via toolbar", async () => {
    const { calls } = await renderAdminUsersPage();

    expect(await screen.findByText("Hana Sato")).toBeInTheDocument();
    expect(screen.getByText("Kenji Mori")).toBeInTheDocument();

    const rows = screen.getAllByRole("listitem");
    const [hanaRow, kenjiRow] = rows;
    if (!hanaRow || !kenjiRow) {
      throw new Error("Expected two user rows");
    }

    // Hana (active, has last login)
    expect(within(hanaRow).getByText("Active")).toBeInTheDocument();
    expect(within(hanaRow).getByRole("button", { name: "Reset link" })).toBeEnabled();

    // Kenji (disabled, mustChangePassword, never logged in)
    expect(within(kenjiRow).getByText("Disabled")).toBeInTheDocument();
    expect(within(kenjiRow).getByText("Password rotation required")).toBeInTheDocument();
    expect(within(kenjiRow).getByText("Never signed in")).toBeInTheDocument();
    expect(within(kenjiRow).getByRole("button", { name: "Reset link" })).toBeDisabled();

    // Search commits immediately on Enter
    const searchInput = screen.getByRole("searchbox");
    fireEvent.change(searchInput, { target: { value: "kenji" } });
    fireEvent.keyDown(searchInput, { key: "Enter" });

    await waitFor(() => {
      expect(calls.some((c) => c.url.includes("q=kenji"))).toBe(true);
    });

    // Role select filter
    const roleCombobox = screen.getByRole("combobox", { name: "Role" });
    fireEvent.click(roleCombobox);
    fireEvent.click(
      within(screen.getByRole("listbox", { name: "Role" })).getByRole("option", {
        name: "Curator",
      }),
    );

    await waitFor(() => {
      expect(calls.some((c) => c.url.includes("role=curator"))).toBe(true);
    });

    // Status segmented filter
    const statusGroup = screen.getByRole("group", { name: "Status" });
    fireEvent.click(within(statusGroup).getByRole("button", { name: "Disabled" }));

    await waitFor(() => {
      expect(calls.some((c) => c.url.includes("status=disabled"))).toBe(true);
    });
  });

  it("creates a user in password mode and reset-link mode via CreateAdminUserDialog", async () => {
    const createPayloads: Array<Record<string, unknown>> = [];

    await renderAdminUsersPage({
      fetchOverride: (url, method, body) => {
        if (url.endsWith("/api/v1/admin/users") && method === "POST") {
          createPayloads.push(body ?? {});
          if (body?.generateResetLink) {
            return jsonResponse(
              {
                user: {
                  id: "usr_4",
                  username: "yumi",
                  globalRole: "user",
                  mustChangePassword: true,
                  createdAt: "2026-12-14T00:00:00Z",
                  updatedAt: "2026-12-14T00:00:00Z",
                },
                resetLink: {
                  token: "rst_123",
                  path: "/reset#rst_123",
                  url: "https://momiji.example/reset#rst_123",
                  expiresAt: "2026-12-14T01:00:00Z",
                },
              },
              201,
            );
          }
          return jsonResponse(
            {
              user: {
                id: "usr_3",
                username: "akari",
                globalRole: "curator",
                mustChangePassword: false,
                createdAt: "2026-12-14T00:00:00Z",
                updatedAt: "2026-12-14T00:00:00Z",
              },
            },
            201,
          );
        }
        return null;
      },
    });

    await screen.findByText("Hana Sato");

    // Password mode
    fireEvent.click(screen.getByRole("button", { name: "Create user" }));
    const dialog1 = await screen.findByRole("dialog", { name: "Create user account" });
    fireEvent.change(within(dialog1).getByLabelText("Username"), { target: { value: "akari" } });
    fireEvent.change(within(dialog1).getByLabelText("Display name (optional)"), {
      target: { value: "Akari Tanaka" },
    });
    fireEvent.click(
      within(within(dialog1).getByRole("radiogroup", { name: "Global role" })).getByRole("radio", {
        name: "Curator",
      }),
    );
    fireEvent.change(within(dialog1).getByLabelText("Password"), {
      target: { value: "secret-password-123" },
    });
    fireEvent.click(within(dialog1).getByLabelText("Require password change on next sign-in"));
    fireEvent.click(within(dialog1).getByRole("button", { name: "Create user" }));

    await waitFor(() => {
      expect(createPayloads[0]).toEqual({
        username: "akari",
        displayName: "Akari Tanaka",
        globalRole: "curator",
        password: "secret-password-123",
        mustChangePassword: false,
      });
    });
    await waitFor(() => {
      expect(screen.queryByRole("dialog", { name: "Create user account" })).not.toBeInTheDocument();
    });

    // Reset-link mode (ensures form reset cleanly from previous open)
    fireEvent.click(screen.getByRole("button", { name: "Create user" }));
    const dialog2 = await screen.findByRole("dialog", { name: "Create user account" });
    expect(within(dialog2).getByLabelText("Username")).toHaveValue("");
    fireEvent.change(within(dialog2).getByLabelText("Username"), { target: { value: "yumi" } });
    fireEvent.click(
      within(
        within(dialog2).getByRole("radiogroup", { name: "Initial credential setup" }),
      ).getByRole("radio", { name: "One-time reset link" }),
    );
    fireEvent.click(within(dialog2).getByRole("combobox", { name: "Reset link lifetime" }));
    fireEvent.click(
      within(within(dialog2).getByRole("listbox", { name: "Reset link lifetime" })).getByRole(
        "option",
        { name: "1 hour" },
      ),
    );
    fireEvent.click(within(dialog2).getByRole("button", { name: "Create user" }));

    await waitFor(() => {
      expect(createPayloads[1]).toEqual({
        username: "yumi",
        globalRole: "user",
        generateResetLink: true,
        resetLinkTtlSeconds: 3600,
      });
    });
    expect(
      await within(dialog2).findByDisplayValue("https://momiji.example/reset#rst_123"),
    ).toBeInTheDocument();
  });

  it("submits dirty patches via EditAdminUserDialog, closes on clean submit, and guards self-edits", async () => {
    const patchCalls: Array<{ url: string; body: Record<string, unknown> }> = [];

    await renderAdminUsersPage({
      fetchOverride: (url, method, body) => {
        if (url.includes("/api/v1/admin/users/") && method === "PATCH") {
          patchCalls.push({ url, body: body ?? {} });
          return jsonResponse({
            id: "usr_2",
            username: "kenji",
            displayName: "Kenji Updated",
            email: null,
            globalRole: "curator",
            mustChangePassword: true,
            disabledAt: "2026-12-14T09:00:00Z",
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-14T10:00:00Z",
          });
        }
        return null;
      },
    });

    await screen.findByText("Hana Sato");
    const [hanaRow, kenjiRow] = screen.getAllByRole("listitem");
    if (!hanaRow || !kenjiRow) {
      throw new Error("Expected two user rows");
    }

    // Self-edit guards role & disabled checkboxes
    fireEvent.click(within(hanaRow).getByRole("button", { name: "Edit" }));
    const selfDialog = await screen.findByRole("dialog", { name: "Edit hana" });
    expect(within(selfDialog).getByLabelText("Disable account access")).toBeDisabled();
    for (const radio of within(
      within(selfDialog).getByRole("radiogroup", { name: "Global role" }),
    ).getAllByRole("radio")) {
      expect(radio).toBeDisabled();
    }
    // Saving with no changes closes without PATCH
    fireEvent.click(within(selfDialog).getByRole("button", { name: "Save changes" }));
    await waitFor(() => {
      expect(screen.queryByRole("dialog", { name: "Edit hana" })).not.toBeInTheDocument();
    });
    expect(patchCalls).toHaveLength(0);

    // Edit other user (kenji) with dirty displayName + cleared email
    fireEvent.click(within(kenjiRow).getByRole("button", { name: "Edit" }));
    const kenjiDialog = await screen.findByRole("dialog", { name: "Edit kenji" });
    expect(within(kenjiDialog).getByLabelText("Disable account access")).toBeEnabled();
    fireEvent.change(within(kenjiDialog).getByLabelText("Display name (optional)"), {
      target: { value: "Kenji Updated" },
    });
    fireEvent.change(within(kenjiDialog).getByLabelText("Email (optional)"), {
      target: { value: "" },
    });
    fireEvent.click(within(kenjiDialog).getByRole("button", { name: "Save changes" }));

    await waitFor(() => {
      expect(patchCalls).toHaveLength(1);
    });
    const firstPatch = patchCalls[0];
    if (!firstPatch) {
      throw new Error("Expected a PATCH call");
    }
    expect(firstPatch.url).toMatch(/\/api\/v1\/admin\/users\/usr_2$/);
    expect(firstPatch.body).toEqual({
      displayName: "Kenji Updated",
      email: null,
    });
  });

  it("mints a reset link via MintResetLinkDialog and shows CopyField", async () => {
    const mintPayloads: Array<Record<string, unknown>> = [];

    await renderAdminUsersPage({
      fetchOverride: (url, method, body) => {
        if (url.endsWith("/api/v1/admin/users/usr_1/reset-link") && method === "POST") {
          mintPayloads.push(body ?? {});
          return jsonResponse({
            token: "mint_tok",
            path: "/reset#mint_tok",
            url: "https://momiji.example/reset#mint_tok",
          });
        }
        return null;
      },
    });

    await screen.findByText("Hana Sato");
    const [hanaRow] = screen.getAllByRole("listitem");
    if (!hanaRow) {
      throw new Error("Expected Hana user row");
    }

    fireEvent.click(within(hanaRow).getByRole("button", { name: "Reset link" }));
    const resetDialog = await screen.findByRole("dialog");
    expect(within(resetDialog).getByText(/hana/)).toBeInTheDocument();

    fireEvent.click(within(resetDialog).getByRole("combobox", { name: "Reset link lifetime" }));
    fireEvent.click(
      within(within(resetDialog).getByRole("listbox", { name: "Reset link lifetime" })).getByRole(
        "option",
        { name: "15 minutes" },
      ),
    );
    const submitButton = resetDialog.querySelector('button[type="submit"]');
    if (!submitButton) {
      throw new Error("Expected submit button");
    }
    fireEvent.click(submitButton);

    await waitFor(() => {
      expect(mintPayloads[0]).toEqual({ ttlSeconds: 900 });
    });
    expect(
      await within(resetDialog).findByDisplayValue("https://momiji.example/reset#mint_tok"),
    ).toBeInTheDocument();

    const closeButtons = within(resetDialog).getAllByRole("button", { name: "Close" });
    const footerCloseBtn = closeButtons[closeButtons.length - 1];
    if (!footerCloseBtn) {
      throw new Error("Expected footer Close button");
    }
    fireEvent.click(footerCloseBtn);
    await waitFor(() => {
      expect(screen.queryByRole("dialog", { name: "Generate reset link" })).not.toBeInTheDocument();
    });
  });
});

const server = setupMswServer();

const DEFAULT_ADMIN_CONFIG: AdminConfigDTO = {
  resetLinkDefaultTtlSeconds: 1800,
  resetLinkMaxTtlSeconds: 86_400,
  inviteDefaultTtlSeconds: 604_800,
  registrationMode: "invite",
};

async function renderAdminUsersWithMsw() {
  const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
  const qc = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });

  return render(
    <I18nextProvider i18n={i18n}>
      <QueryClientProvider client={qc}>
        <MemoryRouter initialEntries={["/settings/admin/users"]}>
          <ToastProvider>
            <ApiClientProvider client={apiClient}>
              <AuthProvider subscribeAuthError={subscribeAuthError}>
                <Routes>
                  <Route
                    path="/settings/admin/users"
                    element={<RequireCapability capability="admin.users" />}
                  >
                    <Route index element={<AdminUsersPage />} />
                  </Route>
                </Routes>
              </AuthProvider>
            </ApiClientProvider>
          </ToastProvider>
        </MemoryRouter>
      </QueryClientProvider>
    </I18nextProvider>,
  );
}

describe("AdminUsersPage accessibility & security", () => {
  beforeEach(() => {
    vi.unstubAllGlobals();
    setupAuthTestDom();
  });
  afterEach(teardownAuthTestDom);

  it("passes vitest-axe on list and Create/Edit/Reset dialogs, and renders XSS payloads strictly as text", async () => {
    const user = userEvent.setup();
    const xssDisplay = '<img src=x onerror="alert(1)"><b style="color:red">Kenji</b>';
    const xssEmail = "kenji+<script>alert(2)</script>@example.edu";

    server.use(
      ...authBootstrapHandlers({
        me: meFixture({
          id: "usr_1",
          globalRole: "admin",
          capabilities: ADMIN_CAPABILITIES,
        }),
      }),
      http.get("*/api/v1/admin/config", () => HttpResponse.json(DEFAULT_ADMIN_CONFIG)),
      http.get("*/api/v1/admin/users", () =>
        HttpResponse.json({
          total: 1,
          items: [
            {
              id: "usr_2",
              username: "kenji",
              displayName: xssDisplay,
              email: xssEmail,
              globalRole: "curator",
              mustChangePassword: false,
              createdAt: "2026-12-13T00:00:00Z",
              updatedAt: "2026-12-13T00:00:00Z",
            },
          ],
        }),
      ),
    );

    const { container } = await renderAdminUsersWithMsw();

    expect(await screen.findByText(xssDisplay)).toBeInTheDocument();
    expect(screen.getByText(xssEmail)).toBeInTheDocument();
    expect(container.querySelector("img")).toBeNull();
    expect(container.querySelector("script")).toBeNull();
    expect(container.querySelector("b")).toBeNull();
    expect(container.querySelector("[onerror]")).toBeNull();
    expect(container.querySelector("[style]")).toBeNull();
    expect(await axe(container)).toHaveNoViolations();

    // Open Create user dialog
    await user.click(screen.getByRole("button", { name: "Create user" }));
    expect(await screen.findByRole("dialog", { name: "Create user account" })).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
    await user.click(screen.getByRole("button", { name: "Cancel" }));

    // Open Edit user dialog
    await user.click(screen.getByRole("button", { name: "Edit" }));
    expect(await screen.findByRole("dialog", { name: "Edit kenji" })).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
    await user.click(screen.getByRole("button", { name: "Cancel" }));

    // Open Reset link dialog
    await user.click(screen.getByRole("button", { name: "Reset link" }));
    expect(
      await screen.findByRole("dialog", { name: "Create password reset link" }),
    ).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
  });

  it("passes vitest-axe on user list error state", async () => {
    server.use(
      ...authBootstrapHandlers({
        me: meFixture({
          id: "usr_1",
          globalRole: "admin",
          capabilities: ADMIN_CAPABILITIES,
        }),
      }),
      http.get("*/api/v1/admin/config", () => HttpResponse.json(DEFAULT_ADMIN_CONFIG)),
      http.get("*/api/v1/admin/users", () =>
        apiErrorResponse(500, "internal_error", "Failed to load users."),
      ),
    );

    const { container } = await renderAdminUsersWithMsw();

    expect(await screen.findByRole("alert")).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
  });

  it("withholds AdminUsersPage UI when user lacks admin.users capability (403)", async () => {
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
    );

    await renderAdminUsersWithMsw();

    expect(
      await screen.findByRole("heading", {
        name: "You do not have permission to perform this action.",
      }),
    ).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Create user" })).not.toBeInTheDocument();
    expect(screen.queryByRole("heading", { name: "Users" })).not.toBeInTheDocument();
  });
});
