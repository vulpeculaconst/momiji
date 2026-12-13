import "./LocaleSwitcher.css";
import { isSupportedLocale, type LocaleCode, SUPPORTED_LOCALES } from "@momiji/core/i18n";
import { useTranslation } from "react-i18next";

export function LocaleSwitcher() {
  const { i18n, t } = useTranslation("common");
  if (SUPPORTED_LOCALES.length <= 1) {
    return null;
  }

  const current: LocaleCode = isSupportedLocale(i18n.resolvedLanguage)
    ? i18n.resolvedLanguage
    : "en";

  const handleSelect = (code: LocaleCode) => {
    if (code !== current) {
      void i18n.changeLanguage(code);
    }
  };

  return (
    <div className="locale-switcher">
      {/* biome-ignore lint/a11y/useSemanticElements: segmented button group rather than a form fieldset */}
      <div className="locale-switcher-group" role="group" aria-label={t("locale.switch_label")}>
        {SUPPORTED_LOCALES.map((loc) => (
          <button
            key={loc.code}
            type="button"
            className="locale-btn"
            lang={loc.code}
            aria-label={`${loc.code.toUpperCase()} (${loc.nativeName})`}
            aria-current={loc.code === current ? "true" : undefined}
            onClick={() => handleSelect(loc.code)}
          >
            {loc.code.toUpperCase()}
          </button>
        ))}
      </div>
    </div>
  );
}
