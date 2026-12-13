import "@testing-library/jest-dom/vitest";
import { extractAvatarInitials, resolveAvatarTone } from "@momiji/core/auth";
import { createI18nInstance } from "@momiji/core/i18n";
import { act, cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { type ReactElement, useState } from "react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter } from "react-router";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  AppShell,
  BookmarkButton,
  BookmarkShubunBadge,
  ConfirmDialog,
  FormattedTime,
  ModalDialog,
  Popover,
  ReorderControls,
  TokenChipInput,
  UserAvatar,
  usePopoverClose,
} from "../index";

function mockMatchMedia(reducedMotion: boolean) {
  Object.defineProperty(window, "matchMedia", {
    writable: true,
    value: vi.fn().mockImplementation((query: string) => ({
      matches: query.includes("prefers-reduced-motion") ? reducedMotion : false,
      media: query,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
    })),
  });
}

async function renderWithI18n(ui: ReactElement, lng: "en" | "de" = "en") {
  const i18n = await createI18nInstance({
    lng,
    plugins: [initReactI18next],
  });
  return render(<I18nextProvider i18n={i18n}>{ui}</I18nextProvider>);
}

function ModalDialogHarness() {
  const [open, setOpen] = useState(false);
  const [busy, setBusy] = useState(false);
  return (
    <>
      <button type="button" onClick={() => setOpen(true)}>
        Open modal
      </button>
      <button type="button" onClick={() => setBusy((prev) => !prev)}>
        Toggle busy
      </button>
      <ModalDialog
        open={open}
        title="Add to collection"
        description="Choose a target deck."
        busy={busy}
        onClose={() => setOpen(false)}
        footer={<span>Footer slot</span>}
      >
        <button type="button">Inside action</button>
      </ModalDialog>
    </>
  );
}

function TokenChipInputHarness() {
  const [tokens, setTokens] = useState<string[]>(["sakura"]);
  return (
    <TokenChipInput
      label="Tags"
      tokens={tokens}
      onChange={setTokens}
      commitOnComma
      maxTokens={3}
      maxLength={12}
      suggestions={["sakura", "spring", "week-4"]}
      suggestionsLabel="Existing tags"
    />
  );
}

function BookmarkToggleHarness({ initial = false }: { initial?: boolean }) {
  const [bookmarked, setBookmarked] = useState(initial);
  return <BookmarkButton bookmarked={bookmarked} onToggle={() => setBookmarked((prev) => !prev)} />;
}

function PopoverCloseButton() {
  const close = usePopoverClose();
  return (
    <button type="button" onClick={close}>
      Close via context
    </button>
  );
}

function ControlledPopoverHarness({ onOpenChange }: { onOpenChange?: (open: boolean) => void }) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <button type="button" onClick={() => setOpen((prev) => !prev)}>
        External toggle
      </button>
      <Popover
        open={open}
        onOpenChange={(next) => {
          setOpen(next);
          onOpenChange?.(next);
        }}
        ariaLabel="Controlled panel"
        renderTrigger={(triggerProps) => (
          <button type="button" {...triggerProps}>
            Controlled trigger
          </button>
        )}
      >
        <span>Controlled body</span>
      </Popover>
    </>
  );
}

describe("Wave 3 UI Primitives", () => {
  beforeEach(() => {
    mockMatchMedia(false);
  });

  afterEach(() => {
    cleanup();
    vi.useRealTimers();
    vi.restoreAllMocks();
  });

  describe("ModalDialog & ConfirmDialog", () => {
    it("opens native dialog, restores focus on close, and respects busy backdrop/Escape guards", async () => {
      await renderWithI18n(<ModalDialogHarness />);
      const trigger = screen.getByRole("button", { name: "Open modal" });
      trigger.focus();
      fireEvent.click(trigger);

      const dialog = screen.getByRole("dialog", { name: "Add to collection" });
      expect(dialog).toHaveAttribute("open");
      expect(dialog).toHaveAttribute("aria-modal", "true");
      expect(screen.getByText("Choose a target deck.")).toBeInTheDocument();
      expect(screen.getByText("Footer slot")).toBeInTheDocument();

      // IME Escape does not close dialog.
      fireEvent.keyDown(dialog, { key: "Escape", isComposing: true });
      expect(dialog).toHaveAttribute("open");

      // Normal Escape closes dialog and restores focus.
      fireEvent.keyDown(dialog, { key: "Escape" });
      expect(dialog).not.toHaveAttribute("open");
      expect(document.activeElement).toBe(trigger);

      // Reopen and verify busy blocks Escape, close button, and backdrop pointer clicks.
      fireEvent.click(trigger);
      fireEvent.click(screen.getByRole("button", { name: "Toggle busy" }));
      expect(dialog).toHaveAttribute("aria-busy", "true");
      expect(within(dialog).getByRole("button", { name: "Close" })).toBeDisabled();

      fireEvent.keyDown(dialog, { key: "Escape" });
      expect(dialog).toHaveAttribute("open");

      fireEvent.pointerDown(dialog, { clientX: -10, clientY: -10 });
      fireEvent.pointerUp(dialog, { clientX: -10, clientY: -10 });
      expect(dialog).toHaveAttribute("open");

      // Unbusy allows backdrop pointerDown+pointerUp outside dialog to close.
      fireEvent.click(screen.getByRole("button", { name: "Toggle busy" }));
      fireEvent.pointerDown(dialog, { clientX: -10, clientY: -10 });
      fireEvent.pointerUp(dialog, { clientX: -10, clientY: -10 });
      expect(dialog).not.toHaveAttribute("open");
    });

    it("renders ConfirmDialog default and danger variants with busy guards", async () => {
      const onConfirm = vi.fn();
      const onCancel = vi.fn();
      const { rerender } = await renderWithI18n(
        <ConfirmDialog
          open
          title="Delete collection?"
          description="This cannot be undone."
          confirmLabel="Delete"
          cancelLabel="Cancel"
          variant="danger"
          onConfirm={onConfirm}
          onCancel={onCancel}
        />,
      );

      const confirmBtn = screen.getByRole("button", { name: "Delete" });
      expect(confirmBtn).toHaveClass("btn-danger");
      fireEvent.click(confirmBtn);
      expect(onConfirm).toHaveBeenCalledTimes(1);

      const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
      rerender(
        <I18nextProvider i18n={i18n}>
          <ConfirmDialog
            open
            title="Save changes?"
            confirmLabel="Confirm"
            cancelLabel="Cancel"
            variant="default"
            busy
            onConfirm={onConfirm}
            onCancel={onCancel}
          />
        </I18nextProvider>,
      );

      const busyConfirm = screen.getByRole("button", { name: "Confirm" });
      expect(busyConfirm).toHaveClass("btn-primary");
      expect(busyConfirm).toBeDisabled();
      expect(busyConfirm).toHaveAttribute("aria-busy", "true");
      expect(screen.getByRole("button", { name: "Cancel" })).toBeDisabled();
    });
  });

  describe("TokenChipInput", () => {
    it("commits via Enter/comma, guards IME, removes via Backspace/close, enforces caps, and supports suggestions", async () => {
      await renderWithI18n(<TokenChipInputHarness />);
      const input = screen.getByLabelText("Tags");

      // IME composition Enter is ignored.
      fireEvent.change(input, { target: { value: "さくら" } });
      fireEvent.keyDown(input, { key: "Enter", isComposing: true });
      expect(screen.queryByRole("button", { name: "Remove tag さくら" })).not.toBeInTheDocument();

      // Normal Enter commits token.
      fireEvent.keyDown(input, { key: "Enter" });
      expect(screen.getByRole("button", { name: "Remove tag さくら" })).toBeInTheDocument();
      expect(input).toHaveValue("");

      // Duplicate validation feedback.
      fireEvent.change(input, { target: { value: "SAKURA" } });
      fireEvent.keyDown(input, { key: "Enter" });
      expect(screen.getByRole("alert")).toHaveTextContent("Already added.");
      expect(input).toHaveAttribute("aria-invalid", "true");

      // Max length validation feedback.
      fireEvent.change(input, { target: { value: "too-long-tag-value" } });
      fireEvent.keyDown(input, { key: "Enter" });
      expect(screen.getByRole("alert")).toHaveTextContent("Must be 12 characters or fewer.");

      // Comma commit adds 3rd token and hides used suggestion.
      fireEvent.change(input, { target: { value: "spring," } });
      expect(screen.getByRole("button", { name: "Remove tag spring" })).toBeInTheDocument();
      expect(screen.queryByRole("button", { name: "spring" })).not.toBeInTheDocument();

      // Max tokens enforced on suggestion click when at limit (3).
      const week4Btn = screen.getByRole("button", { name: "week-4" });
      expect(week4Btn).toBeDisabled();

      // Backspace on empty input removes last token ("spring").
      fireEvent.keyDown(input, { key: "Backspace" });
      expect(screen.queryByRole("button", { name: "Remove tag spring" })).not.toBeInTheDocument();

      // Clicking chip remove button removes "sakura".
      fireEvent.click(screen.getByRole("button", { name: "Remove tag sakura" }));
      expect(screen.queryByRole("button", { name: "Remove tag sakura" })).not.toBeInTheDocument();

      // Clicking remaining suggestion adds it.
      fireEvent.click(screen.getByRole("button", { name: "week-4" }));
      expect(screen.getByRole("button", { name: "Remove tag week-4" })).toBeInTheDocument();
    });
  });

  describe("BookmarkButton & BookmarkShubunBadge", () => {
    it("animates Hanko stamp + 5 falling Momiji petals only on false -> true transition and unmounts petals", async () => {
      vi.useFakeTimers();

      const { container } = await renderWithI18n(<BookmarkToggleHarness initial={false} />);
      const btn = screen.getByRole("button", { name: "Bookmark" });
      expect(btn).toHaveAttribute("aria-pressed", "false");
      expect(container.querySelector(".hanko-stamped-anim")).toBeNull();
      expect(container.querySelector(".hanko-petal-burst")).toBeNull();

      // Toggle false -> true triggers stamp animation and 5 Momiji petals.
      fireEvent.click(btn);
      expect(btn).toHaveAttribute("aria-pressed", "true");
      expect(btn).toHaveTextContent("Bookmarked");
      expect(container.querySelector(".hanko-stamped-anim")).not.toBeNull();
      const burst = container.querySelector(".hanko-petal-burst");
      expect(burst).not.toBeNull();
      expect(burst).toHaveAttribute("aria-hidden", "true");
      expect(container.querySelectorAll(".hanko-petal")).toHaveLength(5);
      for (let i = 1; i <= 5; i++) {
        expect(container.querySelector(`.hanko-petal-${i}`)).not.toBeNull();
      }
      // Verify zero inline style props anywhere inside BookmarkButton.
      expect(container.querySelector("[style]")).toBeNull();

      // Petals unmount after animation timer completes.
      act(() => {
        vi.advanceTimersByTime(1300);
      });
      expect(container.querySelector(".hanko-petal-burst")).toBeNull();
      expect(container.querySelector(".hanko-stamped-anim")).toBeNull();
    });

    it("never animates on initial mount when already bookmarked and skips petals under prefers-reduced-motion", async () => {
      const first = await renderWithI18n(<BookmarkToggleHarness initial />);
      expect(first.container.querySelector(".hanko-stamped-anim")).toBeNull();
      expect(first.container.querySelector(".hanko-petal-burst")).toBeNull();
      cleanup();

      mockMatchMedia(true);
      const second = await renderWithI18n(<BookmarkToggleHarness initial={false} />);
      fireEvent.click(screen.getByRole("button", { name: "Bookmark" }));
      expect(screen.getByRole("button", { name: "Bookmarked" })).toHaveAttribute(
        "aria-pressed",
        "true",
      );
      expect(second.container.querySelector(".hanko-stamped-anim")).toBeNull();
      expect(second.container.querySelector(".hanko-petal-burst")).toBeNull();
    });

    it("renders BookmarkShubunBadge in img and decorative modes", async () => {
      const { container } = await renderWithI18n(
        <>
          <BookmarkShubunBadge size="sm" />
          <BookmarkShubunBadge size="xs" decorative label="Bookmarked" />
        </>,
      );

      expect(screen.getByRole("img", { name: "Bookmarked" })).toBeInTheDocument();
      const badges = container.querySelectorAll(".bookmark-shubun-badge");
      expect(badges[0]).toHaveAttribute("data-size", "sm");
      expect(badges[1]).toHaveAttribute("data-size", "xs");
      expect(container.querySelector(".visually-hidden")).toHaveTextContent("Bookmarked");
    });
  });

  describe("UserAvatar", () => {
    it("renders deterministic tone, Latin/CJK initials, sizes, and image fallback without inline styles", async () => {
      const expectedTone = resolveAvatarTone("hana");
      const { container } = await renderWithI18n(
        <>
          <UserAvatar username="hana" displayName="Hana Sato" size="sm" />
          <UserAvatar username="hanako" displayName="花子" size="lg" alt="花子 avatar" />
          <UserAvatar
            username="kenji"
            displayName="Kenji Tanaka"
            src="/avatars/kenji.png"
            size="md"
            alt="Kenji Tanaka"
          />
        </>,
      );

      const avatars = container.querySelectorAll(".user-avatar");
      expect(avatars[0]).toHaveAttribute("data-tone", expectedTone);
      expect(avatars[0]).toHaveAttribute("data-size", "sm");
      expect(avatars[0]).toHaveAttribute("aria-hidden", "true");
      expect(avatars[0]).toHaveTextContent(extractAvatarInitials("Hana Sato", "hana"));

      expect(avatars[1]).toHaveAttribute("data-size", "lg");
      expect(screen.getByRole("img", { name: "花子 avatar" })).toHaveTextContent("花");

      const photo = screen.getByRole("img", { name: "Kenji Tanaka" });
      expect(photo).toHaveAttribute("src", "/avatars/kenji.png");
      fireEvent.error(photo);
      expect(screen.getByRole("img", { name: "Kenji Tanaka" })).toHaveTextContent("KT");

      expect(container.querySelector("[style]")).toBeNull();
    });

    it("allows safe relative, blob, and raster data URLs and rejects unsafe schemes", async () => {
      const { container } = await renderWithI18n(
        <>
          <UserAvatar username="rel" displayName="Rel User" src="/avatars/rel.png" alt="Rel User" />
          <UserAvatar
            username="blobuser"
            displayName="Blob User"
            src="blob:https://momiji.test/1234-5678"
            alt="Blob User"
          />
          <UserAvatar
            username="pnguser"
            displayName="Png User"
            src="data:image/png;base64,iVBORw0KGgo="
            alt="Png User"
          />
          <UserAvatar
            username="svguser"
            displayName="Svg User"
            src="data:image/svg+xml;base64,PHN2Zz4="
            alt="Svg User"
          />
          <UserAvatar
            username="jsuser"
            displayName="Js User"
            src="javascript:alert(1)"
            alt="Js User"
          />
          <UserAvatar
            username="extuser"
            displayName="Ext User"
            src="https://evil.example/avatar.png"
            alt="Ext User"
          />
          <UserAvatar
            username="proto"
            displayName="Proto User"
            src="//evil.example/avatar.png"
            alt="Proto User"
          />
        </>,
      );

      const imgs = container.querySelectorAll("img.user-avatar-img");
      expect(imgs).toHaveLength(3);
      expect(imgs[0]).toHaveAttribute("src", "/avatars/rel.png");
      expect(imgs[1]).toHaveAttribute("src", "blob:https://momiji.test/1234-5678");
      expect(imgs[2]).toHaveAttribute("src", "data:image/png;base64,iVBORw0KGgo=");

      expect(screen.getByRole("img", { name: "Svg User" })).toHaveTextContent("SU");
      expect(screen.getByRole("img", { name: "Js User" })).toHaveTextContent("JU");
      expect(screen.getByRole("img", { name: "Ext User" })).toHaveTextContent("EU");
      expect(screen.getByRole("img", { name: "Proto User" })).toHaveTextContent("PU");
    });
  });

  describe("ReorderControls & FormattedTime", () => {
    it("handles up/down boundary disabled states and optional drag handle props", async () => {
      const onMoveUp = vi.fn();
      const onMoveDown = vi.fn();
      const onPointerDown = vi.fn();

      await renderWithI18n(
        <>
          <ReorderControls
            index={0}
            total={3}
            itemLabel="Unit 1"
            onMoveUp={onMoveUp}
            onMoveDown={onMoveDown}
            showDragHandle
            dragHandleProps={{ onPointerDown }}
          />
          <ReorderControls
            index={2}
            total={3}
            itemLabel="Unit 3"
            onMoveUp={onMoveUp}
            onMoveDown={onMoveDown}
          />
        </>,
      );

      expect(screen.getByRole("button", { name: "Move up: Unit 1" })).toBeDisabled();
      const downFirst = screen.getByRole("button", { name: "Move down: Unit 1" });
      expect(downFirst).toBeEnabled();
      fireEvent.click(downFirst);
      expect(onMoveDown).toHaveBeenCalledTimes(1);

      const dragHandle = screen.getByRole("button", { name: "Reorder Unit 1" });
      fireEvent.pointerDown(dragHandle);
      expect(onPointerDown).toHaveBeenCalledTimes(1);

      expect(screen.getByRole("button", { name: "Move down: Unit 3" })).toBeDisabled();
      const upLast = screen.getByRole("button", { name: "Move up: Unit 3" });
      fireEvent.click(upLast);
      expect(onMoveUp).toHaveBeenCalledTimes(1);
    });

    it("formats absolute and relative timestamps in FormattedTime", async () => {
      const iso = "2026-12-13T10:00:00Z";
      const nowMs = Date.parse("2026-12-13T12:00:00Z");
      const { container } = await renderWithI18n(
        <>
          <FormattedTime value={iso} mode="absolute" />
          <FormattedTime value={iso} mode="relative" nowMs={nowMs} />
        </>,
      );

      const times = container.querySelectorAll("time");
      expect(times).toHaveLength(2);
      expect(times[0]).toHaveAttribute("datetime", iso);
      expect(times[1]).toHaveAttribute("datetime", iso);
      expect(times[1]).toHaveAttribute("title");
      expect(times[1]?.textContent).toMatch(/2 hours ago/);
    });
  });

  describe("AppShell Header & Mobile Navigation", () => {
    it("renders text-only desktop nav, avatar-only trigger, clean popover, and 5-item mobile nav", async () => {
      const onLogout = vi.fn();
      const onOpenSpotlight = vi.fn();
      const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });

      const { container } = render(
        <I18nextProvider i18n={i18n}>
          <MemoryRouter initialEntries={["/collections"]}>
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
        "Collections",
        "Bookmarks",
      ]);
      expect(primaryNav.querySelector("svg")).toBeNull();
      expect(within(primaryNav).getByRole("link", { name: "Collections" })).toHaveAttribute(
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
      expect(within(popover).getByRole("link", { name: "Settings" })).toHaveAttribute(
        "href",
        "/settings",
      );
      expect(within(popover).queryByRole("link", { name: /Users/i })).not.toBeInTheDocument();
      expect(within(popover).queryByRole("link", { name: /Invites/i })).not.toBeInTheDocument();

      fireEvent.click(within(popover).getByRole("button", { name: "Sign out" }));
      expect(onLogout).toHaveBeenCalledTimes(1);

      // Mobile bottom nav has 5 destinations with icons.
      const mobileNav = screen.getByRole("navigation", { name: "Mobile navigation" });
      const mobileItems = within(mobileNav).getAllByRole("link");
      expect(mobileItems.map((el) => el.textContent)).toEqual([
        "Home",
        "Lexicon",
        "Collections",
        "Bookmarks",
      ]);
      expect(within(mobileNav).getByRole("button", { name: "Search" })).toBeInTheDocument();
      expect(mobileNav.querySelectorAll("svg")).toHaveLength(5);
    });
  });

  describe("Popover", () => {
    const originalPopoverDescriptor = Object.getOwnPropertyDescriptor(
      HTMLElement.prototype,
      "popover",
    );

    afterEach(() => {
      vi.unstubAllGlobals();
      if (originalPopoverDescriptor) {
        Object.defineProperty(HTMLElement.prototype, "popover", originalPopoverDescriptor);
      } else {
        Reflect.deleteProperty(HTMLElement.prototype, "popover");
      }
    });

    it("toggles open/close with disclosure semantics, IME-safe Escape focus return, outside dismiss, close() and usePopoverClose", async () => {
      const { container } = await renderWithI18n(
        <div>
          <button type="button">Outside button</button>
          <Popover
            align="end"
            ariaLabel="Account options"
            renderTrigger={(triggerProps) => (
              <button type="button" {...triggerProps}>
                Open menu
              </button>
            )}
          >
            {({ close }) => (
              <div>
                <button type="button" onClick={close}>
                  Close via render prop
                </button>
                <PopoverCloseButton />
              </div>
            )}
          </Popover>
        </div>,
      );

      const trigger = screen.getByRole("button", { name: "Open menu" });
      const panel = container.querySelector(".momiji-popover-panel") as HTMLElement;

      expect(trigger.id).toBeTruthy();
      expect(panel.id).toBeTruthy();
      expect(trigger).toHaveAttribute("aria-controls", panel.id);
      expect(trigger).toHaveAttribute("aria-expanded", "false");
      expect(trigger).not.toHaveAttribute("aria-haspopup");
      expect(trigger).not.toHaveAttribute("popovertarget");
      expect(panel).not.toHaveAttribute("popover");
      expect(panel).toHaveAttribute("data-align", "end");
      expect(panel).toHaveAttribute("data-resolved-placement", "bottom");
      expect(panel).toHaveAttribute("hidden");
      expect(container.querySelector("[style]")).toBeNull();

      // Click opens fallback panel.
      trigger.focus();
      fireEvent.click(trigger);
      expect(trigger).toHaveAttribute("aria-expanded", "true");
      expect(panel).toHaveAttribute("data-open", "true");
      expect(panel).not.toHaveAttribute("hidden");
      expect(container.querySelector("[style]")).toBeNull();

      // IME-composing Escape must not close popover.
      fireEvent.keyDown(window, { key: "Escape", isComposing: true });
      expect(trigger).toHaveAttribute("aria-expanded", "true");
      fireEvent.keyDown(window, { key: "Escape", keyCode: 229 });
      expect(trigger).toHaveAttribute("aria-expanded", "true");

      // Non-IME Escape closes popover and restores focus to trigger.
      const closeViaContext = screen.getByRole("button", { name: "Close via context" });
      closeViaContext.focus();
      fireEvent.keyDown(window, { key: "Escape" });
      expect(trigger).toHaveAttribute("aria-expanded", "false");
      expect(panel).toHaveAttribute("hidden");
      expect(document.activeElement).toBe(trigger);

      // Inside pointerdown keeps popover open; outside pointerdown closes it.
      fireEvent.click(trigger);
      expect(trigger).toHaveAttribute("aria-expanded", "true");
      fireEvent.pointerDown(panel);
      expect(trigger).toHaveAttribute("aria-expanded", "true");
      fireEvent.pointerDown(screen.getByRole("button", { name: "Outside button" }));
      expect(trigger).toHaveAttribute("aria-expanded", "false");

      // Render-prop close() closes popover.
      fireEvent.click(trigger);
      fireEvent.click(screen.getByRole("button", { name: "Close via render prop" }));
      expect(trigger).toHaveAttribute("aria-expanded", "false");

      // Context usePopoverClose() closes popover.
      fireEvent.click(trigger);
      fireEvent.click(screen.getByRole("button", { name: "Close via context" }));
      expect(trigger).toHaveAttribute("aria-expanded", "false");
    });

    it("supports controlled open prop and flips placement above trigger when space below is tight", async () => {
      const onOpenChange = vi.fn();
      const { container } = await renderWithI18n(
        <ControlledPopoverHarness onOpenChange={onOpenChange} />,
      );

      const trigger = screen.getByRole("button", { name: "Controlled trigger" });
      const panel = container.querySelector(".momiji-popover-panel") as HTMLElement;

      vi.spyOn(trigger, "getBoundingClientRect").mockReturnValue({
        top: 640,
        bottom: 680,
        left: 20,
        right: 100,
        width: 80,
        height: 40,
        x: 20,
        y: 640,
        toJSON: () => ({}),
      });
      Object.defineProperty(window, "innerHeight", { configurable: true, value: 720 });

      expect(trigger).toHaveAttribute("aria-expanded", "false");
      fireEvent.click(screen.getByRole("button", { name: "External toggle" }));
      expect(trigger).toHaveAttribute("aria-expanded", "true");
      expect(panel).toHaveAttribute("data-resolved-placement", "top");

      fireEvent.keyDown(window, { key: "Escape" });
      expect(onOpenChange).toHaveBeenCalledWith(false);
      expect(trigger).toHaveAttribute("aria-expanded", "false");
    });

    it("binds CSS anchor-name/position-anchor and syncs native popover when Popover API and CSS Anchor Positioning are supported", async () => {
      Object.defineProperty(HTMLElement.prototype, "popover", {
        configurable: true,
        writable: true,
        value: null,
      });
      vi.stubGlobal("CSS", {
        supports: vi.fn((condition: string) => {
          return condition === "position-area: block-end" || condition === "anchor-name: --a";
        }),
      });

      const showPopoverSpy = vi.fn();
      const hidePopoverSpy = vi.fn();
      const onOpenChange = vi.fn();

      const { container, rerender, unmount } = await renderWithI18n(
        <Popover
          open={false}
          onOpenChange={onOpenChange}
          align="end"
          ariaLabel="Native anchored"
          renderTrigger={(triggerProps) => (
            <button type="button" {...triggerProps}>
              Native trigger
            </button>
          )}
        >
          <span>Native content</span>
        </Popover>,
      );

      const trigger = screen.getByRole("button", { name: "Native trigger" });
      const panel = container.querySelector(".momiji-popover-panel") as HTMLElement & {
        showPopover?: () => void;
        hidePopover?: () => void;
      };
      panel.showPopover = showPopoverSpy;
      panel.hidePopover = hidePopoverSpy;

      expect(panel).toHaveAttribute("popover", "auto");
      expect(trigger).toHaveAttribute("popovertarget", panel.id);

      const anchorName = trigger.style.getPropertyValue("anchor-name");
      const positionAnchor = panel.style.getPropertyValue("position-anchor");
      expect(anchorName).toMatch(/^--popover-[a-zA-Z0-9_-]+$/);
      expect(positionAnchor).toBe(anchorName);
      expect(showPopoverSpy).not.toHaveBeenCalled();

      // Controlled open=true invokes showPopover().
      const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
      rerender(
        <I18nextProvider i18n={i18n}>
          <Popover
            open
            onOpenChange={onOpenChange}
            align="end"
            ariaLabel="Native anchored"
            renderTrigger={(triggerProps) => (
              <button type="button" {...triggerProps}>
                Native trigger
              </button>
            )}
          >
            <span>Native content</span>
          </Popover>
        </I18nextProvider>,
      );
      expect(showPopoverSpy).toHaveBeenCalledTimes(1);

      // Native toggle closed notifies onOpenChange(false).
      const toggleClosed = Object.assign(new Event("toggle"), { newState: "closed" });
      fireEvent(panel, toggleClosed);
      expect(onOpenChange).toHaveBeenCalledWith(false);

      // Controlled open=false invokes hidePopover().
      rerender(
        <I18nextProvider i18n={i18n}>
          <Popover
            open={false}
            onOpenChange={onOpenChange}
            align="end"
            ariaLabel="Native anchored"
            renderTrigger={(triggerProps) => (
              <button type="button" {...triggerProps}>
                Native trigger
              </button>
            )}
          >
            <span>Native content</span>
          </Popover>
        </I18nextProvider>,
      );
      expect(hidePopoverSpy).toHaveBeenCalledTimes(1);

      // Unmount cleans up anchor CSS properties.
      unmount();
      expect(trigger.style.getPropertyValue("anchor-name")).toBe("");
      expect(panel.style.getPropertyValue("position-anchor")).toBe("");
    });
  });
});
