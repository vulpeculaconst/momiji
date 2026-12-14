import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ViewModeToggle } from "./ViewModeToggle";

async function renderToggle(viewMode: "rows" | "grid", onChange = vi.fn()) {
  const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
  return {
    onChange,
    ...render(
      <I18nextProvider i18n={i18n}>
        <ViewModeToggle viewMode={viewMode} onChange={onChange} />
      </I18nextProvider>,
    ),
  };
}

describe("ViewModeToggle", () => {
  afterEach(() => {
    cleanup();
  });

  it("marks the active view mode with aria-pressed and invokes onChange on selection", async () => {
    const { onChange } = await renderToggle("rows");

    const group = screen.getByRole("group", { name: "Display mode" });
    expect(group).toBeInTheDocument();

    const rowsBtn = screen.getByRole("button", { name: "Index Rows" });
    const gridBtn = screen.getByRole("button", { name: "Grid Tiles" });
    expect(rowsBtn).toHaveAttribute("aria-pressed", "true");
    expect(gridBtn).toHaveAttribute("aria-pressed", "false");

    fireEvent.click(gridBtn);
    expect(onChange).toHaveBeenCalledWith("grid");
  });

  it("reflects grid mode and calls onChange with rows when Index Rows is clicked", async () => {
    const { onChange } = await renderToggle("grid");

    const rowsBtn = screen.getByRole("button", { name: "Index Rows" });
    const gridBtn = screen.getByRole("button", { name: "Grid Tiles" });
    expect(rowsBtn).toHaveAttribute("aria-pressed", "false");
    expect(gridBtn).toHaveAttribute("aria-pressed", "true");

    fireEvent.click(rowsBtn);
    expect(onChange).toHaveBeenCalledWith("rows");
  });
});
