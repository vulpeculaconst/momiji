import "./DeckStudyContext.css";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { Button, Icon, Surface } from "../../ui";

export function DeckContextBanner({
  deckId,
  deckTitle,
  allowOverlays,
}: {
  deckId: string;
  deckTitle: string;
  allowOverlays: boolean;
}) {
  const { t } = useTranslation(["collections"]);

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
          {!allowOverlays && (
            <span className="badge">
              <Icon name="lock" className="icon-sm" />
              <span>
                {t("collections:study_context.personal_disabled_notice", { title: deckTitle })}
              </span>
            </span>
          )}
        </div>
        {allowOverlays && (
          <p className="deck-context-banner-hint">
            {t("collections:study_context.personal_only_hint")}
          </p>
        )}
      </div>

      <Button
        as={Link}
        variant="secondary"
        leadingIcon="arrow-left"
        to={`/decks/${encodeURIComponent(deckId)}`}
      >
        {t("collections:study_context.back_to_deck", { title: deckTitle })}
      </Button>
    </Surface>
  );
}

export function MnemonicWithPeek({
  label,
  text,
  source,
  deckMnemonic,
  baseMnemonic,
}: {
  label: string;
  text: string;
  source?: "base" | "collection" | "user";
  deckMnemonic?: string;
  baseMnemonic?: string;
}) {
  const { t } = useTranslation(["collections"]);
  const [showDeck, setShowDeck] = useState(false);
  const [showBase, setShowBase] = useState(false);

  const trimmedDeck = deckMnemonic?.trim() ?? "";
  const trimmedBase = baseMnemonic?.trim() ?? "";
  const canPeekDeck = source === "user" && trimmedDeck.length > 0 && trimmedDeck !== text.trim();
  const canPeekBase =
    (source === "user" || source === "collection") &&
    trimmedBase.length > 0 &&
    trimmedBase !== text.trim();

  return (
    <div className="kanji-note-entry">
      <dt className="deck-mnemonic-head">
        <span>{label}</span>
        {source && <span className="badge">{t(`collections:study_context.source_${source}`)}</span>}
      </dt>
      <dd className="prose">
        {text}
        {(canPeekDeck || canPeekBase) && (
          <div className="deck-mnemonic-peeks">
            {canPeekDeck && (
              <Button
                variant="ghost"
                leadingIcon={showDeck ? "eye-off" : "eye"}
                className="deck-mnemonic-peek-btn"
                aria-expanded={showDeck}
                onClick={() => setShowDeck((prev) => !prev)}
              >
                {t("collections:study_context.show_deck_mnemonic")}
              </Button>
            )}
            {canPeekBase && (
              <Button
                variant="ghost"
                leadingIcon={showBase ? "eye-off" : "eye"}
                className="deck-mnemonic-peek-btn"
                aria-expanded={showBase}
                onClick={() => setShowBase((prev) => !prev)}
              >
                {t("collections:study_context.show_base_mnemonic")}
              </Button>
            )}
          </div>
        )}
        {showDeck && canPeekDeck && (
          <Surface
            variant="well"
            padding="sm"
            radius="squircle-sm"
            className="deck-mnemonic-peek-box"
          >
            <span className="field-kicker">{t("collections:study_context.source_collection")}</span>
            <p className="prose">{trimmedDeck}</p>
          </Surface>
        )}
        {showBase && canPeekBase && (
          <Surface
            variant="well"
            padding="sm"
            radius="squircle-sm"
            className="deck-mnemonic-peek-box"
          >
            <span className="field-kicker">{t("collections:study_context.source_base")}</span>
            <p className="prose">{trimmedBase}</p>
          </Surface>
        )}
      </dd>
    </div>
  );
}
