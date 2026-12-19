import "@testing-library/jest-dom/vitest";
import { cleanup, createEvent, fireEvent, render, screen, within } from "@testing-library/react";
import { createRef } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { Option } from "./Option";

describe("Option", () => {
  afterEach(() => {
    cleanup();
  });

  it("renders standalone active/selected state, standard div props, refs, and handlers", () => {
    const ref = createRef<HTMLDivElement>();
    const onClick = vi.fn();
    const onMouseEnter = vi.fn();
    render(
      <Option
        ref={ref}
        id="opt-1"
        tabIndex={-1}
        aria-label="Water"
        selected
        active
        className="custom-option"
        onClick={onClick}
        onMouseEnter={onMouseEnter}
      >
        <span>Water</span>
      </Option>,
    );

    const option = screen.getByRole("option", { name: "Water" });
    expect(option).toHaveClass("option", "custom-option");
    expect(option).not.toHaveClass("momiji-combobox-option");
    expect(option).toHaveAttribute("data-active", "true");
    expect(option).not.toHaveAttribute("aria-disabled");
    expect(option).toHaveAttribute("aria-selected", "true");
    expect(option).toHaveAttribute("tabindex", "-1");
    expect(ref.current).toBe(option);
    fireEvent.click(option);
    fireEvent.mouseEnter(option);
    expect(onClick).toHaveBeenCalledTimes(1);
    expect(onMouseEnter).toHaveBeenCalledTimes(1);
  });

  it("derives aria-selected from active when standalone selected is not supplied", () => {
    render(
      <Option id="active-only" active>
        Active only
      </Option>,
    );

    const option = screen.getByRole("option", { name: "Active only" });
    expect(option).toHaveAttribute("data-active", "true");
    expect(option).toHaveAttribute("aria-selected", "true");
  });

  it("supports rich row children and trailing badges without Combobox behavior", () => {
    render(
      <Option active selected trailing={<span className="badge">3 strokes</span>}>
        <div className="entry-row" data-density="compact">
          <span className="entry-row-title">Three-drop Water</span>
          <span className="entry-row-subtitle">さんずい</span>
        </div>
      </Option>,
    );

    const option = screen.getByRole("option", { name: /Three-drop Water/ });
    expect(option).not.toHaveAttribute("aria-disabled");
    expect(option).not.toHaveClass("momiji-combobox-option");
    expect(option).toHaveAttribute("data-active", "true");
    expect(within(option).getByText("Three-drop Water")).toHaveClass("entry-row-title");
    const trailing = option.querySelector(".option-trailing");
    expect(trailing).not.toBeNull();
    expect(within(trailing as HTMLElement).getByText("3 strokes")).toHaveClass("badge");
  });

  it("blocks caller pointerdown/click handlers when disabled while preventing defaults", () => {
    const onClick = vi.fn();
    const onPointerDown = vi.fn();
    render(
      <Option disabled onClick={onClick} onPointerDown={onPointerDown}>
        Disabled option
      </Option>,
    );

    const option = screen.getByRole("option", { name: "Disabled option" });
    const pointerDownEvent = createEvent.pointerDown(option);
    fireEvent(option, pointerDownEvent);
    expect(pointerDownEvent.defaultPrevented).toBe(true);
    expect(onPointerDown).not.toHaveBeenCalled();

    const clickEvent = createEvent.click(option);
    fireEvent(option, clickEvent);
    expect(clickEvent.defaultPrevented).toBe(true);
    expect(onClick).not.toHaveBeenCalled();
  });

  it("reflects disabled, selected, and busy state from standard ARIA props", () => {
    render(
      <Option aria-disabled="true" aria-selected="true" aria-busy="true">
        Pending
      </Option>,
    );

    const option = screen.getByRole("option", { name: "Pending" });
    expect(option).toHaveAttribute("aria-disabled", "true");
    expect(option).toHaveAttribute("aria-selected", "true");
    expect(option).toHaveAttribute("aria-busy", "true");
    expect(option).not.toHaveAttribute("data-active");
  });

  it("passes vitest-axe inside a listbox for default, selected, and disabled options", async () => {
    const { container } = render(
      <div role="listbox" aria-label="Kanji options">
        <Option id="opt-a" selected active>
          Water
        </Option>
        <Option id="opt-b" disabled>
          Fire
        </Option>
      </div>,
    );

    expect(await axe(container)).toHaveNoViolations();
  });
});
