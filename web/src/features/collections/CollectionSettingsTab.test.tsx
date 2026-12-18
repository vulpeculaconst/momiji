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

  it("preserves child inheritance toggles on save and disables overlay categories with hint when Allow learner overlays is unchecked", async () => {
    const updatePayloads: Array<Record<string, unknown>> = [];
    const childDeckDetail = makeDetail({
      id: "col_ch4",
      title: "Chapter 4",
      parentId: "col_genki",
      depth: 1,
      settings: {
        defaultIncludeComponents: null,
        defaultSkipEarlierItems: null,
        learnerOverlayPolicy: {
          allowOverlays: null,
          allowReadings: null,
          allowMeanings: null,
          allowMnemonics: null,
        },
      },
      effectiveSettings: {
        defaultIncludeComponents: "direct",
        defaultSkipEarlierItems: true,
        learnerOverlayPolicy: {
          allowOverlays: true,
          allowReadings: true,
          allowMeanings: true,
          allowMnemonics: true,
        },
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
    expect(inheritCheckboxes).toHaveLength(2);
    expect(inheritCheckboxes[0]).toBeChecked();
    expect(inheritCheckboxes[1]).toBeChecked();

    fireEvent.click(inheritCheckboxes[1] as HTMLInputElement);
    const allowOverlaysCheckbox = screen.getByRole("checkbox", {
      name: "Allow learner overlays",
    });
    expect(allowOverlaysCheckbox).toBeEnabled();
    expect(allowOverlaysCheckbox).toBeChecked();

    fireEvent.click(allowOverlaysCheckbox);
    expect(allowOverlaysCheckbox).not.toBeChecked();
    expect(screen.getByRole("checkbox", { name: "Readings" })).toBeDisabled();
    expect(screen.getByRole("checkbox", { name: "Meanings & synonyms" })).toBeDisabled();
    expect(screen.getByRole("checkbox", { name: "Mnemonics & notes" })).toBeDisabled();
    expect(
      screen.getByText('Turn on "Allow learner overlays" to configure individual categories.'),
    ).toBeInTheDocument();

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
        learnerOverlayPolicy: {
          allowOverlays: false,
          allowReadings: true,
          allowMeanings: true,
          allowMnemonics: true,
        },
      },
    });
  });

  it("omits parent inheritance checkboxes and exposes Visibility radio group for root decks", async () => {
    const rootDeckDetail = makeDetail({
      id: "col_root_edit",
      title: "Root Curriculum",
      parentId: null,
      depth: 0,
      children: [],
    });

    await renderCollectionsHarness(
      <CollectionSettingsTab collection={rootDeckDetail} locale="en" allowPublish={true} />,
      { withRouter: true },
    );

    expect(
      screen.queryByRole("checkbox", { name: /Inherit from parent deck/ }),
    ).not.toBeInTheDocument();
    expect(screen.getByRole("radiogroup", { name: "Visibility" })).toBeInTheDocument();
  });
});
