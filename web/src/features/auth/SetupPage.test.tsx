import "@testing-library/jest-dom/vitest";
import { fireEvent, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http } from "msw";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { setupMswServer } from "../../__tests__/mswServer";
import {
  apiErrorResponse,
  authBootstrapHandlers,
  EMPTY_SRS_SETTINGS,
  EMPTY_SRS_SUMMARY,
  getRequestMethod,
  getRequestUrl,
  jsonResponse,
  renderAuthApp,
  setupAuthTestDom,
  teardownAuthTestDom,
} from "./authTestHarness";

describe("SetupPage", () => {
  beforeEach(setupAuthTestDom);
  afterEach(teardownAuthTestDom);

  it("redirects to /setup when setupRequired is true and bootstraps initial admin", async () => {
    let setupDone = false;
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url = getRequestUrl(input);
        const method = getRequestMethod(input, init);
        if (url.endsWith("/api/v1/auth/status")) {
          return jsonResponse({
            setupRequired: !setupDone,
            registrationMode: "invite",
            publicLexiconRead: false,
          });
        }
        if (url.endsWith("/api/v1/auth/setup") && method === "POST") {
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
      await screen.findByRole("heading", { name: "Create the first administrator" }),
    ).toBeInTheDocument();

    fireEvent.change(screen.getByLabelText("Setup token"), { target: { value: "setup-secret" } });
    fireEvent.change(screen.getByLabelText("Username"), { target: { value: "admin" } });
    fireEvent.change(screen.getByLabelText("Password"), {
      target: { value: "correct horse battery staple" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Create initial admin" }));

    expect(
      await screen.findByRole("heading", { name: "Begin your study shelf" }),
    ).toBeInTheDocument();
  });
});

const server = setupMswServer();

describe("SetupPage accessibility", () => {
  beforeEach(() => {
    vi.unstubAllGlobals();
    setupAuthTestDom();
  });
  afterEach(teardownAuthTestDom);

  it("has no axe violations in default and setup error states", async () => {
    const user = userEvent.setup();
    server.use(
      ...authBootstrapHandlers({
        me: null,
        status: { setupRequired: true },
      }),
      http.post("*/api/v1/auth/setup", () =>
        apiErrorResponse(403, "auth.invalid_setup_token", "Invalid setup token."),
      ),
    );

    const { container } = await renderAuthApp(["/setup"]);

    expect(
      await screen.findByRole("heading", { name: "Create the first administrator" }),
    ).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();

    await user.type(screen.getByLabelText("Setup token"), "wrong-token");
    await user.type(screen.getByLabelText("Username"), "admin");
    await user.type(screen.getByLabelText("Password"), "correct horse battery staple");
    await user.click(screen.getByRole("button", { name: "Create initial admin" }));

    expect(await within(screen.getByRole("main")).findByRole("alert")).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
  });
});
