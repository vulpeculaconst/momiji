import type { DeckImportResultDTO } from "@momiji/core/api";
import { DECK_EXPORT_FORMAT_V1, MAX_DECK_IMPORT_BYTES } from "@momiji/core/collections";
import { createI18nInstance } from "@momiji/core/i18n";
import { ApiClientProvider } from "@momiji/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter, useLocation } from "react-router";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { setupMswServer } from "../../__tests__/mswServer";
import { apiClient, subscribeAuthError } from "../../lib/api";
import { ToastProvider } from "../../ui";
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

async function renderImportDialog(props: ImportCollectionDialogProps) {
  const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });

  const view = render(
    <I18nextProvider i18n={i18n}>
      <QueryClientProvider client={queryClient}>
        <MemoryRouter initialEntries={["/decks"]}>
          <ToastProvider>
            <ApiClientProvider client={apiClient}>
              <AuthProvider subscribeAuthError={subscribeAuthError}>
                <LocationProbe />
                <ImportCollectionDialog {...props} />
              </AuthProvider>
            </ApiClientProvider>
          </ToastProvider>
        </MemoryRouter>
      </QueryClientProvider>
    </I18nextProvider>,
  );

  // Wait for auth /me hydration so capability-gated UI stabilizes.
  await waitFor(() => {
    expect(screen.getByRole("dialog")).toBeInTheDocument();
  });

  return { ...view, queryClient };
}

describe("ImportCollectionDialog", () => {
  beforeEach(() => {
    installCollectionsMatchMediaStub();
  });

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("uploads a valid .json file, shows summary, submits import, closes, toasts, and navigates on clean result", async () => {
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

    const fileInput = dialog.querySelector('input[type="file"]') as HTMLInputElement;
    const file = new File([JSON.stringify(VALID_DECK_PAYLOAD)], "jlpt-n5.momiji-deck.json", {
      type: "application/json",
    });
    await user.upload(fileInput, file);

    expect(await within(dialog).findByText("Deck preview: JLPT N5 Core")).toBeInTheDocument();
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

  it("supports the Paste JSON tab end-to-end with title override and inert XSS handling", async () => {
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

    expect(await within(dialog).findByText(`Deck preview: ${XSS.title}`)).toBeInTheDocument();
    expect(within(dialog).getByText("1 deck · 1 entry")).toBeInTheDocument();
    expectNoInjectedMarkup(container);

    const titleInput = within(dialog).getByLabelText("Title override (optional)");
    await user.type(titleInput, "Custom Override");

    await user.click(within(dialog).getByRole("button", { name: "Import deck" }));

    await waitFor(() => {
      expect(receivedBodies).toHaveLength(1);
    });
    expect(receivedBodies[0]).toMatchObject({
      titleOverride: "Custom Override",
      unresolvedEntryPolicy: "skip",
    });
    expect(onClose).toHaveBeenCalledTimes(1);
    expect(screen.getByTestId("router-location")).toHaveTextContent("/decks/col_pasted");
  });

  it("transitions into the Import Report view when unresolved items, warnings, or duplicates are present", async () => {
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
    expect(within(dialog).getByText("2 decks created")).toBeInTheDocument();
    expect(within(dialog).getByText("5 entries imported")).toBeInTheDocument();
    expect(within(dialog).getByText("2 duplicates skipped")).toBeInTheDocument();
    expect(within(dialog).getByText("2 unresolved entries")).toBeInTheDocument();
    expect(within(dialog).getByText("Not found in local lexicon")).toBeInTheDocument();
    expect(within(dialog).getByText("Matched multiple entries")).toBeInTheDocument();
    expect(within(dialog).getByText("1 normalization warning")).toBeInTheDocument();
    expect(
      within(dialog).getByText("Unsupported overlay language dropped in Partial Deck (fr)."),
    ).toBeInTheDocument();
    expect(onClose).not.toHaveBeenCalled();

    expectNoInjectedMarkup(container);
    expect(await axe(container)).toHaveNoViolations();

    await user.click(within(dialog).getByRole("button", { name: "Open imported deck" }));
    expect(onClose).toHaveBeenCalledTimes(1);
    expect(screen.getByTestId("router-location")).toHaveTextContent("/decks/col_partial");
  });

  it("shows visibility selector only to curators on root imports, never to learners or sub-deck imports", async () => {
    const user = userEvent.setup();
    const receivedBodies: unknown[] = [];

    // 1) Learner on root import: no visibility selector.
    server.use(...mswAuthHandlers({ capabilities: ["lexicon.read"], globalRole: "user" }));
    await renderImportDialog({ open: true, onClose: vi.fn() });
    await waitFor(() => {
      expect(screen.getByRole("dialog", { name: "Import deck" })).toBeInTheDocument();
    });
    expect(screen.queryByRole("radiogroup", { name: "Visibility" })).not.toBeInTheDocument();
    cleanup();

    // 2) Curator on root import: visibility selector visible and submits chosen visibility.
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
    const visGroup = await screen.findByRole("radiogroup", { name: "Visibility" });
    await user.click(within(visGroup).getByRole("radio", { name: "Published" }));
    await user.click(screen.getByRole("button", { name: "Paste JSON" }));
    fireEvent.change(screen.getByLabelText("Deck JSON"), {
      target: { value: JSON.stringify(VALID_DECK_PAYLOAD) },
    });
    await user.click(screen.getByRole("button", { name: "Import deck" }));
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

  it("sends unresolvedEntryPolicy: 'fail' and preserves inputs on 422 API error for retry", async () => {
    const user = userEvent.setup();
    const receivedBodies: unknown[] = [];

    server.use(
      ...mswAuthHandlers(),
      http.post("*/api/v1/collections/import", async ({ request }) => {
        const body = (await request.json()) as { unresolvedEntryPolicy: string };
        receivedBodies.push(body);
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

    await user.click(within(dialog).getByRole("button", { name: "Paste JSON" }));
    fireEvent.change(within(dialog).getByLabelText("Deck JSON"), {
      target: { value: JSON.stringify(VALID_DECK_PAYLOAD) },
    });

    const policyGroup = within(dialog).getByRole("radiogroup", {
      name: "If an entry is missing from this lexicon",
    });
    await user.click(
      within(policyGroup).getByRole("radio", { name: "Fail import if any entry is missing" }),
    );
    await user.click(within(dialog).getByRole("button", { name: "Import deck" }));

    expect(
      await within(dialog).findByText('Entry "龍" could not be resolved in the local lexicon.'),
    ).toBeInTheDocument();
    expect(onClose).not.toHaveBeenCalled();

    // User inputs are preserved: switch back to skip and retry cleanly.
    await user.click(
      within(policyGroup).getByRole("radio", { name: "Skip missing entries and report" }),
    );
    await user.click(within(dialog).getByRole("button", { name: "Import deck" }));

    await waitFor(() => expect(receivedBodies).toHaveLength(2));
    expect(receivedBodies[0]).toMatchObject({ unresolvedEntryPolicy: "fail" });
    expect(receivedBodies[1]).toMatchObject({ unresolvedEntryPolicy: "skip" });
    expect(onClose).toHaveBeenCalledTimes(1);
  });
});
