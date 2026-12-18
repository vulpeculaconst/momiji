import { readdirSync } from "node:fs";
import { dirname } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";
import { CUSTOM_GLYPH_REGISTRY, ICON_NAMES, ILLUSTRATION_NAMES, MASK_NAMES } from "./index.js";

const SRC_DIR = dirname(fileURLToPath(import.meta.url));

describe("@momiji/icons registry", () => {
  it("maintains 1-to-1 parity between registry entries and SVG files on disk", () => {
    const diskSvgs = readdirSync(SRC_DIR)
      .filter((entry) => entry.endsWith(".svg"))
      .sort();

    const iconAssets = ICON_NAMES.map((name) => CUSTOM_GLYPH_REGISTRY[name].asset);
    const illustrationAssets = ILLUSTRATION_NAMES.map((name) => `${name}.svg`);
    const maskAssets = MASK_NAMES.map((name) => `${name}.svg`);

    const allRegisteredAssets = [...iconAssets, ...illustrationAssets, ...maskAssets];
    const uniqueRegisteredAssets = new Set(allRegisteredAssets);

    expect(allRegisteredAssets).toHaveLength(uniqueRegisteredAssets.size);
    expect([...uniqueRegisteredAssets].sort()).toEqual(diskSvgs);
  });

  it("keys CUSTOM_GLYPH_REGISTRY by every ICON_NAMES entry", () => {
    expect(Object.keys(CUSTOM_GLYPH_REGISTRY).sort()).toEqual([...ICON_NAMES].sort());
  });
});
