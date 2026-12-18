import "./RadicalEmblem.css";
import { formatRadicalDisplayGlyph } from "@momiji/core/lexicon";

export interface RadicalEmblemProps {
  character: string | null | undefined;
  slug: string;
  charClassName: string;
  slugClassName: string;
}

export function RadicalEmblem({
  character,
  slug,
  charClassName,
  slugClassName,
}: RadicalEmblemProps) {
  const glyph = formatRadicalDisplayGlyph(character, slug);
  if (character) {
    return (
      <span className={charClassName} lang="ja">
        {glyph}
      </span>
    );
  }
  return <span className={slugClassName}>{glyph}</span>;
}
