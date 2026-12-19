import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { cleanup, createEvent, fireEvent, render, screen, within } from "@testing-library/react";
import { type ReactElement, useState } from "react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { FormField } from "../FormField/FormField";
import { Option } from "../Option/Option";
import { Combobox, type ComboboxProps } from "./Combobox";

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

interface OptionSpec {
  value: string;
  label: string;
  disabled?: boolean;
  closeOnSelect?: boolean;
  onSelect?: (value: string) => void;
  onClick?: () => void;
  onPointerDown?: () => void;
}

function TestCombobox({
  options = [
    { value: "alpha", label: "Alpha" },
    { value: "beta", label: "Beta" },
    { value: "gamma", label: "Gamma" },
    { value: "delta", label: "Delta" },
  ],
  comboboxProps,
  onClear,
  inputProps,
}: {
  options?: OptionSpec[];
  comboboxProps?: Partial<ComboboxProps>;
  onClear?: () => void;
  inputProps?: { startIcon?: "search" };
}) {
  return (
    <Combobox {...comboboxProps}>
      <Combobox.Input
        aria-label="Search"
        startIcon={inputProps?.startIcon}
        onClear={onClear}
        clearLabel="Clear search"
      />
      <Combobox.Popover>
        <Combobox.Listbox ariaLabel="Results">
          <Combobox.Group label="Items">
            {options.map((option) => (
              <Option
                key={option.value}
                value={option.value}
                disabled={option.disabled}
                closeOnSelect={option.closeOnSelect}
                onSelect={option.onSelect}
                onClick={option.onClick}
                onPointerDown={option.onPointerDown}
              >
                {option.label}
              </Option>
            ))}
          </Combobox.Group>
        </Combobox.Listbox>
      </Combobox.Popover>
      <Combobox.Status>Results status</Combobox.Status>
    </Combobox>
  );
}

function renderCombobox(props: Parameters<typeof TestCombobox>[0] = {}) {
  return renderWithI18n(<TestCombobox {...props} />);
}

function ControlledHarness({
  onInputValueChange,
  onOpenChange,
  onActiveValueChange,
}: {
  onInputValueChange: (value: string) => void;
  onOpenChange: (open: boolean) => void;
  onActiveValueChange: (value: string | null) => void;
}) {
  const [inputValue, setInputValue] = useState("ka");
  const [open, setOpen] = useState(false);
  const [activeValue, setActiveValue] = useState<string | null>(null);
  return (
    <Combobox
      inputValue={inputValue}
      onInputValueChange={(value) => {
        setInputValue(value);
        onInputValueChange(value);
      }}
      open={open}
      onOpenChange={(nextOpen) => {
        setOpen(nextOpen);
        onOpenChange(nextOpen);
      }}
      activeValue={activeValue}
      onActiveValueChange={(value) => {
        setActiveValue(value);
        onActiveValueChange(value);
      }}
    >
      <Combobox.Input aria-label="Controlled search" />
      <Combobox.Popover>
        <Combobox.Listbox ariaLabel="Controlled results">
          <Option value="alpha">Alpha</Option>
          <Option value="beta">Beta</Option>
        </Combobox.Listbox>
      </Combobox.Popover>
    </Combobox>
  );
}

function AsyncHarness() {
  const [options, setOptions] = useState<OptionSpec[]>([]);
  return (
    <div>
      <button
        type="button"
        onClick={() =>
          setOptions([
            { value: "beta", label: "Beta" },
            { value: "alpha", label: "Alpha" },
          ])
        }
      >
        Add options
      </button>
      <button type="button" onClick={() => setOptions([{ value: "beta", label: "Beta" }])}>
        Remove alpha
      </button>
      <button type="button" onClick={() => setOptions([{ value: "alpha", label: "Alpha" }])}>
        Remove beta
      </button>
      <button type="button" onClick={() => setOptions([])}>
        Clear options
      </button>
      <Combobox>
        <Combobox.Input aria-label="Async search" />
        <Combobox.Popover>
          <Combobox.Listbox ariaLabel="Async results">
            <Combobox.Group label="Group A">
              {options
                .filter((option) => option.value === "beta")
                .map((option) => (
                  <Option key={option.value} value={option.value}>
                    {option.label}
                  </Option>
                ))}
            </Combobox.Group>
            <Combobox.Group label="Group B">
              {options
                .filter((option) => option.value === "alpha")
                .map((option) => (
                  <Option key={option.value} value={option.value}>
                    {option.label}
                  </Option>
                ))}
            </Combobox.Group>
            {options.length === 0 && <Combobox.Empty>No results yet</Combobox.Empty>}
          </Combobox.Listbox>
        </Combobox.Popover>
      </Combobox>
    </div>
  );
}

function firePointerMove(element: Element, clientX: number, clientY: number) {
  fireEvent(
    element,
    new MouseEvent("pointermove", {
      bubbles: true,
      cancelable: true,
      clientX,
      clientY,
    }),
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
  vi.stubGlobal("CSS", {
    supports: vi.fn((condition: string) =>
      anchorPositioning
        ? condition === "position-area: block-end" || condition === "anchor-name: --a"
        : false,
    ),
  });
}

function ReorderHarness() {
  const [order, setOrder] = useState(["alpha", "beta", "gamma"]);
  return (
    <div>
      <button type="button" onClick={() => setOrder(["alpha", "gamma", "beta"])}>
        Reorder options
      </button>
      <Combobox>
        <Combobox.Input aria-label="Reorder search" />
        <Combobox.Popover>
          <Combobox.Listbox ariaLabel="Reorder results">
            {order.map((value) => (
              <Option key={value} value={value}>
                {value}
              </Option>
            ))}
          </Combobox.Listbox>
        </Combobox.Popover>
      </Combobox>
    </div>
  );
}

function CleanupHarness() {
  const [showBeta, setShowBeta] = useState(true);
  return (
    <div>
      <button type="button" onClick={() => setShowBeta((visible) => !visible)}>
        Toggle beta
      </button>
      <Combobox>
        <Combobox.Input aria-label="Cleanup search" />
        <Combobox.Popover>
          <Combobox.Listbox ariaLabel="Cleanup results">
            <Option value="alpha">Alpha</Option>
            {showBeta && <Option value="beta">Beta</Option>}
          </Combobox.Listbox>
        </Combobox.Popover>
      </Combobox>
    </div>
  );
}

function DisabledToggleHarness() {
  const [disabled, setDisabled] = useState(false);
  return (
    <div>
      <button type="button" onClick={() => setDisabled(true)}>
        Disable combobox
      </button>
      <Combobox disabled={disabled}>
        <Combobox.Input aria-label="Disabled toggle search" />
        <Combobox.Popover>
          <Combobox.Listbox ariaLabel="Disabled toggle results">
            <Option value="alpha">Alpha</Option>
            <Option value="beta">Beta</Option>
          </Combobox.Listbox>
        </Combobox.Popover>
      </Combobox>
    </div>
  );
}

function AnchorSwitchHarness() {
  const [affixed, setAffixed] = useState(false);
  return (
    <div>
      <button type="button" onClick={() => setAffixed((current) => !current)}>
        Toggle affix
      </button>
      <Combobox defaultOpen>
        <Combobox.Input
          aria-label="Anchor switch search"
          startIcon={affixed ? "search" : undefined}
          onClear={affixed ? () => {} : undefined}
          clearLabel="Clear anchor search"
        />
        <Combobox.Popover>
          <Combobox.Listbox ariaLabel="Anchor switch results">
            <Option value="alpha">Alpha</Option>
          </Combobox.Listbox>
        </Combobox.Popover>
      </Combobox>
    </div>
  );
}

describe("Combobox", () => {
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

  it("handles uncontrolled typing, opening, clearing, focus reopen, and aria linkage", async () => {
    const { container } = await renderCombobox();

    const input = screen.getByRole("combobox", { name: "Search" });
    const listbox = screen.getByRole("listbox", { name: "Results", hidden: true });
    const panel = container.querySelector(".momiji-combobox-popover") as HTMLElement;
    const group = screen.getByRole("group", { name: "Items", hidden: true });

    expect(input).toHaveAttribute("type", "text");
    expect(input).toHaveAttribute("inputmode", "search");
    expect(input).toHaveAttribute("aria-autocomplete", "list");
    expect(input).toHaveAttribute("aria-expanded", "false");
    expect(input).toHaveAttribute("aria-controls", listbox.id);
    expect(input).not.toHaveAttribute("aria-activedescendant");
    expect(listbox).toHaveAttribute("role", "listbox");
    expect(group).toHaveAttribute("role", "group");
    expect(group).toHaveAttribute("aria-labelledby");
    expect(panel).toHaveAttribute("data-match-anchor", "true");
    expect(panel).toHaveAttribute("data-align", "start");
    expect(panel).toHaveAttribute("data-placement", "bottom");
    expect(panel).toHaveAttribute("hidden");
    expect(container.querySelector("[style]")).toBeNull();

    const alpha = screen.getByRole("option", { name: "Alpha", hidden: true });
    const beta = screen.getByRole("option", { name: "Beta", hidden: true });
    expect(alpha).toHaveClass("option", "momiji-combobox-option");
    expect(alpha).toHaveAttribute("aria-selected", "false");
    expect(beta).not.toHaveAttribute("aria-disabled");

    // Focusing an empty input stays closed.
    fireEvent.focus(input);
    expect(input).toHaveAttribute("aria-expanded", "false");
    expect(panel).toHaveAttribute("hidden");

    // Typing non-empty trimmed text opens and auto-highlights the first enabled option.
    fireEvent.change(input, { target: { value: "ka" } });
    expect(input).toHaveValue("ka");
    expect(input).toHaveAttribute("aria-expanded", "true");
    expect(panel).toHaveAttribute("data-open", "true");
    expect(panel).not.toHaveAttribute("hidden");
    expect(screen.getByRole("option", { name: "Alpha" })).toBe(alpha);
    expect(input).toHaveAttribute("aria-activedescendant", alpha.id);
    expect(alpha).toHaveAttribute("data-active", "true");
    expect(alpha).toHaveAttribute("aria-selected", "true");

    // Whitespace-only text closes.
    fireEvent.change(input, { target: { value: "   " } });
    expect(input).toHaveAttribute("aria-expanded", "false");
    expect(panel).toHaveAttribute("hidden");

    // Non-empty text opens again, Escape closes but preserves value, and refocus reopens.
    fireEvent.change(input, { target: { value: "kanji" } });
    expect(input).toHaveAttribute("aria-expanded", "true");
    fireEvent.keyDown(input, { key: "Escape" });
    expect(input).toHaveAttribute("aria-expanded", "false");
    expect(input).toHaveValue("kanji");
    fireEvent.focus(input);
    expect(input).toHaveAttribute("aria-expanded", "true");

    // Clearing to empty closes.
    fireEvent.change(input, { target: { value: "" } });
    expect(input).toHaveAttribute("aria-expanded", "false");
  });

  it("supports controlled inputValue, open, and activeValue props", async () => {
    const onInputValueChange = vi.fn();
    const onOpenChange = vi.fn();
    const onActiveValueChange = vi.fn();

    await renderWithI18n(
      <ControlledHarness
        onInputValueChange={onInputValueChange}
        onOpenChange={onOpenChange}
        onActiveValueChange={onActiveValueChange}
      />,
    );
    const input = screen.getByRole("combobox", { name: "Controlled search" });

    expect(input).toHaveValue("ka");
    expect(input).toHaveAttribute("aria-expanded", "false");

    fireEvent.focus(input);
    expect(onOpenChange).toHaveBeenLastCalledWith(true);
    expect(input).toHaveAttribute("aria-expanded", "true");
    expect(onActiveValueChange).toHaveBeenLastCalledWith("alpha");
    const alpha = screen.getByRole("option", { name: "Alpha" });
    expect(input).toHaveAttribute("aria-activedescendant", alpha.id);

    fireEvent.keyDown(input, { key: "ArrowDown" });
    expect(onActiveValueChange).toHaveBeenLastCalledWith("beta");

    fireEvent.change(input, { target: { value: "kan" } });
    expect(onInputValueChange).toHaveBeenLastCalledWith("kan");
    expect(input).toHaveValue("kan");

    fireEvent.change(input, { target: { value: "" } });
    expect(onInputValueChange).toHaveBeenLastCalledWith("");
    expect(onOpenChange).toHaveBeenLastCalledWith(false);
    expect(input).toHaveAttribute("aria-expanded", "false");
  });

  it("registers options in DOM order across groups and clamps active state on async updates", async () => {
    await renderWithI18n(<AsyncHarness />);
    const input = screen.getByRole("combobox", { name: "Async search" });
    expect(screen.getByText("No results yet")).toBeInTheDocument();
    expect(screen.queryByRole("option")).not.toBeInTheDocument();

    fireEvent.change(input, { target: { value: "x" } });
    expect(input).toHaveAttribute("aria-expanded", "true");

    fireEvent.click(screen.getByRole("button", { name: "Add options" }));
    const beta = screen.getByRole("option", { name: "Beta" });
    const alpha = screen.getByRole("option", { name: "Alpha" });
    expect(screen.queryByText("No results yet")).not.toBeInTheDocument();

    // DOM order is Group A (Beta) then Group B (Alpha), independent of registration order.
    expect(input).toHaveAttribute("aria-activedescendant", beta.id);
    expect(beta).toHaveAttribute("data-active", "true");

    fireEvent.keyDown(input, { key: "ArrowDown" });
    expect(input).toHaveAttribute("aria-activedescendant", alpha.id);
    fireEvent.keyDown(input, { key: "ArrowDown" });
    expect(input).toHaveAttribute("aria-activedescendant", beta.id);

    // Removing the active option clamps to the first enabled remaining option.
    fireEvent.keyDown(input, { key: "ArrowDown" });
    expect(input).toHaveAttribute("aria-activedescendant", alpha.id);
    fireEvent.click(screen.getByRole("button", { name: "Remove alpha" }));
    expect(input).toHaveAttribute("aria-activedescendant", beta.id);
    expect(beta).toHaveAttribute("data-active", "true");
    fireEvent.click(screen.getByRole("button", { name: "Clear options" }));
    expect(input).not.toHaveAttribute("aria-activedescendant");
  });

  it("resyncs option order when keyed options reorder in the DOM", async () => {
    await renderWithI18n(<ReorderHarness />);
    const input = screen.getByRole("combobox", { name: "Reorder search" });
    fireEvent.change(input, { target: { value: "item" } });

    const alpha = screen.getByRole("option", { name: "alpha" });
    const beta = screen.getByRole("option", { name: "beta" });
    const gamma = screen.getByRole("option", { name: "gamma" });
    expect(input).toHaveAttribute("aria-activedescendant", alpha.id);

    fireEvent.click(screen.getByRole("button", { name: "Reorder options" }));
    fireEvent.keyDown(input, { key: "ArrowDown" });
    expect(input).toHaveAttribute("aria-activedescendant", gamma.id);
    fireEvent.keyDown(input, { key: "ArrowDown" });
    expect(input).toHaveAttribute("aria-activedescendant", beta.id);
    fireEvent.keyDown(input, { key: "ArrowDown" });
    expect(input).toHaveAttribute("aria-activedescendant", alpha.id);
  });

  it("cleans up option registration on unmount and re-registers without duplicates", async () => {
    await renderWithI18n(<CleanupHarness />);
    const input = screen.getByRole("combobox", { name: "Cleanup search" });
    fireEvent.change(input, { target: { value: "item" } });

    const alpha = screen.getByRole("option", { name: "Alpha" });
    expect(input).toHaveAttribute("aria-activedescendant", alpha.id);

    fireEvent.keyDown(input, { key: "ArrowDown" });
    const beta = screen.getByRole("option", { name: "Beta" });
    expect(input).toHaveAttribute("aria-activedescendant", beta.id);

    fireEvent.click(screen.getByRole("button", { name: "Toggle beta" }));
    expect(screen.queryByRole("option", { name: "Beta" })).not.toBeInTheDocument();
    expect(input).toHaveAttribute("aria-activedescendant", alpha.id);

    fireEvent.click(screen.getByRole("button", { name: "Toggle beta" }));
    const remountedBeta = screen.getByRole("option", { name: "Beta" });
    fireEvent.keyDown(input, { key: "ArrowDown" });
    expect(input).toHaveAttribute("aria-activedescendant", remountedBeta.id);
    fireEvent.keyDown(input, { key: "Enter" });
    expect(input).toHaveAttribute("aria-expanded", "false");
  });

  it("throws descriptive errors for duplicate option values and explicit ids", async () => {
    const consoleError = vi.spyOn(console, "error").mockImplementation(() => {});
    try {
      await expect(
        renderWithI18n(
          <Combobox>
            <Combobox.Input aria-label="Duplicate value search" />
            <Combobox.Popover>
              <Combobox.Listbox ariaLabel="Duplicate value results">
                <Option value="alpha">Alpha</Option>
                <Option value="alpha">Alpha again</Option>
              </Combobox.Listbox>
            </Combobox.Popover>
          </Combobox>,
        ),
      ).rejects.toThrow(/Option value "alpha" must be unique/);

      await expect(
        renderWithI18n(
          <Combobox>
            <Combobox.Input aria-label="Duplicate id search" />
            <Combobox.Popover>
              <Combobox.Listbox ariaLabel="Duplicate id results">
                <Option value="alpha" id="shared-option">
                  Alpha
                </Option>
                <Option value="beta" id="shared-option">
                  Beta
                </Option>
              </Combobox.Listbox>
            </Combobox.Popover>
          </Combobox>,
        ),
      ).rejects.toThrow(/Option id "shared-option" must be unique/);
    } finally {
      consoleError.mockRestore();
    }
  });

  it("supports keyboard wrapping, disabled skipping, native Home/End editing, Enter, and Tab", async () => {
    const optionOnSelect = vi.fn();
    const rootOnSelect = vi.fn();
    await renderCombobox({
      options: [
        { value: "alpha", label: "Alpha", disabled: true },
        { value: "beta", label: "Beta", onSelect: optionOnSelect },
        { value: "gamma", label: "Gamma" },
        { value: "delta", label: "Delta" },
      ],
      comboboxProps: { onSelect: rootOnSelect },
    });

    const input = screen.getByRole("combobox", { name: "Search" });

    fireEvent.change(input, { target: { value: "item" } });
    const beta = screen.getByRole("option", { name: "Beta" });
    const gamma = screen.getByRole("option", { name: "Gamma" });
    const delta = screen.getByRole("option", { name: "Delta" });
    const alpha = screen.getByRole("option", { name: "Alpha" });

    expect(alpha).toHaveAttribute("aria-disabled", "true");
    expect(input).toHaveAttribute("aria-activedescendant", beta.id);

    fireEvent.keyDown(input, { key: "ArrowDown" });
    expect(input).toHaveAttribute("aria-activedescendant", gamma.id);
    fireEvent.keyDown(input, { key: "ArrowDown" });
    expect(input).toHaveAttribute("aria-activedescendant", delta.id);
    fireEvent.keyDown(input, { key: "ArrowDown" });
    expect(input).toHaveAttribute("aria-activedescendant", beta.id);

    fireEvent.keyDown(input, { key: "ArrowUp" });
    expect(input).toHaveAttribute("aria-activedescendant", delta.id);

    // Home/End remain native text-caret editing keys and do not move the active option.
    const homeEvent = createEvent.keyDown(input, { key: "Home" });
    fireEvent(input, homeEvent);
    expect(homeEvent.defaultPrevented).toBe(false);
    expect(input).toHaveAttribute("aria-activedescendant", delta.id);
    const endEvent = createEvent.keyDown(input, { key: "End" });
    fireEvent(input, endEvent);
    expect(endEvent.defaultPrevented).toBe(false);
    expect(input).toHaveAttribute("aria-activedescendant", delta.id);

    fireEvent.keyDown(input, { key: "Enter" });
    expect(optionOnSelect).not.toHaveBeenCalled();
    expect(rootOnSelect).toHaveBeenCalledWith("delta");
    expect(input).toHaveAttribute("aria-expanded", "false");

    // Enter on the auto-highlighted active option invokes option and root handlers.
    fireEvent.change(input, { target: { value: "item2" } });
    fireEvent.keyDown(input, { key: "Enter" });
    expect(optionOnSelect).toHaveBeenCalledWith("beta");
    expect(rootOnSelect).toHaveBeenLastCalledWith("beta");

    // Tab closes without canceling the browser's natural focus movement.
    fireEvent.change(input, { target: { value: "item" } });
    const notCanceled = fireEvent.keyDown(input, { key: "Tab" });
    expect(notCanceled).toBe(true);
    expect(input).toHaveAttribute("aria-expanded", "false");
  });

  it("handles pointer hover, focus retention, canceled option pointerdown, and keyboard-only scrollIntoView", async () => {
    const onSelect = vi.fn();
    const { container } = await renderCombobox({ comboboxProps: { onSelect } });
    const input = screen.getByRole("combobox", { name: "Search" });
    const panel = container.querySelector(".momiji-combobox-popover") as HTMLElement;
    const scrollIntoView = vi.fn();
    const originalScrollDescriptor = Object.getOwnPropertyDescriptor(
      Element.prototype,
      "scrollIntoView",
    );
    Object.defineProperty(Element.prototype, "scrollIntoView", {
      configurable: true,
      writable: true,
      value: scrollIntoView,
    });

    try {
      input.focus();
      fireEvent.change(input, { target: { value: "item" } });
      const beta = screen.getByRole("option", { name: "Beta" });
      const gamma = screen.getByRole("option", { name: "Gamma" });
      scrollIntoView.mockClear();

      // Pointer movement updates active option without triggering keyboard scrollIntoView.
      firePointerMove(gamma, 10, 20);
      expect(gamma).toHaveAttribute("data-active", "true");
      expect(beta).not.toHaveAttribute("data-active");
      expect(scrollIntoView).not.toHaveBeenCalled();

      // Leaving the list does not clear active or jump scroll.
      fireEvent.pointerLeave(gamma);
      expect(gamma).toHaveAttribute("data-active", "true");
      expect(scrollIntoView).not.toHaveBeenCalled();

      // Repeated pointer events with unchanged coordinates (e.g. scroll under cursor) are ignored.
      firePointerMove(beta, 10, 20);
      expect(gamma).toHaveAttribute("data-active", "true");
      firePointerMove(beta, 11, 21);
      expect(beta).toHaveAttribute("data-active", "true");
      expect(scrollIntoView).not.toHaveBeenCalled();

      // Keyboard navigation after pointer modality restores keyboard scrolling.
      fireEvent.keyDown(input, { key: "ArrowDown" });
      expect(gamma).toHaveAttribute("data-active", "true");
      expect(scrollIntoView).toHaveBeenCalledWith({ block: "nearest" });
      expect(scrollIntoView.mock.contexts.at(-1)).toBe(gamma);

      // Option pointerdown is canceled and keeps DOM focus on the input.
      input.focus();
      const pointerDownCanceled = fireEvent.pointerDown(beta);
      expect(pointerDownCanceled).toBe(false);
      expect(document.activeElement).toBe(input);

      // Clicking the input, frame, or panel does not dismiss the popup.
      fireEvent.pointerDown(input);
      fireEvent.pointerDown(panel);
      expect(input).toHaveAttribute("aria-expanded", "true");

      // Clicking an option selects it and keeps focus on the input.
      fireEvent.click(beta);
      expect(onSelect).toHaveBeenCalledWith("beta");
      expect(input).toHaveAttribute("aria-expanded", "false");
      expect(document.activeElement).toBe(input);
    } finally {
      if (originalScrollDescriptor) {
        Object.defineProperty(Element.prototype, "scrollIntoView", originalScrollDescriptor);
      } else {
        Reflect.deleteProperty(Element.prototype, "scrollIntoView");
      }
    }
  });

  it("dismisses on outside pointerdown without clearing the input", async () => {
    await renderWithI18n(
      <div>
        <button type="button">Outside</button>
        <TestCombobox />
      </div>,
    );
    const input = screen.getByRole("combobox", { name: "Search" });
    fireEvent.change(input, { target: { value: "kanji" } });
    expect(input).toHaveAttribute("aria-expanded", "true");

    fireEvent.pointerDown(screen.getByRole("button", { name: "Outside" }));
    expect(input).toHaveAttribute("aria-expanded", "false");
    expect(input).toHaveValue("kanji");
  });

  it("implements two-stage Escape with stopPropagation for dialogs and IME guards", async () => {
    const parentKeyDown = vi.fn();
    const onClear = vi.fn();
    await renderWithI18n(
      <div role="dialog" aria-label="Test dialog" onKeyDown={parentKeyDown}>
        <TestCombobox onClear={onClear} />
      </div>,
    );
    const input = screen.getByRole("combobox", { name: "Search" });
    input.focus();

    fireEvent.change(input, { target: { value: "kanji" } });
    const alpha = screen.getByRole("option", { name: "Alpha" });

    // IME composition blocks arrows, Enter, and Escape.
    fireEvent.keyDown(input, { key: "ArrowDown", isComposing: true });
    expect(input).toHaveAttribute("aria-activedescendant", alpha.id);
    fireEvent.keyDown(input, { key: "Enter", isComposing: true });
    expect(input).toHaveAttribute("aria-expanded", "true");
    fireEvent.keyDown(input, { key: "Escape", isComposing: true });
    expect(input).toHaveAttribute("aria-expanded", "true");
    expect(input).toHaveValue("kanji");
    fireEvent.keyDown(input, { key: "Escape", keyCode: 229 });
    expect(input).toHaveAttribute("aria-expanded", "true");

    parentKeyDown.mockClear();

    // First non-IME Escape closes the popup, preserves value/focus, and stops propagation.
    const firstEscapeCanceled = fireEvent.keyDown(input, { key: "Escape" });
    expect(firstEscapeCanceled).toBe(false);
    expect(input).toHaveAttribute("aria-expanded", "false");
    expect(input).toHaveValue("kanji");
    expect(document.activeElement).toBe(input);
    expect(parentKeyDown).not.toHaveBeenCalled();

    // IME Escape while closed does not clear.
    fireEvent.keyDown(input, { key: "Escape", isComposing: true });
    expect(input).toHaveValue("kanji");
    parentKeyDown.mockClear();

    // Second non-IME Escape clears the value and still stops propagation.
    const secondEscapeCanceled = fireEvent.keyDown(input, { key: "Escape" });
    expect(secondEscapeCanceled).toBe(false);
    expect(input).toHaveValue("");
    expect(onClear).toHaveBeenCalledTimes(1);
    expect(parentKeyDown).not.toHaveBeenCalled();

    // Closed + empty lets Escape propagate to an enclosing dialog.
    fireEvent.keyDown(input, { key: "Escape" });
    expect(parentKeyDown).toHaveBeenCalledTimes(1);
  });

  it("respects root closeOnSelect and per-option closeOnSelect overrides", async () => {
    const rootOnSelect = vi.fn();
    const optionOnSelect = vi.fn();
    await renderCombobox({
      options: [
        { value: "alpha", label: "Alpha", onSelect: optionOnSelect },
        { value: "beta", label: "Beta", closeOnSelect: true },
        { value: "gamma", label: "Gamma", closeOnSelect: false },
      ],
      comboboxProps: { closeOnSelect: false, onSelect: rootOnSelect },
    });

    const input = screen.getByRole("combobox", { name: "Search" });
    fireEvent.change(input, { target: { value: "item" } });

    fireEvent.click(screen.getByRole("option", { name: "Alpha" }));
    expect(optionOnSelect).toHaveBeenCalledWith("alpha");
    expect(rootOnSelect).toHaveBeenLastCalledWith("alpha");
    expect(input).toHaveAttribute("aria-expanded", "true");

    fireEvent.click(screen.getByRole("option", { name: "Beta" }));
    expect(rootOnSelect).toHaveBeenLastCalledWith("beta");
    expect(input).toHaveAttribute("aria-expanded", "false");

    cleanup();
    await renderCombobox({
      options: [
        { value: "alpha", label: "Alpha", closeOnSelect: false },
        { value: "beta", label: "Beta" },
      ],
    });
    const defaultInput = screen.getByRole("combobox", { name: "Search" });
    fireEvent.change(defaultInput, { target: { value: "item" } });
    fireEvent.click(screen.getByRole("option", { name: "Alpha" }));
    expect(defaultInput).toHaveAttribute("aria-expanded", "true");
    fireEvent.click(screen.getByRole("option", { name: "Beta" }));
    expect(defaultInput).toHaveAttribute("aria-expanded", "false");
  });

  it("ignores disabled options and root disabled state", async () => {
    const onSelect = vi.fn();
    const disabledClick = vi.fn();
    const disabledPointerDown = vi.fn();
    await renderCombobox({
      options: [
        {
          value: "alpha",
          label: "Alpha",
          disabled: true,
          onClick: disabledClick,
          onPointerDown: disabledPointerDown,
        },
        { value: "beta", label: "Beta" },
      ],
      comboboxProps: { onSelect },
    });
    const input = screen.getByRole("combobox", { name: "Search" });

    fireEvent.change(input, { target: { value: "item" } });
    const alpha = screen.getByRole("option", { name: "Alpha" });
    expect(alpha).toHaveAttribute("aria-disabled", "true");
    const pointerDownEvent = createEvent.pointerDown(alpha);
    fireEvent(alpha, pointerDownEvent);
    expect(pointerDownEvent.defaultPrevented).toBe(true);
    expect(disabledPointerDown).not.toHaveBeenCalled();
    const clickEvent = createEvent.click(alpha);
    fireEvent(alpha, clickEvent);
    expect(clickEvent.defaultPrevented).toBe(true);
    expect(disabledClick).not.toHaveBeenCalled();
    expect(onSelect).not.toHaveBeenCalled();
    expect(input).toHaveAttribute("aria-expanded", "true");

    cleanup();
    await renderWithI18n(
      <Combobox disabled>
        <Combobox.Input aria-label="Disabled search" />
        <Combobox.Popover>
          <Combobox.Listbox ariaLabel="Disabled results">
            <Option value="alpha">Alpha</Option>
          </Combobox.Listbox>
        </Combobox.Popover>
      </Combobox>,
    );
    const disabledInput = screen.getByRole("combobox", { name: "Disabled search" });
    expect(disabledInput).toBeDisabled();
    fireEvent.focus(disabledInput);
    expect(disabledInput).toHaveAttribute("aria-expanded", "false");
  });

  it("closes and resets active state when the root becomes disabled while open", async () => {
    await renderWithI18n(<DisabledToggleHarness />);
    const input = screen.getByRole("combobox", { name: "Disabled toggle search" });
    fireEvent.change(input, { target: { value: "item" } });
    const alpha = screen.getByRole("option", { name: "Alpha" });
    expect(input).toHaveAttribute("aria-expanded", "true");
    expect(input).toHaveAttribute("aria-activedescendant", alpha.id);

    fireEvent.click(screen.getByRole("button", { name: "Disable combobox" }));
    expect(input).toBeDisabled();
    expect(input).toHaveAttribute("aria-expanded", "false");
    expect(input).not.toHaveAttribute("aria-activedescendant");
  });

  it("renders Status live region and Empty non-option state", async () => {
    await renderCombobox({
      options: [],
      comboboxProps: {},
    });

    const status = screen.getByRole("status");
    expect(status).toHaveTextContent("Results status");
    expect(status).toHaveAttribute("aria-live", "polite");
    expect(status).toHaveAttribute("aria-atomic", "true");
    expect(status).toHaveClass("visually-hidden");

    cleanup();
    await renderWithI18n(
      <Combobox>
        <Combobox.Input aria-label="Empty search" />
        <Combobox.Popover>
          <Combobox.Listbox ariaLabel="Empty results">
            <Combobox.Empty>No matches found</Combobox.Empty>
          </Combobox.Listbox>
        </Combobox.Popover>
        <Combobox.Status className="custom-status">Visible summary</Combobox.Status>
      </Combobox>,
    );
    const listbox = screen.getByRole("listbox", { name: "Empty results", hidden: true });
    expect(within(listbox).getByText("No matches found")).toBeInTheDocument();
    expect(screen.queryByRole("option")).not.toBeInTheDocument();
    const visibleStatus = screen.getByRole("status");
    expect(visibleStatus).toHaveClass("custom-status");
    expect(visibleStatus).not.toHaveClass("visually-hidden");
  });

  it("renders clear affordance from FormField frame and clears value/focus", async () => {
    const onClear = vi.fn();
    const { container } = await renderCombobox({
      onClear,
      inputProps: { startIcon: "search" },
    });
    const input = screen.getByRole("combobox", { name: "Search" });
    expect(input).toHaveClass("field-control", "field-has-start-icon");
    expect(container.querySelector(".field-clear-wrap")).not.toBeNull();
    expect(container.querySelector(".field-affix-icon--start")).not.toBeNull();
    expect(screen.queryByRole("button", { name: "Clear search" })).not.toBeInTheDocument();

    input.focus();
    fireEvent.change(input, { target: { value: "kanji" } });
    expect(input).toHaveAttribute("aria-expanded", "true");

    const clearButton = screen.getByRole("button", { name: "Clear search" });
    const pointerDownCanceled = fireEvent.pointerDown(clearButton);
    expect(pointerDownCanceled).toBe(false);
    expect(input).toHaveAttribute("aria-expanded", "true");
    fireEvent.click(clearButton);

    expect(onClear).toHaveBeenCalledTimes(1);
    expect(input).toHaveValue("");
    expect(input).toHaveAttribute("aria-expanded", "false");
    expect(input).not.toHaveAttribute("aria-activedescendant");
    expect(document.activeElement).toBe(input);
  });

  it("resets stale active state across clear and reopen when autoHighlight is false", async () => {
    const onClear = vi.fn();
    await renderCombobox({
      comboboxProps: { autoHighlight: false },
      onClear,
    });
    const input = screen.getByRole("combobox", { name: "Search" });

    fireEvent.change(input, { target: { value: "kanji" } });
    expect(input).toHaveAttribute("aria-expanded", "true");
    expect(input).not.toHaveAttribute("aria-activedescendant");

    fireEvent.keyDown(input, { key: "ArrowDown" });
    const alpha = screen.getByRole("option", { name: "Alpha" });
    expect(input).toHaveAttribute("aria-activedescendant", alpha.id);

    const clearButton = screen.getByRole("button", { name: "Clear search" });
    fireEvent.pointerDown(clearButton);
    fireEvent.click(clearButton);
    expect(input).toHaveValue("");
    expect(input).toHaveAttribute("aria-expanded", "false");
    expect(input).not.toHaveAttribute("aria-activedescendant");
    expect(onClear).toHaveBeenCalledTimes(1);

    fireEvent.change(input, { target: { value: "again" } });
    expect(input).toHaveAttribute("aria-expanded", "true");
    expect(input).not.toHaveAttribute("aria-activedescendant");

    fireEvent.keyDown(input, { key: "Escape" });
    expect(input).toHaveAttribute("aria-expanded", "false");
    expect(input).toHaveValue("again");
    fireEvent.keyDown(input, { key: "Escape" });
    expect(input).toHaveValue("");
    expect(input).not.toHaveAttribute("aria-activedescendant");
    expect(onClear).toHaveBeenCalledTimes(2);
  });

  it("inherits FormField label, describedby, invalid, and disabled context", async () => {
    await renderWithI18n(
      <FormField hint="Search hint" error="Search error">
        <FormField.Label>Field search</FormField.Label>
        <Combobox>
          <Combobox.Input />
          <Combobox.Popover>
            <Combobox.Listbox ariaLabel="Field results">
              <Option value="alpha">Alpha</Option>
            </Combobox.Listbox>
          </Combobox.Popover>
        </Combobox>
        <FormField.Hint />
        <FormField.Error />
      </FormField>,
    );

    const input = screen.getByRole("combobox", { name: "Field search" });
    const label = screen.getByText("Field search");
    const hint = screen.getByText("Search hint");
    const error = screen.getByText("Search error").closest("p") as HTMLElement;
    const describedBy = input.getAttribute("aria-describedby") ?? "";
    expect(label).toHaveAttribute("for", input.id);
    expect(describedBy.split(" ")).toEqual(expect.arrayContaining([hint.id, error.id]));
    expect(input).toHaveAttribute("aria-invalid", "true");

    cleanup();
    await renderWithI18n(
      <FormField disabled>
        <FormField.Label>Disabled field search</FormField.Label>
        <Combobox>
          <Combobox.Input />
          <Combobox.Popover>
            <Combobox.Listbox ariaLabel="Disabled field results">
              <Option value="alpha">Alpha</Option>
            </Combobox.Listbox>
          </Combobox.Popover>
        </Combobox>
      </FormField>,
    );
    expect(screen.getByRole("combobox", { name: "Disabled field search" })).toBeDisabled();
  });

  it("positions the Path B fallback relative to the input frame even with a visible Status sibling", async () => {
    Object.defineProperty(window, "innerWidth", { configurable: true, value: 1000 });
    Object.defineProperty(window, "innerHeight", { configurable: true, value: 800 });
    const { container } = await renderWithI18n(
      <Combobox>
        <Combobox.Input aria-label="Position search" />
        <Combobox.Popover>
          <Combobox.Listbox ariaLabel="Position results">
            <Option value="alpha">Alpha</Option>
          </Combobox.Listbox>
        </Combobox.Popover>
        <Combobox.Status className="custom-status">Visible status sibling</Combobox.Status>
      </Combobox>,
    );
    const input = screen.getByRole("combobox", { name: "Position search" });
    const root = container.querySelector(".momiji-combobox") as HTMLElement;
    const panel = container.querySelector(".momiji-combobox-popover") as HTMLElement;
    expect(screen.getByRole("status")).toHaveTextContent("Visible status sibling");

    vi.spyOn(root, "getBoundingClientRect").mockReturnValue(
      mockRect({ top: 100, left: 50, width: 300, height: 220 }),
    );
    vi.spyOn(input, "getBoundingClientRect").mockReturnValue(
      mockRect({ top: 110, bottom: 150, left: 60, right: 340, width: 280, height: 40 }),
    );
    vi.spyOn(panel, "getBoundingClientRect").mockReturnValue(
      mockRect({ top: 0, left: 0, width: 280, height: 120 }),
    );

    fireEvent.change(input, { target: { value: "item" } });
    expect(panel).toHaveAttribute("data-resolved-placement", "bottom");
    // Anchored below the input frame (154px viewport) relative to the 100px root, not root bottom.
    expect(panel.style.getPropertyValue("inset-block-start")).toBe("54px");
    expect(panel.style.getPropertyValue("inset-inline-start")).toBe("10px");
  });

  it("rebinds CSS anchor positioning and fallback measurements when the input frame changes", async () => {
    stubNativePopoverCapabilities(true);
    const { container } = await renderWithI18n(<AnchorSwitchHarness />);
    const input = screen.getByRole("combobox", { name: "Anchor switch search" });
    const panel = container.querySelector(".momiji-combobox-popover") as HTMLElement;
    const initialAnchorName = input.style.getPropertyValue("anchor-name");
    expect(initialAnchorName).toMatch(/^--popover-/);
    expect(panel.style.getPropertyValue("position-anchor")).toBe(initialAnchorName);

    fireEvent.click(screen.getByRole("button", { name: "Toggle affix" }));
    const frame = container.querySelector(".field-clear-wrap") as HTMLElement;
    expect(frame).not.toBeNull();
    expect(input.style.getPropertyValue("anchor-name")).toBe("");
    expect(frame.style.getPropertyValue("anchor-name")).toBe(initialAnchorName);
    expect(panel.style.getPropertyValue("position-anchor")).toBe(initialAnchorName);

    fireEvent.click(screen.getByRole("button", { name: "Toggle affix" }));
    expect(container.querySelector(".field-clear-wrap")).toBeNull();
    const remountedInput = screen.getByRole("combobox", { name: "Anchor switch search" });
    expect(remountedInput.style.getPropertyValue("anchor-name")).toBe(initialAnchorName);
    expect(frame.style.getPropertyValue("anchor-name")).toBe("");
  });

  it("supports optional matchAnchorWidth opt-out and keyboard opening from closed", async () => {
    const { container } = await renderWithI18n(
      <Combobox>
        <Combobox.Input aria-label="Search" />
        <Combobox.Popover matchAnchorWidth={false}>
          <Combobox.Listbox ariaLabel="Results">
            <Option value="alpha">Alpha</Option>
            <Option value="beta">Beta</Option>
          </Combobox.Listbox>
        </Combobox.Popover>
      </Combobox>,
    );
    const input = screen.getByRole("combobox", { name: "Search" });
    const panel = container.querySelector(".momiji-combobox-popover") as HTMLElement;
    expect(panel).not.toHaveAttribute("data-match-anchor");

    fireEvent.keyDown(input, { key: "ArrowDown" });
    expect(input).toHaveAttribute("aria-expanded", "true");
    const alpha = screen.getByRole("option", { name: "Alpha" });
    expect(input).toHaveAttribute("aria-activedescendant", alpha.id);

    cleanup();
    await renderWithI18n(
      <Combobox>
        <Combobox.Input aria-label="Search" />
        <Combobox.Popover>
          <Combobox.Listbox ariaLabel="Results">
            <Option value="alpha">Alpha</Option>
            <Option value="beta">Beta</Option>
          </Combobox.Listbox>
        </Combobox.Popover>
      </Combobox>,
    );
    const secondInput = screen.getByRole("combobox", { name: "Search" });
    fireEvent.keyDown(secondInput, { key: "ArrowUp" });
    const beta = screen.getByRole("option", { name: "Beta" });
    expect(secondInput).toHaveAttribute("aria-activedescendant", beta.id);
  });

  it("passes vitest-axe in closed and open states", async () => {
    const { container } = await renderCombobox();
    expect(await axe(container)).toHaveNoViolations();

    const input = screen.getByRole("combobox", { name: "Search" });
    fireEvent.change(input, { target: { value: "ka" } });
    expect(input).toHaveAttribute("aria-expanded", "true");
    expect(await axe(container)).toHaveNoViolations();
  });
});
