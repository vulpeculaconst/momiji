import "@testing-library/jest-dom/vitest";
import { fireEvent, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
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
});
