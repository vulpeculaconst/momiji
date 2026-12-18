import type { KanjiMeaning } from "@momiji/core/api";
import { splitKanjiMeanings } from "@momiji/core/lexicon";
import { OVERLAY_LIMITS } from "@momiji/core/overlays";
import { useId, useMemo } from "react";
import { useTranslation } from "react-i18next";
import { Button, SegmentedControl, Surface, TokenChipInput } from "../../ui";
import { OverlayLockedBadge } from "./OverlayLockedBadge";
import {
  applyMeaningQuickPreset,
  type EntryOverlayMeaningRule,
  type EntryOverlaySelectionMode,
  type EntryOverlayValue,
  isMeaningSelected,
  normalizeMeaningKey,
  switchMeaningSelectionMode,
  toggleCanonicalMeaningRule,
} from "./overlayEditorMapping";

interface OverlayMeaningsSectionProps {
  canonicalMeanings: readonly KanjiMeaning[];
  locale: string;
  selectionMode: EntryOverlaySelectionMode;
  meaningRules: readonly EntryOverlayMeaningRule[];
  synonyms: readonly string[];
  isLocked: boolean;
  lockedByDeckTitle?: string;
  effectiveMeanings?: readonly string[];
  wellTone: "default" | "recessed";
  isSaving: boolean;
  onUpdateDraft: (updater: (prev: EntryOverlayValue) => EntryOverlayValue) => void;
}

export function OverlayMeaningsSection({
  canonicalMeanings,
  locale,
  selectionMode,
  meaningRules,
  synonyms,
  isLocked,
  lockedByDeckTitle,
  effectiveMeanings,
  wellTone,
  isSaving,
  onUpdateDraft,
}: OverlayMeaningsSectionProps) {
  const { t } = useTranslation("overlays");
  const headingId = useId();

  const sortedMeanings = useMemo(() => {
    const { primary, secondary } = splitKanjiMeanings(canonicalMeanings);
    return [...primary, ...secondary];
  }, [canonicalMeanings]);

  const meaningRuleNorms = useMemo(
    () => new Set(meaningRules.map((rule) => normalizeMeaningKey(rule.meaningNorm))),
    [meaningRules],
  );

  return (
    <section className="entry-overlay-section" aria-labelledby={headingId}>
      <div className="entry-overlay-section-head">
        <h3 id={headingId} className="entry-overlay-section-title">
          {t("overlays:editor.meanings_heading")}
        </h3>
        {isLocked && <OverlayLockedBadge deckTitle={lockedByDeckTitle} />}
      </div>

      {isLocked ? (
        <Surface
          variant="well"
          tone={wellTone}
          padding="sm"
          radius="squircle-sm"
          className="entry-overlay-readonly-block"
        >
          <ul className="entry-overlay-pill-list">
            {(effectiveMeanings && effectiveMeanings.length > 0
              ? effectiveMeanings
              : [
                  ...sortedMeanings
                    .filter((m) => isMeaningSelected(m.text, selectionMode, meaningRuleNorms))
                    .map((m) => m.text),
                  ...synonyms,
                ]
            ).map((meaning) => (
              <li key={meaning}>
                <span className="chip">{meaning}</span>
              </li>
            ))}
          </ul>
        </Surface>
      ) : (
        <>
          {sortedMeanings.length > 0 && (
            <>
              <div className="entry-overlay-mode-bar">
                <SegmentedControl
                  size="sm"
                  mode="radio"
                  ariaLabel={t("overlays:editor.meaning_selection_label")}
                  value={selectionMode}
                  options={[
                    {
                      value: "all_except_hidden",
                      label: t("overlays:editor.selection_all_except_hidden"),
                    },
                    {
                      value: "selected_only",
                      label: t("overlays:editor.selection_selected_only"),
                    },
                  ]}
                  disabled={isSaving}
                  onChange={(nextMode) =>
                    onUpdateDraft((prev) =>
                      switchMeaningSelectionMode(prev, nextMode, sortedMeanings, locale),
                    )
                  }
                />
                <div className="entry-overlay-quick-actions">
                  <Button
                    variant="ghost"
                    className="entry-overlay-quick-btn"
                    disabled={isSaving}
                    onClick={() =>
                      onUpdateDraft((prev) =>
                        applyMeaningQuickPreset(prev, "all", sortedMeanings, locale),
                      )
                    }
                  >
                    {t("overlays:editor.quick_all")}
                  </Button>
                  <Button
                    variant="ghost"
                    className="entry-overlay-quick-btn"
                    disabled={isSaving || !sortedMeanings.some((m) => m.isPrimary)}
                    onClick={() =>
                      onUpdateDraft((prev) =>
                        applyMeaningQuickPreset(prev, "primary", sortedMeanings, locale),
                      )
                    }
                  >
                    {t("overlays:editor.quick_primary")}
                  </Button>
                </div>
              </div>

              <div className="entry-overlay-group">
                <span className="field-kicker">
                  {t("overlays:editor.canonical_meanings_label")}
                </span>
                <ul
                  className="entry-overlay-pill-list"
                  aria-label={t("overlays:editor.canonical_meanings_label")}
                >
                  {sortedMeanings.map((meaning) => {
                    const active = isMeaningSelected(meaning.text, selectionMode, meaningRuleNorms);
                    return (
                      <li key={`${meaning.sortOrder}-${meaning.text}`}>
                        <button
                          type="button"
                          className="entry-overlay-toggle-pill"
                          aria-pressed={active}
                          disabled={isSaving}
                          onClick={() =>
                            onUpdateDraft((prev) =>
                              toggleCanonicalMeaningRule(prev, meaning, locale),
                            )
                          }
                        >
                          {meaning.text}
                        </button>
                      </li>
                    );
                  })}
                </ul>
              </div>
            </>
          )}

          <TokenChipInput
            label={t("overlays:editor.custom_meanings_label")}
            placeholder={t("overlays:editor.custom_meanings_placeholder")}
            addLabel={t("overlays:editor.custom_meanings_add")}
            clearAllLabel={t("overlays:notes.clear_field")}
            tokens={synonyms}
            maxTokens={OVERLAY_LIMITS.maxSynonyms}
            maxLength={OVERLAY_LIMITS.maxSynonymLength}
            formatRemoveLabel={(synonym) =>
              t("overlays:editor.custom_meanings_remove_aria", { value: synonym })
            }
            disabled={isSaving}
            onChange={(nextSynonyms) =>
              onUpdateDraft((prev) => ({ ...prev, synonyms: nextSynonyms }))
            }
          />
        </>
      )}
    </section>
  );
}
