import type { GeneratedTokenLink } from "@momiji/core/auth";

export function resolveGeneratedLinkUrl(link: GeneratedTokenLink): string {
  return (
    link.url ||
    (typeof window !== "undefined" ? `${window.location.origin}${link.path}` : link.path)
  );
}
