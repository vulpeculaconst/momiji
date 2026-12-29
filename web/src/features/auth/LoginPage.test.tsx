import "@testing-library/jest-dom/vitest";
import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { setupMswServer } from "../../__tests__/mswServer";
import {
  apiErrorResponse,
  authBootstrapHandlers,
  dumpWebStorage,
  getRequestMethod,
  getRequestUrl,
  installMemoryWebStorage,
  jsonResponse,
  meFixture,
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

const server = setupMswServer();

const SESSION_TOKEN = "tok_login_secret_9f2c";
const SIGNED_IN = meFixture({
  id: "usr_hana",
  username: "hana",
  displayName: "Hana Sato",
  email: "hana@example.edu",
});

/** Anonymous bootstrap whose `/me` flips to signed-in after a successful login POST. */
function registerLoginFlowHandlers() {
  let signedIn = false;
  // MSW matches the first handler in a `use()` call, so the stateful `/me`
  // handler must precede the anonymous bootstrap's static one.
  server.use(
    http.get("*/api/v1/me", () =>
      signedIn
        ? HttpResponse.json(SIGNED_IN)
        : apiErrorResponse(401, "auth.unauthorized", "Authentication required."),
    ),
    ...authBootstrapHandlers({ me: null }),
    http.post("*/api/v1/auth/login", () => {
      signedIn = true;
      return HttpResponse.json({
        accessToken: SESSION_TOKEN,
        expiresAt: "2026-12-20T00:00:00Z",
        user: SIGNED_IN,
      });
    }),
    http.get("*/api/v1/lexicon/attributions", () => HttpResponse.json({ total: 0, items: [] })),
  );
}

async function signIn(user: ReturnType<typeof userEvent.setup>) {
  await user.type(await screen.findByLabelText("Username or email"), "hana");
  await user.type(screen.getByLabelText("Password"), "correct horse battery");
  await user.click(screen.getByRole("button", { name: "Sign in" }));
}

describe("LoginPage accessibility & security", () => {
  beforeEach(() => {
    // Earlier suites in this file stub `fetch`; restore MSW's interceptor.
    vi.unstubAllGlobals();
    setupAuthTestDom();
    installMemoryWebStorage();
  });
  afterEach(teardownAuthTestDom);

  it("has no axe violations in the default and invalid-credentials error states", async () => {
    const user = userEvent.setup();
    server.use(
      ...authBootstrapHandlers({ me: null }),
      http.post("*/api/v1/auth/login", () =>
        apiErrorResponse(401, "auth.invalid_credentials", "Invalid credentials."),
      ),
    );

    const { container } = await renderAuthApp(["/login"]);
    expect(await screen.findByRole("heading", { name: "Sign in to Momiji" })).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();

    await signIn(user);
    expect(await within(screen.getByRole("main")).findByRole("alert")).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
  });

  it("honors a same-origin ?next= path after sign-in (positive control)", async () => {
    const user = userEvent.setup();
    registerLoginFlowHandlers();

    await renderAuthApp(["/login?next=%2Fattributions"]);
    await signIn(user);

    expect(await screen.findByRole("heading", { name: "Sources & Licenses" })).toBeInTheDocument();
  });

  it.each([
    ["protocol-relative", "//evil.com"],
    ["javascript: scheme", "javascript:alert(1)"],
    ["absolute https URL", "https://evil.com/phish"],
    ["backslash host", "/\\evil.com"],
  ])("rejects an open redirect via ?next= (%s) and lands on Home", async (_label, next) => {
    const user = userEvent.setup();
    registerLoginFlowHandlers();

    const { container } = await renderAuthApp([`/login?next=${encodeURIComponent(next)}`]);
    await signIn(user);

    expect(
      await screen.findByRole("heading", { name: "Begin your study shelf" }),
    ).toBeInTheDocument();
    expect(screen.queryByRole("heading", { name: "Page not found" })).not.toBeInTheDocument();
    expect(container.querySelector('a[href^="javascript:"]')).toBeNull();
    expect(container.querySelector('a[href*="evil.com"]')).toBeNull();
  });

  it("fails closed on a 401 sign-in without persisting credentials, tokens, or PII to web storage", async () => {
    const user = userEvent.setup();
    server.use(
      ...authBootstrapHandlers({ me: null }),
      http.post("*/api/v1/auth/login", () =>
        apiErrorResponse(401, "auth.invalid_credentials", "Invalid credentials."),
      ),
    );

    await renderAuthApp(["/login"]);
    await signIn(user);

    expect(await within(screen.getByRole("main")).findByRole("alert")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /Account menu/i })).not.toBeInTheDocument();
    const storage = dumpWebStorage();
    expect(storage).not.toContain("correct horse battery");
    expect(storage).not.toContain("hana");
  });

  it("never persists the session token or profile PII to web storage after a successful sign-in", async () => {
    const user = userEvent.setup();
    registerLoginFlowHandlers();

    await renderAuthApp(["/login"]);
    await signIn(user);

    expect(await screen.findByRole("button", { name: /Account menu/i })).toBeInTheDocument();
    const storage = dumpWebStorage();
    expect(storage).not.toContain(SESSION_TOKEN);
    expect(storage).not.toContain("hana@example.edu");
    expect(storage).not.toContain("correct horse battery");
  });
});
