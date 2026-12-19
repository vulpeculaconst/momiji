import "@testing-library/jest-dom/vitest";
import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http } from "msw";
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

describe("ResetPasswordPage accessibility", () => {
  beforeEach(setupAuthTestDom);
  afterEach(teardownAuthTestDom);

  it("has no axe violations in default, mismatch error, and API error states", async () => {
    const user = userEvent.setup();
    server.use(
      ...authBootstrapHandlers({ me: null }),
      http.post("*/api/v1/auth/password-reset/confirm", () =>
        apiErrorResponse(400, "auth.invalid_reset_token", "Reset token is invalid or expired."),
      ),
    );

    window.history.replaceState(null, "", "/reset-password#rst_fragment_tok");
    const { container } = await renderAuthApp(["/reset-password"]);

    expect(
      await screen.findByRole("heading", { name: "Choose a new password" }),
    ).toBeInTheDocument();
    expect(
      screen.getByText(
        "Your one-time reset token was captured from the link and removed from the address bar.",
      ),
    ).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();

    // Password mismatch error state
    await user.type(screen.getByLabelText("New password"), "correct horse battery");
    await user.type(screen.getByLabelText("Confirm new password"), "different password");
    await user.click(screen.getByRole("button", { name: "Set new password" }));

    expect(
      await screen.findByText("New password and confirmation do not match."),
    ).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();

    // Server error state
    await user.clear(screen.getByLabelText("Confirm new password"));
    await user.type(screen.getByLabelText("Confirm new password"), "correct horse battery");
    await user.click(screen.getByRole("button", { name: "Set new password" }));

    expect(await within(screen.getByRole("main")).findByRole("alert")).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
  });
});
