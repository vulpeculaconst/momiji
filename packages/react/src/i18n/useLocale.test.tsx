import { createI18nInstance } from "@momiji/core/i18n";
import { cleanup, renderHook } from "@testing-library/react";
import type { ReactNode } from "react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, describe, expect, it } from "vitest";
import { useLocale } from "./useLocale.js";

type ProviderI18n = Parameters<typeof I18nextProvider>[0]["i18n"];

function TestI18nWrapper({ i18n, children }: { i18n: ProviderI18n; children: ReactNode }) {
  return <I18nextProvider i18n={i18n}>{children}</I18nextProvider>;
}

describe("useLocale", () => {
  afterEach(() => {
    cleanup();
  });

  it("returns the active supported locale and falls back to en for unsupported languages", async () => {
    const deI18n = await createI18nInstance({
      lng: "de",
      plugins: [initReactI18next],
    });
    const deHook = renderHook(() => useLocale(), {
      wrapper: ({ children }) => <TestI18nWrapper i18n={deI18n}>{children}</TestI18nWrapper>,
    });
    expect(deHook.result.current).toBe("de");

    const fallbackI18n = await createI18nInstance({
      lng: "en",
      plugins: [initReactI18next],
    });
    await fallbackI18n.changeLanguage("fr");
    const enHook = renderHook(() => useLocale(), {
      wrapper: ({ children }) => <TestI18nWrapper i18n={fallbackI18n}>{children}</TestI18nWrapper>,
    });
    expect(enHook.result.current).toBe("en");
  });
});
