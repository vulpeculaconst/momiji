import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, describe, expect, it, vi } from "vitest";
import { LexiconPagination, type LexiconPaginationProps } from "./LexiconPagination";

async function renderPagination(props: LexiconPaginationProps) {
  const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
  return render(
    <I18nextProvider i18n={i18n}>
      <LexiconPagination {...props} />
    </I18nextProvider>,
  );
}

describe("LexiconPagination", () => {
  afterEach(() => {
    cleanup();
  });

  it("returns null when total is 0", async () => {
    const { container } = await renderPagination({
      hasNextPage: false,
      isFetchingNextPage: false,
      total: 0,
      shown: 0,
      onLoadMore: vi.fn(),
    });

    expect(container).toBeEmptyDOMElement();
  });

  it("renders Load more button when hasNextPage is true and invokes onLoadMore", async () => {
    const onLoadMore = vi.fn();
    await renderPagination({
      hasNextPage: true,
      isFetchingNextPage: false,
      total: 50,
      shown: 24,
      onLoadMore,
    });

    const btn = screen.getByRole("button", { name: "Load more" });
    expect(btn).toBeEnabled();
    fireEvent.click(btn);
    expect(onLoadMore).toHaveBeenCalledTimes(1);
  });

  it("disables Load more button with loading label while fetching next page", async () => {
    await renderPagination({
      hasNextPage: true,
      isFetchingNextPage: true,
      total: 50,
      shown: 24,
      onLoadMore: vi.fn(),
    });

    const btn = screen.getByRole("button", { name: "Loading more…" });
    expect(btn).toBeDisabled();
  });

  it("shows end-of-list note when all items are shown and no next page remains", async () => {
    await renderPagination({
      hasNextPage: false,
      isFetchingNextPage: false,
      total: 12,
      shown: 12,
      onLoadMore: vi.fn(),
    });

    expect(screen.getByText("All matching entries loaded.")).toBeInTheDocument();
    expect(screen.queryByRole("button")).not.toBeInTheDocument();
  });
});
