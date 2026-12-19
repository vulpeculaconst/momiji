import type { KanjiReading, OverlayReadingType } from "@momiji/core/api";
import { finalizeKanaInput } from "@momiji/core/kana";
import { formatReadingDisplay, groupKanjiReadings } from "@momiji/core/lexicon";
import {
  applyReadingQuickPreset,
  type EntryOverlayCustomReading,
  type EntryOverlayReadingRule,
  type EntryOverlaySelectionMode,
  type EntryOverlayValue,
  formatReadingWithOkuriganaPreview,
  getActiveReadingPreset,
  isReadingSelected,
  MAX_CUSTOM_READINGS,
  OVERLAY_LIMITS,
  parseDotReading,
  readingNaturalKey,
  setReadingGroupSelected,
  switchReadingSelectionMode,
  toggleCanonicalReadingRule,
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
import { Button, FormField, Icon, KanaInput, SegmentedControl, Surface } from "../../ui";
import { OverlayLockedBadge } from "./OverlayLockedBadge";

interface OverlayReadingsSectionProps {
  canonicalReadings: readonly KanjiReading[];
  selectionMode: EntryOverlaySelectionMode;
  readingRules: readonly EntryOverlayReadingRule[];
  customReadings: readonly EntryOverlayCustomReading[];
  isLocked: boolean;
  lockedByDeckTitle?: string;
  effectiveReadings?: readonly EntryOverlayCustomReading[];
  wellTone: "default" | "recessed";
  isSaving: boolean;
  resetCount: number;
  disclosureResetCount: number;
  onUpdateDraft: (updater: (prev: EntryOverlayValue) => EntryOverlayValue) => void;
}

export function OverlayReadingsSection({
  canonicalReadings,
  selectionMode,
  readingRules,
  customReadings,
  isLocked,
  lockedByDeckTitle,
  effectiveReadings,
  wellTone,
  isSaving,
  resetCount,
  disclosureResetCount,
  onUpdateDraft,
}: OverlayReadingsSectionProps) {
  const { t } = useTranslation("overlays");
  const headingId = useId();

  const groupedReadings = useMemo(() => groupKanjiReadings(canonicalReadings), [canonicalReadings]);
  const readingRuleKeys = useMemo(
    () => new Set(readingRules.map((rule) => readingNaturalKey(rule))),
    [readingRules],
  );
  const selectedNanoriCount = useMemo(
    () =>
      groupedReadings.nanori.filter((reading) =>
        isReadingSelected(reading, selectionMode, readingRuleKeys),
      ).length,
    [groupedReadings.nanori, readingRuleKeys, selectionMode],
  );
  const activePreset = useMemo(
    () => getActiveReadingPreset(selectionMode, readingRules, canonicalReadings),
    [canonicalReadings, readingRules, selectionMode],
  );

  const [nanoriOpen, setNanoriOpen] = useState(() => selectedNanoriCount > 0);
  const [composerOpen, setComposerOpen] = useState(false);
  const [customType, setCustomType] = useState<OverlayReadingType>("kun");
  const [customDotInput, setCustomDotInput] = useState("");
  const [customError, setCustomError] = useState<string | null>(null);
  const [prevResetCount, setPrevResetCount] = useState(resetCount);
  const [prevDisclosureResetCount, setPrevDisclosureResetCount] = useState(disclosureResetCount);
  const addButtonRef = useRef<HTMLButtonElement | null>(null);
  const shouldRestoreFocusRef = useRef(false);

  if (prevResetCount !== resetCount) {
    setPrevResetCount(resetCount);
    setComposerOpen(false);
    setCustomType("kun");
    setCustomDotInput("");
    setCustomError(null);
  }

  if (prevDisclosureResetCount !== disclosureResetCount) {
    setPrevDisclosureResetCount(disclosureResetCount);
    setNanoriOpen(selectedNanoriCount > 0);
  }

  useEffect(() => {
    if (!composerOpen && shouldRestoreFocusRef.current) {
      shouldRestoreFocusRef.current = false;
      addButtonRef.current?.focus();
    }
  }, [composerOpen]);

  const readingKanaMode = customType === "on" ? "katakana" : "hiragana";

  const parsedPreview = useMemo(() => {
    const trimmed = customDotInput.trim();
    if (!trimmed) {
      return null;
    }
    const finalized = finalizeKanaInput(trimmed, { mode: readingKanaMode });
    const parsed = parseDotReading(finalized);
    return parsed.ok ? formatReadingWithOkuriganaPreview(parsed.reading, parsed.okurigana) : null;
  }, [customDotInput, readingKanaMode]);

  const readingTypeLabels: Record<OverlayReadingType, string> = {
    on: t("overlays:editor.group_on"),
    kun: t("overlays:editor.group_kun"),
    nanori: t("overlays:editor.group_nanori"),
  };

  const mainReadingGroups: Array<{
    type: OverlayReadingType;
    label: string;
    items: KanjiReading[];
  }> = [
    { type: "on", label: t("overlays:editor.group_on"), items: groupedReadings.on },
    { type: "kun", label: t("overlays:editor.group_kun"), items: groupedReadings.kun },
  ];
  const hasOnKun = groupedReadings.on.length > 0 || groupedReadings.kun.length > 0;
  const hasNanori = groupedReadings.nanori.length > 0;
  const showOnKunPreset = hasNanori && hasOnKun;

  const renderTogglePill = (reading: KanjiReading) => {
    const key = readingNaturalKey(reading);
    const active = isReadingSelected(reading, selectionMode, readingRuleKeys);
    return (
      <li key={key}>
        <button
          type="button"
          className="entry-overlay-toggle-pill"
          aria-pressed={active}
          disabled={isSaving}
          lang="ja"
          onClick={() => onUpdateDraft((prev) => toggleCanonicalReadingRule(prev, reading))}
        >
          {active && <Icon name="check" className="icon-sm entry-overlay-pill-check" />}
          <span>{formatReadingDisplay(reading)}</span>
        </button>
      </li>
    );
  };

  const closeComposer = () => {
    shouldRestoreFocusRef.current = true;
    setCustomError(null);
    setCustomDotInput("");
    setCustomType("kun");
    setComposerOpen(false);
  };

  const handleAddCustomReading = () => {
    if (isSaving || isLocked) {
      return;
    }
    const finalizedInput = finalizeKanaInput(customDotInput, { mode: readingKanaMode });
    const parsed = parseDotReading(finalizedInput);
    if (!parsed.ok) {
      switch (parsed.reason) {
        case "empty":
          setCustomError(t("overlays:editor.reading_err_empty"));
          return;
        case "invalid":
          setCustomError(t("overlays:editor.reading_err_invalid"));
          return;
        case "too_long":
          setCustomError(t("overlays:editor.reading_err_too_long"));
          return;
      }
    }

    const candidate: EntryOverlayCustomReading = {
      type: customType,
      reading: parsed.reading,
      okurigana: parsed.okurigana,
      isPrimary: true,
      sortOrder: customReadings.length,
    };
    const candidateKey = readingNaturalKey(candidate);
    if (customReadings.some((r) => readingNaturalKey(r) === candidateKey)) {
      setCustomError(t("overlays:editor.reading_err_duplicate"));
      return;
    }
    if (customReadings.length >= MAX_CUSTOM_READINGS) {
      setCustomError(t("overlays:editor.reading_err_too_many", { max: MAX_CUSTOM_READINGS }));
      return;
    }

    shouldRestoreFocusRef.current = true;
    setCustomError(null);
    setCustomDotInput("");
    setCustomType("kun");
    setComposerOpen(false);
    onUpdateDraft((prev) => ({
      ...prev,
      customReadings: [...prev.customReadings, candidate],
    }));
  };

  const handleComposerKeyDown = (event: ReactKeyboardEvent<HTMLInputElement>) => {
    if (event.defaultPrevented) {
      return;
    }
    if (isImeComposingEvent(event.nativeEvent)) {
      if (event.key === "Enter") {
        event.preventDefault();
      }
      return;
    }
    if (event.key === "Enter") {
      event.preventDefault();
      handleAddCustomReading();
    } else if (event.key === "Escape") {
      event.preventDefault();
      closeComposer();
    }
  };

  return (
    <section className="entry-overlay-section" aria-labelledby={headingId}>
      <div className="entry-overlay-section-head">
        <h3 id={headingId} className="entry-overlay-section-title">
          {t("overlays:editor.readings_heading")}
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
            {(effectiveReadings && effectiveReadings.length > 0
              ? effectiveReadings.map((r) => ({
                  key: readingNaturalKey(r),
                  label: formatReadingWithOkuriganaPreview(r.reading, r.okurigana),
                }))
              : canonicalReadings
                  .filter((r) => isReadingSelected(r, selectionMode, readingRuleKeys))
                  .map((r) => ({
                    key: readingNaturalKey(r),
                    label: formatReadingDisplay(r),
                  }))
            ).map((item) => (
              <li key={item.key}>
                <span className="chip" lang="ja">
                  {item.label}
                </span>
              </li>
            ))}
          </ul>
        </Surface>
      ) : (
        <>
          {canonicalReadings.length > 0 && (
            <>
              <div className="entry-overlay-quick-actions">
                {showOnKunPreset && (
                  <Button
                    variant="ghost"
                    className="entry-overlay-quick-btn"
                    aria-pressed={activePreset === "on_kun"}
                    disabled={isSaving}
                    onClick={() =>
                      onUpdateDraft((prev) =>
                        applyReadingQuickPreset(prev, "on_kun", canonicalReadings),
                      )
                    }
                  >
                    {t("overlays:editor.quick_on_kun")}
                  </Button>
                )}
                <Button
                  variant="ghost"
                  className="entry-overlay-quick-btn"
                  aria-pressed={activePreset === "all"}
                  disabled={isSaving}
                  onClick={() =>
                    onUpdateDraft((prev) => applyReadingQuickPreset(prev, "all", canonicalReadings))
                  }
                >
                  {hasNanori
                    ? t("overlays:editor.quick_all_incl_nanori")
                    : t("overlays:editor.quick_all")}
                </Button>
              </div>

              <div className="entry-overlay-groups">
                {mainReadingGroups.map((group) =>
                  group.items.length > 0 ? (
                    <div key={group.type} className="entry-overlay-group">
                      <span className="field-kicker">{group.label}</span>
                      <ul className="entry-overlay-pill-list" aria-label={group.label}>
                        {group.items.map(renderTogglePill)}
                      </ul>
                    </div>
                  ) : null,
                )}

                {hasNanori && (
                  <details
                    className="overlay-nanori-details"
                    open={nanoriOpen}
                    onToggle={(event) => setNanoriOpen(event.currentTarget.open)}
                  >
                    <summary className="overlay-nanori-summary">
                      <span className="overlay-nanori-summary-label">
                        <Icon name="chevron-down" className="icon-sm overlay-nanori-chevron" />
                        <span>{t("overlays:editor.nanori_disclosure_label")}</span>
                      </span>
                      <span
                        className="overlay-nanori-count"
                        data-active={selectedNanoriCount > 0 ? "true" : undefined}
                      >
                        {selectedNanoriCount}/{groupedReadings.nanori.length}
                      </span>
                    </summary>
                    <Surface
                      variant="well"
                      tone={wellTone}
                      padding="sm"
                      radius="squircle-sm"
                      className="overlay-nanori-panel"
                    >
                      <div className="overlay-nanori-toolbar">
                        <p className="entry-overlay-muted-copy">
                          {t("overlays:editor.nanori_excluded_hint")}
                        </p>
                        <div className="entry-overlay-quick-actions">
                          <Button
                            variant="ghost"
                            className="entry-overlay-quick-btn"
                            disabled={
                              isSaving || selectedNanoriCount === groupedReadings.nanori.length
                            }
                            onClick={() =>
                              onUpdateDraft((prev) =>
                                setReadingGroupSelected(prev, "nanori", true, canonicalReadings),
                              )
                            }
                          >
                            {t("overlays:editor.select_all")}
                          </Button>
                          <Button
                            variant="ghost"
                            className="entry-overlay-quick-btn"
                            disabled={isSaving || selectedNanoriCount === 0}
                            onClick={() =>
                              onUpdateDraft((prev) =>
                                setReadingGroupSelected(prev, "nanori", false, canonicalReadings),
                              )
                            }
                          >
                            {t("overlays:editor.clear_group")}
                          </Button>
                        </div>
                      </div>
                      <ul
                        className="entry-overlay-pill-list"
                        aria-label={t("overlays:editor.nanori_disclosure_label")}
                      >
                        {groupedReadings.nanori.map(renderTogglePill)}
                      </ul>
                    </Surface>
                  </details>
                )}
              </div>

              <div className="entry-overlay-future-row">
                <span className="field-kicker">{t("overlays:editor.future_readings_label")}</span>
                <SegmentedControl
                  size="sm"
                  mode="radio"
                  ariaLabel={t("overlays:editor.selection_mode_label")}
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
                      switchReadingSelectionMode(prev, nextMode, canonicalReadings),
                    )
                  }
                />
              </div>
            </>
          )}

          {customReadings.length > 0 && (
            <div className="entry-overlay-group">
              <span className="field-kicker">{t("overlays:editor.custom_readings_heading")}</span>
              <ul
                className="entry-overlay-pill-list"
                aria-label={t("overlays:editor.custom_readings_heading")}
              >
                {customReadings.map((cr, index) => {
                  const preview = formatReadingWithOkuriganaPreview(cr.reading, cr.okurigana);
                  return (
                    <li key={readingNaturalKey(cr)} className="entry-overlay-custom-pill">
                      <span lang="ja">{preview}</span>
                      <span className="entry-overlay-custom-type">
                        {readingTypeLabels[cr.type]}
                      </span>
                      <button
                        type="button"
                        className="entry-overlay-custom-remove"
                        disabled={isSaving}
                        aria-label={t("overlays:editor.remove_custom_reading_aria", {
                          reading: preview,
                        })}
                        onClick={() =>
                          onUpdateDraft((prev) => ({
                            ...prev,
                            customReadings: prev.customReadings.filter((_, idx) => idx !== index),
                          }))
                        }
                      >
                        <Icon name="close" className="icon-sm" />
                      </button>
                    </li>
                  );
                })}
              </ul>
            </div>
          )}

          {composerOpen ? (
            <Surface
              variant="well"
              tone={wellTone}
              padding="sm"
              radius="squircle-sm"
              className="entry-overlay-composer"
            >
              <SegmentedControl
                size="sm"
                mode="radio"
                ariaLabel={t("overlays:editor.reading_type_label")}
                value={customType}
                options={[
                  { value: "kun", label: t("overlays:editor.group_kun") },
                  { value: "on", label: t("overlays:editor.group_on") },
                  { value: "nanori", label: t("overlays:editor.group_nanori") },
                ]}
                disabled={isSaving}
                onChange={setCustomType}
              />
              <div className="entry-overlay-composer-row">
                <FormField
                  className="entry-overlay-composer-field"
                  error={customError}
                  disabled={isSaving}
                >
                  <FormField.Label>{t("overlays:editor.reading_input_label")}</FormField.Label>
                  <KanaInput
                    type="text"
                    mode={readingKanaMode}
                    value={customDotInput}
                    maxLength={
                      OVERLAY_LIMITS.maxReadingLength + 1 + OVERLAY_LIMITS.maxOkuriganaLength
                    }
                    placeholder={t("overlays:editor.reading_input_placeholder")}
                    onValueChange={(next) => {
                      setCustomError(null);
                      setCustomDotInput(next);
                    }}
                    onClear={() => {
                      setCustomError(null);
                    }}
                    onKeyDown={handleComposerKeyDown}
                  />
                  <FormField.Error />
                </FormField>

                <div className="entry-overlay-composer-actions">
                  <Button
                    variant="secondary"
                    disabled={isSaving || customDotInput.trim().length === 0}
                    onClick={handleAddCustomReading}
                  >
                    {t("overlays:editor.reading_add_confirm")}
                  </Button>
                  <Button variant="ghost" disabled={isSaving} onClick={closeComposer}>
                    {t("overlays:editor.reading_cancel")}
                  </Button>
                </div>
              </div>
              {parsedPreview && (
                <p className="entry-overlay-composer-preview">
                  <span>{t("overlays:editor.reading_preview_label")}</span>
                  <strong lang="ja">{parsedPreview}</strong>
                </p>
              )}
            </Surface>
          ) : (
            <div>
              <button
                ref={addButtonRef}
                type="button"
                className="token-suggest-btn"
                disabled={isSaving || customReadings.length >= MAX_CUSTOM_READINGS}
                onClick={() => {
                  setCustomError(null);
                  setComposerOpen(true);
                }}
              >
                <Icon name="plus" className="icon-sm" />
                <span>{t("overlays:editor.add_custom_reading")}</span>
              </button>
            </div>
          )}
        </>
      )}
    </section>
  );
}
