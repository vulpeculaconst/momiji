import type { EditableDeckNode } from "@momiji/core/collections";
import { useTranslation } from "react-i18next";
import { FormField } from "../../ui";

export interface CollectionTargetListProps {
  targets: readonly EditableDeckNode[];
  selectedId: string;
  onSelect: (deck: EditableDeckNode) => void;
  label: string;
  showContainsBadge?: boolean;
  disabled?: boolean;
}

/** Accessible target deck tree picker wrapped in `<FormField.Group>` for add/move dialogs. */
export function CollectionTargetList({
  targets,
  selectedId,
  onSelect,
  label,
  showContainsBadge = false,
  disabled = false,
}: CollectionTargetListProps) {
  const { t } = useTranslation(["collections", "common"]);

  return (
    <FormField disabled={disabled}>
      <FormField.Group as="div" label={label}>
        <ul className="collection-dialog-target-list">
          {targets.map((deck) => {
            const isSelected = selectedId === deck.id;
            return (
              <li
                key={deck.id}
                className={deck.depth > 0 ? "collection-target-children" : undefined}
              >
                <button
                  type="button"
                  className="collection-target-btn"
                  aria-pressed={isSelected}
                  disabled={disabled}
                  onClick={() => onSelect(deck)}
                >
                  <span>
                    {deck.title}{" "}
                    <span className="collection-tabular-meta">
                      ({t("collections:counts.items", { count: deck.itemCount })})
                    </span>
                  </span>
                  {showContainsBadge && deck.containsEntry && deck.depth === 0 && (
                    <span className="badge">{t("collections:items.already_in_collection")}</span>
                  )}
                </button>
              </li>
            );
          })}
        </ul>
      </FormField.Group>
    </FormField>
  );
}
