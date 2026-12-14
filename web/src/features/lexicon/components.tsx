import type { LexiconViewMode } from "@momiji/core/lexicon";
import { Trans, useTranslation } from "react-i18next";
import FallenLeavesSvg from "../../icons/momiji-fallen-leaves.svg?react";
import { Icon } from "../../ui";

export function FallenLeavesIllustration({ className }: { className?: string }) {
  return (
    <FallenLeavesSvg
      className={className ? `momiji-fallen-leaves ${className}` : "momiji-fallen-leaves"}
      aria-hidden="true"
      focusable="false"
    />
  );
}

export function ViewModeToggle({
  viewMode,
  onChange,
}: {
  viewMode: LexiconViewMode;
  onChange: (mode: LexiconViewMode) => void;
}) {
  const { t } = useTranslation("lexicon");

  return (
    // biome-ignore lint/a11y/useSemanticElements: segmented button strip uses CSS grid children
    <div className="btn-strip" role="group" aria-label={t("view.label")}>
      <button type="button" aria-pressed={viewMode === "rows"} onClick={() => onChange("rows")}>
        <Icon name="list" className="icon-sm" />
        <span>{t("view.rows")}</span>
      </button>
      <button type="button" aria-pressed={viewMode === "grid"} onClick={() => onChange("grid")}>
        <Icon name="layout-grid" className="icon-sm" />
        <span>{t("view.grid")}</span>
      </button>
    </div>
  );
}

export function RadicalEmblem({
  character,
  slug,
  charClassName,
  slugClassName,
}: {
  character: string | null | undefined;
  slug: string;
  charClassName: string;
  slugClassName: string;
}) {
  if (character) {
    return (
      <span className={charClassName} lang="ja">
        {character}
      </span>
    );
  }
  return <span className={slugClassName}>{slug}</span>;
}

export function LexiconUnsyncedEmpty() {
  const { t } = useTranslation("lexicon");

  return (
    <section className="lexicon-empty-state" aria-live="polite">
      <h2>{t("empty.unsynced_title")}</h2>
      <p className="prose">
        <Trans
          i18nKey="lexicon:empty.unsynced_body"
          components={{ cmd: <code>momiji sync</code> }}
        />
      </p>
    </section>
  );
}

export function LexiconNoMatchesEmpty({
  title,
  body,
  onClearFilters,
}: {
  title: string;
  body: string;
  onClearFilters: () => void;
}) {
  const { t } = useTranslation("lexicon");

  return (
    <section className="lexicon-empty-state" aria-live="polite">
      <FallenLeavesIllustration />
      <h2>{title}</h2>
      <p className="prose">{body}</p>
      <div>
        <button type="button" className="btn btn-secondary" onClick={onClearFilters}>
          {t("empty.clear_filters")}
        </button>
      </div>
    </section>
  );
}

export function LexiconPagination({
  hasNextPage,
  isFetchingNextPage,
  total,
  shown,
  onLoadMore,
}: {
  hasNextPage: boolean;
  isFetchingNextPage: boolean;
  total: number;
  shown: number;
  onLoadMore: () => void;
}) {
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
