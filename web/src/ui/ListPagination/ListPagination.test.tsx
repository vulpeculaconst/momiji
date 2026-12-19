import "@testing-library/jest-dom/vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { ListPagination } from "./ListPagination";

describe("ListPagination", () => {
  afterEach(() => {
    cleanup();
  });

  it("renders summary and invokes onLoadMore when hasMore is true", () => {
    const onLoadMore = vi.fn();
    render(
      <ListPagination
        summary="Showing 25 of 120"
        hasMore
        onLoadMore={onLoadMore}
        loadMoreLabel="Load more"
        loadingLabel="Loading…"
      />,
    );

    expect(screen.getByText("Showing 25 of 120")).toHaveClass("momiji-list-pagination-summary");
    const button = screen.getByRole("button", { name: "Load more" });
    expect(button).toHaveClass("btn", "btn-secondary");
    expect(button).not.toBeDisabled();

    fireEvent.click(button);
    expect(onLoadMore).toHaveBeenCalledTimes(1);
  });

  it("disables button with loadingLabel while fetching and hides button when hasMore is false", () => {
    const onLoadMore = vi.fn();
    const { rerender } = render(
      <ListPagination
        summary="Showing 25 of 120"
        hasMore
        isLoading
        onLoadMore={onLoadMore}
        loadMoreLabel="Load more"
        loadingLabel="Loading…"
      />,
    );

    const loadingBtn = screen.getByRole("button", { name: "Loading…" });
    expect(loadingBtn).toBeDisabled();
    expect(loadingBtn).toHaveAttribute("aria-busy", "true");

    rerender(
      <ListPagination
        summary="Showing 120 of 120"
        hasMore={false}
        onLoadMore={onLoadMore}
        loadMoreLabel="Load more"
      />,
    );

    expect(screen.getByText("Showing 120 of 120")).toBeInTheDocument();
    expect(screen.queryByRole("button")).not.toBeInTheDocument();
  });

  it("passes vitest-axe in default, loading, and complete states", async () => {
    const { container, rerender } = render(
      <ListPagination
        summary="Showing 25 of 120"
        hasMore
        onLoadMore={vi.fn()}
        loadMoreLabel="Load more"
        loadingLabel="Loading…"
      />,
    );
    expect(await axe(container)).toHaveNoViolations();

    rerender(
      <ListPagination
        summary="Showing 25 of 120"
        hasMore
        isLoading
        onLoadMore={vi.fn()}
        loadMoreLabel="Load more"
        loadingLabel="Loading…"
      />,
    );
    expect(await axe(container)).toHaveNoViolations();

    rerender(
      <ListPagination
        summary="Showing 120 of 120"
        hasMore={false}
        onLoadMore={vi.fn()}
        loadMoreLabel="Load more"
      />,
    );
    expect(await axe(container)).toHaveNoViolations();
  });
});
