import "./BookmarkButton.css";
import { useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Icon } from "../Icon/Icon";
import { triggerMomijiBurst } from "./momijiBurst";

export interface BookmarkButtonProps {
  bookmarked: boolean;
  onToggle: () => void;
  label?: string;
  bookmarkedLabel?: string;
  ariaLabel?: string;
  disabled?: boolean;
  busy?: boolean;
  className?: string;
}

const STAMP_ANIM_MS = 240;

function prefersReducedMotion(): boolean {
  if (typeof window === "undefined" || typeof window.matchMedia !== "function") {
    return false;
  }
  return window.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

/** Dual-seal Hakubun bookmark toggle with tactile woodblock stamp press and Canvas 2D Momiji burst. */
export function BookmarkButton({
  bookmarked,
  onToggle,
  label,
  bookmarkedLabel,
  ariaLabel,
  disabled = false,
  busy = false,
  className,
}: BookmarkButtonProps) {
  const { t } = useTranslation("bookmarks");
  const buttonRef = useRef<HTMLButtonElement | null>(null);
  const iconWrapRef = useRef<HTMLSpanElement | null>(null);
  const prevBookmarkedRef = useRef(bookmarked);
  const pendingUserStampRef = useRef(false);
  const [isStamping, setIsStamping] = useState(false);

  useEffect(() => {
    return () => {
      pendingUserStampRef.current = false;
    };
  }, []);

  useEffect(() => {
    const wasBookmarked = prevBookmarkedRef.current;
    prevBookmarkedRef.current = bookmarked;

    if (!wasBookmarked && bookmarked) {
      const shouldStamp = pendingUserStampRef.current;
      pendingUserStampRef.current = false;
      if (!shouldStamp || prefersReducedMotion()) {
        setIsStamping(false);
        return undefined;
      }
      setIsStamping(true);
      triggerMomijiBurst(iconWrapRef.current ?? buttonRef.current);
      const timer = window.setTimeout(() => {
        setIsStamping(false);
      }, STAMP_ANIM_MS);
      return () => {
        window.clearTimeout(timer);
      };
    }

    if (!bookmarked) {
      pendingUserStampRef.current = false;
      setIsStamping(false);
    }
    return undefined;
  }, [bookmarked]);

  const inactiveText = label ?? t("bookmark.add", "Bookmark");
  const activeText = bookmarkedLabel ?? t("bookmark.active", "Bookmarked");

  const handleClick = () => {
    if (!bookmarked) {
      pendingUserStampRef.current = true;
    }
    onToggle();
  };

  return (
    <button
      ref={buttonRef}
      type="button"
      className={
        className
          ? `btn btn-secondary bookmark-button ${className}`
          : "btn btn-secondary bookmark-button"
      }
      aria-pressed={bookmarked}
      aria-label={ariaLabel}
      aria-busy={busy || undefined}
      disabled={disabled || busy}
      onClick={handleClick}
    >
      <span
        ref={iconWrapRef}
        className={isStamping ? "bookmark-button-icon hanko-stamped-anim" : "bookmark-button-icon"}
        onAnimationEnd={() => setIsStamping(false)}
      >
        <Icon name={bookmarked ? "bookmark-hanko-stamped" : "bookmark-hanko"} className="icon-md" />
      </span>
      <span>{bookmarked ? activeText : inactiveText}</span>
    </button>
  );
}
