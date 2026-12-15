import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { type ReactElement, useRef, useState } from "react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ThemedSelect } from "../ThemedSelect/ThemedSelect";
import { ConfirmDialog } from "./ConfirmDialog";
import { ModalDialog } from "./ModalDialog";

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

function ModalDialogHarness() {
  const [open, setOpen] = useState(false);
  const [busy, setBusy] = useState(false);
  return (
    <>
      <button type="button" onClick={() => setOpen(true)}>
        Open modal
      </button>
      <button type="button" onClick={() => setBusy((prev) => !prev)}>
        Toggle busy
      </button>
      <ModalDialog
        open={open}
        title="Add to collection"
        description="Choose a target deck."
        busy={busy}
        onClose={() => setOpen(false)}
        footer={<span>Footer slot</span>}
      >
        <button type="button">Inside action</button>
      </ModalDialog>
    </>
  );
}

function CompoundModalFormHarness({ onSubmit }: { onSubmit: () => void }) {
  const [open, setOpen] = useState(true);
  const [role, setRole] = useState<"viewer" | "editor">("viewer");
  return (
    <ModalDialog
      open={open}
      title="Edit member"
      description="Adjust role permissions."
      onClose={() => setOpen(false)}
    >
      <form
        onSubmit={(e) => {
          e.preventDefault();
          onSubmit();
        }}
      >
        <ModalDialog.Body>
          <ThemedSelect
            ariaLabel="Role"
            value={role}
            onChange={setRole}
            options={[
              { value: "viewer", label: "Viewer" },
              { value: "editor", label: "Editor" },
            ]}
          />
        </ModalDialog.Body>
        <ModalDialog.Footer>
          <button type="submit">Save role</button>
        </ModalDialog.Footer>
      </form>
    </ModalDialog>
  );
}

function InitialFocusHarness() {
  const inputRef = useRef<HTMLInputElement>(null);
  return (
    <ModalDialog open title="Quick jump" initialFocusRef={inputRef} onClose={vi.fn()}>
      <input ref={inputRef} aria-label="Search query" />
    </ModalDialog>
  );
}

describe("ModalDialog & ConfirmDialog", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("opens native dialog, restores focus on close, and respects busy backdrop/Escape guards", async () => {
    await renderWithI18n(<ModalDialogHarness />);
    const trigger = screen.getByRole("button", { name: "Open modal" });
    trigger.focus();
    fireEvent.click(trigger);

    const dialog = screen.getByRole("dialog", { name: "Add to collection" });
    expect(dialog).toHaveAttribute("open");
    expect(dialog).toHaveAttribute("aria-modal", "true");
    expect(screen.getByText("Choose a target deck.")).toBeInTheDocument();
    expect(screen.getByText("Footer slot")).toBeInTheDocument();

    // IME Escape does not close dialog.
    fireEvent.keyDown(dialog, { key: "Escape", isComposing: true });
    expect(dialog).toHaveAttribute("open");

    // Normal Escape closes dialog and restores focus.
    fireEvent.keyDown(dialog, { key: "Escape" });
    expect(dialog).not.toHaveAttribute("open");
    expect(document.activeElement).toBe(trigger);

    // Reopen and verify busy blocks Escape, close button, and backdrop pointer clicks.
    fireEvent.click(trigger);
    fireEvent.click(screen.getByRole("button", { name: "Toggle busy" }));
    expect(dialog).toHaveAttribute("aria-busy", "true");
    expect(within(dialog).getByRole("button", { name: "Close" })).toBeDisabled();

    fireEvent.keyDown(dialog, { key: "Escape" });
    expect(dialog).toHaveAttribute("open");

    fireEvent.pointerDown(dialog, { clientX: -10, clientY: -10 });
    fireEvent.pointerUp(dialog, { clientX: -10, clientY: -10 });
    expect(dialog).toHaveAttribute("open");

    // Unbusy allows backdrop pointerDown+pointerUp outside dialog to close.
    fireEvent.click(screen.getByRole("button", { name: "Toggle busy" }));
    fireEvent.pointerDown(dialog, { clientX: -10, clientY: -10 });
    fireEvent.pointerUp(dialog, { clientX: -10, clientY: -10 });
    expect(dialog).not.toHaveAttribute("open");
  });

  it("supports ModalDialog.Body and ModalDialog.Footer inside <form> and keeps dialog open when ThemedSelect consumes Escape", async () => {
    const onSubmit = vi.fn();
    const { container } = await renderWithI18n(<CompoundModalFormHarness onSubmit={onSubmit} />);

    const dialog = screen.getByRole("dialog", { name: "Edit member" });
    const form = container.querySelector(".modal-dialog-inner > form");
    expect(form).not.toBeNull();
    expect(form?.querySelector(":scope > .modal-dialog-body")).not.toBeNull();
    expect(form?.querySelector(":scope > .modal-dialog-footer")).not.toBeNull();
    expect(within(dialog).getByText("Adjust role permissions.")).toBeInTheDocument();

    // Open ThemedSelect inside dialog and press Escape: only select closes, dialog stays open.
    const selectTrigger = within(dialog).getByRole("combobox", { name: "Role" });
    fireEvent.click(selectTrigger);
    expect(selectTrigger).toHaveAttribute("aria-expanded", "true");
    fireEvent.keyDown(selectTrigger, { key: "Escape" });
    expect(selectTrigger).toHaveAttribute("aria-expanded", "false");
    expect(document.activeElement).toBe(selectTrigger);
    expect(dialog).toHaveAttribute("open");

    // Verify form submit inside ModalDialog.Body + ModalDialog.Footer.
    fireEvent.click(screen.getByRole("button", { name: "Save role" }));
    expect(onSubmit).toHaveBeenCalledTimes(1);

    // Escape when select is closed closes the dialog.
    fireEvent.keyDown(selectTrigger, { key: "Escape" });
    expect(dialog).not.toHaveAttribute("open");
  });

  it("does not close ModalDialog on outside backdrop click while an in-dialog ThemedSelect or native popover is open", async () => {
    await renderWithI18n(<CompoundModalFormHarness onSubmit={vi.fn()} />);
    const dialog = screen.getByRole("dialog", { name: "Edit member" });
    const selectTrigger = within(dialog).getByRole("combobox", { name: "Role" });

    // Open in-dialog ThemedSelect (fallback data-open="true" in jsdom) and click backdrop: dialog stays open.
    fireEvent.click(selectTrigger);
    expect(selectTrigger).toHaveAttribute("aria-expanded", "true");
    fireEvent.pointerDown(dialog, { clientX: -10, clientY: -10 });
    fireEvent.pointerUp(dialog, { clientX: -10, clientY: -10 });
    expect(dialog).toHaveAttribute("open");

    // Simulate a native Top-Layer [popover]:popover-open match inside dialog: backdrop click keeps dialog open.
    const originalQuerySelector = dialog.querySelector.bind(dialog);
    const nativePopoverSpy = vi
      .spyOn(dialog, "querySelector")
      .mockImplementation((selector: string) => {
        if (selector === "[popover]:popover-open") {
          return document.createElement("div");
        }
        return originalQuerySelector(selector);
      });
    fireEvent.pointerDown(dialog, { clientX: -10, clientY: -10 });
    fireEvent.pointerUp(dialog, { clientX: -10, clientY: -10 });
    expect(dialog).toHaveAttribute("open");
    nativePopoverSpy.mockRestore();

    // Once the select closes, a backdrop click closes the dialog normally.
    fireEvent.keyDown(selectTrigger, { key: "Escape" });
    expect(selectTrigger).toHaveAttribute("aria-expanded", "false");
    fireEvent.pointerDown(dialog, { clientX: -10, clientY: -10 });
    fireEvent.pointerUp(dialog, { clientX: -10, clientY: -10 });
    expect(dialog).not.toHaveAttribute("open");
  });

  it("renders ConfirmDialog default and danger variants with leading trash icon and optional override", async () => {
    const onConfirm = vi.fn();
    const onCancel = vi.fn();
    const { i18n, rerender } = await renderWithI18n(
      <ConfirmDialog
        open
        title="Delete collection?"
        description="This cannot be undone."
        confirmLabel="Delete"
        cancelLabel="Cancel"
        variant="danger"
        onConfirm={onConfirm}
        onCancel={onCancel}
      />,
    );

    const confirmBtn = screen.getByRole("button", { name: "Delete" });
    expect(confirmBtn).toHaveClass("btn-danger");
    expect(confirmBtn.querySelector("svg")).not.toBeNull();
    fireEvent.click(confirmBtn);
    expect(onConfirm).toHaveBeenCalledTimes(1);

    fireEvent.click(screen.getByRole("button", { name: "Cancel" }));
    expect(onCancel).toHaveBeenCalledTimes(1);

    rerender(
      <I18nextProvider i18n={i18n}>
        <ConfirmDialog
          open
          title="Save changes?"
          confirmLabel="Confirm"
          cancelLabel="Cancel"
          variant="default"
          confirmIcon="check"
          busy
          onConfirm={onConfirm}
          onCancel={onCancel}
        />
      </I18nextProvider>,
    );

    const busyConfirm = screen.getByRole("button", { name: "Confirm" });
    expect(busyConfirm).toHaveClass("btn-primary");
    expect(busyConfirm.querySelector("svg")).not.toBeNull();
    expect(busyConfirm).toBeDisabled();
    expect(busyConfirm).toHaveAttribute("aria-busy", "true");
    expect(screen.getByRole("button", { name: "Cancel" })).toBeDisabled();
  });

  it("focuses initialFocusRef element when opened", async () => {
    await renderWithI18n(<InitialFocusHarness />);
    expect(document.activeElement).toBe(screen.getByRole("textbox", { name: "Search query" }));
  });

  it("ignores Escape and native cancel events while a descendant [popover]:popover-open is open", async () => {
    const onClose = vi.fn();
    await renderWithI18n(
      <ModalDialog open title="With popover" onClose={onClose}>
        <ModalDialog.Body>
          <p>Body</p>
        </ModalDialog.Body>
      </ModalDialog>,
    );

    const dialog = screen.getByRole("dialog", { name: "With popover" });
    const originalQuerySelector = dialog.querySelector.bind(dialog);
    const popoverSpy = vi.spyOn(dialog, "querySelector").mockImplementation((selector: string) => {
      if (selector === "[popover]:popover-open") {
        return document.createElement("div");
      }
      return originalQuerySelector(selector);
    });

    fireEvent.keyDown(dialog, { key: "Escape" });
    fireEvent(dialog, new Event("cancel", { cancelable: true }));
    expect(onClose).not.toHaveBeenCalled();

    popoverSpy.mockRestore();
    fireEvent.keyDown(dialog, { key: "Escape" });
    expect(onClose).toHaveBeenCalledTimes(1);
  });
});
