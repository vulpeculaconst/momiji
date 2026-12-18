import "@testing-library/jest-dom/vitest";
import { ApiError } from "@momiji/core/api";
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import {
  AlertBanner,
  extractFieldError,
  hasApiFieldError,
  resolveFieldErrors,
} from "./AlertBanner";

describe("AlertBanner and field error helpers", () => {
  afterEach(() => {
    cleanup();
  });

  it("renders error banner with role='alert', alert icon, issues list, and action slot", () => {
    render(
      <AlertBanner
        tone="error"
        title="Could not save"
        issues={["Title is required", "Slug is already taken"]}
        action={<button type="button">Retry</button>}
      />,
    );

    const banner = screen.getByRole("alert");
    expect(banner).toHaveAttribute("data-tone", "error");
    expect(banner.querySelector("svg.icon.icon-sm")).toBeInTheDocument();
    expect(screen.getByText("Could not save")).toBeInTheDocument();
    expect(screen.getByText("Title is required")).toBeInTheDocument();
    expect(screen.getByText("Slug is already taken")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Retry" })).toBeInTheDocument();
  });

  it("renders a single issue as a paragraph when no title or children are present", () => {
    render(<AlertBanner tone="error" issues={["Invalid credentials"]} />);

    const banner = screen.getByRole("alert");
    expect(banner.querySelector("ul")).toBeNull();
    expect(screen.getByText("Invalid credentials").tagName).toBe("P");
  });

  it("renders info and success tones with role='status' and supports recessed info surface", () => {
    render(
      <>
        <AlertBanner tone="info" surface="recessed">
          Offline cache synced.
        </AlertBanner>
        <AlertBanner tone="success">Settings saved.</AlertBanner>
      </>,
    );

    const statuses = screen.getAllByRole("status");
    expect(statuses).toHaveLength(2);
    expect(statuses[0]).toHaveAttribute("data-tone", "info");
    expect(statuses[0]).toHaveAttribute("data-surface", "recessed");
    expect(statuses[0]?.querySelector("svg")).toBeNull();

    expect(statuses[1]).toHaveAttribute("data-tone", "success");
    expect(statuses[1]?.querySelector("svg.icon.icon-sm")).toBeInTheDocument();
  });

  it("returns null when no content, issues, or action are provided", () => {
    const { container } = render(<AlertBanner tone="error" issues={[]} />);
    expect(container.firstChild).toBeNull();
  });

  it("extracts and partitions ApiError validation issues cleanly", () => {
    const err = new ApiError({
      status: 422,
      code: "validation.failed",
      message: "Validation failed",
      issues: [
        { field: "username", code: "validation.required" },
        { field: "email", code: "validation.invalid_email" },
        { code: "validation.conflict" },
      ],
    });

    expect(extractFieldError(err, "username")).toEqual({
      field: "username",
      code: "validation.required",
    });
    expect(extractFieldError(err, "missing")).toBeUndefined();
    expect(hasApiFieldError(err, "email")).toBe(true);
    expect(hasApiFieldError(new Error("boom"), "email")).toBe(false);

    const partitioned = resolveFieldErrors(err, ["username"]);
    expect(partitioned.isValidation).toBe(true);
    expect(partitioned.byField.username?.code).toBe("validation.required");
    expect(partitioned.unhighlightedIssues).toHaveLength(2);
    expect(partitioned.bannerSuppressed).toBe(false);

    const allHighlighted = resolveFieldErrors(
      new ApiError({
        status: 422,
        code: "validation.failed",
        message: "Validation failed",
        issues: [{ field: "username", code: "validation.required" }],
      }),
      ["username"],
    );
    expect(allHighlighted.bannerSuppressed).toBe(true);
    expect(allHighlighted.unhighlightedIssues).toHaveLength(0);
  });

  it("handles action clicks via user-event and passes vitest-axe checks", async () => {
    const user = userEvent.setup();
    const onRetry = vi.fn();
    const { container } = render(
      <>
        <AlertBanner
          tone="error"
          title="Sync failed"
          issues={["Connection timed out"]}
          action={
            <button type="button" onClick={onRetry}>
              Retry
            </button>
          }
        />
        <AlertBanner tone="info" surface="recessed">
          Offline cache synced.
        </AlertBanner>
        <AlertBanner tone="success">Settings saved.</AlertBanner>
      </>,
    );

    await user.click(screen.getByRole("button", { name: "Retry" }));
    expect(onRetry).toHaveBeenCalledTimes(1);
    expect(await axe(container)).toHaveNoViolations();
  });
});
