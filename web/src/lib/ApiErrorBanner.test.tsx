import "@testing-library/jest-dom/vitest";
import { ApiError } from "@momiji/core/api";
import { createI18nInstance } from "@momiji/core/i18n";
import { cleanup, render, renderHook, screen } from "@testing-library/react";
import type { i18n as I18nInstance } from "i18next";
import type { ReactNode } from "react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, describe, expect, it } from "vitest";
import { ApiErrorBanner, useApiFieldError } from "./ApiErrorBanner";

function TestI18nWrapper({ i18n, children }: { i18n: I18nInstance; children: ReactNode }) {
  return <I18nextProvider i18n={i18n}>{children}</I18nextProvider>;
}

async function createI18n() {
  return createI18nInstance({
    lng: "en",
    plugins: [initReactI18next],
  });
}

describe("ApiErrorBanner and useApiFieldError", () => {
  afterEach(() => {
    cleanup();
  });

  it("renders a translated API error headline for non-validation failures", async () => {
    const i18n = await createI18n();
    const err = new ApiError({
      status: 401,
      code: "auth.invalid_credentials",
      message: "Invalid credentials",
    });

    render(
      <TestI18nWrapper i18n={i18n}>
        <ApiErrorBanner error={err} namespace="auth" />
      </TestI18nWrapper>,
    );

    const banner = screen.getByRole("alert");
    expect(banner).toHaveAttribute("data-tone", "error");
    expect(banner).toHaveTextContent(/incorrect|credentials|invalid/i);
  });

  it("suppresses the banner when all 422 validation fields are highlighted inline", async () => {
    const i18n = await createI18n();
    const err = new ApiError({
      status: 422,
      code: "validation.failed",
      message: "Validation failed",
      issues: [{ field: "username", code: "validation.required" }],
    });

    const { container } = render(
      <TestI18nWrapper i18n={i18n}>
        <ApiErrorBanner error={err} namespace="auth" highlightedFields={["username"]} />
      </TestI18nWrapper>,
    );
    expect(container.firstChild).toBeNull();
  });

  it("lists only unhighlighted validation issues when some fields are inline", async () => {
    const i18n = await createI18n();
    const err = new ApiError({
      status: 422,
      code: "validation.failed",
      message: "Validation failed",
      issues: [
        { field: "email", code: "auth.email_taken" },
        { field: "extra", code: "validation.required" },
        { code: "collections.forbidden_operation" },
      ],
    });

    render(
      <TestI18nWrapper i18n={i18n}>
        <ApiErrorBanner
          error={err}
          namespace={["collections", "common"]}
          highlightedFields={["email"]}
        />
      </TestI18nWrapper>,
    );

    const banner = screen.getByRole("alert");
    expect(banner.textContent).not.toContain("Please check");
    expect(banner).not.toHaveTextContent(/email/i);
    expect(banner).toHaveTextContent(/required/i);
  });

  it("renders null when error and inlineMessage are absent", async () => {
    const i18n = await createI18n();
    const { container } = render(
      <TestI18nWrapper i18n={i18n}>
        <ApiErrorBanner namespace="auth" />
      </TestI18nWrapper>,
    );
    expect(container.firstChild).toBeNull();
  });

  it("renders inlineMessage directly without requiring an ApiError", async () => {
    const i18n = await createI18n();
    render(
      <TestI18nWrapper i18n={i18n}>
        <ApiErrorBanner inlineMessage="Session timed out." />
      </TestI18nWrapper>,
    );

    expect(screen.getByRole("alert")).toHaveTextContent("Session timed out.");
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
});
