import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { type ReactElement, useRef, useState } from "react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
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

function stubShowModal(impl: (this: HTMLDialogElement) => void) {
  const original = Object.getOwnPropertyDescriptor(HTMLDialogElement.prototype, "showModal");
  Object.defineProperty(HTMLDialogElement.prototype, "showModal", {
    configurable: true,
    writable: true,
    value: vi.fn(impl),
  });
  return () => {
    if (original) {
      Object.defineProperty(HTMLDialogElement.prototype, "showModal", original);
    } else {
      Reflect.deleteProperty(HTMLDialogElement.prototype, "showModal");
    }
  };
}

function installVisualViewport(viewport: unknown) {
  const original = Object.getOwnPropertyDescriptor(window, "visualViewport");
  Object.defineProperty(window, "visualViewport", {
    configurable: true,
    value: viewport,
  });
  return () => {
    if (original) {
      Object.defineProperty(window, "visualViewport", original);
    } else {
      Reflect.deleteProperty(window, "visualViewport");
    }
  };
}

function readModalDialogCss(): string {
  const nodeProcess = (
    globalThis as {
      process?: {
        cwd?: () => string;
        getBuiltinModule?: (id: string) => unknown;
      };
    }
  ).process;
  const fs = nodeProcess?.getBuiltinModule?.("node:fs") as
    | {
        existsSync: (path: string) => boolean;
        readFileSync: (path: string, encoding: "utf8") => string;
      }
    | undefined;
  const cwd = nodeProcess?.cwd?.();
  if (!fs || !cwd) {
    return "";
  }
  const fromRoot = `${cwd}/web/src/ui/ModalDialog/ModalDialog.css`;
  const fromWeb = `${cwd}/src/ui/ModalDialog/ModalDialog.css`;
  return fs.readFileSync(fs.existsSync(fromWeb) ? fromWeb : fromRoot, "utf8");
}

function installClientHeight(value: number) {
  Object.defineProperty(document.documentElement, "clientHeight", {
    configurable: true,
    value,
  });
  return () => {
    Reflect.deleteProperty(document.documentElement, "clientHeight");
  };
}

type ViewportListenerType = "resize" | "scroll";

function createVisualViewportStub(initial: { height: number; offsetTop?: number }) {
  const listeners: Record<ViewportListenerType, EventListenerOrEventListenerObject[]> = {
    resize: [],
    scroll: [],
  };
  const viewport = {
    height: initial.height,
    offsetTop: initial.offsetTop ?? 0,
    addEventListener: vi.fn((type: string, listener: EventListenerOrEventListenerObject) => {
      if (type === "resize" || type === "scroll") {
        listeners[type].push(listener);
      }
    }),
    removeEventListener: vi.fn((type: string, listener: EventListenerOrEventListenerObject) => {
      if (type === "resize" || type === "scroll") {
        const index = listeners[type].indexOf(listener);
        if (index >= 0) {
          listeners[type].splice(index, 1);
        }
      }
    }),
  };
  const emit = (type: ViewportListenerType) => {
    for (const listener of [...listeners[type]]) {
      if (typeof listener === "function") {
        listener(new Event(type));
      } else {
        listener.handleEvent(new Event(type));
      }
    }
  };
  return { viewport, listeners, emit };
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

function UnstableInitialFocusHarness() {
  const inputRef = useRef<HTMLInputElement | null>(null);
  const [, setRevision] = useState(0);
  return (
    <>
      <button type="button" onClick={() => setRevision((revision) => revision + 1)}>
        Rerender dialog
      </button>
      <ModalDialog
        open
        title="Unstable focus target"
        initialFocusRef={{ current: inputRef.current }}
        onClose={vi.fn()}
      >
        <input ref={inputRef} aria-label="Search query" />
        <button type="button">Other action</button>
      </ModalDialog>
    </>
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

    // Normal Escape closes dialog and restores focus without scrolling.
    const restoreFocusSpy = vi.spyOn(trigger, "focus");
    fireEvent.keyDown(dialog, { key: "Escape" });
    expect(dialog).not.toHaveAttribute("open");
    expect(document.activeElement).toBe(trigger);
    expect(restoreFocusSpy).toHaveBeenCalledWith({ preventScroll: true });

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

  it("moves focus to initialFocusRef even when native showModal focuses another descendant", async () => {
    const restoreShowModal = stubShowModal(function (this: HTMLDialogElement) {
      this.setAttribute("open", "");
      this.querySelector<HTMLElement>(".modal-dialog-close")?.focus();
    });
    const inputFocusSpy = vi.spyOn(HTMLInputElement.prototype, "focus");

    try {
      await renderWithI18n(<InitialFocusHarness />);
      const input = screen.getByRole("textbox", { name: "Search query" });
      expect(document.activeElement).toBe(input);
      expect(inputFocusSpy).toHaveBeenCalledTimes(1);
      expect(inputFocusSpy).toHaveBeenCalledWith({ preventScroll: true });
    } finally {
      restoreShowModal();
    }
  });

  it("does not issue an extra focus call when showModal already focused initialFocusRef", async () => {
    const restoreShowModal = stubShowModal(function (this: HTMLDialogElement) {
      this.setAttribute("open", "");
      this.querySelector<HTMLElement>("input")?.focus();
    });
    const inputFocusSpy = vi.spyOn(HTMLInputElement.prototype, "focus");

    try {
      await renderWithI18n(<InitialFocusHarness />);
      const input = screen.getByRole("textbox", { name: "Search query" });
      expect(document.activeElement).toBe(input);
      expect(inputFocusSpy).toHaveBeenCalledTimes(1);
      expect(inputFocusSpy).toHaveBeenCalledWith();
      expect(inputFocusSpy).not.toHaveBeenCalledWith({ preventScroll: true });
    } finally {
      restoreShowModal();
    }
  });

  it("focuses the first focusable element with preventScroll when no initialFocusRef is set", async () => {
    const restoreShowModal = stubShowModal(function (this: HTMLDialogElement) {
      this.setAttribute("open", "");
    });

    try {
      await renderWithI18n(<ModalDialogHarness />);
      const trigger = screen.getByRole("button", { name: "Open modal" });
      const dialog = document.querySelector<HTMLDialogElement>("dialog.modal-dialog");
      const closeButton = dialog?.querySelector<HTMLButtonElement>(".modal-dialog-close");
      expect(closeButton).not.toBeNull();
      if (!closeButton) {
        return;
      }
      const closeFocusSpy = vi.spyOn(closeButton, "focus");
      trigger.focus();
      fireEvent.click(trigger);

      expect(document.activeElement).toBe(closeButton);
      expect(closeFocusSpy).toHaveBeenCalledWith({ preventScroll: true });
    } finally {
      restoreShowModal();
    }
  });

  it("does not re-steal focus when initialFocusRef identity changes while already open", async () => {
    await renderWithI18n(<UnstableInitialFocusHarness />);
    const otherAction = screen.getByRole("button", { name: "Other action" });
    otherAction.focus();
    expect(document.activeElement).toBe(otherAction);

    fireEvent.click(screen.getByRole("button", { name: "Rerender dialog" }));
    expect(document.activeElement).toBe(otherAction);
  });

  it("tracks visualViewport bounds, cleans up across repeated open/close, and cleans up on unmount while open", async () => {
    const { viewport, listeners, emit } = createVisualViewportStub({
      height: 420,
      offsetTop: 30,
    });
    const restoreVisualViewport = installVisualViewport(viewport);
    const restoreClientHeight = installClientHeight(800);

    try {
      const { unmount } = await renderWithI18n(<ModalDialogHarness />);
      const trigger = screen.getByRole("button", { name: "Open modal" });
      const dialog = document.querySelector<HTMLDialogElement>("dialog.modal-dialog");
      expect(dialog).not.toBeNull();
      if (!dialog) {
        return;
      }
      const expectNoViewportState = () => {
        expect(dialog.style.getPropertyValue("--modal-viewport-block-size")).toBe("");
        expect(dialog.style.getPropertyValue("--modal-viewport-block-start")).toBe("");
        expect(dialog.style.getPropertyValue("--modal-viewport-block-end")).toBe("");
        expect(listeners.resize).toHaveLength(0);
        expect(listeners.scroll).toHaveLength(0);
      };
      expectNoViewportState();

      fireEvent.click(trigger);
      expect(screen.getByRole("dialog", { name: "Add to collection" })).toBe(dialog);
      expect(listeners.resize).toHaveLength(1);
      expect(listeners.scroll).toHaveLength(1);
      expect(dialog.style.getPropertyValue("--modal-viewport-block-size")).toBe("420px");
      expect(dialog.style.getPropertyValue("--modal-viewport-block-start")).toBe("30px");
      expect(dialog.style.getPropertyValue("--modal-viewport-block-end")).toBe("350px");

      viewport.height = 300;
      viewport.offsetTop = 20;
      emit("resize");
      expect(dialog.style.getPropertyValue("--modal-viewport-block-size")).toBe("300px");
      expect(dialog.style.getPropertyValue("--modal-viewport-block-start")).toBe("20px");
      expect(dialog.style.getPropertyValue("--modal-viewport-block-end")).toBe("480px");

      viewport.offsetTop = 40;
      emit("scroll");
      expect(dialog.style.getPropertyValue("--modal-viewport-block-start")).toBe("40px");
      expect(dialog.style.getPropertyValue("--modal-viewport-block-end")).toBe("460px");

      fireEvent.keyDown(dialog, { key: "Escape" });
      expect(dialog).not.toHaveAttribute("open");
      expectNoViewportState();

      fireEvent.click(trigger);
      expect(listeners.resize).toHaveLength(1);
      expect(listeners.scroll).toHaveLength(1);
      expect(dialog.style.getPropertyValue("--modal-viewport-block-size")).toBe("300px");
      expect(dialog.style.getPropertyValue("--modal-viewport-block-start")).toBe("40px");
      expect(dialog.style.getPropertyValue("--modal-viewport-block-end")).toBe("460px");

      fireEvent.keyDown(dialog, { key: "Escape" });
      expect(dialog).not.toHaveAttribute("open");
      expectNoViewportState();

      fireEvent.click(trigger);
      expect(listeners.resize).toHaveLength(1);
      expect(listeners.scroll).toHaveLength(1);
      expect(dialog.style.getPropertyValue("--modal-viewport-block-start")).toBe("40px");

      unmount();
      expect(dialog.style.getPropertyValue("--modal-viewport-block-size")).toBe("");
      expect(dialog.style.getPropertyValue("--modal-viewport-block-start")).toBe("");
      expect(dialog.style.getPropertyValue("--modal-viewport-block-end")).toBe("");
      expect(listeners.resize).toHaveLength(0);
      expect(listeners.scroll).toHaveLength(0);
    } finally {
      restoreVisualViewport();
      restoreClientHeight();
    }
  });

  it("leaves viewport state unset when visualViewport is unavailable", async () => {
    const restoreVisualViewport = installVisualViewport(undefined);
    try {
      await renderWithI18n(<ModalDialogHarness />);
      const trigger = screen.getByRole("button", { name: "Open modal" });
      const dialog = document.querySelector<HTMLDialogElement>("dialog.modal-dialog");
      expect(dialog).not.toBeNull();
      if (!dialog) {
        return;
      }

      fireEvent.click(trigger);
      expect(dialog).toHaveAttribute("open");
      expect(dialog.style.getPropertyValue("--modal-viewport-block-size")).toBe("");
      expect(dialog.style.getPropertyValue("--modal-viewport-block-start")).toBe("");
      expect(dialog.style.getPropertyValue("--modal-viewport-block-end")).toBe("");
    } finally {
      restoreVisualViewport();
    }
  });

  it("ignores zero, negative, and non-finite visualViewport heights until a valid height is reported", async () => {
    const { viewport, listeners, emit } = createVisualViewportStub({
      height: 0,
      offsetTop: 10,
    });
    const restoreVisualViewport = installVisualViewport(viewport);
    const restoreClientHeight = installClientHeight(800);

    try {
      await renderWithI18n(<ModalDialogHarness />);
      const trigger = screen.getByRole("button", { name: "Open modal" });
      const dialog = document.querySelector<HTMLDialogElement>("dialog.modal-dialog");
      expect(dialog).not.toBeNull();
      if (!dialog) {
        return;
      }

      fireEvent.click(trigger);
      expect(listeners.resize).toHaveLength(1);
      expect(dialog.style.getPropertyValue("--modal-viewport-block-size")).toBe("");

      for (const invalidHeight of [Number.NaN, Number.POSITIVE_INFINITY, -20]) {
        viewport.height = invalidHeight;
        emit("resize");
        expect(dialog.style.getPropertyValue("--modal-viewport-block-size")).toBe("");
        expect(dialog.style.getPropertyValue("--modal-viewport-block-start")).toBe("");
        expect(dialog.style.getPropertyValue("--modal-viewport-block-end")).toBe("");
      }

      viewport.height = 320;
      emit("resize");
      expect(dialog.style.getPropertyValue("--modal-viewport-block-size")).toBe("320px");
      expect(dialog.style.getPropertyValue("--modal-viewport-block-start")).toBe("10px");
      expect(dialog.style.getPropertyValue("--modal-viewport-block-end")).toBe("470px");
    } finally {
      restoreVisualViewport();
      restoreClientHeight();
    }
  });

  it("falls back to window.innerHeight when documentElement.clientHeight is unavailable", async () => {
    const { viewport } = createVisualViewportStub({ height: 400, offsetTop: 50 });
    const restoreVisualViewport = installVisualViewport(viewport);
    const restoreClientHeight = installClientHeight(0);
    const originalInnerHeight = Object.getOwnPropertyDescriptor(window, "innerHeight");
    Object.defineProperty(window, "innerHeight", {
      configurable: true,
      value: 600,
    });

    try {
      await renderWithI18n(<ModalDialogHarness />);
      const trigger = screen.getByRole("button", { name: "Open modal" });
      const dialog = document.querySelector<HTMLDialogElement>("dialog.modal-dialog");
      expect(dialog).not.toBeNull();
      if (!dialog) {
        return;
      }

      fireEvent.click(trigger);
      expect(dialog.style.getPropertyValue("--modal-viewport-block-end")).toBe("150px");
    } finally {
      restoreVisualViewport();
      restoreClientHeight();
      if (originalInnerHeight) {
        Object.defineProperty(window, "innerHeight", originalInnerHeight);
      } else {
        Reflect.deleteProperty(window, "innerHeight");
      }
    }
  });

  it("reserves safe-area insets in dialog bounds and sizing", () => {
    const css = readModalDialogCss();
    expect(css.length).toBeGreaterThan(0);
    for (const edge of ["top", "bottom", "left", "right"]) {
      expect(css).toContain(`env(safe-area-inset-${edge}, 0px)`);
    }
    expect(css).toContain("--modal-safe-block-start");
    expect(css).toContain("--modal-safe-block-end");
    expect(css).toContain("--modal-safe-viewport-block-size");
    expect(css).toContain("inset-block-start: var(--modal-safe-block-start)");
    expect(css).toContain("inset-block-end: var(--modal-safe-block-end)");
    expect(css).toContain("max-inline-size: var(--modal-available-inline-size)");
    expect(css).toContain("overscroll-behavior: contain");
    expect(css).toContain("scroll-padding-block: var(--space-4)");
    expect(css).toContain("--radius-sheet");
    expect(css).toContain("--modal-sheet-footer-safe-end");
  });

  it("defaults to dialog mobile presentation and supports opt-in sheet presentation with zero axe violations", async () => {
    const { container, i18n, rerender } = await renderWithI18n(
      <ModalDialog open title="Default presentation" onClose={vi.fn()}>
        <p>Body</p>
      </ModalDialog>,
    );

    const dialog = screen.getByRole("dialog", { name: "Default presentation" });
    expect(dialog).toHaveAttribute("data-mobile-presentation", "dialog");

    rerender(
      <I18nextProvider i18n={i18n}>
        <ModalDialog
          open
          title="Sheet presentation"
          description="Mobile bottom sheet."
          mobilePresentation="sheet"
          onClose={vi.fn()}
          footer={<button type="button">Done</button>}
        >
          <p>Sheet body content.</p>
        </ModalDialog>
      </I18nextProvider>,
    );

    const sheetDialog = screen.getByRole("dialog", { name: "Sheet presentation" });
    expect(sheetDialog).toHaveAttribute("data-mobile-presentation", "sheet");
    expect(await axe(container)).toHaveNoViolations();
  });

  it("sets progressive closedby attribute based on busy state and renders tonal ModalDialog.Header + ModalDialog.Title", async () => {
    const { container, i18n, rerender } = await renderWithI18n(
      <ModalDialog open busy={false} onClose={vi.fn()}>
        <ModalDialog.Header variant="tonal">
          <ModalDialog.Title>Add vocabulary for 生</ModalDialog.Title>
          <p>Live, birth</p>
        </ModalDialog.Header>
        <ModalDialog.Body>
          <p>Picker body</p>
        </ModalDialog.Body>
      </ModalDialog>,
    );

    const dialog = screen.getByRole("dialog", { name: "Add vocabulary for 生" });
    expect(dialog).toHaveAttribute("closedby", "any");
    expect(container.querySelector(".modal-dialog-head--tonal")).toBeInTheDocument();
    expect(within(dialog).getByText("Live, birth")).toBeInTheDocument();
    expect(within(dialog).getAllByRole("heading", { level: 2 })).toHaveLength(1);
    expect(dialog.querySelector(".visually-hidden")).toBeNull();
    expect(await axe(container)).toHaveNoViolations();

    rerender(
      <I18nextProvider i18n={i18n}>
        <ModalDialog open title="Add vocabulary for 生" busy onClose={vi.fn()}>
          <p>Picker body</p>
        </ModalDialog>
      </I18nextProvider>,
    );

    expect(dialog).toHaveAttribute("closedby", "none");
  });

  it("throws when open without title or compound ModalDialog.Header + ModalDialog.Title", async () => {
    const consoleError = vi.spyOn(console, "error").mockImplementation(() => undefined);
    try {
      await expect(
        renderWithI18n(
          <ModalDialog open onClose={vi.fn()}>
            <p>Missing title</p>
          </ModalDialog>,
        ),
      ).rejects.toThrow(
        "ModalDialog requires either a title prop or <ModalDialog.Header> with <ModalDialog.Title>",
      );

      await expect(
        renderWithI18n(
          <ModalDialog open onClose={vi.fn()}>
            <ModalDialog.Header>
              <span>No title slot</span>
            </ModalDialog.Header>
          </ModalDialog>,
        ),
      ).rejects.toThrow(
        "ModalDialog requires either a title prop or <ModalDialog.Header> with <ModalDialog.Title>",
      );
    } finally {
      consoleError.mockRestore();
    }
  });

  it("passes vitest-axe for open ModalDialog and ConfirmDialog (default and danger)", async () => {
    const { container, i18n, rerender } = await renderWithI18n(
      <ModalDialog
        open
        title="Add to collection"
        description="Choose a target deck."
        onClose={vi.fn()}
        footer={<button type="button">Done</button>}
      >
        <ModalDialog.Body>
          <p>Dialog body content.</p>
        </ModalDialog.Body>
      </ModalDialog>,
    );
    expect(await axe(container)).toHaveNoViolations();

    rerender(
      <I18nextProvider i18n={i18n}>
        <ConfirmDialog
          open
          title="Delete collection?"
          description="This cannot be undone."
          confirmLabel="Delete"
          cancelLabel="Cancel"
          variant="danger"
          onConfirm={vi.fn()}
          onCancel={vi.fn()}
        />
      </I18nextProvider>,
    );
    expect(await axe(container)).toHaveNoViolations();
  });
});
