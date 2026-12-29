import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import {
  RICHTEXT_TERM_HIGHLIGHT_KINDS,
  RICHTEXT_VERSION,
  type RichDoc,
  type RichDocMark,
} from "@momiji/core/richtext";
import { cleanup, render, screen } from "@testing-library/react";
import type { ReactNode } from "react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter } from "react-router";
import { afterEach, describe, expect, it } from "vitest";
import { axe } from "vitest-axe";
import { RichTextRenderer } from "./RichTextRenderer";

async function renderWithProviders(ui: ReactNode) {
  const i18n = await createI18nInstance({
    lng: "en",
    plugins: [initReactI18next],
  });
  return render(
    <I18nextProvider i18n={i18n}>
      <MemoryRouter>{ui}</MemoryRouter>
    </I18nextProvider>,
  );
}

describe("RichTextRenderer", () => {
  afterEach(() => {
    cleanup();
  });

  it("returns null for null, undefined, and empty whitespace documents", async () => {
    const emptyDoc: RichDoc = {
      version: RICHTEXT_VERSION,
      type: "doc",
      content: [{ type: "paragraph", content: [{ type: "text", text: "   " }] }],
    };

    const { container } = await renderWithProviders(
      <>
        <RichTextRenderer doc={null} />
        <RichTextRenderer doc={undefined} />
        <RichTextRenderer doc={emptyDoc} />
      </>,
    );

    expect(container.querySelector(".rich-text")).toBeNull();
  });

  it("renders all RichDoc v1 block types, marks, orderedList start, table spans, and passes axe", async () => {
    const doc: RichDoc = {
      version: RICHTEXT_VERSION,
      type: "doc",
      content: [
        { type: "heading", attrs: { level: 2 }, content: [{ type: "text", text: "Overview" }] },
        {
          type: "paragraph",
          content: [
            { type: "text", text: "Bold", marks: [{ type: "bold" }] },
            { type: "text", text: " " },
            { type: "text", text: "Italic", marks: [{ type: "italic" }] },
            { type: "text", text: " " },
            { type: "text", text: "Strike", marks: [{ type: "strike" }] },
            { type: "text", text: " " },
            { type: "text", text: "inline()", marks: [{ type: "code" }] },
            { type: "hardBreak" },
            { type: "text", text: "Line two" },
          ],
        },
        {
          type: "bulletList",
          content: [
            {
              type: "listItem",
              content: [{ type: "paragraph", content: [{ type: "text", text: "Bullet A" }] }],
            },
          ],
        },
        {
          type: "orderedList",
          attrs: { start: 3 },
          content: [
            {
              type: "listItem",
              content: [{ type: "paragraph", content: [{ type: "text", text: "Step three" }] }],
            },
          ],
        },
        {
          type: "blockquote",
          content: [{ type: "paragraph", content: [{ type: "text", text: "Quoted etymology" }] }],
        },
        {
          type: "codeBlock",
          attrs: { language: "ts" },
          content: [
            {
              type: "text",
              text: "const kanji = '漢';",
              marks: [{ type: "bold" }],
            },
          ],
        },
        { type: "horizontalRule" },
        {
          type: "table",
          content: [
            {
              type: "tableRow",
              content: [
                {
                  type: "tableHeader",
                  attrs: { colspan: 2 },
                  content: [{ type: "paragraph", content: [{ type: "text", text: "Header" }] }],
                },
              ],
            },
            {
              type: "tableRow",
              content: [
                {
                  type: "tableCell",
                  attrs: { rowspan: 2 },
                  content: [{ type: "paragraph", content: [{ type: "text", text: "Cell A" }] }],
                },
                {
                  type: "tableCell",
                  content: [{ type: "paragraph", content: [{ type: "text", text: "Cell B" }] }],
                },
              ],
            },
            {
              type: "tableRow",
              content: [
                {
                  type: "tableCell",
                  content: [{ type: "paragraph", content: [{ type: "text", text: "Cell C" }] }],
                },
              ],
            },
          ],
        },
      ],
    };

    const { container } = await renderWithProviders(<RichTextRenderer doc={doc} lang="en" />);

    expect(screen.getByRole("heading", { level: 2, name: "Overview" })).toBeInTheDocument();
    expect(container.querySelector("strong")?.textContent).toBe("Bold");
    expect(container.querySelector("em")?.textContent).toBe("Italic");
    expect(container.querySelector("s")?.textContent).toBe("Strike");
    expect(container.querySelector("p > code")?.textContent).toBe("inline()");
    expect(container.querySelector("br")).toBeInTheDocument();
    expect(container.querySelector("ul li")?.textContent).toBe("Bullet A");
    expect(container.querySelector("ol")).toHaveAttribute("start", "3");
    expect(container.querySelector("blockquote")?.textContent).toBe("Quoted etymology");

    const codeBlock = container.querySelector("pre > code");
    expect(codeBlock).toHaveClass("language-ts");
    expect(codeBlock?.querySelector("strong")).toBeNull();
    expect(codeBlock?.textContent).toBe("const kanji = '漢';");

    expect(container.querySelector("hr.rich-text-divider")).toBeInTheDocument();

    const tableWrap = container.querySelector(".rich-text-table-wrap");
    expect(tableWrap).toHaveAttribute("tabindex", "0");
    expect(screen.getByRole("region", { name: "Table" })).toBe(tableWrap);
    expect(container.querySelector("th")).toHaveAttribute("colspan", "2");
    expect(container.querySelector("td")).toHaveAttribute("rowspan", "2");
    expect(container.querySelector("[style]")).toBeNull();

    expect(await axe(container)).toHaveNoViolations();
  });

  it("clamps headingLevelOffset between h2 and h6", async () => {
    const doc: RichDoc = {
      version: RICHTEXT_VERSION,
      type: "doc",
      content: [
        { type: "heading", attrs: { level: 2 }, content: [{ type: "text", text: "H2 Base" }] },
        { type: "heading", attrs: { level: 4 }, content: [{ type: "text", text: "H4 Base" }] },
      ],
    };

    const { rerender } = await renderWithProviders(
      <RichTextRenderer doc={doc} headingLevelOffset={3} />,
    );
    expect(screen.getByRole("heading", { level: 5, name: "H2 Base" })).toBeInTheDocument();
    expect(screen.getByRole("heading", { level: 6, name: "H4 Base" })).toBeInTheDocument();

    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    rerender(
      <I18nextProvider i18n={i18n}>
        <MemoryRouter>
          <RichTextRenderer doc={doc} headingLevelOffset={-5} />
        </MemoryRouter>
      </I18nextProvider>,
    );
    expect(screen.getByRole("heading", { level: 2, name: "H2 Base" })).toBeInTheDocument();
    expect(screen.getByRole("heading", { level: 2, name: "H4 Base" })).toBeInTheDocument();
  });

  it("routes internal links via Router, hardens external links, supports mailto, and neutralizes unsafe URLs and HTML", async () => {
    const doc: RichDoc = {
      version: RICHTEXT_VERSION,
      type: "doc",
      content: [
        {
          type: "paragraph",
          content: [
            {
              type: "text",
              text: "Kanji Entry",
              marks: [{ type: "link", attrs: { href: "/lexicon/kanji/kanji-1" } }],
            },
            { type: "text", text: " " },
            {
              type: "text",
              text: "External Ref",
              marks: [{ type: "link", attrs: { href: "https://example.com/ref" } }],
            },
            { type: "text", text: " " },
            {
              type: "text",
              text: "Email Us",
              marks: [{ type: "link", attrs: { href: "mailto:info@example.com" } }],
            },
            { type: "text", text: " " },
            {
              type: "text",
              text: "BadJS",
              marks: [{ type: "link", attrs: { href: "javascript:alert(1)" } }],
            },
            { type: "text", text: " " },
            {
              type: "text",
              text: "BadData",
              marks: [{ type: "link", attrs: { href: "data:text/html,<script>x</script>" } }],
            },
            { type: "text", text: " " },
            {
              type: "text",
              text: "BadProtoRel",
              marks: [{ type: "link", attrs: { href: "//evil.example/phish" } }],
            },
            { type: "text", text: " " },
            {
              type: "text",
              text: "BadSlash",
              marks: [{ type: "link", attrs: { href: "/\\evil.example" } }],
            },
            { type: "text", text: " <img src=x onerror=alert(1)>" },
          ],
        },
      ],
    };

    const { container } = await renderWithProviders(<RichTextRenderer doc={doc} compact />);

    const internal = screen.getByRole("link", { name: "Kanji Entry" });
    expect(internal).toHaveAttribute("href", "/lexicon/kanji/kanji-1");
    expect(internal).not.toHaveAttribute("target");

    const external = screen.getByRole("link", { name: /External Ref/ });
    expect(external).toHaveAttribute("href", "https://example.com/ref");
    expect(external).toHaveAttribute("target", "_blank");
    expect(external).toHaveAttribute("rel", "noopener noreferrer");
    expect(external.querySelector("svg.rich-text-external-icon")).toBeInTheDocument();

    const mailto = screen.getByRole("link", { name: "Email Us" });
    expect(mailto).toHaveAttribute("href", "mailto:info@example.com");
    expect(mailto).not.toHaveAttribute("target");

    // Unsafe URLs degrade cleanly to plain text with no <a> element.
    expect(screen.queryByRole("link", { name: "BadJS" })).toBeNull();
    expect(screen.queryByRole("link", { name: "BadData" })).toBeNull();
    expect(screen.queryByRole("link", { name: "BadProtoRel" })).toBeNull();
    expect(screen.queryByRole("link", { name: "BadSlash" })).toBeNull();
    expect(container.textContent).toContain("BadJS");
    expect(container.textContent).toContain("BadData");
    expect(container.textContent).toContain("BadProtoRel");
    expect(container.textContent).toContain("BadSlash");

    // Raw HTML inside text nodes is escaped, never parsed.
    expect(container.querySelector("img")).toBeNull();
    expect(container.textContent).toContain("<img src=x onerror=alert(1)>");
    expect(container.querySelector(".rich-text--compact")).toBeInTheDocument();

    expect(await axe(container)).toHaveNoViolations();
  });

  it("renders all four termHighlight kinds, degrades invalid kinds safely, supports mark nesting, and passes axe", async () => {
    const malformedKindMark = {
      type: "termHighlight",
      attrs: { kind: "evil" },
    } as unknown as RichDocMark;
    const missingAttrsMark = {
      type: "termHighlight",
    } as unknown as RichDocMark;

    const doc: RichDoc = {
      version: RICHTEXT_VERSION,
      type: "doc",
      content: [
        {
          type: "paragraph",
          content: [
            ...RICHTEXT_TERM_HIGHLIGHT_KINDS.flatMap((kind, index) => [
              ...(index > 0 ? [{ type: "text" as const, text: " " }] : []),
              {
                type: "text" as const,
                text: `term-${kind}`,
                marks: [{ type: "termHighlight" as const, attrs: { kind } }],
              },
            ]),
            { type: "text", text: " " },
            {
              type: "text",
              text: "BoldKanjiLink",
              marks: [
                { type: "bold" },
                { type: "link", attrs: { href: "/lexicon/kanji/kanji-1" } },
                { type: "termHighlight", attrs: { kind: "kanji" } },
              ],
            },
            { type: "text", text: " " },
            {
              type: "text",
              text: "BadKind",
              marks: [malformedKindMark],
            },
            { type: "text", text: " " },
            {
              type: "text",
              text: "MissingAttrs",
              marks: [missingAttrsMark],
            },
          ],
        },
      ],
    };

    const { container } = await renderWithProviders(<RichTextRenderer doc={doc} lang="en" />);

    const marks = Array.from(container.querySelectorAll("mark"));
    expect(marks).toHaveLength(5);

    for (const kind of RICHTEXT_TERM_HIGHLIGHT_KINDS) {
      const mark = container.querySelector(`mark.rich-text-highlight[data-term-kind="${kind}"]`);
      expect(mark).toBeInTheDocument();
      expect(mark?.textContent).toBe(`term-${kind}`);
      expect(mark).not.toHaveAttribute("style");
    }

    const nestedLink = screen.getByRole("link", { name: "BoldKanjiLink" });
    expect(nestedLink.closest("strong")).not.toBeNull();
    const nestedMark = nestedLink.querySelector('mark.rich-text-highlight[data-term-kind="kanji"]');
    expect(nestedMark).toBeInTheDocument();
    expect(nestedMark?.textContent).toBe("BoldKanjiLink");

    // Malformed / missing attrs degrade to plain text without <mark>.
    expect(container.textContent).toContain("BadKind");
    expect(container.textContent).toContain("MissingAttrs");
    for (const mark of marks) {
      expect(mark.textContent).not.toContain("BadKind");
      expect(mark.textContent).not.toContain("MissingAttrs");
    }
    expect(container.querySelector("[style]")).toBeNull();

    expect(await axe(container)).toHaveNoViolations();
  });

  it("emits scope='col' on <th> inside <thead> and omits it on <th> inside <tbody>", async () => {
    const doc: RichDoc = {
      version: RICHTEXT_VERSION,
      type: "doc",
      content: [
        {
          type: "table",
          content: [
            {
              type: "tableRow",
              content: [
                {
                  type: "tableHeader",
                  content: [{ type: "paragraph", content: [{ type: "text", text: "Col A" }] }],
                },
                {
                  type: "tableHeader",
                  content: [{ type: "paragraph", content: [{ type: "text", text: "Col B" }] }],
                },
              ],
            },
            {
              type: "tableRow",
              content: [
                {
                  type: "tableHeader",
                  content: [{ type: "paragraph", content: [{ type: "text", text: "Row 1" }] }],
                },
                {
                  type: "tableCell",
                  content: [{ type: "paragraph", content: [{ type: "text", text: "Value 1" }] }],
                },
              ],
            },
          ],
        },
      ],
    };

    const { container } = await renderWithProviders(<RichTextRenderer doc={doc} />);

    const headHeaders = container.querySelectorAll("thead th");
    expect(headHeaders).toHaveLength(2);
    for (const th of headHeaders) {
      expect(th).toHaveAttribute("scope", "col");
    }

    const bodyHeader = container.querySelector("tbody th");
    expect(bodyHeader).toBeInTheDocument();
    expect(bodyHeader?.textContent).toBe("Row 1");
    expect(bodyHeader).not.toHaveAttribute("scope");

    expect(await axe(container)).toHaveNoViolations();
  });

  it("renders ruby furigana nodes with <rp>/<rt>, marks, dark reading pill contrast hook, and passes axe", async () => {
    const doc: RichDoc = {
      version: RICHTEXT_VERSION,
      type: "doc",
      content: [
        {
          type: "paragraph",
          content: [
            { type: "ruby", attrs: { base: "学生", rt: "がくせい" } },
            { type: "text", text: " " },
            {
              type: "ruby",
              attrs: { base: "海", rt: "うみ" },
              marks: [
                { type: "bold" },
                { type: "link", attrs: { href: "/lexicon/kanji/k1" } },
                { type: "termHighlight", attrs: { kind: "reading" } },
              ],
            },
            { type: "ruby", attrs: { base: " ", rt: "empty" } },
          ],
        },
      ],
    };

    const { container } = await renderWithProviders(<RichTextRenderer doc={doc} lang="en" />);

    const rubies = container.querySelectorAll("ruby.rich-text-ruby");
    expect(rubies).toHaveLength(2);
    expect(rubies[0]).toHaveAttribute("lang", "ja");
    expect(rubies[0]?.querySelector("rt")?.textContent).toBe("がくせい");
    expect(rubies[0]?.querySelectorAll("rp")).toHaveLength(2);
    expect(rubies[1]?.closest('mark[data-term-kind="reading"]')).not.toBeNull();
    expect(rubies[1]?.closest("a")).toHaveAttribute("href", "/lexicon/kanji/k1");
    expect(rubies[1]?.closest("strong")).not.toBeNull();
    expect(container.querySelector("[style]")).toBeNull();

    expect(await axe(container)).toHaveNoViolations();
  });

  it("renders note, tip, and warning callout blocks with fallback and custom titles and passes axe", async () => {
    const doc: RichDoc = {
      version: RICHTEXT_VERSION,
      type: "doc",
      content: [
        {
          type: "callout",
          attrs: { tone: "note" },
          content: [{ type: "paragraph", content: [{ type: "text", text: "Neutral note body." }] }],
        },
        {
          type: "callout",
          attrs: { tone: "tip", title: "Mnemonic tip" },
          content: [{ type: "paragraph", content: [{ type: "text", text: "Picture the river." }] }],
        },
        {
          type: "callout",
          attrs: { tone: "warning", title: "Lookalike kanji" },
          content: [
            {
              type: "paragraph",
              content: [{ type: "ruby", attrs: { base: "海", rt: "うみ" } }],
            },
          ],
        },
      ],
    };

    const { container } = await renderWithProviders(<RichTextRenderer doc={doc} lang="en" />);

    const callouts = container.querySelectorAll("aside.rich-text-callout");
    expect(callouts).toHaveLength(3);
    expect(callouts[0]).toHaveAttribute("data-tone", "note");
    expect(callouts[0]?.querySelector(".rich-text-callout-title")?.textContent).toBe("Note");
    expect(callouts[1]).toHaveAttribute("data-tone", "tip");
    expect(callouts[1]?.querySelector(".rich-text-callout-title")?.textContent).toBe(
      "Mnemonic tip",
    );
    expect(callouts[2]).toHaveAttribute("data-tone", "warning");
    expect(callouts[2]?.querySelector("ruby rt")?.textContent).toBe("うみ");
    expect(container.querySelector("[style]")).toBeNull();

    expect(await axe(container)).toHaveNoViolations();
  });
});
