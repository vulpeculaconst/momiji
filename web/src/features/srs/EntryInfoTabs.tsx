import "./srs.css";
import type { SRSLessonEntryIntroDTO } from "@momiji/core/api";
import { formatReadingDisplay, getPositionIconName } from "@momiji/core/lexicon";
import { fromApiRichDoc } from "@momiji/core/overlays";
import { isEmptyRichDoc } from "@momiji/core/richtext";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import { type EntryInfoTabId, getIntroTabs } from "@momiji/core/srs";
import { usePositionLabel } from "@momiji/react";
import { type KeyboardEvent as ReactKeyboardEvent, useId, useRef } from "react";
import { useTranslation } from "react-i18next";
import { Button, Icon, RichTextRenderer } from "../../ui";
import { StrokeOrderDiagram } from "../lexicon/StrokeOrderDiagram";
import { StudyFuriganaText } from "../study/StudyFuriganaText";
import { GuidedStrokeTrace } from "./GuidedStrokeTrace";

export type EntryInfoEntry = Pick<SRSLessonEntryIntroDTO, "entryKind" | "payload" | "targetFacets">;

export interface EntryInfoTabsProps {
  entry: EntryInfoEntry;
  mode: "intro" | "review";
  activeTabId: EntryInfoTabId;
  onTabChange: (tabId: EntryInfoTabId) => void;
  newTabIds?: ReadonlySet<EntryInfoTabId>;
  hideRubyLead?: boolean;
  snapAcceptedStrokes?: boolean;
  reviewPracticeStrokes?: boolean;
  onToggleReviewPracticeStrokes?: (next: boolean) => void;
  idBase?: string;
}

/**
 * Shared facet-aware entry detail tabs reused across Lesson Intro and Review Back:
 * - Radical: calm single-sheet layout with neutral `.study-position-chip` icons
 * - Kanji: `Meaning | Reading | Strokes` + optional `Vocab` (only when attached vocab exist)
 * - Vocab: `Meaning | Reading` (omits duplicate `<ruby>` lead when `hideRubyLead` is true)
 * - Renders `deck_note` once in a quiet tonal well below the active tab panel.
 */
export function EntryInfoTabs({
  entry,
  mode,
  activeTabId,
  onTabChange,
  newTabIds,
  hideRubyLead = false,
  snapAcceptedStrokes = true,
  reviewPracticeStrokes = false,
  onToggleReviewPracticeStrokes,
  idBase,
}: EntryInfoTabsProps) {
  const { t } = useTranslation("srs");
  const formatPosition = usePositionLabel();
  const generatedId = useId();
  const baseId = idBase ?? generatedId;
  const tabRefs = useRef(new Map<number, HTMLButtonElement>());

  const allTabs = getIntroTabs({
    position: 0,
    entryId: "",
    originLocale: "en",
    entryKind: entry.entryKind,
    payload: entry.payload,
    targetFacets: entry.targetFacets,
  });

  const tabs =
    mode === "review"
      ? allTabs.filter((tab) => {
          const { payload } = entry;
          if (tab.id === "meaning") {
            const hasMeaningMnemonic =
              !isEmptyRichDoc(fromApiRichDoc(payload.meaningMnemonic)) ||
              !isEmptyRichDoc(fromApiRichDoc(payload.userMeaningMnemonic));
            if (payload.entryKind === "kanji") {
              return (
                payload.meanings.length > 0 || payload.components.length > 0 || hasMeaningMnemonic
              );
            }
            if (payload.entryKind === "vocab") {
              return payload.meanings.length > 0 || payload.kanji.length > 0 || hasMeaningMnemonic;
            }
            return true;
          }
          if (tab.id === "reading" && payload.entryKind === "kanji") {
            const hasReadingMnemonic =
              !isEmptyRichDoc(fromApiRichDoc(payload.readingMnemonic)) ||
              !isEmptyRichDoc(fromApiRichDoc(payload.userReadingMnemonic));
            return payload.readings.length > 0 || hasReadingMnemonic;
          }
          if (tab.id === "reading" && payload.entryKind === "vocab") {
            const hasReadingMnemonic =
              !isEmptyRichDoc(fromApiRichDoc(payload.readingMnemonic)) ||
              !isEmptyRichDoc(fromApiRichDoc(payload.userReadingMnemonic));
            return (
              payload.readings.length > 0 ||
              payload.kanjiReadingHints.length > 0 ||
              !hideRubyLead ||
              hasReadingMnemonic
            );
          }
          return true;
        })
      : allTabs;

  const visibleTabs = tabs.length > 0 ? tabs : allTabs;

  const resolvedTabId = visibleTabs.some((tab) => tab.id === activeTabId)
    ? activeTabId
    : (visibleTabs[0]?.id ?? "meaning");

  const getTabLabel = (tabId: EntryInfoTabId): string => {
    if (entry.entryKind === "radical") {
      return t("intro.tab_name_meaning");
    }
    return t(`intro.tab_${tabId}`);
  };

  const handleTabKeyDown = (index: number, event: ReactKeyboardEvent<HTMLButtonElement>) => {
    if (isImeComposingEvent(event.nativeEvent) || event.defaultPrevented) {
      return;
    }
    let nextIndex = -1;
    switch (event.key) {
      case "ArrowRight":
        nextIndex = (index + 1) % visibleTabs.length;
        break;
      case "ArrowLeft":
        nextIndex = (index - 1 + visibleTabs.length) % visibleTabs.length;
        break;
      case "Home":
        nextIndex = 0;
        break;
      case "End":
        nextIndex = visibleTabs.length - 1;
        break;
      default:
        return;
    }
    event.preventDefault();
    const target = visibleTabs[nextIndex];
    if (!target) {
      return;
    }
    tabRefs.current.get(nextIndex)?.focus();
    if (target.id !== resolvedTabId) {
      onTabChange(target.id);
    }
  };

  const renderMeaningPanel = () => {
    const { payload } = entry;
    const primary = payload.meanings.find((m) => m.isPrimary) ?? payload.meanings[0];
    const others = payload.meanings
      .filter((m) => m !== primary)
      .map((m) => m.text.trim())
      .filter(Boolean);
    const meaningMnemonicDoc = fromApiRichDoc(payload.meaningMnemonic);
    const userMeaningMnemonicDoc = fromApiRichDoc(payload.userMeaningMnemonic);

    return (
      <div className="srs-tabpanel-inner">
        {payload.entryKind === "radical" &&
          (payload.positions.length > 0 || payload.japaneseName || payload.originKanji) && (
            <div className="srs-radical-facts">
              {payload.positions.map((pos) => {
                const posIcon = getPositionIconName(pos);
                return (
                  <span key={pos} className="badge study-position-chip">
                    {posIcon && <Icon name={posIcon} className="srs-pos-icon" />}
                    <span>{formatPosition(pos)}</span>
                  </span>
                );
              })}
              {payload.japaneseName && (
                <span className="srs-fact-pair">
                  <span>{t("intro.japanese_name")}</span>
                  <strong lang="ja">{payload.japaneseName}</strong>
                </span>
              )}
              {payload.originKanji && (
                <span className="srs-fact-pair">
                  <span>{t("intro.origin_kanji")}</span>
                  <strong lang="ja">{payload.originKanji.character}</strong>
                </span>
              )}
            </div>
          )}

        <div>
          {primary && <h3 className="srs-meaning-primary">{primary.text}</h3>}
          {others.length > 0 && (
            <p className="srs-meaning-secondary">
              {t("intro.also", { meanings: others.join(", ") })}
            </p>
          )}
        </div>

        {payload.entryKind === "kanji" && payload.components.length > 0 && (
          <div className="srs-comp-row">
            {payload.components.map((comp) => {
              const compIcon = comp.position ? getPositionIconName(comp.position) : undefined;
              return (
                <span
                  key={`${comp.kind}-${comp.componentId}-${String(comp.sortOrder)}`}
                  className="srs-comp-chip"
                  data-entity={comp.kind}
                >
                  {comp.character && (
                    <span className="srs-comp-char" lang="ja">
                      {comp.character}
                    </span>
                  )}
                  <span>{comp.displayName}</span>
                  {compIcon && <Icon name={compIcon} className="srs-comp-pos" />}
                </span>
              );
            })}
          </div>
        )}

        {payload.entryKind === "vocab" && payload.kanji.length > 0 && (
          <div className="srs-comp-row">
            {payload.kanji.map((k) => (
              <span key={k.entryId} className="srs-comp-chip" data-entity="kanji">
                <span className="srs-comp-char" lang="ja">
                  {k.character}
                </span>
                <span>{k.primaryMeaning}</span>
              </span>
            ))}
          </div>
        )}

        {!isEmptyRichDoc(meaningMnemonicDoc) && (
          <RichTextRenderer doc={meaningMnemonicDoc} headingLevelOffset={2} className="prose" />
        )}
        {!isEmptyRichDoc(userMeaningMnemonicDoc) && (
          <RichTextRenderer doc={userMeaningMnemonicDoc} headingLevelOffset={2} className="prose" />
        )}
      </div>
    );
  };

  const renderReadingPanel = () => {
    const { payload } = entry;
    if (payload.entryKind === "radical") {
      return null;
    }
    const readingMnemonicDoc = fromApiRichDoc(payload.readingMnemonic);
    const userReadingMnemonicDoc = fromApiRichDoc(payload.userReadingMnemonic);

    return (
      <div className="srs-tabpanel-inner">
        {payload.entryKind === "kanji" ? (
          <div className="srs-reading-values" lang="ja">
            {payload.readings.map((r, idx) => (
              <span
                key={`${r.reading}-${r.okurigana}-${String(idx)}`}
                className="srs-reading-pill"
                data-primary={r.isPrimary ? "true" : "false"}
              >
                {formatReadingDisplay(r)}
              </span>
            ))}
          </div>
        ) : (
          <>
            {!hideRubyLead && (
              <div className="srs-ruby-lead">
                <StudyFuriganaText
                  segments={payload.furiganaSegments}
                  displayForm={payload.displayForm}
                  revealed
                />
              </div>
            )}
            {payload.kanjiReadingHints.length > 0 ? (
              <ul className="srs-hint-list">
                {payload.kanjiReadingHints.map((hint) => (
                  <li
                    key={`${hint.kanjiEntryId}-${String(hint.charIndex)}`}
                    className="srs-hint-row"
                  >
                    <span className="srs-hint-kanji" lang="ja">
                      {hint.kanjiCharacter}
                    </span>
                    <span className="srs-hint-kana" lang="ja">
                      {hint.readingKana}
                    </span>
                    <span
                      className="srs-hint-chip"
                      data-tone={hint.isIrregular ? "warn" : undefined}
                    >
                      {hint.isIrregular
                        ? t("intro.hint_irregular")
                        : hint.reusedFromKanji
                          ? t("intro.hint_reused")
                          : t("intro.hint_new")}
                    </span>
                  </li>
                ))}
              </ul>
            ) : (
              payload.readings.length > 0 && (
                <div className="srs-reading-values" lang="ja">
                  {payload.readings.map((r, idx) => (
                    <span
                      key={`${r.reading}-${r.okurigana}-${String(idx)}`}
                      className="srs-reading-pill"
                      data-primary={r.isPrimary ? "true" : "false"}
                    >
                      {formatReadingDisplay(r)}
                    </span>
                  ))}
                </div>
              )
            )}
          </>
        )}

        {!isEmptyRichDoc(readingMnemonicDoc) && (
          <RichTextRenderer doc={readingMnemonicDoc} headingLevelOffset={2} className="prose" />
        )}
        {!isEmptyRichDoc(userReadingMnemonicDoc) && (
          <RichTextRenderer doc={userReadingMnemonicDoc} headingLevelOffset={2} className="prose" />
        )}
      </div>
    );
  };

  const renderStrokesPanel = () => {
    const { payload } = entry;
    if (payload.entryKind !== "kanji" || payload.strokePaths.length === 0) {
      return null;
    }

    if (mode === "intro" || reviewPracticeStrokes) {
      return (
        <div className="srs-tabpanel-inner">
          <GuidedStrokeTrace
            character={payload.character}
            strokePaths={payload.strokePaths}
            snapAcceptedStrokes={snapAcceptedStrokes}
          />
          {mode === "review" && onToggleReviewPracticeStrokes && (
            <div className="srs-stroke-toggle-row">
              <Button
                variant="ghost"
                size="sm"
                leadingIcon="arrow-left"
                onClick={() => onToggleReviewPracticeStrokes(false)}
              >
                {t("trace.stroke_order")}
              </Button>
            </div>
          )}
        </div>
      );
    }

    return (
      <div className="srs-tabpanel-inner">
        <StrokeOrderDiagram character={payload.character} strokePaths={payload.strokePaths} />
        {onToggleReviewPracticeStrokes && (
          <div className="srs-stroke-toggle-row">
            <Button
              variant="secondary"
              size="sm"
              leadingIcon="pencil"
              onClick={() => onToggleReviewPracticeStrokes(true)}
            >
              {t("trace.practice_strokes")}
            </Button>
          </div>
        )}
      </div>
    );
  };

  const renderVocabPanel = () => {
    const { payload } = entry;
    if (payload.entryKind !== "kanji" || payload.attachedVocab.length === 0) {
      return null;
    }

    return (
      <div className="srs-tabpanel-inner">
        <ul className="srs-attached-list">
          {payload.attachedVocab.map((vocab) => {
            const firstHint = vocab.readings[0];
            return (
              <li key={vocab.entryId} className="srs-attached-row">
                <div className="srs-attached-main">
                  <span className="srs-attached-word" lang="ja">
                    {vocab.displayForm}
                  </span>
                  <span className="srs-attached-reading" lang="ja">
                    {vocab.primaryReading}
                  </span>
                  <span className="srs-muted">{vocab.primaryMeaning}</span>
                </div>
                {firstHint && (
                  <span
                    className="srs-hint-chip"
                    data-tone={firstHint.isIrregular ? "warn" : "neutral"}
                  >
                    {firstHint.isIrregular ? t("intro.hint_irregular") : firstHint.readingKana}
                  </span>
                )}
              </li>
            );
          })}
        </ul>
      </div>
    );
  };

  const renderPanelContent = (tabId: EntryInfoTabId) => {
    switch (tabId) {
      case "meaning":
        return renderMeaningPanel();
      case "reading":
        return renderReadingPanel();
      case "strokes":
        return renderStrokesPanel();
      case "vocab":
        return renderVocabPanel();
    }
  };

  const deckNoteDoc = fromApiRichDoc(entry.payload.deckNote);
  const hasDeckNote = !isEmptyRichDoc(deckNoteDoc);

  return (
    <div className="srs-entry-tabs">
      {visibleTabs.length === 1 ? (
        renderPanelContent(visibleTabs[0]?.id ?? "meaning")
      ) : (
        <>
          <div className="srs-tablist" role="tablist">
            {visibleTabs.map((tab, index) => {
              const isSelected = tab.id === resolvedTabId;
              const isNew = Boolean(newTabIds?.has(tab.id));
              return (
                <button
                  key={tab.id}
                  ref={(node) => {
                    if (node) {
                      tabRefs.current.set(index, node);
                    } else {
                      tabRefs.current.delete(index);
                    }
                  }}
                  type="button"
                  role="tab"
                  id={`${baseId}-tab-${tab.id}`}
                  aria-selected={isSelected}
                  aria-controls={`${baseId}-panel-${tab.id}`}
                  tabIndex={isSelected ? 0 : -1}
                  className="srs-tab"
                  onClick={() => onTabChange(tab.id)}
                  onKeyDown={(event) => handleTabKeyDown(index, event)}
                >
                  <span>{getTabLabel(tab.id)}</span>
                  {isNew && <span className="srs-tab-badge">{t("intro.tab_new")}</span>}
                </button>
              );
            })}
          </div>

          {visibleTabs.map((tab) => {
            const isSelected = tab.id === resolvedTabId;
            return (
              <div
                key={tab.id}
                role="tabpanel"
                id={`${baseId}-panel-${tab.id}`}
                aria-labelledby={`${baseId}-tab-${tab.id}`}
                hidden={!isSelected}
                tabIndex={isSelected ? 0 : undefined}
              >
                {isSelected && renderPanelContent(tab.id)}
              </div>
            );
          })}
        </>
      )}

      {hasDeckNote && (
        <aside className="srs-deck-note" aria-label={t("intro.deck_note")}>
          <span className="srs-deck-note-label">{t("intro.deck_note")}</span>
          <RichTextRenderer doc={deckNoteDoc} headingLevelOffset={2} className="prose" />
        </aside>
      )}
    </div>
  );
}
