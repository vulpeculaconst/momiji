import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { cleanup, render, screen } from "@testing-library/react";
import type { ReactElement } from "react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, describe, expect, it } from "vitest";
import { axe } from "vitest-axe";
import { EntitySpecimen } from "./EntitySpecimen";

async function renderWithI18n(ui: ReactElement) {
  const i18n = await createI18nInstance({
    lng: "en",
    plugins: [initReactI18next],
  });
  return render(<I18nextProvider i18n={i18n}>{ui}</I18nextProvider>);
}

describe("EntitySpecimen", () => {
  afterEach(() => {
    cleanup();
  });

  it("renders xs, sm, compact sm, elevated md, and hero specimens with lang='ja' and no inline styles", async () => {
    const { container } = await renderWithI18n(
      <>
        <EntitySpecimen kind="radical" character="氵" size="xs" />
        <EntitySpecimen kind="kanji" character="食" size="sm" />
        <EntitySpecimen kind="vocab" character="食べる" size="sm" compact />
        <EntitySpecimen kind="kanji" character="鬱" size="md" surface="elevated" />
        <EntitySpecimen kind="kanji" character="海" size="hero" />
      </>,
    );

    const specimens = container.querySelectorAll(".entity-specimen");
    expect(specimens).toHaveLength(5);

    expect(specimens[0]).toHaveAttribute("data-entity", "radical");
    expect(specimens[0]).toHaveAttribute("data-size", "xs");
    expect(screen.getByText("氵")).toHaveAttribute("lang", "ja");

    expect(specimens[1]).toHaveAttribute("data-entity", "kanji");
    expect(specimens[1]).toHaveAttribute("data-size", "sm");
    expect(specimens[1]).not.toHaveAttribute("data-compact");
    expect(specimens[1]?.querySelector(".entity-specimen-stamp")).toBeNull();

    expect(specimens[2]).toHaveAttribute("data-entity", "vocab");
    expect(specimens[2]).toHaveAttribute("data-compact", "true");

    expect(specimens[3]).toHaveAttribute("data-size", "md");
    expect(specimens[3]).toHaveAttribute("data-surface", "elevated");

    expect(specimens[4]).toHaveAttribute("data-size", "hero");
    const heroStamp = specimens[4]?.querySelector(".entity-specimen-stamp");
    expect(heroStamp).not.toBeNull();
    expect(heroStamp).toHaveAttribute("data-size", "hero");
    expect(heroStamp?.querySelector(".visually-hidden")).toHaveTextContent("Kanji");
    expect(container.querySelector("[style]")).toBeNull();
  });

  it("renders centered radical mark instead of slug text when radical character is null or blank", async () => {
    const { container } = await renderWithI18n(
      <>
        <EntitySpecimen kind="radical" character={null} slug="k-no-char" size="sm" />
        <EntitySpecimen kind="radical" character="   " slug="grass-variant" size="hero" />
      </>,
    );

    const marks = container.querySelectorAll(".entity-specimen-mark");
    expect(marks).toHaveLength(2);
    expect(container.querySelector(".entity-specimen-glyph")).toBeNull();
    expect(screen.queryByText("k-no-char")).not.toBeInTheDocument();
    expect(screen.queryByText("grass-variant")).not.toBeInTheDocument();
    expect(container.querySelectorAll(".entity-specimen-stamp")).toHaveLength(1);
    expect(container.querySelector("[style]")).toBeNull();
  });

  it("respects showHeroStamp=false and custom stampLabel", async () => {
    const { container } = await renderWithI18n(
      <>
        <EntitySpecimen kind="kanji" character="山" size="hero" showHeroStamp={false} />
        <EntitySpecimen kind="radical" character="水" size="hero" stampLabel="Kangxi radical" />
      </>,
    );

    const stamps = container.querySelectorAll(".entity-specimen-stamp");
    expect(stamps).toHaveLength(1);
    expect(stamps[0]?.querySelector(".visually-hidden")).toHaveTextContent("Kangxi radical");
  });

  it("passes vitest-axe across glyph, glyphless radical, and hero stamp variants", async () => {
    const { container } = await renderWithI18n(
      <>
        <EntitySpecimen kind="radical" character="氵" size="xs" />
        <EntitySpecimen kind="radical" character={null} slug="k-no-char" size="md" />
        <EntitySpecimen kind="kanji" character="海" size="hero" />
      </>,
    );

    expect(await axe(container)).toHaveNoViolations();
  });
});
