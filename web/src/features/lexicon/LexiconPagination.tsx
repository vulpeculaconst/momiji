import { useTranslation } from "react-i18next";
import { ListPagination } from "../../ui";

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
    <ListPagination
      summary={!hasNextPage && shown >= total ? t("pagination.end_of_list") : undefined}
      hasMore={hasNextPage}
      isLoading={isFetchingNextPage}
      onLoadMore={onLoadMore}
      loadMoreLabel={t("pagination.load_more")}
      loadingLabel={t("pagination.loading_more")}
    />
  );
}
