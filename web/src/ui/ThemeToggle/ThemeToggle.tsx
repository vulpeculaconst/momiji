import "./ThemeToggle.css";
import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import {
  COLOR_SCHEME_STORAGE_KEY,
  colorSchemeMetaContent,
  computeNextSchemeOverride,
  parseColorScheme,
  resolveEffectiveScheme,
  type ColorScheme,
} from "@momiji/core/theme";
import { Icon } from "../Icon/Icon";

function readStoredScheme(): ColorScheme | null {
  try {
    return parseColorScheme(localStorage.getItem(COLOR_SCHEME_STORAGE_KEY));
  } catch {
    return null;
  }
}

function writeStoredScheme(value: ColorScheme | null): void {
  try {
    if (value === null) {
      localStorage.removeItem(COLOR_SCHEME_STORAGE_KEY);
    } else {
      localStorage.setItem(COLOR_SCHEME_STORAGE_KEY, value);
    }
  } catch {
    // Ignore storage errors when site data is restricted.
  }
}

function getSystemScheme(): ColorScheme {
  if (typeof window === "undefined" || typeof window.matchMedia !== "function") {
    return "light";
  }
  return window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
}

function syncMeta(stored: ColorScheme | null): void {
  const meta = document.querySelector<HTMLMetaElement>('meta[name="color-scheme"]');
  if (meta) {
    meta.content = colorSchemeMetaContent(stored);
  }
}

export function ThemeToggle() {
  const { t } = useTranslation("common");
  const [stored, setStored] = useState<ColorScheme | null>(() => readStoredScheme());
  const [system, setSystem] = useState<ColorScheme>(() => getSystemScheme());

  const effective = resolveEffectiveScheme(stored, system);
  const isDark = effective === "dark";

  useEffect(() => {
    syncMeta(stored);
  }, [stored]);

  useEffect(() => {
    const mediaQuery =
      typeof window.matchMedia === "function"
        ? window.matchMedia("(prefers-color-scheme: dark)")
        : null;

    const onMediaChange = (event: MediaQueryListEvent) => {
      setSystem(event.matches ? "dark" : "light");
    };

    const onStorage = (event: StorageEvent) => {
      if (event.key === COLOR_SCHEME_STORAGE_KEY || event.key === null) {
        setStored(readStoredScheme());
      }
    };

    mediaQuery?.addEventListener("change", onMediaChange);
    window.addEventListener("storage", onStorage);
    return () => {
      mediaQuery?.removeEventListener("change", onMediaChange);
      window.removeEventListener("storage", onStorage);
    };
  }, []);

  const handleToggle = () => {
    const nextStored = computeNextSchemeOverride(stored, system);
    writeStoredScheme(nextStored);
    setStored(nextStored);
    syncMeta(nextStored);
  };

  return (
    <span className="theme-toggle">
      <button
        type="button"
        className="theme-toggle-btn"
        aria-label={t("theme.dark_label")}
        aria-pressed={isDark}
        data-scheme={effective}
        onClick={handleToggle}
      >
        <Icon name="sun" className="theme-icon theme-icon-sun" />
        <Icon name="moon" className="theme-icon theme-icon-moon" />
      </button>
    </span>
  );
}
