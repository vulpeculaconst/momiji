import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, describe, expect, it } from "vitest";
import { axe } from "vitest-axe";
import { GuidedStrokeTrace } from "./GuidedStrokeTrace";

async function renderTrace(character: string, strokePaths: readonly string[]) {
  const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
  return render(
    <I18nextProvider i18n={i18n}>
      <GuidedStrokeTrace character={character} strokePaths={strokePaths} />
    </I18nextProvider>,
  );
}

const THREE_STROKES = ["M 20 20 L 85 20", "M 52 20 L 52 88", "M 22 88 L 86 88"];

const SIXTEEN_STROKES = Array.from({ length: 16 }, (_, idx) => {
  const y = 12 + idx * 5;
  return `M 15 ${String(y)} L 90 ${String(y)}`;
});

describe("GuidedStrokeTrace", () => {
  afterEach(() => {
    cleanup();
  });

  it("defaults to Guided mode with dots-only progress, switches via Guided popover, and steps/undoes/clears cleanly", async () => {
    const { container } = await renderTrace("工", THREE_STROKES);

    // <= 14 strokes renders dots only (zero visible "0 / 3" text counter).
    expect(container.querySelectorAll(".srs-stroke-dot")).toHaveLength(3);
    expect(container.querySelector(".srs-trace-counter")).toBeNull();
    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();

    // Open Guided ▾ popover and switch to Ghost, then Free.
    const modeTrigger = screen.getByRole("button", { name: "Trace guidance mode: Guided" });
    fireEvent.click(modeTrigger);
    const dialog = await screen.findByRole("dialog", { name: "Trace guidance mode" });
    expect(within(dialog).getByRole("menuitemradio", { name: /Guided/ })).toHaveAttribute(
      "aria-checked",
      "true",
    );
    fireEvent.click(within(dialog).getByRole("menuitemradio", { name: /Ghost/ }));
    expect(screen.getByRole("button", { name: "Trace guidance mode: Ghost" })).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "Trace guidance mode: Ghost" }));
    const freeDialog = await screen.findByRole("dialog", { name: "Trace guidance mode" });
    fireEvent.click(within(freeDialog).getByRole("menuitemradio", { name: /Free/ }));
    expect(screen.getByRole("button", { name: "Trace guidance mode: Free" })).toBeInTheDocument();

    // Step through strokes, verify Undo and Clear.
    const stepBtn = screen.getByRole("button", { name: "Step" });
    const undoBtn = screen.getByRole("button", { name: "Undo" });
    const clearBtn = screen.getByRole("button", { name: "Clear" });
    expect(undoBtn).toBeDisabled();
    expect(clearBtn).toBeDisabled();

    fireEvent.click(stepBtn);
    expect(container.querySelectorAll('.srs-stroke-dot[data-state="done"]')).toHaveLength(1);
    expect(undoBtn).toBeEnabled();
    expect(clearBtn).toBeEnabled();

    fireEvent.click(undoBtn);
    expect(container.querySelectorAll('.srs-stroke-dot[data-state="done"]')).toHaveLength(0);

    fireEvent.click(stepBtn);
    fireEvent.click(stepBtn);
    expect(container.querySelectorAll('.srs-stroke-dot[data-state="done"]')).toHaveLength(2);
    fireEvent.click(clearBtn);
    expect(container.querySelectorAll('.srs-stroke-dot[data-state="done"]')).toHaveLength(0);
  });

  it("switches to compact N / M counter when kanji has more than 14 strokes", async () => {
    const { container } = await renderTrace("興", SIXTEEN_STROKES);

    expect(container.querySelectorAll(".srs-stroke-dot")).toHaveLength(0);
    expect(container.querySelector(".srs-trace-counter")).toHaveTextContent("0 / 16");
    expect(container.querySelectorAll("[style]")).toHaveLength(0);

    fireEvent.click(screen.getByRole("button", { name: "Step" }));
    expect(container.querySelector(".srs-trace-counter")).toHaveTextContent("1 / 16");
  });
});
