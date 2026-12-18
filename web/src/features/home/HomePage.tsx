import "./HomePage.css";
import { buildLexiconPath, JLPT_LEVELS } from "@momiji/core/lexicon";
import { formatShortcutHint } from "@momiji/core/shortcuts";
import { useQuery } from "@tanstack/react-query";
import { type FormEvent, useId, useState } from "react";
import { Trans, useTranslation } from "react-i18next";
import { Link, useNavigate } from "react-router";
import { apiClient } from "../../lib/api";
import { useShortcutPlatform } from "../../lib/shortcuts";
import { useDocumentTitle } from "../../lib/useDocumentTitle";
import { Button, Divider, FormField, Icon, Surface } from "../../ui";

const STROKE_BANDS = [
  { id: "1-8", range: "1–8", min: 1, max: 8 },
  { id: "9-14", range: "9–14", min: 9, max: 14 },
  { id: "15-29", range: "15–29", min: 15, max: 29 },
] as const;

export function HomePage() {
  const { t, i18n } = useTranslation(["common", "lexicon"]);
  const navigate = useNavigate();
  const platform = useShortcutPlatform();

  const headingId = useId();
  const ledgerHeadingId = useId();
  const upcomingHeadingId = useId();

  const [query, setQuery] = useState("");
  const shortcutHint = formatShortcutHint("Mod+K", platform);

  useDocumentTitle(t("home.meta.title"));

  const kanjiLedgerQuery = useQuery({
    queryKey: ["home", "ledger", "kanji"],
    queryFn: ({ signal }) => apiClient.kanji.list({ limit: 1 }, { signal }),
  });

  const radicalsLedgerQuery = useQuery({
    queryKey: ["home", "ledger", "radicals"],
    queryFn: ({ signal }) => apiClient.radicals.list({ limit: 1 }, { signal }),
  });

  const numberFormatter = new Intl.NumberFormat(i18n.resolvedLanguage || "en");

  const kanjiTotal = kanjiLedgerQuery.data?.total;
  const radicalsTotal = radicalsLedgerQuery.data?.total;
  const isLedgerLoading = kanjiLedgerQuery.isPending || radicalsLedgerQuery.isPending;
  const isUnsynced =
    !isLedgerLoading &&
    !kanjiLedgerQuery.isError &&
    !radicalsLedgerQuery.isError &&
    kanjiTotal === 0 &&
    radicalsTotal === 0;

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const trimmed = query.trim();
    const target = buildLexiconPath("all", trimmed ? [["q", trimmed]] : []);
    void navigate(target);
  };

  return (
    <section className="home-page" aria-labelledby={headingId}>
      <div className="home-grid">
        <div className="home-frontispiece">
          <div className="page-hero">
            <span className="eyebrow">{t("home.hero.eyebrow")}</span>
            <h1 id={headingId}>
              <Trans
                i18nKey="home.hero.title"
                ns="common"
                components={{ kanji: <span lang="ja">紅葉</span> }}
              />
            </h1>
            <p className="hero-lead prose">{t("home.hero.lead")}</p>
          </div>

          <div className="home-search-block">
            <form className="home-search-form" onSubmit={handleSubmit}>
              <FormField as="search" className="home-search-field">
                <FormField.Label className="visually-hidden">
                  {t("home.search.label")}
                </FormField.Label>
                <FormField.Input
                  type="search"
                  startIcon="search"
                  placeholder={t("home.search.placeholder")}
                  autoComplete="off"
                  value={query}
                  onChange={(event) => setQuery(event.target.value)}
                  onClear={() => setQuery("")}
                />
              </FormField>
              <Button type="submit" variant="primary">
                {t("home.search.submit")}
              </Button>
            </form>
            <p className="home-search-hint">
              {t("home.search.shortcut_hint", { shortcut: shortcutHint })}
            </p>
          </div>

          <Divider variant="section" spacing="none" />

          <div className="home-jump-section">
            <h2>{t("home.jumps.jlpt_heading")}</h2>
            <ul className="home-jump-list">
              {JLPT_LEVELS.map((level) => (
                <li key={level}>
                  <Button
                    as={Link}
                    variant="secondary"
                    size="sm"
                    className="home-jump-link"
                    to={buildLexiconPath("kanji", [["jlpt", String(level)]])}
                  >
                    {t("lexicon:jlpt.short", { level })}
                  </Button>
                </li>
              ))}
            </ul>
          </div>

          <Divider variant="section" spacing="none" />

          <div className="home-jump-section">
            <h2>{t("home.jumps.strokes_heading")}</h2>
            <ul className="home-jump-list">
              {STROKE_BANDS.map((band) => (
                <li key={band.id}>
                  <Button
                    as={Link}
                    variant="secondary"
                    size="sm"
                    className="home-jump-link home-jump-link-wide"
                    to={buildLexiconPath("kanji", [
                      ["minStrokes", String(band.min)],
                      ["maxStrokes", String(band.max)],
                    ])}
                  >
                    {t("home.jumps.strokes_label", { range: band.range })}
                  </Button>
                </li>
              ))}
            </ul>
          </div>
        </div>

        <aside className="home-aside">
          <section className="home-ledger" aria-labelledby={ledgerHeadingId}>
            <Divider variant="section" spacing="none" />
            <h2 id={ledgerHeadingId}>{t("home.ledger.heading")}</h2>

            {isLedgerLoading ? (
              <p className="loading-indicator">{t("home.ledger.loading")}</p>
            ) : (
              <dl className="home-ledger-dl">
                <div className="home-ledger-row">
                  <dt>{t("home.ledger.kanji_label")}</dt>
                  <dd>{kanjiTotal !== undefined ? numberFormatter.format(kanjiTotal) : "—"}</dd>
                </div>
                <div className="home-ledger-row">
                  <dt>{t("home.ledger.radicals_label")}</dt>
                  <dd>
                    {radicalsTotal !== undefined ? numberFormatter.format(radicalsTotal) : "—"}
                  </dd>
                </div>
              </dl>
            )}

            {isUnsynced && (
              <Surface
                variant="well"
                padding="md"
                radius="squircle-sm"
                role="status"
                className="home-unsynced-notice"
              >
                <p className="home-unsynced-title">
                  <Icon name="db" className="icon-sm" />
                  <span>{t("home.ledger.unsynced_title")}</span>
                </p>
                <p className="home-muted-copy">
                  <Trans
                    i18nKey="home.ledger.unsynced_body"
                    ns="common"
                    components={{ cmd: <code>momiji sync</code> }}
                  />
                </p>
              </Surface>
            )}

            <div className="home-ledger-actions">
              <Button
                as={Link}
                variant="secondary"
                trailingIcon="arrow-right"
                to={buildLexiconPath("kanji")}
              >
                {t("home.jumps.browse_kanji")}
              </Button>
              <Button
                as={Link}
                variant="secondary"
                trailingIcon="arrow-right"
                to={buildLexiconPath("radicals")}
              >
                {t("home.jumps.browse_radicals")}
              </Button>
            </div>
          </section>

          <Surface
            as="section"
            variant="well"
            padding="md"
            radius="squircle"
            className="home-upcoming-band"
            aria-labelledby={upcomingHeadingId}
          >
            <div className="home-upcoming-head">
              <h2 id={upcomingHeadingId}>{t("home.upcoming.heading")}</h2>
              <span className="badge">{t("home.upcoming.badge")}</span>
            </div>
            <p className="home-muted-copy">{t("home.upcoming.lead")}</p>
            <Divider variant="inset" spacing="none" />
            <ul className="home-upcoming-list">
              <li className="home-upcoming-item">
                <h3>{t("home.upcoming.study_title")}</h3>
                <p className="home-muted-copy">{t("home.upcoming.study_body")}</p>
              </li>
              <li className="home-upcoming-item">
                <h3>{t("home.upcoming.courses_title")}</h3>
                <p className="home-muted-copy">{t("home.upcoming.courses_body")}</p>
              </li>
            </ul>
          </Surface>
        </aside>
      </div>
    </section>
  );
}
