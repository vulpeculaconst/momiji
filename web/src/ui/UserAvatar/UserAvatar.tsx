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
  const showImage = trimmedSrc.length > 0 && failedSrc !== trimmedSrc;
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
            src={trimmedSrc}
            alt={isDecorative ? "" : alt}
            onError={() => setFailedSrc(trimmedSrc)}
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
