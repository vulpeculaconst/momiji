import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { ApiClientProvider } from "@momiji/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen } from "@testing-library/react";
import { HttpResponse, http } from "msw";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter } from "react-router";
import { afterEach, describe, expect, it } from "vitest";
import { axe } from "vitest-axe";
import { setupMswServer } from "../../__tests__/mswServer";
import { apiClient } from "../../lib/api";
import { HomePage } from "./HomePage";

const server = setupMswServer();

async function renderHomePage() {
  const i18n = await createI18nInstance({
    lng: "en",
    plugins: [initReactI18next],
  });
  const queryClient = new QueryClient({
    defaultOptions: {
      queries: {
        retry: false,
      },
    },
  });

  return render(
    <I18nextProvider i18n={i18n}>
      <QueryClientProvider client={queryClient}>
        <ApiClientProvider client={apiClient}>
          <MemoryRouter>
            <HomePage />
          </MemoryRouter>
        </ApiClientProvider>
      </QueryClientProvider>
    </I18nextProvider>,
  );
}

describe("HomePage", () => {
  afterEach(() => {
    cleanup();
  });

  it("renders loaded ledger counts with zero axe violations", async () => {
    server.use(
      http.get("*/api/v1/kanji", () => HttpResponse.json({ total: 2136, items: [] })),
      http.get("*/api/v1/radicals", () => HttpResponse.json({ total: 214, items: [] })),
    );

    const { container } = await renderHomePage();

    expect(await screen.findByText("2,136")).toBeInTheDocument();
    expect(screen.getByText("214")).toBeInTheDocument();
    expect(screen.queryByRole("status")).not.toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
  });

  it("renders unsynced notice when ledger counts are zero with zero axe violations", async () => {
    server.use(
      http.get("*/api/v1/kanji", () => HttpResponse.json({ total: 0, items: [] })),
      http.get("*/api/v1/radicals", () => HttpResponse.json({ total: 0, items: [] })),
    );

    const { container } = await renderHomePage();

    expect(await screen.findByRole("status")).toBeInTheDocument();
    expect(screen.getByText("Lexicon not synced yet")).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
  });

  it("renders fallback dashes on ledger error with zero axe violations", async () => {
    server.use(
      http.get("*/api/v1/kanji", () =>
        HttpResponse.json({ code: "internal_error", message: "Unavailable" }, { status: 500 }),
      ),
      http.get("*/api/v1/radicals", () =>
        HttpResponse.json({ code: "internal_error", message: "Unavailable" }, { status: 500 }),
      ),
    );

    const { container } = await renderHomePage();

    const dashes = await screen.findAllByText("—");
    expect(dashes).toHaveLength(2);
    expect(screen.queryByRole("status")).not.toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
  });
});
