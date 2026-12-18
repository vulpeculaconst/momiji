import { ApiError } from "@momiji/core/api";
import { createI18nInstance } from "@momiji/core/i18n";
import { cleanup, renderHook } from "@testing-library/react";
import type { ReactNode } from "react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, describe, expect, it } from "vitest";
import { useApiFieldError } from "./useApiFieldError.js";

type ProviderI18n = Parameters<typeof I18nextProvider>[0]["i18n"];

function TestI18nWrapper({ i18n, children }: { i18n: ProviderI18n; children: ReactNode }) {
  return <I18nextProvider i18n={i18n}>{children}</I18nextProvider>;
}

async function createI18n() {
  return createI18nInstance({
    lng: "en",
    plugins: [initReactI18next],
  });
}

describe("useApiFieldError", () => {
  afterEach(() => {
    cleanup();
  });

  it("resolves per-field validation messages via useApiFieldError", async () => {
    const i18n = await createI18n();
    const err = new ApiError({
      status: 422,
      code: "validation.failed",
      message: "Validation failed",
      issues: [{ field: "email", code: "validation.required" }],
    });

    const { result } = renderHook(() => useApiFieldError("auth"), {
      wrapper: ({ children }) => <TestI18nWrapper i18n={i18n}>{children}</TestI18nWrapper>,
    });
    expect(result.current(err, "email")).toMatch(/required/i);
    expect(result.current(err, "other")).toBeUndefined();
  });

  it("supports array namespaces and falls back to common", async () => {
    const i18n = await createI18n();
    const err = new ApiError({
      status: 422,
      code: "validation.failed",
      message: "Validation failed",
      issues: [
        { field: "title", code: "validation.required" },
        { field: "email", code: "auth.email_taken" },
      ],
    });

    const { result } = renderHook(() => useApiFieldError(["collections", "auth"]), {
      wrapper: ({ children }) => <TestI18nWrapper i18n={i18n}>{children}</TestI18nWrapper>,
    });
    expect(result.current(err, "title")).toMatch(/required/i);
    expect(result.current(err, "email")).toBeTruthy();
    expect(result.current(new Error("boom"), "title")).toBeUndefined();
  });
});
