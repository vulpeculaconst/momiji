import "./EntitySpecimen.css";
import type { EntityKind } from "@momiji/core/lexicon";
import { EntityStamp } from "../EntityStamp/EntityStamp";
import { Icon } from "../Icon/Icon";

export type EntitySpecimenSize = "xs" | "sm" | "md" | "hero";
export type EntitySpecimenSurface = "canvas" | "elevated";

export interface EntitySpecimenProps {
  kind: EntityKind;
  character: string | null | undefined;
  size?: EntitySpecimenSize;
  compact?: boolean;
  surface?: EntitySpecimenSurface;
  /** Opt-in corner Hanko stamp rendered only when explicitly `true` (default `false`). */
  showHeroStamp?: boolean;
  stampLabel?: string;
  className?: string;
}

/**
 * Unified squircle specimen well tinted by entity kind (`radical`, `kanji`, `vocab`).
 * Vocabulary wells hug word length horizontally (`fit-content`).
 * Glyphless radicals and vocab render their centered bare mark so geometry stays balanced.
 */
export function EntitySpecimen({
  kind,
  character,
  size = "sm",
  compact = false,
  surface = "canvas",
  showHeroStamp,
  stampLabel,
  className,
}: EntitySpecimenProps) {
  const trimmedCharacter = character?.trim() ?? "";
  const showRadicalMark = kind === "radical" && trimmedCharacter.length === 0;
  const showVocabMark = kind === "vocab" && trimmedCharacter.length === 0;
  const shouldShowHeroStamp = showHeroStamp === true;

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
      ) : showVocabMark ? (
        <Icon name="entity-vocab-mark" className="entity-specimen-mark" />
      ) : (
        <span className="entity-specimen-glyph" lang="ja">
          {trimmedCharacter}
        </span>
      )}
      {shouldShowHeroStamp && (
        <EntityStamp kind={kind} size="hero" label={stampLabel} className="entity-specimen-stamp" />
      )}
    </span>
  );
}
