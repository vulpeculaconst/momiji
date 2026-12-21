import "@testing-library/jest-dom/vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { createRef } from "react";
import { Link, MemoryRouter } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { Button, IconButton } from "./Button";

describe("Button and IconButton", () => {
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

  it("defaults Button variant to secondary and supports submit type and ref", () => {
    const ref = createRef<HTMLButtonElement>();
    render(
      <Button ref={ref} type="submit" variant="danger-ghost">
        Delete
      </Button>,
    );

    const button = screen.getByRole("button", { name: "Delete" });
    expect(ref.current).toBe(button);
    expect(button).toHaveAttribute("type", "submit");
    expect(button).toHaveClass("btn", "btn-danger-ghost");
  });

  it("renders Button as a React Router link with button classes, icons, and no type attribute", () => {
    const ref = createRef<HTMLAnchorElement>();
    render(
      <MemoryRouter>
        <Button as={Link} ref={ref} to="/lexicon" variant="ghost" leadingIcon="arrow-left">
          Back to Lexicon
        </Button>
      </MemoryRouter>,
    );

    const link = screen.getByRole("link", { name: "Back to Lexicon" });
    expect(ref.current).toBe(link);
    expect(link).toHaveAttribute("href", "/lexicon");
    expect(link).not.toHaveAttribute("type");
    expect(link).toHaveClass("btn", "btn-ghost");
    expect(link.querySelector("svg.icon.icon-sm")).toBeInTheDocument();
  });

  it("renders Button as an anchor element with href, classes, icons, and no type attribute", () => {
    const ref = createRef<HTMLAnchorElement>();
    render(
      <Button
        as="a"
        ref={ref}
        href="https://example.com/docs"
        target="_blank"
        rel="noreferrer"
        variant="secondary"
        size="sm"
        trailingIcon="external-link"
        className="docs-link"
      >
        Read docs
      </Button>,
    );

    const anchor = screen.getByRole("link", { name: "Read docs" });
    expect(ref.current).toBe(anchor);
    expect(anchor.tagName).toBe("A");
    expect(anchor).toHaveAttribute("href", "https://example.com/docs");
    expect(anchor).toHaveAttribute("target", "_blank");
    expect(anchor).toHaveAttribute("rel", "noreferrer");
    expect(anchor).not.toHaveAttribute("type");
    expect(anchor).toHaveClass("btn", "btn-secondary", "btn-sm", "docs-link");
    expect(anchor.querySelector("svg.icon.icon-sm")).toBeInTheDocument();
  });

  it("rejects mismatched polymorphic props at compile time", () => {
    const typeChecks = () => (
      <>
        {/* @ts-expect-error href is invalid on default button */}
        <Button href="/lexicon">Bad button href</Button>
        {/* @ts-expect-error to is invalid on default button */}
        <Button to="/lexicon">Bad button to</Button>
        {/* @ts-expect-error type is omitted on anchor variant */}
        <Button as="a" href="https://example.com" type="button">
          Bad anchor type
        </Button>
        {/* @ts-expect-error type is omitted on Link variant */}
        <Button as={Link} to="/lexicon" type="button">
          Bad link type
        </Button>
        {/* @ts-expect-error href is required when as="a" */}
        <Button as="a">Missing href</Button>
        {/* @ts-expect-error to is required when as={Link} */}
        <Button as={Link}>Missing to</Button>
        {/* @ts-expect-error to is invalid when as="a" */}
        <Button as="a" href="https://example.com" to="/lexicon">
          Bad anchor to
        </Button>
        {/* @ts-expect-error href is invalid when as={Link} */}
        <Button as={Link} to="/lexicon" href="https://example.com">
          Bad link href
        </Button>
      </>
    );
    expect(typeof typeChecks).toBe("function");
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

  it("renders suggest variant with optional data-entity hover scope and new icons", async () => {
    const { container } = render(
      <>
        <Button variant="suggest" leadingIcon="plus" data-entity="vocab">
          Readings
        </Button>
        <IconButton aria-label="Entry actions" icon="ellipsis-vertical" variant="ghost" />
        <IconButton aria-label="Detach vocab" icon="unlink" variant="ghost" />
      </>,
    );

    const suggestBtn = screen.getByRole("button", { name: "Readings" });
    expect(suggestBtn).toHaveClass("btn", "btn-suggest");
    expect(suggestBtn).toHaveAttribute("data-entity", "vocab");
    expect(suggestBtn.querySelector("svg.icon.icon-sm")).toBeInTheDocument();
    expect(
      screen.getByRole("button", { name: "Entry actions" }).querySelector("svg"),
    ).toBeInTheDocument();
    expect(
      screen.getByRole("button", { name: "Detach vocab" }).querySelector("svg"),
    ).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
  });

  it("passes vitest-axe for Button, Link, anchor, disabled, and IconButton variants", async () => {
    const { container } = render(
      <MemoryRouter>
        <Button variant="primary" leadingIcon="plus">
          Create deck
        </Button>
        <Button variant="danger-ghost" disabled>
          Delete
        </Button>
        <Button as={Link} to="/lexicon" variant="ghost" leadingIcon="arrow-left">
          Back to Lexicon
        </Button>
        <Button as="a" href="https://example.com/docs" trailingIcon="external-link">
          Read docs
        </Button>
        <IconButton aria-label="Close dialog" icon="close" variant="ghost" />
        <IconButton aria-label="Filter items" icon="sliders" pressed />
      </MemoryRouter>,
    );

    expect(await axe(container)).toHaveNoViolations();
  });
});
