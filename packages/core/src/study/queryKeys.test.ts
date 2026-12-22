import { describe, expect, it } from "vitest";
import { studyKeys } from "./queryKeys.js";

describe("studyKeys", () => {
  it("builds stable hierarchical query keys", () => {
    expect(studyKeys.all).toEqual(["study"]);
    expect(studyKeys.lists()).toEqual(["study", "list"]);
    expect(studyKeys.list()).toEqual(["study", "list", {}]);
    expect(studyKeys.list({ status: "completed", limit: 10 })).toEqual([
      "study",
      "list",
      { status: "completed", limit: 10 },
    ]);
    expect(studyKeys.active()).toEqual(["study", "list", { status: "active" }]);
    expect(studyKeys.active("")).toEqual(["study", "list", { status: "active" }]);
    expect(studyKeys.active("col_123")).toEqual([
      "study",
      "list",
      { status: "active", sourceCollectionId: "col_123" },
    ]);
    expect(studyKeys.details()).toEqual(["study", "detail"]);
    expect(studyKeys.detail("ses_456")).toEqual(["study", "detail", "ses_456"]);
  });
});
