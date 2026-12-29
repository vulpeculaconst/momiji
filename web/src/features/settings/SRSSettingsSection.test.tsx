import "@testing-library/jest-dom/vitest";
import type { SRSSettingsDTO } from "@momiji/core/api";
import { createI18nInstance, type LocaleCode } from "@momiji/core/i18n";
import { ApiClientProvider } from "@momiji/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { HttpResponse, http } from "msw";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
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

async function renderSettingsSection(locale: LocaleCode = "en") {
  const i18n = await createI18nInstance({ lng: locale, plugins: [initReactI18next] });
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });

  return render(
    <I18nextProvider i18n={i18n}>
      <QueryClientProvider client={queryClient}>
        <ApiClientProvider client={apiClient}>
          <MemoryRouter>
            <ToastProvider>
              <SRSSettingsSection />
            </ToastProvider>
          </MemoryRouter>
        </ApiClientProvider>
      </QueryClientProvider>
    </I18nextProvider>,
  );
}

describe("SRSSettingsSection", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("loads FSRS settings with percentage retention, links to the SRS guide, saves edited values via PATCH, and passes axe", async () => {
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
      await screen.findByRole("heading", { name: "Spaced repetition & scheduling" }),
    ).toBeInTheDocument();
    expect(
      screen.getByRole("link", { name: "How spaced repetition & these settings work" }),
    ).toHaveAttribute("href", "/guides/srs-and-scheduling");
    const retentionInput = screen.getByLabelText("Target recall (%)");
    expect(retentionInput).toHaveValue(90);

    const saveBtn = screen.getByRole("button", { name: "Save SRS settings" });
    expect(saveBtn).toBeDisabled();
    expect(await axe(container)).toHaveNoViolations();

    fireEvent.change(screen.getByLabelText("New cards per lesson"), {
      target: { value: "14" },
    });
    fireEvent.change(retentionInput, { target: { value: "85" } });
    fireEvent.change(screen.getByLabelText("Wait time for prerequisites (days)"), {
      target: { value: "2,5" },
    });
    fireEvent.click(screen.getByLabelText("Always show all 4 rating buttons after answering"));
    expect(saveBtn).toBeEnabled();
    fireEvent.click(saveBtn);

    await waitFor(() => {
      expect(patchedBody).toMatchObject({
        defaultLessonFacetBudget: 14,
        desiredRetention: 0.85,
        prereqThresholdDays: 2.5,
        showGradeTuning: true,
      });
    });
  });

  it("formats prerequisite threshold with a comma in German and rejects invalid decimal input", async () => {
    let patchCalled = false;
    server.use(
      http.get("*/api/v1/me/settings/srs", () =>
        HttpResponse.json({ ...settingsFixture, prereqThresholdDays: 2.5 }),
      ),
      http.patch("*/api/v1/me/settings/srs", () => {
        patchCalled = true;
        return HttpResponse.json(settingsFixture);
      }),
    );

    await renderSettingsSection("de");

    const prereqInput = await screen.findByLabelText("Wartezeit für Voraussetzungen (Tage)");
    expect(prereqInput).toHaveValue("2,5");

    fireEvent.change(prereqInput, { target: { value: "abc" } });
    fireEvent.click(screen.getByRole("button", { name: "Einstellungen speichern" }));

    expect(
      await screen.findByText("Gib eine gültige Zahl zwischen 0 und 3650 ein."),
    ).toBeInTheDocument();
    expect(patchCalled).toBe(false);
  });

  it("supports searching the Timezone combobox, syncing device timezone, and rejecting invalid timezones", async () => {
    const origResolved = Intl.DateTimeFormat.prototype.resolvedOptions;
    vi.spyOn(Intl.DateTimeFormat.prototype, "resolvedOptions").mockImplementation(function (
      this: Intl.DateTimeFormat,
    ) {
      return {
        ...origResolved.call(this),
        timeZone: "Europe/Berlin",
      };
    });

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

    await renderSettingsSection("en");

    const tzInput = await screen.findByRole("combobox", { name: "Timezone" });
    expect(tzInput).toHaveValue("UTC");

    // One-click device timezone sync button appears when device differs from saved value.
    fireEvent.click(screen.getByRole("button", { name: "Use device timezone (Europe/Berlin)" }));
    expect(tzInput).toHaveValue("Europe/Berlin");

    // Search & pick Asia/Tokyo from Combobox.
    fireEvent.focus(tzInput);
    fireEvent.change(tzInput, { target: { value: "tokyo" } });
    fireEvent.click(await screen.findByRole("option", { name: "Asia/Tokyo" }));
    expect(tzInput).toHaveValue("Asia/Tokyo");

    fireEvent.click(screen.getByRole("button", { name: "Save SRS settings" }));
    await waitFor(() => {
      expect(patchedBody).toMatchObject({ timezone: "Asia/Tokyo" });
    });

    // Reject invalid manual input inline without PATCHing.
    patchedBody = null;
    fireEvent.change(tzInput, { target: { value: "Mars/Olympus" } });
    fireEvent.click(screen.getByRole("button", { name: "Save SRS settings" }));
    expect(
      await screen.findByText("Choose a valid timezone (e.g. Europe/Berlin or UTC)."),
    ).toBeInTheDocument();
    expect(patchedBody).toBeNull();
  });
});
