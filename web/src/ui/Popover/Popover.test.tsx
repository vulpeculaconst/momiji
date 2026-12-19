import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { type ReactElement, useState } from "react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { Popover, usePopoverClose } from "./Popover";

async function renderWithI18n(ui: ReactElement) {
  const i18n = await createI18nInstance({
    lng: "en",
    plugins: [initReactI18next],
  });
  return {
    i18n,
    ...render(<I18nextProvider i18n={i18n}>{ui}</I18nextProvider>),
  };
}

function PopoverCloseButton() {
  const close = usePopoverClose();
  return (
    <button type="button" onClick={close}>
      Close via context
    </button>
  );
}

function ControlledPopoverHarness({ onOpenChange }: { onOpenChange?: (open: boolean) => void }) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <button type="button" onClick={() => setOpen((prev) => !prev)}>
        External toggle
      </button>
      <Popover
        open={open}
        onOpenChange={(next) => {
          setOpen(next);
          onOpenChange?.(next);
        }}
        align="end"
      >
        <Popover.Trigger>Controlled trigger</Popover.Trigger>
        <Popover.Content ariaLabel="Controlled panel">
          <span>Controlled body</span>
        </Popover.Content>
      </Popover>
    </>
  );
}

describe("Popover", () => {
  const originalPopoverDescriptor = Object.getOwnPropertyDescriptor(
    HTMLElement.prototype,
    "popover",
  );

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
    if (originalPopoverDescriptor) {
      Object.defineProperty(HTMLElement.prototype, "popover", originalPopoverDescriptor);
    } else {
      Reflect.deleteProperty(HTMLElement.prototype, "popover");
    }
  });

  it("toggles compound Popover with disclosure semantics, IME-safe Escape focus return, outside dismiss, Popover.Close, and usePopoverClose", async () => {
    const { container } = await renderWithI18n(
      <div>
        <button type="button">Outside button</button>
        <Popover align="end">
          <Popover.Trigger>Open menu</Popover.Trigger>
          <Popover.Content ariaLabel="Account options">
            {({ close }) => (
              <div>
                <button type="button" onClick={close}>
                  Close via render prop
                </button>
                <Popover.Close>Close via Popover.Close</Popover.Close>
                <PopoverCloseButton />
              </div>
            )}
          </Popover.Content>
        </Popover>
      </div>,
    );

    const trigger = screen.getByRole("button", { name: "Open menu" });
    const panel = container.querySelector(".momiji-popover-panel") as HTMLElement;

    expect(trigger.id).toBeTruthy();
    expect(panel.id).toBeTruthy();
    expect(trigger).toHaveAttribute("aria-controls", panel.id);
    expect(trigger).toHaveAttribute("aria-expanded", "false");
    expect(trigger).not.toHaveAttribute("aria-haspopup");
    expect(trigger).not.toHaveAttribute("popovertarget");
    expect(panel).not.toHaveAttribute("popover");
    expect(panel).toHaveAttribute("data-align", "end");
    expect(panel).toHaveAttribute("data-resolved-placement", "bottom");
    expect(panel).toHaveAttribute("hidden");
    expect(container.querySelector("[style]")).toBeNull();

    // Click opens fallback panel.
    trigger.focus();
    fireEvent.click(trigger);
    expect(trigger).toHaveAttribute("aria-expanded", "true");
    expect(panel).toHaveAttribute("data-open", "true");
    expect(panel).not.toHaveAttribute("hidden");
    expect(container.querySelector("[style]")).toBeNull();

    // IME-composing Escape must not close popover.
    fireEvent.keyDown(window, { key: "Escape", isComposing: true });
    expect(trigger).toHaveAttribute("aria-expanded", "true");
    fireEvent.keyDown(window, { key: "Escape", keyCode: 229 });
    expect(trigger).toHaveAttribute("aria-expanded", "true");

    // Non-IME Escape closes popover and restores focus to trigger.
    const closeViaContext = screen.getByRole("button", { name: "Close via context" });
    closeViaContext.focus();
    fireEvent.keyDown(window, { key: "Escape" });
    expect(trigger).toHaveAttribute("aria-expanded", "false");
    expect(panel).toHaveAttribute("hidden");
    expect(document.activeElement).toBe(trigger);

    // Inside pointerdown keeps popover open; outside pointerdown closes it.
    fireEvent.click(trigger);
    expect(trigger).toHaveAttribute("aria-expanded", "true");
    fireEvent.pointerDown(panel);
    expect(trigger).toHaveAttribute("aria-expanded", "true");
    fireEvent.pointerDown(screen.getByRole("button", { name: "Outside button" }));
    expect(trigger).toHaveAttribute("aria-expanded", "false");

    // Render-prop close() closes popover.
    fireEvent.click(trigger);
    fireEvent.click(screen.getByRole("button", { name: "Close via render prop" }));
    expect(trigger).toHaveAttribute("aria-expanded", "false");

    // Popover.Close closes popover.
    fireEvent.click(trigger);
    fireEvent.click(screen.getByRole("button", { name: "Close via Popover.Close" }));
    expect(trigger).toHaveAttribute("aria-expanded", "false");

    // Context usePopoverClose() closes popover.
    fireEvent.click(trigger);
    fireEvent.click(screen.getByRole("button", { name: "Close via context" }));
    expect(trigger).toHaveAttribute("aria-expanded", "false");
  });

  it("supports controlled open prop and flips placement above trigger when space below is tight", async () => {
    const onOpenChange = vi.fn();
    const { container } = await renderWithI18n(
      <ControlledPopoverHarness onOpenChange={onOpenChange} />,
    );

    const trigger = screen.getByRole("button", { name: "Controlled trigger" });
    const panel = container.querySelector(".momiji-popover-panel") as HTMLElement;

    vi.spyOn(trigger, "getBoundingClientRect").mockReturnValue({
      top: 640,
      bottom: 680,
      left: 20,
      right: 100,
      width: 80,
      height: 40,
      x: 20,
      y: 640,
      toJSON: () => ({}),
    });
    Object.defineProperty(window, "innerHeight", { configurable: true, value: 720 });

    expect(trigger).toHaveAttribute("aria-expanded", "false");
    fireEvent.click(screen.getByRole("button", { name: "External toggle" }));
    expect(trigger).toHaveAttribute("aria-expanded", "true");
    expect(panel).toHaveAttribute("data-resolved-placement", "top");

    fireEvent.keyDown(window, { key: "Escape" });
    expect(onOpenChange).toHaveBeenCalledWith(false);
    expect(trigger).toHaveAttribute("aria-expanded", "false");
  });

  it("enables native popover='auto' with CSSOM coordinates when Popover API is supported without CSS Anchor Positioning", async () => {
    Object.defineProperty(HTMLElement.prototype, "popover", {
      configurable: true,
      writable: true,
      value: null,
    });
    vi.stubGlobal("CSS", {
      supports: vi.fn(() => false),
    });

    const { container } = await renderWithI18n(
      <Popover align="end">
        <Popover.Trigger>Native no-anchor trigger</Popover.Trigger>
        <Popover.Content ariaLabel="Native no-anchor panel">
          <span>Native body</span>
        </Popover.Content>
      </Popover>,
    );

    const trigger = screen.getByRole("button", { name: "Native no-anchor trigger" });
    const panel = container.querySelector(".momiji-popover-panel") as HTMLElement;

    expect(panel).toHaveAttribute("popover", "auto");
    expect(trigger).toHaveAttribute("popovertarget", panel.id);
    expect(trigger.style.getPropertyValue("anchor-name")).toBe("");

    vi.spyOn(trigger, "getBoundingClientRect").mockReturnValue({
      top: 100,
      bottom: 144,
      left: 300,
      right: 400,
      width: 100,
      height: 44,
      x: 300,
      y: 100,
      toJSON: () => ({}),
    });
    vi.spyOn(panel, "getBoundingClientRect").mockReturnValue({
      top: 0,
      bottom: 120,
      left: 0,
      right: 200,
      width: 200,
      height: 120,
      x: 0,
      y: 0,
      toJSON: () => ({}),
    });

    const toggleOpen = Object.assign(new Event("toggle"), { newState: "open" });
    fireEvent(panel, toggleOpen);
    expect(panel.style.getPropertyValue("top")).toBe("152px");
    expect(panel.style.getPropertyValue("left")).toBe("200px");

    const toggleClosed = Object.assign(new Event("toggle"), { newState: "closed" });
    fireEvent(panel, toggleClosed);
    expect(panel.style.getPropertyValue("top")).toBe("");
    expect(panel.style.getPropertyValue("left")).toBe("");
  });

  it("binds CSS anchor-name/position-anchor and syncs native popover when Popover API and CSS Anchor Positioning are supported", async () => {
    Object.defineProperty(HTMLElement.prototype, "popover", {
      configurable: true,
      writable: true,
      value: null,
    });
    vi.stubGlobal("CSS", {
      supports: vi.fn((condition: string) => {
        return condition === "position-area: block-end" || condition === "anchor-name: --a";
      }),
    });

    const showPopoverSpy = vi.fn();
    const hidePopoverSpy = vi.fn();
    const onOpenChange = vi.fn();

    const { container, i18n, rerender, unmount } = await renderWithI18n(
      <Popover open={false} onOpenChange={onOpenChange} align="end">
        <Popover.Trigger>Native trigger</Popover.Trigger>
        <Popover.Content ariaLabel="Native anchored">
          <span>Native content</span>
        </Popover.Content>
      </Popover>,
    );

    const trigger = screen.getByRole("button", { name: "Native trigger" });
    const panel = container.querySelector(".momiji-popover-panel") as HTMLElement & {
      showPopover?: () => void;
      hidePopover?: () => void;
    };
    panel.showPopover = showPopoverSpy;
    panel.hidePopover = hidePopoverSpy;

    expect(panel).toHaveAttribute("popover", "auto");
    expect(trigger).toHaveAttribute("popovertarget", panel.id);

    const anchorName = trigger.style.getPropertyValue("anchor-name");
    const positionAnchor = panel.style.getPropertyValue("position-anchor");
    expect(anchorName).toMatch(/^--popover-[a-zA-Z0-9_-]+$/);
    expect(positionAnchor).toBe(anchorName);
    expect(showPopoverSpy).not.toHaveBeenCalled();

    // Controlled open=true invokes showPopover().
    rerender(
      <I18nextProvider i18n={i18n}>
        <Popover open onOpenChange={onOpenChange} align="end">
          <Popover.Trigger>Native trigger</Popover.Trigger>
          <Popover.Content ariaLabel="Native anchored">
            <span>Native content</span>
          </Popover.Content>
        </Popover>
      </I18nextProvider>,
    );
    expect(showPopoverSpy).toHaveBeenCalledTimes(1);

    // Native toggle closed notifies onOpenChange(false).
    const toggleClosed = Object.assign(new Event("toggle"), { newState: "closed" });
    fireEvent(panel, toggleClosed);
    expect(onOpenChange).toHaveBeenCalledWith(false);

    // Controlled open=false invokes hidePopover().
    rerender(
      <I18nextProvider i18n={i18n}>
        <Popover open={false} onOpenChange={onOpenChange} align="end">
          <Popover.Trigger>Native trigger</Popover.Trigger>
          <Popover.Content ariaLabel="Native anchored">
            <span>Native content</span>
          </Popover.Content>
        </Popover>
      </I18nextProvider>,
    );
    expect(hidePopoverSpy).toHaveBeenCalledTimes(1);

    // Unmount cleans up anchor CSS properties.
    unmount();
    expect(trigger.style.getPropertyValue("anchor-name")).toBe("");
    expect(panel.style.getPropertyValue("position-anchor")).toBe("");
  });

  it("renders Popover.MenuItem variants, icon, closeOnClick behavior, and Popover.Divider", async () => {
    const onSettings = vi.fn();
    const onKeepOpen = vi.fn();
    const onDelete = vi.fn();

    const { container } = await renderWithI18n(
      <Popover>
        <Popover.Trigger>Actions</Popover.Trigger>
        <Popover.Content ariaLabel="Item actions">
          <Popover.MenuItem icon="settings" onClick={onSettings}>
            Settings
          </Popover.MenuItem>
          <Popover.MenuItem closeOnClick={false} onClick={onKeepOpen}>
            Toggle filter
          </Popover.MenuItem>
          <Popover.Divider />
          <Popover.MenuItem variant="danger" icon="trash" onClick={onDelete}>
            Delete
          </Popover.MenuItem>
        </Popover.Content>
      </Popover>,
    );

    const trigger = screen.getByRole("button", { name: "Actions" });
    fireEvent.click(trigger);
    expect(trigger).toHaveAttribute("aria-expanded", "true");

    const settingsBtn = screen.getByRole("button", { name: "Settings" });
    expect(settingsBtn).toHaveAttribute("type", "button");
    expect(settingsBtn).toHaveClass("momiji-popover-item");
    expect(settingsBtn).not.toHaveAttribute("data-variant");
    expect(settingsBtn.querySelector("svg.icon-sm")).toBeInTheDocument();

    const divider = container.querySelector("hr.momiji-popover-divider");
    expect(divider).toBeInTheDocument();
    expect(divider).toHaveAttribute("aria-hidden", "true");

    const deleteBtn = screen.getByRole("button", { name: "Delete" });
    expect(deleteBtn).toHaveAttribute("data-variant", "danger");
    expect(deleteBtn.querySelector("svg.icon-sm")).toBeInTheDocument();

    // closeOnClick={false} invokes handler without closing popover.
    fireEvent.click(screen.getByRole("button", { name: "Toggle filter" }));
    expect(onKeepOpen).toHaveBeenCalledTimes(1);
    expect(trigger).toHaveAttribute("aria-expanded", "true");

    // Default closeOnClick=true invokes handler and closes popover.
    fireEvent.click(settingsBtn);
    expect(onSettings).toHaveBeenCalledTimes(1);
    expect(trigger).toHaveAttribute("aria-expanded", "false");

    // Reopen and click danger item.
    fireEvent.click(trigger);
    expect(trigger).toHaveAttribute("aria-expanded", "true");
    fireEvent.click(deleteBtn);
    expect(onDelete).toHaveBeenCalledTimes(1);
    expect(trigger).toHaveAttribute("aria-expanded", "false");
  });

  it("passes vitest-axe in closed and open states", async () => {
    const { container } = await renderWithI18n(
      <Popover>
        <Popover.Trigger>Actions</Popover.Trigger>
        <Popover.Content ariaLabel="Item actions">
          <Popover.MenuItem icon="settings" onClick={vi.fn()}>
            Settings
          </Popover.MenuItem>
          <Popover.Divider />
          <Popover.MenuItem variant="danger" icon="trash" onClick={vi.fn()}>
            Delete
          </Popover.MenuItem>
        </Popover.Content>
      </Popover>,
    );

    expect(await axe(container)).toHaveNoViolations();

    fireEvent.click(screen.getByRole("button", { name: "Actions" }));
    expect(await axe(container)).toHaveNoViolations();
  });
});
