import "@testing-library/jest-dom/vitest";
import type { AttributionList } from "@momiji/core/api";
import { createI18nInstance } from "@momiji/core/i18n";
import { ApiClientProvider } from "@momiji/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter } from "react-router";
import { afterEach, describe, expect, it } from "vitest";
import { axe } from "vitest-axe";
import { setupMswServer } from "../../__tests__/mswServer";
import { apiClient } from "../../lib/api";
import { AttributionsPage } from "./AttributionsPage";

const server = setupMswServer();

async function renderAttributionsPage() {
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
            <AttributionsPage />
          </MemoryRouter>
        </ApiClientProvider>
      </QueryClientProvider>
    </I18nextProvider>,
  );
}

describe("AttributionsPage", () => {
  afterEach(() => {
    cleanup();
  });

  it("renders error alert on failure, recovers via MSW retry with user-event, sanitizes URLs, and passes vitest-axe", async () => {
    const user = userEvent.setup();

    server.use(
      http.get("*/api/v1/lexicon/attributions", () =>
        HttpResponse.json(
          { code: "internal_error", message: "Upstream unavailable" },
          { status: 500 },
        ),
      ),
    );

    const { container } = await renderAttributionsPage();

    const alert = await screen.findByRole("alert");
    expect(alert).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();

    const payload: AttributionList = {
      total: 3,
      items: [
        {
          key: "kanjidic2",
          name: "KANJIDIC2",
          active: true,
          holder: "Electronic Dictionary Research and Development Group",
          license: "CC BY-SA 4.0",
          licenseUrl: "https://creativecommons.org/licenses/by-sa/4.0/",
          sourceUrl: "https://www.edrdg.org/wiki/index.php/KANJIDIC_Project",
          notice: "Includes material from KANJIDIC2.",
          adaptations: ["Filtered to Jouyou and Jinmeiyou subsets."],
          syncedAt: "2026-01-15T10:00:00Z",
        },
        {
          key: "unsafe-source",
          name: "Bundled Dataset",
          active: true,
          holder: "Example Maintainer",
          license: "MIT",
          licenseUrl: "javascript:alert(1)",
          sourceUrl: "data:text/html,<script>alert(1)</script>",
          notice: "",
          adaptations: [],
          syncedAt: null,
        },
        {
          key: "inactive-source",
          name: "Archived Dataset",
          active: false,
          holder: "Old Maintainer",
          license: "MIT",
          licenseUrl: "https://example.com/license",
          sourceUrl: "https://example.com/source",
          notice: "",
          adaptations: [],
          syncedAt: null,
        },
      ],
    };

    server.use(http.get("*/api/v1/lexicon/attributions", () => HttpResponse.json(payload)));

    await user.click(screen.getByRole("button", { name: "Try again" }));

    expect(await screen.findByRole("heading", { name: "KANJIDIC2" })).toBeInTheDocument();
    expect(screen.getByText("2 sources")).toBeInTheDocument();
    expect(screen.queryByRole("heading", { name: "Archived Dataset" })).not.toBeInTheDocument();

    // Unsafe URL schemes must not render as links; safe https links remain intact.
    expect(screen.queryByRole("link", { name: "View license" })).toHaveAttribute(
      "href",
      "https://creativecommons.org/licenses/by-sa/4.0/",
    );
    expect(screen.getByText("Bundled locally in Momiji")).toBeInTheDocument();
    expect(container.querySelector('a[href^="javascript:"]')).toBeNull();
    expect(container.querySelector('a[href^="data:"]')).toBeNull();

    expect(await axe(container)).toHaveNoViolations();
  });
});
