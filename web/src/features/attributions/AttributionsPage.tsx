import "./AttributionsPage.css";
import { resolveApiErrorTranslation } from "@momiji/core/i18n";
import { useQuery } from "@tanstack/react-query";
import { useId } from "react";
import { useTranslation } from "react-i18next";
import { apiClient } from "../../lib/api";
import { useDocumentTitle } from "../../lib/useDocumentTitle";
import {
  AlertBanner,
  Button,
  Divider,
  EmptyState,
  FormattedTime,
  Icon,
  PageHeader,
  Surface,
} from "../../ui";

function isSafeHttpUrl(raw: string): boolean {
  try {
    const parsed = new URL(raw);
    return parsed.protocol === "https:" || parsed.protocol === "http:";
  } catch {
    return false;
  }
}

export function AttributionsPage() {
  const { t } = useTranslation("common");
  const headingId = useId();

  useDocumentTitle(t("attributions.meta.title"));

  const attributionsQuery = useQuery({
    queryKey: ["lexicon", "attributions"],
    queryFn: ({ signal }) => apiClient.lexicon.listAttributions({ signal }),
  });

  const items = attributionsQuery.data?.items ?? [];
  const activeItems = items.filter((item) => item.active);
  const errorLookup = attributionsQuery.error
    ? resolveApiErrorTranslation(attributionsQuery.error, "common")
    : null;

  return (
    <section className="attributions-page" aria-labelledby={headingId}>
      <PageHeader
        titleId={headingId}
        title={t("attributions.heading")}
        lead={t("attributions.lead")}
        backLink={{ to: "/lexicon", label: t("attributions.back_lexicon") }}
        divider
      />

      {attributionsQuery.data && (
        <p className="attributions-count">
          {t("attributions.count", { count: activeItems.length })}
        </p>
      )}

      {attributionsQuery.isPending && (
        <p className="loading-indicator">{t("attributions.loading")}</p>
      )}

      {errorLookup && (
        <AlertBanner
          tone="error"
          action={
            <Button variant="secondary" onClick={() => void attributionsQuery.refetch()}>
              {t("attributions.retry")}
            </Button>
          }
        >
          {t(errorLookup.keys, errorLookup.params)}
        </AlertBanner>
      )}

      {!attributionsQuery.isPending && !errorLookup && activeItems.length === 0 && (
        <EmptyState title={t("attributions.empty")} density="compact" />
      )}

      {activeItems.length > 0 && (
        <ul className="attributions-list">
          {activeItems.map((item, index) => (
            <li key={item.key} className="attribution-item">
              {index > 0 && <Divider variant="section" spacing="none" />}

              <div className="attribution-item-head">
                <h2>{item.name}</h2>
                <span className="badge badge-success">{t("attributions.status_active")}</span>
              </div>

              <Surface as="div" variant="well" padding="md" radius="squircle-sm">
                <dl className="attribution-meta">
                  <div className="attribution-meta-field">
                    <dt className="field-kicker">{t("attributions.holder_label")}</dt>
                    <dd>{item.holder}</dd>
                  </div>

                  <div className="attribution-meta-field">
                    <dt className="field-kicker">{t("attributions.license_label")}</dt>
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
                    <dt className="field-kicker">{t("attributions.source_link")}</dt>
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
                        <span>{t("attributions.embedded_source")}</span>
                      )}
                    </dd>
                  </div>

                  <div className="attribution-meta-field">
                    <dt className="field-kicker">{t("attributions.synced_at")}</dt>
                    <dd>
                      {item.syncedAt ? (
                        <FormattedTime value={item.syncedAt} mode="absolute" />
                      ) : (
                        t("attributions.not_synced")
                      )}
                    </dd>
                  </div>
                </dl>
              </Surface>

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
