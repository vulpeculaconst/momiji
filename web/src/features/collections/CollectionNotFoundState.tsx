import { ApiError } from "@momiji/core/api";
import { useTranslation } from "react-i18next";
import { ApiErrorBanner } from "../../lib/ApiErrorBanner";
import { ButtonLink, EmptyState } from "../../ui";

export interface CollectionNotFoundStateProps {
  error: unknown;
  backTo?: string;
  backLabel?: string;
}

/** Shared 404 empty state and generic API error fallback with back navigation for collection detail pages. */
export function CollectionNotFoundState({
  error,
  backTo = "/decks",
  backLabel,
}: CollectionNotFoundStateProps) {
  const { t } = useTranslation(["collections", "common"]);
  const resolvedBackLabel = backLabel ?? t("collections:actions.back_to_collections");
  const isNotFound = error instanceof ApiError && error.status === 404;

  return (
    <section className="collections-page">
      {isNotFound ? (
        <EmptyState
          title={t("collections:err.collection.not_found")}
          action={
            <ButtonLink to={backTo} variant="secondary" leadingIcon="arrow-left">
              {resolvedBackLabel}
            </ButtonLink>
          }
        />
      ) : (
        <>
          <div className="collection-back-row">
            <ButtonLink
              to={backTo}
              variant="ghost"
              size="sm"
              leadingIcon="arrow-left"
              className="collection-back-link"
            >
              {resolvedBackLabel}
            </ButtonLink>
          </div>
          <ApiErrorBanner error={error} namespace="collections" />
        </>
      )}
    </section>
  );
}
