import { cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { AddToCollectionDialog } from "./AddToCollectionDialog";
import {
  installCollectionsMatchMediaStub,
  jsonResponse,
  makeDetail,
  makeSummary,
  renderCollectionsHarness,
} from "./collectionsTestHarness";

describe("AddToCollectionDialog", () => {
  beforeEach(() => {
    installCollectionsMatchMediaStub();
  });

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  it("renders AddToCollectionDialog with indented tree decks, deck-defaulted Components popover, and toast-only outcome", async () => {
    const addRequests: Array<{ deckId: string; body: Record<string, unknown> }> = [];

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
        if (url.includes("/api/v1/collections?") && method === "GET") {
          return jsonResponse({
            items: [makeSummary({ id: "col_genki", title: "Genki I", childCount: 1 })],
            total: 1,
          });
        }
        if (url.includes("/api/v1/collections/col_genki") && method === "GET") {
          return jsonResponse(
            makeDetail({
              id: "col_genki",
              title: "Genki I",
              children: [
                {
                  id: "col_lesson1",
                  title: "Lesson 1",
                  description: "",
                  position: 0,
                  itemCount: 0,
                  totalItemCount: 0,
                  childCount: 0,
                  settings: {
                    defaultIncludeComponents: "recursive",
                    defaultSkipEarlierItems: true,
                    learnerOverlayPolicy: {
                      allowOverlays: null,
                      allowReadings: null,
                      allowMeanings: null,
                      allowMnemonics: null,
                    },
                  },
                  effectiveSettings: {
                    defaultIncludeComponents: "recursive",
                    defaultSkipEarlierItems: true,
                    learnerOverlayPolicy: {
                      allowOverlays: true,
                      allowReadings: true,
                      allowMeanings: true,
                      allowMnemonics: true,
                    },
                  },
                  updatedAt: "2026-12-13T09:00:00Z",
                },
              ],
            }),
          );
        }
        if (url.includes("/api/v1/collections/col_lesson1/items") && method === "POST") {
          const rawBody =
            input instanceof Request ? await input.clone().text() : String(init?.body ?? "{}");
          addRequests.push({
            deckId: "col_lesson1",
            body: JSON.parse(rawBody) as Record<string, unknown>,
          });
          return jsonResponse({
            added: [
              { entryId: "k_sakura", kind: "kanji", addedAsComponent: false },
              { entryId: "k_comp_1", kind: "kanji", addedAsComponent: true },
              { entryId: "rad_comp_2", kind: "radical", addedAsComponent: true },
            ],
            addedCount: 3,
            skippedAlreadyPresentCount: 0,
            skippedEarlierCount: 0,
            skippedAlreadyPresent: [],
            skippedCoveredByEarlierItems: [],
          });
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    const onClose = vi.fn();
    await renderCollectionsHarness(
      <AddToCollectionDialog
        open={true}
        onClose={onClose}
        entryId="k_sakura"
        entryKind="kanji"
        entryLabel="桜 (cherry blossom)"
      />,
    );

    const dialog = await screen.findByRole("dialog", { name: "Add to deck" });
    fireEvent.click(within(dialog).getByRole("button", { name: "New deck" }));
    expect(dialog.querySelectorAll(".btn-primary")).toHaveLength(1);
    const inlineCreateForm = dialog.querySelector(".collection-add-child-form") as HTMLElement;
    fireEvent.click(within(inlineCreateForm).getByRole("button", { name: "Cancel" }));

    const lessonBtn = await within(dialog).findByRole("button", { name: /Lesson 1/ });
    fireEvent.click(lessonBtn);

    // Default component inclusion updates to the chosen deck's effectiveSettings ("All nested")
    expect(
      within(dialog).getByRole("button", { name: /Components: All nested/ }),
    ).toBeInTheDocument();

    fireEvent.click(within(dialog).getByRole("button", { name: "Add" }));
    await waitFor(() => {
      expect(addRequests).toHaveLength(1);
    });
    expect(addRequests[0]).toEqual({
      deckId: "col_lesson1",
      body: {
        entries: [{ entryId: "k_sakura" }],
        includeComponents: "recursive",
        skipEarlierItems: true,
      },
    });
    expect(onClose).toHaveBeenCalled();
    expect(
      (await screen.findAllByText(/Added 桜 \(cherry blossom\)/)).length,
    ).toBeGreaterThanOrEqual(1);
  });
});
