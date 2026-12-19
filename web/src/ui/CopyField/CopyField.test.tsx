import "@testing-library/jest-dom/vitest";
import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { CopyField } from "./CopyField";

const XSS_PAYLOAD = "<img src=x onerror=alert(1)>";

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

  it("falls back when clipboard.writeText rejects, resets copied label after 2.5s, and resets when value changes", async () => {
    vi.useFakeTimers();
    const writeText = vi.fn().mockRejectedValue(new Error("Permission denied"));
    Object.defineProperty(navigator, "clipboard", {
      configurable: true,
      value: { writeText },
    });

    const execCommand = vi.fn().mockReturnValue(true);
    Object.defineProperty(document, "execCommand", {
      configurable: true,
      value: execCommand,
    });

    const { rerender } = render(
      <CopyField
        label="Invite link"
        value="https://momiji.test/register#first"
        copyLabel="Copy link"
        copiedLabel="Copied!"
        unavailableLabel="Manual copy required."
      />,
    );

    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Copy link" }));
    });
    expect(execCommand).toHaveBeenCalledWith("copy");
    expect(screen.getByRole("button", { name: "Copied!" })).toBeInTheDocument();

    act(() => {
      vi.advanceTimersByTime(2500);
    });
    expect(screen.getByRole("button", { name: "Copy link" })).toBeInTheDocument();

    // If execCommand throws and clipboard rejects, show unavailable feedback and reset on value change.
    execCommand.mockImplementation(() => {
      throw new Error("execCommand failed");
    });
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Copy link" }));
    });
    expect(screen.getByText("Manual copy required.")).toBeInTheDocument();

    rerender(
      <CopyField
        label="Invite link"
        value="https://momiji.test/register#second"
        copyLabel="Copy link"
        copiedLabel="Copied!"
        unavailableLabel="Manual copy required."
      />,
    );
    expect(screen.queryByText("Manual copy required.")).not.toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Copy link" })).toBeInTheDocument();
  });

  it("renders HTML payloads in label, value, note, and feedback strictly as text without inline styles", async () => {
    const user = userEvent.setup();
    Object.defineProperty(navigator, "clipboard", {
      configurable: true,
      value: undefined,
    });
    Object.defineProperty(document, "execCommand", {
      configurable: true,
      value: vi.fn().mockReturnValue(false),
    });

    const { container } = render(
      <CopyField
        label={`Label ${XSS_PAYLOAD}`}
        value={XSS_PAYLOAD}
        copyLabel={`Copy ${XSS_PAYLOAD}`}
        copiedLabel={`Copied ${XSS_PAYLOAD}`}
        note={`Note ${XSS_PAYLOAD}`}
        unavailableLabel={`Unavailable ${XSS_PAYLOAD}`}
      />,
    );

    expect(screen.getByLabelText(`Label ${XSS_PAYLOAD}`)).toHaveValue(XSS_PAYLOAD);
    expect(screen.getByText(`Note ${XSS_PAYLOAD}`)).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: `Copy ${XSS_PAYLOAD}` }));
    expect(await screen.findByRole("status")).toHaveTextContent(`Unavailable ${XSS_PAYLOAD}`);

    expect(container.querySelector("img")).toBeNull();
    expect(container.querySelector("[style]")).toBeNull();
  });

  it("passes vitest-axe in default, copied, and clipboard-unavailable states", async () => {
    const user = userEvent.setup();
    const writeText = vi.fn().mockResolvedValue(undefined);
    Object.defineProperty(navigator, "clipboard", {
      configurable: true,
      value: { writeText },
    });

    const { container, unmount } = render(
      <CopyField
        label="One-time invite link"
        value="https://momiji.test/register#secret-token"
        copyLabel="Copy link"
        copiedLabel="Copied!"
        note="Share securely; shown once."
      />,
    );
    expect(await axe(container)).toHaveNoViolations();

    await user.click(screen.getByRole("button", { name: "Copy link" }));
    expect(await screen.findByRole("button", { name: "Copied!" })).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
    unmount();

    Object.defineProperty(navigator, "clipboard", {
      configurable: true,
      value: undefined,
    });
    Object.defineProperty(document, "execCommand", {
      configurable: true,
      value: vi.fn().mockReturnValue(false),
    });
    const unavailable = render(
      <CopyField
        label="Reset token"
        value="tok_12345"
        copyLabel="Copy"
        copiedLabel="Copied"
        unavailableLabel="Clipboard unavailable — copy manually."
      />,
    );
    await user.click(screen.getByRole("button", { name: "Copy" }));
    expect(await screen.findByRole("status")).toHaveTextContent("Clipboard unavailable");
    expect(await axe(unavailable.container)).toHaveNoViolations();
  });
});
