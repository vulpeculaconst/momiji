import "./srs.css";
import { useStrokePractice } from "@momiji/react/writing";
import { useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { Button, Icon, Popover, StrokeCanvas, type StrokeCanvasGuidePath } from "../../ui";

export type TraceGuidanceMode = "guided" | "ghost" | "free";

const TRACE_MODES: readonly TraceGuidanceMode[] = ["guided", "ghost", "free"];
const MAX_DOT_PROGRESS_STROKES = 14;

export interface GuidedStrokeTraceProps {
  character: string;
  strokePaths: readonly string[];
  snapAcceptedStrokes?: boolean;
}

/**
 * Interactive guided kanji stroke practice surface shared between Lesson Intro and Review Back.
 * Pairs a compact `Guided ▾` Top-Layer selector (`Guided | Ghost | Free`) with dots-only progress
 * (`<= 14` strokes; compact `N / M` counter for `> 14`), `Step`, `Undo`, and `Clear`.
 */
export function GuidedStrokeTrace({
  character,
  strokePaths,
  snapAcceptedStrokes = true,
}: GuidedStrokeTraceProps) {
  const { t } = useTranslation("srs");
  const [trackedKey, setTrackedKey] = useState(() => `${character}:${strokePaths.length}`);
  const [traceMode, setTraceMode] = useState<TraceGuidanceMode>("guided");

  const cleanedPaths = useMemo(
    () => strokePaths.map((path) => path.trim()).filter((path) => path.length > 0),
    [strokePaths],
  );

  const resetKey = `${character}:${cleanedPaths.length}`;
  if (trackedKey !== resetKey) {
    setTrackedKey(resetKey);
    setTraceMode("guided");
  }

  const practice = useStrokePractice({
    strokePaths: cleanedPaths,
    autoGhostAfterMisses: 2,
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

  const currentCanonical = !practice.isCompleted
    ? (practice.canonicalStrokes[practice.currentStrokeIndex] ?? null)
    : null;

  const guidePaths = useMemo<StrokeCanvasGuidePath[]>(() => {
    const guides: StrokeCanvasGuidePath[] = [];
    if (traceMode === "guided") {
      for (let i = practice.currentStrokeIndex; i < practice.canonicalStrokes.length; i++) {
        const stroke = practice.canonicalStrokes[i];
        if (!stroke) {
          continue;
        }
        guides.push({
          key: `guide-${String(i)}`,
          d: stroke.path,
          emphasis: i === practice.currentStrokeIndex ? "next" : "faint",
        });
      }
      return guides;
    }

    if (traceMode === "ghost") {
      for (let i = practice.currentStrokeIndex; i < practice.canonicalStrokes.length; i++) {
        const stroke = practice.canonicalStrokes[i];
        if (!stroke) {
          continue;
        }
        guides.push({
          key: `ghost-${String(i)}`,
          d: stroke.path,
          emphasis: "faint",
        });
      }
      return guides;
    }

    if (practice.activeHintStroke) {
      guides.push({
        key: `hint-${String(practice.activeHintStroke.index)}`,
        d: practice.activeHintStroke.path,
        emphasis: "next",
      });
    }
    return guides;
  }, [
    practice.activeHintStroke,
    practice.canonicalStrokes,
    practice.currentStrokeIndex,
    traceMode,
  ]);

  const startDot =
    traceMode === "guided"
      ? (currentCanonical?.points[0] ?? null)
      : (practice.activeHintStroke?.points[0] ?? null);

  const modeLabel = t(`trace.mode_${traceMode}`);
  const totalStrokes = practice.totalStrokes;
  const acceptedCount = practice.acceptedStrokes.length;
  const currentStrokeNumber = Math.min(totalStrokes, acceptedCount + 1);
  const showDots = totalStrokes <= MAX_DOT_PROGRESS_STROKES;

  const liveStatus = practice.isCompleted
    ? t("trace.stroke_complete_aria", { mode: modeLabel, total: totalStrokes })
    : t("trace.stroke_progress_aria", {
        mode: modeLabel,
        current: currentStrokeNumber,
        total: totalStrokes,
      });

  const handleStep = () => {
    if (!currentCanonical || currentCanonical.points.length === 0) {
      return;
    }
    const first = currentCanonical.points[0];
    if (!first) {
      return;
    }
    practice.beginStroke(first);
    if (currentCanonical.points.length > 1) {
      practice.appendPoints(currentCanonical.points.slice(1));
    }
    practice.endStroke();
  };

  return (
    <div className="srs-trace-wrap">
      <div className="srs-trace-canvas-box">
        <StrokeCanvas
          viewBox={practice.viewBox}
          guidePaths={guidePaths}
          startDot={startDot}
          acceptedStrokes={acceptedStrokes}
          snapAcceptedStrokes={snapAcceptedStrokes}
          activePoints={practice.activePoints}
          rejectedPoints={practice.rejectedStroke?.points ?? null}
          rejectedAttemptId={practice.rejectedStroke?.attemptId}
          disabled={practice.isCompleted}
          aria-label={liveStatus}
          onBeginStroke={practice.beginStroke}
          onAppendPoint={practice.appendPoint}
          onEndStroke={practice.endStroke}
          onCancelStroke={practice.cancelStroke}
        />
      </div>

      {showDots ? (
        <div className="srs-trace-dots" aria-hidden="true">
          {Array.from({ length: totalStrokes }, (_, idx) => {
            const state =
              idx < acceptedCount
                ? "done"
                : idx === practice.currentStrokeIndex && !practice.isCompleted
                  ? "active"
                  : "pending";
            return (
              <span key={`dot-${String(idx)}`} className="srs-stroke-dot" data-state={state} />
            );
          })}
        </div>
      ) : (
        <p className="srs-trace-counter" aria-hidden="true">
          {acceptedCount} / {totalStrokes}
        </p>
      )}

      <p className="visually-hidden" role="status" aria-live="polite">
        {liveStatus}
      </p>

      <div className="srs-trace-tools">
        <Popover align="start">
          <Popover.Trigger
            className="btn btn-secondary btn-sm srs-trace-mode-btn"
            aria-label={`${t("trace.mode_label")}: ${modeLabel}`}
          >
            <span>{modeLabel}</span>
            <Icon name="chevron-down" className="icon-sm" />
          </Popover.Trigger>
          <Popover.Content
            role="dialog"
            className="srs-trace-menu"
            ariaLabel={t("trace.mode_label")}
          >
            {({ close }) => (
              <div role="menu">
                {TRACE_MODES.map((mode) => {
                  const selected = mode === traceMode;
                  return (
                    <button
                      key={mode}
                      type="button"
                      role="menuitemradio"
                      aria-checked={selected}
                      className="srs-trace-menu-item"
                      onClick={() => {
                        setTraceMode(mode);
                        close();
                      }}
                    >
                      <span className="srs-trace-menu-copy">
                        <span className="srs-trace-menu-label">{t(`trace.mode_${mode}`)}</span>
                        <span className="srs-trace-menu-hint">{t(`trace.mode_${mode}_hint`)}</span>
                      </span>
                      <span className="srs-trace-menu-check" aria-hidden="true">
                        {selected && <Icon name="check" className="icon-sm" />}
                      </span>
                    </button>
                  );
                })}
              </div>
            )}
          </Popover.Content>
        </Popover>

        <Button variant="secondary" size="sm" disabled={practice.isCompleted} onClick={handleStep}>
          {t("trace.step")}
        </Button>

        <Button variant="ghost" size="sm" disabled={!practice.canUndo} onClick={practice.undo}>
          {t("trace.undo")}
        </Button>

        <Button variant="ghost" size="sm" disabled={!practice.canClear} onClick={practice.clear}>
          {t("trace.clear")}
        </Button>
      </div>
    </div>
  );
}
