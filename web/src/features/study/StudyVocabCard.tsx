import type {
  StudyCardOutcome,
  StudyModality,
  StudySessionSettingsDTO,
  VocabMeaningCardDTO,
  VocabReadingCardDTO,
} from "@momiji/core/api";
import { getVocabPOSCodeI18nKey } from "@momiji/core/lexicon";
import { fromApiRichDoc } from "@momiji/core/overlays";
import { isEmptyRichDoc, type RichDoc } from "@momiji/core/richtext";
import {
  normalizeMeaning,
  type StudyGradedResult,
  type StudyGuardResult,
} from "@momiji/core/study";
import { useTranslation } from "react-i18next";
import { EntityStamp, RichTextRenderer } from "../../ui";
import { StudyAnswerInput } from "./StudyAnswerInput";
import { StudyFuriganaText } from "./StudyFuriganaText";
import { StudyMnemonicSection } from "./StudyMnemonicSection";
import { StudyPersonalSynonyms } from "./StudyPersonalSynonyms";
import { StudyEscapeControls, StudyVerdictBand } from "./StudyVerdictBand";

export type VocabStudyCardDTO = VocabMeaningCardDTO | VocabReadingCardDTO;

export interface StudyVocabCardProps {
  card: VocabStudyCardDTO;
  phase: "front" | "revealed";
  modality: StudyModality;
  settings: StudySessionSettingsDTO;
  sourceCollectionId?: string | null;
  disableReferenceLinks?: boolean;
  retryMissed: boolean;
  submitting: boolean;
  singleValue: string;
  slotValues: readonly string[];
  chipEntries: readonly string[];
  chipDraft: string;
  guard: StudyGuardResult["guard"] | null;
  autoFocus?: boolean;
  evaluation: StudyGradedResult | null;
  settledOutcome: StudyCardOutcome | null;
  overridden: boolean;
  synonymCandidate: string | null;
  synonymAdded: boolean;
  addingSynonym: boolean;
  savingUserOverlay: boolean;
  onSingleValueChange: (value: string) => void;
  onSlotValueChange: (index: number, value: string) => void;
  onChipDraftChange: (value: string) => void;
  onAddChipEntry: () => boolean;
  onRemoveChipEntry: (index: number) => void;
  onSubmitTyped: () => void;
  onDontKnow: () => void;
  onRevealFlip: () => void;
  onGradeFlip: (outcome: StudyCardOutcome) => void;
  onToggleOverride: () => void;
  onNextCard: () => void;
  onAddSynonym?: () => void;
  onAddUserSynonym: (synonym: string) => Promise<void>;
  onRemoveUserSynonym: (synonym: string, index: number) => Promise<void>;
  onSaveUserMnemonic: (nextValue: RichDoc | null) => Promise<void>;
}

function buildKanjiHref(entryId: string, deckId?: string | null): string {
  const base = `/lexicon/kanji/${encodeURIComponent(entryId)}`;
  return deckId ? `${base}?deck=${encodeURIComponent(deckId)}` : base;
}

function stringArraysEqual(a: readonly string[], b: readonly string[]): boolean {
  return a.length === b.length && a.every((val, idx) => val === b[idx]);
}

function resolveUniquePosLabels(
  codes: readonly string[],
  translatePos: (key: string) => string,
): string[] {
  const seen = new Set<string>();
  const labels: string[] = [];
  for (const code of codes) {
    const resolved = getVocabPOSCodeI18nKey(code);
    if (!resolved) {
      continue;
    }
    const label = translatePos(resolved.key);
    if (!seen.has(label)) {
      seen.add(label);
      labels.push(label);
    }
  }
  return labels;
}

/**
 * Unified Variant D Vocabulary card (Front + Back) with stationary Aizome cap,
 * borderless top-right prompt cue, in-place `<ruby>` reveal (zero duplicate readings),
 * zero `Active:` echoes, and seal-less Constituent Kanji reference chips.
 */
export function StudyVocabCard({
  card,
  phase,
  modality,
  settings,
  sourceCollectionId,
  disableReferenceLinks = false,
  retryMissed,
  submitting,
  singleValue,
  slotValues,
  chipEntries,
  chipDraft,
  guard,
  autoFocus = true,
  evaluation,
  settledOutcome,
  overridden,
  synonymCandidate,
  synonymAdded,
  addingSynonym,
  savingUserOverlay,
  onSingleValueChange,
  onSlotValueChange,
  onChipDraftChange,
  onAddChipEntry,
  onRemoveChipEntry,
  onSubmitTyped,
  onDontKnow,
  onRevealFlip,
  onGradeFlip,
  onToggleOverride,
  onNextCard,
  onAddSynonym,
  onAddUserSynonym,
  onRemoveUserSynonym,
  onSaveUserMnemonic,
}: StudyVocabCardProps) {
  const { t } = useTranslation(["study", "lexicon", "common"]);
  const isRevealed = phase === "revealed";
  const isMeaning = card.cardType === "vocab_meaning";
  const { payload } = card;
  const deckId = card.sourceCollectionId ?? sourceCollectionId ?? undefined;

  const cueLabel = isMeaning
    ? t("cards.meaning_placeholder", { ns: "study" })
    : t("cards.reading_type.vocab", { ns: "study" });

  // Deduplicated quiet POS chips shown in the stationary cap on Back only
  const translatePos = (key: string) => t(key, { ns: "lexicon", defaultValue: key });
  const capPosLabels = resolveUniquePosLabels(
    payload.senses.flatMap((sense) => sense.pos),
    translatePos,
  ).slice(0, 4);

  // Alternate non-primary readings shown ONLY when 2+ active readings exist
  const alternateReadings =
    card.cardType === "vocab_reading" && card.payload.readings.length > 1
      ? card.payload.readings
          .map((item) => item.reading.trim())
          .filter((text) => Boolean(text) && text !== payload.primaryReading.trim())
      : [];

  // Only show Deck synonyms that aren't already present in numbered Senses or base meanings
  const deckSynonyms: string[] = [];
  if (card.cardType === "vocab_meaning" && payload.senses.length > 0) {
    const existingNorms = new Set<string>();
    for (const sense of payload.senses) {
      for (const gloss of sense.glosses) {
        const norm = normalizeMeaning(gloss);
        if (norm) {
          existingNorms.add(norm);
        }
      }
    }
    for (const m of card.payload.meanings) {
      if (m.source === "base") {
        const norm = normalizeMeaning(m.text);
        if (norm) {
          existingNorms.add(norm);
        }
      }
    }
    const seenDeck = new Set<string>();
    for (const m of card.payload.meanings) {
      if (m.source !== "collection") {
        continue;
      }
      const norm = normalizeMeaning(m.text);
      if (!norm || existingNorms.has(norm) || seenDeck.has(norm)) {
        continue;
      }
      seenDeck.add(norm);
      deckSynonyms.push(m.text.trim());
    }
  }

  const mnemonic = fromApiRichDoc(
    isMeaning ? card.payload.meaningMnemonic : card.payload.readingMnemonic,
  );
  const mnemonicLocale = isMeaning
    ? card.payload.meaningMnemonicLocale
    : card.payload.readingMnemonicLocale;
  const mnemonicSource = isMeaning
    ? card.payload.meaningMnemonicSource
    : card.payload.readingMnemonicSource;
  const userMnemonic = fromApiRichDoc(
    isMeaning ? card.payload.userMeaningMnemonic : card.payload.userReadingMnemonic,
  );
  const deckNoteDoc = fromApiRichDoc(payload.deckNote);
  const hasDeckNote = !isEmptyRichDoc(deckNoteDoc);

  const showWrongEscape =
    isRevealed && modality === "typed" && settledOutcome !== null && settledOutcome !== "correct";
  const fallbackMeaningsText =
    card.cardType === "vocab_meaning"
      ? card.payload.meanings.map((m) => m.text).join("; ")
      : card.payload.meanings.join("; ");
  const showSensesSection =
    payload.senses.length > 0 || fallbackMeaningsText.length > 0 || isMeaning;

  return (
    <article className="study-card" data-entity="vocab" data-phase={phase}>
      <header className="study-cap">
        <EntityStamp kind="vocab" size="hero" decorative className="study-cap-hanko" />
        <span className="study-cap-cue">{cueLabel}</span>

        <div className="study-cap-hero">
          <StudyFuriganaText
            segments={payload.furiganaSegments}
            displayForm={payload.displayForm}
            revealed={isRevealed}
          />
        </div>

        <div className="study-cap-meta">
          {isRevealed &&
            capPosLabels.map((label) => (
              <span key={label} className="study-cap-chip">
                {label}
              </span>
            ))}
          {isRevealed && alternateReadings.length > 0 && (
            <p className="study-cap-alt-readings" lang="ja">
              {alternateReadings.join(" · ")}
            </p>
          )}
        </div>
      </header>

      {!isRevealed ? (
        <div className="study-front-body">
          <StudyAnswerInput
            card={card}
            modality={modality}
            settings={settings}
            singleValue={singleValue}
            slotValues={slotValues}
            chipEntries={chipEntries}
            chipDraft={chipDraft}
            guard={guard}
            autoFocus={autoFocus}
            onSingleValueChange={onSingleValueChange}
            onSlotValueChange={onSlotValueChange}
            onChipDraftChange={onChipDraftChange}
            onAddChipEntry={onAddChipEntry}
            onRemoveChipEntry={onRemoveChipEntry}
            onSubmitTyped={onSubmitTyped}
            onDontKnow={onDontKnow}
            onRevealFlip={onRevealFlip}
          />
        </div>
      ) : (
        <>
          <StudyVerdictBand
            modality={modality}
            isKana={!isMeaning}
            evaluation={evaluation}
            settledOutcome={settledOutcome}
            overridden={overridden}
            retryMissed={retryMissed}
            submitting={submitting}
            onGradeFlip={onGradeFlip}
            onToggleOverride={onToggleOverride}
            onNextCard={onNextCard}
          />

          <div className="study-desk">
            <StudyEscapeControls
              visible={showWrongEscape}
              overridden={overridden}
              synonymCandidate={synonymCandidate}
              synonymAdded={synonymAdded}
              addingSynonym={addingSynonym}
              submitting={submitting}
              onToggleOverride={onToggleOverride}
              onAddSynonym={onAddSynonym}
            />

            <div className="study-desk-grid">
              <div className="study-desk-col">
                {showSensesSection && (
                  <section className="study-ref-section">
                    <h2 className="study-ref-label">{t("cards.senses", { ns: "study" })}</h2>
                    {payload.senses.length > 0 ? (
                      <ol className="study-senses-list">
                        {payload.senses.map((sense, idx) => {
                          const posLabels = resolveUniquePosLabels(sense.pos, translatePos);
                          const hideDuplicatePos =
                            posLabels.length > 0 &&
                            (payload.senses.length === 1 ||
                              stringArraysEqual(posLabels, capPosLabels));
                          return (
                            <li key={sense.sortOrder} className="study-sense-item">
                              <span className="study-sense-index">{idx + 1}.</span>
                              <div className="study-sense-body">
                                <p className="study-sense-glosses">{sense.glosses.join("; ")}</p>
                                {posLabels.length > 0 && !hideDuplicatePos && (
                                  <div className="study-sense-badges">
                                    {posLabels.map((label) => (
                                      <span key={label} className="study-pos-chip">
                                        {label}
                                      </span>
                                    ))}
                                  </div>
                                )}
                              </div>
                            </li>
                          );
                        })}
                      </ol>
                    ) : fallbackMeaningsText.length > 0 ? (
                      <p className="study-kanji-meaning-text">{fallbackMeaningsText}</p>
                    ) : null}

                    {deckSynonyms.length > 0 && (
                      <p className="study-deck-synonyms">
                        {t("cards.deck_synonyms", { ns: "study" })}: {deckSynonyms.join(", ")}
                      </p>
                    )}

                    {card.cardType === "vocab_meaning" && (
                      <StudyPersonalSynonyms
                        cardId={card.id}
                        synonyms={card.payload.userSynonyms}
                        saving={savingUserOverlay}
                        onAddSynonym={onAddUserSynonym}
                        onRemoveSynonym={onRemoveUserSynonym}
                      />
                    )}
                  </section>
                )}
              </div>

              <div className="study-desk-col">
                {payload.kanji.length > 0 && (
                  <section className="study-ref-section">
                    <h2 className="study-ref-label">
                      {t("cards.constituent_kanji", { ns: "study" })}
                    </h2>
                    <ul className="study-chip-rail">
                      {payload.kanji.map((k) => (
                        <li key={k.entryId}>
                          {disableReferenceLinks ? (
                            <span className="study-ref-chip" data-entity="kanji">
                              <span className="study-ref-chip-glyph" lang="ja">
                                {k.character}
                              </span>
                              <span className="study-ref-chip-name">{k.primaryMeaning}</span>
                            </span>
                          ) : (
                            <a
                              className="study-ref-chip"
                              data-entity="kanji"
                              href={buildKanjiHref(k.entryId, deckId)}
                              target="_blank"
                              rel="noopener noreferrer"
                            >
                              <span className="study-ref-chip-glyph" lang="ja">
                                {k.character}
                              </span>
                              <span className="study-ref-chip-name">{k.primaryMeaning}</span>
                              <span className="visually-hidden">
                                {" "}
                                {t("opens_in_new_tab", { ns: "common" })}
                              </span>
                            </a>
                          )}
                        </li>
                      ))}
                    </ul>
                  </section>
                )}

                <StudyMnemonicSection
                  cardId={card.id}
                  kind={isMeaning ? "meaning" : "reading"}
                  userMnemonic={userMnemonic}
                  referenceMnemonic={mnemonic}
                  referenceSource={mnemonicSource}
                  referenceLocale={mnemonicLocale}
                  activeLocale={payload.activeLocale}
                  saving={savingUserOverlay}
                  onSaveMnemonic={onSaveUserMnemonic}
                />

                {hasDeckNote && (
                  <section className="study-ref-section">
                    <h2 className="study-ref-label">{t("cards.deck_note", { ns: "study" })}</h2>
                    <div className="study-notes-well">
                      <RichTextRenderer
                        doc={deckNoteDoc}
                        compact
                        headingLevelOffset={1}
                        className="study-deck-note-text"
                      />
                    </div>
                  </section>
                )}
              </div>
            </div>
          </div>
        </>
      )}
    </article>
  );
}
