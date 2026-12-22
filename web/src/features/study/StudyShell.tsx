import type {
  PatchStudySessionSettingsDTO,
  StudyMeaningStrictness,
  StudyModality,
  StudyOkuriganaMode,
  StudyReadingStrictness,
  StudySessionProgressDTO,
  StudySessionSettingsDTO,
} from "@momiji/core/api";
import { formatStudyProgress } from "@momiji/core/study";
import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { Button, EntityStamp, Icon, Popover, SegmentedControl } from "../../ui";

export interface StudyShellProps {
  progress?: StudySessionProgressDTO;
  settings?: StudySessionSettingsDTO;
  savingSettings?: boolean;
  showEndPractice?: boolean;
  hasWritingCards?: boolean;
  snapAcceptedStrokes?: boolean;
  focusCanvasActive?: boolean;
  legendOpen?: boolean;
  onLegendOpenChange?: (open: boolean) => void;
  onUpdateSettings?: (patch: PatchStudySessionSettingsDTO) => void;
  onSnapAcceptedStrokesChange?: (next: boolean) => void;
  onRequestEndPractice?: () => void;
  children: ReactNode;
}

/**
 * Distraction-free practice shell mounted outside `AppShell`:
 * WaniKani-style Home link, centered tabular progress, Typed/Flip toggle,
 * Settings popover, and Entity Legend & Shortcuts `(i)` popover.
 */
export function StudyShell({
  progress,
  settings,
  savingSettings = false,
  showEndPractice = false,
  hasWritingCards = false,
  snapAcceptedStrokes = true,
  focusCanvasActive = false,
  legendOpen,
  onLegendOpenChange,
  onUpdateSettings,
  onSnapAcceptedStrokesChange,
  onRequestEndPractice,
  children,
}: StudyShellProps) {
  const { t } = useTranslation(["study", "common"]);
  const progressText = progress ? formatStudyProgress(progress) : "";
  const isFlip = settings?.modality === "flip";

  const modalityLabel = isFlip
    ? t("settings.modality.flip", { ns: "study" })
    : t("settings.modality.typed", { ns: "study" });

  const handleToggleModality = () => {
    if (!settings || !onUpdateSettings || savingSettings) {
      return;
    }
    const next: StudyModality = settings.modality === "flip" ? "typed" : "flip";
    onUpdateSettings({ modality: next });
  };

  const legendTitle = t("legend.title", { ns: "study" });

  return (
    <div className="study-shell">
      <header className="study-topbar" inert={focusCanvasActive || undefined}>
        <div className="study-topbar-start">
          <Link to="/" className="study-icon-btn" aria-label={t("nav.home", { ns: "common" })}>
            <Icon name="home" className="icon-sm" />
          </Link>
        </div>

        <div className="study-topbar-center">
          {progress && (
            <span className="study-progress-count">
              <span className="visually-hidden">
                {t("session.progress_label", { ns: "study" })}:{" "}
              </span>
              {progressText}
            </span>
          )}
        </div>

        <div className="study-topbar-end">
          {settings && onUpdateSettings && (
            <button
              type="button"
              className="study-modality-btn"
              aria-pressed={isFlip}
              disabled={savingSettings}
              aria-label={`${t("settings.modality_label", { ns: "study" })}: ${modalityLabel}`}
              onClick={handleToggleModality}
            >
              <Icon name={isFlip ? "flip-card" : "keyboard"} className="icon-sm" />
              <span className="study-modality-label">{modalityLabel}</span>
            </button>
          )}

          {settings && onUpdateSettings && (
            <Popover align="end" placement="bottom">
              <Popover.Trigger
                className="study-icon-btn"
                aria-label={t("actions.settings", { ns: "study" })}
              >
                <Icon name="settings" className="icon-sm" />
              </Popover.Trigger>
              <Popover.Content
                role="dialog"
                ariaLabel={t("settings.title", { ns: "study" })}
                size="wide"
                className="study-popover-panel"
              >
                {({ close }) => (
                  <>
                    <div className="study-popover-head">
                      <h2 className="study-popover-title">
                        {t("settings.title", { ns: "study" })}
                      </h2>
                      <Popover.Close
                        className="study-icon-btn"
                        aria-label={t("actions.close", { ns: "study" })}
                      >
                        <Icon name="close" className="icon-sm" />
                      </Popover.Close>
                    </div>

                    <div className="study-popover-body">
                      <div className="study-setting-group">
                        <span className="study-setting-label">
                          {t("settings.modality_label", { ns: "study" })}
                        </span>
                        <SegmentedControl<StudyModality>
                          ariaLabel={t("settings.modality_label", { ns: "study" })}
                          size="sm"
                          disabled={savingSettings}
                          value={settings.modality}
                          onChange={(value) => onUpdateSettings({ modality: value })}
                          options={[
                            {
                              value: "typed",
                              label: t("settings.modality.typed", { ns: "study" }),
                              icon: "keyboard",
                            },
                            {
                              value: "flip",
                              label: t("settings.modality.flip", { ns: "study" }),
                              icon: "flip-card",
                            },
                          ]}
                        />
                      </div>

                      <div className="study-setting-group">
                        <span className="study-setting-label">
                          {t("settings.meaning_strictness_label", { ns: "study" })}
                        </span>
                        <SegmentedControl<StudyMeaningStrictness>
                          ariaLabel={t("settings.meaning_strictness_label", { ns: "study" })}
                          size="sm"
                          disabled={savingSettings}
                          value={settings.meaningStrictness}
                          onChange={(value) => onUpdateSettings({ meaningStrictness: value })}
                          options={[
                            {
                              value: "any_one",
                              label: t("settings.meaning_strictness.any", { ns: "study" }),
                            },
                            {
                              value: "all_shown",
                              label: t("settings.meaning_strictness.all_shown", { ns: "study" }),
                            },
                            {
                              value: "all_hidden",
                              label: t("settings.meaning_strictness.all_hidden", { ns: "study" }),
                            },
                          ]}
                        />
                      </div>

                      <div className="study-setting-group">
                        <span className="study-setting-label">
                          {t("settings.reading_strictness_label", { ns: "study" })}
                        </span>
                        <SegmentedControl<StudyReadingStrictness>
                          ariaLabel={t("settings.reading_strictness_label", { ns: "study" })}
                          size="sm"
                          disabled={savingSettings}
                          value={settings.readingStrictness}
                          onChange={(value) => onUpdateSettings({ readingStrictness: value })}
                          options={[
                            {
                              value: "count_shown",
                              label: t("settings.reading_strictness.count_shown", { ns: "study" }),
                            },
                            {
                              value: "count_hidden",
                              label: t("settings.reading_strictness.count_hidden", {
                                ns: "study",
                              }),
                            },
                          ]}
                        />
                      </div>

                      <div className="study-setting-group">
                        <span className="study-setting-label">
                          {t("settings.okurigana_mode_label", { ns: "study" })}
                        </span>
                        <SegmentedControl<StudyOkuriganaMode>
                          ariaLabel={t("settings.okurigana_mode_label", { ns: "study" })}
                          size="sm"
                          disabled={savingSettings}
                          value={settings.okuriganaMode}
                          onChange={(value) => onUpdateSettings({ okuriganaMode: value })}
                          options={[
                            {
                              value: "guided",
                              label: t("settings.okurigana_mode.guided", { ns: "study" }),
                            },
                            {
                              value: "strict",
                              label: t("settings.okurigana_mode.strict", { ns: "study" }),
                            },
                          ]}
                        />
                      </div>

                      {hasWritingCards && onSnapAcceptedStrokesChange && (
                        <label className="check-row">
                          <input
                            type="checkbox"
                            checked={snapAcceptedStrokes}
                            onChange={(event) => onSnapAcceptedStrokesChange(event.target.checked)}
                          />
                          <span>{t("writing.snap_strokes", { ns: "study" })}</span>
                        </label>
                      )}

                      {savingSettings && (
                        <p className="study-setting-status" role="status">
                          {t("settings.saving", { ns: "study" })}
                        </p>
                      )}

                      {showEndPractice && onRequestEndPractice && (
                        <>
                          <Popover.Divider />
                          <Button
                            variant="danger-ghost"
                            leadingIcon="log-out"
                            onClick={() => {
                              close();
                              onRequestEndPractice();
                            }}
                          >
                            {t("actions.end_practice", { ns: "study" })}
                          </Button>
                        </>
                      )}
                    </div>
                  </>
                )}
              </Popover.Content>
            </Popover>
          )}

          <Popover
            align="end"
            placement="bottom"
            open={legendOpen}
            onOpenChange={onLegendOpenChange}
          >
            <Popover.Trigger className="study-icon-btn" aria-label={legendTitle}>
              <Icon name="info" className="icon-sm" />
            </Popover.Trigger>
            <Popover.Content
              role="dialog"
              ariaLabel={legendTitle}
              size="wide"
              className="study-popover-panel"
            >
              <div className="study-popover-head">
                <h2 className="study-popover-title">{legendTitle}</h2>
                <Popover.Close
                  className="study-icon-btn"
                  aria-label={t("actions.close", { ns: "study" })}
                >
                  <Icon name="close" className="icon-sm" />
                </Popover.Close>
              </div>
              <div className="study-popover-body">
                <ul className="study-legend-list">
                  <li className="study-legend-item" data-entity="radical">
                    <EntityStamp kind="radical" size="sm" decorative />
                    <span>{t("entity.radical", { ns: "common" })}</span>
                  </li>
                  <li className="study-legend-item" data-entity="kanji">
                    <EntityStamp kind="kanji" size="sm" decorative />
                    <span>{t("entity.kanji", { ns: "common" })}</span>
                  </li>
                  <li className="study-legend-item" data-entity="vocab">
                    <EntityStamp kind="vocab" size="sm" decorative />
                    <span>{t("entity.vocab", { ns: "common" })}</span>
                  </li>
                  <li className="study-legend-item study-legend-item--phonetic">
                    <Icon name="rikusho-phonetic" className="icon-sm" />
                    <span>{t("cards.phonetic_source", { ns: "study" })}</span>
                  </li>
                </ul>

                <Popover.Divider />

                <dl className="study-shortcut-list">
                  <dt>
                    <kbd className="study-kbd">Enter</kbd>
                  </dt>
                  <dd>
                    {t("actions.submit", { ns: "study" })} /{" "}
                    {t("actions.next_card", { ns: "study" })}
                  </dd>
                  <dt>
                    <kbd className="study-kbd">Enter</kbd>
                    <span aria-hidden="true">× 2</span>
                    <span className="visually-hidden"> × 2</span>
                  </dt>
                  <dd>{t("actions.dont_know", { ns: "study" })}</dd>
                  <dt>
                    <kbd className="study-kbd">Space</kbd>
                  </dt>
                  <dd>{t("actions.reveal_answer", { ns: "study" })}</dd>
                  <dt>
                    <kbd className="study-kbd">I</kbd>
                  </dt>
                  <dd>{legendTitle}</dd>
                  {hasWritingCards && (
                    <>
                      <dt>
                        <kbd className="study-kbd">{t("legend.key_hint", { ns: "study" })}</kbd>
                      </dt>
                      <dd>{t("legend.shortcut_hint", { ns: "study" })}</dd>
                      <dt>
                        <kbd className="study-kbd">{t("legend.key_undo", { ns: "study" })}</kbd>
                      </dt>
                      <dd>{t("legend.shortcut_undo", { ns: "study" })}</dd>
                      <dt>
                        <kbd className="study-kbd">{t("legend.key_clear", { ns: "study" })}</kbd>
                      </dt>
                      <dd>{t("legend.shortcut_clear", { ns: "study" })}</dd>
                      <dt>
                        <kbd className="study-kbd">{t("legend.key_focus", { ns: "study" })}</kbd>
                      </dt>
                      <dd>{t("legend.shortcut_focus", { ns: "study" })}</dd>
                    </>
                  )}
                </dl>
              </div>
            </Popover.Content>
          </Popover>
        </div>
      </header>

      <main id="study-main" className="study-main">
        {children}
      </main>
    </div>
  );
}
