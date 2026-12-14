import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { cleanup, render, screen, within } from "@testing-library/react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter } from "react-router";
import { afterEach, describe, expect, it } from "vitest";
import { StrokeOrderDiagram } from "./StrokeOrderDiagram";

afterEach(() => {
  cleanup();
});

async function renderDiagram(
  character: string,
  strokePaths: readonly string[],
  lng: "en" | "de" = "en",
) {
  const i18n = await createI18nInstance({
    lng,
    plugins: [initReactI18next],
  });
  return render(
    <I18nextProvider i18n={i18n}>
      <MemoryRouter>
        <StrokeOrderDiagram character={character} strokePaths={strokePaths} />
      </MemoryRouter>
    </I18nextProvider>,
  );
}

describe("StrokeOrderDiagram", () => {
  it("renders nothing when strokePaths is empty or whitespace-only", async () => {
    const emptyRender = await renderDiagram("木", []);
    expect(emptyRender.container).toBeEmptyDOMElement();
    emptyRender.unmount();

    const blankRender = await renderDiagram("木", ["", "   ", "\t\n"]);
    expect(blankRender.container).toBeEmptyDOMElement();
  });

  it("renders progressive step frames with prior strokes, current stroke, start dots, crosshairs, and KanjiVG link", async () => {
    const paths = [
      "M19.75,38.11L86.5,34.76",
      "M52.5,11.5V89.5",
      "M51.75,38.25L16,77",
      "M55.25,38.25L94.75,74.75",
    ];
    const expectedStarts: ReadonlyArray<readonly [string, string]> = [
      ["19.75", "38.11"],
      ["52.5", "11.5"],
      ["51.75", "38.25"],
      ["55.25", "38.25"],
    ];

    await renderDiagram("木", paths);

    expect(screen.getByRole("heading", { level: 2, name: "Stroke Order" })).toBeInTheDocument();

    const creditLink = screen.getByRole("link", {
      name: "KanjiVG stroke order attribution (CC BY-SA 3.0)",
    });
    expect(creditLink).toHaveTextContent("KanjiVG");
    expect(creditLink).toHaveAttribute("href", "/attributions");

    const list = screen.getByRole("list", {
      name: "Step-by-step stroke order for 木",
    });
    const items = within(list).getAllByRole("listitem");
    expect(items).toHaveLength(4);

    items.forEach((item, idx) => {
      expect(item).not.toHaveAttribute("aria-label");
      const hiddenLabel = within(item).getByText(`Step ${idx + 1} of 4`);
      expect(hiddenLabel).toHaveClass("visually-hidden");

      const svg = item.querySelector("svg");
      expect(svg).toHaveAttribute("aria-hidden", "true");
      expect(svg).toHaveAttribute("focusable", "false");
      expect(svg).not.toHaveAttribute("style");
      expect(svg).toHaveAttribute("viewBox", "-2 -2 113 113");
      expect(item.querySelectorAll(".stroke-guide-line")).toHaveLength(2);

      const priorPaths = [...item.querySelectorAll(".stroke-path-prior")].map((el) =>
        el.getAttribute("d"),
      );
      expect(priorPaths).toEqual(paths.slice(0, idx));

      const currentPath = item.querySelector(".stroke-path-current");
      expect(currentPath).toHaveAttribute("d", paths[idx]);

      const startDot = item.querySelector(".stroke-start-dot");
      expect(startDot).not.toBeNull();
      expect(startDot).toHaveAttribute("cx", expectedStarts[idx]?.[0]);
      expect(startDot).toHaveAttribute("cy", expectedStarts[idx]?.[1]);
    });
  });

  it("filters blank paths while keeping progression and omitting start dot on malformed paths", async () => {
    const paths = ["M10,10L50,50", "   ", "L80,50", "M20,20L70,70"];
    await renderDiagram("一", paths);

    const list = screen.getByRole("list", {
      name: "Step-by-step stroke order for 一",
    });
    const items = within(list).getAllByRole("listitem");
    expect(items).toHaveLength(3);
    const [step1, step2, step3] = items;
    if (!step1 || !step2 || !step3) {
      throw new Error("Expected three stroke order step items");
    }

    expect(within(step1).getByText("Step 1 of 3")).toHaveClass("visually-hidden");
    expect(step1.querySelectorAll(".stroke-path-prior")).toHaveLength(0);
    expect(step1.querySelector(".stroke-path-current")).toHaveAttribute("d", "M10,10L50,50");
    expect(step1.querySelector(".stroke-start-dot")).toHaveAttribute("cx", "10");
    expect(step1.querySelector(".stroke-start-dot")).toHaveAttribute("cy", "10");

    expect(within(step2).getByText("Step 2 of 3")).toHaveClass("visually-hidden");
    expect(step2.querySelectorAll(".stroke-path-prior")).toHaveLength(1);
    expect(step2.querySelector(".stroke-path-current")).toHaveAttribute("d", "L80,50");
    expect(step2.querySelectorAll(".stroke-start-dot")).toHaveLength(0);

    expect(within(step3).getByText("Step 3 of 3")).toHaveClass("visually-hidden");
    expect(step3.querySelectorAll(".stroke-path-prior")).toHaveLength(2);
    expect(step3.querySelector(".stroke-path-current")).toHaveAttribute("d", "M20,20L70,70");
    expect(step3.querySelector(".stroke-start-dot")).toHaveAttribute("cx", "20");
    expect(step3.querySelector(".stroke-start-dot")).toHaveAttribute("cy", "20");
  });

  it("renders German localization strings for heading, attribution, list, and steps", async () => {
    await renderDiagram("木", ["M19.75,38.11L86.5,34.76", "M52.5,11.5V89.5"], "de");

    expect(screen.getByRole("heading", { level: 2, name: "Strichfolge" })).toBeInTheDocument();
    expect(
      screen.getByRole("link", {
        name: "KanjiVG-Strichfolge-Quellenangabe (CC BY-SA 3.0)",
      }),
    ).toHaveAttribute("href", "/attributions");

    const list = screen.getByRole("list", {
      name: "Schritt-für-Schritt-Strichfolge für 木",
    });
    const items = within(list).getAllByRole("listitem");
    expect(items).toHaveLength(2);
    const [step1, step2] = items;
    if (!step1 || !step2) {
      throw new Error("Expected two German stroke order step items");
    }
    expect(within(step1).getByText("Schritt 1 von 2")).toHaveClass("visually-hidden");
    expect(within(step2).getByText("Schritt 2 von 2")).toHaveClass("visually-hidden");
  });
});
