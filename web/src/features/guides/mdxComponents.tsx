import { isSafeHttpUrl } from "@momiji/core/lexicon";
import type { MDXComponents } from "mdx/types";
import type { ComponentPropsWithoutRef, CSSProperties, ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { Divider, Icon, Surface } from "../../ui";
import { AnchorReadingDemo } from "./demos/AnchorReadingDemo";
import { DeckTreeEquivalenceDemo } from "./demos/DeckTreeEquivalenceDemo";
import { EntityLegendDemo } from "./demos/EntityLegendDemo";
import { OverlayLayersDemo } from "./demos/OverlayLayersDemo";
import { SearchQueryPlaygroundDemo } from "./demos/SearchQueryPlaygroundDemo";
import { StudyCardMiniDemo } from "./demos/StudyCardMiniDemo";
import { GuideCallout } from "./GuideCallout";
import { GuideDemoFrame } from "./GuideDemoFrame";

type TextAlign = "left" | "center" | "right";

function extractTextAlign(style: CSSProperties | undefined): TextAlign | undefined {
  const align = style?.textAlign;
  if (align === "left" || align === "center" || align === "right") {
    return align;
  }
  return undefined;
}

function GuideAnchor({ href, children, ...rest }: ComponentPropsWithoutRef<"a">) {
  if (!href) {
    return <span>{children}</span>;
  }
  if (href.startsWith("/") || href.startsWith("#")) {
    if (href.startsWith("#")) {
      return (
        <a href={href} {...rest}>
          {children}
        </a>
      );
    }
    return (
      <Link to={href} {...rest}>
        {children}
      </Link>
    );
  }
  if (isSafeHttpUrl(href)) {
    return (
      <a href={href} target="_blank" rel="noopener noreferrer" className="guide-ext-link" {...rest}>
        <span>{children}</span>
        <Icon name="external-link" className="icon-sm" />
      </a>
    );
  }
  return <span>{children}</span>;
}

function GuideTable({ children, ...rest }: ComponentPropsWithoutRef<"table">) {
  const { t } = useTranslation("guides");
  return (
    // biome-ignore lint/a11y/useSemanticElements: scrollable data table wrapper needs non-fieldset group role for keyboard scrolling
    <div
      className="guide-table-wrap"
      role="group"
      aria-label={t("table_region_aria")}
      // biome-ignore lint/a11y/noNoninteractiveTabindex: keyboard users need focus to scroll horizontally overflowing tables
      tabIndex={0}
    >
      <table className="guide-table" {...rest}>
        {children}
      </table>
    </div>
  );
}

/**
 * Strips remark-gfm inline style={{ textAlign }} to preserve Momiji's strict
 * static CSP (style-src 'self'), mapping alignment to data-align CSS hooks.
 */
function GuideTh({ style, ...rest }: ComponentPropsWithoutRef<"th">) {
  const align = extractTextAlign(style);
  return <th data-align={align} {...rest} />;
}

function GuideTd({ style, ...rest }: ComponentPropsWithoutRef<"td">) {
  const align = extractTextAlign(style);
  return <td data-align={align} {...rest} />;
}

function GuidePre({ children }: ComponentPropsWithoutRef<"pre">) {
  return (
    <Surface variant="well" padding="md" radius="squircle-sm" className="guide-pre-well">
      <pre className="guide-pre">{children}</pre>
    </Surface>
  );
}

export function GuideSection({ id, title }: { id: string; title: string }) {
  const { t } = useTranslation("guides");
  return (
    <h2 id={id} tabIndex={-1} className="guide-section-heading">
      <span>{title}</span>
      <a
        href={`#${id}`}
        className="guide-heading-anchor"
        aria-label={t("nav.section_link_aria", { title })}
      >
        #
      </a>
    </h2>
  );
}

export function Kbd({ children }: { children: ReactNode }) {
  return <kbd className="kbd-pill">{children}</kbd>;
}

export function Ja({ children }: { children: ReactNode }) {
  return <span lang="ja">{children}</span>;
}

export function Ruby({ base, rt }: { base: string; rt: string }) {
  return (
    <ruby lang="ja">
      {base}
      <rt>{rt}</rt>
    </ruby>
  );
}

export function GuideLink({ to, children }: { to: string; children: ReactNode }) {
  return <Link to={to}>{children}</Link>;
}

export const guideMdxComponents: MDXComponents = {
  a: GuideAnchor,
  hr: () => <Divider variant="section" spacing="none" />,
  table: GuideTable,
  th: GuideTh,
  td: GuideTd,
  pre: GuidePre,
  GuideSection,
  GuideCallout,
  GuideDemoFrame,
  Kbd,
  Ja,
  Ruby,
  GuideLink,
  EntityLegendDemo,
  AnchorReadingDemo,
  DeckTreeEquivalenceDemo,
  OverlayLayersDemo,
  StudyCardMiniDemo,
  SearchQueryPlaygroundDemo,
};
