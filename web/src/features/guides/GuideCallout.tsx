import type { ReactNode } from "react";
import { Icon, type IconName, Surface } from "../../ui";

export type GuideCalloutTone = "tip" | "note" | "warning";

const CALLOUT_ICON: Record<GuideCalloutTone, IconName> = {
  tip: "check",
  note: "info",
  warning: "alert",
};

export interface GuideCalloutProps {
  tone?: GuideCalloutTone;
  title?: string;
  children: ReactNode;
}

export function GuideCallout({ tone = "note", title, children }: GuideCalloutProps) {
  return (
    <Surface
      as="aside"
      variant="well"
      padding="md"
      radius="squircle-sm"
      className="guide-callout"
      data-tone={tone}
    >
      <div className="guide-callout-head">
        <Icon name={CALLOUT_ICON[tone]} className="icon-sm guide-callout-icon" />
        {title && <strong className="guide-callout-title">{title}</strong>}
      </div>
      <div className="guide-callout-body">{children}</div>
    </Surface>
  );
}
