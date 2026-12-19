import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { LocaleSwitcher } from "./LocaleSwitcher";

describe("LocaleSwitcher", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("switches active locale and updates aria-current", async () => {
    const i18n = await createI18nInstance({
      lng: "en",
      plugins: [initReactI18next],
    });
    const changeSpy = vi.spyOn(i18n, "changeLanguage");

    render(
      <I18nextProvider i18n={i18n}>
        <LocaleSwitcher />
      </I18nextProvider>,
    );

    const group = screen.getByRole("group", { name: "Language" });
    expect(group).toBeInTheDocument();

    const enBtn = screen.getByRole("button", { name: "EN (English)" });
    const deBtn = screen.getByRole("button", { name: "DE (Deutsch)" });
    expect(enBtn).toHaveAttribute("aria-current", "true");
    expect(deBtn).not.toHaveAttribute("aria-current");

    // Clicking already-active EN does not re-trigger changeLanguage.
    fireEvent.click(enBtn);
    expect(changeSpy).not.toHaveBeenCalled();

    // Clicking DE switches language.
    fireEvent.click(deBtn);
    expect(changeSpy).toHaveBeenCalledWith("de");
    await waitFor(() => {
      expect(deBtn).toHaveAttribute("aria-current", "true");
    });
  });

  it("passes vitest-axe", async () => {
    const i18n = await createI18nInstance({
      lng: "en",
      plugins: [initReactI18next],
    });
    const { container } = render(
      <I18nextProvider i18n={i18n}>
        <LocaleSwitcher />
      </I18nextProvider>,
    );

    expect(await axe(container)).toHaveNoViolations();
  });
});
