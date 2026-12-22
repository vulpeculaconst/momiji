import "./guides.css";
import { MDXProvider } from "@mdx-js/react";
import { useLocale } from "@momiji/react";
import { Suspense, useId, useRef } from "react";
import { useTranslation } from "react-i18next";
import { Link, useParams } from "react-router";
import { useDocumentTitle } from "../../lib/useDocumentTitle";
import { Button, Divider, EmptyState, Icon, PageHeader } from "../../ui";
import { GuideToc } from "./GuideToc";
import {
  findGuideBySlug,
  GUIDES,
  getAdjacentGuides,
  getLazyGuideComponent,
} from "./guidesRegistry";
import { guideMdxComponents } from "./mdxComponents";

export function GuideArticlePage() {
  const { slug } = useParams<{ slug: string }>();
  const { t } = useTranslation("guides");
  const locale = useLocale();
  const headingId = useId();
  const articleRef = useRef<HTMLElement | null>(null);

  const guide = findGuideBySlug(slug);
  const title = guide ? t(`items.${guide.i18nKey}.title`) : t("not_found.title");

  useDocumentTitle(guide ? t("meta.article_title", { title }) : t("meta.hub_title"));

  if (!guide) {
    return (
      <section className="guides-article-page">
        <EmptyState
          title={t("not_found.title")}
          description={t("not_found.body")}
          action={
            <Button as={Link} to="/guides" variant="secondary" leadingIcon="arrow-left">
              {t("not_found.back_hub")}
            </Button>
          }
        />
      </section>
    );
  }

  const GuideContent = getLazyGuideComponent(guide, locale);
  const { previous, next } = getAdjacentGuides(guide.slug);
  const articleKey = `${locale}:${guide.slug}`;

  return (
    <section className="guides-article-page" aria-labelledby={headingId}>
      <nav className="guides-switcher" aria-label={t("nav.switcher_label")}>
        {GUIDES.map((item) => {
          const isCurrent = item.slug === guide.slug;
          return (
            <Link
              key={item.slug}
              to={`/guides/${item.slug}`}
              className="guides-switcher-link"
              aria-current={isCurrent ? "page" : undefined}
            >
              <Icon name={item.icon} className="icon-sm" />
              <span>{t(`items.${item.i18nKey}.short_title`)}</span>
            </Link>
          );
        })}
      </nav>

      <PageHeader
        titleId={headingId}
        title={title}
        lead={t(`items.${guide.i18nKey}.summary`)}
        backLink={{ to: "/guides", label: t("nav.back_hub") }}
        actions={
          <div className="guides-article-meta">
            <span className="badge">{t(`items.${guide.i18nKey}.category`)}</span>
            <span className="guides-article-time">{t(`items.${guide.i18nKey}.reading_time`)}</span>
          </div>
        }
        divider
      />

      <div className="guides-article-grid">
        <GuideToc key={articleKey} sections={guide.sections} contentRef={articleRef} />

        <div className="guides-article-main">
          <article ref={articleRef} className="guide-prose">
            <MDXProvider components={guideMdxComponents}>
              <Suspense fallback={<p className="loading-indicator">{t("loading")}</p>}>
                <GuideContent />
              </Suspense>
            </MDXProvider>
          </article>

          <Divider variant="section" spacing="none" />

          <nav className="guides-pager" aria-label={t("nav.pager_label")}>
            {previous ? (
              <Link to={`/guides/${previous.slug}`} className="guides-pager-link guides-pager-prev">
                <span className="guides-pager-label">
                  <Icon name="arrow-left" className="icon-sm" />
                  <span>{t("nav.previous")}</span>
                </span>
                <strong>{t(`items.${previous.i18nKey}.title`)}</strong>
              </Link>
            ) : (
              <span />
            )}

            {next && (
              <Link to={`/guides/${next.slug}`} className="guides-pager-link guides-pager-next">
                <span className="guides-pager-label">
                  <span>{t("nav.next")}</span>
                  <Icon name="arrow-right" className="icon-sm" />
                </span>
                <strong>{t(`items.${next.i18nKey}.title`)}</strong>
              </Link>
            )}
          </nav>
        </div>
      </div>
    </section>
  );
}
