import "./LexiconMonograph.css";
import "./KanjiDetailPage.css";
import type { KanjiReading } from "@momiji/core/api";
import { formatReadingDisplay, type GroupedKanjiReadings } from "@momiji/core/lexicon";
import { readingNaturalKey } from "@momiji/core/overlays";
import { useEffect, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { ApiErrorBanner, Button, IconButton } from "../../ui";

export interface KanjiReadingsSectionProps {
  groupedReadings: GroupedKanjiReadings;
  hiddenReadings: readonly KanjiReading[];
  personalCustomReadingKeys: ReadonlySet<string>;
  isAuthenticated: boolean;
  isReadingsLocked: boolean;
  isMutating: boolean;
  mutationError: unknown;
  onToggleReading: (reading: KanjiReading) => void;
  onResetMutationError: () => void;
}

export function KanjiReadingsSection({
  groupedReadings,
  hiddenReadings,
  personalCustomReadingKeys,
  isAuthenticated,
  isReadingsLocked,
  isMutating,
  mutationError,
  onToggleReading,
  onResetMutationError,
}: KanjiReadingsSectionProps) {
  const { t } = useTranslation(["lexicon", "overlays"]);
  const [showHiddenReadings, setShowHiddenReadings] = useState(false);
  const [managingReadings, setManagingReadings] = useState(false);
  const manageReadingsBtnRef = useRef<HTMLButtonElement | null>(null);
  const doneManagingBtnRef = useRef<HTMLButtonElement | null>(null);
  const shouldFocusReadingsToggleRef = useRef(false);

  const effectiveManaging = managingReadings && !isReadingsLocked;

  useEffect(() => {
    if (!shouldFocusReadingsToggleRef.current) {
      return;
    }
    shouldFocusReadingsToggleRef.current = false;
    if (managingReadings) {
      doneManagingBtnRef.current?.focus();
    } else {
      manageReadingsBtnRef.current?.focus();
    }
  }, [managingReadings]);

  const hiddenKeysSet = useMemo(
    () => new Set(hiddenReadings.map((reading) => readingNaturalKey(reading))),
    [hiddenReadings],
  );
  const hiddenNonNanoriReadings = useMemo(
    () => hiddenReadings.filter((reading) => reading.type !== "nanori"),
    [hiddenReadings],
  );

  const hasAnyReadings =
    groupedReadings.on.length > 0 ||
    groupedReadings.kun.length > 0 ||
    groupedReadings.nanori.length > 0;

  const renderReadingGroup = (
    groupKey: "on" | "kun" | "nanori",
    readings: readonly KanjiReading[],
    showJoyoBadge: boolean,
  ) => {
    if (readings.length === 0) {
      return null;
    }
    const isNanori = groupKey === "nanori";
    const displayReadings =
      !isAuthenticated || effectiveManaging || showHiddenReadings || isNanori
        ? readings
        : readings.filter((r) => !hiddenKeysSet.has(readingNaturalKey(r)));

    const dtLabel =
      groupKey === "on"
        ? t("kanji_detail.readings_on")
        : groupKey === "kun"
          ? t("kanji_detail.readings_kun")
          : t("kanji_detail.readings_nanori");

    return (
      <div className="reading-group-row">
        <dt className="field-kicker">{dtLabel}</dt>
        <dd>
          {displayReadings.length === 0 ? (
            <p className="loading-indicator">{t("overlays:readings.all_hidden_hint")}</p>
          ) : (
            <ul className="kanji-reading-list">
              {displayReadings.map((reading) => {
                const display = formatReadingDisplay(reading);
                const naturalKey = readingNaturalKey(reading);
                const isHidden = isAuthenticated && hiddenKeysSet.has(naturalKey);
                const isNanoriExcluded = isNanori && isHidden && !effectiveManaging;
                const isNanoriActive =
                  isNanori && isAuthenticated && !isHidden && !effectiveManaging;
                const itemClassName = [
                  "kanji-reading-pill",
                  effectiveManaging ? "kanji-reading-pill-managing" : "",
                  isHidden && !isNanoriExcluded ? "kanji-reading-pill-hidden" : "",
                  isNanoriExcluded ? "kanji-reading-pill-nanori-muted" : "",
                  isNanoriActive ? "kanji-reading-pill-nanori-active" : "",
                ]
                  .filter(Boolean)
                  .join(" ");

                return (
                  <li
                    key={`${groupKey}:${reading.reading}:${reading.okurigana}:${reading.sortOrder}`}
                    className={itemClassName}
                    title={
                      isNanoriExcluded ? t("overlays:readings.excluded_by_default") : undefined
                    }
                  >
                    <span
                      className="kanji-reading-kana"
                      data-primary={reading.isPrimary ? "true" : undefined}
                      lang="ja"
                    >
                      {display}
                    </span>
                    {reading.isPrimary && (
                      <span className="visually-hidden">{t("overlays:readings.primary_sr")}</span>
                    )}
                    {isNanoriExcluded && (
                      <span className="visually-hidden">
                        {" "}
                        ({t("overlays:readings.excluded_by_default")})
                      </span>
                    )}
                    {showJoyoBadge && !reading.isJoyo && (
                      <span className="reading-non-joyo-tag">
                        {t("kanji_detail.reading_non_joyo")}
                      </span>
                    )}
                    {isAuthenticated &&
                      effectiveManaging &&
                      !personalCustomReadingKeys.has(naturalKey) && (
                        <IconButton
                          variant="ghost"
                          icon={isHidden ? "eye" : "eye-off"}
                          pressed={isHidden}
                          className="reading-toggle-btn"
                          aria-label={t(
                            isHidden
                              ? "overlays:readings.unhide_aria"
                              : "overlays:readings.hide_aria",
                            { reading: display },
                          )}
                          disabled={isMutating}
                          onClick={() => onToggleReading(reading)}
                        />
                      )}
                  </li>
                );
              })}
            </ul>
          )}
        </dd>
      </div>
    );
  };

  return (
    <section
      className="primary-readings-panel"
      aria-labelledby="kanji-readings-heading"
      data-managing={effectiveManaging ? "true" : undefined}
    >
      <div className="kanji-readings-header">
        <h2 id="kanji-readings-heading" className="field-kicker">
          {t("kanji_detail.readings_heading")}
        </h2>
        {isAuthenticated && hasAnyReadings && !isReadingsLocked && (
          <div className="kanji-readings-header-actions">
            {!effectiveManaging ? (
              <Button
                ref={manageReadingsBtnRef}
                variant="ghost"
                leadingIcon="sliders"
                className="manage-readings-btn"
                onClick={() => {
                  onResetMutationError();
                  shouldFocusReadingsToggleRef.current = true;
                  setManagingReadings(true);
                }}
              >
                {t("overlays:readings.manage")}
              </Button>
            ) : (
              <Button
                ref={doneManagingBtnRef}
                variant="secondary"
                className="manage-readings-done-btn"
                onClick={() => {
                  shouldFocusReadingsToggleRef.current = true;
                  setManagingReadings(false);
                }}
              >
                {t("overlays:readings.done")}
              </Button>
            )}
          </div>
        )}
      </div>

      {!hasAnyReadings ? (
        <p className="loading-indicator">{t("kanji_detail.readings_empty")}</p>
      ) : (
        <>
          <dl className="monograph-readings-dl">
            {renderReadingGroup("on", groupedReadings.on, true)}
            {renderReadingGroup("kun", groupedReadings.kun, true)}
            {renderReadingGroup("nanori", groupedReadings.nanori, false)}
          </dl>
          {isAuthenticated && hiddenNonNanoriReadings.length > 0 && !effectiveManaging && (
            <div className="hidden-readings-bar">
              <Button
                variant="ghost"
                leadingIcon={showHiddenReadings ? "eye-off" : "eye"}
                className="reveal-hidden-btn"
                onClick={() => setShowHiddenReadings((prev) => !prev)}
              >
                {showHiddenReadings
                  ? t("overlays:readings.hide_hidden")
                  : t("overlays:readings.show_hidden", { count: hiddenNonNanoriReadings.length })}
              </Button>
            </div>
          )}
          {mutationError ? <ApiErrorBanner error={mutationError} namespace="overlays" /> : null}
        </>
      )}
    </section>
  );
}
