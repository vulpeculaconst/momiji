import { describe, expect, it } from "vitest";
import { srsKeys } from "./queryKeys.js";

describe("srsKeys", () => {
  it("builds stable hierarchical query keys for invalidation", () => {
    expect(srsKeys.all).toEqual(["srs"]);
    expect(srsKeys.settings()).toEqual(["srs", "settings"]);
    expect(srsKeys.summary()).toEqual(["srs", "summary"]);
    expect(srsKeys.deckSummary("col_1")).toEqual(["srs", "deckSummary", "col_1"]);
    expect(srsKeys.enrollments()).toEqual(["srs", "enrollments"]);
    expect(srsKeys.lessonCandidates({ includeLocked: true })).toEqual([
      "srs",
      "lessonCandidates",
      { includeLocked: true },
    ]);
    expect(srsKeys.activeLessonSessions()).toEqual([
      "srs",
      "lessonSessions",
      "list",
      { status: "active" },
    ]);
    expect(srsKeys.activeLessonSessions("col_1")).toEqual([
      "srs",
      "lessonSessions",
      "list",
      { status: "active", collectionId: "col_1" },
    ]);
    expect(srsKeys.lessonSessionDetail("ls_1")).toEqual([
      "srs",
      "lessonSessions",
      "detail",
      "ls_1",
    ]);
    expect(srsKeys.reviewQueue({ collectionId: "col_1", limit: 25 })).toEqual([
      "srs",
      "reviewQueue",
      { collectionId: "col_1", limit: 25 },
    ]);
    expect(srsKeys.cards({ status: "known" })).toEqual(["srs", "cards", { status: "known" }]);
  });
});
