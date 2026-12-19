import "@testing-library/jest-dom/vitest";
import { extractAvatarInitials, resolveAvatarTone } from "@momiji/core/auth";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { axe } from "vitest-axe";
import { UserAvatar } from "./UserAvatar";

describe("UserAvatar", () => {
  afterEach(() => {
    cleanup();
  });

  it("renders deterministic tone, Latin/CJK initials, sizes, and image fallback without inline styles", () => {
    const expectedTone = resolveAvatarTone("hana");
    const { container } = render(
      <>
        <UserAvatar username="hana" displayName="Hana Sato" size="sm" />
        <UserAvatar username="hanako" displayName="花子" size="lg" alt="花子 avatar" />
        <UserAvatar
          username="kenji"
          displayName="Kenji Tanaka"
          src="/avatars/kenji.png"
          size="md"
          alt="Kenji Tanaka"
        />
      </>,
    );

    const avatars = container.querySelectorAll(".user-avatar");
    expect(avatars[0]).toHaveAttribute("data-tone", expectedTone);
    expect(avatars[0]).toHaveAttribute("data-size", "sm");
    expect(avatars[0]).toHaveAttribute("aria-hidden", "true");
    expect(avatars[0]).toHaveTextContent(extractAvatarInitials("Hana Sato", "hana"));

    expect(avatars[1]).toHaveAttribute("data-size", "lg");
    expect(screen.getByRole("img", { name: "花子 avatar" })).toHaveTextContent("花");

    const photo = screen.getByRole("img", { name: "Kenji Tanaka" });
    expect(photo).toHaveAttribute("src", "/avatars/kenji.png");
    fireEvent.error(photo);
    expect(screen.getByRole("img", { name: "Kenji Tanaka" })).toHaveTextContent("KT");

    expect(container.querySelector("[style]")).toBeNull();
  });

  it("allows safe relative, blob, and raster data URLs and rejects unsafe schemes", () => {
    const { container } = render(
      <>
        <UserAvatar username="rel" displayName="Rel User" src="/avatars/rel.png" alt="Rel User" />
        <UserAvatar
          username="blobuser"
          displayName="Blob User"
          src="blob:https://momiji.test/1234-5678"
          alt="Blob User"
        />
        <UserAvatar
          username="pnguser"
          displayName="Png User"
          src="data:image/png;base64,iVBORw0KGgo="
          alt="Png User"
        />
        <UserAvatar
          username="svguser"
          displayName="Svg User"
          src="data:image/svg+xml;base64,PHN2Zz4="
          alt="Svg User"
        />
        <UserAvatar
          username="jsuser"
          displayName="Js User"
          src="javascript:alert(1)"
          alt="Js User"
        />
        <UserAvatar
          username="extuser"
          displayName="Ext User"
          src="https://evil.example/avatar.png"
          alt="Ext User"
        />
        <UserAvatar
          username="proto"
          displayName="Proto User"
          src="//evil.example/avatar.png"
          alt="Proto User"
        />
      </>,
    );

    const imgs = container.querySelectorAll("img.user-avatar-img");
    expect(imgs).toHaveLength(3);
    expect(imgs[0]).toHaveAttribute("src", "/avatars/rel.png");
    expect(imgs[1]).toHaveAttribute("src", "blob:https://momiji.test/1234-5678");
    expect(imgs[2]).toHaveAttribute("src", "data:image/png;base64,iVBORw0KGgo=");

    expect(screen.getByRole("img", { name: "Svg User" })).toHaveTextContent("SU");
    expect(screen.getByRole("img", { name: "Js User" })).toHaveTextContent("JU");
    expect(screen.getByRole("img", { name: "Ext User" })).toHaveTextContent("EU");
    expect(screen.getByRole("img", { name: "Proto User" })).toHaveTextContent("PU");
  });

  it.each([
    ["javascript: scheme", "javascript:alert(1)"],
    ["mixed-case javascript: scheme", "JaVaScRiPt:alert(1)"],
    ["data:text/html", "data:text/html;base64,PHNjcmlwdD5hbGVydCgxKTwvc2NyaXB0Pg=="],
    ["data:image/svg+xml", "data:image/svg+xml;base64,PHN2ZyBvbmxvYWQ9YWxlcnQoMSk+"],
    ["protocol-relative //evil.com", "//evil.com/avatar.png"],
    ["backslash protocol-relative", "/\\evil.com/avatar.png"],
    ["NUL control character", "/avatars/a\u0000.png"],
    ["newline control character", "/avatars/a\n.png"],
    ["tab control character", "/avatars/\ta.png"],
    ["DEL control character", "/avatars/a\u007f.png"],
    ["control character before javascript:", "\u0001javascript:alert(1)"],
  ])("rejects unsafe avatar src (%s) and renders the initials fallback", (_label, src) => {
    const { container } = render(
      <UserAvatar username="mallory" displayName="Mallory Evil" src={src} alt="Mallory Evil" />,
    );

    expect(container.querySelector("img")).toBeNull();
    expect(screen.getByRole("img", { name: "Mallory Evil" })).toHaveTextContent(
      extractAvatarInitials("Mallory Evil", "mallory"),
    );
    expect(container.querySelector("[style]")).toBeNull();
  });

  it("renders an HTML payload display name strictly as text initials", () => {
    const payload = "<img src=x onerror=alert(1)>";
    const { container } = render(<UserAvatar username="xss" displayName={payload} />);

    expect(container.querySelector("img")).toBeNull();
    expect(container.querySelector("[style]")).toBeNull();
    expect(container.querySelector(".user-avatar")).toHaveTextContent(
      extractAvatarInitials(payload, "xss"),
    );
  });

  it("passes vitest-axe for decorative, labelled-initials, photo, and failed-photo variants", async () => {
    const { container } = render(
      <>
        <UserAvatar username="hana" displayName="Hana Sato" size="xs" />
        <UserAvatar username="hanako" displayName="花子" size="lg" alt="花子" />
        <UserAvatar username="kenji" src="/avatars/kenji.png" alt="Kenji Tanaka" />
        <UserAvatar username="deco" src="/avatars/deco.png" />
        <UserAvatar username="broken" src="/avatars/broken.png" alt="Broken Photo" />
      </>,
    );

    expect(await axe(container)).toHaveNoViolations();

    fireEvent.error(screen.getByRole("img", { name: "Broken Photo" }));
    expect(screen.getByRole("img", { name: "Broken Photo" }).tagName).toBe("SPAN");
    expect(await axe(container)).toHaveNoViolations();
  });
});
