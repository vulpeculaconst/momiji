import "./RichTextRenderer.css";
import {
  CODE_LANGUAGE_PATTERN,
  isEmptyRichDoc,
  isRichDocCalloutTone,
  isRichDocTermHighlightKind,
  isSafeRichTextUrl,
  RICHTEXT_LIMITS,
  type RichDoc,
  type RichDocCalloutTone,
  type RichDocMark,
  type RichDocMarkType,
  type RichDocNode,
  type RichDocNodeType,
} from "@momiji/core/richtext";
import { createElement, Fragment, type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { Icon, type IconName } from "../Icon/Icon";

const CALLOUT_ICON: Readonly<Record<RichDocCalloutTone, IconName>> = {
  note: "info",
  tip: "check",
  warning: "alert",
};

export interface RichTextRendererProps {
  doc: RichDoc | null | undefined;
  headingLevelOffset?: number;
  lang?: string;
  className?: string;
  compact?: boolean;
}

interface RenderContext {
  headingLevelOffset: number;
  newTabLabel: string;
  tableRegionLabel: string;
  calloutLabels: Readonly<Record<RichDocCalloutTone, string>>;
}

type NodeRenderer = (node: RichDocNode, key: string, ctx: RenderContext) => ReactNode;
type MarkRenderer = (
  children: ReactNode,
  mark: RichDocMark,
  key: string,
  ctx: RenderContext,
) => ReactNode;

function parseBoundedInt(value: unknown, min: number, max: number): number | undefined {
  if (typeof value !== "number" || !Number.isInteger(value) || value < min || value > max) {
    return undefined;
  }
  return value;
}

function renderExternalLinkContent(children: ReactNode): ReactNode {
  const icon = <Icon name="external-link" className="icon-xs rich-text-external-icon" />;
  if (typeof children === "string") {
    const match = /^(.*?)(\S+)$/s.exec(children);
    if (match) {
      return (
        <>
          {match[1]}
          <span className="rich-text-external-tail">
            {match[2]}
            {icon}
          </span>
        </>
      );
    }
  }
  return (
    <>
      {children}
      {"\u2060"}
      {icon}
    </>
  );
}

function renderLinkMark(
  children: ReactNode,
  mark: RichDocMark,
  key: string,
  ctx: RenderContext,
): ReactNode {
  const rawHref = mark.attrs?.href;
  if (typeof rawHref !== "string") {
    return <Fragment key={key}>{children}</Fragment>;
  }
  const href = rawHref.normalize("NFC");
  if (!isSafeRichTextUrl(href)) {
    return <Fragment key={key}>{children}</Fragment>;
  }
  if (href.startsWith("/")) {
    return (
      <Link key={key} to={href} className="rich-text-link">
        {children}
      </Link>
    );
  }
  if (href.toLowerCase().startsWith("mailto:")) {
    return (
      <a key={key} href={href} className="rich-text-link">
        {children}
      </a>
    );
  }
  return (
    <a
      key={key}
      href={href}
      target="_blank"
      rel="noopener noreferrer"
      className="rich-text-link rich-text-link--external"
    >
      {renderExternalLinkContent(children)}
      <span className="visually-hidden"> {ctx.newTabLabel}</span>
    </a>
  );
}

function renderTermHighlightMark(children: ReactNode, mark: RichDocMark, key: string): ReactNode {
  const kind = mark.attrs?.kind;
  if (!isRichDocTermHighlightKind(kind)) {
    return <Fragment key={key}>{children}</Fragment>;
  }
  return (
    <mark key={key} className="rich-text-highlight" data-term-kind={kind}>
      {children}
    </mark>
  );
}

/**
 * Modular mark renderer map. Additional RichDoc marks plug in here without
 * rewriting the recursive walker.
 */
const MARK_RENDERERS: Readonly<Record<RichDocMarkType, MarkRenderer>> = {
  bold: (children, _mark, key) => <strong key={key}>{children}</strong>,
  italic: (children, _mark, key) => <em key={key}>{children}</em>,
  strike: (children, _mark, key) => <s key={key}>{children}</s>,
  code: (children, _mark, key) => <code key={key}>{children}</code>,
  link: renderLinkMark,
  termHighlight: renderTermHighlightMark,
};

function applyMarks(
  content: ReactNode,
  marks: readonly RichDocMark[] | undefined,
  key: string,
  ctx: RenderContext,
): ReactNode {
  if (!marks || marks.length === 0) {
    return content;
  }
  // Wrap innermost-to-outermost so the outermost element matches canonical mark order.
  let node: ReactNode = content;
  for (let i = marks.length - 1; i >= 0; i -= 1) {
    const mark = marks[i];
    if (!mark || typeof mark !== "object" || !Object.hasOwn(MARK_RENDERERS, mark.type)) {
      continue;
    }
    const renderer = MARK_RENDERERS[mark.type];
    node = renderer(node, mark, `${key}-m${i}`, ctx);
  }
  return node;
}

function renderChildren(
  nodes: readonly RichDocNode[] | undefined,
  parentKey: string,
  ctx: RenderContext,
): ReactNode {
  if (!nodes || nodes.length === 0) {
    return null;
  }
  return nodes.map((child, index) => renderNode(child, `${parentKey}-${index}`, ctx));
}

function renderTableCell(
  node: RichDocNode,
  key: string,
  tag: "th" | "td",
  ctx: RenderContext,
  inHead = false,
): ReactNode {
  const colSpan = parseBoundedInt(node.attrs?.colspan, 2, RICHTEXT_LIMITS.maxColSpan);
  const rowSpan = parseBoundedInt(node.attrs?.rowspan, 2, RICHTEXT_LIMITS.maxRowSpan);
  const content = renderChildren(node.content, key, ctx);
  if (tag === "th") {
    return (
      <th key={key} colSpan={colSpan} rowSpan={rowSpan} scope={inHead ? "col" : undefined}>
        {content}
      </th>
    );
  }
  return (
    <td key={key} colSpan={colSpan} rowSpan={rowSpan}>
      {content}
    </td>
  );
}

function renderTableRow(
  node: RichDocNode,
  key: string,
  ctx: RenderContext,
  inHead = false,
): ReactNode {
  return (
    <tr key={key}>
      {(node.content ?? []).map((cell, index) => {
        if (!cell || typeof cell !== "object") {
          return null;
        }
        const cellKey = `${key}-${index}`;
        if (cell.type === "tableHeader") {
          return renderTableCell(cell, cellKey, "th", ctx, inHead);
        }
        if (cell.type === "tableCell") {
          return renderTableCell(cell, cellKey, "td", ctx, false);
        }
        return renderNode(cell, cellKey, ctx);
      })}
    </tr>
  );
}

function isHeaderRow(row: RichDocNode | undefined): boolean {
  if (row?.type !== "tableRow" || !row.content || row.content.length === 0) {
    return false;
  }
  return row.content.every((cell) => cell?.type === "tableHeader");
}

function renderCodeBlockText(nodes: readonly RichDocNode[] | undefined): string {
  if (!nodes || nodes.length === 0) {
    return "";
  }
  let out = "";
  for (const child of nodes) {
    if (child?.type === "text" && typeof child.text === "string") {
      out += child.text;
    } else if (child?.type === "hardBreak") {
      out += "\n";
    }
  }
  return out;
}

/**
 * Modular node renderer map. Future Slice 2 constructs (entryRef, ruby, callout)
 * plug in here without rewriting the recursive walker.
 */
const NODE_RENDERERS: Readonly<Record<RichDocNodeType, NodeRenderer>> = {
  paragraph: (node, key, ctx) => <p key={key}>{renderChildren(node.content, key, ctx)}</p>,
  heading: (node, key, ctx) => {
    const rawLevel = node.attrs?.level;
    const baseLevel = rawLevel === 2 || rawLevel === 3 || rawLevel === 4 ? rawLevel : 2;
    const resolvedLevel = Math.min(6, Math.max(2, baseLevel + ctx.headingLevelOffset));
    const tag = `h${resolvedLevel}` as "h2" | "h3" | "h4" | "h5" | "h6";
    return createElement(tag, { key }, renderChildren(node.content, key, ctx));
  },
  bulletList: (node, key, ctx) => <ul key={key}>{renderChildren(node.content, key, ctx)}</ul>,
  orderedList: (node, key, ctx) => {
    const start = parseBoundedInt(node.attrs?.start, 2, RICHTEXT_LIMITS.maxOrderedListStart);
    return (
      <ol key={key} start={start}>
        {renderChildren(node.content, key, ctx)}
      </ol>
    );
  },
  listItem: (node, key, ctx) => <li key={key}>{renderChildren(node.content, key, ctx)}</li>,
  blockquote: (node, key, ctx) => (
    <blockquote key={key}>{renderChildren(node.content, key, ctx)}</blockquote>
  ),
  codeBlock: (node, key) => {
    const rawLang = node.attrs?.language;
    const language =
      typeof rawLang === "string" && CODE_LANGUAGE_PATTERN.test(rawLang) ? rawLang : undefined;
    const text = renderCodeBlockText(node.content);
    return (
      <pre key={key} className="rich-text-code-block">
        <code className={language ? `language-${language}` : undefined}>{text}</code>
      </pre>
    );
  },
  horizontalRule: (_node, key) => (
    // biome-ignore lint/a11y/noAriaHiddenOnFocusable: <hr> is a non-focusable decorative separator
    <hr key={key} className="rich-text-divider" aria-hidden="true" />
  ),
  table: (node, key, ctx) => {
    const rows = (node.content ?? []).filter((row) => row?.type === "tableRow");
    if (rows.length === 0) {
      return null;
    }
    const hasHeader = isHeaderRow(rows[0]);
    const headRows = hasHeader ? rows.slice(0, 1) : [];
    const bodyRows = hasHeader ? rows.slice(1) : rows;
    return (
      <section
        key={key}
        className="rich-text-table-wrap"
        aria-label={ctx.tableRegionLabel}
        // biome-ignore lint/a11y/noNoninteractiveTabindex: scrollable table region must be keyboard reachable
        tabIndex={0}
      >
        <table className="rich-text-table">
          {headRows.length > 0 && (
            <thead>
              {headRows.map((row, idx) => renderTableRow(row, `${key}-th-${idx}`, ctx, true))}
            </thead>
          )}
          {bodyRows.length > 0 && (
            <tbody>
              {bodyRows.map((row, idx) => renderTableRow(row, `${key}-tb-${idx}`, ctx, false))}
            </tbody>
          )}
        </table>
      </section>
    );
  },
  tableRow: (node, key, ctx) => renderTableRow(node, key, ctx),
  tableHeader: (node, key, ctx) => renderTableCell(node, key, "th", ctx),
  tableCell: (node, key, ctx) => renderTableCell(node, key, "td", ctx),
  text: (node, key, ctx) => {
    if (typeof node.text !== "string" || node.text.length === 0) {
      return null;
    }
    return <Fragment key={key}>{applyMarks(node.text, node.marks, key, ctx)}</Fragment>;
  },
  hardBreak: (_node, key) => <br key={key} />,
  ruby: (node, key, ctx) => {
    const base = typeof node.attrs?.base === "string" ? node.attrs.base.trim() : "";
    const rt = typeof node.attrs?.rt === "string" ? node.attrs.rt.trim() : "";
    if (!base || !rt) {
      return null;
    }
    const content = (
      <ruby className="rich-text-ruby" lang="ja">
        {base}
        <rp>(</rp>
        <rt>{rt}</rt>
        <rp>)</rp>
      </ruby>
    );
    return <Fragment key={key}>{applyMarks(content, node.marks, key, ctx)}</Fragment>;
  },
  callout: (node, key, ctx) => {
    const rawTone = node.attrs?.tone;
    const tone: RichDocCalloutTone = isRichDocCalloutTone(rawTone) ? rawTone : "note";
    const title = typeof node.attrs?.title === "string" ? node.attrs.title.trim() : "";
    return (
      <aside key={key} className="rich-text-callout" data-tone={tone} role="note">
        <div className="rich-text-callout-head">
          <Icon name={CALLOUT_ICON[tone]} className="icon-sm rich-text-callout-icon" />
          <strong className="rich-text-callout-title">{title || ctx.calloutLabels[tone]}</strong>
        </div>
        <div className="rich-text-callout-body">{renderChildren(node.content, key, ctx)}</div>
      </aside>
    );
  },
};

function renderNode(node: RichDocNode, key: string, ctx: RenderContext): ReactNode {
  if (!node || typeof node !== "object" || !Object.hasOwn(NODE_RENDERERS, node.type)) {
    return null;
  }
  return NODE_RENDERERS[node.type](node, key, ctx);
}

/**
 * Zero-TipTap, CSP-safe recursive React renderer for validated `RichDoc` v1 ASTs.
 * Never uses `dangerouslySetInnerHTML` or inline `style=` attributes.
 */
export function RichTextRenderer({
  doc,
  headingLevelOffset = 0,
  lang,
  className,
  compact = false,
}: RichTextRendererProps) {
  const { t } = useTranslation("common");

  if (!doc || isEmptyRichDoc(doc)) {
    return null;
  }

  const ctx: RenderContext = {
    headingLevelOffset,
    newTabLabel: t("opens_in_new_tab", "(opens in new tab)"),
    tableRegionLabel: t("richtext_editor.table", "Table"),
    calloutLabels: {
      note: t("richtext_editor.callout_note", "Note"),
      tip: t("richtext_editor.callout_tip", "Tip"),
      warning: t("richtext_editor.callout_warning", "Warning"),
    },
  };

  const classes = ["rich-text", compact ? "rich-text--compact" : undefined, className]
    .filter(Boolean)
    .join(" ");

  return (
    <div className={classes} lang={lang}>
      {renderChildren(doc.content, "rt", ctx)}
    </div>
  );
}
