import "./UserIdentity.css";
import type { ReactNode } from "react";
import { UserAvatar, type UserAvatarSize } from "../UserAvatar/UserAvatar";

export type UserIdentitySize = Exclude<UserAvatarSize, "lg">;

export interface UserIdentityProps {
  displayName?: string | null;
  username: string;
  avatarUrl?: string | null;
  size?: UserIdentitySize;
  trailingBadge?: ReactNode;
  className?: string;
}

/** Displays `<UserAvatar>` alongside primary display name, monospace `@username`, and optional badge. */
export function UserIdentity({
  displayName,
  username,
  avatarUrl,
  size = "sm",
  trailingBadge,
  className,
}: UserIdentityProps) {
  const trimmedDisplay = displayName?.trim();
  const resolvedName = trimmedDisplay && trimmedDisplay.length > 0 ? trimmedDisplay : username;
  const classes = ["momiji-user-identity", className].filter(Boolean).join(" ");

  return (
    <div className={classes} data-size={size}>
      <UserAvatar username={username} displayName={displayName} src={avatarUrl} size={size} />
      <div className="momiji-user-identity-body">
        <span className="momiji-user-identity-name">{resolvedName}</span>
        <span className="momiji-user-identity-handle">@{username}</span>
        {trailingBadge}
      </div>
    </div>
  );
}
