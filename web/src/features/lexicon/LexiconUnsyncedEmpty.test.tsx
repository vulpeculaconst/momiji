import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { cleanup, render, screen } from "@testing-library/react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, describe, expect, it } from "vitest";
import { LexiconUnsyncedEmpty } from "./LexiconUnsyncedEmpty";

describe("LexiconUnsyncedEmpty", () => {
  afterEach(() => {
    cleanup();
  });

  it("renders polite live region with unsynced title and inline code command", async () => {
    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    const { container } = render(
      <I18nextProvider i18n={i18n}>
        <LexiconUnsyncedEmpty />
      </I18nextProvider>,
    );

    const section = container.querySelector("section.lexicon-empty-state");
    expect(section).toHaveAttribute("aria-live", "polite");
    expect(screen.getByRole("heading", { name: "Lexicon not synced yet" })).toBeInTheDocument();
    const cmd = screen.getByText("momiji sync");
    expect(cmd.tagName).toBe("CODE");
  });
});
