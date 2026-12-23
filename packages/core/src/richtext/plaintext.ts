import { RICHTEXT_NODE_SPECS, RICHTEXT_VERSION, type RichDoc, type RichDocNode } from "./types.js";

function countCodePoints(text: string): number {
  let count = 0;
  for (const _ of text) {
    count += 1;
  }
  return count;
}

function hasVisibleContent(nodes: readonly RichDocNode[] | undefined): boolean {
  if (!nodes || nodes.length === 0) {
    return false;
  }
  for (const node of nodes) {
    if (!node || typeof node !== "object") {
      continue;
    }
    if (node.type === "text") {
      if (typeof node.text === "string" && /\S/.test(node.text)) {
        return true;
      }
      continue;
    }
    const spec = Object.hasOwn(RICHTEXT_NODE_SPECS, node.type)
      ? RICHTEXT_NODE_SPECS[node.type]
      : undefined;
    if (spec?.isMeaningfulLeaf) {
      return true;
    }
    if (hasVisibleContent(node.content)) {
      return true;
    }
  }
  return false;
}

/**
 * Reports whether a RichDoc is null, empty, contains only whitespace text,
 * and has no meaningful leaf node such as `horizontalRule`.
 */
export function isEmptyRichDoc(doc: RichDoc | null | undefined): boolean {
  if (doc?.type !== "doc" || !Array.isArray(doc.content) || doc.content.length === 0) {
    return true;
  }
  return !hasVisibleContent(doc.content);
}

function renderInlineNodes(nodes: readonly RichDocNode[] | undefined): string {
  if (!nodes || nodes.length === 0) {
    return "";
  }
  let out = "";
  for (const node of nodes) {
    if (!node || typeof node !== "object") {
      continue;
    }
    if (node.type === "text") {
      if (typeof node.text === "string") {
        out += node.text;
      }
    } else if (node.type === "hardBreak") {
      out += "\n";
    } else if (node.content) {
      out += renderBlockNodes(node.content, "\n\n");
    }
  }
  return out;
}

function renderTableRow(node: RichDocNode): string {
  if (!node.content || node.content.length === 0) {
    return "";
  }
  const cells: string[] = [];
  for (const cell of node.content) {
    if (!cell || typeof cell !== "object") {
      continue;
    }
    const text = renderBlockNodes(cell.content, "\n\n");
    if (text.length > 0) {
      cells.push(text);
    }
  }
  return cells.join(" ");
}

function renderBlockNode(node: RichDocNode): string {
  if (!node || typeof node !== "object") {
    return "";
  }
  switch (node.type) {
    case "paragraph":
    case "heading":
    case "codeBlock":
      return renderInlineNodes(node.content);
    case "horizontalRule":
      return "";
    case "bulletList":
    case "orderedList":
    case "listItem":
    case "blockquote":
    case "tableHeader":
    case "tableCell":
      return renderBlockNodes(node.content, "\n\n");
    case "table": {
      if (!node.content || node.content.length === 0) {
        return "";
      }
      const rows: string[] = [];
      for (const row of node.content) {
        if (!row || typeof row !== "object") {
          continue;
        }
        const rendered = row.type === "tableRow" ? renderTableRow(row) : renderBlockNode(row);
        if (rendered.length > 0) {
          rows.push(rendered);
        }
      }
      return rows.join("\n");
    }
    case "tableRow":
      return renderTableRow(node);
    case "text":
      return typeof node.text === "string" ? node.text : "";
    case "hardBreak":
      return "\n";
    default:
      return "";
  }
}

function renderBlockNodes(nodes: readonly RichDocNode[] | undefined, separator: string): string {
  if (!nodes || nodes.length === 0) {
    return "";
  }
  const parts: string[] = [];
  for (const node of nodes) {
    const rendered = renderBlockNode(node);
    if (rendered.length > 0) {
      parts.push(rendered);
    }
  }
  return parts.join(separator);
}

/**
 * Extracts clean plain text for FTS5 indexing and previews:
 * `\n\n` between blocks, `\n` on hard breaks, spaces between table cells,
 * and zero JSON, mark, or link URL noise.
 */
export function richDocToPlainText(doc: RichDoc | null | undefined): string {
  if (doc?.type !== "doc" || !Array.isArray(doc.content)) {
    return "";
  }
  return renderBlockNodes(doc.content, "\n\n");
}

/**
 * Collapses whitespace/newlines to single spaces and truncates cleanly at a
 * word boundary with an ellipsis (`…`) without splitting surrogate pairs.
 */
export function richDocExcerpt(doc: RichDoc | null | undefined, maxChars = 160): string {
  if (maxChars <= 0) {
    return "";
  }
  const collapsed = richDocToPlainText(doc).replace(/\s+/g, " ").trim();
  if (collapsed.length === 0) {
    return "";
  }
  const points = Array.from(collapsed);
  if (points.length <= maxChars) {
    return collapsed;
  }
  if (maxChars === 1) {
    return "…";
  }

  const limit = maxChars - 1;
  const candidate = points.slice(0, limit);
  const nextChar = points[limit];

  // If the cut lands right at a whitespace boundary, keep the whole prefix.
  if (nextChar !== undefined && /\s/.test(nextChar)) {
    return `${candidate.join("").trimEnd()}…`;
  }

  let lastSpace = -1;
  for (let i = candidate.length - 1; i >= 0; i -= 1) {
    const ch = candidate[i];
    if (ch !== undefined && /\s/.test(ch)) {
      lastSpace = i;
      break;
    }
  }

  if (lastSpace > 0) {
    return `${candidate.slice(0, lastSpace).join("").trimEnd()}…`;
  }
  return `${candidate.join("")}…`;
}

/**
 * Counts Unicode code points (runes) of visible plain text, matching Go's
 * `utf8.RuneCountInString(PlainText(doc))`.
 */
export function countRichDocRunes(doc: RichDoc | null | undefined): number {
  return countCodePoints(richDocToPlainText(doc));
}

/**
 * Converts plain text into a RichDoc v1 document. Normalizes CRLF/CR to LF,
 * NFC-normalizes text, trims outer whitespace, splits `\n\n+` into paragraphs,
 * and maps single `\n` to `hardBreak`. Empty/whitespace input returns `null`.
 */
export function plainTextToRichDoc(text: string): RichDoc | null {
  if (typeof text !== "string" || text.length === 0) {
    return null;
  }
  const normalized = text.replace(/\r\n/g, "\n").replace(/\r/g, "\n").normalize("NFC").trim();
  if (normalized.length === 0) {
    return null;
  }

  const paragraphs: RichDocNode[] = [];
  for (const rawParagraph of normalized.split(/\n{2,}/)) {
    const lines = rawParagraph.split("\n");
    const content: RichDocNode[] = [];
    for (let i = 0; i < lines.length; i += 1) {
      if (i > 0) {
        content.push({ type: "hardBreak" });
      }
      const line = lines[i];
      if (line !== undefined && line.length > 0) {
        content.push({ type: "text", text: line });
      }
    }
    if (content.length > 0) {
      paragraphs.push({ type: "paragraph", content });
    }
  }

  if (paragraphs.length === 0) {
    return null;
  }
  return {
    version: RICHTEXT_VERSION,
    type: "doc",
    content: paragraphs,
  };
}
