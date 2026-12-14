import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, describe, expect, it, vi } from "vitest";
import { LexiconNoMatchesEmpty } from "./LexiconNoMatchesEmpty";

describe("LexiconNoMatchesEmpty", () => {
  afterEach(() => {
    cleanup();
  });

  it("renders title, body, decorative fallen leaves illustration, and Clear all filters action", async () => {
    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    const onClearFilters = vi.fn();

    const { container } = render(
      <I18nextProvider i18n={i18n}>
        <LexiconNoMatchesEmpty
          title="No matching kanji"
          body="Try broadening your search."
          onClearFilters={onClearFilters}
        />
      </I18nextProvider>,
    );

    const section = container.querySelector("section.lexicon-empty-state--horizontal");
    expect(section).toHaveAttribute("aria-live", "polite");
    expect(screen.getByRole("heading", { name: "No matching kanji" })).toBeInTheDocument();
    expect(screen.getByText("Try broadening your search.")).toBeInTheDocument();
    expect(container.querySelector(".momiji-fallen-leaves")).toHaveAttribute("aria-hidden", "true");

    fireEvent.click(screen.getByRole("button", { name: "Clear all filters" }));
    expect(onClearFilters).toHaveBeenCalledTimes(1);
  });
});
