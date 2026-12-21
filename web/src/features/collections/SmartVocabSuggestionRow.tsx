import type { VocabSuggestionDTO } from "@momiji/core/api";
import { partitionMissingKanji } from "@momiji/core/collections";
import { formatVocabListPOS } from "@momiji/core/lexicon";
import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { Button, EntitySpecimen, Icon } from "../../ui";

export interface SmartVocabSuggestionRowProps {
  suggestion: VocabSuggestionDTO;
  parentKanjiChar: string;
  kanjiCharById: ReadonlyMap<string, string>;
  includeUsuallyKana: boolean;
  showWarning: boolean;
  busy?: boolean;
  onAddClick: (suggestion: VocabSuggestionDTO) => void;
  onConfirmAddWithKanji: (suggestion: VocabSuggestionDTO) => void;
  onConfirmAddOnly: (suggestion: VocabSuggestionDTO) => void;
  onCancelWarning: () => void;
}

/**
 * Single suggestion row inside the Smart Vocab Picker. Shows `#freq`, plain reading
 * (suppressed on kana-only words), coarse POS, missing-kanji badges, and an inline
 * `role="alert"` confirmation box when adding a word with unintroduced kanji.
 */
export function SmartVocabSuggestionRow({
  suggestion,
  parentKanjiChar,
  kanjiCharById,
  includeUsuallyKana,
  showWarning,
  busy = false,
  onAddClick,
  onConfirmAddWithKanji,
  onConfirmAddOnly,
  onCancelWarning,
}: SmartVocabSuggestionRowProps) {
  const { t } = useTranslation(["collections", "lexicon"]);

  const displayReading =
    suggestion.primaryReading && suggestion.primaryReading !== suggestion.displayForm
      ? suggestion.primaryReading
      : "";
  const gloss = suggestion.glosses.filter(Boolean).join("; ") || suggestion.displayForm;
  const posCategories = formatVocabListPOS(suggestion.pos, 2);
  const { externalLearned, trulyUnlearned } = partitionMissingKanji(suggestion.missingKanji);
  const allMissingLiterals = suggestion.missingKanji.map((k) => k.literal).join("、");
  const allMissingJoin = suggestion.missingKanji.map((k) => k.literal).join(", ");

  const attachedParentChar = suggestion.attachedUnderKanjiId
    ? (kanjiCharById.get(suggestion.attachedUnderKanjiId) ?? parentKanjiChar)
    : null;

  let actionControl: ReactNode;
  if (suggestion.alreadyInDeck) {
    actionControl = (
      <span className="chip badge-success">
        <Icon name="check" className="icon-sm" />
        <span>
          {attachedParentChar
            ? t("collections:vocab_picker.under_kanji", { kanji: attachedParentChar })
            : t("collections:vocab_picker.in_deck")}
        </span>
      </span>
    );
  } else if (suggestion.coveredByEarlier) {
    actionControl = (
      <span className="chip">
        {t("collections:vocab_picker.covered_in", { title: suggestion.coveredByEarlier.title })}
      </span>
    );
  } else {
    actionControl = (
      <Button
        variant="secondary"
        size="sm"
        leadingIcon="plus"
        disabled={busy}
        onClick={() => onAddClick(suggestion)}
      >
        {t("collections:vocab_picker.add_action")}
      </Button>
    );
  }

  return (
    <li
      className={showWarning ? "deck-picker-row--warning" : "deck-picker-row"}
      data-entity="vocab"
    >
      <div className="deck-picker-row-top">
        <div className="deck-picker-row-main">
          <EntitySpecimen kind="vocab" character={suggestion.displayForm} size="sm" compact />
          <div className="deck-row-text">
            <div className="deck-row-title-line">
              <strong className="deck-row-title">{gloss}</strong>
              {suggestion.frequencyRank !== null && suggestion.frequencyRank !== undefined && (
                <span className="deck-counts">
                  {t("collections:vocab_picker.freq_rank", { rank: suggestion.frequencyRank })}
                </span>
              )}
            </div>
            <div className="deck-row-sub">
              {displayReading && (
                <>
                  <span className="deck-vocab-reading-plain" lang="ja">
                    {displayReading}
                  </span>
                  {posCategories.length > 0 && <span aria-hidden="true">·</span>}
                </>
              )}
              {posCategories.map((cat) => (
                <span key={cat}>{t(`lexicon:vocab.pos_category.${cat}`)}</span>
              ))}
              {includeUsuallyKana && suggestion.usuallyKana && (
                <span className="chip">{t("collections:vocab_picker.usually_kana_badge")}</span>
              )}
              {externalLearned.length > 0 && (
                <span className="chip">
                  {t("collections:vocab_picker.learned_outside_deck", {
                    kanji: externalLearned.map((k) => k.literal).join(", "),
                  })}
                </span>
              )}
              {trulyUnlearned.length > 0 && (
                <span className="chip badge-danger">
                  {t("collections:vocab_picker.missing_kanji_chip", {
                    kanji: trulyUnlearned.map((k) => k.literal).join(", "),
                  })}
                </span>
              )}
            </div>
          </div>
        </div>
        <div className="deck-picker-row-actions">{actionControl}</div>
      </div>

      {showWarning && suggestion.missingKanji.length > 0 && (
        <div className="deck-picker-warning-box" role="alert">
          <div className="deck-picker-warning-head">
            <Icon name="alert" className="icon-sm" />
            <span>
              {trulyUnlearned.length === 0
                ? t("collections:vocab_picker.warn_external_learned", {
                    kanji: externalLearned.map((k) => k.literal).join("、"),
                  })
                : t("collections:vocab_picker.warn_missing_kanji", {
                    kanji: allMissingLiterals,
                  })}
            </span>
          </div>
          <div className="deck-picker-warning-actions">
            <Button
              variant="primary"
              size="sm"
              disabled={busy}
              onClick={() => onConfirmAddWithKanji(suggestion)}
            >
              {t("collections:vocab_picker.add_word_and_kanji", { kanji: allMissingJoin })}
            </Button>
            <Button
              variant="secondary"
              size="sm"
              disabled={busy}
              onClick={() => onConfirmAddOnly(suggestion)}
            >
              {t("collections:vocab_picker.add_word_only")}
            </Button>
            <Button variant="ghost" size="sm" disabled={busy} onClick={onCancelWarning}>
              {t("collections:vocab_picker.cancel")}
            </Button>
          </div>
        </div>
      )}
    </li>
  );
}
