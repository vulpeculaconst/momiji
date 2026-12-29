import { describe, expect, it } from "vitest";
import {
  formatLocaleNumber,
  parseLocaleDecimal,
  retentionPercentToRatio,
  retentionRatioToPercent,
} from "./localeNumber.js";

describe("localeNumber", () => {
  it("formats decimals using the requested locale", () => {
    expect(formatLocaleNumber(1.5, "en", { maximumFractionDigits: 1 })).toBe("1.5");
    expect(formatLocaleNumber(1.5, "de", { maximumFractionDigits: 1 })).toBe("1,5");
    expect(
      formatLocaleNumber(2, "de", { minimumFractionDigits: 1, maximumFractionDigits: 1 }),
    ).toBe("2,0");
  });

  it("parses dot or comma decimals and rejects invalid strings", () => {
    expect(parseLocaleDecimal("0")).toBe(0);
    expect(parseLocaleDecimal("2.5")).toBe(2.5);
    expect(parseLocaleDecimal("2,5")).toBe(2.5);
    expect(parseLocaleDecimal(" 10,25 ")).toBe(10.25);

    expect(parseLocaleDecimal("")).toBeNull();
    expect(parseLocaleDecimal("   ")).toBeNull();
    expect(parseLocaleDecimal("-1")).toBeNull();
    expect(parseLocaleDecimal("1.2.3")).toBeNull();
    expect(parseLocaleDecimal("1,2.3")).toBeNull();
    expect(parseLocaleDecimal("abc")).toBeNull();
    expect(parseLocaleDecimal("2.")).toBeNull();
    expect(parseLocaleDecimal(".5")).toBeNull();
  });

  it("converts retention ratio and integer percentage without float drift", () => {
    expect(retentionRatioToPercent(0.9)).toBe(90);
    expect(retentionRatioToPercent(0.85)).toBe(85);
    expect(retentionRatioToPercent(0.97)).toBe(97);
    expect(retentionPercentToRatio(90)).toBe(0.9);
    expect(retentionPercentToRatio(85)).toBe(0.85);
    expect(retentionPercentToRatio(97)).toBe(0.97);
  });
});
