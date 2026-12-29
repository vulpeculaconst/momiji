import { describe, expect, it } from "vitest";
import {
  filterTimezones,
  getSupportedTimezones,
  isValidIanaTimezone,
  shouldAutoSyncTimezone,
} from "./timezone.js";

describe("timezone helpers", () => {
  it("validates IANA timezones and rejects empty, Local, oversized, or unknown values", () => {
    expect(isValidIanaTimezone("UTC")).toBe(true);
    expect(isValidIanaTimezone("Europe/Berlin")).toBe(true);
    expect(isValidIanaTimezone("Asia/Tokyo")).toBe(true);

    expect(isValidIanaTimezone("")).toBe(false);
    expect(isValidIanaTimezone(" Europe/Berlin ")).toBe(false);
    expect(isValidIanaTimezone("Local")).toBe(false);
    expect(isValidIanaTimezone("Mars/Olympus")).toBe(false);
    expect(isValidIanaTimezone("A".repeat(65))).toBe(false);
  });

  it("auto-syncs only for untouched default UTC settings with a valid non-UTC device timezone", () => {
    expect(shouldAutoSyncTimezone({ isDefault: true, timezone: "UTC" }, "Europe/Berlin")).toBe(
      true,
    );
    expect(shouldAutoSyncTimezone({ isDefault: true, timezone: "UTC" }, "UTC")).toBe(false);
    expect(shouldAutoSyncTimezone({ isDefault: true, timezone: "UTC" }, null)).toBe(false);
    expect(shouldAutoSyncTimezone({ isDefault: true, timezone: "UTC" }, "Local")).toBe(false);
    expect(shouldAutoSyncTimezone({ isDefault: false, timezone: "UTC" }, "Europe/Berlin")).toBe(
      false,
    );
    expect(
      shouldAutoSyncTimezone({ isDefault: true, timezone: "Asia/Tokyo" }, "Europe/Berlin"),
    ).toBe(false);
  });

  it("returns supported timezones including UTC", () => {
    const zones = getSupportedTimezones();
    expect(zones).toContain("UTC");
    expect(zones.length).toBeGreaterThan(10);
  });

  it("filters timezones by city, spaces vs underscores, and caps results", () => {
    const sample = [
      "America/New_York",
      "America/Los_Angeles",
      "Asia/Tokyo",
      "Europe/Berlin",
      "UTC",
    ];
    expect(filterTimezones(sample, "berlin")).toEqual(["Europe/Berlin"]);
    expect(filterTimezones(sample, "new york")).toEqual(["America/New_York"]);
    expect(filterTimezones(sample, "", 2)).toEqual(["America/New_York", "America/Los_Angeles"]);
  });
});
