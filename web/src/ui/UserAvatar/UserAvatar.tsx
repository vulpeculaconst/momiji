import "./UserAvatar.css";
import { extractAvatarInitials, resolveAvatarTone } from "@momiji/core/auth";
import { useState } from "react";
import { Icon } from "../Icon/Icon";

export type UserAvatarSize = "xs" | "sm" | "md" | "lg";

export interface UserAvatarProps {
  username: string;
  displayName?: string | null;
  src?: string | null;
  size?: UserAvatarSize;
  alt?: string;
  className?: string;
}

const SAFE_RELATIVE_SRC_RE = /^\/(?!\/)/;
const SAFE_DATA_IMAGE_RE = /^data:image\/(?:png|jpeg|webp|gif);base64,[A-Za-z0-9+/=]+$/i;

function hasControlChars(value: string): boolean {
  for (let i = 0; i < value.length; i++) {
    const code = value.charCodeAt(i);
    if (code <= 0x1f || code === 0x7f) {
      return true;
    }
  }
  return false;
}

/** Validates avatar image URLs to safe relative paths, blob URLs, or raster base64 data URIs. */
function isSafeAvatarSrc(src: string): boolean {
  if (!src || hasControlChars(src)) {
    return false;
  }
  if (SAFE_RELATIVE_SRC_RE.test(src)) {
    return !src.startsWith("/\\") && !src.includes("\\");
  }
  if (/^blob:\S+$/i.test(src)) {
    return true;
  }
  return SAFE_DATA_IMAGE_RE.test(src);
}

/** Superellipse avatar rendering deterministic 8-tone monograms or masked user photos. */
export function UserAvatar({
  username,
  displayName,
  src,
  size = "md",
  alt,
  className,
}: UserAvatarProps) {
  const [failedSrc, setFailedSrc] = useState<string | null>(null);

  const tone = resolveAvatarTone(username);
  const initials = extractAvatarInitials(displayName, username);
  const trimmedSrc = src?.trim() || "";
  const safeSrc = isSafeAvatarSrc(trimmedSrc) ? trimmedSrc : "";
  const showImage = safeSrc.length > 0 && failedSrc !== safeSrc;
  const isDecorative = alt === undefined || alt === "";

  return (
    <span
      className={className ? `user-avatar ${className}` : "user-avatar"}
      data-size={size}
      data-tone={tone}
      aria-hidden={isDecorative ? "true" : undefined}
    >
      <span className="user-avatar-surface">
        {showImage ? (
          <img
            className="user-avatar-img"
            src={safeSrc}
            alt={isDecorative ? "" : alt}
            onError={() => setFailedSrc(safeSrc)}
          />
        ) : isDecorative ? (
          <span aria-hidden="true">{initials}</span>
        ) : (
          <span role="img" aria-label={alt}>
            {initials}
          </span>
        )}
      </span>
      <Icon name="squircle-frame" className="user-avatar-frame" />
    </span>
  );
}
