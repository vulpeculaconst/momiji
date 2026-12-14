import { useTranslation } from "react-i18next";

export interface LexiconPaginationProps {
  hasNextPage: boolean;
  isFetchingNextPage: boolean;
  total: number;
  shown: number;
  onLoadMore: () => void;
}

export function LexiconPagination({
  hasNextPage,
  isFetchingNextPage,
  total,
  shown,
  onLoadMore,
}: LexiconPaginationProps) {
  const { t } = useTranslation("lexicon");

  if (total === 0) {
    return null;
  }

  return (
    <div className="lexicon-pagination">
      {hasNextPage ? (
        <button
          type="button"
          className="btn btn-secondary"
          disabled={isFetchingNextPage}
          onClick={onLoadMore}
        >
          {isFetchingNextPage ? t("pagination.loading_more") : t("pagination.load_more")}
        </button>
      ) : (
        shown >= total && <p className="lexicon-end-note">{t("pagination.end_of_list")}</p>
      )}
    </div>
  );
}
