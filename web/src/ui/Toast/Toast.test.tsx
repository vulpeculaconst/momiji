import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, describe, expect, it } from "vitest";
import { axe } from "vitest-axe";
import { ToastProvider, useToast } from "./ToastProvider";

function ToastHarness() {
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
});
