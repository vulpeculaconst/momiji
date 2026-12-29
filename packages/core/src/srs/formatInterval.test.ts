import { describe, expect, it } from "vitest";
import { describeInterval, formatCompactInterval } from "./formatInterval.js";

describe("formatInterval", () => {
  it("formats sub-minute, minute, hour, day, month, and year intervals cleanly", () => {
    expect(formatCompactInterval(0)).toBe("<1m");
    expect(formatCompactInterval(45)).toBe("<1m");
    expect(formatCompactInterval(-10)).toBe("<1m");
    expect(formatCompactInterval(900)).toBe("15m");
    expect(formatCompactInterval(3600)).toBe("1h");
    expect(formatCompactInterval(6 * 3600)).toBe("6h");
    expect(formatCompactInterval(86_400)).toBe("1d");
    expect(formatCompactInterval(4 * 86_400)).toBe("4d");
    expect(formatCompactInterval(60 * 86_400)).toBe("2mo");
    expect(formatCompactInterval(548 * 86_400)).toBe("1.5y");
    expect(formatCompactInterval(12 * 365 * 86_400)).toBe("12y");
  });

  it("localizes compact interval decimals and unit suffixes for German", () => {
    expect(formatCompactInterval(4 * 86_400, "de")).toBe("4T");
    expect(formatCompactInterval(60 * 86_400, "de")).toBe("2Mo");
    expect(formatCompactInterval(548 * 86_400, "de")).toBe("1,5J");
    expect(formatCompactInterval(900, "de")).toBe("15m");
    expect(formatCompactInterval(3600, "de")).toBe("1h");
    expect(formatCompactInterval(30, "de")).toBe("<1m");
  });

  it("rolls rounding boundaries upward instead of emitting 24h, 30d, or 12mo", () => {
    expect(describeInterval(23.8 * 3600)).toEqual({ unit: "day", value: 1 });
    expect(describeInterval(29.8 * 86_400)).toEqual({ unit: "month", value: 1 });
    expect(describeInterval(359 * 86_400)).toEqual({ unit: "year", value: 1 });
  });
});
