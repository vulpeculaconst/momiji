import "@testing-library/jest-dom/vitest";
import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  getRequestMethod,
  getRequestUrl,
  jsonResponse,
  renderAuthApp,
  setupAuthTestDom,
  teardownAuthTestDom,
} from "./authTestHarness";

describe("LoginPage", () => {
  beforeEach(setupAuthTestDom);
  afterEach(teardownAuthTestDom);

  it("suppresses redundant validation headline on LoginPage when field errors are highlighted inline and renders unhighlighted issues directly", async () => {
    let loginIssueField: "identifier" | "clientType" = "identifier";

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
