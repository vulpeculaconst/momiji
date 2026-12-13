import { describe, expect, it } from "vitest";
import {
  enqueueToast,
  markToastClosing,
  normalizeToastMessage,
  removeToast,
  type ToastRecord,
} from "./index.js";

function makeToast(id: string): ToastRecord {
  return { id, message: `msg ${id}`, level: "info", closing: false };
}

describe("toast queue logic", () => {
  it("normalizes blank messages to null", () => {
    expect(normalizeToastMessage("   ")).toBeNull();
    expect(normalizeToastMessage("  Saved  ")).toBe("Saved");
  });

  it("evicts oldest items when exceeding maxActive", () => {
    let queue: ToastRecord[] = [];
    for (const id of ["1", "2", "3", "4"]) {
      queue = enqueueToast(queue, makeToast(id), 4).next;
    }
    expect(queue.map((t) => t.id)).toEqual(["1", "2", "3", "4"]);

    const result = enqueueToast(queue, makeToast("5"), 4);
    expect(result.evicted.map((t) => t.id)).toEqual(["1"]);
    expect(result.next.map((t) => t.id)).toEqual(["2", "3", "4", "5"]);
  });

  it("marks closing and removes by id", () => {
    const queue = [makeToast("a"), makeToast("b")];
    const closing = markToastClosing(queue, "a");
    expect(closing[0]?.closing).toBe(true);
    expect(closing[1]?.closing).toBe(false);
    expect(removeToast(closing, "a").map((t) => t.id)).toEqual(["b"]);
  });
});
