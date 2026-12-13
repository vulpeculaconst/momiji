import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen, within } from "@testing-library/react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter, Route, Routes } from "react-router";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ToastProvider } from "../../../ui";
import { AuthProvider, RequireAuth, RequireCapability } from "../../auth";
import { AccountSettingsPage, AdminInvitesPage, AdminUsersPage } from "../index";

function jsonResponse(payload: unknown, status = 200): Response {
  return new Response(JSON.stringify(payload), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

async function renderSettings(role: "user" | "admin", initialPath = "/settings/account") {
  const capabilities =
    role === "admin"
      ? ["lexicon.read", "lexicon.write", "admin.users", "admin.invites"]
      : ["lexicon.read"];

  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: RequestInfo | URL) => {
      const url = typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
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
      if (url.includes("/api/v1/admin/users")) {
        return jsonResponse({ total: 0, items: [] });
      }
      if (url.includes("/api/v1/admin/invites")) {
        return jsonResponse({ total: 0, items: [] });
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
            <AuthProvider>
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
          </ToastProvider>
        </MemoryRouter>
      </QueryClientProvider>
    </I18nextProvider>,
  );
}

describe("Settings Editorial Left Sidebar & AccountSettingsPage", () => {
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

  it("omits the sidebar for non-admin single-section members and renders profile avatar + current session sign out", async () => {
    const { container } = await renderSettings("user");

    expect(
      await screen.findByRole("heading", { name: "Account & active sessions" }),
    ).toBeInTheDocument();

    const shell = container.querySelector(".settings-shell");
    expect(shell).toHaveAttribute("data-solo", "true");
    expect(screen.queryByRole("navigation", { name: "Settings sections" })).not.toBeInTheDocument();

    // Profile header includes lg UserAvatar, email & password bands, and no redundant top-right Sign out.
    const avatar = container.querySelector(".settings-profile-header .user-avatar");
    expect(avatar).toHaveAttribute("data-size", "lg");
    expect(avatar).toHaveTextContent("HS");
    expect(screen.getByLabelText("Email (optional)")).toBeInTheDocument();
    expect(screen.getByLabelText("Current password")).toBeInTheDocument();
    // Sign out lives only in the current session row (not in the page header).
    expect(await screen.findByText("Firefox on Linux")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Sign out other devices" })).toBeInTheDocument();
    const header = container.querySelector(".settings-head") as HTMLElement;
    expect(within(header).queryByRole("button", { name: "Sign out" })).not.toBeInTheDocument();
    expect(screen.getAllByRole("button", { name: "Sign out" })).toHaveLength(1);
  });

  it("renders grouped editorial left sidebar without (Admin) postfix for admins", async () => {
    const { container } = await renderSettings("admin", "/settings/admin/users");

    expect(await screen.findByRole("heading", { name: "Users" })).toBeInTheDocument();

    const shell = container.querySelector(".settings-shell");
    expect(shell).toHaveAttribute("data-solo", "false");

    const sidebar = screen.getByRole("navigation", { name: "Settings sections" });
    expect(within(sidebar).getByText("Personal")).toBeInTheDocument();
    expect(within(sidebar).getByText("Administration")).toBeInTheDocument();

    const links = within(sidebar).getAllByRole("link");
    expect(links.map((el) => el.textContent)).toEqual(["Account & Sessions", "Users", "Invites"]);
    expect(sidebar.textContent).not.toContain("(Admin)");
    expect(sidebar.textContent).not.toContain("Admin:");
    expect(within(sidebar).getByRole("link", { name: "Users" })).toHaveAttribute(
      "aria-current",
      "page",
    );
  });
});
