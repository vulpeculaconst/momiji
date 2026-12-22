import "./guides.css";
import { useId } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { useDocumentTitle } from "../../lib/useDocumentTitle";
import { Icon, PageHeader } from "../../ui";
import { GUIDES } from "./guidesRegistry";

export function GuidesHubPage() {
  const { t } = useTranslation("guides");
  const headingId = useId();

  useDocumentTitle(t("meta.hub_title"));

  return (
    <section className="guides-hub" aria-labelledby={headingId}>
      <PageHeader titleId={headingId} title={t("hub.heading")} lead={t("hub.lead")} divider />

      <ul className="guides-hub-grid">
        {GUIDES.map((guide) => (
          <li key={guide.slug} className="guides-hub-item">
            <Link to={`/guides/${guide.slug}`} className="guides-hub-card">
              <div className="guides-hub-card-top">
                <span className="guides-hub-icon-well" aria-hidden="true">
                  <Icon name={guide.icon} className="icon-md" />
                </span>
                <span className="badge">{t(`items.${guide.i18nKey}.category`)}</span>
              </div>

              <div className="guides-hub-card-body">
                <h2 className="guides-hub-card-title">{t(`items.${guide.i18nKey}.title`)}</h2>
                <p className="guides-hub-card-summary">{t(`items.${guide.i18nKey}.summary`)}</p>
              </div>

              <div className="guides-hub-card-meta">
                <span className="guides-hub-reading-time">
                  {t(`items.${guide.i18nKey}.reading_time`)}
                </span>
                <span className="guides-hub-cta">
                  <span>{t("hub.read_guide")}</span>
                  <Icon name="arrow-right" className="icon-sm" />
                </span>
              </div>
            </Link>

            <ul className="guides-hub-sections" aria-label={t("hub.sections_label")}>
              {guide.sections.slice(0, 4).map((section) => (
                <li key={section.id}>
                  <Link
                    to={`/guides/${guide.slug}#${section.id}`}
                    className="guides-hub-section-link"
                  >
                    {t(section.labelKey)}
                  </Link>
                </li>
              ))}
            </ul>
          </li>
        ))}
      </ul>
    </section>
  );
}
