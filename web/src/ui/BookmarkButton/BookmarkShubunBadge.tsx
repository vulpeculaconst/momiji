import "./BookmarkButton.css";
import { useTranslation } from "react-i18next";
import { Icon } from "../Icon/Icon";

export type BookmarkShubunBadgeSize = "xs" | "sm";

export interface BookmarkShubunBadgeProps {
  size?: BookmarkShubunBadgeSize;
  label?: string;
  decorative?: boolean;
  className?: string;
}

/** Bare solid Vermilion Shubun maple stamp indicator for dense Kanji/Radical grid cards. */
export function BookmarkShubunBadge({
  size = "sm",
  label,
  decorative = false,
  className,
}: BookmarkShubunBadgeProps) {
  const { t } = useTranslation("bookmarks");
  const resolvedLabel = label ?? t("bookmark.active", "Bookmarked");

  return (
    <span
      className={className ? `bookmark-shubun-badge ${className}` : "bookmark-shubun-badge"}
      data-size={size}
    >
      <Icon
        name="bookmark-hanko-sm"
        className="bookmark-shubun-icon"
        label={decorative ? undefined : resolvedLabel}
      />
      {decorative && <span className="visually-hidden">{resolvedLabel}</span>}
    </span>
  );
}
