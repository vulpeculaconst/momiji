import "@testing-library/jest-dom/vitest";
import type { SRSSettingsDTO } from "@momiji/core/api";
import { createI18nInstance } from "@momiji/core/i18n";
import { ApiClientProvider } from "@momiji/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { HttpResponse, http } from "msw";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, describe, expect, it } from "vitest";
import { axe } from "vitest-axe";
import { setupMswServer } from "../../__tests__/mswServer";
import { apiClient } from "../../lib/api";
import { ToastProvider } from "../../ui";
import { SRSSettingsSection } from "./SRSSettingsSection";

const server = setupMswServer();

const settingsFixture: SRSSettingsDTO = {
  fsrsVersion: 6,
  fsrsWeights: Array.from({ length: 21 }, () => 0.1),
  weightsOptimizedAt: null,
  desiredRetention: 0.9,
  maxIntervalDays: 36500,
  enableFuzz: true,
  learningStepMinutes: 10,
  defaultLessonFacetBudget: 10,
  prereqThresholdDays: 3,
  enabledCardTypes: ["radical_naming", "kanji_meaning", "kanji_reading"],
  burySiblings: true,
  showGradeTuning: false,
  flipFourButtons: false,
  rolloverHour: 4,
  timezone: "UTC",
  createdAt: null,
  updatedAt: null,
  isDefault: true,
};

async function renderSettingsSection() {
  const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });

  return render(
    <I18nextProvider i18n={i18n}>
      <QueryClientProvider client={queryClient}>
        <ApiClientProvider client={apiClient}>
          <ToastProvider>
            <SRSSettingsSection />
          </ToastProvider>
        </ApiClientProvider>
      </QueryClientProvider>
    </I18nextProvider>,
  );
}

describe("SRSSettingsSection", () => {
  afterEach(() => {
    cleanup();
  });

  it("loads FSRS settings, saves edited values via PATCH, and passes axe", async () => {
    let patchedBody: Record<string, unknown> | null = null;
    server.use(
      http.get("*/api/v1/me/settings/srs", () => HttpResponse.json(settingsFixture)),
      http.patch("*/api/v1/me/settings/srs", async ({ request }) => {
        patchedBody = (await request.json()) as Record<string, unknown>;
        return HttpResponse.json({
          ...settingsFixture,
          ...patchedBody,
          isDefault: false,
        });
      }),
    );

    const { container } = await renderSettingsSection();

    expect(
      await screen.findByRole("heading", { name: "Spaced repetition (FSRS-6)" }),
    ).toBeInTheDocument();
    const saveBtn = screen.getByRole("button", { name: "Save SRS settings" });
    expect(saveBtn).toBeDisabled();
    expect(await axe(container)).toHaveNoViolations();

    fireEvent.change(screen.getByLabelText("Default lesson batch size"), {
      target: { value: "14" },
    });
    fireEvent.click(screen.getByLabelText("Always show rating buttons in review"));
    expect(saveBtn).toBeEnabled();
    fireEvent.click(saveBtn);

    await waitFor(() => {
      expect(patchedBody).toMatchObject({
        defaultLessonFacetBudget: 14,
        showGradeTuning: true,
      });
    });
  });
});
