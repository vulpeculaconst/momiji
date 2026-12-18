import "@testing-library/jest-dom/vitest";
import { cleanup, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  getRequestUrl,
  jsonResponse,
  renderAuthApp,
  setupAuthTestDom,
  teardownAuthTestDom,
} from "./authTestHarness";

describe("useFragmentToken", () => {
  beforeEach(setupAuthTestDom);
  afterEach(teardownAuthTestDom);

  it("reads and immediately scrubs fragment invite and reset tokens", async () => {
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
});
