import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { cleanup, render, screen } from "@testing-library/react";
import type { ReactElement } from "react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, describe, expect, it } from "vitest";
import { axe } from "vitest-axe";
import { EntityStamp } from "./EntityStamp";

async function renderWithI18n(ui: ReactElement, lng: "en" | "de" = "en") {
  const i18n = await createI18nInstance({
    lng,
    plugins: [initReactI18next],
  });
  return render(<I18nextProvider i18n={i18n}>{ui}</I18nextProvider>);
}

describe("EntityStamp", () => {
  afterEach(() => {
    cleanup();
  });

  it("renders all entity kinds and sizes with localized accessible names and no inline styles", async () => {
    const { container } = await renderWithI18n(
      <>
        <EntityStamp kind="radical" size="sm" />
        <EntityStamp kind="kanji" size="md" />
        <EntityStamp kind="vocab" size="hero" />
      </>,
    );

    expect(screen.getByRole("img", { name: "Radical" })).toBeInTheDocument();
    expect(screen.getByRole("img", { name: "Kanji" })).toBeInTheDocument();
    expect(screen.getByRole("img", { name: "Vocabulary" })).toBeInTheDocument();

    const stamps = container.querySelectorAll(".entity-stamp");
    expect(stamps).toHaveLength(3);
    expect(stamps[0]).toHaveAttribute("data-entity", "radical");
    expect(stamps[0]).toHaveAttribute("data-size", "sm");
    expect(stamps[1]).toHaveAttribute("data-entity", "kanji");
    expect(stamps[1]).toHaveAttribute("data-size", "md");
    expect(stamps[2]).toHaveAttribute("data-entity", "vocab");
    expect(stamps[2]).toHaveAttribute("data-size", "hero");
    expect(stamps[2]?.querySelector(".hanko-ring")).not.toBeNull();
    expect(stamps[0]?.querySelector(".hanko-ring")).toBeNull();
    expect(container.querySelector("[style]")).toBeNull();
  });

  it("supports German localization, silent decorative mode, and explicit decorative hidden labels", async () => {
    const { container } = await renderWithI18n(
      <>
        <EntityStamp kind="radical" size="sm" />
        <EntityStamp kind="vocab" size="md" decorative />
        <EntityStamp kind="kanji" size="hero" decorative label="Kanji-Stempel" />
      </>,
      "de",
    );

    expect(screen.getByRole("img", { name: "Radikal" })).toBeInTheDocument();
    const stamps = container.querySelectorAll(".entity-stamp");
    expect(stamps[1]?.querySelector("svg")).toHaveAttribute("aria-hidden", "true");
    expect(stamps[1]?.querySelector(".visually-hidden")).toBeNull();
    expect(stamps[2]?.querySelector("svg")).toHaveAttribute("aria-hidden", "true");
    expect(stamps[2]?.querySelector(".visually-hidden")).toHaveTextContent("Kanji-Stempel");
  });

  it("passes vitest-axe across labeled and decorative variants", async () => {
    const { container } = await renderWithI18n(
      <>
        <EntityStamp kind="radical" size="sm" />
        <EntityStamp kind="kanji" size="md" decorative />
        <EntityStamp kind="vocab" size="hero" decorative label="Vocab seal" />
      </>,
    );

    expect(await axe(container)).toHaveNoViolations();
  });
});
