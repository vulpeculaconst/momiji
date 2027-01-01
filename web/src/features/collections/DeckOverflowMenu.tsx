import { Fragment, type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { Icon, Menu } from "../../ui";

export type DeckOverflowMenuTriggerVariant = "header" | "row";

export interface DeckOverflowMenuProps {
  triggerVariant: DeckOverflowMenuTriggerVariant;
  ariaLabel: string;
  onPractice?: () => void;
  editTo?: string;
  onShare?: () => void;
  onToggleSubscribe?: () => void;
  isSubscribed?: boolean;
  isSubscribing?: boolean;
  onClone?: () => void;
  onExport?: () => void;
  isExporting?: boolean;
  onImportSubdeck?: () => void;
  onUnenroll?: () => void;
  onDelete?: () => void;
}

/**
 * Shared Top-Layer `role="menu"` overflow menu for deck headers (`⋯`) and hub rows (`⋮`).
 * Groups study, authoring/library, copy/transfer, and destructive actions with `<Menu.Divider />`
 * rendered strictly between non-empty groups.
 */
export function DeckOverflowMenu({
  triggerVariant,
  ariaLabel,
  onPractice,
  editTo,
  onShare,
  onToggleSubscribe,
  isSubscribed = false,
  isSubscribing = false,
  onClone,
  onExport,
  isExporting = false,
  onImportSubdeck,
  onUnenroll,
  onDelete,
}: DeckOverflowMenuProps) {
  const { t } = useTranslation(["collections", "study", "srs"]);

  const studyGroup: ReactNode[] = [];
  if (onPractice) {
    studyGroup.push(
      <Menu.Item key="practice" icon="play" onClick={onPractice}>
        {t("study:actions.practice")}
      </Menu.Item>,
    );
  }
  if (onUnenroll) {
    studyGroup.push(
      <Menu.Item key="unenroll" icon="log-out" onClick={onUnenroll}>
        {t("srs:configure.unenroll")}
      </Menu.Item>,
    );
  }

  const authoringGroup: ReactNode[] = [];
  if (editTo) {
    authoringGroup.push(
      <Menu.Item key="edit" as={Link} to={editTo} icon="pencil">
        {t("collections:actions.edit")}
      </Menu.Item>,
    );
  }
  if (onShare) {
    authoringGroup.push(
      <Menu.Item key="share" icon="users" onClick={onShare}>
        {t("collections:actions.share")}
      </Menu.Item>,
    );
  }
  if (onToggleSubscribe) {
    authoringGroup.push(
      <Menu.Item
        key="subscribe"
        icon={isSubscribed ? "x-circle" : "bookmark-shiori"}
        disabled={isSubscribing}
        aria-busy={isSubscribing || undefined}
        onClick={onToggleSubscribe}
      >
        {isSubscribed ? t("collections:actions.unsubscribe") : t("collections:actions.subscribe")}
      </Menu.Item>,
    );
  }

  const transferGroup: ReactNode[] = [];
  if (onClone) {
    transferGroup.push(
      <Menu.Item key="clone" icon="copy" onClick={onClone}>
        {t("collections:actions.clone")}
      </Menu.Item>,
    );
  }
  if (onExport) {
    transferGroup.push(
      <Menu.Item
        key="export"
        icon="download"
        disabled={isExporting}
        aria-busy={isExporting || undefined}
        onClick={onExport}
      >
        {isExporting ? t("collections:actions.exporting") : t("collections:actions.export_json")}
      </Menu.Item>,
    );
  }
  if (onImportSubdeck) {
    transferGroup.push(
      <Menu.Item key="import-subdeck" icon="upload" onClick={onImportSubdeck}>
        {t("collections:actions.import_subdeck")}
      </Menu.Item>,
    );
  }

  const dangerGroup: ReactNode[] = [];
  if (onDelete) {
    dangerGroup.push(
      <Menu.Item key="delete" variant="danger" icon="trash" onClick={onDelete}>
        {t("collections:actions.delete")}
      </Menu.Item>,
    );
  }

  const groups = [
    { id: "study", items: studyGroup },
    { id: "authoring", items: authoringGroup },
    { id: "transfer", items: transferGroup },
    { id: "danger", items: dangerGroup },
  ].filter((group) => group.items.length > 0);

  if (groups.length === 0) {
    return null;
  }

  const triggerClassName =
    triggerVariant === "header" ? "btn btn-secondary btn-icon" : "btn btn-ghost btn-icon";
  const triggerIcon = triggerVariant === "header" ? "ellipsis-horizontal" : "ellipsis-vertical";

  return (
    <Menu align="end">
      <Menu.Trigger className={triggerClassName} aria-label={ariaLabel}>
        <Icon name={triggerIcon} className="icon-sm" />
      </Menu.Trigger>
      <Menu.Content ariaLabel={ariaLabel}>
        {groups.map((group, index) => (
          <Fragment key={group.id}>
            {index > 0 && <Menu.Divider />}
            {group.items}
          </Fragment>
        ))}
      </Menu.Content>
    </Menu>
  );
}
