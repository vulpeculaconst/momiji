import { describe, expect, it } from "vitest";
import { ApiError } from "../api/client.js";
import { extractFieldError, hasApiFieldError, resolveFieldErrors } from "./errors.js";

describe("field error partitioning helpers", () => {
  it("extracts and partitions ApiError validation issues cleanly", () => {
    const err = new ApiError({
      status: 422,
      code: "validation.failed",
      message: "Validation failed",
      issues: [
        { field: "username", code: "validation.required" },
        { field: "email", code: "validation.invalid_email" },
        { code: "validation.conflict" },
      ],
    });

    expect(extractFieldError(err, "username")).toEqual({
      field: "username",
      code: "validation.required",
    });
    expect(extractFieldError(err, "missing")).toBeUndefined();
    expect(extractFieldError(err, "")).toBeUndefined();
    expect(hasApiFieldError(err, "email")).toBe(true);
    expect(hasApiFieldError(new Error("boom"), "email")).toBe(false);

    const partitioned = resolveFieldErrors(err, ["username"]);
    expect(partitioned.isValidation).toBe(true);
    expect(partitioned.byField.username?.code).toBe("validation.required");
    expect(partitioned.unhighlightedIssues).toHaveLength(2);
    expect(partitioned.bannerSuppressed).toBe(false);

    const allHighlighted = resolveFieldErrors(
      new ApiError({
        status: 422,
        code: "validation.failed",
        message: "Validation failed",
        issues: [{ field: "username", code: "validation.required" }],
      }),
      ["username"],
    );
    expect(allHighlighted.bannerSuppressed).toBe(true);
    expect(allHighlighted.unhighlightedIssues).toHaveLength(0);
  });

  it("handles ValidationIssue arrays and non-validation errors", () => {
    const issues = [
      { field: "title", code: "validation.required" },
      { field: "title", code: "validation.too_short" },
    ];
    expect(extractFieldError(issues, "title")).toEqual({
      field: "title",
      code: "validation.required",
    });

    const resolved = resolveFieldErrors(issues, ["title"]);
    expect(resolved.isValidation).toBe(true);
    expect(resolved.byField.title?.code).toBe("validation.required");
    expect(resolved.bannerSuppressed).toBe(true);

    const nonValidation = resolveFieldErrors(
      new ApiError({ status: 500, code: "internal_error", message: "boom" }),
      ["title"],
    );
    expect(nonValidation.isValidation).toBe(false);
    expect(nonValidation.bannerSuppressed).toBe(false);
    expect(nonValidation.issues).toHaveLength(0);
  });
});
