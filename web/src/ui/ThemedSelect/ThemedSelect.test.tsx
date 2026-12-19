import "@testing-library/jest-dom/vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { FormField } from "../FormField/FormField";
import { ThemedSelect } from "./ThemedSelect";

describe("ThemedSelect", () => {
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

  it("wires invalid and describedBy attributes on the combobox trigger", () => {
    render(
      <>
        <ThemedSelect
          ariaLabel="Role"
          value="user"
          invalid
          describedBy="role-err"
          onChange={() => {}}
          options={[
            { value: "user", label: "User" },
            { value: "admin", label: "Admin" },
          ]}
        />
        <p id="role-err">Invalid role.</p>
      </>,
    );

    const trigger = screen.getByRole("combobox", { name: "Role" });
    expect(trigger).toHaveAttribute("aria-invalid", "true");
    expect(trigger).toHaveAttribute("aria-describedby", "role-err");
  });

  it("supports keyboard navigation and selection while guarding IME composition", () => {
    const onChange = vi.fn();
    render(
      <ThemedSelect
        ariaLabel="Role"
        value="user"
        onChange={onChange}
        options={[
          { value: "user", label: "User" },
          { value: "curator", label: "Curator" },
          { value: "admin", label: "Admin" },
        ]}
      />,
    );

    const trigger = screen.getByRole("combobox", { name: "Role" });
    fireEvent.keyDown(trigger, { key: "ArrowDown", isComposing: true });
    expect(trigger).toHaveAttribute("aria-expanded", "false");

    fireEvent.keyDown(trigger, { key: "ArrowDown" });
    expect(trigger).toHaveAttribute("aria-expanded", "true");
    fireEvent.keyDown(trigger, { key: "ArrowDown" });
    fireEvent.keyDown(trigger, { key: "Enter" });

    expect(onChange).toHaveBeenCalledWith("curator");
    expect(trigger).toHaveAttribute("aria-expanded", "false");
    expect(document.activeElement).toBe(trigger);
  });

  it("enables native popover='auto' with CSSOM coordinates when CSS Anchor Positioning is absent", () => {
    Object.defineProperty(HTMLElement.prototype, "popover", {
      configurable: true,
      writable: true,
      value: null,
    });
    vi.stubGlobal("CSS", {
      supports: vi.fn(() => false),
    });

    const { container } = render(
      <ThemedSelect
        ariaLabel="Sort order"
        value="az"
        onChange={() => {}}
        options={[
          { value: "az", label: "A-Z" },
          { value: "za", label: "Z-A" },
        ]}
      />,
    );

    const trigger = screen.getByRole("combobox", { name: "Sort order" });
    const listbox = container.querySelector(".themed-select-listbox") as HTMLElement & {
      showPopover?: () => void;
      hidePopover?: () => void;
    };
    const showSpy = vi.fn();
    const hideSpy = vi.fn();
    listbox.showPopover = showSpy;
    listbox.hidePopover = hideSpy;

    expect(listbox).toHaveAttribute("popover", "auto");
    expect(trigger.style.getPropertyValue("anchor-name")).toBe("");

    vi.spyOn(trigger, "getBoundingClientRect").mockReturnValue({
      top: 120,
      bottom: 164,
      left: 24,
      right: 224,
      width: 200,
      height: 44,
      x: 24,
      y: 120,
      toJSON: () => ({}),
    });
    vi.spyOn(listbox, "getBoundingClientRect").mockReturnValue({
      top: 0,
      bottom: 120,
      left: 0,
      right: 224,
      width: 224,
      height: 120,
      x: 0,
      y: 0,
      toJSON: () => ({}),
    });

    fireEvent.click(trigger);
    expect(showSpy).toHaveBeenCalledTimes(1);
    expect(listbox.style.getPropertyValue("top")).toBe("168px");
    expect(listbox.style.getPropertyValue("left")).toBe("24px");
    expect(listbox.style.getPropertyValue("min-width")).toBe("224px");

    fireEvent.keyDown(trigger, { key: "Escape" });
    expect(hideSpy).toHaveBeenCalledTimes(1);
    expect(listbox.style.getPropertyValue("top")).toBe("");
  });

  it("wires id, labelId, disabled, invalid, and describedBy from enclosing FormField context", () => {
    render(
      <FormField error="Choose a valid role." disabled>
        <FormField.Label>Member role</FormField.Label>
        <ThemedSelect
          value="user"
          onChange={() => {}}
          options={[
            { value: "user", label: "User" },
            { value: "curator", label: "Curator" },
          ]}
        />
        <FormField.Error />
      </FormField>,
    );

    const trigger = screen.getByRole("combobox", { name: "Member role" });
    const errorEl = screen.getByRole("alert");
    expect(trigger).toBeDisabled();
    expect(trigger).toHaveAttribute("aria-invalid", "true");
    expect(trigger).toHaveAttribute("aria-describedby", errorEl.id);
  });

  it("passes vitest-axe in closed, open, and FormField error states", async () => {
    const { container, rerender } = render(
      <ThemedSelect
        ariaLabel="Role"
        value="user"
        onChange={vi.fn()}
        options={[
          { value: "user", label: "User" },
          { value: "curator", label: "Curator" },
          { value: "admin", label: "Admin" },
        ]}
      />,
    );
    expect(await axe(container)).toHaveNoViolations();

    fireEvent.click(screen.getByRole("combobox", { name: "Role" }));
    expect(await axe(container)).toHaveNoViolations();

    rerender(
      <FormField error="Choose a valid role.">
        <FormField.Label>Member role</FormField.Label>
        <ThemedSelect
          value="user"
          onChange={vi.fn()}
          options={[
            { value: "user", label: "User" },
            { value: "curator", label: "Curator" },
          ]}
        />
        <FormField.Error />
      </FormField>,
    );
    expect(await axe(container)).toHaveNoViolations();
  });
});
