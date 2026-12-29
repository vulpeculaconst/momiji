import type {
  RadicalNamingCardDTO,
  StudyCardOutcome,
  StudyModality,
  StudySessionSettingsDTO,
} from "@momiji/core/api";
import { getPositionIconName } from "@momiji/core/lexicon";
import { fromApiRichDoc } from "@momiji/core/overlays";
import { isEmptyRichDoc, type RichDoc } from "@momiji/core/richtext";
import {
  normalizeMeaning,
  type StudyGradedResult,
  type StudyGuardResult,
} from "@momiji/core/study";
import { usePositionLabel } from "@momiji/react";
import { useTranslation } from "react-i18next";
import { EntityStamp, Icon, RichTextRenderer } from "../../ui";
import { StudyAnswerInput } from "./StudyAnswerInput";
import { StudyMnemonicSection } from "./StudyMnemonicSection";
import { StudyPersonalSynonyms } from "./StudyPersonalSynonyms";
import { StudyEscapeControls, StudyVerdictBand } from "./StudyVerdictBand";

export interface StudyRadicalCardProps {
  card: RadicalNamingCardDTO;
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

/**
 * Unified Variant D Radical Naming card (Front + Back) with stationary Matsu-Ba cap,
 * personal synonym/mnemonic overlays, structural position icons, and originKanji link.
 */
export function StudyRadicalCard({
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
}: StudyRadicalCardProps) {
  const { t } = useTranslation(["study", "lexicon", "common"]);
  const formatPosition = usePositionLabel();
  const isRevealed = phase === "revealed";
  const { payload } = card;
  const deckId = card.sourceCollectionId ?? sourceCollectionId ?? undefined;

  const baseNames: string[] = [];
  const deckSynonyms: string[] = [];
  const baseNorms = new Set<string>();
  for (const m of payload.meanings) {
    if (m.source === "base") {
      const norm = normalizeMeaning(m.text);
      if (norm && !baseNorms.has(norm)) {
        baseNorms.add(norm);
        baseNames.push(m.text.trim());
      }
    }
  }
  if (baseNames.length === 0) {
    const seenAll = new Set<string>();
    for (const m of payload.meanings) {
      const norm = normalizeMeaning(m.text);
      if (!norm || seenAll.has(norm)) {
        continue;
      }
      seenAll.add(norm);
      baseNames.push(m.text.trim());
    }
  } else {
    const seenDeck = new Set<string>();
    for (const m of payload.meanings) {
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

  const trimmedJapaneseName = payload.japaneseName?.trim() ?? "";
  const deckNoteDoc = fromApiRichDoc(payload.deckNote);
  const hasDeckNote = !isEmptyRichDoc(deckNoteDoc);
  const hasPositions = payload.positions.length > 0;
  const originKanji = payload.originKanji ?? null;
  const hasRightPane = hasPositions || originKanji !== null;

  const showWrongEscape =
    isRevealed && modality === "typed" && settledOutcome !== null && settledOutcome !== "correct";

  return (
    <article className="study-card" data-entity="radical" data-phase={phase}>
      <header className="study-cap">
        <EntityStamp kind="radical" size="hero" decorative className="study-cap-hanko" />
        <span className="study-cap-cue">
          {t("cards.radical_name_placeholder", { ns: "study" })}
        </span>

        <div className="study-cap-hero">
          {payload.character.trim() ? (
            <span className="study-kanji-glyph" lang="ja">
              {payload.character}
            </span>
          ) : (
            <Icon
              name="entity-radical-mark"
              className="study-radical-hero-mark"
              label={t("entity.radical", { ns: "common" })}
            />
          )}
        </div>

        <div className="study-cap-meta">
          {isRevealed && !payload.character.trim() && payload.slug.trim() && (
            <span className="study-cap-chip study-cap-chip--mono">{payload.slug.trim()}</span>
          )}
          {isRevealed && payload.strokeCount > 0 && (
            <span className="study-cap-chip">
              {t("counts.strokes", { ns: "lexicon", count: payload.strokeCount })}
            </span>
          )}
          {isRevealed && payload.kangxiNumber !== null && payload.kangxiNumber !== undefined && (
            <span className="study-cap-chip">
              {t("cards.kangxi_number", { ns: "study", number: payload.kangxiNumber })}
            </span>
          )}
          {isRevealed && trimmedJapaneseName && (
            <span className="study-cap-chip" lang="ja">
              <span className="visually-hidden">{t("cards.japanese_name", { ns: "study" })}: </span>
              {trimmedJapaneseName}
            </span>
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
            isKana={false}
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

            <div
              className={
                hasRightPane ? "study-desk-grid" : "study-desk-grid study-desk-grid--single"
              }
            >
              <div className="study-desk-col">
                <section className="study-ref-section">
                  <h2 className="study-ref-label">{t("cards.radical_names", { ns: "study" })}</h2>
                  <p className="study-kanji-meaning-text">{baseNames.join(", ")}</p>
                  {deckSynonyms.length > 0 && (
                    <p className="study-deck-synonyms">
                      {t("cards.deck_synonyms", { ns: "study" })}: {deckSynonyms.join(", ")}
                    </p>
                  )}
                  <StudyPersonalSynonyms
                    cardId={card.id}
                    synonyms={payload.userSynonyms}
                    saving={savingUserOverlay}
                    onAddSynonym={onAddUserSynonym}
                    onRemoveSynonym={onRemoveUserSynonym}
                  />
                </section>

                <StudyMnemonicSection
                  cardId={card.id}
                  kind="meaning"
                  userMnemonic={fromApiRichDoc(payload.userMeaningMnemonic)}
                  referenceMnemonic={fromApiRichDoc(payload.meaningMnemonic)}
                  referenceSource={payload.meaningMnemonicSource}
                  referenceLocale={payload.meaningMnemonicLocale}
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

              {hasRightPane && (
                <div className="study-desk-col">
                  {hasPositions && (
                    <section className="study-ref-section">
                      <h2 className="study-ref-label">
                        {t("cards.radical_positions", { ns: "study" })}
                      </h2>
                      <ul className="study-chip-rail">
                        {payload.positions.map((pos) => {
                          const posIcon = getPositionIconName(pos);
                          return (
                            <li key={pos}>
                              <span className="badge study-position-chip">
                                {posIcon && <Icon name={posIcon} className="icon-sm" />}
                                <span>{formatPosition(pos)}</span>
                              </span>
                            </li>
                          );
                        })}
                      </ul>
                    </section>
                  )}

                  {originKanji && (
                    <section className="study-ref-section">
                      <h2 className="study-ref-label">
                        {t("cards.origin_kanji", { ns: "study" })}
                      </h2>
                      <div className="study-chip-rail">
                        {disableReferenceLinks ? (
                          <span className="study-ref-chip" data-entity="kanji">
                            <span className="study-ref-chip-glyph" lang="ja">
                              {originKanji.character}
                            </span>
                            {originKanji.primaryMeaning && (
                              <>
                                {" "}
                                <span className="study-ref-chip-name">
                                  {originKanji.primaryMeaning}
                                </span>
                              </>
                            )}
                          </span>
                        ) : (
                          <a
                            className="study-ref-chip"
                            data-entity="kanji"
                            href={buildKanjiHref(originKanji.entryId, deckId)}
                            target="_blank"
                            rel="noopener noreferrer"
                          >
                            <span className="study-ref-chip-glyph" lang="ja">
                              {originKanji.character}
                            </span>
                            {originKanji.primaryMeaning && (
                              <>
                                {" "}
                                <span className="study-ref-chip-name">
                                  {originKanji.primaryMeaning}
                                </span>
                              </>
                            )}{" "}
                            <span className="visually-hidden">
                              {t("opens_in_new_tab", { ns: "common" })}
                            </span>
                          </a>
                        )}
                      </div>
                    </section>
                  )}
                </div>
              )}
            </div>
          </div>
        </>
      )}
    </article>
  );
}
