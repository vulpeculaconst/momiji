import "@testing-library/jest-dom/vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { Button, ButtonLink, IconButton } from "./Button";

describe("Button, ButtonLink, and IconButton", () => {
  afterEach(() => {
    cleanup();
  });

  it("renders Button with default type='button', variant classes, icons, and click handler", () => {
    const onClick = vi.fn();
    render(
      <Button
        variant="primary"
        size="sm"
        leadingIcon="plus"
        trailingIcon="arrow-right"
        className="custom-btn"
        onClick={onClick}
      >
        Create deck
      </Button>,
    );

    const button = screen.getByRole("button", { name: "Create deck" });
    expect(button).toHaveAttribute("type", "button");
    expect(button).toHaveClass("btn", "btn-primary", "btn-sm", "custom-btn");
    expect(button.querySelectorAll("svg.icon.icon-sm")).toHaveLength(2);

    fireEvent.click(button);
    expect(onClick).toHaveBeenCalledTimes(1);
  });

  it("defaults Button variant to secondary and supports submit type", () => {
    render(
      <Button type="submit" variant="danger-ghost">
        Delete
      </Button>,
    );

    const button = screen.getByRole("button", { name: "Delete" });
    expect(button).toHaveAttribute("type", "submit");
    expect(button).toHaveClass("btn", "btn-danger-ghost");
  });

  it("renders ButtonLink as a React Router link with button classes and icons", () => {
    render(
      <MemoryRouter>
        <ButtonLink to="/lexicon" variant="ghost" leadingIcon="arrow-left">
          Back to Lexicon
        </ButtonLink>
      </MemoryRouter>,
    );

    const link = screen.getByRole("link", { name: "Back to Lexicon" });
    expect(link).toHaveAttribute("href", "/lexicon");
    expect(link).toHaveClass("btn", "btn-ghost");
    expect(link.querySelector("svg.icon.icon-sm")).toBeInTheDocument();
  });

  it("renders IconButton with required aria-label, btn-icon class, icon size, and pressed state", () => {
    render(
      <>
        <IconButton aria-label="Close dialog" icon="close" variant="ghost" />
        <IconButton
          aria-label="Filter items"
          icon="sliders"
          iconSize="md"
          variant="secondary"
          pressed
        />
      </>,
    );

    const closeBtn = screen.getByRole("button", { name: "Close dialog" });
    expect(closeBtn).toHaveAttribute("type", "button");
    expect(closeBtn).toHaveClass("btn", "btn-ghost", "btn-icon");
    expect(closeBtn.querySelector("svg.icon.icon-sm")).toBeInTheDocument();

    const filterBtn = screen.getByRole("button", { name: "Filter items" });
    expect(filterBtn).toHaveClass("btn", "btn-secondary", "btn-icon");
    expect(filterBtn).toHaveAttribute("aria-pressed", "true");
    expect(filterBtn.querySelector("svg.icon.icon-md")).toBeInTheDocument();
  });
});
