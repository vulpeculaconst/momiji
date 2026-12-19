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
  meFixture,
  renderAuthApp,
  setupAuthTestDom,
  teardownAuthTestDom,
} from "./authTestHarness";

const server = setupMswServer();

describe("PasswordRequiredPage accessibility", () => {
  beforeEach(setupAuthTestDom);
  afterEach(teardownAuthTestDom);

  it("has no axe violations in default, mismatch error, and API error states", async () => {
    const user = userEvent.setup();
    server.use(
      ...authBootstrapHandlers({
        me: meFixture({ mustChangePassword: true }),
      }),
      http.post("*/api/v1/me/password", () =>
        apiErrorResponse(403, "auth.invalid_current_password", "Current password is incorrect."),
      ),
    );

    const { container } = await renderAuthApp(["/account/password-required"]);

    expect(
      await screen.findByRole("heading", { name: "Update your temporary password" }),
    ).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();

    // Password mismatch error state
    await user.type(screen.getByLabelText("Current password"), "temp-password");
    await user.type(screen.getByLabelText("New password"), "new-passphrase-1");
    await user.type(screen.getByLabelText("Confirm new password"), "new-passphrase-2");
    await user.click(screen.getByRole("button", { name: "Change password" }));

    expect(
      await screen.findByText("New password and confirmation do not match."),
    ).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();

    // API error state
    await user.clear(screen.getByLabelText("Confirm new password"));
    await user.type(screen.getByLabelText("Confirm new password"), "new-passphrase-1");
    await user.click(screen.getByRole("button", { name: "Change password" }));

    expect(await within(screen.getByRole("main")).findByRole("alert")).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
  });
});
