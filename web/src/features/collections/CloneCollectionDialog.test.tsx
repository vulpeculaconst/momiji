import { ApiError } from "@momiji/core/api";
import { plainTextToRichDoc } from "@momiji/core/richtext";
import { cleanup, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http } from "msw";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { setupMswServer } from "../../__tests__/mswServer";
import { ApiErrorBanner } from "../../ui/AlertBanner/ApiErrorBanner";
import { CloneCollectionDialog } from "./CloneCollectionDialog";
import {
  expectNoInjectedMarkup,
  installCollectionsMatchMediaStub,
  jsonResponse,
  mswApiError,
  renderCollectionsHarness,
  XSS,
} from "./collectionsTestHarness";

const server = setupMswServer();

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
          initialDescription={null}
        />
      </>,
      { withRouter: true },
    );

    expect(screen.queryByText("Title is required.")).not.toBeInTheDocument();
    expect(screen.getByText(/Text contains unsupported control/)).toBeInTheDocument();
    expect(await screen.findByRole("dialog", { name: "Clone deck" })).toBeInTheDocument();
  });
});

describe("CloneCollectionDialog accessibility & security", () => {
  beforeEach(() => {
    installCollectionsMatchMediaStub();
  });

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("renders XSS initial title/description strictly as text, fails closed on 403 clone, and passes axe", async () => {
    const user = userEvent.setup();
    const clonedBodies: unknown[] = [];
    server.use(
      http.post("*/api/v1/collections/col_1/clone", async ({ request }) => {
        clonedBodies.push(await request.json());
        return mswApiError(403, "auth.forbidden");
      }),
    );

    const { container } = await renderCollectionsHarness(
      <CloneCollectionDialog
        open={true}
        onClose={vi.fn()}
        collectionId="col_1"
        initialTitle={XSS.title}
        initialDescription={plainTextToRichDoc(XSS.description)}
      />,
      { withRouter: true },
    );

    const dialog = await screen.findByRole("dialog", { name: "Clone deck" });
    expect(within(dialog).getByLabelText("New title")).toHaveValue(`${XSS.title} (Clone)`);
    expect(
      await within(dialog).findByRole("textbox", { name: "Description (optional)" }),
    ).toHaveTextContent(XSS.description);
    expectNoInjectedMarkup(container);
    expect(await axe(container)).toHaveNoViolations();

    await user.click(within(dialog).getByRole("button", { name: "Clone" }));

    expect(await within(dialog).findByRole("alert")).toBeInTheDocument();
    expect(clonedBodies).toHaveLength(1);
    expect(screen.getByRole("dialog", { name: "Clone deck" })).toBeInTheDocument();
    expectNoInjectedMarkup(container);
    expect(await axe(container)).toHaveNoViolations();
  });
});
