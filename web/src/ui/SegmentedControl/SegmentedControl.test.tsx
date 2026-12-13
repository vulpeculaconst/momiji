import "@testing-library/jest-dom/vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { useState } from "react";
import { afterEach, describe, expect, it } from "vitest";
import { SegmentedControl } from "./SegmentedControl";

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
});
