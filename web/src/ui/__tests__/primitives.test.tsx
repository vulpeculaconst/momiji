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
  Icon,
  ModalDialog,
  Popover,
  ReorderControls,
  SegmentedControl,
  ThemedSelect,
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

function CompoundModalFormHarness({ onSubmit }: { onSubmit: () => void }) {
  const [open, setOpen] = useState(true);
  const [role, setRole] = useState<"viewer" | "editor">("viewer");
  return (
    <ModalDialog
      open={open}
      title="Edit member"
      description="Adjust role permissions."
      onClose={() => setOpen(false)}
    >
      <form
        onSubmit={(e) => {
          e.preventDefault();
          onSubmit();
        }}
      >
        <ModalDialog.Body>
          <ThemedSelect
            ariaLabel="Role"
            value={role}
            onChange={setRole}
            options={[
              { value: "viewer", label: "Viewer" },
              { value: "editor", label: "Editor" },
            ]}
          />
        </ModalDialog.Body>
        <ModalDialog.Footer>
          <button type="submit">Save role</button>
        </ModalDialog.Footer>
      </form>
    </ModalDialog>
  );
}

function TokenChipInputHarness({ labelAction }: { labelAction?: ReactElement }) {
  const [tokens, setTokens] = useState<string[]>(["sakura"]);
  return (
    <TokenChipInput
      label="Tags"
      labelAction={labelAction}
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
        align="end"
      >
        <Popover.Trigger>Controlled trigger</Popover.Trigger>
        <Popover.Content ariaLabel="Controlled panel">
          <span>Controlled body</span>
        </Popover.Content>
      </Popover>
    </>
  );
}

function SegmentedControlHarness({
  mode = "radio",
  size = "md",
  invalid = false,
}: {
  mode?: "radio" | "toggle";
  size?: "sm" | "md";
  invalid?: boolean;
}) {
  const [value, setValue] = useState<"user" | "curator" | "admin">("user");
  return (
    <SegmentedControl
      ariaLabel="Account role"
      mode={mode}
      size={size}
      invalid={invalid}
      value={value}
      onChange={setValue}
      options={[
        { value: "user", label: "User" },
        { value: "curator", label: "Curator", disabled: true },
        { value: "admin", label: "Admin" },
      ]}
    />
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
    vi.unstubAllGlobals();
    for (const canvas of document.querySelectorAll(".momiji-confetti-canvas")) {
      canvas.remove();
    }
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

    it("supports ModalDialog.Body and ModalDialog.Footer inside <form> and keeps dialog open when ThemedSelect consumes Escape", async () => {
      const onSubmit = vi.fn();
      const { container } = await renderWithI18n(<CompoundModalFormHarness onSubmit={onSubmit} />);

      const dialog = screen.getByRole("dialog", { name: "Edit member" });
      const form = container.querySelector(".modal-dialog-inner > form");
      expect(form).not.toBeNull();
      expect(form?.querySelector(":scope > .modal-dialog-body")).not.toBeNull();
      expect(form?.querySelector(":scope > .modal-dialog-footer")).not.toBeNull();
      expect(within(dialog).getByText("Adjust role permissions.")).toBeInTheDocument();

      // Open ThemedSelect inside dialog and press Escape: only select closes, dialog stays open.
      const selectTrigger = within(dialog).getByRole("combobox", { name: "Role" });
      fireEvent.click(selectTrigger);
      expect(selectTrigger).toHaveAttribute("aria-expanded", "true");
      fireEvent.keyDown(selectTrigger, { key: "Escape" });
      expect(selectTrigger).toHaveAttribute("aria-expanded", "false");
      expect(document.activeElement).toBe(selectTrigger);
      expect(dialog).toHaveAttribute("open");

      // Verify form submit inside ModalDialog.Body + ModalDialog.Footer.
      fireEvent.click(screen.getByRole("button", { name: "Save role" }));
      expect(onSubmit).toHaveBeenCalledTimes(1);

      // Escape when select is closed closes the dialog.
      fireEvent.keyDown(selectTrigger, { key: "Escape" });
      expect(dialog).not.toHaveAttribute("open");
    });

    it("renders ConfirmDialog default and danger variants with leading trash icon and optional override", async () => {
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
      expect(confirmBtn.querySelector("svg")).not.toBeNull();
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
            confirmIcon="check"
            busy
            onConfirm={onConfirm}
            onCancel={onCancel}
          />
        </I18nextProvider>,
      );

      const busyConfirm = screen.getByRole("button", { name: "Confirm" });
      expect(busyConfirm).toHaveClass("btn-primary");
      expect(busyConfirm.querySelector("svg")).not.toBeNull();
      expect(busyConfirm).toBeDisabled();
      expect(busyConfirm).toHaveAttribute("aria-busy", "true");
      expect(screen.getByRole("button", { name: "Cancel" })).toBeDisabled();
    });
  });

  describe("ThemedSelect", () => {
    const originalPopoverDescriptor = Object.getOwnPropertyDescriptor(
      HTMLElement.prototype,
      "popover",
    );

    afterEach(() => {
      if (originalPopoverDescriptor) {
        Object.defineProperty(HTMLElement.prototype, "popover", originalPopoverDescriptor);
      } else {
        Reflect.deleteProperty(HTMLElement.prototype, "popover");
      }
    });

    it("wires invalid and describedBy attributes on the combobox trigger", async () => {
      await renderWithI18n(
        <>
          <ThemedSelect
            ariaLabel="Role"
            value="user"
            invalid
            describedBy="role-err"
            onChange={() => {}}
            options={[
              { value: "user", label: "User" },
              { value: "admin", label: "Admin" },
            ]}
          />
          <p id="role-err">Invalid role.</p>
        </>,
      );

      const trigger = screen.getByRole("combobox", { name: "Role" });
      expect(trigger).toHaveAttribute("aria-invalid", "true");
      expect(trigger).toHaveAttribute("aria-describedby", "role-err");
    });

    it("enables native popover='auto' with CSSOM coordinates when CSS Anchor Positioning is absent", async () => {
      Object.defineProperty(HTMLElement.prototype, "popover", {
        configurable: true,
        writable: true,
        value: null,
      });
      vi.stubGlobal("CSS", {
        supports: vi.fn(() => false),
      });

      const { container } = await renderWithI18n(
        <ThemedSelect
          ariaLabel="Sort order"
          value="az"
          onChange={() => {}}
          options={[
            { value: "az", label: "A-Z" },
            { value: "za", label: "Z-A" },
          ]}
        />,
      );

      const trigger = screen.getByRole("combobox", { name: "Sort order" });
      const listbox = container.querySelector(".themed-select-listbox") as HTMLElement & {
        showPopover?: () => void;
        hidePopover?: () => void;
      };
      const showSpy = vi.fn();
      const hideSpy = vi.fn();
      listbox.showPopover = showSpy;
      listbox.hidePopover = hideSpy;

      expect(listbox).toHaveAttribute("popover", "auto");
      expect(trigger.style.getPropertyValue("anchor-name")).toBe("");

      vi.spyOn(trigger, "getBoundingClientRect").mockReturnValue({
        top: 120,
        bottom: 164,
        left: 24,
        right: 224,
        width: 200,
        height: 44,
        x: 24,
        y: 120,
        toJSON: () => ({}),
      });
      vi.spyOn(listbox, "getBoundingClientRect").mockReturnValue({
        top: 0,
        bottom: 120,
        left: 0,
        right: 224,
        width: 224,
        height: 120,
        x: 0,
        y: 0,
        toJSON: () => ({}),
      });

      fireEvent.click(trigger);
      expect(showSpy).toHaveBeenCalledTimes(1);
      expect(listbox.style.getPropertyValue("top")).toBe("168px");
      expect(listbox.style.getPropertyValue("left")).toBe("24px");
      expect(listbox.style.getPropertyValue("min-width")).toBe("224px");

      fireEvent.keyDown(trigger, { key: "Escape" });
      expect(hideSpy).toHaveBeenCalledTimes(1);
      expect(listbox.style.getPropertyValue("top")).toBe("");
    });
  });

  describe("SegmentedControl", () => {
    it("supports radio mode with roving tabindex and arrow keys skipping disabled items", async () => {
      await renderWithI18n(<SegmentedControlHarness mode="radio" />);
      const group = screen.getByRole("radiogroup", { name: "Account role" });
      expect(group).toHaveAttribute("data-size", "md");

      const userBtn = screen.getByRole("radio", { name: "User" });
      const curatorBtn = screen.getByRole("radio", { name: "Curator" });
      const adminBtn = screen.getByRole("radio", { name: "Admin" });

      expect(userBtn).toHaveAttribute("aria-checked", "true");
      expect(userBtn).toHaveAttribute("tabindex", "0");
      expect(curatorBtn).toBeDisabled();
      expect(adminBtn).toHaveAttribute("tabindex", "-1");

      userBtn.focus();
      // ArrowRight skips disabled Curator and selects Admin.
      fireEvent.keyDown(userBtn, { key: "ArrowRight" });
      expect(adminBtn).toHaveAttribute("aria-checked", "true");
      expect(adminBtn).toHaveAttribute("tabindex", "0");
      expect(document.activeElement).toBe(adminBtn);

      // Home selects User again.
      fireEvent.keyDown(adminBtn, { key: "Home" });
      expect(userBtn).toHaveAttribute("aria-checked", "true");
      expect(document.activeElement).toBe(userBtn);
    });

    it("supports toggle mode, sm size, and invalid state", async () => {
      await renderWithI18n(<SegmentedControlHarness mode="toggle" size="sm" invalid />);
      const group = screen.getByRole("group", { name: "Account role" });
      expect(group).toHaveAttribute("data-size", "sm");
      expect(group).toHaveAttribute("aria-invalid", "true");

      const userBtn = screen.getByRole("button", { name: "User" });
      const adminBtn = screen.getByRole("button", { name: "Admin" });
      expect(userBtn).toHaveAttribute("aria-pressed", "true");
      expect(adminBtn).toHaveAttribute("aria-pressed", "false");

      fireEvent.click(adminBtn);
      expect(adminBtn).toHaveAttribute("aria-pressed", "true");
      expect(userBtn).toHaveAttribute("aria-pressed", "false");
    });
  });

  describe("TokenChipInput", () => {
    it("commits via Enter/comma, guards IME, removes via Backspace/close, enforces caps, and supports unified chip box + labelAction", async () => {
      const { container } = await renderWithI18n(
        <TokenChipInputHarness labelAction={<button type="button">Clear all</button>} />,
      );
      const input = screen.getByLabelText("Tags");
      expect(screen.getByRole("button", { name: "Clear all" })).toBeInTheDocument();

      const chipBox = container.querySelector(".token-chip-box") as HTMLElement;
      expect(chipBox).not.toBeNull();
      expect(chipBox.querySelector("ul.token-chip-list")).not.toBeNull();
      expect(chipBox.querySelector("input.token-chip-input")).toBe(input);

      // Clicking chip box focuses the embedded input.
      fireEvent.click(chipBox);
      expect(document.activeElement).toBe(input);

      // IME composition Enter is ignored.
      fireEvent.change(input, { target: { value: "さくら" } });
      fireEvent.keyDown(input, { key: "Enter", isComposing: true });
      expect(screen.queryByRole("button", { name: "Remove tag さくら" })).not.toBeInTheDocument();

      // Normal Enter commits token.
      fireEvent.keyDown(input, { key: "Enter" });
      expect(screen.getByRole("button", { name: "Remove tag さくら" })).toBeInTheDocument();
      expect(input).toHaveValue("");

      // Duplicate validation feedback sets data-invalid on the unified box.
      fireEvent.change(input, { target: { value: "SAKURA" } });
      fireEvent.keyDown(input, { key: "Enter" });
      expect(screen.getByRole("alert")).toHaveTextContent("Already added.");
      expect(input).toHaveAttribute("aria-invalid", "true");
      expect(chipBox).toHaveAttribute("data-invalid", "true");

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

  describe("BookmarkButton, BookmarkShubunBadge & Icon", () => {
    it("animates Hanko stamp and no-ops Canvas 2D burst safely when Path2D is absent", async () => {
      vi.useFakeTimers();

      const { container } = await renderWithI18n(<BookmarkToggleHarness initial={false} />);
      const btn = screen.getByRole("button", { name: "Bookmark" });
      expect(btn).toHaveAttribute("aria-pressed", "false");
      expect(container.querySelector(".hanko-stamped-anim")).toBeNull();
      expect(document.querySelector(".momiji-confetti-canvas")).toBeNull();

      // Toggle false -> true triggers stamp animation and leaves no inline styles.
      fireEvent.click(btn);
      expect(btn).toHaveAttribute("aria-pressed", "true");
      expect(btn).toHaveTextContent("Bookmarked");
      expect(container.querySelector(".hanko-stamped-anim")).not.toBeNull();
      expect(container.querySelector("[style]")).toBeNull();

      act(() => {
        vi.advanceTimersByTime(300);
      });
      expect(container.querySelector(".hanko-stamped-anim")).toBeNull();
    });

    it("mounts shared Canvas 2D momiji confetti without inline styles and unmounts when idle", async () => {
      let rafCallback: FrameRequestCallback | null = null;
      let nowMs = 1000;
      vi.spyOn(performance, "now").mockImplementation(() => nowMs);
      vi.stubGlobal(
        "requestAnimationFrame",
        vi.fn((cb: FrameRequestCallback) => {
          rafCallback = cb;
          return 1;
        }),
      );
      vi.stubGlobal("cancelAnimationFrame", vi.fn());
      vi.stubGlobal(
        "Path2D",
        class MockPath2D {
          d: string;
          constructor(d = "") {
            this.d = d;
          }
        },
      );

      const fillSpy = vi.fn();
      vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockImplementation(
        () =>
          ({
            setTransform: vi.fn(),
            clearRect: vi.fn(),
            save: vi.fn(),
            restore: vi.fn(),
            translate: vi.fn(),
            rotate: vi.fn(),
            scale: vi.fn(),
            fill: fillSpy,
            fillStyle: "",
            globalAlpha: 1,
          }) as unknown as CanvasRenderingContext2D,
      );

      await renderWithI18n(<BookmarkToggleHarness initial={false} />);
      fireEvent.click(screen.getByRole("button", { name: "Bookmark" }));

      const canvas = document.querySelector(".momiji-confetti-canvas");
      expect(canvas).not.toBeNull();
      expect(canvas).toHaveAttribute("aria-hidden", "true");
      expect(canvas).not.toHaveAttribute("style");
      expect(rafCallback).not.toBeNull();

      // First animation frame draws 14-18 maple leaf Path2D shapes.
      nowMs = 1120;
      act(() => {
        rafCallback?.(nowMs);
      });
      expect(fillSpy.mock.calls.length).toBeGreaterThanOrEqual(14);
      expect(fillSpy.mock.calls.length).toBeLessThanOrEqual(18);
      expect(document.querySelector(".momiji-confetti-canvas")).not.toBeNull();

      // Advance past ~1.25s lifetime so burst cleans up and unmounts canvas.
      nowMs = 2400;
      act(() => {
        rafCallback?.(nowMs);
      });
      expect(document.querySelector(".momiji-confetti-canvas")).toBeNull();
    });

    it("never animates on initial mount when already bookmarked and skips burst under prefers-reduced-motion", async () => {
      const first = await renderWithI18n(<BookmarkToggleHarness initial />);
      expect(first.container.querySelector(".hanko-stamped-anim")).toBeNull();
      expect(document.querySelector(".momiji-confetti-canvas")).toBeNull();
      cleanup();

      mockMatchMedia(true);
      vi.stubGlobal(
        "Path2D",
        class MockPath2D {
          d: string;
          constructor(d = "") {
            this.d = d;
          }
        },
      );
      const second = await renderWithI18n(<BookmarkToggleHarness initial={false} />);
      fireEvent.click(screen.getByRole("button", { name: "Bookmark" }));
      expect(screen.getByRole("button", { name: "Bookmarked" })).toHaveAttribute(
        "aria-pressed",
        "true",
      );
      expect(second.container.querySelector(".hanko-stamped-anim")).toBeNull();
      expect(document.querySelector(".momiji-confetti-canvas")).toBeNull();
    });

    it("renders BookmarkShubunBadge and bookmark-hanko-empty icon", async () => {
      const { container } = await renderWithI18n(
        <>
          <BookmarkShubunBadge size="sm" />
          <BookmarkShubunBadge size="xs" decorative label="Bookmarked" />
          <Icon name="bookmark-hanko-empty" label="Empty bookmarks" />
        </>,
      );

      expect(screen.getByRole("img", { name: "Bookmarked" })).toBeInTheDocument();
      const emptyIcon = screen.getByRole("img", { name: "Empty bookmarks" });
      expect(emptyIcon).toHaveAttribute("viewBox", "0 0 72 72");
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
      if (originalPopoverDescriptor) {
        Object.defineProperty(HTMLElement.prototype, "popover", originalPopoverDescriptor);
      } else {
        Reflect.deleteProperty(HTMLElement.prototype, "popover");
      }
    });

    it("toggles compound Popover with disclosure semantics, IME-safe Escape focus return, outside dismiss, Popover.Close, and usePopoverClose", async () => {
      const { container } = await renderWithI18n(
        <div>
          <button type="button">Outside button</button>
          <Popover align="end">
            <Popover.Trigger>Open menu</Popover.Trigger>
            <Popover.Content ariaLabel="Account options">
              {({ close }) => (
                <div>
                  <button type="button" onClick={close}>
                    Close via render prop
                  </button>
                  <Popover.Close>Close via Popover.Close</Popover.Close>
                  <PopoverCloseButton />
                </div>
              )}
            </Popover.Content>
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

      // Popover.Close closes popover.
      fireEvent.click(trigger);
      fireEvent.click(screen.getByRole("button", { name: "Close via Popover.Close" }));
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

    it("enables native popover='auto' with CSSOM coordinates when Popover API is supported without CSS Anchor Positioning", async () => {
      Object.defineProperty(HTMLElement.prototype, "popover", {
        configurable: true,
        writable: true,
        value: null,
      });
      vi.stubGlobal("CSS", {
        supports: vi.fn(() => false),
      });

      const { container } = await renderWithI18n(
        <Popover align="end">
          <Popover.Trigger>Native no-anchor trigger</Popover.Trigger>
          <Popover.Content ariaLabel="Native no-anchor panel">
            <span>Native body</span>
          </Popover.Content>
        </Popover>,
      );

      const trigger = screen.getByRole("button", { name: "Native no-anchor trigger" });
      const panel = container.querySelector(".momiji-popover-panel") as HTMLElement;

      expect(panel).toHaveAttribute("popover", "auto");
      expect(trigger).toHaveAttribute("popovertarget", panel.id);
      expect(trigger.style.getPropertyValue("anchor-name")).toBe("");

      vi.spyOn(trigger, "getBoundingClientRect").mockReturnValue({
        top: 100,
        bottom: 144,
        left: 300,
        right: 400,
        width: 100,
        height: 44,
        x: 300,
        y: 100,
        toJSON: () => ({}),
      });
      vi.spyOn(panel, "getBoundingClientRect").mockReturnValue({
        top: 0,
        bottom: 120,
        left: 0,
        right: 200,
        width: 200,
        height: 120,
        x: 0,
        y: 0,
        toJSON: () => ({}),
      });

      const toggleOpen = Object.assign(new Event("toggle"), { newState: "open" });
      fireEvent(panel, toggleOpen);
      expect(panel.style.getPropertyValue("top")).toBe("152px");
      expect(panel.style.getPropertyValue("left")).toBe("200px");

      const toggleClosed = Object.assign(new Event("toggle"), { newState: "closed" });
      fireEvent(panel, toggleClosed);
      expect(panel.style.getPropertyValue("top")).toBe("");
      expect(panel.style.getPropertyValue("left")).toBe("");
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
        <Popover open={false} onOpenChange={onOpenChange} align="end">
          <Popover.Trigger>Native trigger</Popover.Trigger>
          <Popover.Content ariaLabel="Native anchored">
            <span>Native content</span>
          </Popover.Content>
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
          <Popover open onOpenChange={onOpenChange} align="end">
            <Popover.Trigger>Native trigger</Popover.Trigger>
            <Popover.Content ariaLabel="Native anchored">
              <span>Native content</span>
            </Popover.Content>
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
          <Popover open={false} onOpenChange={onOpenChange} align="end">
            <Popover.Trigger>Native trigger</Popover.Trigger>
            <Popover.Content ariaLabel="Native anchored">
              <span>Native content</span>
            </Popover.Content>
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
