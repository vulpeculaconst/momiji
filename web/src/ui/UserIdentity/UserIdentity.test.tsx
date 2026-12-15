import "@testing-library/jest-dom/vitest";
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { UserIdentity } from "./UserIdentity";

describe("UserIdentity", () => {
  afterEach(() => {
    cleanup();
  });

  it("renders UserAvatar, displayName, monospace @username, and trailingBadge", () => {
    const { container } = render(
      <UserIdentity
        username="hana"
        displayName="Hana Sato"
        size="md"
        trailingBadge={<span className="badge">Admin</span>}
      />,
    );

    const root = container.querySelector(".momiji-user-identity");
    expect(root).toHaveAttribute("data-size", "md");
    expect(container.querySelector(".user-avatar")).toHaveAttribute("data-size", "md");
    expect(screen.getByText("Hana Sato")).toHaveClass("momiji-user-identity-name");
    expect(screen.getByText("@hana")).toHaveClass("momiji-user-identity-handle");
    expect(screen.getByText("Admin")).toBeInTheDocument();
  });

  it("falls back to username when displayName is null or blank", () => {
    render(<UserIdentity username="kenji" displayName="   " size="xs" />);

    expect(screen.getByText("kenji")).toHaveClass("momiji-user-identity-name");
    expect(screen.getByText("@kenji")).toHaveClass("momiji-user-identity-handle");
  });

  it("supports lg avatar sizing for profile headers", () => {
    const { container } = render(<UserIdentity username="hana" displayName="Hana" size="lg" />);

    expect(container.querySelector(".momiji-user-identity")).toHaveAttribute("data-size", "lg");
    expect(container.querySelector(".user-avatar")).toHaveAttribute("data-size", "lg");
  });
});
