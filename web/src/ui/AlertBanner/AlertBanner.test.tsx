import "@testing-library/jest-dom/vitest";
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { AlertBanner } from "./AlertBanner";

const XSS_PAYLOAD = "<img src=x onerror=alert(1)>";

describe("AlertBanner", () => {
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

  it("renders HTML payloads in title, children, and issues strictly as text without inline styles", () => {
    const { container } = render(
      <>
        <AlertBanner
          tone="error"
          title={`Title ${XSS_PAYLOAD}`}
          issues={[XSS_PAYLOAD, `Second ${XSS_PAYLOAD}`]}
          icon={false}
        >
          {`Body ${XSS_PAYLOAD}`}
        </AlertBanner>
        <AlertBanner tone="info" issues={[XSS_PAYLOAD]} />
      </>,
    );

    expect(screen.getByText(`Title ${XSS_PAYLOAD}`)).toBeInTheDocument();
    expect(screen.getByText(`Body ${XSS_PAYLOAD}`)).toBeInTheDocument();
    expect(screen.getAllByText(XSS_PAYLOAD)).toHaveLength(2);
    expect(screen.getByText(`Second ${XSS_PAYLOAD}`)).toBeInTheDocument();
    expect(container.querySelector("img")).toBeNull();
    expect(container.querySelector("[style]")).toBeNull();
  });

  it("passes vitest-axe for a single-issue error, status role override, and custom icon", async () => {
    const { container } = render(
      <>
        <AlertBanner tone="error" issues={["Invalid credentials"]} />
        <AlertBanner tone="error" role="status" title="Draft discarded" icon="help-circle" />
        <AlertBanner tone="success" title="Saved" icon={false}>
          All changes stored.
        </AlertBanner>
      </>,
    );

    expect(await axe(container)).toHaveNoViolations();
  });
});
