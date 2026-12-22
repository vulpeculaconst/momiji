import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { Button, Divider, Surface } from "../../ui";

export interface GuideDemoFrameProps {
  title: string;
  caption?: string;
  onReset?: () => void;
  toolbar?: ReactNode;
  children: ReactNode;
}

/**
 * Sandboxed live preview frame distinguishing illustrative interactive demos
 * from live user data on Momiji's editorial guide pages.
 */
export function GuideDemoFrame({
  title,
  caption,
  onReset,
  toolbar,
  children,
}: GuideDemoFrameProps) {
  const { t } = useTranslation("guides");

  return (
    <figure className="guide-demo-figure">
      <Surface variant="well" padding="none" radius="squircle" className="guide-demo-well">
        <div className="guide-demo-head">
          <div className="guide-demo-heading">
            <span className="badge guide-demo-badge">{t("demo.badge")}</span>
            <span className="guide-demo-title">{title}</span>
          </div>
          {onReset && (
            <Button
              variant="ghost"
              size="sm"
              leadingIcon="undo"
              className="guide-demo-reset"
              onClick={onReset}
            >
              {t("demo.reset")}
            </Button>
          )}
        </div>
        {toolbar && <div className="guide-demo-toolbar">{toolbar}</div>}
        <Divider variant="inset" spacing="none" />
        <div className="guide-demo-stage">{children}</div>
      </Surface>
      {caption && (
        <figcaption className="guide-demo-caption">
          <span className="visually-hidden">{t("demo.caption_prefix")} </span>
          {caption}
        </figcaption>
      )}
    </figure>
  );
}
