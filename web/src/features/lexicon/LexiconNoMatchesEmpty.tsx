import { useTranslation } from "react-i18next";
import { Button, EmptyState } from "../../ui";

export interface LexiconNoMatchesEmptyProps {
  title: string;
  body: string;
  onClearFilters: () => void;
}

export function LexiconNoMatchesEmpty({ title, body, onClearFilters }: LexiconNoMatchesEmptyProps) {
  const { t } = useTranslation("lexicon");

  return (
    <EmptyState
      illustration="fallen-leaves"
      title={title}
      description={body}
      action={
        <Button variant="secondary" onClick={onClearFilters}>
          {t("empty.clear_filters")}
        </Button>
      }
    />
  );
}
