import "@testing-library/jest-dom/vitest";
import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { CopyField } from "./CopyField";

describe("CopyField", () => {
  const originalClipboard = navigator.clipboard;

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
    vi.useRealTimers();
    Object.defineProperty(navigator, "clipboard", {
      configurable: true,
      value: originalClipboard,
    });
  });

  it("renders recessed tonal well, read-only input, and copies via navigator.clipboard", async () => {
    const writeText = vi.fn().mockResolvedValue(undefined);
    const onCopy = vi.fn();
    Object.defineProperty(navigator, "clipboard", {
      configurable: true,
      value: { writeText },
    });

    const { container } = render(
      <CopyField
        label="One-time invite link"
        value="https://momiji.test/register#secret-token"
        copyLabel="Copy link"
        copiedLabel="Copied!"
        note="Share securely; shown once."
        onCopy={onCopy}
      />,
    );

    const surface = container.querySelector(".momiji-surface");
    expect(surface).toHaveAttribute("data-variant", "well");
    expect(surface).toHaveAttribute("data-tone", "recessed");

    const input = screen.getByLabelText("One-time invite link") as HTMLInputElement;
    expect(input).toHaveAttribute("readonly");
    expect(input.value).toBe("https://momiji.test/register#secret-token");
    expect(screen.getByText("Share securely; shown once.")).toBeInTheDocument();

    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Copy link" }));
    });

    expect(writeText).toHaveBeenCalledWith("https://momiji.test/register#secret-token");
    expect(onCopy).toHaveBeenCalledTimes(1);
    expect(screen.getByRole("button", { name: "Copied!" })).toBeInTheDocument();
    expect(container.querySelector('[aria-live="polite"]')).toHaveTextContent("Copied!");
  });

  it("falls back to selecting the input when clipboard API is unavailable", async () => {
    Object.defineProperty(navigator, "clipboard", {
      configurable: true,
      value: undefined,
    });

    render(
      <CopyField
        label="Reset token"
        value="tok_12345"
        copyLabel="Copy"
        copiedLabel="Copied"
        unavailableLabel="Clipboard unavailable — copy manually."
      />,
    );

    const input = screen.getByLabelText("Reset token") as HTMLInputElement;
    const selectSpy = vi.spyOn(input, "select");

    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Copy" }));
    });

    expect(selectSpy).toHaveBeenCalled();
    expect(input).toHaveFocus();
    expect(screen.getByText("Clipboard unavailable — copy manually.")).toBeInTheDocument();
  });
});
