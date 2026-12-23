import type { KanjiMeaning } from "@momiji/core/api";
import { splitKanjiMeanings } from "@momiji/core/lexicon";
import {
  applyMeaningQuickPreset,
  type EntryOverlayMeaningRule,
  type EntryOverlaySelectionMode,
  type EntryOverlayValue,
  getMeaningRuleNormsForLocale,
  isMeaningSelected,
  OVERLAY_LIMITS,
  toggleFrozenCanonicalMeaning,
  validateOverlayToken,
} from "@momiji/core/overlays";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import {
  type KeyboardEvent as ReactKeyboardEvent,
  useEffect,
  useId,
  useMemo,
  useRef,
  useState,
} from "react";
import { useTranslation } from "react-i18next";
import { Button, FormField, Icon, Surface } from "../../ui";
import { OverlayLockedBadge } from "./OverlayLockedBadge";
import { isEnterKeyEvent } from "./overlayKeyGuards";

interface OverlayMeaningsSectionProps {
  canonicalMeanings: readonly KanjiMeaning[];
  locale: string;
  selectionMode: EntryOverlaySelectionMode;
  meaningRules: readonly EntryOverlayMeaningRule[];
  synonyms: readonly string[];
  suggestedSynonyms?: readonly string[];
  isLocked: boolean;
  lockedByDeckTitle?: string;
  effectiveMeanings?: readonly string[];
  wellTone: "default" | "recessed";
  isSaving: boolean;
  resetCount: number;
  onUpdateDraft: (updater: (prev: EntryOverlayValue) => EntryOverlayValue) => void;
}

export function OverlayMeaningsSection({
  canonicalMeanings,
  locale,
  selectionMode,
  meaningRules,
  synonyms,
  suggestedSynonyms,
  isLocked,
  lockedByDeckTitle,
  effectiveMeanings,
  wellTone,
  isSaving,
  resetCount,
  onUpdateDraft,
}: OverlayMeaningsSectionProps) {
  const { t } = useTranslation("overlays");
  const headingId = useId();

  const sortedMeanings = useMemo(() => {
    const { primary, secondary } = splitKanjiMeanings(canonicalMeanings);
    return [...primary, ...secondary];
  }, [canonicalMeanings]);

  const meaningRuleNorms = useMemo(
    () => getMeaningRuleNormsForLocale(meaningRules, locale),
    [locale, meaningRules],
  );

  const selectedCanonicalCount = useMemo(
    () =>
      sortedMeanings.filter((m) => isMeaningSelected(m.text, selectionMode, meaningRuleNorms))
        .length,
    [meaningRuleNorms, selectionMode, sortedMeanings],
  );
  const taughtCount = selectedCanonicalCount + synonyms.length;
  const hasPrimarySubset = useMemo(() => {
    const primaryCount = sortedMeanings.filter((m) => m.isPrimary).length;
    return primaryCount > 0 && primaryCount < sortedMeanings.length;
  }, [sortedMeanings]);

  const [composerOpen, setComposerOpen] = useState(false);
  const [customInput, setCustomInput] = useState("");
  const [customError, setCustomError] = useState<string | null>(null);
  const [prevResetCount, setPrevResetCount] = useState(resetCount);
  const addButtonRef = useRef<HTMLButtonElement | null>(null);
  const inputRef = useRef<HTMLInputElement | null>(null);
  const shouldRestoreFocusRef = useRef(false);

  if (prevResetCount !== resetCount) {
    setPrevResetCount(resetCount);
    setComposerOpen(false);
    setCustomInput("");
    setCustomError(null);
  }

  useEffect(() => {
    if (composerOpen) {
      inputRef.current?.focus();
    } else if (shouldRestoreFocusRef.current) {
      shouldRestoreFocusRef.current = false;
      addButtonRef.current?.focus();
    }
  }, [composerOpen]);

  const closeComposer = () => {
    shouldRestoreFocusRef.current = true;
    setCustomError(null);
    setCustomInput("");
    setComposerOpen(false);
  };

  const handleAddCustomMeaning = () => {
    if (isSaving || isLocked) {
      return;
    }
    const validation = validateOverlayToken(customInput, synonyms, "synonym");
    if (!validation.ok) {
      switch (validation.reason) {
        case "empty":
          closeComposer();
          return;
        case "invalid":
          setCustomError(t("overlays:token_validation.invalid"));
          return;
        case "too_long":
          setCustomError(
            t("overlays:token_validation.too_long", { max: OVERLAY_LIMITS.maxSynonymLength }),
          );
          return;
        case "duplicate":
          setCustomError(t("overlays:token_validation.duplicate"));
          return;
        case "too_many":
          setCustomError(
            t("overlays:token_validation.too_many", { max: OVERLAY_LIMITS.maxSynonyms }),
          );
          return;
      }
    }

    shouldRestoreFocusRef.current = true;
    setCustomError(null);
    setCustomInput("");
    setComposerOpen(false);
    onUpdateDraft((prev) => ({
      ...prev,
      synonyms: [...prev.synonyms, validation.display],
    }));
  };

  const handleComposerKeyDown = (event: ReactKeyboardEvent<HTMLInputElement>) => {
    if (event.defaultPrevented) {
      return;
    }
    if (isImeComposingEvent(event.nativeEvent)) {
      if (isEnterKeyEvent(event)) {
        event.preventDefault();
        event.stopPropagation();
      }
      return;
    }
    if (isEnterKeyEvent(event)) {
      event.preventDefault();
      event.stopPropagation();
      handleAddCustomMeaning();
    } else if (event.key === "Escape") {
      event.preventDefault();
      event.stopPropagation();
      closeComposer();
    }
  };

  return (
    <section className="entry-overlay-section" aria-labelledby={headingId}>
      <div className="entry-overlay-section-head">
        <div className="entry-overlay-section-title-group">
          <h3 id={headingId} className="entry-overlay-section-title">
            {t("overlays:editor.meanings_heading")}
          </h3>
          {!isLocked && (sortedMeanings.length > 0 || synonyms.length > 0) && (
            <span
              className="entry-overlay-count-badge"
              data-active={taughtCount > 0 ? "true" : undefined}
            >
              {t("overlays:editor.taught_count", { count: taughtCount })}
            </span>
          )}
        </div>
        {isLocked ? (
          <OverlayLockedBadge deckTitle={lockedByDeckTitle} />
        ) : (
          sortedMeanings.length > 0 && (
            <div className="entry-overlay-quick-actions">
              <Button
                variant="ghost"
                className="entry-overlay-quick-btn"
                aria-pressed={selectedCanonicalCount === sortedMeanings.length}
                disabled={isSaving}
                onClick={() =>
                  onUpdateDraft((prev) =>
                    applyMeaningQuickPreset(prev, "all", sortedMeanings, locale),
                  )
                }
              >
                {t("overlays:editor.quick_all")}
              </Button>
              {hasPrimarySubset && (
                <Button
                  variant="ghost"
                  className="entry-overlay-quick-btn"
                  disabled={isSaving}
                  onClick={() =>
                    onUpdateDraft((prev) =>
                      applyMeaningQuickPreset(prev, "primary", sortedMeanings, locale),
                    )
                  }
                >
                  {t("overlays:editor.quick_primary")}
                </Button>
              )}
            </div>
          )
        )}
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
        <div className="entry-overlay-groups">
          {sortedMeanings.length > 0 && (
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
                          toggleFrozenCanonicalMeaning(prev, meaning, sortedMeanings, locale),
                        )
                      }
                    >
                      {active && <Icon name="check" className="icon-sm entry-overlay-pill-check" />}
                      <span>{meaning.text}</span>
                    </button>
                  </li>
                );
              })}
            </ul>
          )}

          {/* Symmetrical custom meanings */}
          <div className="entry-overlay-group">
            {synonyms.length > 0 && (
              <>
                <span className="field-kicker">{t("overlays:editor.custom_meanings_label")}</span>
                <ul
                  className="entry-overlay-pill-list"
                  aria-label={t("overlays:editor.custom_meanings_label")}
                >
                  {synonyms.map((synonym, index) => (
                    <li key={synonym} className="entry-overlay-custom-pill">
                      <span>{synonym}</span>
                      <button
                        type="button"
                        className="entry-overlay-custom-remove"
                        disabled={isSaving}
                        aria-label={t("overlays:editor.custom_meanings_remove_aria", {
                          value: synonym,
                        })}
                        onClick={() =>
                          onUpdateDraft((prev) => ({
                            ...prev,
                            synonyms: prev.synonyms.filter((_, idx) => idx !== index),
                          }))
                        }
                      >
                        <Icon name="close" className="icon-sm" />
                      </button>
                    </li>
                  ))}
                </ul>
              </>
            )}

            {composerOpen ? (
              <Surface
                variant="well"
                tone={wellTone}
                padding="sm"
                radius="squircle-sm"
                className="entry-overlay-composer"
              >
                <div className="entry-overlay-composer-row">
                  <FormField
                    className="entry-overlay-composer-field"
                    error={customError}
                    disabled={isSaving}
                  >
                    <FormField.Label>{t("overlays:editor.custom_meanings_label")}</FormField.Label>
                    <FormField.Input
                      ref={inputRef}
                      type="text"
                      value={customInput}
                      maxLength={OVERLAY_LIMITS.maxSynonymLength}
                      placeholder={t("overlays:editor.custom_meanings_placeholder")}
                      onChange={(event) => {
                        setCustomError(null);
                        setCustomInput(event.target.value);
                      }}
                      onClear={() => {
                        setCustomError(null);
                        setCustomInput("");
                      }}
                      onKeyDown={handleComposerKeyDown}
                    />
                    <FormField.Error />
                  </FormField>

                  <div className="entry-overlay-composer-actions">
                    <Button
                      variant="secondary"
                      disabled={isSaving || customInput.trim().length === 0}
                      onClick={handleAddCustomMeaning}
                    >
                      {t("overlays:editor.custom_meanings_add")}
                    </Button>
                    <Button variant="ghost" disabled={isSaving} onClick={closeComposer}>
                      {t("overlays:editor.reading_cancel")}
                    </Button>
                  </div>
                </div>
              </Surface>
            ) : (
              <div>
                <button
                  ref={addButtonRef}
                  type="button"
                  className="token-suggest-btn"
                  disabled={isSaving || synonyms.length >= OVERLAY_LIMITS.maxSynonyms}
                  onClick={() => {
                    setCustomError(null);
                    setComposerOpen(true);
                  }}
                >
                  <Icon name="plus" className="icon-sm" />
                  <span>{t("overlays:editor.add_custom_meaning")}</span>
                </button>
              </div>
            )}

            {suggestedSynonyms &&
              suggestedSynonyms.length > 0 &&
              synonyms.length < OVERLAY_LIMITS.maxSynonyms && (
                <div className="entry-overlay-suggestions">
                  <span className="field-kicker">
                    {t("overlays:editor.suggested_personal_synonyms_label")}
                  </span>
                  <ul className="entry-overlay-pill-list">
                    {suggestedSynonyms.map((synonym) => (
                      <li key={synonym}>
                        <button
                          type="button"
                          className="token-suggest-btn"
                          disabled={isSaving || synonyms.length >= OVERLAY_LIMITS.maxSynonyms}
                          aria-label={t("overlays:editor.add_suggested_synonym_aria", {
                            value: synonym,
                          })}
                          onClick={() =>
                            onUpdateDraft((prev) => ({
                              ...prev,
                              synonyms: [...prev.synonyms, synonym],
                            }))
                          }
                        >
                          <Icon name="plus" className="icon-sm" />
                          <span>{synonym}</span>
                        </button>
                      </li>
                    ))}
                  </ul>
                </div>
              )}
          </div>
        </div>
      )}
    </section>
  );
}
