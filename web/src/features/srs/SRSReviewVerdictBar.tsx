import "./srs.css";
import type { SRSIntervalPreviewSetDTO, StudyCardType, StudyModality } from "@momiji/core/api";
import { formatCompactInterval, formatLocaleNumber } from "@momiji/core/srs";
import { useTranslation } from "react-i18next";
import { Icon, Popover } from "../../ui";
import type { SRSRating } from "./reviewCardAdapter";

const ALL_RATINGS: readonly { readonly key: SRSRating; readonly shortcut: string }[] = [
  { key: "again", shortcut: "1" },
  { key: "hard", shortcut: "2" },
  { key: "good", shortcut: "3" },
  { key: "easy", shortcut: "4" },
];

export interface SRSReviewVerdictBarProps {
  modality: StudyModality;
  cardType: StudyCardType;
  intervalPreviews: SRSIntervalPreviewSetDTO;
  effectiveOutcome: "correct" | "incorrect";
  autoRating: SRSRating;
  effectiveRating: SRSRating;
  easyCapped: boolean;
  writingMissCount: number;
  delayRemainingMs: number;
  showGradeTuning: boolean;
  flipFourButtons: boolean;
  tuneOpen: boolean;
  submitting: boolean;
  onTuneOpenChange: (open: boolean) => void;
  onStageRating: (rating: SRSRating) => void;
  onMarkIncorrect: () => void;
  onCommit: () => void;
  onCommitFlipRating: (rating: SRSRating) => void;
}

/**
 * Flush tonal verdict bar for SRS Reviews (locked Variant A/C synthesis):
 * - Flip mode: equal neutral carved detent buttons (2 default, 4 when `flipFourButtons` is ON).
 * - Typed / Writing mode: flush Moss Pine / Oxblood bar with symmetric calm ghost `undo`-icon
 *   `Mark incorrect` inline on Correct, quiet miss-count badge, Mistake Delay countdown,
 *   and carved split button pairing primary Vermilion `Next card ↵` + neutral `Tune ▾` popover.
 *   Opt-in `showGradeTuning` expands an inline 4-button strip without bypassing Mistake Delay.
 */
export function SRSReviewVerdictBar({
  modality,
  cardType,
  intervalPreviews,
  effectiveOutcome,
  autoRating,
  effectiveRating,
  easyCapped,
  writingMissCount,
  delayRemainingMs,
  showGradeTuning,
  flipFourButtons,
  tuneOpen,
  submitting,
  onTuneOpenChange,
  onStageRating,
  onMarkIncorrect,
  onCommit,
  onCommitFlipRating,
}: SRSReviewVerdictBarProps) {
  const { t, i18n } = useTranslation("srs");
  const locale = i18n.resolvedLanguage || "en";

  const getIntervalLabel = (rating: SRSRating): string =>
    formatCompactInterval(intervalPreviews[rating].intervalSeconds, locale);

  const renderInlineStrip = (cols: 2 | 4) => {
    const items: Array<{ key: SRSRating; label: string }> =
      cols === 2
        ? [
            { key: "again", label: t("review.missed_it") },
            { key: "good", label: t("review.got_it") },
          ]
        : ALL_RATINGS.map(({ key }) => ({ key, label: t(`review.rating_${key}`) }));

    return (
      <fieldset
        className="srs-fsrs-strip"
        data-cols={String(cols)}
        aria-label={t("review.tune_aria")}
      >
        {items.map(({ key, label }) => {
          const capped = key === "easy" && easyCapped;
          const isFlip = modality === "flip";
          return (
            <button
              key={key}
              type="button"
              className="srs-fsrs-btn"
              disabled={capped || submitting}
              aria-pressed={!isFlip && effectiveRating === key && !capped ? true : undefined}
              onClick={() => {
                if (capped || submitting) {
                  return;
                }
                if (isFlip) {
                  onCommitFlipRating(key);
                } else {
                  onStageRating(key);
                }
              }}
            >
              <span>{label}</span>
              <span className="srs-fsrs-iv">
                {capped ? t("review.capped") : getIntervalLabel(key)}
              </span>
            </button>
          );
        })}
      </fieldset>
    );
  };

  if (modality === "flip") {
    return renderInlineStrip(flipFourButtons ? 4 : 2);
  }

  const isPass = effectiveOutcome === "correct";
  const isTuned = effectiveRating !== autoRating;
  const verdictBase = isPass ? t("review.correct") : t("review.incorrect");
  const verdictText = isTuned
    ? t("review.tuned_verdict", {
        verdict: verdictBase,
        rating: t(`review.rating_${effectiveRating}`),
      })
    : verdictBase;
  const showMissBadge = cardType === "kanji_writing" && writingMissCount > 0;
  const isDelayActive = delayRemainingMs > 0;

  return (
    <>
      <div className="srs-verdict-bar" data-outcome={isPass ? "correct" : "incorrect"}>
        <div className="srs-verdict-left">
          <span className="srs-verdict-label" role="status" aria-live="polite">
            <Icon name={isPass ? "check" : "x-circle"} className="icon-sm" />
            <span>{verdictText}</span>
            <span className="srs-verdict-interval">· {getIntervalLabel(effectiveRating)}</span>
          </span>

          {showMissBadge && (
            <span className="study-cap-chip">
              {t("review.misses", { count: writingMissCount })}
            </span>
          )}

          {isDelayActive && (
            <span className="srs-delay-pill">
              {t("review.reviewing_delay", {
                seconds: formatLocaleNumber(delayRemainingMs / 1000, locale, {
                  minimumFractionDigits: 1,
                  maximumFractionDigits: 1,
                }),
              })}
            </span>
          )}

          {isPass && (
            <button
              type="button"
              className="srs-verdict-inline-btn"
              disabled={submitting}
              onClick={onMarkIncorrect}
            >
              <Icon name="undo" className="icon-sm" />
              <span>{t("review.mark_incorrect")}</span>
            </button>
          )}
        </div>

        <div className="srs-split-btn">
          <button
            type="button"
            className="srs-split-main"
            disabled={isDelayActive || submitting}
            aria-busy={submitting || undefined}
            onClick={onCommit}
          >
            <span>{t("review.next_card")}</span>
            <kbd className="srs-kbd-desktop">↵</kbd>
          </button>

          <Popover align="end" open={tuneOpen} onOpenChange={onTuneOpenChange}>
            <Popover.Trigger
              className="srs-split-tune"
              aria-label={t("review.tune_aria")}
              disabled={submitting}
            >
              <span>{t("review.tune")}</span>
              <Icon name="chevron-down" className="icon-sm" />
            </Popover.Trigger>
            <Popover.Content
              role="dialog"
              className="srs-tune-menu"
              ariaLabel={t("review.tune_aria")}
            >
              {({ close }) => (
                <div className="srs-tune-list" role="menu">
                  {ALL_RATINGS.map(({ key, shortcut }) => {
                    const capped = key === "easy" && easyCapped;
                    const checked = effectiveRating === key && !capped;
                    return (
                      <button
                        key={key}
                        type="button"
                        role="menuitemradio"
                        className="srs-tune-item"
                        aria-checked={checked}
                        disabled={capped || submitting}
                        onClick={() => {
                          if (capped) {
                            return;
                          }
                          onStageRating(key);
                          close();
                        }}
                      >
                        <span className="srs-tune-key" aria-hidden="true">
                          {shortcut}
                        </span>
                        <span>{t(`review.rating_${key}`)}</span>
                        <span className="srs-tune-iv">
                          {capped ? t("review.capped") : getIntervalLabel(key)}
                        </span>
                        <span className="srs-tune-check-spacer" aria-hidden="true">
                          {checked && <Icon name="check" className="icon-sm" />}
                        </span>
                      </button>
                    );
                  })}
                </div>
              )}
            </Popover.Content>
          </Popover>
        </div>
      </div>

      <div className="srs-tray-collapse" data-open={showGradeTuning ? "true" : "false"}>
        <div className="srs-tray-inner">{showGradeTuning && renderInlineStrip(4)}</div>
      </div>
    </>
  );
}
