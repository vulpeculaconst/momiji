import "./LexiconMonograph.css";
import "./KanjiDetailPage.css";
import type { EffectiveCollectionItemDTO } from "@momiji/core/api";
import { useTranslation } from "react-i18next";
import { MnemonicWithPeek } from "./DeckStudyContext";
import { hasKanjiNotesContent } from "./kanjiDetailDerivations";

export interface KanjiNotesSectionProps {
  meaningMnemonic: string;
  readingMnemonic: string;
  etymologyNote: string;
  effective?: Pick<
    EffectiveCollectionItemDTO,
    | "meaningMnemonic"
    | "meaningMnemonicSource"
    | "courseMeaningMnemonic"
    | "readingMnemonic"
    | "readingMnemonicSource"
    | "courseReadingMnemonic"
    | "deckNote"
  >;
}

export function KanjiNotesSection({
  meaningMnemonic,
  readingMnemonic,
  etymologyNote,
  effective,
}: KanjiNotesSectionProps) {
  const { t } = useTranslation(["lexicon", "collections"]);

  if (!hasKanjiNotesContent({ meaningMnemonic, readingMnemonic, etymologyNote }, effective)) {
    return null;
  }

  return (
    <section className="monograph-section" aria-labelledby="kanji-notes-heading">
      <h2 id="kanji-notes-heading">{t("kanji_detail.notes_heading")}</h2>
      <dl className="kanji-notes-list">
        {effective ? (
          <>
            {effective.meaningMnemonic.trim() && (
              <MnemonicWithPeek
                label={t("kanji_detail.meaning_mnemonic")}
                text={effective.meaningMnemonic}
                source={effective.meaningMnemonicSource}
                deckMnemonic={effective.courseMeaningMnemonic}
                baseMnemonic={meaningMnemonic}
              />
            )}
            {effective.readingMnemonic.trim() && (
              <MnemonicWithPeek
                label={t("kanji_detail.reading_mnemonic")}
                text={effective.readingMnemonic}
                source={effective.readingMnemonicSource}
                deckMnemonic={effective.courseReadingMnemonic}
                baseMnemonic={readingMnemonic}
              />
            )}
            {effective.deckNote.trim() && (
              <div className="kanji-note-entry">
                <dt className="field-kicker">{t("collections:study_context.deck_note_heading")}</dt>
                <dd className="prose">{effective.deckNote}</dd>
              </div>
            )}
          </>
        ) : (
          <>
            {meaningMnemonic.trim() && (
              <div className="kanji-note-entry">
                <dt className="field-kicker">{t("kanji_detail.meaning_mnemonic")}</dt>
                <dd className="prose">{meaningMnemonic}</dd>
              </div>
            )}
            {readingMnemonic.trim() && (
              <div className="kanji-note-entry">
                <dt className="field-kicker">{t("kanji_detail.reading_mnemonic")}</dt>
                <dd className="prose">{readingMnemonic}</dd>
              </div>
            )}
          </>
        )}
        {etymologyNote.trim() && (
          <div className="kanji-note-entry">
            <dt className="field-kicker">{t("kanji_detail.etymology")}</dt>
            <dd className="prose">{etymologyNote}</dd>
          </div>
        )}
      </dl>
    </section>
  );
}
