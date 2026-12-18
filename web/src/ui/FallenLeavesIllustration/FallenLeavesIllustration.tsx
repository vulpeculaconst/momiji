import "./FallenLeavesIllustration.css";
import FallenLeavesSvg from "@momiji/icons/momiji-fallen-leaves.svg?react";
import { triggerMomijiBurst } from "../BookmarkButton/momijiBurst";

export interface FallenLeavesIllustrationProps {
  className?: string;
}

/** Decorative autumn Momiji leaves illustration for empty states; clicking triggers a quiet center burst. */
export function FallenLeavesIllustration({ className }: FallenLeavesIllustrationProps) {
  return (
    <span
      className={className ? `momiji-fallen-leaves ${className}` : "momiji-fallen-leaves"}
      aria-hidden="true"
      onClick={(event) => {
        triggerMomijiBurst(event.currentTarget, { origin: "center" });
      }}
    >
      <FallenLeavesSvg className="momiji-fallen-leaves-svg" aria-hidden="true" focusable="false" />
    </span>
  );
}
