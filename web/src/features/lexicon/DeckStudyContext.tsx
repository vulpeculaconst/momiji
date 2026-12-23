import "./DeckStudyContext.css";
import { formatDeckLocalesBadge } from "@momiji/core/collections";
import { fromApiRichDoc } from "@momiji/core/overlays";
import { areRichDocsEqual, isEmptyRichDoc, type RichDoc } from "@momiji/core/richtext";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { Button, Icon, RichTextRenderer, Surface } from "../../ui";

export function DeckContextBanner({
  deckId,
  deckTitle,
  lexiconPath,
  enabledLocales,
  onEditDeckCard,
}: {
  deckId: string;
  deckTitle: string;
  lexiconPath: string;
  enabledLocales?: readonly string[];
  onEditDeckCard?: () => void;
}) {
  const { t } = useTranslation(["collections"]);
  const localesBadge = formatDeckLocalesBadge(enabledLocales);

  return (
    <Surface
      as="aside"
      variant="well"
      padding="none"
      radius="squircle"
      className="deck-context-banner"
      aria-label={t("collections:study_context.banner_label", { title: deckTitle })}
    >
      <div className="deck-context-banner-copy">
        <div className="deck-context-banner-title">
          <Icon name="book-wahon" className="icon-sm deck-context-banner-icon" />
          <span>{t("collections:study_context.banner_label", { title: deckTitle })}</span>
          {localesBadge && <span className="badge">{localesBadge}</span>}
        </div>
        <p className="deck-context-banner-hint">
          {t("collections:study_context.deck_readonly_hint")}
        </p>
      </div>

      <div className="deck-context-banner-actions">
        {onEditDeckCard && (
          <Button variant="primary" leadingIcon="pencil" onClick={onEditDeckCard}>
            {t("collections:study_context.edit_deck_card")}
          </Button>
        )}
        <Button as={Link} variant="ghost" leadingIcon="book-open" to={lexiconPath}>
          {t("collections:study_context.open_in_lexicon")}
        </Button>
        <Button
          as={Link}
          variant="secondary"
          leadingIcon="arrow-left"
          to={`/decks/${encodeURIComponent(deckId)}`}
        >
          {t("collections:study_context.back_to_deck", { title: deckTitle })}
        </Button>
      </div>
    </Surface>
  );
}

export function MnemonicWithPeek({
  label,
  doc,
  source,
  locale,
  activeLocale,
  baseMnemonic,
}: {
  label: string;
  doc: RichDoc | Parameters<typeof fromApiRichDoc>[0];
  source?: "base" | "collection";
  locale?: string;
  activeLocale?: string;
  baseMnemonic?: RichDoc | Parameters<typeof fromApiRichDoc>[0];
}) {
  const { t } = useTranslation(["collections"]);
  const [showBase, setShowBase] = useState(false);

  const resolvedDoc = fromApiRichDoc(doc);
  const resolvedBase = fromApiRichDoc(baseMnemonic);
  const canPeekBase =
    source === "collection" &&
    !isEmptyRichDoc(resolvedBase) &&
    !areRichDocsEqual(resolvedBase, resolvedDoc);
  const isFallbackLocale = Boolean(locale && activeLocale && locale !== activeLocale);

  return (
    <div className="kanji-note-entry">
      <dt className="deck-mnemonic-head">
        <span>{label}</span>
        {source && <span className="badge">{t(`collections:study_context.source_${source}`)}</span>}
        {isFallbackLocale && locale && (
          <span className="badge">
            {t("collections:study_context.fallback_locale_badge", {
              locale: locale.toUpperCase(),
            })}
          </span>
        )}
      </dt>
      <dd className="prose" lang={locale || undefined}>
        <RichTextRenderer doc={resolvedDoc} headingLevelOffset={1} lang={locale || undefined} />
        {canPeekBase && (
          <div className="deck-mnemonic-peeks">
            <Button
              variant="ghost"
              leadingIcon={showBase ? "eye-off" : "eye"}
              className="deck-mnemonic-peek-btn"
              aria-expanded={showBase}
              onClick={() => setShowBase((prev) => !prev)}
            >
              {t("collections:study_context.show_base_mnemonic")}
            </Button>
          </div>
        )}
        {showBase && canPeekBase && (
          <Surface
            variant="well"
            padding="sm"
            radius="squircle-sm"
            className="deck-mnemonic-peek-box"
          >
            <span className="field-kicker">{t("collections:study_context.source_base")}</span>
            <RichTextRenderer doc={resolvedBase} headingLevelOffset={1} />
          </Surface>
        )}
      </dd>
    </div>
  );
}
