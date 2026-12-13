import "./AttributionsPage.css";
import { isSupportedLocale, type LocaleCode, resolveApiErrorTranslation } from "@momiji/core/i18n";
import { useQuery } from "@tanstack/react-query";
import { useEffect, useId } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { apiClient } from "../../lib/api";
import { Icon } from "../../ui";

function formatSyncedTimestamp(iso: string, locale: LocaleCode): string {
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) {
    return iso;
  }
  return new Intl.DateTimeFormat(locale, {
    dateStyle: "medium",
    timeStyle: "short",
  }).format(date);
}

function isSafeHttpUrl(raw: string): boolean {
  try {
    const parsed = new URL(raw);
    return parsed.protocol === "https:" || parsed.protocol === "http:";
  } catch {
    return false;
  }
}

export function AttributionsPage() {
  const { t, i18n } = useTranslation("common");
  const headingId = useId();
  const locale: LocaleCode = isSupportedLocale(i18n.resolvedLanguage)
    ? i18n.resolvedLanguage
    : "en";

  useEffect(() => {
    document.title = t("attributions.meta.title");
  }, [t]);

  const attributionsQuery = useQuery({
    queryKey: ["lexicon", "attributions"],
    queryFn: ({ signal }) => apiClient.lexicon.listAttributions({ signal }),
  });

  const items = attributionsQuery.data?.items ?? [];
  const errorLookup = attributionsQuery.error
    ? resolveApiErrorTranslation(attributionsQuery.error, "common")
    : null;

  return (
    <section className="attributions-page" aria-labelledby={headingId}>
      <div className="attributions-header">
        <div className="attributions-title-stack">
          <h1 id={headingId}>{t("attributions.heading")}</h1>
          <p className="hero-lead prose">{t("attributions.lead")}</p>
          {attributionsQuery.data && (
            <p className="attributions-count">
              {t("attributions.count", { count: items.length })}
            </p>
          )}
        </div>
        <Link className="btn btn-ghost" to="/lexicon/kanji">
          <Icon name="arrow-left" className="icon-sm" />
          <span>{t("attributions.back_lexicon")}</span>
        </Link>
      </div>

      {attributionsQuery.isPending && (
        <p className="loading-indicator">{t("attributions.loading")}</p>
      )}

      {errorLookup && (
        <div className="attributions-error" role="alert">
          <Icon name="alert" className="icon-sm" />
          <span>{t(errorLookup.keys, errorLookup.params)}</span>
          <button
            type="button"
            className="btn btn-secondary"
            onClick={() => void attributionsQuery.refetch()}
          >
            {t("attributions.retry")}
          </button>
        </div>
      )}

      {!attributionsQuery.isPending && !errorLookup && items.length === 0 && (
        <p className="status-card-body">{t("attributions.empty")}</p>
      )}

      {items.length > 0 && (
        <ul className="attributions-list">
          {items.map((item) => (
            <li key={item.key} className="attribution-item">
              <div className="attribution-item-head">
                <h2>{item.name}</h2>
                <span
                  className={item.active ? "chip attribution-status-active" : "chip"}
                >
                  {item.active
                    ? t("attributions.status_active")
                    : t("attributions.status_inactive")}
                </span>
              </div>

              <dl className="attribution-meta">
                <div className="attribution-meta-field">
                  <dt>{t("attributions.holder_label")}</dt>
                  <dd>{item.holder}</dd>
                </div>

                <div className="attribution-meta-field">
                  <dt>{t("attributions.license_label")}</dt>
                  <dd className="attribution-license-val">
                    <span>{item.license}</span>
                    {isSafeHttpUrl(item.licenseUrl) && (
                      <a
                        className="attribution-ext-link"
                        href={item.licenseUrl}
                        target="_blank"
                        rel="noopener noreferrer"
                      >
                        <span>{t("attributions.license_link")}</span>
                        <Icon name="external-link" className="icon-sm" />
                      </a>
                    )}
                  </dd>
                </div>

                <div className="attribution-meta-field">
                  <dt>{t("attributions.source_link")}</dt>
                  <dd>
                    {isSafeHttpUrl(item.sourceUrl) ? (
                      <a
                        className="attribution-ext-link"
                        href={item.sourceUrl}
                        target="_blank"
                        rel="noopener noreferrer"
                      >
                        <span>{t("attributions.source_link")}</span>
                        <Icon name="external-link" className="icon-sm" />
                      </a>
                    ) : (
                      <span>{item.sourceUrl}</span>
                    )}
                  </dd>
                </div>

                <div className="attribution-meta-field">
                  <dt>{t("attributions.synced_at")}</dt>
                  <dd>
                    {item.syncedAt ? (
                      <time dateTime={item.syncedAt}>
                        {formatSyncedTimestamp(item.syncedAt, locale)}
                      </time>
                    ) : (
                      t("attributions.not_synced")
                    )}
                  </dd>
                </div>
              </dl>

              {item.notice && (
                <div className="attribution-section">
                  <h3>{t("attributions.notice_heading")}</h3>
                  <p className="attribution-notice prose">{item.notice}</p>
                </div>
              )}

              {item.adaptations.length > 0 && (
                <div className="attribution-section">
                  <h3>{t("attributions.adaptations_heading")}</h3>
                  <ul className="attribution-adaptations">
                    {item.adaptations.map((adaptation) => (
                      <li key={adaptation}>{adaptation}</li>
                    ))}
                  </ul>
                </div>
              )}
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
