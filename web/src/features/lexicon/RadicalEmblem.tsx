import "./RadicalEmblem.css";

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
  if (character) {
    return (
      <span className={charClassName} lang="ja">
        {character}
      </span>
    );
  }
  return <span className={slugClassName}>{slug}</span>;
}
