import "./EntitySpecimen.css";
import { type EntityKind, formatRadicalDisplayGlyph } from "@momiji/core/lexicon";
import { EntityStamp } from "../EntityStamp/EntityStamp";
import { Icon } from "../Icon/Icon";

export type EntitySpecimenSize = "xs" | "sm" | "md" | "hero";
export type EntitySpecimenSurface = "canvas" | "elevated";

export interface EntitySpecimenProps {
  kind: EntityKind;
  character: string | null | undefined;
  slug?: string;
  size?: EntitySpecimenSize;
  compact?: boolean;
  surface?: EntitySpecimenSurface;
  showHeroStamp?: boolean;
  stampLabel?: string;
  className?: string;
}

/**
 * Unified square squircle specimen well tinted by entity kind (`radical`, `kanji`, `vocab`).
 * Glyphless radicals render the centered bare root mark so the 1:1 geometry never wraps slugs.
 */
export function EntitySpecimen({
  kind,
  character,
  slug,
  size = "sm",
  compact = false,
  surface = "canvas",
  showHeroStamp,
  stampLabel,
  className,
}: EntitySpecimenProps) {
  const trimmedCharacter = character?.trim() ?? "";
  const hasGlyph = trimmedCharacter.length > 0;
  const showRadicalMark = kind === "radical" && !hasGlyph;
  const displayGlyph =
    kind === "radical"
      ? hasGlyph
        ? formatRadicalDisplayGlyph(trimmedCharacter, slug ?? "")
        : ""
      : trimmedCharacter;
  const shouldShowHeroStamp = showHeroStamp ?? size === "hero";

  return (
    <span
      className={className ? `entity-specimen ${className}` : "entity-specimen"}
      data-entity={kind}
      data-size={size}
      data-compact={compact ? "true" : undefined}
      data-surface={surface === "elevated" ? "elevated" : undefined}
    >
      {showRadicalMark ? (
        <Icon name="entity-radical-mark" className="entity-specimen-mark" />
      ) : (
        <span className="entity-specimen-glyph" lang="ja">
          {displayGlyph}
        </span>
      )}
      {shouldShowHeroStamp && (
        <EntityStamp
          kind={kind}
          size="hero"
          decorative
          label={stampLabel}
          className="entity-specimen-stamp"
        />
      )}
    </span>
  );
}
