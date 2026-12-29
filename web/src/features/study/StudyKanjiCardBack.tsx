import type {
  KanjiMeaningCardDTO,
  KanjiReadingCardDTO,
  StudyCardOutcome,
  StudyModality,
  StudySessionSettingsDTO,
} from "@momiji/core/api";
import { formatReadingDisplay } from "@momiji/core/lexicon";
import { fromApiRichDoc } from "@momiji/core/overlays";
import { isEmptyRichDoc, type RichDoc } from "@momiji/core/richtext";
import {
  normalizeMeaning,
  type StudyGradedResult,
  type StudyGuardResult,
} from "@momiji/core/study";
import { useTranslation } from "react-i18next";
import { EntityStamp, Icon, RichTextRenderer } from "../../ui";
import { StudyAnswerInput } from "./StudyAnswerInput";
import { StudyMnemonicSection } from "./StudyMnemonicSection";
import { StudyPersonalSynonyms } from "./StudyPersonalSynonyms";
import { StudyEscapeControls, StudyVerdictBand } from "./StudyVerdictBand";

export type KanjiStudyCardDTO = KanjiMeaningCardDTO | KanjiReadingCardDTO;

export interface StudyKanjiCardBackProps {
  card: KanjiStudyCardDTO;
  modality: StudyModality;
  sourceCollectionId?: string | null;
  disableReferenceLinks?: boolean;
  retryMissed: boolean;
  submitting: boolean;
  evaluation: StudyGradedResult | null;
  settledOutcome: StudyCardOutcome | null;
  overridden: boolean;
  synonymCandidate: string | null;
  synonymAdded: boolean;
  addingSynonym: boolean;
  savingUserOverlay: boolean;
  onGradeFlip: (outcome: StudyCardOutcome) => void;
  onToggleOverride: () => void;
  onNextCard: () => void;
  onAddSynonym?: () => void;
  onAddUserSynonym: (synonym: string) => Promise<void>;
  onRemoveUserSynonym: (synonym: string, index: number) => Promise<void>;
  onSaveUserMnemonic: (nextValue: RichDoc | null) => Promise<void>;
}

export interface StudyKanjiCardProps extends StudyKanjiCardBackProps {
  phase: "front" | "revealed";
  settings: StudySessionSettingsDTO;
  singleValue: string;
  slotValues: readonly string[];
  chipEntries: readonly string[];
  chipDraft: string;
  guard: StudyGuardResult["guard"] | null;
  autoFocus?: boolean;
  onSingleValueChange: (value: string) => void;
  onSlotValueChange: (index: number, value: string) => void;
  onChipDraftChange: (value: string) => void;
  onAddChipEntry: () => boolean;
  onRemoveChipEntry: (index: number) => void;
  onSubmitTyped: () => void;
  onDontKnow: () => void;
  onRevealFlip: () => void;
}

function buildComponentHref(
  kind: "radical" | "kanji",
  componentId: string,
  deckId?: string | null,
): string {
  const segment = kind === "radical" ? "radicals" : "kanji";
  const base = `/lexicon/${segment}/${encodeURIComponent(componentId)}`;
  return deckId ? `${base}?deck=${encodeURIComponent(deckId)}` : base;
}

function getKanjiCueLabel(card: KanjiStudyCardDTO, meaningLabel: string): string {
  if (card.cardType === "kanji_meaning") {
    return meaningLabel;
  }
  switch (card.payload.readingType) {
    case "on":
      return "On'yomi";
    case "kun":
      return "Kun'yomi";
    case "nanori":
      return "Nanori";
  }
}

function KanjiCapHeader({ card, revealed }: { card: KanjiStudyCardDTO; revealed: boolean }) {
  const { t } = useTranslation(["study", "lexicon"]);
  const cueLabel = getKanjiCueLabel(card, t("cards.meaning_placeholder", { ns: "study" }));

  const metaChips: string[] = [];
  if (revealed && card.cardType === "kanji_meaning") {
    const { jlptLevel, joyoGrade, strokeCount } = card.payload;
    if (jlptLevel) {
      metaChips.push(t("jlpt.short", { ns: "lexicon", level: jlptLevel }));
    }
    if (joyoGrade) {
      const gradeKey = `grade.g${String(joyoGrade)}`;
      metaChips.push(t(gradeKey, { ns: "lexicon", defaultValue: `G${String(joyoGrade)}` }));
    }
    if (strokeCount > 0) {
      metaChips.push(t("counts.strokes", { ns: "lexicon", count: strokeCount }));
    }
  }

  return (
    <header className="study-cap">
      <EntityStamp kind="kanji" size="hero" decorative className="study-cap-hanko" />
      <span className="study-cap-cue">{cueLabel}</span>

      <div className="study-cap-hero">
        <span className="study-kanji-glyph" lang="ja">
          {card.payload.character}
        </span>
      </div>

      <div className="study-cap-meta">
        {metaChips.map((chip) => (
          <span key={chip} className="study-cap-chip">
            {chip}
          </span>
        ))}
      </div>
    </header>
  );
}

/**
 * Renders the Kanji card Back verdict band and 2-column reference desk:
 * active meanings or active readings (listed once with `·` separators),
 * seal-less component chips (only phonetic components display `rikusho-phonetic`),
 * and recessed mnemonic / deck-note well.
 */
export function StudyKanjiCardBack({
  card,
  modality,
  sourceCollectionId,
  disableReferenceLinks = false,
  retryMissed,
  submitting,
  evaluation,
  settledOutcome,
  overridden,
  synonymCandidate,
  synonymAdded,
  addingSynonym,
  savingUserOverlay,
  onGradeFlip,
  onToggleOverride,
  onNextCard,
  onAddSynonym,
  onAddUserSynonym,
  onRemoveUserSynonym,
  onSaveUserMnemonic,
}: StudyKanjiCardBackProps) {
  const { t } = useTranslation(["study", "common"]);
  const isMeaning = card.cardType === "kanji_meaning";
  const { payload } = card;
  const deckId = card.sourceCollectionId ?? sourceCollectionId ?? undefined;

  const baseMeanings: string[] = [];
  const deckSynonyms: string[] = [];
  if (card.cardType === "kanji_meaning") {
    const baseNorms = new Set<string>();
    for (const m of card.payload.meanings) {
      const norm = normalizeMeaning(m.text);
      if (m.source === "base") {
        if (norm && !baseNorms.has(norm)) {
          baseNorms.add(norm);
          baseMeanings.push(m.text.trim());
        }
      }
    }
    if (baseMeanings.length === 0) {
      const seenAll = new Set<string>();
      for (const m of card.payload.meanings) {
        const norm = normalizeMeaning(m.text);
        if (!norm || seenAll.has(norm)) {
          continue;
        }
        seenAll.add(norm);
        baseMeanings.push(m.text.trim());
      }
    } else {
      const seenDeck = new Set<string>();
      for (const m of card.payload.meanings) {
        if (m.source !== "collection") {
          continue;
        }
        const norm = normalizeMeaning(m.text);
        if (!norm || baseNorms.has(norm) || seenDeck.has(norm)) {
          continue;
        }
        seenDeck.add(norm);
        deckSynonyms.push(m.text.trim());
      }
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
    modality === "typed" && settledOutcome !== null && settledOutcome !== "correct";

  return (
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
            {card.cardType === "kanji_meaning" ? (
              <section className="study-ref-section">
                <h2 className="study-ref-label">{t("cards.active_meanings", { ns: "study" })}</h2>
                <p className="study-kanji-meaning-text">{baseMeanings.join(", ")}</p>
                {deckSynonyms.length > 0 && (
                  <p className="study-deck-synonyms">
                    {t("cards.deck_synonyms", { ns: "study" })}: {deckSynonyms.join(", ")}
                  </p>
                )}
                <StudyPersonalSynonyms
                  cardId={card.id}
                  synonyms={card.payload.userSynonyms}
                  saving={savingUserOverlay}
                  onAddSynonym={onAddUserSynonym}
                  onRemoveSynonym={onRemoveUserSynonym}
                />
              </section>
            ) : (
              <section className="study-ref-section">
                <h2 className="study-ref-label">{t("cards.active_readings", { ns: "study" })}</h2>
                <p className="study-kanji-readings-line" lang="ja">
                  {card.payload.readings.map((item, idx) => (
                    <span key={`${item.reading}-${item.okurigana}-${String(idx)}`}>
                      {idx > 0 && (
                        <span className="study-kanji-reading-sep" aria-hidden="true">
                          ·
                        </span>
                      )}
                      {formatReadingDisplay(item)}
                    </span>
                  ))}
                </p>
                {card.payload.meanings.length > 0 && (
                  <p className="study-kanji-meanings-sub">{card.payload.meanings.join(", ")}</p>
                )}
              </section>
            )}
          </div>

          <div className="study-desk-col">
            {payload.components.length > 0 && (
              <section className="study-ref-section">
                <h2 className="study-ref-label">{t("cards.components", { ns: "study" })}</h2>
                <ul className="study-chip-rail">
                  {payload.components.map((comp) => {
                    const isPhonetic = comp.role === "phonetic";
                    const chipClassName = isPhonetic
                      ? "study-ref-chip study-ref-chip--phonetic"
                      : "study-ref-chip";
                    const chipContent = (
                      <>
                        {isPhonetic && (
                          <>
                            <Icon
                              name="rikusho-phonetic"
                              className="icon-sm"
                              label={t("cards.phonetic_source", { ns: "study" })}
                            />{" "}
                          </>
                        )}
                        {comp.character ? (
                          <span className="study-ref-chip-glyph" lang="ja">
                            {comp.character}
                          </span>
                        ) : comp.kind === "radical" ? (
                          <Icon name="entity-radical-mark" className="study-ref-chip-mark" />
                        ) : null}{" "}
                        <span className="study-ref-chip-name">{comp.displayName}</span>
                      </>
                    );
                    return (
                      <li key={`${comp.kind}-${comp.componentId}-${String(comp.sortOrder)}`}>
                        {disableReferenceLinks ? (
                          <span className={chipClassName} data-entity={comp.kind}>
                            {chipContent}
                          </span>
                        ) : (
                          <a
                            className={chipClassName}
                            data-entity={comp.kind}
                            href={buildComponentHref(comp.kind, comp.componentId, deckId)}
                            target="_blank"
                            rel="noopener noreferrer"
                          >
                            {chipContent}{" "}
                            <span className="visually-hidden">
                              {t("opens_in_new_tab", { ns: "common" })}
                            </span>
                          </a>
                        )}
                      </li>
                    );
                  })}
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
  );
}

/**
 * Unified Variant D Kanji card (Front + Back) with stationary Kaki cap
 * and borderless top-right prompt cue (`Meaning`, `On'yomi`, `Kun'yomi`, `Nanori`).
 */
export function StudyKanjiCard({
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
}: StudyKanjiCardProps) {
  const isRevealed = phase === "revealed";

  return (
    <article className="study-card" data-entity="kanji" data-phase={phase}>
      <KanjiCapHeader card={card} revealed={isRevealed} />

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
        <StudyKanjiCardBack
          card={card}
          modality={modality}
          sourceCollectionId={sourceCollectionId}
          disableReferenceLinks={disableReferenceLinks}
          retryMissed={retryMissed}
          submitting={submitting}
          evaluation={evaluation}
          settledOutcome={settledOutcome}
          overridden={overridden}
          synonymCandidate={synonymCandidate}
          synonymAdded={synonymAdded}
          addingSynonym={addingSynonym}
          savingUserOverlay={savingUserOverlay}
          onGradeFlip={onGradeFlip}
          onToggleOverride={onToggleOverride}
          onNextCard={onNextCard}
          onAddSynonym={onAddSynonym}
          onAddUserSynonym={onAddUserSynonym}
          onRemoveUserSynonym={onRemoveUserSynonym}
          onSaveUserMnemonic={onSaveUserMnemonic}
        />
      )}
    </article>
  );
}
