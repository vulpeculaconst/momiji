import "@testing-library/jest-dom/vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { useRef, useState } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { type PopoverMode, useAnchorPopover } from "./useAnchorPopover";

interface HookHarnessProps {
  initialOpen?: boolean;
  popoverMode?: PopoverMode;
  useDistinctAnchor?: boolean;
  matchTriggerMinWidth?: boolean;
  onOpenChange?: (open: boolean) => void;
}

function HookHarness({
  initialOpen = false,
  popoverMode,
  useDistinctAnchor = false,
  matchTriggerMinWidth = false,
  onOpenChange,
}: HookHarnessProps) {
  const triggerRef = useRef<HTMLButtonElement | null>(null);
  const anchorRef = useRef<HTMLDivElement | null>(null);
  const panelRef = useRef<HTMLDivElement | null>(null);
  const [open, setOpen] = useState(initialOpen);
  const resolvedMode = popoverMode ?? "auto";

  const {
    isOpen,
    useNativePopover,
    resolvedPlacement,
    triggerId,
    panelId,
    open: show,
  } = useAnchorPopover({
    open,
    onOpenChange: (next) => {
      setOpen(next);
      onOpenChange?.(next);
    },
    triggerRef,
    anchorRef: useDistinctAnchor ? anchorRef : undefined,
    panelRef,
    popoverMode,
    matchTriggerMinWidth,
  });

  return (
    <div>
      <button
        type="button"
        ref={triggerRef}
        id={triggerId}
        aria-expanded={isOpen}
        aria-controls={panelId}
        onClick={() => show()}
      >
        Trigger
      </button>
      {useDistinctAnchor ? (
        <div ref={anchorRef} data-testid="anchor">
          Anchor
        </div>
      ) : null}
      <button type="button">Outside</button>
      <div
        ref={panelRef}
        id={panelId}
        data-testid="panel"
        data-resolved-placement={resolvedPlacement}
        data-open={isOpen ? "true" : undefined}
        popover={useNativePopover ? resolvedMode : undefined}
      >
        <button type="button">Inside panel</button>
      </div>
    </div>
  );
}

function mockRect(rect: Partial<DOMRect>): DOMRect {
  const left = rect.left ?? 0;
  const top = rect.top ?? 0;
  const width = rect.width ?? 0;
  const height = rect.height ?? 0;
  return {
    left,
    top,
    width,
    height,
    right: rect.right ?? left + width,
    bottom: rect.bottom ?? top + height,
    x: rect.x ?? left,
    y: rect.y ?? top,
    toJSON: () => ({}),
  };
}

function stubNativePopoverSupport(anchorPositioning: boolean) {
  Object.defineProperty(HTMLElement.prototype, "popover", {
    configurable: true,
    writable: true,
    value: null,
  });
  vi.stubGlobal("CSS", {
    supports: vi.fn((condition: string) =>
      anchorPositioning
        ? condition === "position-area: block-end" || condition === "anchor-name: --a"
        : false,
    ),
  });
}

describe("useAnchorPopover", () => {
  const originalPopoverDescriptor = Object.getOwnPropertyDescriptor(
    HTMLElement.prototype,
    "popover",
  );
  const originalInnerWidth = window.innerWidth;
  const originalInnerHeight = window.innerHeight;

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
    Object.defineProperty(window, "innerWidth", { configurable: true, value: originalInnerWidth });
    Object.defineProperty(window, "innerHeight", {
      configurable: true,
      value: originalInnerHeight,
    });
    if (originalPopoverDescriptor) {
      Object.defineProperty(HTMLElement.prototype, "popover", originalPopoverDescriptor);
    } else {
      Reflect.deleteProperty(HTMLElement.prototype, "popover");
    }
  });

  it("preserves default auto fallback behavior with triggerRef anchoring", () => {
    render(<HookHarness />);
    const trigger = screen.getByRole("button", { name: "Trigger" });
    const panel = screen.getByTestId("panel");

    expect(trigger).toHaveAttribute("aria-expanded", "false");
    expect(panel).not.toHaveAttribute("popover");

    fireEvent.click(trigger);
    expect(trigger).toHaveAttribute("aria-expanded", "true");
    expect(panel).toHaveAttribute("data-open", "true");

    fireEvent.pointerDown(trigger);
    expect(trigger).toHaveAttribute("aria-expanded", "true");
    fireEvent.pointerDown(panel);
    expect(trigger).toHaveAttribute("aria-expanded", "true");

    fireEvent.keyDown(window, { key: "Escape", isComposing: true });
    expect(trigger).toHaveAttribute("aria-expanded", "true");
    fireEvent.keyDown(window, { key: "Escape", keyCode: 229 });
    expect(trigger).toHaveAttribute("aria-expanded", "true");

    screen.getByRole("button", { name: "Inside panel" }).focus();
    fireEvent.keyDown(window, { key: "Escape" });
    expect(trigger).toHaveAttribute("aria-expanded", "false");
    expect(document.activeElement).toBe(trigger);

    fireEvent.click(trigger);
    fireEvent.pointerDown(screen.getByRole("button", { name: "Outside" }));
    expect(trigger).toHaveAttribute("aria-expanded", "false");
  });

  it("leaves native auto mode to UA light dismiss", () => {
    stubNativePopoverSupport(true);
    render(<HookHarness initialOpen />);
    const trigger = screen.getByRole("button", { name: "Trigger" });
    const panel = screen.getByTestId("panel");

    expect(panel).toHaveAttribute("popover", "auto");

    fireEvent.pointerDown(trigger);
    fireEvent.pointerDown(panel);
    fireEvent.pointerDown(screen.getByRole("button", { name: "Outside" }));
    expect(trigger).toHaveAttribute("aria-expanded", "true");
  });

  it("keeps native manual popover open on anchor/panel pointerdown and closes on outside pointerdown", () => {
    stubNativePopoverSupport(false);
    const onOpenChange = vi.fn();
    render(<HookHarness initialOpen popoverMode="manual" onOpenChange={onOpenChange} />);
    const trigger = screen.getByRole("button", { name: "Trigger" });
    const panel = screen.getByTestId("panel");
    const hidePopover = vi.fn();
    (panel as HTMLDivElement & { hidePopover?: () => void }).hidePopover = hidePopover;

    expect(panel).toHaveAttribute("popover", "manual");

    fireEvent.pointerDown(trigger);
    expect(trigger).toHaveAttribute("aria-expanded", "true");
    fireEvent.pointerDown(panel);
    expect(trigger).toHaveAttribute("aria-expanded", "true");
    expect(onOpenChange).not.toHaveBeenCalledWith(false);

    fireEvent.pointerDown(screen.getByRole("button", { name: "Outside" }));
    expect(trigger).toHaveAttribute("aria-expanded", "false");
    expect(onOpenChange).toHaveBeenCalledWith(false);
    expect(hidePopover).toHaveBeenCalledTimes(1);
  });

  it("binds CSS anchor positioning to anchorRef and cleans up in manual native mode", () => {
    stubNativePopoverSupport(true);
    const { unmount } = render(<HookHarness initialOpen popoverMode="manual" useDistinctAnchor />);
    const trigger = screen.getByRole("button", { name: "Trigger" });
    const anchor = screen.getByTestId("anchor");
    const panel = screen.getByTestId("panel");

    expect(panel).toHaveAttribute("popover", "manual");

    const anchorName = anchor.style.getPropertyValue("anchor-name");
    expect(anchorName).toMatch(/^--popover-[a-zA-Z0-9_-]+$/);
    expect(trigger.style.getPropertyValue("anchor-name")).toBe("");
    expect(panel.style.getPropertyValue("position-anchor")).toBe(anchorName);

    unmount();
    expect(anchor.style.getPropertyValue("anchor-name")).toBe("");
    expect(panel.style.getPropertyValue("position-anchor")).toBe("");
  });

  it("uses anchorRef for coordinates, min-width, and containment while trigger keyboard handling stays intact", () => {
    stubNativePopoverSupport(false);
    Object.defineProperty(window, "innerWidth", { configurable: true, value: 1024 });
    Object.defineProperty(window, "innerHeight", { configurable: true, value: 768 });
    render(<HookHarness matchTriggerMinWidth popoverMode="manual" useDistinctAnchor />);
    const trigger = screen.getByRole("button", { name: "Trigger" });
    const anchor = screen.getByTestId("anchor");
    const panel = screen.getByTestId("panel");

    vi.spyOn(trigger, "getBoundingClientRect").mockReturnValue(
      mockRect({ top: 0, bottom: 10, left: 0, right: 10, width: 10, height: 10 }),
    );
    vi.spyOn(anchor, "getBoundingClientRect").mockReturnValue(
      mockRect({ top: 100, bottom: 144, left: 300, right: 620, width: 320, height: 44 }),
    );
    vi.spyOn(panel, "getBoundingClientRect").mockReturnValue(
      mockRect({ top: 0, bottom: 120, left: 0, right: 200, width: 200, height: 120 }),
    );

    fireEvent.click(trigger);
    expect(trigger).toHaveAttribute("aria-expanded", "true");
    expect(panel.style.getPropertyValue("top")).toBe("152px");
    expect(panel.style.getPropertyValue("left")).toBe("300px");
    expect(panel.style.getPropertyValue("min-width")).toBe("320px");

    fireEvent.pointerDown(anchor);
    expect(trigger).toHaveAttribute("aria-expanded", "true");
    fireEvent.pointerDown(panel);
    expect(trigger).toHaveAttribute("aria-expanded", "true");

    fireEvent.keyDown(trigger, { key: "Escape", isComposing: true });
    expect(trigger).toHaveAttribute("aria-expanded", "true");
    fireEvent.keyDown(trigger, { key: "Escape", keyCode: 229 });
    expect(trigger).toHaveAttribute("aria-expanded", "true");

    screen.getByRole("button", { name: "Inside panel" }).focus();
    fireEvent.keyDown(panel, { key: "Escape" });
    expect(trigger).toHaveAttribute("aria-expanded", "false");
    expect(document.activeElement).toBe(trigger);

    fireEvent.click(trigger);
    expect(trigger).toHaveAttribute("aria-expanded", "true");
    const hidePopover = vi.fn();
    (panel as HTMLDivElement & { hidePopover?: () => void }).hidePopover = hidePopover;
    fireEvent.pointerDown(screen.getByRole("button", { name: "Outside" }));
    expect(trigger).toHaveAttribute("aria-expanded", "false");
    expect(hidePopover).toHaveBeenCalledTimes(1);
  });

  it("uses anchorRef for legacy fallback clearance and containment", () => {
    Object.defineProperty(window, "innerHeight", { configurable: true, value: 720 });
    render(<HookHarness useDistinctAnchor />);
    const trigger = screen.getByRole("button", { name: "Trigger" });
    const anchor = screen.getByTestId("anchor");
    const panel = screen.getByTestId("panel");

    vi.spyOn(trigger, "getBoundingClientRect").mockReturnValue(
      mockRect({ top: 0, bottom: 20, left: 0, right: 20, width: 20, height: 20 }),
    );
    vi.spyOn(anchor, "getBoundingClientRect").mockReturnValue(
      mockRect({ top: 640, bottom: 680, left: 20, right: 120, width: 100, height: 40 }),
    );
    vi.spyOn(panel, "getBoundingClientRect").mockReturnValue(
      mockRect({ top: 0, bottom: 120, left: 0, right: 200, width: 200, height: 120 }),
    );

    fireEvent.click(trigger);
    expect(trigger).toHaveAttribute("aria-expanded", "true");
    expect(panel).not.toHaveAttribute("popover");
    expect(panel).toHaveAttribute("data-resolved-placement", "top");

    fireEvent.pointerDown(anchor);
    expect(trigger).toHaveAttribute("aria-expanded", "true");
    fireEvent.pointerDown(panel);
    expect(trigger).toHaveAttribute("aria-expanded", "true");
    fireEvent.pointerDown(screen.getByRole("button", { name: "Outside" }));
    expect(trigger).toHaveAttribute("aria-expanded", "false");
  });
});
