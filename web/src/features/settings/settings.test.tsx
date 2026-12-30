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
import { AuthProvider, RequireAuth, RequireCapability } from "../auth";
import {
  ADMIN_CAPABILITIES,
  apiErrorResponse,
  authBootstrapHandlers,
  meFixture,
  setupAuthTestDom,
  teardownAuthTestDom,
} from "../auth/authTestHarness";
import { AccountSettingsPage, AdminInvitesPage, AdminUsersPage } from "./index";

function jsonResponse(payload: unknown, status = 200): Response {
  return new Response(JSON.stringify(payload), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

interface RenderSettingsOptions {
  role: "user" | "admin";
  initialPath?: string;
  adminConfig?: AdminConfigDTO;
  fetchOverride?: (
    url: string,
    method: string,
    body: Record<string, unknown> | null,
  ) => Response | null;
  delaySessions?: boolean;
  delayUsers?: boolean;
  delayInvites?: boolean;
}

async function renderSettings(opts: RenderSettingsOptions) {
  const {
    role,
    initialPath = "/settings/account",
    adminConfig = {
      resetLinkDefaultTtlSeconds: 1800,
      resetLinkMaxTtlSeconds: 86_400,
      inviteDefaultTtlSeconds: 604_800,
      registrationMode: "invite",
    },
    fetchOverride,
    delaySessions = false,
    delayUsers = false,
    delayInvites = false,
  } = opts;

  const capabilities =
    role === "admin"
      ? ["lexicon.read", "lexicon.write", "admin.users", "admin.invites"]
      : ["lexicon.read"];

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

      if (fetchOverride) {
        const custom = fetchOverride(url, method, parsedBody);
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
          globalRole: role,
          mustChangePassword: false,
          capabilities,
          createdAt: "2026-12-13T00:00:00Z",
          updatedAt: "2026-12-13T00:00:00Z",
        });
      }
      if (url.endsWith("/api/v1/me/sessions")) {
        if (delaySessions) {
          return new Promise<Response>(() => {});
        }
        return jsonResponse({
          total: 2,
          items: [
            {
              id: "ses_cur",
              kind: "web",
              label: "Firefox on Linux",
              current: true,
              lastSeenAt: "2026-12-13T10:00:00Z",
              expiresAt: "2026-12-20T10:00:00Z",
              createdAt: "2026-12-13T08:00:00Z",
            },
            {
              id: "ses_other",
              kind: "bearer",
              label: "Tablet CLI",
              current: false,
              lastSeenAt: "2026-12-12T10:00:00Z",
              expiresAt: "2026-12-19T10:00:00Z",
              createdAt: "2026-12-12T08:00:00Z",
            },
          ],
        });
      }
      if (url.endsWith("/api/v1/admin/config")) {
        return jsonResponse(adminConfig);
      }
      if (url.includes("/api/v1/admin/users")) {
        if (delayUsers) {
          return new Promise<Response>(() => {});
        }
        return jsonResponse({
          total: 1,
          items: [
            {
              id: "usr_2",
              username: "kenji",
              displayName: "Kenji Mori",
              email: "kenji@example.edu",
              globalRole: "curator",
              mustChangePassword: false,
              createdAt: "2026-12-13T00:00:00Z",
              updatedAt: "2026-12-13T00:00:00Z",
            },
          ],
        });
      }
      if (url.includes("/api/v1/admin/invites")) {
        if (delayInvites) {
          return new Promise<Response>(() => {});
        }
        return jsonResponse({
          total: 1,
          items: [
            {
              id: "inv_1",
              note: "Spring cohort",
              role: "user",
              maxUses: 5,
              useCount: 1,
              createdByUsername: "hana",
              createdAt: "2026-12-13T00:00:00Z",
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

  return render(
    <I18nextProvider i18n={i18n}>
      <QueryClientProvider client={qc}>
        <MemoryRouter initialEntries={[initialPath]}>
          <ToastProvider>
            <ApiClientProvider client={apiClient}>
              <AuthProvider subscribeAuthError={subscribeAuthError}>
                <Routes>
                  <Route path="/settings/account" element={<RequireAuth />}>
                    <Route index element={<AccountSettingsPage />} />
                  </Route>
                  <Route
                    path="/settings/admin/users"
                    element={<RequireCapability capability="admin.users" />}
                  >
                    <Route index element={<AdminUsersPage />} />
                  </Route>
                  <Route
                    path="/settings/admin/invites"
                    element={<RequireCapability capability="admin.invites" />}
                  >
                    <Route index element={<AdminInvitesPage />} />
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

describe("Settings Editorial Left Sidebar, Account, Users & Invites", () => {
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

  it("omits the sidebar for non-admin members, disables Save profile when clean, validates confirm password mismatch inline, and renders session controls", async () => {
    const { container } = await renderSettings({ role: "user" });

    expect(
      await screen.findByRole("heading", { name: "Account & active sessions" }),
    ).toBeInTheDocument();

    const shell = container.querySelector(".settings-shell");
    expect(shell).toHaveAttribute("data-solo", "true");
    expect(screen.queryByRole("navigation", { name: "Settings sections" })).not.toBeInTheDocument();

    const avatar = container.querySelector(".settings-profile-header .user-avatar");
    expect(avatar).toHaveAttribute("data-size", "lg");
    expect(avatar).toHaveTextContent("HS");

    // Save profile disabled until profileDirty
    const saveProfileBtn = screen.getByRole("button", { name: "Save profile" });
    expect(saveProfileBtn).toBeDisabled();
    fireEvent.change(screen.getByLabelText("Display name (optional)"), {
      target: { value: "Hana S." },
    });
    expect(saveProfileBtn).toBeEnabled();

    // Confirm password mismatch wires aria-invalid, aria-describedby, and auth:admin_users.confirm_password_mismatch
    fireEvent.change(screen.getByLabelText("Current password"), {
      target: { value: "current-password-123" },
    });
    fireEvent.change(screen.getByLabelText("New password"), {
      target: { value: "new-password-1234" },
    });
    const confirmInput = screen.getByLabelText("Confirm new password");
    fireEvent.change(confirmInput, {
      target: { value: "different-password-1234" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Change password" }));

    expect(confirmInput).toHaveAttribute("aria-invalid", "true");
    expect(confirmInput).toHaveAttribute("aria-describedby");
    const passwordSection = screen
      .getByRole("heading", { name: "Password" })
      .closest("section") as HTMLElement;
    expect(within(passwordSection).getByRole("alert")).toHaveTextContent("Passwords do not match.");
    expect(screen.queryByText("Please check the highlighted fields.")).not.toBeInTheDocument();

    // Sessions and button taxonomy
    expect(await screen.findByText("Firefox on Linux")).toBeInTheDocument();
    const revokeOtherBtn = screen.getByRole("button", { name: "Sign out other devices" });
    expect(revokeOtherBtn).toHaveClass("btn-danger");
    const revokeSingleBtn = screen.getByRole("button", { name: "Revoke" });
    expect(revokeSingleBtn).toHaveClass("btn-danger-ghost");
    const header = container.querySelector(".momiji-page-header") as HTMLElement;
    expect(within(header).queryByRole("button", { name: "Sign out" })).not.toBeInTheDocument();
    expect(screen.getAllByRole("button", { name: "Sign out" })).toHaveLength(1);
  });

  it("uses per-view loading strings instead of Checking session…", async () => {
    await renderSettings({ role: "user", delaySessions: true });
    expect(await screen.findByText("Loading sessions…")).toBeInTheDocument();
    expect(screen.queryByText("Checking session…")).not.toBeInTheDocument();

    cleanup();
    await renderSettings({ role: "admin", initialPath: "/settings/admin/users", delayUsers: true });
    expect(await screen.findByText("Loading users…")).toBeInTheDocument();
    expect(screen.queryByText("Checking session…")).not.toBeInTheDocument();

    cleanup();
    await renderSettings({
      role: "admin",
      initialPath: "/settings/admin/invites",
      delayInvites: true,
    });
    expect(await screen.findByText("Loading invites…")).toBeInTheDocument();
    expect(screen.queryByText("Checking session…")).not.toBeInTheDocument();
  });

  it("renders AdminUsersPage with UserAvatar rows, SegmentedControl, ThemedSelect, dynamic admin.getConfig() TTL presets, and ConfirmDialog", async () => {
    const revokeCalls: string[] = [];

    const { container } = await renderSettings({
      role: "admin",
      initialPath: "/settings/admin/users",
      adminConfig: {
        resetLinkDefaultTtlSeconds: 1800,
        resetLinkMaxTtlSeconds: 172_800,
        inviteDefaultTtlSeconds: 604_800,
        registrationMode: "invite",
      },
      fetchOverride: (url, method) => {
        if (url.endsWith("/api/v1/admin/users/usr_2/revoke-sessions") && method === "POST") {
          revokeCalls.push(url);
          return new Response(null, { status: 204 });
        }
        return null;
      },
    });

    expect(await screen.findByRole("heading", { name: "Users" })).toBeInTheDocument();
    expect(await screen.findByText("Kenji Mori")).toBeInTheDocument();
    expect(container.querySelector(".momiji-user-identity-handle")).toHaveTextContent("@kenji");
    expect(screen.getByText("@kenji")).toBeInTheDocument();

    // User row avatar + button taxonomy
    const rowAvatar = container.querySelector(".momiji-user-identity .user-avatar");
    expect(rowAvatar).toHaveAttribute("data-size", "sm");
    expect(rowAvatar).toHaveTextContent("KM");
    expect(screen.getByRole("button", { name: "Revoke sessions" })).toHaveClass("btn-danger-ghost");

    // Sidebar without (Admin) postfix
    const sidebar = screen.getByRole("navigation", { name: "Settings sections" });
    expect(within(sidebar).getByText("Personal")).toBeInTheDocument();
    expect(within(sidebar).getByText("Administration")).toBeInTheDocument();
    expect(sidebar.textContent).not.toContain("(Admin)");

    // Toolbar uses ThemedSelect for Role filter and SegmentedControl for Status filter
    expect(screen.getByRole("combobox", { name: "Role" })).toBeInTheDocument();
    expect(screen.getByRole("group", { name: "Status" })).toBeInTheDocument();

    // Create User modal uses compound ModalDialog + SegmentedControl + filtered Reset Link TTL options
    fireEvent.click(screen.getByRole("button", { name: "Create user" }));
    const createDialog = await screen.findByRole("dialog", { name: "Create user account" });
    expect(
      within(createDialog).getByRole("radiogroup", { name: "Global role" }),
    ).toBeInTheDocument();
    const credModeGroup = within(createDialog).getByRole("radiogroup", {
      name: "Initial credential setup",
    });
    fireEvent.click(within(credModeGroup).getByRole("radio", { name: "One-time reset link" }));

    const ttlCombobox = within(createDialog).getByRole("combobox", { name: "Reset link lifetime" });
    expect(ttlCombobox).toHaveTextContent("30m (default)");
    fireEvent.click(ttlCombobox);
    const listbox = within(createDialog).getByRole("listbox", { name: "Reset link lifetime" });
    expect(within(listbox).getByRole("option", { name: "30m (default)" })).toBeInTheDocument();
    expect(within(listbox).getByRole("option", { name: "15 minutes" })).toBeInTheDocument();
    expect(within(listbox).getByRole("option", { name: "1 hour" })).toBeInTheDocument();
    expect(within(listbox).getByRole("option", { name: "24 hours" })).toBeInTheDocument();
    // 7 days (> 172800s max) is filtered out; 2d (172800s max) is appended!
    expect(within(listbox).queryByRole("option", { name: "7 days" })).not.toBeInTheDocument();
    expect(within(listbox).getByRole("option", { name: "2d" })).toBeInTheDocument();

    fireEvent.click(within(createDialog).getByRole("button", { name: "Cancel" }));

    // Revoke Sessions uses ConfirmDialog variant="danger"
    fireEvent.click(screen.getByRole("button", { name: "Revoke sessions" }));
    const revokeDialog = await screen.findByRole("dialog", {
      name: "Revoke all sessions for kenji?",
    });
    const confirmRevokeBtn = within(revokeDialog).getByRole("button", {
      name: "Revoke all sessions",
    });
    expect(confirmRevokeBtn).toHaveClass("btn-danger");
    fireEvent.click(confirmRevokeBtn);

    await waitFor(() => {
      expect(revokeCalls).toHaveLength(1);
    });
  });

  it("renders AdminInvitesPage with admin.getConfig() default TTL, SegmentedControl pickers, and ConfirmDialog revoke", async () => {
    const createPayloads: Array<Record<string, unknown>> = [];
    const revokeCalls: string[] = [];

    await renderSettings({
      role: "admin",
      initialPath: "/settings/admin/invites",
      adminConfig: {
        resetLinkDefaultTtlSeconds: 1800,
        resetLinkMaxTtlSeconds: 86_400,
        inviteDefaultTtlSeconds: 604_800,
        registrationMode: "invite",
      },
      fetchOverride: (url, method, body) => {
        if (url.endsWith("/api/v1/admin/invites") && method === "POST") {
          createPayloads.push(body ?? {});
          return jsonResponse(
            {
              invite: {
                id: "inv_new",
                role: "curator",
                maxUses: 1,
                useCount: 0,
                createdAt: "2026-12-13T00:00:00Z",
              },
              link: {
                token: "inv_secret",
                path: "/register#inv_secret",
                url: "https://momiji.example/register#inv_secret",
              },
            },
            201,
          );
        }
        if (url.endsWith("/api/v1/admin/invites/inv_1") && method === "DELETE") {
          revokeCalls.push(url);
          return new Response(null, { status: 204 });
        }
        return null;
      },
    });

    expect(await screen.findByRole("heading", { name: "Invites" })).toBeInTheDocument();
    expect(await screen.findByText("Spring cohort")).toBeInTheDocument();

    const rowRevokeBtn = screen.getByRole("button", { name: "Revoke" });
    expect(rowRevokeBtn).toHaveClass("btn-danger-ghost");

    // Create invite dialog uses SegmentedControl and displays configured default TTL ("7d (default)") deduplicated against 7 days
    fireEvent.click(screen.getByRole("button", { name: "Create invite" }));
    const createDialog = await screen.findByRole("dialog", { name: "Create registration invite" });
    const roleGroup = within(createDialog).getByRole("radiogroup", { name: "Global role" });
    fireEvent.click(within(roleGroup).getByRole("radio", { name: "Curator" }));

    const ttlGroup = within(createDialog).getByRole("radiogroup", { name: "Expiration lifetime" });
    expect(within(ttlGroup).getByRole("radio", { name: "7d (default)" })).toBeChecked();
    expect(within(ttlGroup).queryByRole("radio", { name: "7 days" })).not.toBeInTheDocument();
    expect(within(ttlGroup).getByRole("radio", { name: "1 day" })).toBeInTheDocument();
    expect(within(ttlGroup).getByRole("radio", { name: "30 days" })).toBeInTheDocument();

    const createSubmit = within(createDialog).getByRole("button", { name: "Create invite" });
    expect(createSubmit).not.toHaveAttribute("form");
    fireEvent.click(createSubmit);

    await waitFor(() => {
      expect(createPayloads[0]).toEqual({
        role: "curator",
        maxUses: 1,
        noExpiry: false,
      });
    });

    expect(
      await within(createDialog).findByDisplayValue("https://momiji.example/register#inv_secret"),
    ).toBeInTheDocument();
    const closeButtons = within(createDialog).getAllByRole("button", { name: "Close" });
    const footerCloseBtn = closeButtons[closeButtons.length - 1];
    if (!footerCloseBtn) {
      throw new Error("Expected footer Close button");
    }
    fireEvent.click(footerCloseBtn);

    // Revoke invite uses ConfirmDialog variant="danger"
    fireEvent.click(rowRevokeBtn);
    const revokeDialog = await screen.findByRole("dialog", {
      name: "Revoke registration invite?",
    });
    const confirmRevoke = within(revokeDialog).getByRole("button", { name: "Revoke invite" });
    expect(confirmRevoke).toHaveClass("btn-danger");
    fireEvent.click(confirmRevoke);

    await waitFor(() => {
      expect(revokeCalls).toHaveLength(1);
    });
  });

  it("renders inline role=alert field errors without redundant Please check banner on AdminUsersPage", async () => {
    let issueField: "username" | "extra" = "username";

    await renderSettings({
      role: "admin",
      initialPath: "/settings/admin/users",
      fetchOverride: (url, method) => {
        if (url.endsWith("/api/v1/admin/users") && method === "POST") {
          return jsonResponse(
            {
              code: "validation.failed",
              message: "Invalid input.",
              issues: [{ field: issueField, code: "validation.required" }],
            },
            422,
          );
        }
        return null;
      },
    });

    fireEvent.click(await screen.findByRole("button", { name: "Create user" }));
    const createDialog = await screen.findByRole("dialog", { name: "Create user account" });
    fireEvent.change(within(createDialog).getByLabelText("Username"), {
      target: { value: "akari" },
    });
    fireEvent.change(within(createDialog).getByLabelText("Password"), {
      target: { value: "password12345" },
    });
    fireEvent.click(within(createDialog).getByRole("button", { name: "Create user" }));

    const fieldAlert = await within(createDialog).findByRole("alert");
    expect(fieldAlert).toHaveClass("field-error");
    expect(
      within(createDialog).queryByText("Please check the highlighted fields."),
    ).not.toBeInTheDocument();
    expect(createDialog.querySelector('.momiji-alert-banner[data-tone="error"]')).toBeNull();

    issueField = "extra";
    fireEvent.click(within(createDialog).getByRole("button", { name: "Create user" }));

    await waitFor(() => {
      expect(createDialog.querySelector('.momiji-alert-banner[data-tone="error"]')).not.toBeNull();
    });
    const banner = createDialog.querySelector(
      '.momiji-alert-banner[data-tone="error"]',
    ) as HTMLElement;
    expect(banner).toHaveAttribute("role", "alert");
    expect(
      within(banner).queryByText("Please check the highlighted fields."),
    ).not.toBeInTheDocument();
  });
});

const server = setupMswServer();

const DEFAULT_ADMIN_CONFIG: AdminConfigDTO = {
  resetLinkDefaultTtlSeconds: 1800,
  resetLinkMaxTtlSeconds: 86_400,
  inviteDefaultTtlSeconds: 604_800,
  registrationMode: "invite",
};

async function renderSettingsWithMsw(initialPath: string) {
  const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
  const qc = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });

  return render(
    <I18nextProvider i18n={i18n}>
      <QueryClientProvider client={qc}>
        <MemoryRouter initialEntries={[initialPath]}>
          <ToastProvider>
            <ApiClientProvider client={apiClient}>
              <AuthProvider subscribeAuthError={subscribeAuthError}>
                <Routes>
                  <Route element={<RequireAuth />}>
                    <Route path="/settings/account" element={<AccountSettingsPage />} />
                    <Route element={<RequireCapability capability="admin.invites" />}>
                      <Route path="/settings/admin/invites" element={<AdminInvitesPage />} />
                    </Route>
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

describe("Settings accessibility & security", () => {
  beforeEach(() => {
    vi.unstubAllGlobals();
    setupAuthTestDom();
  });
  afterEach(teardownAuthTestDom);

  it("AccountSettingsPage passes vitest-axe in loaded & error states and renders XSS payloads strictly as text", async () => {
    const user = userEvent.setup();
    const xssDisplay = '<img src=x onerror="alert(1)">';
    const xssEmail = "hana+<svg onload=alert(2)>@example.edu";
    const xssLabel = '<b style="color:red">Firefox</b>';

    server.use(
      ...authBootstrapHandlers({
        me: meFixture({
          displayName: xssDisplay,
          email: xssEmail,
        }),
      }),
      http.get("*/api/v1/me/sessions", () =>
        HttpResponse.json({
          total: 1,
          items: [
            {
              id: "ses_cur",
              kind: "web",
              label: xssLabel,
              current: true,
              lastSeenAt: "2026-12-13T10:00:00Z",
              expiresAt: "2026-12-20T10:00:00Z",
              createdAt: "2026-12-13T08:00:00Z",
            },
          ],
        }),
      ),
      http.post("*/api/v1/me/password", () =>
        apiErrorResponse(403, "auth.invalid_current_password", "Current password is incorrect."),
      ),
    );

    const { container } = await renderSettingsWithMsw("/settings/account");

    expect(
      await screen.findByRole("heading", { name: "Account & active sessions" }),
    ).toBeInTheDocument();
    expect(await screen.findByText(xssLabel)).toBeInTheDocument();
    expect(screen.getByLabelText("Display name (optional)")).toHaveValue(xssDisplay);
    expect(screen.getByLabelText("Email (optional)")).toHaveValue(xssEmail);

    expect(container.querySelector("img")).toBeNull();
    expect(container.querySelector("svg[onload]")).toBeNull();
    expect(container.querySelector("b")).toBeNull();
    expect(container.querySelector("[onerror], [onload]")).toBeNull();
    expect(container.querySelector("[style]")).toBeNull();
    expect(await axe(container)).toHaveNoViolations();

    // Error state on password update
    await user.type(screen.getByLabelText("Current password"), "wrong-pw");
    await user.type(screen.getByLabelText("New password"), "new-passphrase-123");
    await user.type(screen.getByLabelText("Confirm new password"), "new-passphrase-123");
    await user.click(screen.getByRole("button", { name: "Change password" }));

    expect((await screen.findAllByRole("alert")).length).toBeGreaterThan(0);
    expect(await axe(container)).toHaveNoViolations();
  });

  it("AdminInvitesPage passes vitest-axe on list, Create dialog, and error states, and renders note XSS strictly as text", async () => {
    const user = userEvent.setup();
    const xssNote = '<img src=x onerror="alert(1)"><b style="color:red">Cohort</b>';
    let failInvites = false;

    server.use(
      ...authBootstrapHandlers({
        me: meFixture({
          globalRole: "admin",
          capabilities: ADMIN_CAPABILITIES,
        }),
      }),
      http.get("*/api/v1/admin/config", () => HttpResponse.json(DEFAULT_ADMIN_CONFIG)),
      http.get("*/api/v1/admin/invites", () =>
        failInvites
          ? apiErrorResponse(500, "internal_error", "Failed to load invites.")
          : HttpResponse.json({
              total: 1,
              items: [
                {
                  id: "inv_xss",
                  note: xssNote,
                  role: "user",
                  maxUses: 5,
                  useCount: 1,
                  createdByUsername: "akari",
                  createdAt: "2026-12-13T00:00:00Z",
                },
              ],
            }),
      ),
    );

    const { container } = await renderSettingsWithMsw("/settings/admin/invites");

    expect(await screen.findByText(xssNote)).toBeInTheDocument();
    expect(container.querySelector("img")).toBeNull();
    expect(container.querySelector("b")).toBeNull();
    expect(container.querySelector("[onerror]")).toBeNull();
    expect(container.querySelector("[style]")).toBeNull();
    expect(await axe(container)).toHaveNoViolations();

    // Open Create invite dialog
    await user.click(screen.getByRole("button", { name: "Create invite" }));
    expect(
      await screen.findByRole("dialog", { name: "Create registration invite" }),
    ).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();

    // Close dialog, then verify error state
    await user.click(screen.getByRole("button", { name: "Cancel" }));
    cleanup();
    failInvites = true;
    const { container: errorContainer } = await renderSettingsWithMsw("/settings/admin/invites");
    expect(await screen.findByRole("alert")).toBeInTheDocument();
    expect(await axe(errorContainer)).toHaveNoViolations();
  });

  it("withholds AdminInvitesPage UI when user lacks admin.invites capability (403)", async () => {
    server.use(
      ...authBootstrapHandlers({
        me: meFixture({
          globalRole: "user",
          capabilities: ["lexicon.read"],
        }),
      }),
      http.get("*/api/v1/admin/invites", () =>
        apiErrorResponse(403, "auth.forbidden", "Administrator access required."),
      ),
    );

    await renderSettingsWithMsw("/settings/admin/invites");

    expect(
      await screen.findByRole("heading", {
        name: "You do not have permission to perform this action.",
      }),
    ).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Create invite" })).not.toBeInTheDocument();
    expect(screen.queryByRole("heading", { name: "Invites" })).not.toBeInTheDocument();
  });
});
