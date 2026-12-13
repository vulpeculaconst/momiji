import "@testing-library/jest-dom/vitest";
import { extractAvatarInitials, resolveAvatarTone } from "@momiji/core/auth";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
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
});
