import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { ToastProvider, useToast } from "./ToastProvider";

function ToastHarness({ onAction }: { onAction?: () => void } = {}) {
  const toast = useToast();
  return (
    <>
      <button type="button" onClick={() => toast.show("Saved entry", "success")}>
        Show success
      </button>
      <button type="button" onClick={() => toast.show("Failed sync", "error")}>
        Show error
      </button>
      <button type="button" onClick={() => toast.show("Notice", "info")}>
        Show info
      </button>
      <button
        type="button"
        onClick={() =>
          toast.show("Saved entry", "success", {
            action: { label: "Undo", onClick: () => onAction?.() },
          })
        }
      >
        Show with action
      </button>
    </>
  );
}

function BadToastConsumer() {
  useToast();
  return null;
}

describe("ToastProvider & useToast", () => {
  afterEach(() => {
    cleanup();
  });

  it("throws when useToast is called outside ToastProvider", () => {
    expect(() => render(<BadToastConsumer />)).toThrow(
      "useToast must be used within ToastProvider",
    );
  });

  it("shows, announces, caps at 4, and dismisses toasts via button and Escape while respecting open dialogs", async () => {
    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    render(
      <I18nextProvider i18n={i18n}>
        <ToastProvider>
          <ToastHarness />
        </ToastProvider>
      </I18nextProvider>,
    );

    fireEvent.click(screen.getByRole("button", { name: "Show success" }));
    const region = screen.getByRole("region", { name: "Notifications" });
    expect(region).toBeInTheDocument();
    expect(screen.getByText("Saved entry")).toBeInTheDocument();
    expect(document.querySelector(".toast")).toHaveAttribute("data-level", "success");

    // Error toast triggers alert live region.
    fireEvent.click(screen.getByRole("button", { name: "Show error" }));
    expect(screen.getByText("Failed sync")).toBeInTheDocument();

    // Escape dismisses newest toast ("Failed sync").
    fireEvent.keyDown(document, { key: "Escape" });
    expect(screen.queryByText("Failed sync")).not.toBeInTheDocument();
    expect(screen.getByText("Saved entry")).toBeInTheDocument();

    // Open dialog blocks global Escape dismissal of toasts.
    const dialog = document.createElement("dialog");
    dialog.setAttribute("open", "");
    document.body.appendChild(dialog);
    fireEvent.keyDown(document, { key: "Escape" });
    expect(screen.getByText("Saved entry")).toBeInTheDocument();
    dialog.remove();

    // Dismiss via close button.
    fireEvent.click(screen.getByRole("button", { name: "Dismiss notification: Saved entry" }));
    expect(screen.queryByText("Saved entry")).not.toBeInTheDocument();

    // Enqueue > 4 toasts caps active count at 4.
    for (let i = 0; i < 5; i++) {
      fireEvent.click(screen.getByRole("button", { name: "Show info" }));
    }
    expect(document.querySelectorAll(".toast")).toHaveLength(4);
  });

  it("restores focus cleanly when dismissing a focused toast", async () => {
    const i18n = await createI18nInstance({
      lng: "en",
      plugins: [initReactI18next],
    });

    render(
      <I18nextProvider i18n={i18n}>
        <ToastProvider>
          <ToastHarness />
        </ToastProvider>
      </I18nextProvider>,
    );

    const trigger = screen.getByRole("button", { name: "Show success" });
    trigger.focus();
    fireEvent.click(trigger);

    const closeBtn = await screen.findByRole("button", {
      name: "Dismiss notification: Saved entry",
    });
    closeBtn.focus();
    fireEvent.click(closeBtn);

    await waitFor(() => {
      expect(
        screen.queryByRole("button", { name: "Dismiss notification: Saved entry" }),
      ).not.toBeInTheDocument();
      expect(document.activeElement).toBe(trigger);
    });
  });

  it("passes vitest-axe with success, error, and info toasts visible", async () => {
    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    const { container } = render(
      <I18nextProvider i18n={i18n}>
        <ToastProvider>
          <ToastHarness />
        </ToastProvider>
      </I18nextProvider>,
    );

    fireEvent.click(screen.getByRole("button", { name: "Show success" }));
    fireEvent.click(screen.getByRole("button", { name: "Show error" }));
    fireEvent.click(screen.getByRole("button", { name: "Show info" }));

    expect(await axe(container)).toHaveNoViolations();
  });

  it("renders an optional action button before close, invokes onClick, dismisses, and passes vitest-axe", async () => {
    const onAction = vi.fn();
    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    const { container } = render(
      <I18nextProvider i18n={i18n}>
        <ToastProvider>
          <ToastHarness onAction={onAction} />
        </ToastProvider>
      </I18nextProvider>,
    );

    fireEvent.click(screen.getByRole("button", { name: "Show with action" }));

    const toastEl = container.querySelector(".toast");
    expect(toastEl).not.toBeNull();
    const buttons = toastEl ? Array.from(toastEl.querySelectorAll("button")) : [];
    expect(buttons).toHaveLength(2);
    expect(buttons[0]).toHaveClass("toast-action");
    expect(buttons[0]).toHaveTextContent("Undo");
    expect(buttons[1]).toHaveClass("toast-close");

    expect(await axe(container)).toHaveNoViolations();

    fireEvent.click(screen.getByRole("button", { name: "Undo" }));
    expect(onAction).toHaveBeenCalledTimes(1);
    expect(screen.queryByRole("button", { name: "Undo" })).not.toBeInTheDocument();
    expect(container.querySelector(".toast")).toBeNull();
  });

  it("guards toast action against double-click while closing and does not hijack focus when an action or close overlaps an open dialog", async () => {
    const onAction = vi.fn();
    let resolveAnimation: () => void = () => {};
    const animFinished = new Promise<void>((resolve) => {
      resolveAnimation = resolve;
    });
    const getAnimationsDescriptor = Object.getOwnPropertyDescriptor(
      Element.prototype,
      "getAnimations",
    );
    Object.defineProperty(Element.prototype, "getAnimations", {
      configurable: true,
      value: () => [{ finished: animFinished }],
    });

    try {
      const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
      const dialog = document.createElement("dialog");
      const dialogInput = document.createElement("input");
      dialog.appendChild(dialogInput);
      onAction.mockImplementation(() => {
        dialog.setAttribute("open", "");
        document.body.appendChild(dialog);
        dialogInput.focus();
      });

      render(
        <I18nextProvider i18n={i18n}>
          <ToastProvider>
            <ToastHarness onAction={onAction} />
          </ToastProvider>
        </I18nextProvider>,
      );

      const trigger = screen.getByRole("button", { name: "Show with action" });
      trigger.focus();
      fireEvent.click(trigger);

      const actionBtn = await screen.findByRole("button", { name: "Undo" });
      actionBtn.focus();
      fireEvent.click(actionBtn);
      fireEvent.click(actionBtn);
      expect(onAction).toHaveBeenCalledTimes(1);
      expect(document.activeElement).toBe(dialogInput);

      resolveAnimation();
      await waitFor(() => {
        expect(screen.queryByRole("button", { name: "Undo" })).not.toBeInTheDocument();
      });
      expect(document.activeElement).toBe(dialogInput);
      dialog.remove();

      // Normal close also skips restoring focus to prior trigger when a dialog is open at finalizeClose.
      let resolveSecondAnim: () => void = () => {};
      const secondAnimFinished = new Promise<void>((resolve) => {
        resolveSecondAnim = resolve;
      });
      Object.defineProperty(Element.prototype, "getAnimations", {
        configurable: true,
        value: () => [{ finished: secondAnimFinished }],
      });
      const showSuccessBtn = screen.getByRole("button", { name: "Show success" });
      showSuccessBtn.focus();
      fireEvent.click(showSuccessBtn);
      const closeBtn = await screen.findByRole("button", {
        name: "Dismiss notification: Saved entry",
      });
      closeBtn.focus();
      fireEvent.click(closeBtn);
      const lateDialog = document.createElement("dialog");
      lateDialog.setAttribute("open", "");
      document.body.appendChild(lateDialog);
      resolveSecondAnim();
      await waitFor(() => {
        expect(
          screen.queryByRole("button", { name: "Dismiss notification: Saved entry" }),
        ).not.toBeInTheDocument();
      });
      expect(document.activeElement).not.toBe(showSuccessBtn);
      lateDialog.remove();
    } finally {
      if (getAnimationsDescriptor) {
        Object.defineProperty(Element.prototype, "getAnimations", getAnimationsDescriptor);
      } else {
        Reflect.deleteProperty(Element.prototype, "getAnimations");
      }
    }
  });
});
