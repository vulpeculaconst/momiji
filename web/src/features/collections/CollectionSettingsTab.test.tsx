import { cleanup, fireEvent, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { CollectionSettingsTab } from "./CollectionSettingsTab";
import {
  installCollectionsMatchMediaStub,
  jsonResponse,
  makeDetail,
  renderCollectionsHarness,
} from "./collectionsTestHarness";

describe("CollectionSettingsTab", () => {
  beforeEach(() => {
    installCollectionsMatchMediaStub();
  });

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  it("preserves child defaults inheritance and renders inherited languages read-only", async () => {
    const updatePayloads: Array<Record<string, unknown>> = [];
    const childDeckDetail = makeDetail({
      id: "col_ch4",
      title: "Chapter 4",
      parentId: "col_genki",
      depth: 1,
      settings: {
        defaultIncludeComponents: null,
        defaultSkipEarlierItems: null,
      },
      effectiveSettings: {
        defaultIncludeComponents: "direct",
        defaultSkipEarlierItems: true,
        enabledLocales: ["en", "de"],
        primaryLocale: "en",
      },
    });

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        const method = init?.method ?? (input instanceof Request ? input.method : "GET");
        if (url.includes("/api/v1/collections/col_ch4") && method === "PATCH") {
          const rawBody =
            input instanceof Request ? await input.clone().text() : String(init?.body ?? "{}");
          updatePayloads.push(JSON.parse(rawBody) as Record<string, unknown>);
          return jsonResponse(childDeckDetail);
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    await renderCollectionsHarness(
      <CollectionSettingsTab collection={childDeckDetail} locale="en" allowPublish={true} />,
      { withRouter: true },
    );

    const inheritCheckboxes = screen.getAllByRole("checkbox", {
      name: /Inherit from parent deck/,
    });
    expect(inheritCheckboxes).toHaveLength(1);
    expect(inheritCheckboxes[0]).toBeChecked();
    expect(screen.getByText(/EN · DE/)).toBeInTheDocument();

    fireEvent.change(screen.getByLabelText("Title"), {
      target: { value: "Chapter 4 Revised" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Save settings" }));

    await waitFor(() => {
      expect(updatePayloads).toHaveLength(1);
    });
    expect(updatePayloads[0]).toMatchObject({
      title: "Chapter 4 Revised",
      settings: {
        defaultIncludeComponents: null,
        defaultSkipEarlierItems: null,
      },
    });
  });

  it("lets root decks toggle multiple study languages and choose a primary language", async () => {
    const updatePayloads: Array<Record<string, unknown>> = [];
    const rootDeckDetail = makeDetail({
      id: "col_root_edit",
      title: "Root Curriculum",
      parentId: null,
      depth: 0,
      children: [],
    });

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        const method = init?.method ?? (input instanceof Request ? input.method : "GET");
        if (url.includes("/api/v1/collections/col_root_edit") && method === "PATCH") {
          const rawBody =
            input instanceof Request ? await input.clone().text() : String(init?.body ?? "{}");
          updatePayloads.push(JSON.parse(rawBody) as Record<string, unknown>);
          return jsonResponse(rootDeckDetail);
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    await renderCollectionsHarness(
      <CollectionSettingsTab collection={rootDeckDetail} locale="en" allowPublish={true} />,
      { withRouter: true },
    );

    expect(
      screen.queryByRole("checkbox", { name: /Inherit from parent deck/ }),
    ).not.toBeInTheDocument();
    expect(screen.getByRole("radiogroup", { name: "Visibility" })).toBeInTheDocument();

    // Only English enabled initially -> English checkbox disabled as last enabled locale, no Primary Language selector.
    const enCheckbox = screen.getByRole("checkbox", { name: "English" });
    const deCheckbox = screen.getByRole("checkbox", { name: "German" });
    expect(enCheckbox).toBeChecked();
    expect(enCheckbox).toBeDisabled();
    expect(deCheckbox).not.toBeChecked();
    expect(screen.queryByRole("radiogroup", { name: "Primary language" })).not.toBeInTheDocument();

    // Enable German -> Primary language radio group appears.
    fireEvent.click(deCheckbox);
    expect(deCheckbox).toBeChecked();
    expect(enCheckbox).toBeEnabled();
    expect(screen.getByRole("radiogroup", { name: "Primary language" })).toBeInTheDocument();

    fireEvent.click(screen.getByRole("radio", { name: "German" }));
    fireEvent.click(screen.getByRole("button", { name: "Save settings" }));

    await waitFor(() => {
      expect(updatePayloads).toHaveLength(1);
    });
    expect(updatePayloads[0]).toMatchObject({
      settings: {
        enabledLocales: ["en", "de"],
        primaryLocale: "de",
      },
    });
  });

  it("renders non-blocking external kanji warning when root deck visibility is published", async () => {
    const rootDeckDetail = makeDetail({
      id: "col_pub",
      title: "Published Curriculum",
      parentId: null,
      depth: 0,
      visibility: "published",
      children: [],
    });

    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url =
          typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
        if (url.includes("/api/v1/collections/col_pub/external-kanji")) {
          return jsonResponse({
            collectionId: "col_pub",
            externalKanjiCount: 1,
            affectedVocabCount: 2,
            items: [
              {
                entryId: "k_katsu",
                character: "活",
                displayName: "lively",
                vocabRefs: [
                  { entryId: "v_seikatsu", displayForm: "生活", gloss: "daily life" },
                  { entryId: "v_katsudou", displayForm: "活動", gloss: "activity" },
                ],
              },
            ],
          });
        }
        return jsonResponse({ code: "not_found", message: "Not found" }, 404);
      }),
    );

    await renderCollectionsHarness(
      <CollectionSettingsTab collection={rootDeckDetail} locale="en" allowPublish={true} />,
      { withRouter: true },
    );

    const alert = (await screen.findByText("Publishing with external kanji")).closest(
      '[role="alert"]',
    ) as HTMLElement;
    expect(alert).not.toBeNull();
    expect(alert).toHaveTextContent("活");
    expect(alert).toHaveTextContent("Affects 2 vocabulary words.");
    expect(screen.getByRole("button", { name: "Save settings" })).toBeEnabled();
  });
});
