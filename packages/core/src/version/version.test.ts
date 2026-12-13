import { describe, expect, it } from "vitest";
import { formatBuildDetails, formatVersion, normalizeVersion } from "./index.js";

describe("version formatting", () => {
  it("normalizes semver and fallback values", () => {
    expect(normalizeVersion("0.1.0")).toBe("0.1.0");
    expect(normalizeVersion("v0.1.0")).toBe("0.1.0");
    expect(normalizeVersion("  v1.2.3-rc.1  ")).toBe("1.2.3-rc.1");
    expect(normalizeVersion("dev")).toBe("dev");
    expect(normalizeVersion("")).toBe("dev");
    expect(normalizeVersion(undefined)).toBe("dev");
  });

  it("formats display version with v prefix for semver only", () => {
    expect(formatVersion({ version: "0.1.0" })).toBe("v0.1.0");
    expect(formatVersion({ version: "v0.2.0" })).toBe("v0.2.0");
    expect(formatVersion({ version: "0.1.0-dev+39b84b1" })).toBe("v0.1.0-dev+39b84b1");
    expect(formatVersion({ version: "dev" })).toBe("dev");
    expect(formatVersion({ version: "   " })).toBe("dev");
  });

  it("formats build details with short commit and optional build date", () => {
    expect(formatBuildDetails({ version: "0.1.0" })).toBe("v0.1.0");
    expect(
      formatBuildDetails({
        version: "0.1.0",
        commit: "39b84b1abcdef1234567",
      }),
    ).toBe("v0.1.0 (39b84b1)");
    expect(
      formatBuildDetails({
        version: "0.1.0",
        commit: "39b84b1",
        buildDate: "2026-12-13T01:00:00Z",
      }),
    ).toBe("v0.1.0 (39b84b1, 2026-12-13T01:00:00Z)");
    expect(
      formatBuildDetails({
        version: "dev",
        commit: "unknown",
        buildDate: "unknown",
      }),
    ).toBe("dev");
  });
});
