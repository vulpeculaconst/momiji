export const COLOR_SCHEME_STORAGE_KEY = "color-scheme";

export type ColorScheme = "light" | "dark";
export type ColorSchemeMetaContent = ColorScheme | "light dark";

export function parseColorScheme(value: string | null | undefined): ColorScheme | null {
  return value === "light" || value === "dark" ? value : null;
}

export function resolveEffectiveScheme(
  stored: ColorScheme | null,
  system: ColorScheme,
): ColorScheme {
  return stored ?? system;
}

/**
 * Computes the next persisted override for a two-state theme toggle:
 * switches to the opposite of the currently rendered scheme, and returns null
 * (reverting to system tracking) when that target matches the current system preference.
 */
export function computeNextSchemeOverride(
  stored: ColorScheme | null,
  system: ColorScheme,
): ColorScheme | null {
  const effective = resolveEffectiveScheme(stored, system);
  const target: ColorScheme = effective === "dark" ? "light" : "dark";
  return target === system ? null : target;
}

export function colorSchemeMetaContent(stored: ColorScheme | null): ColorSchemeMetaContent {
  return stored ?? "light dark";
}
