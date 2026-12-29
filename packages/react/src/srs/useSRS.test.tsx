import { ApiError } from "@momiji/core/api";
import { describe, expect, it } from "vitest";
import { isSRSConflictError } from "./useSRS.js";

describe("isSRSConflictError", () => {
  it("recognizes recoverable 409 SRS conflict codes", () => {
    for (const code of [
      "srs.card_stale",
      "srs.card_not_reviewable",
      "srs.lesson_session_not_active",
      "srs.lesson_card_not_current",
      "srs.lesson_card_already_resolved",
      "srs.lesson_quiz_not_started",
      "srs.session_incompatible",
    ]) {
      expect(isSRSConflictError(new ApiError({ status: 409, code, message: "conflict" }))).toBe(
        true,
      );
    }
  });

  it("ignores non-409 statuses and unrelated error codes", () => {
    expect(
      isSRSConflictError(
        new ApiError({ status: 422, code: "srs.card_stale", message: "validation" }),
      ),
    ).toBe(false);
    expect(
      isSRSConflictError(
        new ApiError({ status: 409, code: "study.card_not_current", message: "study" }),
      ),
    ).toBe(false);
    expect(isSRSConflictError(new Error("network"))).toBe(false);
  });
});
