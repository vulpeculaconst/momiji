import "@testing-library/jest-dom/vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { useState } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { SegmentedControl, type SegmentedControlColumns } from "./SegmentedControl";

function SegmentedControlHarness({
  mode = "radio",
  size = "md",
  invalid = false,
}: {
  mode?: "radio" | "toggle";
  size?: "sm" | "md";
  invalid?: boolean;
}) {
  const [value, setValue] = useState<"user" | "curator" | "admin">("user");
  return (
    <SegmentedControl
      ariaLabel="Account role"
      mode={mode}
      size={size}
      invalid={invalid}
      value={value}
      onChange={setValue}
      options={[
        { value: "user", label: "User" },
        { value: "curator", label: "Curator", disabled: true },
        { value: "admin", label: "Admin" },
      ]}
    />
  );
}

function MultiSegmentedControlHarness({
  initial = [],
  columns,
  disabled = false,
  onChangeSpy,
}: {
  initial?: readonly ("n5" | "n4" | "n3" | "n2" | "n1")[];
  columns?: SegmentedControlColumns;
  disabled?: boolean;
  onChangeSpy?: (next: ("n5" | "n4" | "n3" | "n2" | "n1")[]) => void;
}) {
  const [value, setValue] = useState<readonly ("n5" | "n4" | "n3" | "n2" | "n1")[]>(initial);
  return (
    <SegmentedControl
      multiple
      ariaLabel="JLPT Level"
      size="sm"
      columns={columns}
      disabled={disabled}
      value={value}
      onChange={(next) => {
        setValue(next);
        onChangeSpy?.(next);
      }}
      options={[
        { value: "n5", label: "N5", ariaLabel: "JLPT N5" },
        { value: "n4", label: "N4", ariaLabel: "JLPT N4" },
        { value: "n3", label: "N3", ariaLabel: "JLPT N3", disabled: true },
        { value: "n2", label: "N2", ariaLabel: "JLPT N2" },
        { value: "n1", label: "N1", ariaLabel: "JLPT N1" },
      ]}
    />
  );
}

describe("SegmentedControl", () => {
  afterEach(() => {
    cleanup();
  });

  it("supports radio mode with roving tabindex and arrow keys skipping disabled items", () => {
    render(<SegmentedControlHarness mode="radio" />);
    const group = screen.getByRole("radiogroup", { name: "Account role" });
    expect(group).toHaveAttribute("data-size", "md");

    const userBtn = screen.getByRole("radio", { name: "User" });
    const curatorBtn = screen.getByRole("radio", { name: "Curator" });
    const adminBtn = screen.getByRole("radio", { name: "Admin" });

    expect(userBtn).toHaveAttribute("aria-checked", "true");
    expect(userBtn).toHaveAttribute("tabindex", "0");
    expect(curatorBtn).toBeDisabled();
    expect(adminBtn).toHaveAttribute("tabindex", "-1");

    userBtn.focus();
    // ArrowRight skips disabled Curator and selects Admin.
    fireEvent.keyDown(userBtn, { key: "ArrowRight" });
    expect(adminBtn).toHaveAttribute("aria-checked", "true");
    expect(adminBtn).toHaveAttribute("tabindex", "0");
    expect(document.activeElement).toBe(adminBtn);

    // Home selects User again.
    fireEvent.keyDown(adminBtn, { key: "Home" });
    expect(userBtn).toHaveAttribute("aria-checked", "true");
    expect(document.activeElement).toBe(userBtn);
  });

  it("supports toggle mode, sm size, and invalid state", () => {
    render(<SegmentedControlHarness mode="toggle" size="sm" invalid />);
    const group = screen.getByRole("group", { name: "Account role" });
    expect(group).toHaveAttribute("data-size", "sm");
    expect(group).toHaveAttribute("aria-invalid", "true");

    const userBtn = screen.getByRole("button", { name: "User" });
    const adminBtn = screen.getByRole("button", { name: "Admin" });
    expect(userBtn).toHaveAttribute("aria-pressed", "true");
    expect(adminBtn).toHaveAttribute("aria-pressed", "false");

    fireEvent.click(adminBtn);
    expect(adminBtn).toHaveAttribute("aria-pressed", "true");
    expect(userBtn).toHaveAttribute("aria-pressed", "false");
  });

  it("supports multiple selection, deselection, option order preservation, and per-option ariaLabel", () => {
    const onChangeSpy = vi.fn();
    render(<MultiSegmentedControlHarness onChangeSpy={onChangeSpy} />);

    const group = screen.getByRole("group", { name: "JLPT Level" });
    expect(group.tagName).toBe("FIELDSET");
    expect(group).toHaveAttribute("data-size", "sm");
    expect(group).not.toHaveAttribute("data-columns");

    const n5Btn = screen.getByRole("button", { name: "JLPT N5" });
    const n4Btn = screen.getByRole("button", { name: "JLPT N4" });
    const n1Btn = screen.getByRole("button", { name: "JLPT N1" });
    expect(n5Btn).toHaveTextContent("N5");
    expect(n5Btn).toHaveAttribute("aria-pressed", "false");
    expect(n4Btn).toHaveAttribute("aria-pressed", "false");

    // Clicking N1 then N5 preserves canonical option order [n5, n1].
    fireEvent.click(n1Btn);
    expect(onChangeSpy).toHaveBeenLastCalledWith(["n1"]);
    expect(n1Btn).toHaveAttribute("aria-pressed", "true");

    fireEvent.click(n5Btn);
    expect(onChangeSpy).toHaveBeenLastCalledWith(["n5", "n1"]);
    expect(n5Btn).toHaveAttribute("aria-pressed", "true");
    expect(n1Btn).toHaveAttribute("aria-pressed", "true");

    fireEvent.click(n4Btn);
    expect(onChangeSpy).toHaveBeenLastCalledWith(["n5", "n4", "n1"]);

    // Deselecting N5 leaves [n4, n1].
    fireEvent.click(n5Btn);
    expect(onChangeSpy).toHaveBeenLastCalledWith(["n4", "n1"]);
    expect(n5Btn).toHaveAttribute("aria-pressed", "false");
    expect(n4Btn).toHaveAttribute("aria-pressed", "true");
    expect(n1Btn).toHaveAttribute("aria-pressed", "true");
  });

  it("ignores clicks on disabled options and whole-group disabled state in multiple mode", () => {
    const onChangeSpy = vi.fn();
    render(<MultiSegmentedControlHarness initial={["n5"]} onChangeSpy={onChangeSpy} />);

    const n3Btn = screen.getByRole("button", { name: "JLPT N3" });
    expect(n3Btn).toBeDisabled();
    fireEvent.click(n3Btn);
    expect(onChangeSpy).not.toHaveBeenCalled();

    cleanup();

    render(<MultiSegmentedControlHarness initial={["n5"]} disabled onChangeSpy={onChangeSpy} />);
    const group = screen.getByRole("group", { name: "JLPT Level" });
    expect(group).toHaveAttribute("aria-disabled", "true");
    const n4Btn = screen.getByRole("button", { name: "JLPT N4" });
    expect(n4Btn).toBeDisabled();
    fireEvent.click(n4Btn);
    expect(onChangeSpy).not.toHaveBeenCalled();
  });

  it("applies data-columns attribute for 2D grid layouts and per-option ariaLabel in radio mode", () => {
    render(<MultiSegmentedControlHarness columns={3} />);
    expect(screen.getByRole("group", { name: "JLPT Level" })).toHaveAttribute("data-columns", "3");

    cleanup();

    const onChange = vi.fn();
    render(
      <SegmentedControl
        ariaLabel="Levels"
        columns={2}
        value="n5"
        onChange={onChange}
        options={[
          { value: "n5", label: "N5", ariaLabel: "JLPT N5" },
          { value: "n4", label: "N4", ariaLabel: "JLPT N4" },
          { value: "n3", label: "N3", ariaLabel: "JLPT N3" },
          { value: "n2", label: "N2", ariaLabel: "JLPT N2" },
        ]}
      />,
    );
    const radiogroup = screen.getByRole("radiogroup", { name: "Levels" });
    expect(radiogroup).toHaveAttribute("data-columns", "2");
    expect(screen.getByRole("radio", { name: "JLPT N5" })).toHaveAttribute("aria-checked", "true");
  });

  it("passes vitest-axe across radio, toggle, invalid, and multiple modes", async () => {
    const { container } = render(
      <>
        <SegmentedControlHarness mode="radio" />
        <SegmentedControlHarness mode="toggle" size="sm" invalid />
        <MultiSegmentedControlHarness initial={["n5"]} />
      </>,
    );

    expect(await axe(container)).toHaveNoViolations();
  });
});
