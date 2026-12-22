import type { CollectionItemDTO } from "@momiji/core/api";
import { getEntryLexiconPath } from "@momiji/core/collections";
import { useTranslation } from "react-i18next";
import { useNavigate } from "react-router";
import { Icon, Menu } from "../../ui";

export type DeckRowMenuKind = "radical" | "kanji" | "attached" | "attached-component" | "vocab";

export interface DeckRowActionMenuProps {
  kind: DeckRowMenuKind;
  item: CollectionItemDTO;
  collectionId: string;
  entryLabel: string;
  validParents?: readonly CollectionItemDTO[];
  disabled?: boolean;
  onEditActiveReadings?: () => void;
  onEditOverlay: () => void;
  onAttachUnder?: (parentKanjiId: string) => void;
  onDetach?: () => void;
  onMoveToDeck: () => void;
  onRemove: () => void;
}

/**
 * Single `⋮` Top-Layer `role="menu"` action menu per deck row keeping deck authoring
 * surfaces calm while preserving full keyboard parity for attach, detach, and edit flows.
 */
export function DeckRowActionMenu({
  kind,
  item,
  collectionId,
  entryLabel,
  validParents = [],
  disabled = false,
  onEditActiveReadings,
  onEditOverlay,
  onAttachUnder,
  onDetach,
  onMoveToDeck,
  onRemove,
}: DeckRowActionMenuProps) {
  const { t } = useTranslation("collections");
  const navigate = useNavigate();

  const attachTargets =
    kind === "vocab"
      ? validParents
      : kind === "attached"
        ? validParents.filter((parent) => parent.entry.id !== item.parentEntryId)
        : [];

  return (
    <Menu align="end">
      <Menu.Trigger
        className="btn btn-ghost btn-icon"
        disabled={disabled}
        aria-label={t("row_menu.actions_for", { item: entryLabel })}
      >
        <Icon name="ellipsis-vertical" className="icon-sm" />
      </Menu.Trigger>
      <Menu.Content ariaLabel={t("row_menu.actions_for", { item: entryLabel })}>
        {kind === "kanji" && onEditActiveReadings && (
          <Menu.Item icon="entity-kanji-seal-sm" onClick={onEditActiveReadings}>
            <span>{t("row_menu.edit_active_readings")}</span>
          </Menu.Item>
        )}

        {onAttachUnder &&
          attachTargets.map((parent) => {
            const kanjiChar = parent.entry.character?.trim() || parent.entry.displayName;
            return (
              <Menu.Item
                key={parent.entry.id}
                icon="link"
                onClick={() => onAttachUnder(parent.entry.id)}
              >
                <span>{t("row_menu.attach_under", { kanji: kanjiChar })}</span>
              </Menu.Item>
            );
          })}

        {(kind === "attached" || kind === "attached-component") && onDetach && (
          <Menu.Item icon="unlink" onClick={onDetach}>
            <span>{t("row_menu.detach_to_top_level")}</span>
          </Menu.Item>
        )}

        <Menu.Item icon="book-wahon" onClick={onEditOverlay}>
          <span>{t("row_menu.edit_card_overlay")}</span>
        </Menu.Item>

        <Menu.Item icon="arrow-right" onClick={onMoveToDeck}>
          <span>{t("row_menu.move_to_deck")}</span>
        </Menu.Item>

        <Menu.Item
          icon="book-open"
          onClick={() => navigate(getEntryLexiconPath(item.entry, collectionId))}
        >
          <span>{t("row_menu.open_in_lexicon")}</span>
        </Menu.Item>

        <Menu.Divider />

        <Menu.Item variant="danger" icon="trash" onClick={onRemove}>
          <span>{t("row_menu.remove")}</span>
        </Menu.Item>
      </Menu.Content>
    </Menu>
  );
}
