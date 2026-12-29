import "@testing-library/jest-dom/vitest";
import { createI18nInstance, type LocaleCode } from "@momiji/core/i18n";
import { ApiClientProvider } from "@momiji/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import { setupServer } from "msw/node";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter, Route, Routes } from "react-router";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { apiClient } from "../../lib/api";
import { AuthProvider } from "../auth";
import { authBootstrapHandlers, meFixture } from "../auth/authTestHarness";
import { GuideArticlePage } from "./GuideArticlePage";
import { GuidesHubPage } from "./GuidesHubPage";
import { GUIDES, type GuideSlug } from "./guidesRegistry";

const server = setupServer();

beforeAll(() => {
  server.listen();
});

afterEach(() => {
  cleanup();
  server.resetHandlers();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

afterAll(() => {
  server.close();
});

async function renderGuidesRoute(initialPath: string, locale: LocaleCode = "en") {
  server.use(...authBootstrapHandlers({ me: meFixture() }));
  const i18n = await createI18nInstance({ lng: locale, plugins: [initReactI18next] });
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });

  const view = render(
    <QueryClientProvider client={queryClient}>
      <I18nextProvider i18n={i18n}>
        <MemoryRouter initialEntries={[initialPath]}>
          <ApiClientProvider client={apiClient}>
            <AuthProvider onLogoutNavigate={() => undefined}>
              <Routes>
                <Route path="/guides" element={<GuidesHubPage />} />
                <Route path="/guides/:slug" element={<GuideArticlePage />} />
              </Routes>
            </AuthProvider>
          </ApiClientProvider>
        </MemoryRouter>
      </I18nextProvider>
    </QueryClientProvider>,
  );

  return { ...view, i18n };
}

function collectHeadingIds(container: HTMLElement): string[] {
  return Array.from(container.querySelectorAll("article.guide-prose h2[id]")).map((el) => el.id);
}

describe("Guides pages & bilingual MDX parity", () => {
  it("renders the Guides hub in English with all four guides and passes axe", async () => {
    const { container } = await renderGuidesRoute("/guides", "en");

    expect(screen.getByRole("heading", { level: 1, name: "Guides" })).toBeInTheDocument();
    expect(screen.getByRole("heading", { level: 2, name: "Deck Authoring Guide" })).toBeVisible();
    expect(screen.getByRole("heading", { level: 2, name: "Study & Practice Guide" })).toBeVisible();
    expect(
      screen.getByRole("heading", { level: 2, name: "Spaced Repetition & Scheduling Guide" }),
    ).toBeVisible();
    expect(
      screen.getByRole("heading", { level: 2, name: "Lexicon Search & Filters" }),
    ).toBeVisible();

    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();
  });

  it("renders the Guides hub in German", async () => {
    await renderGuidesRoute("/guides", "de");

    expect(screen.getByRole("heading", { level: 1, name: "Leitfäden" })).toBeInTheDocument();
    expect(
      screen.getByRole("heading", { level: 2, name: "Leitfaden zur Deck-Erstellung" }),
    ).toBeVisible();
  });

  it("renders a calm not-found state for unknown guide slugs", async () => {
    await renderGuidesRoute("/guides/does-not-exist", "en");

    expect(screen.getByRole("heading", { name: "Guide not found" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Browse all guides" })).toHaveAttribute(
      "href",
      "/guides",
    );
  });

  it.each<GuideSlug>([
    "deck-authoring",
    "study-and-practice",
    "srs-and-scheduling",
    "lexicon-search",
  ])("renders %s in EN and DE with matching anchor IDs and zero inline styles", async (slug) => {
    const guide = GUIDES.find((item) => item.slug === slug);
    expect(guide).toBeDefined();
    const expectedIds = guide?.sections.map((section) => section.id) ?? [];

    const enView = await renderGuidesRoute(`/guides/${slug}`, "en");
    await waitFor(() => {
      expect(enView.container.querySelectorAll("article.guide-prose h2[id]").length).toBe(
        expectedIds.length,
      );
    });
    const enIds = collectHeadingIds(enView.container);
    expect(enIds).toEqual(expectedIds);
    expect(enView.container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(enView.container)).toHaveNoViolations();
    enView.unmount();
    cleanup();

    const deView = await renderGuidesRoute(`/guides/${slug}`, "de");
    await waitFor(() => {
      expect(deView.container.querySelectorAll("article.guide-prose h2[id]").length).toBe(
        expectedIds.length,
      );
    });
    const deIds = collectHeadingIds(deView.container);
    expect(deIds).toEqual(expectedIds);
    expect(deView.container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(deView.container)).toHaveNoViolations();
  });

  it("observes lazy MDX section headings and scrolls initial hash deep-links once mounted", async () => {
    const observedElements: Element[] = [];
    class MockIntersectionObserver {
      observe(target: Element) {
        observedElements.push(target);
      }
      disconnect() {}
      unobserve() {}
      takeRecords() {
        return [];
      }
    }
    vi.stubGlobal("IntersectionObserver", MockIntersectionObserver);

    const scrollSpy = vi.fn();
    const originalScroll = Object.getOwnPropertyDescriptor(Element.prototype, "scrollIntoView");
    Object.defineProperty(Element.prototype, "scrollIntoView", {
      configurable: true,
      writable: true,
      value: scrollSpy,
    });

    try {
      const guide = GUIDES.find((item) => item.slug === "deck-authoring");
      const expectedIds = guide?.sections.map((section) => section.id) ?? [];
      const { container } = await renderGuidesRoute("/guides/deck-authoring#course-trees", "en");

      await waitFor(() => {
        expect(container.querySelectorAll("article.guide-prose h2[id]").length).toBe(
          expectedIds.length,
        );
      });

      await waitFor(() => {
        expect(observedElements.map((el) => el.id)).toEqual(expectedIds);
      });
      expect(scrollSpy).toHaveBeenCalledTimes(1);
      expect(scrollSpy.mock.contexts[0]).toHaveAttribute("id", "course-trees");
    } finally {
      if (originalScroll) {
        Object.defineProperty(Element.prototype, "scrollIntoView", originalScroll);
      } else {
        Reflect.deleteProperty(Element.prototype, "scrollIntoView");
      }
    }
  });
});
