import "./KanjiWriteSection.css";
import type { KeyValueStorage } from "@momiji/core/storage";
import { resolveWritingGuideKnobs, type WritingPracticePreset } from "@momiji/core/study";
import { useStrokePractice, useWritingPreferences } from "@momiji/react/writing";
import { type KeyboardEvent, useId, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import {
  Button,
  Icon,
  Popover,
  SegmentedControl,
  type SegmentedControlOption,
  StrokeCanvas,
  Surface,
} from "../../ui";
import { StrokeOrderDiagram } from "./StrokeOrderDiagram";

const webWritingPrefsStorage: KeyValueStorage = {
  getItem: async (key) => {
    try {
      return localStorage.getItem(key);
    } catch {
      return null;
    }
  },
  setItem: async (key, value) => {
    try {
      localStorage.setItem(key, value);
    } catch {
      // Ignore storage errors when site data is restricted.
    }
  },
  removeItem: async (key) => {
    try {
      localStorage.removeItem(key);
    } catch {
      // Ignore storage errors when site data is restricted.
    }
  },
  clear: async () => {
    try {
      localStorage.clear();
    } catch {
      // Ignore storage errors when site data is restricted.
    }
  },
};

export interface KanjiWriteSectionProps {
  character: string;
  strokePaths: readonly string[];
}

/**
 * Expandable Hybrid C + B writing practice section wrapping {@link StrokeOrderDiagram}.
 * Stays collapsed to a calm single `Write` button until opened, revealing a recessed
 * practice studio beside the highlight-only stroke-order grid on desktop and above it on mobile.
 */
export function KanjiWriteSection({ character, strokePaths }: KanjiWriteSectionProps) {
  const { t } = useTranslation("lexicon");
  const wellId = useId();
  const toggleButtonRef = useRef<HTMLButtonElement | null>(null);
  const [isOpen, setIsOpen] = useState(false);
  const [isInfoOpen, setIsInfoOpen] = useState(false);
  const [preset, setPreset] = useState<WritingPracticePreset>("try");
  const [statusMessage, setStatusMessage] = useState("");

  const cleanedPaths = useMemo(
    () => strokePaths.map((path) => path.trim()).filter((path) => path.length > 0),
    [strokePaths],
  );

  const { preferences, setSnapAcceptedStrokes } = useWritingPreferences({
    storage: webWritingPrefsStorage,
  });

  const practice = useStrokePractice({
    strokePaths: cleanedPaths,
    onStrokeEvaluated: (evaluation, strokeIndex) => {
      const total = cleanedPaths.length;
      if (evaluation.accepted) {
        const nextCount = strokeIndex + 1;
        if (nextCount < total) {
          setStatusMessage(t("kanji_detail.write_status_accepted", { step: nextCount, total }));
        }
        return;
      }
      setStatusMessage(t(`kanji_detail.write_status_rejected_${evaluation.reason}`));
    },
    onComplete: ({ totalStrokes }) => {
      setStatusMessage(t("kanji_detail.write_status_completed", { total: totalStrokes }));
    },
  });

  const acceptedStrokes = useMemo(
    () =>
      practice.acceptedStrokes.map((stroke) => ({
        key: `${String(stroke.strokeIndex)}:${stroke.svgPath}`,
        svgPath: stroke.svgPath,
        drawnPoints: stroke.drawnPoints,
      })),
    [practice.acceptedStrokes],
  );

  const guideKnobs = useMemo(
    () =>
      resolveWritingGuideKnobs(preset, {
        strokes: practice.canonicalStrokes,
        currentStrokeIndex: practice.currentStrokeIndex,
        activeHintStroke: practice.activeHintStroke,
        isCompleted: practice.isCompleted,
      }),
    [
      preset,
      practice.canonicalStrokes,
      practice.currentStrokeIndex,
      practice.activeHintStroke,
      practice.isCompleted,
    ],
  );

  const presetOptions = useMemo<readonly SegmentedControlOption<WritingPracticePreset>[]>(
    () => [
      {
        value: "try",
        label: t("kanji_detail.write_preset_try"),
        title: t("kanji_detail.write_preset_try_tip"),
      },
      {
        value: "guided",
        label: t("kanji_detail.write_preset_guided"),
        title: t("kanji_detail.write_preset_guided_tip"),
      },
      {
        value: "trace",
        label: t("kanji_detail.write_preset_trace"),
        title: t("kanji_detail.write_preset_trace_tip"),
      },
    ],
    [t],
  );

  if (cleanedPaths.length === 0) {
    return null;
  }

  const canPractice = practice.totalStrokes > 0;
  const effectiveStatus =
    statusMessage ||
    (practice.isCompleted
      ? t("kanji_detail.write_status_completed", { total: practice.totalStrokes })
      : t("kanji_detail.write_status_ready", {
          step: practice.currentStrokeIndex + 1,
          total: practice.totalStrokes,
        }));

  const handleToggle = () => {
    setIsOpen((prev) => {
      const next = !prev;
      if (next) {
        setStatusMessage("");
      } else {
        setIsInfoOpen(false);
      }
      return next;
    });
  };

  const handleWellKeyDown = (event: KeyboardEvent<HTMLElement>) => {
    if (event.key !== "Escape" || event.defaultPrevented || isInfoOpen) {
      return;
    }
    event.stopPropagation();
    setIsOpen(false);
    toggleButtonRef.current?.focus();
  };

  const handleHint = () => {
    practice.requestHint();
    setStatusMessage(
      t("kanji_detail.write_status_hint", {
        step: practice.currentStrokeIndex + 1,
      }),
    );
  };

  const handleClear = () => {
    practice.clear();
    setStatusMessage(
      t("kanji_detail.write_status_ready", {
        step: 1,
        total: practice.totalStrokes,
      }),
    );
  };

  const headerAction = canPractice ? (
    <Button
      ref={toggleButtonRef}
      variant="secondary"
      size="sm"
      leadingIcon={isOpen ? "close" : "pencil"}
      aria-expanded={isOpen}
      aria-controls={wellId}
      onClick={handleToggle}
    >
      {isOpen ? t("kanji_detail.write_close") : t("kanji_detail.write_open")}
    </Button>
  ) : null;

  const panel = isOpen ? (
    <Surface
      id={wellId}
      variant="well"
      tone="recessed"
      padding="none"
      radius="squircle"
      className="kanji-write-well"
      onKeyDown={handleWellKeyDown}
    >
      <div className="kanji-write-studio">
        <div className="kanji-write-mode-row">
          <SegmentedControl
            ariaLabel={t("kanji_detail.write_preset_label")}
            size="sm"
            value={preset}
            onChange={setPreset}
            options={presetOptions}
            className="kanji-write-mode-strip"
          />
          <Popover placement="bottom" align="end" open={isInfoOpen} onOpenChange={setIsInfoOpen}>
            <Popover.Trigger
              className="btn btn-ghost kanji-write-info-trigger"
              aria-label={t("kanji_detail.write_preset_info_aria")}
            >
              <Icon name="help-circle" className="icon-sm" />
            </Popover.Trigger>
            <Popover.Content
              ariaLabel={t("kanji_detail.write_preset_info_title")}
              className="kanji-write-info-popover"
            >
              <dl className="kanji-write-info-list">
                <div>
                  <dt>{t("kanji_detail.write_preset_try")}</dt>
                  <dd>{t("kanji_detail.write_preset_try_tip")}</dd>
                </div>
                <div>
                  <dt>{t("kanji_detail.write_preset_guided")}</dt>
                  <dd>{t("kanji_detail.write_preset_guided_tip")}</dd>
                </div>
                <div>
                  <dt>{t("kanji_detail.write_preset_trace")}</dt>
                  <dd>{t("kanji_detail.write_preset_trace_tip")}</dd>
                </div>
              </dl>
            </Popover.Content>
          </Popover>
        </div>

        <div className="kanji-write-canvas-wrap">
          <StrokeCanvas
            viewBox={practice.viewBox}
            guidePaths={guideKnobs.guidePaths}
            startDot={guideKnobs.startDot}
            acceptedStrokes={acceptedStrokes}
            snapAcceptedStrokes={preferences.snapAcceptedStrokes}
            activePoints={practice.activePoints}
            rejectedPoints={practice.rejectedStroke?.points ?? null}
            rejectedAttemptId={practice.rejectedStroke?.attemptId}
            disabled={practice.isCompleted}
            aria-label={t("kanji_detail.write_canvas_aria", { character })}
            onBeginStroke={practice.beginStroke}
            onAppendPoint={practice.appendPoint}
            onEndStroke={practice.endStroke}
            onCancelStroke={practice.cancelStroke}
          />
          <span className="kanji-write-counter" aria-hidden="true">
            {practice.acceptedStrokes.length} / {practice.totalStrokes}
          </span>
          {practice.isCompleted && (
            <span className="kanji-write-complete-badge" aria-hidden="true">
              <Icon name="check" className="icon-sm" />
              <span>{t("kanji_detail.write_completed")}</span>
            </span>
          )}
        </div>

        <div className="btn-strip kanji-write-strip">
          <button
            type="button"
            title={t("kanji_detail.write_hint_tip")}
            disabled={guideKnobs.isHintRedundant}
            onClick={handleHint}
          >
            {t("kanji_detail.write_hint")}
          </button>
          <button
            type="button"
            disabled={!practice.canClear}
            data-tone={practice.isCompleted ? "primary" : undefined}
            onClick={handleClear}
          >
            {practice.isCompleted
              ? t("kanji_detail.write_practice_again")
              : t("kanji_detail.write_clear")}
          </button>
        </div>

        <label className="check-row kanji-write-snap-row">
          <input
            type="checkbox"
            checked={preferences.snapAcceptedStrokes}
            onChange={(event) => setSnapAcceptedStrokes(event.target.checked)}
          />
          <span>{t("kanji_detail.write_snap_strokes")}</span>
        </label>

        <p className="visually-hidden" aria-live="polite">
          {effectiveStatus}
        </p>
      </div>
    </Surface>
  ) : null;

  return (
    <StrokeOrderDiagram
      character={character}
      strokePaths={cleanedPaths}
      headerAction={headerAction}
      panel={panel}
      practiceStep={
        isOpen && canPractice
          ? {
              currentStrokeIndex: practice.currentStrokeIndex,
              completedCount: practice.acceptedStrokes.length,
            }
          : undefined
      }
    />
  );
}
