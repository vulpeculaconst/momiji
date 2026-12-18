import { useTranslation } from "react-i18next";
import { Icon } from "../../ui";

interface OverlayLockedBadgeProps {
  deckTitle?: string;
}

export function OverlayLockedBadge({ deckTitle }: OverlayLockedBadgeProps) {
  const { t } = useTranslation("overlays");

  return (
    <span className="badge">
      <Icon name="lock" className="icon-sm" />
      <span>
        {deckTitle
          ? t("overlays:editor.locked_by_deck", { title: deckTitle })
          : t("overlays:editor.locked_by_policy")}
      </span>
    </span>
  );
}
