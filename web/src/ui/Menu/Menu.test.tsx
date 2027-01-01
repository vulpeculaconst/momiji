import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import type { ReactNode } from "react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { Link, MemoryRouter } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { Menu } from "./Menu";

async function renderWithI18n(ui: ReactNode) {
  const i18n = await createI18nInstance({
    lng: "en",
    plugins: [initReactI18next],
  });
  return render(<I18nextProvider i18n={i18n}>{ui}</I18nextProvider>);
}

describe("Menu", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("renders Menu.Item variants, icons, closeOnClick behavior, and semantic Menu.Divider", async () => {
    const onSettings = vi.fn();
    const onKeepOpen = vi.fn();
    const onDelete = vi.fn();

    const { container } = await renderWithI18n(
      <Menu>
        <Menu.Trigger>Actions</Menu.Trigger>
        <Menu.Content ariaLabel="Item actions">
          <Menu.Item icon="settings" onClick={onSettings}>
            Settings
          </Menu.Item>
          <Menu.Item closeOnClick={false} onClick={onKeepOpen}>
            Toggle filter
          </Menu.Item>
          <Menu.Divider />
          <Menu.Item variant="danger" icon="trash" onClick={onDelete}>
            Delete
          </Menu.Item>
        </Menu.Content>
      </Menu>,
    );

    const trigger = screen.getByRole("button", { name: "Actions" });
    expect(trigger).toHaveAttribute("aria-haspopup", "menu");
    fireEvent.click(trigger);
    expect(trigger).toHaveAttribute("aria-expanded", "true");

    const settingsBtn = screen.getByRole("menuitem", { name: "Settings" });
    expect(settingsBtn).toHaveAttribute("type", "button");
    expect(settingsBtn).toHaveClass("momiji-menu-item");
    expect(settingsBtn).not.toHaveAttribute("data-variant");
    expect(settingsBtn.querySelector("svg.icon-sm")).toBeInTheDocument();

    const divider = container.querySelector("hr.momiji-menu-divider");
    expect(divider).toBeInTheDocument();
    expect(divider).not.toHaveAttribute("aria-hidden");

    const deleteBtn = screen.getByRole("menuitem", { name: "Delete" });
    expect(deleteBtn).toHaveAttribute("data-variant", "danger");
    expect(deleteBtn.querySelector("svg.icon-sm")).toBeInTheDocument();

    // closeOnClick={false} invokes handler without closing menu.
    fireEvent.click(screen.getByRole("menuitem", { name: "Toggle filter" }));
    expect(onKeepOpen).toHaveBeenCalledTimes(1);
    expect(trigger).toHaveAttribute("aria-expanded", "true");

    // Default closeOnClick=true invokes handler and closes menu.
    fireEvent.click(settingsBtn);
    expect(onSettings).toHaveBeenCalledTimes(1);
    expect(trigger).toHaveAttribute("aria-expanded", "false");

    // Reopen and click danger item.
    fireEvent.click(trigger);
    fireEvent.click(deleteBtn);
    expect(onDelete).toHaveBeenCalledTimes(1);
    expect(trigger).toHaveAttribute("aria-expanded", "false");
  });

  it("supports roving ArrowUp/Down/Home/End navigation, skips disabled items, guards IME, and passes axe", async () => {
    const { container } = await renderWithI18n(
      <Menu align="end">
        <Menu.Trigger>Row actions</Menu.Trigger>
        <Menu.Content ariaLabel="Row actions">
          <Menu.Item icon="link">Attach</Menu.Item>
          <Menu.Item icon="unlink" disabled>
            Detach
          </Menu.Item>
          <Menu.Divider />
          <Menu.Item icon="pencil">Edit overlay</Menu.Item>
          <Menu.Item variant="danger" icon="trash">
            Remove
          </Menu.Item>
        </Menu.Content>
      </Menu>,
    );

    expect(await axe(container)).toHaveNoViolations();

    const trigger = screen.getByRole("button", { name: "Row actions" });
    fireEvent.click(trigger);
    const menu = screen.getByRole("menu", { name: "Row actions" });
    const items = screen.getAllByRole("menuitem");
    expect(items).toHaveLength(4);

    const [attach, detach, edit, remove] = items as [
      HTMLElement,
      HTMLElement,
      HTMLElement,
      HTMLElement,
    ];
    expect(attach).toHaveAttribute("tabindex", "0");
    expect(edit).toHaveAttribute("tabindex", "-1");
    expect(remove).toHaveAttribute("tabindex", "-1");
    expect(detach).toBeDisabled();

    // ArrowDown skips disabled item.
    attach.focus();
    fireEvent.keyDown(menu, { key: "ArrowDown" });
    expect(document.activeElement).toBe(edit);
    expect(edit).toHaveAttribute("tabindex", "0");
    expect(attach).toHaveAttribute("tabindex", "-1");

    // IME composition must not move focus.
    fireEvent.keyDown(menu, { key: "ArrowDown", isComposing: true });
    expect(document.activeElement).toBe(edit);

    // End jumps to last enabled item.
    fireEvent.keyDown(menu, { key: "End" });
    expect(document.activeElement).toBe(remove);

    // ArrowDown wraps to first enabled item.
    fireEvent.keyDown(menu, { key: "ArrowDown" });
    expect(document.activeElement).toBe(attach);

    // ArrowUp wraps to last enabled item.
    fireEvent.keyDown(menu, { key: "ArrowUp" });
    expect(document.activeElement).toBe(remove);

    // Home jumps back to first enabled item.
    fireEvent.keyDown(menu, { key: "Home" });
    expect(document.activeElement).toBe(attach);

    expect(await axe(container)).toHaveNoViolations();
  });

  it("supports Link and anchor menu items with roving keyboard focus, click-to-close, and zero axe violations", async () => {
    const { container } = await renderWithI18n(
      <MemoryRouter>
        <Menu align="end">
          <Menu.Trigger>Deck actions</Menu.Trigger>
          <Menu.Content ariaLabel="Deck actions">
            <Menu.Item icon="play">Practice</Menu.Item>
            <Menu.Item as={Link} to="/decks/1/edit" icon="pencil">
              Edit
            </Menu.Item>
            <Menu.Item as="a" href="https://example.com/docs" icon="external-link">
              Docs
            </Menu.Item>
          </Menu.Content>
        </Menu>
      </MemoryRouter>,
    );

    const trigger = screen.getByRole("button", { name: "Deck actions" });
    fireEvent.click(trigger);

    const menu = screen.getByRole("menu", { name: "Deck actions" });
    const practiceItem = screen.getByRole("menuitem", { name: "Practice" });
    const editLink = screen.getByRole("menuitem", { name: "Edit" });
    const docsLink = screen.getByRole("menuitem", { name: "Docs" });

    expect(editLink.tagName).toBe("A");
    expect(editLink).toHaveAttribute("href", "/decks/1/edit");
    expect(editLink).toHaveClass("momiji-menu-item");
    expect(editLink.querySelector("svg.icon-sm")).toBeInTheDocument();

    expect(docsLink.tagName).toBe("A");
    expect(docsLink).toHaveAttribute("href", "https://example.com/docs");

    practiceItem.focus();
    fireEvent.keyDown(menu, { key: "ArrowDown" });
    expect(document.activeElement).toBe(editLink);
    expect(editLink).toHaveAttribute("tabindex", "0");
    expect(practiceItem).toHaveAttribute("tabindex", "-1");

    fireEvent.keyDown(menu, { key: "ArrowDown" });
    expect(document.activeElement).toBe(docsLink);

    expect(await axe(container)).toHaveNoViolations();

    fireEvent.click(editLink);
    expect(trigger).toHaveAttribute("aria-expanded", "false");

    // Space activates link menu items and closes the menu.
    fireEvent.click(trigger);
    fireEvent.keyDown(screen.getByRole("menuitem", { name: "Edit" }), { key: " " });
    expect(trigger).toHaveAttribute("aria-expanded", "false");
  });

  it("blocks click and menu close on aria-disabled link items", async () => {
    const onDisabledClick = vi.fn();
    await renderWithI18n(
      <MemoryRouter>
        <Menu>
          <Menu.Trigger>Actions</Menu.Trigger>
          <Menu.Content ariaLabel="Actions">
            <Menu.Item as={Link} to="/locked" aria-disabled="true" onClick={onDisabledClick}>
              Locked
            </Menu.Item>
          </Menu.Content>
        </Menu>
      </MemoryRouter>,
    );

    const trigger = screen.getByRole("button", { name: "Actions" });
    fireEvent.click(trigger);
    const locked = screen.getByRole("menuitem", { name: "Locked" });
    fireEvent.click(locked);
    expect(onDisabledClick).not.toHaveBeenCalled();
    expect(trigger).toHaveAttribute("aria-expanded", "true");
  });
});
