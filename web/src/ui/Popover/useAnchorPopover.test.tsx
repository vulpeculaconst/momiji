import "@testing-library/jest-dom/vitest";
import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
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
    handleToggle,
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
        onToggle={handleToggle}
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

function stubNativePopoverCapabilities(anchorPositioning: boolean) {
  Object.defineProperty(HTMLElement.prototype, "popover", {
    configurable: true,
    writable: true,
    value: null,
  });
  const showPopover = vi.fn(function (this: HTMLElement) {
    this.style.display = "block";
  });
  const hidePopover = vi.fn(function (this: HTMLElement) {
    this.style.removeProperty("display");
  });
  Object.defineProperty(HTMLElement.prototype, "showPopover", {
    configurable: true,
    writable: true,
    value: showPopover,
  });
  Object.defineProperty(HTMLElement.prototype, "hidePopover", {
    configurable: true,
    writable: true,
    value: hidePopover,
  });
  vi.stubGlobal("CSS", {
    supports: vi.fn((condition: string) =>
      anchorPositioning
        ? condition === "position-area: block-end" || condition === "anchor-name: --a"
        : false,
    ),
  });
  return { showPopover, hidePopover };
}

function UncontrolledHarness() {
  const triggerRef = useRef<HTMLButtonElement | null>(null);
  const panelRef = useRef<HTMLDivElement | null>(null);
  const { isOpen, useNativePopover, triggerId, panelId, toggle, close, handleToggle } =
    useAnchorPopover({
      triggerRef,
      panelRef,
      popoverMode: "manual",
    });

  return (
    <div>
      <button
        type="button"
        ref={triggerRef}
        id={triggerId}
        aria-expanded={isOpen}
        aria-controls={panelId}
        onClick={toggle}
      >
        Uncontrolled trigger
      </button>
      <button type="button" onClick={close}>
        Close hook
      </button>
      <button type="button">Outside</button>
      <div
        ref={panelRef}
        id={panelId}
        data-testid="uncontrolled-panel"
        data-open={isOpen ? "true" : undefined}
        popover={useNativePopover ? "manual" : undefined}
        onToggle={handleToggle}
      />
    </div>
  );
}

function ControlledThenUncontrolledHarness() {
  const triggerRef = useRef<HTMLButtonElement | null>(null);
  const panelRef = useRef<HTMLDivElement | null>(null);
  const [controlled, setControlled] = useState(true);
  const [open, setOpen] = useState(true);
  const { isOpen, useNativePopover, triggerId, panelId, handleToggle } = useAnchorPopover({
    open: controlled ? open : undefined,
    onOpenChange: setOpen,
    triggerRef,
    panelRef,
    popoverMode: "manual",
  });

  return (
    <div>
      <button type="button" onClick={() => setControlled(false)}>
        Release control
      </button>
      <button
        type="button"
        ref={triggerRef}
        id={triggerId}
        aria-expanded={isOpen}
        aria-controls={panelId}
      >
        Controlled trigger
      </button>
      <div
        ref={panelRef}
        id={panelId}
        data-testid="controlled-panel"
        data-open={isOpen ? "true" : undefined}
        popover={useNativePopover ? "manual" : undefined}
        onToggle={handleToggle}
      />
    </div>
  );
}

function stubResizeObserver() {
  const callbacks: Array<() => void> = [];
  const observe = vi.fn();
  const disconnect = vi.fn();
  class MockResizeObserver {
    observe = observe;
    unobserve = vi.fn();
    disconnect = disconnect;
    constructor(callback: ResizeObserverCallback) {
      callbacks.push(() => callback([], this as unknown as ResizeObserver));
    }
  }
  vi.stubGlobal("ResizeObserver", MockResizeObserver);
  return {
    observe,
    disconnect,
    trigger: () => {
      for (const callback of callbacks) {
        callback();
      }
    },
  };
}

describe("useAnchorPopover", () => {
  const originalPopoverDescriptor = Object.getOwnPropertyDescriptor(
    HTMLElement.prototype,
    "popover",
  );
  const originalShowPopoverDescriptor = Object.getOwnPropertyDescriptor(
    HTMLElement.prototype,
    "showPopover",
  );
  const originalHidePopoverDescriptor = Object.getOwnPropertyDescriptor(
    HTMLElement.prototype,
    "hidePopover",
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
    if (originalShowPopoverDescriptor) {
      Object.defineProperty(HTMLElement.prototype, "showPopover", originalShowPopoverDescriptor);
    } else {
      Reflect.deleteProperty(HTMLElement.prototype, "showPopover");
    }
    if (originalHidePopoverDescriptor) {
      Object.defineProperty(HTMLElement.prototype, "hidePopover", originalHidePopoverDescriptor);
    } else {
      Reflect.deleteProperty(HTMLElement.prototype, "hidePopover");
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
    const { showPopover, hidePopover } = stubNativePopoverCapabilities(true);
    render(<HookHarness />);
    const trigger = screen.getByRole("button", { name: "Trigger" });
    const panel = screen.getByTestId("panel");
    showPopover.mockClear();
    hidePopover.mockClear();

    expect(panel).toHaveAttribute("popover", "auto");

    fireEvent.click(trigger);
    expect(trigger).toHaveAttribute("aria-expanded", "true");
    expect(showPopover).toHaveBeenCalled();
    expect(hidePopover).not.toHaveBeenCalled();

    fireEvent.pointerDown(trigger);
    fireEvent.pointerDown(panel);
    fireEvent.pointerDown(screen.getByRole("button", { name: "Outside" }));
    expect(trigger).toHaveAttribute("aria-expanded", "true");
  });

  it("keeps native manual popover open on anchor/panel pointerdown and closes on outside pointerdown", () => {
    const { showPopover, hidePopover } = stubNativePopoverCapabilities(false);
    const onOpenChange = vi.fn();
    render(<HookHarness popoverMode="manual" onOpenChange={onOpenChange} />);
    const trigger = screen.getByRole("button", { name: "Trigger" });
    const panel = screen.getByTestId("panel");
    showPopover.mockClear();
    hidePopover.mockClear();

    expect(panel).toHaveAttribute("popover", "manual");

    fireEvent.click(trigger);
    expect(trigger).toHaveAttribute("aria-expanded", "true");
    expect(showPopover).toHaveBeenCalled();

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
    stubNativePopoverCapabilities(true);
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
    const { showPopover, hidePopover } = stubNativePopoverCapabilities(false);
    Object.defineProperty(window, "innerWidth", { configurable: true, value: 1024 });
    Object.defineProperty(window, "innerHeight", { configurable: true, value: 768 });
    render(<HookHarness matchTriggerMinWidth popoverMode="manual" useDistinctAnchor />);
    const trigger = screen.getByRole("button", { name: "Trigger" });
    const anchor = screen.getByTestId("anchor");
    const panel = screen.getByTestId("panel");
    showPopover.mockClear();
    hidePopover.mockClear();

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
    expect(showPopover).toHaveBeenCalled();
    const showCallsAfterFirstOpen = showPopover.mock.calls.length;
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
    expect(hidePopover).toHaveBeenCalledTimes(1);

    fireEvent.click(trigger);
    expect(trigger).toHaveAttribute("aria-expanded", "true");
    expect(showPopover.mock.calls.length).toBeGreaterThan(showCallsAfterFirstOpen);
    fireEvent.pointerDown(screen.getByRole("button", { name: "Outside" }));
    expect(trigger).toHaveAttribute("aria-expanded", "false");
    expect(hidePopover).toHaveBeenCalledTimes(2);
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

  it("supports uncontrolled open/toggle/close and outside dismiss", () => {
    render(<UncontrolledHarness />);
    const trigger = screen.getByRole("button", { name: "Uncontrolled trigger" });
    const panel = screen.getByTestId("uncontrolled-panel");

    expect(trigger).toHaveAttribute("aria-expanded", "false");
    fireEvent.click(trigger);
    expect(trigger).toHaveAttribute("aria-expanded", "true");
    expect(panel).toHaveAttribute("data-open", "true");

    fireEvent.click(trigger);
    expect(trigger).toHaveAttribute("aria-expanded", "false");

    fireEvent.click(trigger);
    fireEvent.click(screen.getByRole("button", { name: "Close hook" }));
    expect(trigger).toHaveAttribute("aria-expanded", "false");

    fireEvent.click(trigger);
    fireEvent.pointerDown(screen.getByRole("button", { name: "Outside" }));
    expect(trigger).toHaveAttribute("aria-expanded", "false");
  });

  it("closes native manual popover on non-IME Escape from the trigger and ignores IME Escape", () => {
    const { showPopover, hidePopover } = stubNativePopoverCapabilities(false);
    render(<HookHarness initialOpen popoverMode="manual" />);
    const trigger = screen.getByRole("button", { name: "Trigger" });
    expect(showPopover).toHaveBeenCalledTimes(1);

    trigger.focus();
    fireEvent.keyDown(trigger, { key: "Escape", isComposing: true });
    expect(trigger).toHaveAttribute("aria-expanded", "true");
    fireEvent.keyDown(trigger, { key: "Escape", keyCode: 229 });
    expect(trigger).toHaveAttribute("aria-expanded", "true");

    fireEvent.keyDown(trigger, { key: "Escape" });
    expect(trigger).toHaveAttribute("aria-expanded", "false");
    expect(hidePopover).toHaveBeenCalledTimes(1);
    expect(document.activeElement).toBe(trigger);
  });

  it("synchronizes controlled open from native toggle events via handleToggle", () => {
    const { showPopover, hidePopover } = stubNativePopoverCapabilities(false);
    const onOpenChange = vi.fn();
    render(<HookHarness initialOpen popoverMode="manual" onOpenChange={onOpenChange} />);
    const trigger = screen.getByRole("button", { name: "Trigger" });
    const panel = screen.getByTestId("panel");
    expect(showPopover).toHaveBeenCalledTimes(1);

    const toggleEvent = new Event("toggle");
    Object.defineProperty(toggleEvent, "newState", { value: "closed" });
    fireEvent(panel, toggleEvent);

    expect(onOpenChange).toHaveBeenCalledWith(false);
    expect(trigger).toHaveAttribute("aria-expanded", "false");
    expect(hidePopover).toHaveBeenCalledTimes(1);
  });

  it("hides an orphaned native manual popover when controlled open transitions to uncontrolled", () => {
    const { showPopover, hidePopover } = stubNativePopoverCapabilities(false);
    render(<ControlledThenUncontrolledHarness />);
    const trigger = screen.getByRole("button", { name: "Controlled trigger" });
    const panel = screen.getByTestId("controlled-panel");
    let popoverOpen = true;
    vi.spyOn(panel, "matches").mockImplementation((selector) => {
      return selector === ":popover-open" ? popoverOpen : false;
    });
    hidePopover.mockImplementation(() => {
      popoverOpen = false;
    });

    expect(trigger).toHaveAttribute("aria-expanded", "true");
    expect(showPopover).toHaveBeenCalledTimes(1);
    fireEvent.click(screen.getByRole("button", { name: "Release control" }));
    expect(hidePopover).toHaveBeenCalledTimes(1);
    expect(trigger).toHaveAttribute("aria-expanded", "false");
  });

  it("recomputes native fallback coordinates when panel content grows via ResizeObserver", () => {
    stubNativePopoverCapabilities(false);
    const resize = stubResizeObserver();
    Object.defineProperty(window, "innerWidth", { configurable: true, value: 1024 });
    Object.defineProperty(window, "innerHeight", { configurable: true, value: 768 });
    const { unmount } = render(<HookHarness initialOpen popoverMode="manual" />);
    const trigger = screen.getByRole("button", { name: "Trigger" });
    const panel = screen.getByTestId("panel");
    vi.spyOn(trigger, "getBoundingClientRect").mockReturnValue(
      mockRect({ top: 500, bottom: 544, left: 100, right: 400, width: 300, height: 44 }),
    );
    let panelHeight = 120;
    vi.spyOn(panel, "getBoundingClientRect").mockImplementation(() =>
      mockRect({ top: 0, left: 0, width: 200, height: panelHeight }),
    );

    act(() => {
      resize.trigger();
    });
    expect(panel).toHaveAttribute("data-resolved-placement", "bottom");
    expect(panel.style.getPropertyValue("top")).toBe("552px");
    expect(resize.observe).toHaveBeenCalledWith(panel);
    expect(resize.observe).toHaveBeenCalledWith(trigger);

    panelHeight = 400;
    act(() => {
      resize.trigger();
    });
    expect(panel).toHaveAttribute("data-resolved-placement", "top");
    expect(panel.style.getPropertyValue("top")).toBe("92px");

    unmount();
    expect(resize.disconnect).toHaveBeenCalled();
  });

  it("clamps legacy fallback horizontally and repositions on ResizeObserver growth", () => {
    const resize = stubResizeObserver();
    Object.defineProperty(window, "innerWidth", { configurable: true, value: 600 });
    Object.defineProperty(window, "innerHeight", { configurable: true, value: 720 });
    const { unmount } = render(<HookHarness initialOpen />);
    const trigger = screen.getByRole("button", { name: "Trigger" });
    const panel = screen.getByTestId("panel");
    const container = panel.parentElement as HTMLElement;
    vi.spyOn(container, "getBoundingClientRect").mockReturnValue(
      mockRect({ top: 0, left: 500, width: 100, height: 100 }),
    );
    vi.spyOn(trigger, "getBoundingClientRect").mockReturnValue(
      mockRect({ top: 500, bottom: 540, left: 520, right: 580, width: 60, height: 40 }),
    );
    let panelHeight = 120;
    vi.spyOn(panel, "getBoundingClientRect").mockImplementation(() =>
      mockRect({ top: 0, left: 0, width: 200, height: panelHeight }),
    );

    act(() => {
      resize.trigger();
    });
    expect(panel).toHaveAttribute("data-resolved-placement", "bottom");
    expect(panel.style.getPropertyValue("inset-inline-start")).toBe("-108px");
    expect(panel.style.getPropertyValue("inset-block-start")).toBe("548px");

    panelHeight = 400;
    act(() => {
      resize.trigger();
    });
    expect(panel).toHaveAttribute("data-resolved-placement", "top");
    expect(panel.style.getPropertyValue("inset-block-start")).toBe("92px");

    unmount();
    expect(resize.disconnect).toHaveBeenCalled();
  });
});
