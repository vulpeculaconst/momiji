import "@testing-library/jest-dom/vitest";
import { ApiError } from "@momiji/core/api";
import { createI18nInstance } from "@momiji/core/i18n";
import { cleanup, render, screen } from "@testing-library/react";
import type { ReactNode } from "react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, describe, expect, it } from "vitest";
import { axe } from "vitest-axe";
import { ApiErrorBanner } from "./ApiErrorBanner";

const XSS_PAYLOAD = "<img src=x onerror=alert(1)>";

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

describe("ApiErrorBanner", () => {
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

  it("renders server-supplied interpolation params and inline messages strictly as text", async () => {
    const i18n = await createI18n();
    const err = new ApiError({
      status: 422,
      code: "validation.failed",
      message: XSS_PAYLOAD,
      issues: [
        {
          field: "ttl",
          code: "admin.reset_link.invalid_ttl",
          params: { maxDuration: XSS_PAYLOAD },
        },
      ],
    });

    const { container } = render(
      <TestI18nWrapper i18n={i18n}>
        <ApiErrorBanner error={err} />
        <ApiErrorBanner inlineMessage={XSS_PAYLOAD} />
      </TestI18nWrapper>,
    );

    const banners = screen.getAllByRole("alert");
    expect(banners).toHaveLength(2);
    expect(banners[0]).toHaveTextContent(`and ${XSS_PAYLOAD}.`);
    expect(banners[1]).toHaveTextContent(XSS_PAYLOAD);
    expect(container.querySelector("img")).toBeNull();
    expect(container.querySelector("[style]")).toBeNull();
  });

  it("passes vitest-axe for headline, validation-issue, and inline-message error states", async () => {
    const i18n = await createI18n();
    const { container } = render(
      <TestI18nWrapper i18n={i18n}>
        <ApiErrorBanner
          error={new ApiError({ status: 500, code: "internal", message: "Internal" })}
          action={<button type="button">Retry</button>}
        />
        <ApiErrorBanner
          error={
            new ApiError({
              status: 422,
              code: "validation.failed",
              message: "Validation failed",
              issues: [
                { field: "a", code: "validation.required" },
                { field: "b", code: "validation.invalid" },
              ],
            })
          }
        />
        <ApiErrorBanner inlineMessage="Session timed out." surface="recessed" />
      </TestI18nWrapper>,
    );

    expect(screen.getAllByRole("alert")).toHaveLength(3);
    expect(await axe(container)).toHaveNoViolations();
  });
});
