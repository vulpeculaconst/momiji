import type { DeckImportResultDTO } from "@momiji/core/api";
import { DECK_EXPORT_FORMAT_V1, MAX_DECK_IMPORT_BYTES } from "@momiji/core/collections";
import { createI18nInstance } from "@momiji/core/i18n";
import { ApiClientProvider } from "@momiji/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
  cleanup,
  createEvent,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter, useLocation } from "react-router";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { setupMswServer } from "../../__tests__/mswServer";
import { apiClient, subscribeAuthError } from "../../lib/api";
import { ToastProvider } from "../../ui/Toast/ToastProvider";
import { AuthProvider } from "../auth";
import {
  expectNoInjectedMarkup,
  installCollectionsMatchMediaStub,
  makeDetail,
  mswAuthHandlers,
  XSS,
} from "./collectionsTestHarness";
import { ImportCollectionDialog, type ImportCollectionDialogProps } from "./ImportCollectionDialog";

const server = setupMswServer();

const VALID_DECK_PAYLOAD = {
  format: DECK_EXPORT_FORMAT_V1,
  exportedAt: "2026-12-30T00:00:00Z",
  deck: {
    title: "JLPT N5 Core",
    items: [
      {
        entry: { kind: "kanji", character: "海" },
        attachedItems: [
          {
            role: "vocab",
            entry: { kind: "vocab", displayForm: "海外", primaryReading: "かいがい" },
          },
        ],
      },
    ],
    children: [
      {
        title: "Lesson 1",
        items: [{ entry: { kind: "radical", slug: "water-left" } }],
        children: [],
      },
    ],
  },
};

function makeImportResult(overrides: Partial<DeckImportResultDTO> = {}): DeckImportResultDTO {
  return {
    collection: makeDetail({ id: "col_imported", title: "JLPT N5 Core" }),
    deckCount: 2,
    importedItemCount: 3,
    skippedDuplicateCount: 0,
    unresolvedItems: [],
    warnings: [],
    ...overrides,
  };
}

function LocationProbe() {
  const location = useLocation();
  return <output data-testid="router-location">{`${location.pathname}${location.search}`}</output>;
}

async function openImportOptions(user: ReturnType<typeof userEvent.setup>, dialog: HTMLElement) {
  const summary = within(dialog).getByText("Import options");
  const details = summary.closest("details");
  if (details && !details.open) {
    await user.click(summary);
  }
}

async function renderImportDialog(props: ImportCollectionDialogProps) {
  const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });

  const wrap = (nextProps: ImportCollectionDialogProps) => (
    <I18nextProvider i18n={i18n}>
      <QueryClientProvider client={queryClient}>
        <MemoryRouter initialEntries={["/decks"]}>
          <ToastProvider>
            <ApiClientProvider client={apiClient}>
              <AuthProvider subscribeAuthError={subscribeAuthError}>
                <LocationProbe />
                <ImportCollectionDialog {...nextProps} />
              </AuthProvider>
            </ApiClientProvider>
          </ToastProvider>
        </MemoryRouter>
      </QueryClientProvider>
    </I18nextProvider>
  );

  const view = render(wrap(props));

  await waitFor(() => {
    expect(screen.getByRole("dialog")).toBeInTheDocument();
  });

  return {
    ...view,
    queryClient,
    rerenderDialog: (nextProps: ImportCollectionDialogProps) => view.rerender(wrap(nextProps)),
  };
}

describe("ImportCollectionDialog", () => {
  beforeEach(() => {
    installCollectionsMatchMediaStub();
  });

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("uploads a valid .json file, shows summary with collapsed options, submits import, closes, toasts, and navigates on clean result", async () => {
    const user = userEvent.setup();
    const onClose = vi.fn();
    const receivedBodies: unknown[] = [];

    server.use(
      ...mswAuthHandlers(),
      http.post("*/api/v1/collections/import", async ({ request }) => {
        receivedBodies.push(await request.json());
        return HttpResponse.json(makeImportResult(), { status: 201 });
      }),
    );

    const { container } = await renderImportDialog({ open: true, onClose });
    const dialog = screen.getByRole("dialog", { name: "Import deck" });
    const submitBtn = within(dialog).getByRole("button", { name: "Import deck" });
    expect(submitBtn).toBeDisabled();

    // Options start collapsed by default for low visual noise.
    const optionsDetails = within(dialog).getByText("Import options").closest("details");
    expect(optionsDetails).not.toBeNull();
    expect(optionsDetails?.open).toBe(false);

    const fileInput = dialog.querySelector('input[type="file"]') as HTMLInputElement;
    expect(fileInput).toHaveAttribute("tabindex", "-1");
    expect(fileInput).toHaveAttribute("aria-hidden", "true");
    const file = new File([JSON.stringify(VALID_DECK_PAYLOAD)], "jlpt-n5.momiji-deck.json", {
      type: "application/json",
    });
    await user.upload(fileInput, file);

    expect(await within(dialog).findByText("JLPT N5 Core")).toBeInTheDocument();
    expect(within(dialog).getByText("2 decks · 3 entries")).toBeInTheDocument();
    expect(within(dialog).getByText("Selected file: jlpt-n5.momiji-deck.json")).toBeInTheDocument();
    expect(submitBtn).toBeEnabled();

    expectNoInjectedMarkup(container);
    expect(await axe(container)).toHaveNoViolations();

    await user.click(submitBtn);

    await waitFor(() => {
      expect(receivedBodies).toHaveLength(1);
    });
    expect(receivedBodies[0]).toMatchObject({
      payload: { format: DECK_EXPORT_FORMAT_V1 },
      unresolvedEntryPolicy: "skip",
      includeNotes: true,
    });
    expect(onClose).toHaveBeenCalledTimes(1);
    const toastRegion = screen.getByRole("region", { name: "Notifications" });
    expect(await within(toastRegion).findByText('Imported "JLPT N5 Core".')).toBeInTheDocument();
    expect(screen.getByTestId("router-location")).toHaveTextContent("/decks/col_imported");
  });

  it("blocks submit and shows client parse errors for invalid JSON, wrong format, and > 5 MiB files", async () => {
    const user = userEvent.setup();
    server.use(...mswAuthHandlers());

    await renderImportDialog({ open: true, onClose: vi.fn() });
    const dialog = screen.getByRole("dialog", { name: "Import deck" });
    const fileInput = dialog.querySelector('input[type="file"]') as HTMLInputElement;
    const submitBtn = within(dialog).getByRole("button", { name: "Import deck" });

    // Oversized file (> 5 MiB) caught before reading text.
    const hugeFile = new File(["{}"], "huge.json", { type: "application/json" });
    Object.defineProperty(hugeFile, "size", { value: MAX_DECK_IMPORT_BYTES + 1 });
    await user.upload(fileInput, hugeFile);

    expect(
      await within(dialog).findByText("This file exceeds the 5 MB import limit."),
    ).toBeInTheDocument();
    expect(submitBtn).toBeDisabled();

    // Invalid JSON file.
    const badJsonFile = new File(["{broken"], "broken.json", { type: "application/json" });
    await user.upload(fileInput, badJsonFile);
    expect(
      await within(dialog).findByText("Could not parse JSON. Check that the input is valid JSON."),
    ).toBeInTheDocument();
    expect(submitBtn).toBeDisabled();

    // Wrong format version.
    const wrongFormatFile = new File(
      [JSON.stringify({ format: "momiji.deck.v99", deck: { title: "Future" } })],
      "future.json",
      { type: "application/json" },
    );
    await user.upload(fileInput, wrongFormatFile);
    expect(
      await within(dialog).findByText('Unsupported deck format. Expected format "momiji.deck.v1".'),
    ).toBeInTheDocument();
    expect(submitBtn).toBeDisabled();
  });

  it("supports the Paste JSON tab end-to-end with title override, clear affordance, and inert XSS handling", async () => {
    const user = userEvent.setup();
    const onClose = vi.fn();
    const receivedBodies: unknown[] = [];

    server.use(
      ...mswAuthHandlers(),
      http.post("*/api/v1/collections/import", async ({ request }) => {
        receivedBodies.push(await request.json());
        return HttpResponse.json(
          makeImportResult({
            collection: makeDetail({ id: "col_pasted", title: "Custom Override" }),
          }),
          { status: 201 },
        );
      }),
    );

    const { container } = await renderImportDialog({ open: true, onClose });
    const dialog = screen.getByRole("dialog", { name: "Import deck" });

    await user.click(within(dialog).getByRole("button", { name: "Paste JSON" }));
    const textarea = within(dialog).getByLabelText("Deck JSON");
    fireEvent.change(textarea, {
      target: {
        value: JSON.stringify({
          format: DECK_EXPORT_FORMAT_V1,
          deck: {
            title: XSS.title,
            items: [{ entry: { kind: "kanji", character: "水" } }],
          },
        }),
      },
    });

    expect(await within(dialog).findByText(XSS.title)).toBeInTheDocument();
    expect(within(dialog).getByText("1 deck · 1 entry")).toBeInTheDocument();
    expectNoInjectedMarkup(container);

    await openImportOptions(user, dialog);
    const titleInput = within(dialog).getByLabelText("Title override (optional)");
    await user.type(titleInput, "Temporary");
    await user.click(within(dialog).getByRole("button", { name: "Clear title override" }));
    expect(titleInput).toHaveValue("");
    await user.type(titleInput, "Custom Override");

    await user.click(within(dialog).getByRole("button", { name: "Import deck" }));

    await waitFor(() => {
      expect(receivedBodies).toHaveLength(1);
    });
    expect(receivedBodies[0]).toMatchObject({
      titleOverride: "Custom Override",
      unresolvedEntryPolicy: "skip",
    });
    await waitFor(() => {
      expect(onClose).toHaveBeenCalledTimes(1);
      expect(screen.getByTestId("router-location")).toHaveTextContent("/decks/col_pasted");
    });
  });

  it("renders calm Import Report with EntityStamp icons, fallback badge for unknown kinds, inline summary, focus transfer, and zero axe violations", async () => {
    const user = userEvent.setup();
    const onClose = vi.fn();

    server.use(
      ...mswAuthHandlers(),
      http.post("*/api/v1/collections/import", () =>
        HttpResponse.json(
          makeImportResult({
            collection: makeDetail({ id: "col_partial", title: "Partial Deck" }),
            deckCount: 2,
            importedItemCount: 5,
            skippedDuplicateCount: 2,
            unresolvedItems: [
              {
                deckPath: "Partial Deck/Lesson 1",
                kind: "kanji",
                key: "龍",
                label: "龍",
                reason: "not_found",
              },
              {
                deckPath: "Partial Deck",
                kind: "vocab",
                key: "src:999",
                label: "未知 (みち)",
                reason: "ambiguous",
              },
              {
                deckPath: "Partial Deck",
                kind: "grammar",
                key: "g:1",
                label: "〜てみる",
                reason: "unsupported_kind",
              },
            ],
            warnings: [
              {
                code: "overlay_locale_dropped",
                deckPath: "Partial Deck",
                detail: "fr",
              },
            ],
          }),
          { status: 201 },
        ),
      ),
    );

    const { container } = await renderImportDialog({ open: true, onClose });
    const dialog = screen.getByRole("dialog", { name: "Import deck" });

    await user.click(within(dialog).getByRole("button", { name: "Paste JSON" }));
    fireEvent.change(within(dialog).getByLabelText("Deck JSON"), {
      target: { value: JSON.stringify(VALID_DECK_PAYLOAD) },
    });
    await user.click(within(dialog).getByRole("button", { name: "Import deck" }));

    expect(await within(dialog).findByText("Imported with notes")).toBeInTheDocument();
    const focusWrapper = dialog.querySelector(".deck-import-report-focus");
    expect(focusWrapper).not.toBeNull();
    expect(document.activeElement).toBe(focusWrapper);

    // Single calm inline tabular summary line.
    expect(
      within(dialog).getByText("2 decks · 5 entries imported · 2 duplicates skipped"),
    ).toBeInTheDocument();
    expect(within(dialog).getByText("3 unresolved entries")).toBeInTheDocument();

    // Known kinds render accessible EntityStamp icons; unknown kind falls back to a text badge.
    expect(within(dialog).getByRole("img", { name: "Kanji" })).toBeInTheDocument();
    expect(within(dialog).getByRole("img", { name: "Vocabulary" })).toBeInTheDocument();
    expect(within(dialog).getByText("grammar")).toHaveClass("badge");

    expect(within(dialog).getByText("Not found in local lexicon")).toBeInTheDocument();
    expect(within(dialog).getByText("Matched multiple entries")).toBeInTheDocument();
    expect(within(dialog).getByText("Unsupported entry kind")).toBeInTheDocument();
    expect(within(dialog).getByText("1 adjustment note")).toBeInTheDocument();
    expect(
      within(dialog).getByText("Unsupported deck language skipped in Partial Deck (fr)."),
    ).toBeInTheDocument();
    expect(onClose).not.toHaveBeenCalled();

    expectNoInjectedMarkup(container);
    expect(await axe(container)).toHaveNoViolations();

    await user.click(within(dialog).getByRole("button", { name: "Open imported deck" }));
    expect(onClose).toHaveBeenCalledTimes(1);
    expect(screen.getByTestId("router-location")).toHaveTextContent("/decks/col_partial");
  });

  it("shows visibility selector only to curators on root imports inside options, never to learners or sub-deck imports", async () => {
    const user = userEvent.setup();
    const receivedBodies: unknown[] = [];

    // 1) Learner on root import: no visibility selector even after opening options.
    server.use(...mswAuthHandlers({ capabilities: ["lexicon.read"], globalRole: "user" }));
    await renderImportDialog({ open: true, onClose: vi.fn() });
    const learnerDialog = await screen.findByRole("dialog", { name: "Import deck" });
    await openImportOptions(user, learnerDialog);
    expect(
      within(learnerDialog).queryByRole("radiogroup", { name: "Visibility" }),
    ).not.toBeInTheDocument();
    cleanup();

    // 2) Curator on root import: visibility selector visible inside options and submits chosen visibility.
    server.use(
      ...mswAuthHandlers({
        capabilities: ["lexicon.read", "collections.publish"],
        globalRole: "curator",
      }),
      http.post("*/api/v1/collections/import", async ({ request }) => {
        receivedBodies.push(await request.json());
        return HttpResponse.json(makeImportResult(), { status: 201 });
      }),
    );
    await renderImportDialog({ open: true, onClose: vi.fn() });
    const curatorDialog = await screen.findByRole("dialog", { name: "Import deck" });
    await openImportOptions(user, curatorDialog);
    const visGroup = await within(curatorDialog).findByRole("radiogroup", { name: "Visibility" });
    await user.click(within(visGroup).getByRole("radio", { name: "Published" }));
    await user.click(within(curatorDialog).getByRole("button", { name: "Paste JSON" }));
    fireEvent.change(within(curatorDialog).getByLabelText("Deck JSON"), {
      target: { value: JSON.stringify(VALID_DECK_PAYLOAD) },
    });
    await user.click(within(curatorDialog).getByRole("button", { name: "Import deck" }));
    await waitFor(() => expect(receivedBodies).toHaveLength(1));
    expect(receivedBodies[0]).toMatchObject({ visibility: "published" });
    cleanup();

    // 3) Curator on sub-deck import (parentId set): NO visibility selector, parentId sent.
    server.use(
      ...mswAuthHandlers({
        capabilities: ["lexicon.read", "collections.publish"],
        globalRole: "curator",
      }),
      http.post("*/api/v1/collections/import", async ({ request }) => {
        receivedBodies.push(await request.json());
        return HttpResponse.json(makeImportResult(), { status: 201 });
      }),
    );
    await renderImportDialog({
      open: true,
      onClose: vi.fn(),
      parentId: "col_parent",
      parentTitle: "Course Root",
    });
    const subDialog = await screen.findByRole("dialog", {
      name: 'Import deck into "Course Root"',
    });
    await openImportOptions(user, subDialog);
    expect(
      within(subDialog).queryByRole("radiogroup", { name: "Visibility" }),
    ).not.toBeInTheDocument();
    await user.click(within(subDialog).getByRole("button", { name: "Paste JSON" }));
    fireEvent.change(within(subDialog).getByLabelText("Deck JSON"), {
      target: { value: JSON.stringify(VALID_DECK_PAYLOAD) },
    });
    await user.click(within(subDialog).getByRole("button", { name: "Import deck" }));
    await waitFor(() => expect(receivedBodies).toHaveLength(2));
    expect(receivedBodies[1]).toMatchObject({ parentId: "col_parent" });
    expect(receivedBodies[1]).not.toHaveProperty("visibility");
  });

  it("auto-opens collapsed options on 422 option field error and supports fail -> skip retry", async () => {
    const user = userEvent.setup();
    const receivedBodies: unknown[] = [];

    server.use(
      ...mswAuthHandlers(),
      http.post("*/api/v1/collections/import", async ({ request }) => {
        const body = (await request.json()) as {
          unresolvedEntryPolicy: string;
          titleOverride?: string;
        };
        receivedBodies.push(body);
        if (receivedBodies.length === 1) {
          return HttpResponse.json(
            {
              code: "validation.failed",
              message: "Invalid title override",
              issues: [
                { field: "titleOverride", code: "collection.title.too_long", params: { max: 120 } },
              ],
            },
            { status: 422 },
          );
        }
        if (body.unresolvedEntryPolicy === "fail") {
          return HttpResponse.json(
            {
              code: "validation.failed",
              message: "Unresolved entries",
              issues: [
                {
                  field: "payload.deck.items[0].entry",
                  code: "collection.import.entry_unresolved",
                  params: { kind: "kanji", key: "龍", reason: "not_found" },
                },
              ],
            },
            { status: 422 },
          );
        }
        return HttpResponse.json(makeImportResult(), { status: 201 });
      }),
    );

    const onClose = vi.fn();
    await renderImportDialog({ open: true, onClose });
    const dialog = screen.getByRole("dialog", { name: "Import deck" });
    const optionsDetails = within(dialog).getByText("Import options").closest("details");
    expect(optionsDetails?.open).toBe(false);

    await user.click(within(dialog).getByRole("button", { name: "Paste JSON" }));
    fireEvent.change(within(dialog).getByLabelText("Deck JSON"), {
      target: { value: JSON.stringify(VALID_DECK_PAYLOAD) },
    });

    // 1) Server returns 422 on titleOverride while options are collapsed -> details auto-opens!
    await user.click(within(dialog).getByRole("button", { name: "Import deck" }));
    await waitFor(() => {
      expect(optionsDetails?.open).toBe(true);
    });
    expect(
      await within(dialog).findByText("Title must be 120 characters or fewer."),
    ).toBeInTheDocument();

    // 2) Switch policy to Fail import -> 422 unresolved error preserved; switch back to Skip & report -> succeeds.
    const policyGroup = within(dialog).getByRole("radiogroup", {
      name: "If an entry is missing from this lexicon",
    });
    await user.click(within(policyGroup).getByRole("radio", { name: "Fail import" }));
    await user.click(within(dialog).getByRole("button", { name: "Import deck" }));

    expect(
      await within(dialog).findByText('Entry "龍" could not be resolved in the local lexicon.'),
    ).toBeInTheDocument();
    expect(onClose).not.toHaveBeenCalled();

    await user.click(within(policyGroup).getByRole("radio", { name: "Skip & report" }));
    await user.click(within(dialog).getByRole("button", { name: "Import deck" }));

    await waitFor(() => expect(receivedBodies).toHaveLength(3));
    expect(receivedBodies[1]).toMatchObject({ unresolvedEntryPolicy: "fail" });
    expect(receivedBodies[2]).toMatchObject({ unresolvedEntryPolicy: "skip" });
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it("routes dialog-wide drag-and-drop: file over Paste auto-switches to Upload preserving paste, text over Upload auto-switches to Paste, native textarea drop untouched, busy drop prevents default", async () => {
    const user = userEvent.setup();
    server.use(...mswAuthHandlers());
    await renderImportDialog({ open: true, onClose: vi.fn() });
    const dialog = screen.getByRole("dialog", { name: "Import deck" });
    const form = dialog.querySelector("form") as HTMLFormElement;

    // 1) Dropping plain text JSON onto the Upload tab loads pasteText and auto-switches to Paste JSON.
    const pastedJson = JSON.stringify(VALID_DECK_PAYLOAD);
    const textTransfer = {
      types: ["text/plain"],
      files: [],
      dropEffect: "none",
      getData: (type: string) => (type === "text/plain" ? pastedJson : ""),
    };
    fireEvent.dragEnter(form, { dataTransfer: textTransfer });
    expect(within(dialog).getByText("Drop JSON text to paste")).toBeInTheDocument();
    expect(textTransfer.dropEffect).toBe("copy");

    fireEvent.drop(form, { dataTransfer: textTransfer });
    const textarea = await within(dialog).findByLabelText("Deck JSON");
    expect(textarea).toHaveValue(pastedJson);
    expect(within(dialog).getByText("JLPT N5 Core")).toBeInTheDocument();

    // 2) Dragging plain text directly onto the Paste JSON textarea is NOT intercepted (native drop preserved).
    const nativeTextDragOver = createEvent.dragOver(textarea, {
      dataTransfer: { types: ["text/plain"], files: [], dropEffect: "none" },
    });
    fireEvent(textarea, nativeTextDragOver);
    expect(nativeTextDragOver.defaultPrevented).toBe(false);

    // 3) Dropping a .json file over the Paste JSON tab auto-switches to Upload file while preserving pasteText.
    const filePayload = {
      format: DECK_EXPORT_FORMAT_V1,
      deck: { title: "Dropped File Deck", items: [] },
    };
    const droppedFile = new File([JSON.stringify(filePayload)], "dropped.momiji-deck.json", {
      type: "application/json",
    });
    const fileTransfer = {
      types: ["Files"],
      files: [droppedFile],
      dropEffect: "none",
      getData: () => "",
    };
    fireEvent.dragEnter(textarea, { dataTransfer: fileTransfer });
    expect(within(dialog).getByText("Drop JSON file to load")).toBeInTheDocument();
    fireEvent.drop(textarea, { dataTransfer: fileTransfer });

    expect(await within(dialog).findByText("Dropped File Deck")).toBeInTheDocument();
    expect(within(dialog).getByText("Selected file: dropped.momiji-deck.json")).toBeInTheDocument();

    // Switching back to Paste JSON proves pasteText was preserved intact.
    await user.click(within(dialog).getByRole("button", { name: "Paste JSON" }));
    expect(within(dialog).getByLabelText("Deck JSON")).toHaveValue(pastedJson);
    await user.click(within(dialog).getByRole("button", { name: "Upload file" }));

    // 4) Dropping a file while busy calls preventDefault(), sets dropEffect='none', and ignores the drop.
    let resolveSlowRead: (value: string) => void = () => {};
    const slowFile = new File(["{}"], "slow.json", { type: "application/json" });
    vi.spyOn(slowFile, "text").mockImplementation(
      () =>
        new Promise<string>((resolve) => {
          resolveSlowRead = resolve;
        }),
    );
    fireEvent.drop(form, {
      dataTransfer: { types: ["Files"], files: [slowFile], dropEffect: "none", getData: () => "" },
    });
    expect(await within(dialog).findByText("Reading file…")).toBeInTheDocument();

    const busyTransfer = {
      types: ["Files"],
      files: [droppedFile],
      dropEffect: "copy",
      getData: () => "",
    };
    const busyDragOver = createEvent.dragOver(form, { dataTransfer: busyTransfer });
    fireEvent(form, busyDragOver);
    expect(busyDragOver.defaultPrevented).toBe(true);
    expect(busyTransfer.dropEffect).toBe("none");

    const busyDrop = createEvent.drop(form, { dataTransfer: busyTransfer });
    fireEvent(form, busyDrop);
    expect(busyDrop.defaultPrevented).toBe(true);
    expect(within(dialog).getByText("Selected file: slow.json")).toBeInTheDocument();

    resolveSlowRead(JSON.stringify(VALID_DECK_PAYLOAD));
    expect(await within(dialog).findByText("JLPT N5 Core")).toBeInTheDocument();
  });

  it("handles read_failed, same-file re-selection after error, includeNotes: false, and dialog reopen reset", async () => {
    const user = userEvent.setup();
    const receivedBodies: unknown[] = [];

    server.use(
      ...mswAuthHandlers(),
      http.post("*/api/v1/collections/import", async ({ request }) => {
        receivedBodies.push(await request.json());
        return HttpResponse.json(makeImportResult(), { status: 201 });
      }),
    );

    const onClose = vi.fn();
    const { rerenderDialog } = await renderImportDialog({ open: true, onClose });
    const dialog = screen.getByRole("dialog", { name: "Import deck" });
    const fileInput = dialog.querySelector('input[type="file"]') as HTMLInputElement;

    // 1) Unreadable file surfaces read_failed.
    const unreadable = new File(["{}"], "same.json", { type: "application/json" });
    vi.spyOn(unreadable, "text").mockRejectedValue(new Error("I/O error"));
    fireEvent.change(fileInput, { target: { files: [unreadable] } });
    expect(
      await within(dialog).findByText("Could not read the selected file."),
    ).toBeInTheDocument();

    // 2) Re-selecting a fixed file with the exact same filename succeeds because input.value was cleared.
    const fixedSameName = new File([JSON.stringify(VALID_DECK_PAYLOAD)], "same.json", {
      type: "application/json",
    });
    fireEvent.change(fileInput, { target: { files: [fixedSameName] } });
    expect(await within(dialog).findByText("JLPT N5 Core")).toBeInTheDocument();

    // 3) Unchecking includeNotes sends includeNotes: false.
    await openImportOptions(user, dialog);
    const notesCheckbox = within(dialog).getByLabelText("Import shared entry notes");
    expect(notesCheckbox).toBeChecked();
    await user.click(notesCheckbox);
    expect(notesCheckbox).not.toBeChecked();

    await user.click(within(dialog).getByRole("button", { name: "Import deck" }));
    await waitFor(() => expect(receivedBodies).toHaveLength(1));
    expect(receivedBodies[0]).toMatchObject({ includeNotes: false });

    // 4) Closing and reopening resets all state cleanly including collapsed options.
    rerenderDialog({ open: false, onClose });
    rerenderDialog({ open: true, onClose });
    const reopened = await screen.findByRole("dialog", { name: "Import deck" });
    expect(within(reopened).getByText("Drop a .json deck file here")).toBeInTheDocument();
    expect(within(reopened).getByText("Import options").closest("details")?.open).toBe(false);
    expect(within(reopened).getByRole("button", { name: "Import deck" })).toBeDisabled();
  });

  it("links Paste JSON parse error via aria-describedby and renders XSS report payloads inertly", async () => {
    const user = userEvent.setup();
    server.use(
      ...mswAuthHandlers(),
      http.post("*/api/v1/collections/import", () =>
        HttpResponse.json(
          makeImportResult({
            collection: makeDetail({ id: "col_xss", title: XSS.title }),
            unresolvedItems: [
              {
                deckPath: XSS.title,
                kind: "kanji",
                key: XSS.note,
                label: XSS.styled,
                reason: "not_found",
              },
            ],
            warnings: [
              {
                code: "overlay_rule_pruned",
                deckPath: XSS.title,
                detail: XSS.description,
              },
            ],
          }),
          { status: 201 },
        ),
      ),
    );

    const { container } = await renderImportDialog({ open: true, onClose: vi.fn() });
    const dialog = screen.getByRole("dialog", { name: "Import deck" });

    await user.click(within(dialog).getByRole("button", { name: "Paste JSON" }));
    const textarea = within(dialog).getByLabelText("Deck JSON");
    fireEvent.change(textarea, { target: { value: "{bad json" } });

    expect(textarea).toHaveAttribute("aria-invalid", "true");
    const describedBy = textarea.getAttribute("aria-describedby");
    expect(describedBy).toBeTruthy();
    const errorEl = describedBy ? document.getElementById(describedBy) : null;
    expect(errorEl).toHaveTextContent("Could not parse JSON. Check that the input is valid JSON.");

    // Clear JSON affordance resets textarea and clears parse error.
    await user.click(within(dialog).getByRole("button", { name: "Clear JSON" }));
    expect(textarea).toHaveValue("");
    expect(textarea).not.toHaveAttribute("aria-invalid", "true");

    // Valid paste submits and renders XSS report fields strictly as text.
    fireEvent.change(textarea, { target: { value: JSON.stringify(VALID_DECK_PAYLOAD) } });
    await user.click(within(dialog).getByRole("button", { name: "Import deck" }));

    expect(await within(dialog).findByText("Imported with notes")).toBeInTheDocument();
    expect(within(dialog).getByText(XSS.styled)).toBeInTheDocument();
    expect(
      within(dialog).getByText(`Card customization adjusted in ${XSS.title} (${XSS.description}).`),
    ).toBeInTheDocument();
    expectNoInjectedMarkup(container);
  });
});
