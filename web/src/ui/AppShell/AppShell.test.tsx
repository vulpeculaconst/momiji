import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter } from "react-router";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { AppShell } from "./AppShell";

vi.mock("virtual:pwa-register/react", () => ({
  useRegisterSW: () => ({
    needRefresh: [false, vi.fn()],
    offlineReady: [false, vi.fn()],
    updateServiceWorker: vi.fn(async () => {}),
  }),
}));

describe("AppShell", () => {
  beforeEach(() => {
    Object.defineProperty(window, "matchMedia", {
      writable: true,
      value: vi.fn().mockImplementation((query: string) => ({
        matches: false,
        media: query,
        addEventListener: vi.fn(),
        removeEventListener: vi.fn(),
      })),
    });
  });

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("renders text-only desktop nav, avatar-only trigger, clean popover, and 5-item mobile nav", async () => {
    const onLogout = vi.fn();
    const onOpenSpotlight = vi.fn();
    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });

    const { container } = render(
      <I18nextProvider i18n={i18n}>
        <MemoryRouter initialEntries={["/decks"]}>
          <AppShell
            account={{
              username: "hana",
              displayName: "Hana Sato",
              canManageUsers: true,
              canManageInvites: true,
            }}
            onOpenSpotlight={onOpenSpotlight}
            spotlightShortcutHint="Ctrl+K"
            onLogout={onLogout}
          >
            <p>Body</p>
          </AppShell>
        </MemoryRouter>
      </I18nextProvider>,
    );

    const primaryNav = screen.getByRole("navigation", { name: "Primary navigation" });
    const desktopLinks = within(primaryNav).getAllByRole("link");
    expect(desktopLinks.map((el) => el.textContent)).toEqual([
      "Home",
      "Lexicon",
      "Decks",
      "Bookmarks",
      "Guides",
    ]);
    expect(primaryNav.querySelector("svg")).toBeNull();
    expect(within(primaryNav).getByRole("link", { name: "Lexicon" })).toHaveAttribute(
      "href",
      "/lexicon",
    );
    expect(within(primaryNav).getByRole("link", { name: "Decks" })).toHaveAttribute(
      "aria-current",
      "page",
    );

    // Avatar-only navbar trigger: disclosure semantics without aria-haspopup="menu".
    const trigger = screen.getByRole("button", { name: "Hana Sato — Account menu" });
    expect(trigger).not.toHaveAttribute("aria-haspopup");
    expect(trigger).toHaveTextContent("HS");
    expect(trigger).not.toHaveTextContent("Hana Sato");

    fireEvent.click(trigger);
    const popover = container.querySelector(".account-popover") as HTMLElement;
    expect(within(popover).getByText("Hana Sato")).toBeInTheDocument();
    expect(within(popover).getByText("@hana")).toBeInTheDocument();
    expect(within(popover).getByRole("link", { name: "Guides" })).toHaveAttribute(
      "href",
      "/guides",
    );
    expect(within(popover).getByRole("link", { name: "Settings" })).toHaveAttribute(
      "href",
      "/settings",
    );
    expect(within(popover).queryByRole("link", { name: /Users/i })).not.toBeInTheDocument();
    expect(within(popover).queryByRole("link", { name: /Invites/i })).not.toBeInTheDocument();

    fireEvent.click(within(popover).getByRole("button", { name: "Sign out" }));
    expect(onLogout).toHaveBeenCalledTimes(1);

    // Mobile bottom nav has 5 destinations with Search centered in DOM order.
    const mobileNav = screen.getByRole("navigation", { name: "Mobile navigation" });
    const mobileListItems = within(mobileNav).getAllByRole("listitem");
    expect(mobileListItems.map((el) => el.textContent)).toEqual([
      "Home",
      "Lexicon",
      "Search",
      "Decks",
      "Bookmarks",
    ]);
    const mobileItems = within(mobileNav).getAllByRole("link");
    expect(mobileItems.map((el) => el.textContent)).toEqual([
      "Home",
      "Lexicon",
      "Decks",
      "Bookmarks",
    ]);
    expect(within(mobileNav).getByRole("link", { name: "Lexicon" })).toHaveAttribute(
      "href",
      "/lexicon",
    );
    const mobileSearch = within(mobileNav).getByRole("button", { name: "Search" });
    expect(mobileSearch).toBeInTheDocument();
    expect(mobileSearch).toHaveClass("mobile-nav-search");
    expect(mobileNav.querySelectorAll("svg")).toHaveLength(5);

    fireEvent.click(mobileSearch);
    expect(onOpenSpotlight).toHaveBeenCalledTimes(1);
  });

  it("renders subtle footer version metadata from buildInfo prop", async () => {
    const i18n = await createI18nInstance({
      lng: "en",
      plugins: [initReactI18next],
    });

    render(
      <I18nextProvider i18n={i18n}>
        <MemoryRouter>
          <AppShell
            buildInfo={{
              version: "0.1.0-alpha.0",
              commit: "39b84b1abcdef",
              buildDate: "2026-12-13T01:00:00Z",
            }}
          >
            <p>Content</p>
          </AppShell>
        </MemoryRouter>
      </I18nextProvider>,
    );

    const visibleVersion = screen.getByText("v0.1.0-alpha.0");
    expect(visibleVersion).toHaveAttribute("aria-hidden", "true");
    expect(visibleVersion.parentElement).toHaveAttribute(
      "title",
      "v0.1.0-alpha.0 (39b84b1, 2026-12-13T01:00:00Z)",
    );
    expect(screen.getByText("Version 0.1.0-alpha.0")).toHaveClass("visually-hidden");
  });

  it("provides accessible account popover menu attributes and closes fallback menu on Escape and outside click", async () => {
    const i18n = await createI18nInstance({
      lng: "en",
      plugins: [initReactI18next],
    });

    render(
      <I18nextProvider i18n={i18n}>
        <MemoryRouter>
          <AppShell
            account={{
              username: "akari",
              displayName: "Akari",
              canManageUsers: true,
              canManageInvites: false,
            }}
            onLogout={() => {}}
          >
            <button type="button">Outside target</button>
          </AppShell>
        </MemoryRouter>
      </I18nextProvider>,
    );

    const trigger = screen.getByRole("button", { name: "Akari — Account menu" });
    expect(trigger).not.toHaveAttribute("aria-haspopup");
    expect(trigger).toHaveAttribute("aria-expanded", "false");

    // Trigger opens fallback menu in jsdom (where showPopover/togglePopover is absent).
    fireEvent.click(trigger);
    expect(trigger).toHaveAttribute("aria-expanded", "true");

    fireEvent.keyDown(window, { key: "Escape" });
    expect(trigger).toHaveAttribute("aria-expanded", "false");

    fireEvent.click(trigger);
    expect(trigger).toHaveAttribute("aria-expanded", "true");

    const outside = screen.getByRole("button", { name: "Outside target" });
    fireEvent.pointerDown(outside);
    expect(trigger).toHaveAttribute("aria-expanded", "false");
  });

  it("renders sign-in links in header and mobile nav when signed out and showSignInLink is true", async () => {
    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });

    render(
      <I18nextProvider i18n={i18n}>
        <MemoryRouter initialEntries={["/login"]}>
          <AppShell showSignInLink>
            <p>Login body</p>
          </AppShell>
        </MemoryRouter>
      </I18nextProvider>,
    );

    const signInLinks = screen.getAllByRole("link", { name: "Sign in" });
    expect(signInLinks).toHaveLength(2);
    for (const link of signInLinks) {
      expect(link).toHaveAttribute("href", "/login");
    }
    const mobileNav = screen.getByRole("navigation", { name: "Mobile navigation" });
    expect(within(mobileNav).getByRole("link", { name: "Sign in" })).toHaveAttribute(
      "aria-current",
      "page",
    );
  });

  it("marks Lexicon nav active across /lexicon, ?kind=kanji, and detail routes", async () => {
    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });

    for (const entry of ["/lexicon", "/lexicon?kind=kanji", "/lexicon/kanji/k_hibiki"]) {
      render(
        <I18nextProvider i18n={i18n}>
          <MemoryRouter initialEntries={[entry]}>
            <AppShell>
              <p>Lexicon body</p>
            </AppShell>
          </MemoryRouter>
        </I18nextProvider>,
      );

      const primaryNav = screen.getByRole("navigation", { name: "Primary navigation" });
      const mobileNav = screen.getByRole("navigation", { name: "Mobile navigation" });
      expect(within(primaryNav).getByRole("link", { name: "Lexicon" })).toHaveAttribute(
        "aria-current",
        "page",
      );
      expect(within(mobileNav).getByRole("link", { name: "Lexicon" })).toHaveAttribute(
        "aria-current",
        "page",
      );
      cleanup();
    }
  });

  it("collapses locale switcher and theme toggle into header preferences popover on compact viewports", async () => {
    Object.defineProperty(window, "matchMedia", {
      writable: true,
      value: vi.fn().mockImplementation((query: string) => ({
        matches: query === "(max-width: 36rem)",
        media: query,
        addEventListener: vi.fn(),
        removeEventListener: vi.fn(),
      })),
    });

    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    const { container } = render(
      <I18nextProvider i18n={i18n}>
        <MemoryRouter>
          <AppShell>
            <p>Compact header body</p>
          </AppShell>
        </MemoryRouter>
      </I18nextProvider>,
    );

    const prefsTrigger = screen.getByRole("button", { name: "Display and language" });
    expect(prefsTrigger).toHaveAttribute("aria-expanded", "false");
    expect(container.querySelectorAll(".locale-switcher")).toHaveLength(1);
    expect(container.querySelectorAll(".theme-toggle")).toHaveLength(1);

    fireEvent.click(prefsTrigger);
    expect(prefsTrigger).toHaveAttribute("aria-expanded", "true");

    const popover = container.querySelector(".header-prefs-popover") as HTMLElement;
    expect(within(popover).getByText("Language")).toBeInTheDocument();
    expect(within(popover).getByText("Theme")).toBeInTheDocument();

    const deButton = within(popover).getByRole("button", { name: "DE (Deutsch)" });
    fireEvent.click(deButton);
    expect(deButton).toHaveAttribute("aria-current", "true");
  });

  it("centers Search in 3-item mobile nav", async () => {
    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });

    render(
      <I18nextProvider i18n={i18n}>
        <MemoryRouter initialEntries={["/"]}>
          <AppShell showLexiconNav onOpenSpotlight={vi.fn()} showSignInLink={false}>
            <p>Public without sign-in link</p>
          </AppShell>
        </MemoryRouter>
      </I18nextProvider>,
    );

    const threeItemNav = screen.getByRole("navigation", { name: "Mobile navigation" });
    expect(
      within(threeItemNav)
        .getAllByRole("listitem")
        .map((el) => el.textContent),
    ).toEqual(["Home", "Search", "Lexicon"]);
  });

  it("orders 4-item signed-out mobile nav cleanly", async () => {
    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });

    render(
      <I18nextProvider i18n={i18n}>
        <MemoryRouter initialEntries={["/lexicon"]}>
          <AppShell showLexiconNav onOpenSpotlight={vi.fn()} showSignInLink>
            <p>Public with sign-in link</p>
          </AppShell>
        </MemoryRouter>
      </I18nextProvider>,
    );

    const fourItemNav = screen.getByRole("navigation", { name: "Mobile navigation" });
    expect(
      within(fourItemNav)
        .getAllByRole("listitem")
        .map((el) => el.textContent),
    ).toEqual(["Home", "Lexicon", "Search", "Sign in"]);
  });

  it("renders sign-in-only mobile nav when only sign-in link is available", async () => {
    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });

    render(
      <I18nextProvider i18n={i18n}>
        <MemoryRouter initialEntries={["/login"]}>
          <AppShell showLexiconNav={false} showSignInLink>
            <p>Private login body</p>
          </AppShell>
        </MemoryRouter>
      </I18nextProvider>,
    );

    const signInOnlyNav = screen.getByRole("navigation", { name: "Mobile navigation" });
    expect(
      within(signInOnlyNav)
        .getAllByRole("listitem")
        .map((el) => el.textContent),
    ).toEqual(["Sign in"]);
    expect(within(signInOnlyNav).getByRole("link", { name: "Sign in" })).toHaveAttribute(
      "aria-current",
      "page",
    );
  });

  it("renders search-only mobile nav when only spotlight is available", async () => {
    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });

    render(
      <I18nextProvider i18n={i18n}>
        <MemoryRouter initialEntries={["/"]}>
          <AppShell showLexiconNav={false} onOpenSpotlight={vi.fn()} showSignInLink={false}>
            <p>Search only body</p>
          </AppShell>
        </MemoryRouter>
      </I18nextProvider>,
    );

    const searchOnlyNav = screen.getByRole("navigation", { name: "Mobile navigation" });
    expect(
      within(searchOnlyNav)
        .getAllByRole("listitem")
        .map((el) => el.textContent),
    ).toEqual(["Search"]);
  });

  it("marks Bookmarks active in primary and mobile nav on /bookmarks", async () => {
    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });

    render(
      <I18nextProvider i18n={i18n}>
        <MemoryRouter initialEntries={["/bookmarks"]}>
          <AppShell account={{ username: "hana" }} onOpenSpotlight={vi.fn()}>
            <p>Bookmarks body</p>
          </AppShell>
        </MemoryRouter>
      </I18nextProvider>,
    );

    const primaryNav = screen.getByRole("navigation", { name: "Primary navigation" });
    const mobileNav = screen.getByRole("navigation", { name: "Mobile navigation" });
    expect(within(primaryNav).getByRole("link", { name: "Bookmarks" })).toHaveAttribute(
      "aria-current",
      "page",
    );
    expect(within(mobileNav).getByRole("link", { name: "Bookmarks" })).toHaveAttribute(
      "aria-current",
      "page",
    );
  });

  it("omits mobile bottom navigation when no mobile nav items exist", async () => {
    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });

    render(
      <I18nextProvider i18n={i18n}>
        <MemoryRouter initialEntries={["/setup"]}>
          <AppShell showLexiconNav={false} showSignInLink={false}>
            <p>Setup body</p>
          </AppShell>
        </MemoryRouter>
      </I18nextProvider>,
    );

    expect(screen.queryByRole("navigation", { name: "Mobile navigation" })).not.toBeInTheDocument();
  });

  it("passes vitest-axe for signed-in (closed and open account popover) and signed-out states", async () => {
    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    const { container, rerender } = render(
      <I18nextProvider i18n={i18n}>
        <MemoryRouter initialEntries={["/decks"]}>
          <AppShell
            account={{
              username: "hana",
              displayName: "Hana Sato",
              canManageUsers: true,
              canManageInvites: true,
            }}
            onOpenSpotlight={vi.fn()}
            onLogout={vi.fn()}
          >
            <h1>Decks</h1>
            <p>Body</p>
          </AppShell>
        </MemoryRouter>
      </I18nextProvider>,
    );

    expect(await axe(container)).toHaveNoViolations();

    fireEvent.click(screen.getByRole("button", { name: "Hana Sato — Account menu" }));
    expect(await axe(container)).toHaveNoViolations();

    rerender(
      <I18nextProvider i18n={i18n}>
        <MemoryRouter initialEntries={["/login"]}>
          <AppShell showSignInLink>
            <h1>Sign in</h1>
            <p>Login body</p>
          </AppShell>
        </MemoryRouter>
      </I18nextProvider>,
    );

    expect(await axe(container)).toHaveNoViolations();
  });
});
