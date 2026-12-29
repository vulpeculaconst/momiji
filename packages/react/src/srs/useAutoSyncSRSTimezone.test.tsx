import type { MomijiApiClient, SRSSettingsDTO } from "@momiji/core/api";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { renderHook, waitFor } from "@testing-library/react";
import type { ReactNode } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ApiClientProvider } from "../api/ApiClientProvider.js";
import { useAutoSyncSRSTimezone } from "./useAutoSyncSRSTimezone.js";

function makeSettings(overrides: Partial<SRSSettingsDTO> = {}): SRSSettingsDTO {
  return {
    fsrsVersion: 6,
    fsrsWeights: Array.from({ length: 21 }, () => 0.1),
    weightsOptimizedAt: null,
    desiredRetention: 0.9,
    maxIntervalDays: 36500,
    enableFuzz: true,
    learningStepMinutes: 15,
    defaultLessonFacetBudget: 10,
    prereqThresholdDays: 0,
    enabledCardTypes: ["kanji_meaning"],
    burySiblings: false,
    showGradeTuning: false,
    flipFourButtons: false,
    rolloverHour: 4,
    timezone: "UTC",
    createdAt: null,
    updatedAt: null,
    isDefault: true,
    ...overrides,
  };
}

function makeWrapper(queryClient: QueryClient, apiClient: MomijiApiClient) {
  return ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={queryClient}>
      <ApiClientProvider client={apiClient}>{children}</ApiClientProvider>
    </QueryClientProvider>
  );
}

function mockResolvedTimezone(timeZone: string) {
  const orig = Intl.DateTimeFormat.prototype.resolvedOptions;
  vi.spyOn(Intl.DateTimeFormat.prototype, "resolvedOptions").mockImplementation(function (
    this: Intl.DateTimeFormat,
  ) {
    return {
      ...orig.call(this),
      timeZone,
    };
  });
}

describe("useAutoSyncSRSTimezone", () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("PATCHes detected non-UTC timezone once for untouched default settings", async () => {
    mockResolvedTimezone("Asia/Tokyo");
    const getSettings = vi.fn().mockResolvedValue(makeSettings());
    const updateSettings = vi
      .fn()
      .mockResolvedValue(makeSettings({ timezone: "Asia/Tokyo", isDefault: false }));
    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
    });
    const apiClient = { srs: { getSettings, updateSettings } } as unknown as MomijiApiClient;

    renderHook(() => useAutoSyncSRSTimezone("usr_1", true), {
      wrapper: makeWrapper(queryClient, apiClient),
    });

    await waitFor(() => {
      expect(updateSettings).toHaveBeenCalledTimes(1);
      expect(updateSettings).toHaveBeenCalledWith({ timezone: "Asia/Tokyo" });
    });
  });

  it("does not PATCH when settings were already saved or when device timezone is UTC", async () => {
    mockResolvedTimezone("Europe/Berlin");
    const savedGet = vi.fn().mockResolvedValue(makeSettings({ isDefault: false, timezone: "UTC" }));
    const savedUpdate = vi.fn();
    const firstClient = new QueryClient({
      defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
    });

    const first = renderHook(() => useAutoSyncSRSTimezone("usr_2", true), {
      wrapper: makeWrapper(firstClient, {
        srs: { getSettings: savedGet, updateSettings: savedUpdate },
      } as unknown as MomijiApiClient),
    });
    await waitFor(() => {
      expect(savedGet).toHaveBeenCalledTimes(1);
    });
    expect(savedUpdate).not.toHaveBeenCalled();
    first.unmount();

    vi.restoreAllMocks();
    mockResolvedTimezone("UTC");
    const utcGet = vi.fn().mockResolvedValue(makeSettings({ isDefault: true, timezone: "UTC" }));
    const utcUpdate = vi.fn();
    const secondClient = new QueryClient({
      defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
    });

    renderHook(() => useAutoSyncSRSTimezone("usr_3", true), {
      wrapper: makeWrapper(secondClient, {
        srs: { getSettings: utcGet, updateSettings: utcUpdate },
      } as unknown as MomijiApiClient),
    });
    await waitFor(() => {
      expect(utcGet).toHaveBeenCalledTimes(1);
    });
    expect(utcUpdate).not.toHaveBeenCalled();
  });
});
