import "./LexiconMonograph.css";
import "./KanjiDetailPage.css";
import type { EffectiveCollectionItemDTO, KanjiDetail } from "@momiji/core/api";
import { fromApiRichDoc } from "@momiji/core/overlays";
import { isEmptyRichDoc } from "@momiji/core/richtext";
import { useTranslation } from "react-i18next";
import { RichTextRenderer } from "../../ui";
import { MnemonicWithPeek } from "./DeckStudyContext";

export interface KanjiNotesSectionProps {
  meaningMnemonic: KanjiDetail["meaningMnemonic"];
  readingMnemonic: KanjiDetail["readingMnemonic"];
  etymologyNote: KanjiDetail["etymologyNote"];
  effective?: Pick<
    EffectiveCollectionItemDTO,
    | "activeLocale"
    | "meaningMnemonic"
    | "meaningMnemonicSource"
    | "meaningMnemonicLocale"
    | "canonicalMeaningMnemonic"
    | "readingMnemonic"
    | "readingMnemonicSource"
    | "readingMnemonicLocale"
    | "canonicalReadingMnemonic"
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

  const baseMeaningDoc = fromApiRichDoc(meaningMnemonic);
  const baseReadingDoc = fromApiRichDoc(readingMnemonic);
  const etymologyDoc = fromApiRichDoc(etymologyNote);
  const effMeaningDoc = fromApiRichDoc(effective?.meaningMnemonic);
  const effReadingDoc = fromApiRichDoc(effective?.readingMnemonic);
  const effCanonicalMeaningDoc = fromApiRichDoc(effective?.canonicalMeaningMnemonic);
  const effCanonicalReadingDoc = fromApiRichDoc(effective?.canonicalReadingMnemonic);
  const deckNoteDoc = fromApiRichDoc(effective?.deckNote);

  const hasContent = effective
    ? !isEmptyRichDoc(effMeaningDoc) ||
      !isEmptyRichDoc(effReadingDoc) ||
      !isEmptyRichDoc(deckNoteDoc) ||
      !isEmptyRichDoc(etymologyDoc)
    : !isEmptyRichDoc(baseMeaningDoc) ||
      !isEmptyRichDoc(baseReadingDoc) ||
      !isEmptyRichDoc(etymologyDoc);

  if (!hasContent) {
    return null;
  }

  return (
    <section className="monograph-section" aria-labelledby="kanji-notes-heading">
      <h2 id="kanji-notes-heading">{t("kanji_detail.notes_heading")}</h2>
      <dl className="kanji-notes-list">
        {effective ? (
          <>
            {!isEmptyRichDoc(effMeaningDoc) && (
              <MnemonicWithPeek
                label={t("kanji_detail.meaning_mnemonic")}
                doc={effMeaningDoc}
                source={effective.meaningMnemonicSource}
                locale={effective.meaningMnemonicLocale}
                activeLocale={effective.activeLocale}
                baseMnemonic={
                  !isEmptyRichDoc(effCanonicalMeaningDoc) ? effCanonicalMeaningDoc : baseMeaningDoc
                }
              />
            )}
            {!isEmptyRichDoc(effReadingDoc) && (
              <MnemonicWithPeek
                label={t("kanji_detail.reading_mnemonic")}
                doc={effReadingDoc}
                source={effective.readingMnemonicSource}
                locale={effective.readingMnemonicLocale}
                activeLocale={effective.activeLocale}
                baseMnemonic={
                  !isEmptyRichDoc(effCanonicalReadingDoc) ? effCanonicalReadingDoc : baseReadingDoc
                }
              />
            )}
            {!isEmptyRichDoc(deckNoteDoc) && (
              <div className="kanji-note-entry">
                <dt className="field-kicker">{t("collections:study_context.deck_note_heading")}</dt>
                <dd className="prose">
                  <RichTextRenderer doc={deckNoteDoc} headingLevelOffset={1} />
                </dd>
              </div>
            )}
          </>
        ) : (
          <>
            {!isEmptyRichDoc(baseMeaningDoc) && (
              <div className="kanji-note-entry">
                <dt className="field-kicker">{t("kanji_detail.meaning_mnemonic")}</dt>
                <dd className="prose">
                  <RichTextRenderer doc={baseMeaningDoc} headingLevelOffset={1} />
                </dd>
              </div>
            )}
            {!isEmptyRichDoc(baseReadingDoc) && (
              <div className="kanji-note-entry">
                <dt className="field-kicker">{t("kanji_detail.reading_mnemonic")}</dt>
                <dd className="prose">
                  <RichTextRenderer doc={baseReadingDoc} headingLevelOffset={1} />
                </dd>
              </div>
            )}
          </>
        )}
        {!isEmptyRichDoc(etymologyDoc) && (
          <div className="kanji-note-entry">
            <dt className="field-kicker">{t("kanji_detail.etymology")}</dt>
            <dd className="prose">
              <RichTextRenderer doc={etymologyDoc} headingLevelOffset={1} />
            </dd>
          </div>
        )}
      </dl>
    </section>
  );
}
