import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { PwaStatus } from "./PwaStatus";

let mockNeedRefresh = false;
const mockUpdateServiceWorker = vi.fn(async () => {});
let mockRegistration: ServiceWorkerRegistration | undefined;

vi.mock("virtual:pwa-register/react", () => ({
  useRegisterSW: (options?: {
    onRegisteredSW?: (swUrl: string, registration: ServiceWorkerRegistration | undefined) => void;
  }) => {
    options?.onRegisteredSW?.("/sw.js", mockRegistration);
    return {
      needRefresh: [mockNeedRefresh, vi.fn()],
      offlineReady: [false, vi.fn()],
      updateServiceWorker: mockUpdateServiceWorker,
    };
  },
}));

describe("PwaStatus", () => {
  beforeEach(() => {
    mockNeedRefresh = false;
    mockRegistration = undefined;
    mockUpdateServiceWorker.mockClear();
  });

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("tracks offline/online status, throttles SW update checks on visibilitychange, and triggers updateServiceWorker", async () => {
    const updateSpy = vi.fn(async () => {});
    mockRegistration = { update: updateSpy } as unknown as ServiceWorkerRegistration;

    Object.defineProperty(navigator, "onLine", { configurable: true, value: true });
    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    const { container, rerender } = render(
      <I18nextProvider i18n={i18n}>
        <PwaStatus />
      </I18nextProvider>,
    );
    expect(container).toBeEmptyDOMElement();

    // Going offline shows status badge.
    act(() => {
      window.dispatchEvent(new Event("offline"));
    });
    expect(screen.getByRole("status")).toHaveTextContent("Offline");

    // Going online hides badge and forces SW update check.
    act(() => {
      window.dispatchEvent(new Event("online"));
    });
    expect(screen.queryByRole("status")).not.toBeInTheDocument();
    expect(updateSpy).toHaveBeenCalledTimes(1);

    // Immediate visibilitychange is throttled (< 15 min).
    Object.defineProperty(document, "visibilityState", {
      configurable: true,
      value: "visible",
    });
    act(() => {
      document.dispatchEvent(new Event("visibilitychange"));
    });
    expect(updateSpy).toHaveBeenCalledTimes(1);

    // needRefresh renders update button and invokes updateServiceWorker(true).
    mockNeedRefresh = true;
    rerender(
      <I18nextProvider i18n={i18n}>
        <PwaStatus />
      </I18nextProvider>,
    );

    const updateBtn = screen.getByRole("button", { name: /Reload/i });
    fireEvent.click(updateBtn);
    expect(mockUpdateServiceWorker).toHaveBeenCalledWith(true);
  });

  it("passes vitest-axe in offline and update-available states", async () => {
    Object.defineProperty(navigator, "onLine", { configurable: true, value: false });
    mockNeedRefresh = true;
    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    const { container } = render(
      <I18nextProvider i18n={i18n}>
        <PwaStatus />
      </I18nextProvider>,
    );

    expect(screen.getByRole("status")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /Reload/i })).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
  });
});
