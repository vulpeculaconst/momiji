import type { LexiconScope } from "@momiji/core/lexicon";
import { useId, useMemo } from "react";
import { useTranslation } from "react-i18next";
import { useNavigate, useSearchParams } from "react-router";
import { SegmentedControl, type SegmentedControlOption } from "../../ui";

const DIGITS_ONLY_RE = /^\d+$/;

function parseIntBound(raw: string | null, min: number, max: number): number | undefined {
  if (!raw) {
    return undefined;
  }
  const trimmed = raw.trim();
  if (!DIGITS_ONLY_RE.test(trimmed)) {
    return undefined;
  }
  const value = Number.parseInt(trimmed, 10);
  return value >= min && value <= max ? value : undefined;
}

function resolveSingleStroke(
  currentScope: LexiconScope,
  params: URLSearchParams,
): number | undefined {
  if (currentScope === "kanji") {
    const min = parseIntBound(params.get("minStrokes"), 1, 64);
    const max = parseIntBound(params.get("maxStrokes"), 1, 64);
    return min !== undefined && max !== undefined && min === max ? min : undefined;
  }
  return parseIntBound(params.get("strokes"), 1, 64);
}

function buildScopeHref(
  currentScope: LexiconScope,
  nextScope: LexiconScope,
  currentParams: URLSearchParams,
): string {
  const nextParams = new URLSearchParams();
  const q = currentParams.get("q")?.trim();
  if (q) {
    nextParams.set("q", q);
  }

  const singleStroke = resolveSingleStroke(currentScope, currentParams);
  if (singleStroke !== undefined) {
    if (nextScope === "all") {
      nextParams.set("strokes", String(singleStroke));
    } else if (nextScope === "kanji") {
      nextParams.set("minStrokes", String(singleStroke));
      nextParams.set("maxStrokes", String(singleStroke));
    } else if (nextScope === "radicals" && singleStroke <= 32) {
      nextParams.set("strokes", String(singleStroke));
    }
  }

  const basePath =
    nextScope === "all"
      ? "/lexicon"
      : nextScope === "kanji"
        ? "/lexicon/kanji"
        : "/lexicon/radicals";
  const search = nextParams.toString();
  return search ? `${basePath}?${search}` : basePath;
}

export interface LexiconScopeControlProps {
  value: LexiconScope;
}

/** Segmented scope switcher (`All | Kanji | Radicals`) preserving search query & single-stroke filters. */
export function LexiconScopeControl({ value }: LexiconScopeControlProps) {
  const { t } = useTranslation("lexicon");
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const labelId = useId();

  const options = useMemo<readonly SegmentedControlOption<LexiconScope>[]>(
    () => [
      { value: "all", label: t("scopes.all") },
      { value: "kanji", label: t("scopes.kanji") },
      { value: "radicals", label: t("scopes.radicals") },
    ],
    [t],
  );

  return (
    <div className="lexicon-rail-group">
      <span id={labelId} className="lexicon-field-label">
        {t("scopes.label")}
      </span>
      <SegmentedControl
        ariaLabelledBy={labelId}
        size="sm"
        className="lexicon-scope-control"
        options={options}
        value={value}
        onChange={(nextScope) => {
          if (nextScope === value) {
            return;
          }
          void navigate(buildScopeHref(value, nextScope, searchParams));
        }}
      />
    </div>
  );
}
