import { ApiError } from "@momiji/core/api";
import { cleanup, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ApiErrorBanner } from "../../ui";
import { CloneCollectionDialog } from "./CloneCollectionDialog";
import {
  installCollectionsMatchMediaStub,
  jsonResponse,
  renderCollectionsHarness,
} from "./collectionsTestHarness";

describe("CloneCollectionDialog", () => {
  beforeEach(() => {
    installCollectionsMatchMediaStub();
  });

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  it("splits highlighted vs unhighlighted validation issues in ApiErrorBanner and supports CloneCollectionDialog field errors", async () => {
    const err = new ApiError({
      status: 422,
      code: "validation.failed",
      message: "Raw backend fallback",
      issues: [
        { field: "title", code: "collection.title.required" },
        { field: "unknownField", code: "collection.text.invalid" },
      ],
    });

    vi.stubGlobal(
      "fetch",
      vi.fn(async () =>
        jsonResponse(
          {
            code: err.code,
            message: err.message,
            details: { errors: err.issues },
          },
          422,
        ),
      ),
    );

    await renderCollectionsHarness(
      <>
        <ApiErrorBanner error={err} namespace="collections" highlightedFields={["title"]} />
        <CloneCollectionDialog
          open={true}
          onClose={vi.fn()}
          collectionId="col_1"
          initialTitle="Source Deck"
          initialDescription=""
        />
      </>,
      { withRouter: true },
    );

    expect(screen.queryByText("Title is required.")).not.toBeInTheDocument();
    expect(screen.getByText(/Text contains unsupported control/)).toBeInTheDocument();
    expect(await screen.findByRole("dialog", { name: "Clone deck" })).toBeInTheDocument();
  });
});
