import "./ListPagination.css";
import type { ReactNode } from "react";
import { Button } from "../Button/Button";

export interface ListPaginationProps {
  summary: ReactNode;
  hasMore: boolean;
  isLoading?: boolean;
  onLoadMore: () => void;
  loadMoreLabel: string;
  loadingLabel?: string;
  className?: string;
}

/** Centered pagination footer with tabular summary count and `<Button variant="secondary">` load-more trigger. */
export function ListPagination({
  summary,
  hasMore,
  isLoading = false,
  onLoadMore,
  loadMoreLabel,
  loadingLabel,
  className,
}: ListPaginationProps) {
  const hasSummary = summary !== undefined && summary !== null && summary !== false;
  const classes = ["momiji-list-pagination", className].filter(Boolean).join(" ");

  return (
    <div className={classes}>
      {hasSummary && <p className="momiji-list-pagination-summary">{summary}</p>}
      {hasMore && (
        <Button
          variant="secondary"
          disabled={isLoading}
          aria-busy={isLoading || undefined}
          onClick={onLoadMore}
        >
          {isLoading ? (loadingLabel ?? loadMoreLabel) : loadMoreLabel}
        </Button>
      )}
    </div>
  );
}
