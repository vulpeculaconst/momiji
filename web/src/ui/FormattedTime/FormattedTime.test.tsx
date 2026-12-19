import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { cleanup, render } from "@testing-library/react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, describe, expect, it } from "vitest";
import { axe } from "vitest-axe";
import { FormattedTime, formatAbsoluteTime } from "./FormattedTime";

describe("FormattedTime", () => {
  afterEach(() => {
    cleanup();
  });

  it("formats absolute, relative, and hybrid auto timestamps inside <time dateTime>", async () => {
    const i18n = await createI18nInstance({
      lng: "en",
      plugins: [initReactI18next],
    });

    const recentIso = "2026-12-13T10:00:00Z";
    const olderIso = "2026-12-01T10:00:00Z";
    const nowMs = Date.parse("2026-12-13T12:00:00Z");

    const { container } = render(
      <I18nextProvider i18n={i18n}>
        <FormattedTime value={recentIso} mode="absolute" />
        <FormattedTime value={recentIso} mode="relative" nowMs={nowMs} />
        <FormattedTime value={recentIso} mode="auto" nowMs={nowMs} />
        <FormattedTime value={olderIso} mode="auto" nowMs={nowMs} />
      </I18nextProvider>,
    );

    const times = container.querySelectorAll("time");
    expect(times).toHaveLength(4);

    // Absolute mode sets datetime without relative title.
    expect(times[0]).toHaveAttribute("datetime", recentIso);
    expect(times[0]).not.toHaveAttribute("title");
    expect(times[0]?.textContent).toBe(formatAbsoluteTime(recentIso, "en"));

    // Relative mode sets datetime, human-readable relative label, and absolute title tooltip.
    expect(times[1]).toHaveAttribute("datetime", recentIso);
    expect(times[1]).toHaveAttribute("title", formatAbsoluteTime(recentIso, "en"));
    expect(times[1]?.textContent).toMatch(/2 hours ago/);

    // Auto mode uses relative format with title inside the 7-day window.
    expect(times[2]).toHaveAttribute("datetime", recentIso);
    expect(times[2]).toHaveAttribute("title", formatAbsoluteTime(recentIso, "en"));
    expect(times[2]?.textContent).toMatch(/2 hours ago/);

    // Auto mode falls back to absolute format outside the 7-day window.
    expect(times[3]).toHaveAttribute("datetime", olderIso);
    expect(times[3]).not.toHaveAttribute("title");
    expect(times[3]?.textContent).toBe(formatAbsoluteTime(olderIso, "en"));
  });

  it("passes vitest-axe across absolute, relative, and auto modes", async () => {
    const i18n = await createI18nInstance({
      lng: "en",
      plugins: [initReactI18next],
    });
    const recentIso = "2026-12-13T10:00:00Z";
    const nowMs = Date.parse("2026-12-13T12:00:00Z");

    const { container } = render(
      <I18nextProvider i18n={i18n}>
        <FormattedTime value={recentIso} mode="absolute" />
        <FormattedTime value={recentIso} mode="relative" nowMs={nowMs} />
        <FormattedTime value={recentIso} mode="auto" nowMs={nowMs} />
      </I18nextProvider>,
    );

    expect(await axe(container)).toHaveNoViolations();
  });
});
