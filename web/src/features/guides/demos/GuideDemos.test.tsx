import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { ApiClientProvider } from "@momiji/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setupServer } from "msw/node";
import type { ReactNode } from "react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter } from "react-router";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";
import { axe } from "vitest-axe";
import { apiClient } from "../../../lib/api";
import { AuthProvider } from "../../auth";
import { authBootstrapHandlers, meFixture } from "../../auth/authTestHarness";
import { AnchorReadingDemo } from "./AnchorReadingDemo";
import { DeckTreeEquivalenceDemo } from "./DeckTreeEquivalenceDemo";
import { EntityLegendDemo } from "./EntityLegendDemo";
import { OverlayLayersDemo } from "./OverlayLayersDemo";
import { SearchQueryPlaygroundDemo } from "./SearchQueryPlaygroundDemo";
import { StudyCardMiniDemo } from "./StudyCardMiniDemo";

const server = setupServer();

beforeAll(() => {
  server.listen();
});

afterEach(() => {
  cleanup();
  server.resetHandlers();
});

afterAll(() => {
  server.close();
});

async function renderDemo(node: ReactNode) {
  server.use(...authBootstrapHandlers({ me: meFixture() }));
  const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });

  return render(
    <QueryClientProvider client={queryClient}>
      <I18nextProvider i18n={i18n}>
        <MemoryRouter>
          <ApiClientProvider client={apiClient}>
            <AuthProvider onLogoutNavigate={() => undefined}>{node}</AuthProvider>
          </ApiClientProvider>
        </MemoryRouter>
      </I18nextProvider>
    </QueryClientProvider>,
  );
}

describe("Guides interactive demos", () => {
  it("switches EntityLegendDemo between deck rows and card caps", async () => {
    const user = userEvent.setup();
    const { container } = await renderDemo(<EntityLegendDemo />);

    expect(screen.getByText("Matsu-Ba Forest Olive")).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
    await user.click(screen.getByRole("radio", { name: "Card caps" }));
    expect(screen.getByText("On'yomi")).toBeInTheDocument();
  });

  it("toggles reading strategies and attached vocab in AnchorReadingDemo", async () => {
    const user = userEvent.setup();
    const { container } = await renderDemo(<AnchorReadingDemo />);

    expect(screen.getByText("セイ")).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
    await user.click(screen.getByRole("radio", { name: "Multi-reading" }));
    expect(screen.getByText("セイ、ショウ、い.きる")).toBeInTheDocument();

    await user.click(screen.getByRole("radio", { name: "Via vocab only" }));
    expect(screen.getByText("Via vocab only", { selector: "em" })).toBeInTheDocument();

    const toggleBtn = screen.getByRole("button", { name: /Hide attached vocab/i });
    await user.click(toggleBtn);
    expect(screen.queryByText("student")).not.toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: /Show attached vocab/i }));
    expect(screen.getByText("student")).toBeInTheDocument();
  });

  it("toggles skipEarlierItems in DeckTreeEquivalenceDemo while keeping variant 氵", async () => {
    const user = userEvent.setup();
    const { container } = await renderDemo(<DeckTreeEquivalenceDemo />);

    expect(screen.getByText("Skipped (covered by Lesson 1 木)")).toBeInTheDocument();
    expect(screen.getByText("Always kept (distinct glyph 氵 ≠ 水)")).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();

    const checkbox = screen.getByRole("checkbox");
    await user.click(checkbox);
    expect(screen.queryByText("Skipped (covered by Lesson 1 木)")).not.toBeInTheDocument();
    expect(screen.getByText("Always kept (distinct glyph 氵 ≠ 水)")).toBeInTheDocument();
  });

  it("switches OverlayLayersDemo between Deck Study and Lexicon", async () => {
    const user = userEvent.setup();
    const { container } = await renderDemo(<OverlayLayersDemo />);

    expect(screen.getAllByText("Visible to deck learners", { selector: ".badge" })).toHaveLength(2);
    expect(await axe(container)).toHaveNoViolations();
    await user.click(screen.getByRole("radio", { name: "Lexicon" }));
    expect(screen.getByText("Not applied in standalone Lexicon")).toBeInTheDocument();
  });

  it("runs live grading, script guard, escape hatches, and Writing canvas in StudyCardMiniDemo without auto-focusing or broken reference links", async () => {
    const user = userEvent.setup();
    const { container } = await renderDemo(<StudyCardMiniDemo />);

    expect(document.activeElement).toBe(document.body);
    expect(await axe(container)).toHaveNoViolations();

    const input = screen.getByRole("textbox");
    await user.type(input, "せい");
    await user.click(screen.getByRole("button", { name: "Submit" }));
    expect(screen.getByRole("status")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Next card" })).not.toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "I don't know" }));
    expect(await screen.findByRole("button", { name: "Mark correct" })).toBeInTheDocument();
    expect(container.querySelectorAll('a[href*="guide-"]')).toHaveLength(0);
    await user.click(screen.getByRole("button", { name: "Mark correct" }));
    expect(await screen.findByRole("button", { name: "Undo" })).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "Writing" }));
    expect(container.querySelector(".stroke-canvas-svg")).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "Vocab reading" }));
    expect(screen.getByText("学生")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "I don't know" }));
    expect(container.querySelectorAll('a[href*="guide-"]')).toHaveLength(0);

    await user.click(screen.getByRole("button", { name: "Radical" }));
    expect(screen.getByText("木")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "I don't know" }));
    expect(container.querySelectorAll('a[href*="guide-"]')).toHaveLength(0);

    await user.click(screen.getByRole("button", { name: "Meaning" }));
    expect(screen.getByText("生")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "I don't know" }));
    expect(container.querySelectorAll('a[href*="guide-"]')).toHaveLength(0);

    await user.click(screen.getByRole("button", { name: "Kun'yomi" }));
    expect(screen.getByText("きる")).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "Vocab meaning" }));
    expect(screen.getByText("学生")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "I don't know" }));
    expect(container.querySelectorAll('a[href*="guide-"]')).toHaveLength(0);

    await user.click(screen.getByRole("button", { name: "Reset" }));
    expect(screen.getByRole("textbox")).toHaveValue("");
  });

  it("updates SearchQueryPlaygroundDemo selection and builds Lexicon link", async () => {
    const user = userEvent.setup();
    const { container } = await renderDemo(<SearchQueryPlaygroundDemo />);

    expect(await axe(container)).toHaveNoViolations();
    await user.click(screen.getByRole("button", { name: /Phono-semantic kanji/i }));
    const openLink = await screen.findByRole("link", { name: "Open in Lexicon" });
    expect(openLink.getAttribute("href")).toContain("/lexicon");
    expect(openLink.getAttribute("href")).toContain("type%3Aphono_semantic");
  });
});
