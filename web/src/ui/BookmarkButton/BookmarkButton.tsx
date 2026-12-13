import "./BookmarkButton.css";
import { useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Icon } from "../Icon/Icon";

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

const PETAL_INDICES = [1, 2, 3, 4, 5] as const;
const PETAL_BURST_MS = 1220;

function prefersReducedMotion(): boolean {
  if (typeof window === "undefined" || typeof window.matchMedia !== "function") {
    return false;
  }
  return window.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

/** Dual-seal Hakubun bookmark toggle with tactile woodblock stamp press and Momiji petal burst. */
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
  const { t } = useTranslation("overlays");
  const prevBookmarkedRef = useRef(bookmarked);
  const [stampAnimKey, setStampAnimKey] = useState(0);
  const [isStamping, setIsStamping] = useState(false);
  const [showPetals, setShowPetals] = useState(false);

  useEffect(() => {
    const wasBookmarked = prevBookmarkedRef.current;
    prevBookmarkedRef.current = bookmarked;

    if (!wasBookmarked && bookmarked) {
      if (prefersReducedMotion()) {
        setIsStamping(false);
        setShowPetals(false);
        return;
      }
      setStampAnimKey((prev) => prev + 1);
      setIsStamping(true);
      setShowPetals(true);
      const timer = window.setTimeout(() => {
        setShowPetals(false);
        setIsStamping(false);
      }, PETAL_BURST_MS);
      return () => {
        window.clearTimeout(timer);
      };
    }

    if (!bookmarked) {
      setIsStamping(false);
      setShowPetals(false);
    }
    return undefined;
  }, [bookmarked]);

  const inactiveText = label ?? t("bookmark.add", "Bookmark");
  const activeText = bookmarkedLabel ?? t("bookmark.active", "Bookmarked");

  return (
    <button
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
      onClick={onToggle}
    >
      <span
        key={isStamping ? `icon-${stampAnimKey}` : "icon-idle"}
        className={isStamping ? "bookmark-button-icon hanko-stamped-anim" : "bookmark-button-icon"}
        onAnimationEnd={() => setIsStamping(false)}
      >
        <Icon name={bookmarked ? "bookmark-hanko-stamped" : "bookmark-hanko"} className="icon-md" />
      </span>
      <span>{bookmarked ? activeText : inactiveText}</span>
      {showPetals && (
        <span key={`burst-${stampAnimKey}`} className="hanko-petal-burst" aria-hidden="true">
          {PETAL_INDICES.map((idx) => (
            <span key={idx} className={`hanko-petal hanko-petal-${idx}`}>
              <Icon name="bookmark-shubun" className="hanko-petal-svg" />
            </span>
          ))}
        </span>
      )}
    </button>
  );
}
