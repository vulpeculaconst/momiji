import type { CollectionItemDTO } from "@momiji/core/api";
import { formatKanjiPlainReadings } from "@momiji/core/collections";
import type { LocaleCode } from "@momiji/core/i18n";
import { formatReadingDisplay, groupKanjiReadings } from "@momiji/core/lexicon";
import {
  buildDeckKanjiReadingTogglePatch,
  buildDeckKanjiViaVocabOnlyPatch,
  isReadingSelected,
  type KanjiReadingPatchPayload,
  type OverlayCanonicalReading,
  readingNaturalKey,
} from "@momiji/core/overlays";
import { collectionEffectiveItemQueryOptions } from "@momiji/react/collections";
import { useQuery } from "@tanstack/react-query";
import { useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { apiClient } from "../../lib/api";
import { Button, Divider, EntitySpecimen, Icon, IconButton, Popover } from "../../ui";

export interface KanjiReadingPatchCallbacks {
  onError?: () => void;
  onSettled?: () => void;
}

export interface KanjiReadingsPopoverProps {
  item: CollectionItemDTO;
  collectionId: string;
  locale: LocaleCode;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  disabled?: boolean;
  onPatchReadings: (
    entryId: string,
    patch: KanjiReadingPatchPayload,
    callbacks?: KanjiReadingPatchCallbacks,
  ) => void;
  onOpenFullOverlay: () => void;
}

/**
 * Displays locked `Plain 、` kanji active readings (or italic `Via vocab only` + dashed
 * `+ Readings`) with an inline Top-Layer `role="dialog"` popover to toggle `On'yomi` /
 * `Kun'yomi` readings or clear to 0 isolated readings while preserving `nanori`,
 * `customReadings`, `translations`, and `note`.
 */
export function KanjiReadingsPopover({
  item,
  collectionId,
  locale,
  open,
  onOpenChange,
  disabled = false,
  onPatchReadings,
  onOpenFullOverlay,
}: KanjiReadingsPopoverProps) {
  const { t } = useTranslation("collections");
  const kanjiChar = item.entry.character?.trim() || item.entry.displayName;
  const summary = useMemo(() => formatKanjiPlainReadings(item), [item]);

  const effectiveQuery = useQuery(
    collectionEffectiveItemQueryOptions(apiClient, collectionId, item.entry.id, locale, open),
  );

  // Local optimistic override synced while popover is open so rapid multi-taps feel instant.
  const [optimisticPatch, setOptimisticPatch] = useState<KanjiReadingPatchPayload | null>(null);

  const handleOpenChange = (nextOpen: boolean) => {
    if (!nextOpen) {
      setOptimisticPatch(null);
    }
    onOpenChange(nextOpen);
  };

  const canonicalReadings = useMemo<readonly OverlayCanonicalReading[]>(() => {
    const source = item.entry.readings;
    return source.map((r) => ({
      type: r.type,
      reading: r.reading,
      okurigana: r.okurigana,
      isPrimary: r.isPrimary,
      isJoyo: r.isJoyo,
      sortOrder: r.sortOrder,
    }));
  }, [item.entry.readings]);

  const grouped = useMemo(
    () =>
      groupKanjiReadings(
        canonicalReadings
          .filter(
            (
              r,
            ): r is OverlayCanonicalReading & {
              type: "on" | "kun" | "nanori";
            } => r.type === "on" || r.type === "kun" || r.type === "nanori",
          )
          .map((r, idx) => ({
            type: r.type,
            reading: r.reading,
            okurigana: r.okurigana,
            isPrimary: r.isPrimary ?? false,
            isJoyo: r.isJoyo ?? true,
            sortOrder: r.sortOrder ?? idx,
          })),
      ),
    [canonicalReadings],
  );

  const deckOverlay = effectiveQuery.data?.deckOverlay;
  const currentMode =
    optimisticPatch?.readingSelectionMode ??
    deckOverlay?.readingSelectionMode ??
    item.overlaySummary.readingSelectionMode;
  const currentRules = useMemo(
    () =>
      optimisticPatch
        ? optimisticPatch.readingRules.map((r) => ({
            type: r.readingType,
            reading: r.reading,
            okurigana: r.okurigana,
          }))
        : (deckOverlay?.readingRules ?? []).map((r) => ({
            type: r.readingType,
            reading: r.reading,
            okurigana: r.okurigana,
          })),
    [deckOverlay?.readingRules, optimisticPatch],
  );

  const currentRuleKeys = useMemo(
    () => new Set(currentRules.map((r) => readingNaturalKey(r))),
    [currentRules],
  );

  const toggleableReadings = useMemo(
    () => [...grouped.on, ...grouped.kun],
    [grouped.kun, grouped.on],
  );
  const activeCanonicalCount = useMemo(
    () =>
      toggleableReadings.filter((r) => isReadingSelected(r, currentMode, currentRuleKeys)).length,
    [toggleableReadings, currentMode, currentRuleKeys],
  );
  const totalCanonicalCount = toggleableReadings.length;
  const hasNanoriOrCustom =
    grouped.nanori.length > 0 ||
    (deckOverlay?.customReadings.length ?? item.overlaySummary.customReadings.length) > 0;

  const isTriggerLoading = open && effectiveQuery.isPending;

  const submitOptimisticPatch = (patch: KanjiReadingPatchPayload) => {
    setOptimisticPatch(patch);
    const clearIfCurrent = () => {
      setOptimisticPatch((prev) => (prev === patch ? null : prev));
    };
    onPatchReadings(item.entry.id, patch, {
      onError: clearIfCurrent,
      onSettled: clearIfCurrent,
    });
  };

  const handleToggleReading = (reading: OverlayCanonicalReading) => {
    const patch = buildDeckKanjiReadingTogglePatch(
      { readingSelectionMode: currentMode, readingRules: currentRules },
      reading,
      canonicalReadings,
    );
    submitOptimisticPatch(patch);
  };

  const handleViaVocabOnly = () => {
    const patch = buildDeckKanjiViaVocabOnlyPatch(currentRules);
    submitOptimisticPatch(patch);
  };

  const renderGroup = (label: string, readings: readonly OverlayCanonicalReading[]) => {
    if (readings.length === 0) {
      return null;
    }
    return (
      <div className="deck-readings-group">
        <span className="field-kicker">{label}</span>
        <fieldset className="deck-reading-chip-bar" aria-label={label}>
          {readings.map((reading) => {
            const formatted = formatReadingDisplay(reading);
            const active = isReadingSelected(reading, currentMode, currentRuleKeys);
            return (
              <button
                key={readingNaturalKey(reading)}
                type="button"
                className="deck-reading-chip-btn"
                lang="ja"
                aria-pressed={active}
                disabled={disabled || isTriggerLoading}
                onClick={() => handleToggleReading(reading)}
              >
                {formatted}
              </button>
            );
          })}
        </fieldset>
      </div>
    );
  };

  return (
    <div className="deck-kanji-readings-line">
      {summary.isViaVocabOnly ? (
        <span className="deck-reading-empty">{t("items.via_vocab_only")}</span>
      ) : (
        <>
          <span className="deck-kanji-reading-plain" lang="ja">
            {summary.text}
          </span>
          {summary.overflowCount > 0 && (
            <span className="deck-counts">
              {t("items.readings_overflow", { count: summary.overflowCount })}
            </span>
          )}
        </>
      )}

      <Popover align="start" open={open} onOpenChange={handleOpenChange}>
        {summary.isViaVocabOnly ? (
          <Popover.Trigger
            className="btn btn-suggest btn-sm"
            data-entity="kanji"
            disabled={disabled}
            aria-label={t("items.add_readings_aria", { kanji: kanjiChar })}
          >
            <Icon name="plus" className="icon-sm" />
            <span>{t("items.add_readings_button")}</span>
          </Popover.Trigger>
        ) : (
          <Popover.Trigger
            className="btn btn-ghost btn-icon deck-reading-edit-btn"
            disabled={disabled}
            aria-label={t("items.edit_readings_aria", { kanji: kanjiChar })}
          >
            <Icon name="pencil" className="icon-sm" />
          </Popover.Trigger>
        )}

        <Popover.Content
          role="dialog"
          size="wide"
          ariaLabel={t("readings_popover.aria_label")}
          className="deck-readings-popover"
        >
          {({ close }) => (
            <>
              <div className="deck-readings-pop-head">
                <div>
                  <div className="deck-readings-pop-title-row">
                    <EntitySpecimen kind="kanji" character={kanjiChar} size="xs" />
                    <strong className="deck-readings-pop-title">
                      {t("readings_popover.title", {
                        active: activeCanonicalCount,
                        total: totalCanonicalCount,
                      })}
                    </strong>
                  </div>
                  <p className="deck-readings-pop-hint">
                    {activeCanonicalCount === 0
                      ? t("readings_popover.hint_via_vocab_only")
                      : t("readings_popover.hint_default")}
                  </p>
                </div>
                <IconButton
                  variant="ghost"
                  icon="close"
                  aria-label={t("readings_popover.close_aria")}
                  onClick={close}
                />
              </div>

              <Divider variant="inset" spacing="none" />

              {isTriggerLoading ? (
                <p className="loading-indicator" role="status">
                  {t("hub.loading")}
                </p>
              ) : (
                <>
                  {renderGroup(t("readings_popover.group_on"), grouped.on)}
                  {renderGroup(t("readings_popover.group_kun"), grouped.kun)}
                </>
              )}

              {hasNanoriOrCustom && (
                <p className="deck-readings-pop-hint">
                  {t("readings_popover.nanori_custom_notice")}{" "}
                  <button
                    type="button"
                    className="btn btn-ghost btn-sm"
                    onClick={() => {
                      close();
                      onOpenFullOverlay();
                    }}
                  >
                    {t("row_menu.edit_card_overlay")}
                  </button>
                </p>
              )}

              <Divider variant="inset" spacing="none" />

              <div className="deck-readings-pop-foot">
                <Button
                  variant="ghost"
                  size="sm"
                  disabled={disabled || isTriggerLoading || activeCanonicalCount === 0}
                  onClick={handleViaVocabOnly}
                >
                  {t("readings_popover.via_vocab_only_action")}
                </Button>
                <Button variant="secondary" size="sm" onClick={close}>
                  {t("readings_popover.done")}
                </Button>
              </div>
            </>
          )}
        </Popover.Content>
      </Popover>
    </div>
  );
}
