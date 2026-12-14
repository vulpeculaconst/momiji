import { useTranslation } from "react-i18next";
import { FallenLeavesIllustration } from "../../ui";

export interface LexiconNoMatchesEmptyProps {
  title: string;
  body: string;
  onClearFilters: () => void;
}

export function LexiconNoMatchesEmpty({ title, body, onClearFilters }: LexiconNoMatchesEmptyProps) {
  const { t } = useTranslation("lexicon");

  return (
    <section className="lexicon-empty-state lexicon-empty-state--horizontal" aria-live="polite">
      <div className="lexicon-empty-top">
        <FallenLeavesIllustration />
        <div className="lexicon-empty-copy">
          <h2>{title}</h2>
          <p className="prose">{body}</p>
        </div>
      </div>
      <div className="lexicon-empty-actions">
        <button type="button" className="btn btn-secondary" onClick={onClearFilters}>
          {t("empty.clear_filters")}
        </button>
      </div>
    </section>
  );
}
