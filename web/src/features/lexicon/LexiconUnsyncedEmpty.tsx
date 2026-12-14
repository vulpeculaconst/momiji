import { Trans, useTranslation } from "react-i18next";

export function LexiconUnsyncedEmpty() {
  const { t } = useTranslation("lexicon");

  return (
    <section className="lexicon-empty-state" aria-live="polite">
      <div className="lexicon-empty-copy">
        <h2>{t("empty.unsynced_title")}</h2>
        <p className="prose">
          <Trans
            i18nKey="lexicon:empty.unsynced_body"
            components={{ cmd: <code>momiji sync</code> }}
          />
        </p>
      </div>
    </section>
  );
}
