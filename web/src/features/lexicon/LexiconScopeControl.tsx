import { buildLexiconScopeSwitchPath, type LexiconScope } from "@momiji/core/lexicon";
import { useId, useMemo } from "react";
import { useTranslation } from "react-i18next";
import { useNavigate, useSearchParams } from "react-router";
import { SegmentedControl, type SegmentedControlOption } from "../../ui";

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
          void navigate(buildLexiconScopeSwitchPath(value, nextScope, searchParams));
        }}
      />
    </div>
  );
}
