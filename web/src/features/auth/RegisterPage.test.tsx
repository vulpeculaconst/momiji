import "@testing-library/jest-dom/vitest";
import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { afterEach, beforeEach, describe, expect, it } from "vitest";
import { axe } from "vitest-axe";
import { setupMswServer } from "../../__tests__/mswServer";
import {
  apiErrorResponse,
  authBootstrapHandlers,
  renderAuthApp,
  setupAuthTestDom,
  teardownAuthTestDom,
} from "./authTestHarness";

const server = setupMswServer();

describe("RegisterPage accessibility", () => {
  beforeEach(setupAuthTestDom);
  afterEach(teardownAuthTestDom);

  it("has no axe violations in invite mode (default + fragment token notice + API error)", async () => {
    const user = userEvent.setup();
    server.use(
      ...authBootstrapHandlers({
        me: null,
        status: { registrationMode: "invite" },
      }),
      http.post("*/api/v1/auth/register", () =>
        HttpResponse.json(
          {
            code: "validation.failed",
            message: "Invalid input.",
            issues: [{ field: "username", code: "validation.invalid" }],
          },
          { status: 422 },
        ),
      ),
    );

    window.history.replaceState(null, "", "/register#inv_fragment_tok");
    const { container } = await renderAuthApp(["/register"]);

    expect(
      await screen.findByRole("heading", { name: "Accept your registration invite" }),
    ).toBeInTheDocument();
    expect(
      screen.getByText(
        "Your invite token was loaded from the link and cleared from the address bar.",
      ),
    ).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();

    await user.type(screen.getByLabelText("Username"), "Bad User");
    await user.type(screen.getByLabelText("Password"), "correct horse battery");
    await user.click(screen.getByRole("button", { name: "Create account" }));

    expect(await within(screen.getByRole("main")).findByRole("alert")).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
  });

  it("has no axe violations in open mode and on server error", async () => {
    const user = userEvent.setup();
    server.use(
      ...authBootstrapHandlers({
        me: null,
        status: { registrationMode: "open" },
      }),
      http.post("*/api/v1/auth/register", () =>
        apiErrorResponse(409, "auth.username_taken", "Username is already taken."),
      ),
    );

    const { container } = await renderAuthApp(["/register"]);

    expect(
      await screen.findByRole("heading", { name: "Create a Momiji account" }),
    ).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();

    await user.type(screen.getByLabelText("Username"), "akari");
    await user.type(screen.getByLabelText("Password"), "correct horse battery");
    await user.click(screen.getByRole("button", { name: "Create account" }));

    expect(await within(screen.getByRole("main")).findByRole("alert")).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
  });

  it("has no axe violations when registration is closed", async () => {
    server.use(
      ...authBootstrapHandlers({
        me: null,
        status: { registrationMode: "closed" },
      }),
    );

    const { container } = await renderAuthApp(["/register"]);

    expect(await screen.findByRole("heading", { name: "Registration closed" })).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
  });
});
