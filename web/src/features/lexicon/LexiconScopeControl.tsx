import "./LexiconSearchHeader.css";
import { buildLexiconScopeSwitchPath, type LexiconScope } from "@momiji/core/lexicon";
import { useId, useMemo } from "react";
import { useTranslation } from "react-i18next";
import { useNavigate, useSearchParams } from "react-router";
import { SegmentedControl, type SegmentedControlOption } from "../../ui";

export interface LexiconScopeControlProps {
  value: LexiconScope;
  onScopeChange?: (nextScope: LexiconScope) => void;
}

/** Segmented scope switcher (`All | Kanji | Radicals`) preserving search query & single-stroke filters. */
export function LexiconScopeControl({ value, onScopeChange }: LexiconScopeControlProps) {
  const { t } = useTranslation("lexicon");
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const labelId = useId();

  const options = useMemo<readonly SegmentedControlOption<LexiconScope>[]>(
    () => [
      { value: "all", label: t("scopes.all") },
      { value: "kanji", label: t("scopes.kanji") },
      { value: "radicals", label: t("scopes.radicals") },
      { value: "vocab", label: t("scopes.vocab") },
    ],
    [t],
  );

  return (
    <div className="lexicon-scope-group">
      <span id={labelId} className="field-kicker lexicon-scope-label">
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
          if (onScopeChange) {
            onScopeChange(nextScope);
            return;
          }
          void navigate(buildLexiconScopeSwitchPath(value, nextScope, searchParams));
        }}
      />
    </div>
  );
}
