import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import type { ReactNode } from "react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { DeckOverflowMenu } from "./DeckOverflowMenu";

async function renderMenu(ui: ReactNode) {
  const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
  return render(
    <I18nextProvider i18n={i18n}>
      <MemoryRouter>{ui}</MemoryRouter>
    </I18nextProvider>,
  );
}

describe("DeckOverflowMenu", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("returns null when no actions are permitted", async () => {
    const { container } = await renderMenu(
      <DeckOverflowMenu triggerVariant="row" ariaLabel="More actions for Empty" />,
    );
    expect(container).toBeEmptyDOMElement();
  });

  it("renders all groups with dividers only between non-empty groups and Link semantics for Edit", async () => {
    const onPractice = vi.fn();
    const onShare = vi.fn();
    const onToggleSubscribe = vi.fn();
    const onClone = vi.fn();
    const onExport = vi.fn();
    const onImportSubdeck = vi.fn();
    const onUnenroll = vi.fn();
    const onDelete = vi.fn();

    const { container } = await renderMenu(
      <DeckOverflowMenu
        triggerVariant="row"
        ariaLabel="More actions for Genki I"
        onPractice={onPractice}
        editTo="/decks/col_1/edit"
        onShare={onShare}
        onToggleSubscribe={onToggleSubscribe}
        isSubscribed={false}
        onClone={onClone}
        onExport={onExport}
        onImportSubdeck={onImportSubdeck}
        onUnenroll={onUnenroll}
        onDelete={onDelete}
      />,
    );

    const trigger = screen.getByRole("button", { name: "More actions for Genki I" });
    expect(trigger).toHaveClass("btn", "btn-ghost", "btn-icon");
    fireEvent.click(trigger);

    const menu = screen.getByRole("menu", { name: "More actions for Genki I" });
    expect(menu.querySelectorAll("hr.momiji-menu-divider")).toHaveLength(3);

    const items = screen.getAllByRole("menuitem");
    expect(items.map((el) => el.textContent?.trim())).toEqual([
      "Practice",
      "Remove from Study",
      "Edit",
      "Share",
      "Subscribe",
      "Clone",
      "Export JSON",
      "Import nested deck",
      "Delete",
    ]);

    const editLink = screen.getByRole("menuitem", { name: "Edit" });
    expect(editLink.tagName).toBe("A");
    expect(editLink).toHaveAttribute("href", "/decks/col_1/edit");

    const unenrollItem = screen.getByRole("menuitem", { name: "Remove from Study" });
    expect(unenrollItem).not.toHaveAttribute("data-variant", "danger");

    const deleteItem = screen.getByRole("menuitem", { name: "Delete" });
    expect(deleteItem).toHaveAttribute("data-variant", "danger");

    fireEvent.click(unenrollItem);
    expect(onUnenroll).toHaveBeenCalledTimes(1);

    fireEvent.click(trigger);
    fireEvent.click(screen.getByRole("menuitem", { name: "Practice" }));
    expect(onPractice).toHaveBeenCalledTimes(1);

    expect(await axe(container)).toHaveNoViolations();
  });

  it("omits dividers for single-group menus and shows Unsubscribe/Exporting states", async () => {
    const onDelete = vi.fn();
    const { unmount } = await renderMenu(
      <DeckOverflowMenu triggerVariant="header" ariaLabel="More actions" onDelete={onDelete} />,
    );
    const headerTrigger = screen.getByRole("button", { name: "More actions" });
    expect(headerTrigger).toHaveClass("btn", "btn-secondary", "btn-icon");
    fireEvent.click(headerTrigger);
    expect(document.querySelectorAll("hr.momiji-menu-divider")).toHaveLength(0);
    unmount();

    await renderMenu(
      <DeckOverflowMenu
        triggerVariant="row"
        ariaLabel="More actions for Shared"
        onToggleSubscribe={vi.fn()}
        isSubscribed
        isSubscribing
        onExport={vi.fn()}
        isExporting
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: "More actions for Shared" }));
    expect(document.querySelectorAll("hr.momiji-menu-divider")).toHaveLength(1);
    expect(screen.getByRole("menuitem", { name: "Unsubscribe" })).toBeDisabled();
    expect(screen.getByRole("menuitem", { name: "Exporting…" })).toBeDisabled();
  });
});
