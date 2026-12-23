import "@testing-library/jest-dom/vitest";
import type { OverlayDTO } from "@momiji/core/api";
import { cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from "vitest";
import {
  installOverlayTestEnvironment,
  jsonResponse,
  renderOverlayRoutes,
  rt,
  SAMPLE_KANJI_SAKURA,
  SAMPLE_RADICAL_KI,
} from "./overlaysTestHarness";

describe("EntryOverlayControls", () => {
  beforeAll(() => {
    const emptyRect = {
      x: 0,
      y: 0,
      top: 0,
      left: 0,
      right: 0,
      bottom: 0,
      width: 0,
      height: 0,
      toJSON: () => ({}),
    } as DOMRect;
    if (typeof Range !== "undefined") {
      if (!Range.prototype.getClientRects) {
        Range.prototype.getClientRects = () =>
          ({
            length: 0,
            item: () => null,
            [Symbol.iterator]: function* () {},
          }) as DOMRectList;
      }
      if (!Range.prototype.getBoundingClientRect) {
        Range.prototype.getBoundingClientRect = () => emptyRect;
      }
    }
    if (typeof Text !== "undefined" && !("getClientRects" in Text.prototype)) {
      Object.defineProperty(Text.prototype, "getClientRects", {
        value: () =>
          ({
            length: 0,
            item: () => null,
            [Symbol.iterator]: function* () {},
          }) as DOMRectList,
      });
    }
    if (typeof Element !== "undefined" && !Element.prototype.scrollIntoView) {
      Element.prototype.scrollIntoView = () => {};
    }
    if (typeof document !== "undefined" && !("elementFromPoint" in document)) {
      Object.defineProperty(document, "elementFromPoint", {
        configurable: true,
        value: () => null,
      });
    }
  });

  beforeEach(() => {
    installOverlayTestEnvironment();
  });

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("supports local per-section editing on KanjiDetailPage (synonyms under h1, decoupled Manage readings, scoped Clear notes)", async () => {
    let overlayState: OverlayDTO = {
      exists: true,
      entryId: "k_sakura",
      entryKind: "kanji",
      bookmarked: true,
      meaningMnemonic: rt("My tree memory"),
      readingMnemonic: rt("Oh sakura"),
      note: rt("Spring study"),
      synonyms: ["sakura"],
      tags: ["spring"],
      readingSelectionMode: "all_except_hidden",
      readingRules: [{ readingType: "on", reading: "オウ", okurigana: "" }],
      customReadings: [],
      meaningSelectionMode: "all_except_hidden",
      meaningRules: [],
      createdAt: "2026-12-13T08:00:00Z",
      updatedAt: "2026-12-13T09:00:00Z",
    };
    const patchCalls: Array<Record<string, unknown>> = [];

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        const method = init?.method ?? (input instanceof Request ? input.method : "GET");
        if (url.endsWith("/api/v1/auth/status")) {
          return jsonResponse({
            setupRequired: false,
            registrationMode: "invite",
            publicLexiconRead: false,
          });
        }
        if (url.endsWith("/api/v1/me")) {
          return jsonResponse({
            id: "usr_1",
            username: "hana",
            displayName: "Hana",
            globalRole: "user",
            mustChangePassword: false,
            capabilities: ["lexicon.read"],
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        if (url.includes("/api/v1/kanji/k_sakura")) {
          return jsonResponse(SAMPLE_KANJI_SAKURA);
        }
        if (url.endsWith("/api/v1/me/overlay-tags")) {
          return jsonResponse({ items: [{ tag: "spring", count: 1 }] });
        }
        if (url.endsWith("/api/v1/me/overlays/k_sakura") && method === "GET") {
          return jsonResponse(overlayState);
        }
        if (url.endsWith("/api/v1/me/overlays/k_sakura") && method === "PATCH") {
          const rawBody =
            input instanceof Request ? await input.clone().text() : String(init?.body ?? "{}");
          const body = JSON.parse(rawBody) as Record<string, unknown>;
          patchCalls.push(body);
          overlayState = {
            ...overlayState,
            ...(body as Partial<OverlayDTO>),
          };
          return jsonResponse(overlayState);
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    const consoleErrorSpy = vi.spyOn(console, "error");
    const { container } = await renderOverlayRoutes("/lexicon/kanji/k_sakura");

    expect(await screen.findByRole("heading", { name: "cherry blossom" })).toBeInTheDocument();
    expect(
      consoleErrorSpy.mock.calls.filter((call) =>
        call.some((arg) => String(arg).includes("Maximum update depth")),
      ),
    ).toHaveLength(0);
    // Async overlay hydration of bookmarked: true must not trigger stamp animation or confetti canvas.
    expect(container.querySelector(".hanko-stamped-anim")).toBeNull();
    expect(document.querySelector(".momiji-confetti-canvas")).toBeNull();

    // compositionType sits with canonical chips, NOT inside .hidden-readings-bar
    await waitFor(() => {
      expect(container.querySelector(".hidden-readings-bar")).toBeInTheDocument();
    });
    const hiddenBar = container.querySelector(".hidden-readings-bar") as HTMLElement;
    expect(within(hiddenBar).queryByText("Phono-Semantic")).not.toBeInTheDocument();
    expect(container.querySelector(".monograph-chips-row")).toHaveTextContent("Phono-Semantic");

    // Primary indicator includes visually-hidden (primary) label
    expect(screen.getAllByText("(primary)")[0]).toHaveClass("visually-hidden");

    // 1. WaniKani-style inline Custom Synonyms under h1 (direct add/remove, IME-safe, Escape/error, no Backspace delete)
    const synonymsRegion = container.querySelector(".overlay-synonyms-region") as HTMLElement;
    expect(within(synonymsRegion).getByText("sakura")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Edit custom synonyms" })).not.toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "Add synonym" }));
    const synInput = screen.getByRole("textbox", { name: "Add custom synonym" });
    expect(synInput).toHaveFocus();
    expect(synInput).toHaveAttribute("placeholder", "New synonym…");

    // Empty Backspace does NOT delete existing synonym pills.
    fireEvent.keyDown(synInput, { key: "Backspace" });
    expect(within(synonymsRegion).getByText("sakura")).toBeInTheDocument();
    expect(patchCalls).toHaveLength(0);

    // Duplicate validation shows compact inline alert without PATCHing.
    fireEvent.change(synInput, { target: { value: "sakura" } });
    fireEvent.keyDown(synInput, { key: "Enter" });
    expect(within(synonymsRegion).getByRole("alert")).toHaveTextContent("Already added.");
    expect(patchCalls).toHaveLength(0);

    // IME composition guards Enter.
    fireEvent.change(synInput, { target: { value: "はなみ" } });
    fireEvent.keyDown(synInput, { key: "Enter", keyCode: 229 });
    expect(patchCalls).toHaveLength(0);

    // Escape cancels cleanly and restores focus to Add synonym trigger.
    fireEvent.keyDown(synInput, { key: "Escape" });
    expect(screen.queryByRole("textbox", { name: "Add custom synonym" })).not.toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Add synonym" })).toHaveFocus();

    // Explicit Cancel button closes non-empty draft without PATCHing and restores focus to Add synonym.
    fireEvent.click(screen.getByRole("button", { name: "Add synonym" }));
    const cancelDraftInput = screen.getByRole("textbox", { name: "Add custom synonym" });
    fireEvent.change(cancelDraftInput, { target: { value: "blossom" } });
    const cancelSynBtn = within(synonymsRegion).getByRole("button", { name: "Cancel" });
    expect(cancelSynBtn).toHaveClass("btn-icon", "btn-ghost");
    fireEvent.click(cancelSynBtn);
    expect(screen.queryByRole("textbox", { name: "Add custom synonym" })).not.toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Add synonym" })).toHaveFocus();
    expect(patchCalls).toHaveLength(0);

    // Empty blur reverts cleanly without PATCHing; re-opening allows Enter commit.
    fireEvent.click(screen.getByRole("button", { name: "Add synonym" }));
    fireEvent.blur(screen.getByRole("textbox", { name: "Add custom synonym" }));
    expect(screen.queryByRole("textbox", { name: "Add custom synonym" })).not.toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "Add synonym" }));
    const reopenedSynInput = screen.getByRole("textbox", { name: "Add custom synonym" });
    fireEvent.change(reopenedSynInput, { target: { value: "hanami" } });
    fireEvent.keyDown(reopenedSynInput, { key: "Enter" });

    await waitFor(() => {
      expect(patchCalls[0]).toEqual({ synonyms: ["sakura", "hanami"] });
    });
    expect(await screen.findByText("hanami")).toBeInTheDocument();

    // Direct × removal PATCHes immediately.
    fireEvent.click(screen.getByRole("button", { name: "Remove synonym sakura" }));
    await waitFor(() => {
      expect(patchCalls[1]).toEqual({ synonyms: ["hanami"] });
    });

    // 2. Readings header + Manage readings toggling hiddenReadings without opening Personal study notes
    const readingsHeading = screen.getByRole("heading", { name: "Readings" });
    expect(readingsHeading).not.toHaveClass("visually-hidden");
    expect(screen.queryByText("オウ")).not.toBeInTheDocument();
    // Nanori stays visible as muted reference and is NOT counted in "Show N hidden".
    expect(screen.getByText("さ").closest("li")).toHaveClass("kanji-reading-pill-nanori-muted");
    expect(container.querySelector(".kanji-reading-pill-managing")).toBeNull();
    expect(screen.getByRole("button", { name: "Show 1 hidden" })).toBeInTheDocument();

    // Reveal hidden reading shows dashed muted pill.
    fireEvent.click(screen.getByRole("button", { name: "Show 1 hidden" }));
    expect(screen.getByText("オウ").closest("li")).toHaveClass("kanji-reading-pill-hidden");

    const readingsHeader = readingsHeading.closest(".kanji-readings-header") as HTMLElement;
    const manageBtn = within(readingsHeader).getByRole("button", { name: "Manage readings" });
    expect(manageBtn.querySelector("svg.icon")).toBeInTheDocument();
    fireEvent.click(manageBtn);
    const doneManagingBtn = within(readingsHeader).getByRole("button", { name: "Done" });
    expect(doneManagingBtn).toHaveFocus();
    expect(screen.queryByLabelText("Meaning mnemonic")).not.toBeInTheDocument();
    expect(container.querySelector(".kanji-reading-pill-managing")).toBeInTheDocument();
    expect(container.querySelector(".hidden-readings-bar")).toBeNull();

    const unhideBtn = screen.getByRole("button", { name: "Show reading オウ" });
    fireEvent.click(unhideBtn);
    await waitFor(() => {
      expect(patchCalls[2]).toEqual({
        readingSelectionMode: "all_except_hidden",
        readingRules: [],
      });
    });
    fireEvent.click(doneManagingBtn);
    expect(within(readingsHeader).getByRole("button", { name: "Manage readings" })).toHaveFocus();

    // 3. Per-field Clear (restoring focus) + mode-toggle focus handoff (Edit -> Meaning -> Cancel/Save/Clear -> Edit)
    const user = userEvent.setup();
    const notesHeading = screen.getByRole("heading", { name: "Personal study notes" });
    const notesSection = notesHeading.closest("section") as HTMLElement;
    fireEvent.click(within(notesSection).getByRole("button", { name: "Edit" }));
    const meaningEditor = await within(notesSection).findByRole("textbox", {
      name: "Meaning mnemonic",
    });
    await waitFor(() => expect(meaningEditor).toHaveFocus());
    const readingEditor = await within(notesSection).findByRole("textbox", {
      name: "Reading mnemonic",
    });
    expect(meaningEditor).toBeInTheDocument();
    expect(readingEditor).toBeInTheDocument();
    expect(screen.getByLabelText("Tags")).toBeInTheDocument();

    // Cancel exits edit mode and restores focus to Edit trigger.
    fireEvent.click(within(notesSection).getByRole("button", { name: "Cancel" }));
    expect(within(notesSection).getByRole("button", { name: "Edit" })).toHaveFocus();

    // Save exits edit mode and restores focus to Edit trigger.
    fireEvent.click(within(notesSection).getByRole("button", { name: "Edit" }));
    const reopenedMeaningForSave = await within(notesSection).findByRole("textbox", {
      name: "Meaning mnemonic",
    });
    await waitFor(() => expect(reopenedMeaningForSave).toHaveFocus());
    await user.click(
      await within(notesSection).findByRole("button", { name: "Clear meaning mnemonic" }),
    );
    await user.type(reopenedMeaningForSave, "Updated tree memory");
    fireEvent.click(within(notesSection).getByRole("button", { name: "Save" }));
    await waitFor(() => {
      expect(patchCalls[3]).toEqual({
        meaningMnemonic: rt("Updated tree memory"),
        note: rt("Spring study"),
        tags: ["spring"],
        readingMnemonic: rt("Oh sakura"),
      });
    });
    expect(within(notesSection).getByRole("button", { name: "Edit" })).toHaveFocus();

    // Re-enter edit mode to test RichTextEditor Clear, TokenChipInput trailing Clear, and Clear all notes focus restoration.
    fireEvent.click(within(notesSection).getByRole("button", { name: "Edit" }));
    const reopenedMeaning = await within(notesSection).findByRole("textbox", {
      name: "Meaning mnemonic",
    });
    await waitFor(() => expect(reopenedMeaning).toHaveFocus());
    const clearMeaningBtn = await within(notesSection).findByRole("button", {
      name: "Clear meaning mnemonic",
    });
    fireEvent.click(clearMeaningBtn);
    await waitFor(() => expect(reopenedMeaning).toHaveTextContent(""));
    expect(reopenedMeaning).toHaveFocus();

    const clearTagsBtn = within(notesSection).getByRole("button", { name: "Clear tags" });
    expect(clearTagsBtn).toHaveClass("token-chip-clear-btn");
    expect(clearTagsBtn.closest(".token-chip-box")).toBeInTheDocument();
    fireEvent.click(clearTagsBtn);
    expect(screen.getByLabelText("Tags")).toHaveFocus();
    expect(
      within(notesSection).queryByRole("button", { name: "Clear tags" }),
    ).not.toBeInTheDocument();

    fireEvent.click(within(notesSection).getByRole("button", { name: "Clear all notes" }));
    const confirmDialog = await screen.findByRole("dialog", { name: "Clear personal notes?" });
    fireEvent.click(within(confirmDialog).getByRole("button", { name: "Clear all notes" }));

    await waitFor(() => {
      expect(patchCalls[4]).toEqual({
        meaningMnemonic: null,
        note: null,
        tags: [],
        readingMnemonic: null,
      });
    });
    expect(within(notesSection).getByRole("button", { name: "Edit" })).toHaveFocus();
    expect(overlayState.bookmarked).toBe(true);
    expect(overlayState.synonyms).toEqual(["hanami"]);
  });

  it("omits Reading mnemonic and Hidden readings on RadicalDetailPage", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        if (url.endsWith("/api/v1/auth/status")) {
          return jsonResponse({
            setupRequired: false,
            registrationMode: "invite",
            publicLexiconRead: false,
          });
        }
        if (url.endsWith("/api/v1/me")) {
          return jsonResponse({
            id: "usr_1",
            username: "hana",
            displayName: "Hana",
            globalRole: "user",
            mustChangePassword: false,
            capabilities: ["lexicon.read"],
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        if (url.includes("/api/v1/radicals/rad_ki")) {
          return jsonResponse(SAMPLE_RADICAL_KI);
        }
        if (url.endsWith("/api/v1/me/overlays/rad_ki")) {
          return jsonResponse({
            exists: false,
            entryId: "rad_ki",
            entryKind: "radical",
            bookmarked: false,
            meaningMnemonic: null,
            readingMnemonic: null,
            note: null,
            synonyms: [],
            tags: [],
            readingSelectionMode: "all_except_hidden",
            readingRules: [],
            customReadings: [],
            meaningSelectionMode: "all_except_hidden",
            meaningRules: [],
            createdAt: null,
            updatedAt: null,
          });
        }
        if (url.endsWith("/api/v1/me/overlay-tags")) {
          return jsonResponse({ items: [] });
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    await renderOverlayRoutes("/lexicon/radicals/rad_ki");
    expect(await screen.findByRole("heading", { name: "Tree" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Bookmark Tree" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Add to deck" })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Manage readings" })).not.toBeInTheDocument();

    const notesSection = screen
      .getByRole("heading", { name: "Personal study notes" })
      .closest("section") as HTMLElement;
    fireEvent.click(within(notesSection).getByRole("button", { name: "Edit" }));
    expect(
      await within(notesSection).findByRole("textbox", { name: "Meaning mnemonic" }),
    ).toBeInTheDocument();
    expect(
      within(notesSection).queryByRole("textbox", { name: "Reading mnemonic" }),
    ).not.toBeInTheDocument();
  });

  it("renders Clear notes error inside ConfirmDialog when PATCH fails", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        const method = init?.method ?? (input instanceof Request ? input.method : "GET");
        if (url.endsWith("/api/v1/auth/status")) {
          return jsonResponse({
            setupRequired: false,
            registrationMode: "invite",
            publicLexiconRead: true,
          });
        }
        if (url.endsWith("/api/v1/me")) {
          return jsonResponse({
            id: "usr_1",
            username: "hana",
            displayName: "Hana",
            globalRole: "user",
            mustChangePassword: false,
            capabilities: ["lexicon.read"],
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        if (url.includes("/api/v1/kanji/k_sakura")) {
          return jsonResponse(SAMPLE_KANJI_SAKURA);
        }
        if (url.endsWith("/api/v1/me/overlay-tags")) {
          return jsonResponse({ items: [] });
        }
        if (url.endsWith("/api/v1/me/overlays/k_sakura") && method === "GET") {
          return jsonResponse({
            exists: true,
            entryId: "k_sakura",
            entryKind: "kanji",
            bookmarked: false,
            meaningMnemonic: rt("Saved mnemonic"),
            readingMnemonic: null,
            note: null,
            synonyms: [],
            tags: [],
            readingSelectionMode: "all_except_hidden",
            readingRules: [],
            customReadings: [],
            meaningSelectionMode: "all_except_hidden",
            meaningRules: [],
            createdAt: "2026-12-13T08:00:00Z",
            updatedAt: "2026-12-13T09:00:00Z",
          });
        }
        if (url.endsWith("/api/v1/me/overlays/k_sakura") && method === "PATCH") {
          return jsonResponse({ code: "rate_limited", message: "Too many requests" }, 429);
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    await renderOverlayRoutes("/lexicon/kanji/k_sakura");
    const notesHeading = await screen.findByRole("heading", { name: "Personal study notes" });
    const notesSection = notesHeading.closest("section") as HTMLElement;
    fireEvent.click(within(notesSection).getByRole("button", { name: "Edit" }));
    fireEvent.click(await within(notesSection).findByRole("button", { name: "Clear all notes" }));
    const confirmDialog = await screen.findByRole("dialog", { name: "Clear personal notes?" });
    fireEvent.click(within(confirmDialog).getByRole("button", { name: "Clear all notes" }));
    expect(await within(confirmDialog).findByRole("alert")).toBeInTheDocument();
  });

  it("opens the Customize modal with EntryOverlayEditor mode='personal' and saves reading/meaning rules + custom reading + note", async () => {
    let overlayState: OverlayDTO = {
      exists: false,
      entryId: "k_sakura",
      entryKind: "kanji",
      bookmarked: false,
      meaningMnemonic: null,
      readingMnemonic: null,
      note: null,
      synonyms: [],
      tags: [],
      readingSelectionMode: "all_except_hidden",
      readingRules: [],
      customReadings: [],
      meaningSelectionMode: "all_except_hidden",
      meaningRules: [],
      createdAt: null,
      updatedAt: null,
    };
    const patchCalls: Array<Record<string, unknown>> = [];

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        const method = init?.method ?? (input instanceof Request ? input.method : "GET");
        if (url.endsWith("/api/v1/auth/status")) {
          return jsonResponse({
            setupRequired: false,
            registrationMode: "invite",
            publicLexiconRead: false,
          });
        }
        if (url.endsWith("/api/v1/me")) {
          return jsonResponse({
            id: "usr_1",
            username: "hana",
            displayName: "Hana",
            globalRole: "user",
            mustChangePassword: false,
            capabilities: ["lexicon.read"],
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        if (url.includes("/api/v1/kanji/k_sakura")) {
          return jsonResponse(SAMPLE_KANJI_SAKURA);
        }
        if (url.endsWith("/api/v1/me/overlay-tags")) {
          return jsonResponse({ items: [] });
        }
        if (url.endsWith("/api/v1/me/overlays/k_sakura") && method === "GET") {
          return jsonResponse(overlayState);
        }
        if (url.endsWith("/api/v1/me/overlays/k_sakura") && method === "PATCH") {
          const rawBody =
            input instanceof Request ? await input.clone().text() : String(init?.body ?? "{}");
          const body = JSON.parse(rawBody) as Record<string, unknown>;
          patchCalls.push(body);
          overlayState = {
            ...overlayState,
            ...(body as Partial<OverlayDTO>),
            exists: true,
          };
          return jsonResponse(overlayState);
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    await renderOverlayRoutes("/lexicon/kanji/k_sakura");
    const notesHeading = await screen.findByRole("heading", { name: "Personal study notes" });
    const notesSection = notesHeading.closest("section") as HTMLElement;

    fireEvent.click(within(notesSection).getByRole("button", { name: "Customize" }));
    const modal = await screen.findByRole("dialog", { name: "Customize cherry blossom" });
    expect(modal).toHaveAttribute("data-mobile-presentation", "sheet");
    expect(within(modal).getByText("Personal to your account.")).toBeInTheDocument();

    fireEvent.click(within(modal).getByRole("button", { name: "Add custom reading" }));
    fireEvent.change(within(modal).getByLabelText("Dot-notation reading"), {
      target: { value: "はな.びら" },
    });
    fireEvent.click(within(modal).getByRole("button", { name: "Add reading" }));

    const user = userEvent.setup();
    fireEvent.click(within(modal).getByText("Mnemonics & study note"));
    const studyNoteEditor = await within(modal).findByRole("textbox", { name: "Study note" });
    await user.click(studyNoteEditor);
    await user.type(studyNoteEditor, "Focus on sakura compound");
    fireEvent.click(within(modal).getByRole("button", { name: "Save" }));

    await waitFor(() => {
      expect(patchCalls).toHaveLength(1);
    });
    expect(patchCalls[0]).toMatchObject({
      note: rt("Focus on sakura compound"),
      customReadings: [
        expect.objectContaining({
          readingType: "kun",
          reading: "はな",
          okurigana: "びら",
        }),
      ],
    });
  });

  it("handles Enter, NumpadEnter, and IME Enter in synonyms and personal notes tag inputs without premature submit", async () => {
    let overlayState: OverlayDTO = {
      exists: true,
      entryId: "k_sakura",
      entryKind: "kanji",
      bookmarked: false,
      meaningMnemonic: null,
      readingMnemonic: null,
      note: null,
      synonyms: [],
      tags: [],
      readingSelectionMode: "all_except_hidden",
      readingRules: [],
      customReadings: [],
      meaningSelectionMode: "all_except_hidden",
      meaningRules: [],
      createdAt: "2026-12-13T08:00:00Z",
      updatedAt: "2026-12-13T09:00:00Z",
    };
    const patchCalls: Array<Record<string, unknown>> = [];

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        const method = init?.method ?? (input instanceof Request ? input.method : "GET");
        if (url.endsWith("/api/v1/auth/status")) {
          return jsonResponse({
            setupRequired: false,
            registrationMode: "invite",
            publicLexiconRead: false,
          });
        }
        if (url.endsWith("/api/v1/me")) {
          return jsonResponse({
            id: "usr_1",
            username: "hana",
            displayName: "Hana",
            globalRole: "user",
            mustChangePassword: false,
            capabilities: ["lexicon.read"],
            createdAt: "2026-12-13T00:00:00Z",
            updatedAt: "2026-12-13T00:00:00Z",
          });
        }
        if (url.includes("/api/v1/kanji/k_sakura")) {
          return jsonResponse(SAMPLE_KANJI_SAKURA);
        }
        if (url.endsWith("/api/v1/me/overlay-tags")) {
          return jsonResponse({ items: [] });
        }
        if (url.endsWith("/api/v1/me/overlays/k_sakura") && method === "GET") {
          return jsonResponse(overlayState);
        }
        if (url.endsWith("/api/v1/me/overlays/k_sakura") && method === "PATCH") {
          const rawBody =
            input instanceof Request ? await input.clone().text() : String(init?.body ?? "{}");
          const body = JSON.parse(rawBody) as Record<string, unknown>;
          patchCalls.push(body);
          overlayState = {
            ...overlayState,
            ...(body as Partial<OverlayDTO>),
            exists: true,
          };
          return jsonResponse(overlayState);
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    await renderOverlayRoutes("/lexicon/kanji/k_sakura");

    // 1. EntrySynonymsSection inline composer: Enter, NumpadEnter, and IME Enter.
    const addSynBtn = await screen.findByRole("button", { name: "Add synonym" });
    fireEvent.click(addSynBtn);
    const synInput = screen.getByLabelText("Add custom synonym");

    fireEvent.change(synInput, { target: { value: "bloom" } });
    fireEvent.keyDown(synInput, { key: "Enter", isComposing: true });
    expect(patchCalls).toHaveLength(0);

    fireEvent.keyDown(synInput, { key: "Enter", code: "NumpadEnter" });
    await waitFor(() => expect(patchCalls).toHaveLength(1));
    expect(patchCalls[0]).toEqual({ synonyms: ["bloom"] });

    // Reopen and verify standard Enter commits the next synonym cleanly.
    const addSynBtnAgain = await screen.findByRole("button", { name: "Add synonym" });
    fireEvent.click(addSynBtnAgain);
    const synInput2 = screen.getByLabelText("Add custom synonym");
    fireEvent.change(synInput2, { target: { value: "petal" } });
    fireEvent.keyDown(synInput2, { key: "Enter" });
    await waitFor(() => expect(patchCalls).toHaveLength(2));
    expect(patchCalls[1]).toEqual({ synonyms: ["bloom", "petal"] });

    // 2. PersonalStudyNotesSection form: Enter and NumpadEnter in tag TokenChipInput add tags without submitting the form.
    const notesHeading = screen.getByRole("heading", { name: "Personal study notes" });
    const notesSection = notesHeading.closest("section") as HTMLElement;
    fireEvent.click(within(notesSection).getByRole("button", { name: "Edit" }));
    const tagInput = within(notesSection).getByLabelText("Tags");

    fireEvent.change(tagInput, { target: { value: "spring" } });
    fireEvent.keyDown(tagInput, { key: "Enter" });
    expect(
      within(notesSection).getByRole("button", { name: "Remove tag spring" }),
    ).toBeInTheDocument();
    expect(patchCalls).toHaveLength(2);

    fireEvent.change(tagInput, { target: { value: "tree" } });
    fireEvent.keyDown(tagInput, { key: "Enter", code: "NumpadEnter" });
    expect(
      within(notesSection).getByRole("button", { name: "Remove tag tree" }),
    ).toBeInTheDocument();
    expect(patchCalls).toHaveLength(2);

    // Explicit Save submits both added tags once.
    fireEvent.click(within(notesSection).getByRole("button", { name: "Save" }));
    await waitFor(() => expect(patchCalls).toHaveLength(3));
    expect(patchCalls[2]).toMatchObject({ tags: ["spring", "tree"] });
  });
});
