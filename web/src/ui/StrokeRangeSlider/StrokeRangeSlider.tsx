import "./StrokeRangeSlider.css";
import { type ChangeEvent, useEffect, useRef } from "react";

export interface StrokeRangeSliderProps {
  minBound?: number;
  maxBound?: number;
  minValue: number | undefined;
  maxValue: number | undefined;
  minAriaLabel: string;
  maxAriaLabel: string;
  rangeSummary: string;
  onChange: (nextMin: number | undefined, nextMax: number | undefined) => void;
}

export function StrokeRangeSlider({
  minBound = 1,
  maxBound = 30,
  minValue,
  maxValue,
  minAriaLabel,
  maxAriaLabel,
  rangeSummary,
  onChange,
}: StrokeRangeSliderProps) {
  const trackWrapRef = useRef<HTMLDivElement | null>(null);

  const effectiveMin = Math.max(minBound, Math.min(maxBound, minValue ?? minBound));
  const effectiveMax = Math.max(effectiveMin, Math.min(maxBound, maxValue ?? maxBound));

  const span = Math.max(1, maxBound - minBound);
  const startPct = ((effectiveMin - minBound) / span) * 100;
  const endPct = ((effectiveMax - minBound) / span) * 100;

  useEffect(() => {
    const el = trackWrapRef.current;
    if (!el) {
      return;
    }
    el.style.setProperty("--range-start", `${startPct}%`);
    el.style.setProperty("--range-end", `${endPct}%`);
  }, [startPct, endPct]);

  const emitRange = (nextMin: number, nextMax: number) => {
    if (nextMin <= minBound && nextMax >= maxBound) {
      onChange(undefined, undefined);
      return;
    }
    onChange(nextMin > minBound ? nextMin : undefined, nextMax < maxBound ? nextMax : undefined);
  };

  const handleMinChange = (event: ChangeEvent<HTMLInputElement>) => {
    const parsed = Number.parseInt(event.target.value, 10);
    if (Number.isNaN(parsed)) {
      return;
    }
    const nextMin = Math.max(minBound, Math.min(parsed, effectiveMax));
    emitRange(nextMin, effectiveMax);
  };

  const handleMaxChange = (event: ChangeEvent<HTMLInputElement>) => {
    const parsed = Number.parseInt(event.target.value, 10);
    if (Number.isNaN(parsed)) {
      return;
    }
    const nextMax = Math.min(maxBound, Math.max(parsed, effectiveMin));
    emitRange(effectiveMin, nextMax);
  };

  return (
    <div className="stroke-range-slider">
      <div className="stroke-range-header">
        <span className="stroke-range-summary">{rangeSummary}</span>
      </div>

      <div ref={trackWrapRef} className="stroke-range-track-wrap">
        <div className="stroke-range-track" aria-hidden="true">
          <div className="stroke-range-fill" />
        </div>

        <input
          type="range"
          className="stroke-range-input stroke-range-input-min"
          min={minBound}
          max={maxBound}
          step={1}
          value={effectiveMin}
          aria-label={minAriaLabel}
          data-priority={effectiveMin >= maxBound - 2 ? "high" : undefined}
          onChange={handleMinChange}
        />

        <input
          type="range"
          className="stroke-range-input stroke-range-input-max"
          min={minBound}
          max={maxBound}
          step={1}
          value={effectiveMax}
          aria-label={maxAriaLabel}
          onChange={handleMaxChange}
        />
      </div>

      <div className="stroke-range-ticks" aria-hidden="true">
        <span>{minBound}</span>
        <span>{maxBound}</span>
      </div>
    </div>
  );
}
