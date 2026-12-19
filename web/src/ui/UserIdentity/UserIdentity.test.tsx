import "@testing-library/jest-dom/vitest";
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { axe } from "vitest-axe";
import { UserIdentity } from "./UserIdentity";

const XSS_PAYLOAD = "<img src=x onerror=alert(1)>";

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

  it("renders HTML payloads in displayName and username strictly as text without inline styles", () => {
    const { container } = render(
      <UserIdentity username={XSS_PAYLOAD} displayName={XSS_PAYLOAD} avatarUrl="x" size="md" />,
    );

    expect(screen.getByText(XSS_PAYLOAD)).toHaveClass("momiji-user-identity-name");
    expect(screen.getByText(`@${XSS_PAYLOAD}`)).toHaveClass("momiji-user-identity-handle");
    expect(container.querySelector("img")).toBeNull();
    expect(container.querySelector("[style]")).toBeNull();
  });

  it("renders a padded HTML payload displayName as trimmed text and drops a javascript: avatarUrl", () => {
    const { container } = render(
      <UserIdentity
        username="hana"
        displayName={`  ${XSS_PAYLOAD}  `}
        avatarUrl="javascript:alert(1)"
      />,
    );

    expect(screen.getByText(XSS_PAYLOAD)).toBeInTheDocument();
    expect(container.querySelector("img")).toBeNull();
    expect(container.querySelector("[style]")).toBeNull();
  });

  it("passes vitest-axe with initials, photo avatar, and trailing badge", async () => {
    const { container } = render(
      <>
        <UserIdentity username="hana" displayName="Hana Sato" />
        <UserIdentity
          username="kenji"
          displayName="Kenji"
          avatarUrl="/avatars/kenji.png"
          size="lg"
          trailingBadge={<span className="badge">Admin</span>}
        />
      </>,
    );

    expect(await axe(container)).toHaveNoViolations();
  });
});
