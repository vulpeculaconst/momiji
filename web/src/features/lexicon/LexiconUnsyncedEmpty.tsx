import { Trans, useTranslation } from "react-i18next";
import { EmptyState } from "../../ui";

export function LexiconUnsyncedEmpty() {
  const { t } = useTranslation("lexicon");

  return (
    <EmptyState
      title={t("empty.unsynced_title")}
      description={
        <Trans
          i18nKey="lexicon:empty.unsynced_body"
          components={{ cmd: <code>momiji sync</code> }}
        />
      }
    />
  );
}
