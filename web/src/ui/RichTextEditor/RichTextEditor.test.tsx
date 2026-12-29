import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { RICHTEXT_VERSION, type RichDoc } from "@momiji/core/richtext";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { Editor } from "@tiptap/core";
import { NodeSelection } from "@tiptap/pm/state";
import type { ReactNode } from "react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, beforeAll, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { FormField } from "../FormField/FormField";
import {
  createRichTextExtensions,
  isImeComposingProseMirror,
  transformPastedHTML,
} from "./extensions";
import { RichTextEditor } from "./RichTextEditor";

async function renderWithI18n(ui: ReactNode) {
  const i18n = await createI18nInstance({
    lng: "en",
    plugins: [initReactI18next],
  });
  return render(<I18nextProvider i18n={i18n}>{ui}</I18nextProvider>);
}

const sampleDoc: RichDoc = {
  version: RICHTEXT_VERSION,
  type: "doc",
  content: [{ type: "paragraph", content: [{ type: "text", text: "Hello kanji" }] }],
};

describe("RichTextEditor utilities", () => {
  it("strips style, class, id, data-*, on*, active tags, and unsafe hrefs in transformPastedHTML", () => {
    const dirty = [
      '<p class="lead" id="p1" data-foo="bar" style="color:red" onclick="evil()">',
      '<strong style="font-weight:900">Keep</strong> ',
      '<a href="javascript:alert(1)" target="_blank">BadJS</a> ',
      '<a href="vbscript:alert(1)">BadVBS</a> ',
      '<a href="data:text/html,hi">BadData</a> ',
      '<a href="//evil.example/x">BadProto</a> ',
      '<a href="/\\evil.example/y">BadBackslash</a> ',
      '<a href="https://user:pass@example.com/ok">BadUserInfo</a> ',
      '<a href="javascript:alert(1)"><strong>KeepNested</strong></a> ',
      '<a href="https://example.com/ok" rel="opener" class="lnk">GoodExt</a> ',
      '<a href="/lexicon/kanji/k1">GoodInt</a>',
      "<!-- hidden comment -->",
      "</p>",
      "<script>alert(1)</script>",
      "<style>body{display:none}</style>",
      '<iframe src="https://evil.example"></iframe>',
      '<img src="x" onerror="alert(1)">',
      "<svg><script>alert(1)</script></svg>",
      '<object data="x"></object>',
      '<embed src="x">',
      "<noembed><img src=x onerror=alert(1)></noembed>",
      "<xmp><script>alert(1)</script></xmp>",
      "<math><mtext>x</mtext></math>",
      '<ol start="3" type="a"><li>Item</li></ol>',
      '<table><tr><th colspan="2" style="width:100px" data-col="1">H</th></tr><tr><td rowspan="99">C</td></tr></table>',
    ].join("");

    const clean = transformPastedHTML(dirty);
    expect(clean).not.toMatch(/style=/i);
    expect(clean).not.toMatch(/class=/i);
    expect(clean).not.toMatch(/id=/i);
    expect(clean).not.toMatch(/data-foo/i);
    expect(clean).not.toMatch(/data-col/i);
    expect(clean).not.toMatch(/onclick/i);
    expect(clean).not.toMatch(/onerror/i);
    expect(clean).not.toMatch(/target=/i);
    expect(clean).not.toMatch(/rel=/i);
    expect(clean).not.toMatch(/type="a"/i);
    expect(clean).not.toMatch(/<script/i);
    expect(clean).not.toMatch(/<style/i);
    expect(clean).not.toMatch(/<iframe/i);
    expect(clean).not.toMatch(/<img/i);
    expect(clean).not.toMatch(/<svg/i);
    expect(clean).not.toMatch(/<object/i);
    expect(clean).not.toMatch(/<embed/i);
    expect(clean).not.toMatch(/<noembed/i);
    expect(clean).not.toMatch(/<xmp/i);
    expect(clean).not.toMatch(/<math/i);
    expect(clean).not.toMatch(/<!--/);
    expect(clean).not.toContain("hidden comment");
    expect(clean).not.toMatch(/javascript:/i);
    expect(clean).not.toMatch(/vbscript:/i);
    expect(clean).not.toMatch(/data:text/i);
    expect(clean).not.toMatch(/\/\/evil\.example/i);
    expect(clean).not.toMatch(/\/\\evil\.example/i);
    expect(clean).not.toMatch(/user:pass@/i);

    expect(clean).toContain("<strong>Keep</strong>");
    expect(clean).toContain("<strong>KeepNested</strong>");
    expect(clean).toContain("BadJS");
    expect(clean).toContain("BadVBS");
    expect(clean).toContain("BadData");
    expect(clean).toContain("BadProto");
    expect(clean).toContain("BadBackslash");
    expect(clean).toContain("BadUserInfo");
    expect(clean).toContain('<a href="https://example.com/ok">GoodExt</a>');
    expect(clean).toContain('<a href="/lexicon/kanji/k1">GoodInt</a>');
    expect(clean).toContain('<ol start="3">');
    expect(clean).toContain('<th colspan="2">H</th>');
    expect(clean).not.toContain('rowspan="99"');
  });

  it("preserves valid termHighlight marks in transformPastedHTML while stripping styles and invalid kinds", () => {
    const dirty = [
      '<p><mark data-term-kind="reading" style="background:yellow" class="x" onclick="evil()">かな</mark>',
      '<mark data-term-kind="evil" style="color:red">bad</mark></p>',
    ].join("");

    const clean = transformPastedHTML(dirty);
    expect(clean).toContain('<mark data-term-kind="reading">かな</mark>');
    expect(clean).not.toMatch(/style=/i);
    expect(clean).not.toMatch(/class=/i);
    expect(clean).not.toMatch(/onclick/i);
    expect(clean).not.toContain("evil");
    expect(clean).toContain("<mark>bad</mark>");
  });

  it("detects IME composition via view.composing or transaction composition meta", () => {
    expect(isImeComposingProseMirror(null)).toBe(false);
    expect(isImeComposingProseMirror({ composing: false })).toBe(false);
    expect(isImeComposingProseMirror({ composing: true })).toBe(true);
    expect(
      isImeComposingProseMirror(
        { composing: false },
        { getMeta: (key) => (key === "composition" ? true : undefined) },
      ),
    ).toBe(true);
  });
});

function selectAllEditorText(textbox: HTMLElement) {
  textbox.focus();
  fireEvent.keyDown(textbox, { key: "a", ctrlKey: true });
  const paragraph = textbox.querySelector("p");
  const textNode = paragraph?.firstChild;
  if (textNode) {
    const range = document.createRange();
    range.setStart(textNode, 0);
    range.setEnd(textNode, textNode.textContent?.length ?? 0);
    const selection = window.getSelection();
    selection?.removeAllRanges();
    selection?.addRange(range);
    fireEvent(document, new Event("selectionchange"));
  }
}

describe("RichTextEditor component", () => {
  beforeAll(() => {
    const emptyRect = {
      x: 0,
      y: 0,
      top: 0,
      left: 0,
      right: 0,
      bottom: 0,
      width: 0,
      height: 0,
      toJSON: () => ({}),
    } as DOMRect;
    if (typeof Range !== "undefined") {
      if (!Range.prototype.getClientRects) {
        Range.prototype.getClientRects = () =>
          ({
            length: 0,
            item: () => null,
            [Symbol.iterator]: function* () {},
          }) as DOMRectList;
      }
      if (!Range.prototype.getBoundingClientRect) {
        Range.prototype.getBoundingClientRect = () => emptyRect;
      }
    }
    if (typeof Text !== "undefined" && !("getClientRects" in Text.prototype)) {
      Object.defineProperty(Text.prototype, "getClientRects", {
        value: () =>
          ({
            length: 0,
            item: () => null,
            [Symbol.iterator]: function* () {},
          }) as DOMRectList,
      });
    }
    if (typeof Element !== "undefined" && !Element.prototype.scrollIntoView) {
      Element.prototype.scrollIntoView = () => {};
    }
  });

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("renders full toolbar with roving tabindex, executes formatting actions, emits zero inline styles, and passes axe", async () => {
    const onChange = vi.fn();
    const { container } = await renderWithI18n(
      <RichTextEditor
        value={sampleDoc}
        onChange={onChange}
        variant="full"
        maxRunes={2000}
        ariaLabel="Study note"
      />,
    );

    const textbox = await screen.findByRole("textbox", { name: "Study note" });
    expect(textbox).toBeInTheDocument();

    const toolbar = screen.getByRole("toolbar", { name: "Formatting toolbar" });
    expect(toolbar.querySelector('fieldset[aria-label="Inline formatting"]')).toBeInTheDocument();
    expect(toolbar.querySelector('fieldset[aria-label="Blocks"]')).toBeInTheDocument();
    expect(toolbar.querySelector('fieldset[aria-label="History"]')).toBeInTheDocument();

    const controls = Array.from(toolbar.querySelectorAll<HTMLButtonElement>("button.rte-tool-btn"));
    expect(controls[0]).toHaveAccessibleName("Heading");
    expect(controls[1]).toHaveAccessibleName("Bold");
    expect(controls[controls.length - 1]).toHaveAccessibleName("Redo");
    expect(controls[0]).toHaveAttribute("tabindex", "0");
    expect(controls[1]).toHaveAttribute("tabindex", "-1");

    // Roving tabindex moves across visible triggers only (never into hidden menu items).
    controls[0]?.focus();
    fireEvent.keyDown(toolbar, { key: "ArrowRight" });
    expect(document.activeElement).toBe(controls[1]);
    expect(controls[1]).toHaveAttribute("tabindex", "0");
    expect(controls[0]).toHaveAttribute("tabindex", "-1");

    // IME composition (isComposing or keyCode 229) must not move toolbar focus.
    fireEvent.keyDown(toolbar, { key: "ArrowRight", isComposing: true });
    expect(document.activeElement).toBe(controls[1]);
    fireEvent.keyDown(toolbar, { key: "ArrowRight", keyCode: 229 });
    expect(document.activeElement).toBe(controls[1]);

    fireEvent.keyDown(toolbar, { key: "End" });
    expect(document.activeElement).toBe(controls[controls.length - 1]);

    fireEvent.keyDown(toolbar, { key: "Home" });
    expect(document.activeElement).toBe(controls[0]);
    expect(toolbar.querySelector('[role^="menuitem"][tabindex="0"]')).toBeNull();

    // Formatting toggles update aria-pressed & emit normalized RichDoc.
    const boldBtn = screen.getByRole("button", { name: "Bold" });
    fireEvent.click(boldBtn);
    expect(boldBtn).toHaveAttribute("aria-pressed", "true");

    const bulletBtn = screen.getByRole("button", { name: "Bullet list" });
    fireEvent.click(bulletBtn);
    expect(bulletBtn).toHaveAttribute("aria-pressed", "true");
    expect(onChange).toHaveBeenCalled();

    // Horizontal rule inserts cleanly.
    fireEvent.click(screen.getByRole("button", { name: "Horizontal rule" }));
    expect(textbox.querySelector("hr")).toBeInTheDocument();

    // Check axe before inserting an intentionally blank editable table.
    expect(await axe(container)).toHaveNoViolations();

    // Table insert via Popover menu creates table without inline styles or colwidth.
    fireEvent.click(screen.getByRole("button", { name: "Table" }));
    fireEvent.click(screen.getByRole("menuitem", { name: "Insert table" }));
    expect(textbox.querySelector("table")).toBeInTheDocument();
    expect(container.querySelector("[style]")).toBeNull();

    // Visible rune counter reflects content.
    expect(screen.getByText(/\/ 2000/)).toBeInTheDocument();
  });

  it("exposes full block, table, and history parity inside compact overflow Popover", async () => {
    const onChange = vi.fn();
    const { container } = await renderWithI18n(
      <RichTextEditor
        value={sampleDoc}
        onChange={onChange}
        variant="compact"
        maxRunes={2000}
        ariaLabel="Mnemonic"
      />,
    );

    const textbox = await screen.findByRole("textbox", { name: "Mnemonic" });
    expect(textbox).toBeInTheDocument();

    // Primary calm row buttons.
    expect(screen.getByRole("button", { name: "Bold" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Italic" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Strikethrough" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Inline code" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Bullet list" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Add link" })).toBeInTheDocument();

    const toolbar = screen.getByRole("toolbar", { name: "Formatting toolbar" });
    const compactControls = Array.from(
      toolbar.querySelectorAll<HTMLButtonElement>("button.rte-tool-btn"),
    );
    const moreTrigger = screen.getByRole("button", { name: "More formatting" });
    expect(compactControls[compactControls.length - 1]).toBe(moreTrigger);

    // The overflow trigger is pinned outside the horizontal scroll track so it never clips away.
    const scrollTrack = toolbar.querySelector<HTMLElement>(".rte-toolbar-scroll");
    expect(scrollTrack).toBeInTheDocument();
    expect(scrollTrack).toContainElement(screen.getByRole("button", { name: "Bold" }));
    expect(scrollTrack).toContainElement(screen.getByRole("button", { name: "Bullet list" }));
    expect(scrollTrack).not.toContainElement(moreTrigger);
    expect(moreTrigger.closest(".rte-toolbar-pin")).not.toBeNull();
    expect(moreTrigger.closest(".rte-toolbar")).toBe(toolbar);

    // Roving tabindex spans the scroll track and the pinned trigger.
    const bulletBtn = screen.getByRole("button", { name: "Bullet list" });
    bulletBtn.focus();
    fireEvent.keyDown(toolbar, { key: "ArrowRight" });
    expect(document.activeElement).toBe(moreTrigger);
    expect(moreTrigger).toHaveAttribute("tabindex", "0");
    fireEvent.keyDown(toolbar, { key: "ArrowLeft" });
    expect(document.activeElement).toBe(bulletBtn);
    fireEvent.keyDown(toolbar, { key: "End" });
    expect(document.activeElement).toBe(moreTrigger);
    moreTrigger.focus();
    fireEvent.keyDown(toolbar, { key: "ArrowRight" });
    expect(document.activeElement).toBe(compactControls[0]);
    expect(compactControls[0]).toHaveAccessibleName("Bold");

    fireEvent.click(moreTrigger);

    // Every remaining action is available in the overflow menu.
    expect(screen.getByRole("menuitemradio", { name: "Paragraph" })).toBeInTheDocument();
    expect(screen.getByRole("menuitemradio", { name: "Heading 2" })).toBeInTheDocument();
    expect(screen.getByRole("menuitemradio", { name: "Heading 3" })).toBeInTheDocument();
    expect(screen.getByRole("menuitemradio", { name: "Heading 4" })).toBeInTheDocument();
    expect(screen.getByRole("menuitemcheckbox", { name: "Numbered list" })).toBeInTheDocument();
    expect(screen.getByRole("menuitemcheckbox", { name: "Blockquote" })).toBeInTheDocument();
    expect(screen.getByRole("menuitemcheckbox", { name: "Code block" })).toBeInTheDocument();
    expect(screen.getByRole("menuitem", { name: "Horizontal rule" })).toBeInTheDocument();
    expect(screen.getByRole("menuitem", { name: "Insert table" })).toBeInTheDocument();
    // Table mutations only appear while the cursor is inside a table.
    for (const name of ["Add row", "Delete row", "Add column", "Delete column", "Delete table"]) {
      expect(screen.queryByRole("menuitem", { name })).toBeNull();
    }
    expect(screen.getByRole("menuitem", { name: "Undo" })).toBeInTheDocument();
    expect(screen.getByRole("menuitem", { name: "Redo" })).toBeInTheDocument();

    // Triggering blockquote from overflow updates the doc.
    fireEvent.click(screen.getByRole("menuitemcheckbox", { name: "Blockquote" }));
    expect(textbox.querySelector("blockquote")).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();

    // Exercise table insert -> add row -> delete table from compact overflow.
    fireEvent.click(moreTrigger);
    fireEvent.click(screen.getByRole("menuitem", { name: "Insert table" }));
    expect(textbox.querySelectorAll("table tr")).toHaveLength(2);
    fireEvent.click(moreTrigger);
    for (const name of ["Add row", "Delete row", "Add column", "Delete column", "Delete table"]) {
      expect(screen.getByRole("menuitem", { name })).toBeInTheDocument();
    }
    fireEvent.click(screen.getByRole("menuitem", { name: "Add row" }));
    expect(textbox.querySelectorAll("table tr")).toHaveLength(3);
    fireEvent.click(moreTrigger);
    fireEvent.click(screen.getByRole("menuitem", { name: "Delete table" }));
    expect(textbox.querySelector("table")).toBeNull();
  });

  it("handles inline link bar validation, valid https/internal URLs, unlink, and Escape focus restore", async () => {
    const linkedDoc: RichDoc = {
      version: RICHTEXT_VERSION,
      type: "doc",
      content: [
        {
          type: "paragraph",
          content: [
            {
              type: "text",
              text: "Reference",
              marks: [{ type: "link", attrs: { href: "https://example.com/old" } }],
            },
          ],
        },
      ],
    };

    const onChange = vi.fn();
    const { container } = await renderWithI18n(
      <RichTextEditor
        value={linkedDoc}
        onChange={onChange}
        maxRunes={2000}
        ariaLabel="Link editor"
      />,
    );

    const textbox = await screen.findByRole("textbox", { name: "Link editor" });
    fireEvent.click(screen.getByRole("button", { name: "Add link" }));

    const urlInput = screen.getByLabelText("Link URL");
    const applyBtn = screen.getByRole("button", { name: "Apply" });
    expect(applyBtn).toHaveClass("btn-secondary");
    expect(applyBtn).not.toHaveClass("btn-primary");
    expect(urlInput).toHaveValue("https://example.com/old");

    // Block javascript: URL.
    fireEvent.change(urlInput, { target: { value: "javascript:alert(1)" } });
    expect(urlInput).toHaveAttribute("aria-invalid", "true");
    expect(screen.getByRole("alert")).toHaveTextContent(/valid http/i);
    expect(applyBtn).toBeDisabled();

    // Accept internal / path; IME Enter must not submit.
    fireEvent.change(urlInput, { target: { value: "/lexicon/kanji/kanji-42" } });
    expect(urlInput).not.toHaveAttribute("aria-invalid");
    expect(applyBtn).toBeEnabled();
    expect(await axe(container)).toHaveNoViolations();

    fireEvent.keyDown(urlInput, { key: "Enter", isComposing: true });
    fireEvent.keyDown(urlInput, { key: "Enter", keyCode: 229 });
    expect(screen.getByLabelText("Link URL")).toBeInTheDocument();

    fireEvent.keyDown(urlInput, { key: "Enter" });
    await waitFor(() => {
      expect(screen.queryByLabelText("Link URL")).toBeNull();
    });
    expect(textbox.querySelector("a")).toHaveAttribute("href", "/lexicon/kanji/kanji-42");

    // Reopen and remove link.
    fireEvent.click(screen.getByRole("button", { name: "Add link" }));
    const unlinkBtn = screen.getByRole("button", { name: "Remove link" });
    fireEvent.click(unlinkBtn);
    expect(textbox.querySelector("a")).toBeNull();

    // Reopen and close with Escape (must ignore IME isComposing & keyCode 229 and restore focus to editor).
    fireEvent.click(screen.getByRole("button", { name: "Add link" }));
    const reopenedInput = screen.getByLabelText("Link URL");
    fireEvent.keyDown(reopenedInput, { key: "Escape", isComposing: true });
    fireEvent.keyDown(reopenedInput, { key: "Escape", keyCode: 229 });
    expect(screen.getByLabelText("Link URL")).toBeInTheDocument();

    fireEvent.keyDown(reopenedInput, { key: "Escape" });
    expect(screen.queryByLabelText("Link URL")).toBeNull();
    await waitFor(() => {
      expect(document.activeElement).toBe(textbox);
    });
  });

  it("ignores Ctrl+Enter and Escape shortcuts during IME composition", async () => {
    const onCommit = vi.fn();
    const onCancel = vi.fn();
    await renderWithI18n(
      <RichTextEditor
        value={sampleDoc}
        onChange={vi.fn()}
        maxRunes={2000}
        onCommitShortcut={onCommit}
        onCancelShortcut={onCancel}
        ariaLabel="IME editor"
      />,
    );

    const textbox = await screen.findByRole("textbox", { name: "IME editor" });

    fireEvent.keyDown(textbox, { key: "Enter", ctrlKey: true, isComposing: true });
    fireEvent.keyDown(textbox, { key: "Enter", ctrlKey: true, keyCode: 229 });
    fireEvent.keyDown(textbox, { key: "Escape", isComposing: true });
    fireEvent.keyDown(textbox, { key: "Escape", keyCode: 229 });
    expect(onCommit).not.toHaveBeenCalled();
    expect(onCancel).not.toHaveBeenCalled();

    fireEvent.keyDown(textbox, { key: "Enter", ctrlKey: true });
    fireEvent.keyDown(textbox, { key: "Escape" });
    expect(onCommit).toHaveBeenCalledTimes(1);
    expect(onCancel).toHaveBeenCalledTimes(1);
  });

  it("integrates with FormField aria wiring, displays over-limit counter, handles clear action, and passes axe", async () => {
    const onClear = vi.fn();
    const { container } = await renderWithI18n(
      <FormField id="note-field" hint="Supports basic formatting." error="Too long.">
        <FormField.Label>Mnemonic</FormField.Label>
        <RichTextEditor
          value={sampleDoc}
          onChange={vi.fn()}
          maxRunes={5}
          clearLabel="Reset note"
          onClear={onClear}
        />
        <FormField.Hint />
        <FormField.Error />
      </FormField>,
    );

    const textbox = await screen.findByRole("textbox", { name: "Mnemonic" });
    expect(textbox).toHaveAttribute("id", "note-field");
    expect(textbox).toHaveAttribute("aria-invalid", "true");
    expect(textbox).toHaveAttribute("aria-describedby", "note-field-hint note-field-error");
    expect(container.querySelector(".rte-frame")).toHaveAttribute("data-invalid", "true");

    expect(screen.getByText("11 / 5 (over limit)")).toHaveAttribute("data-state", "over");

    const clearBtn = screen.getByRole("button", { name: "Reset note" });
    fireEvent.click(clearBtn);
    expect(onClear).toHaveBeenCalledTimes(1);
    expect(textbox.textContent?.trim()).toBe("");

    expect(await axe(container)).toHaveNoViolations();
  });

  it("closes a pointer-opened toolbar menu on Escape before cancelling the host edit", async () => {
    const onCancel = vi.fn();
    await renderWithI18n(
      <RichTextEditor
        value={sampleDoc}
        onChange={vi.fn()}
        variant="compact"
        maxRunes={2000}
        onCancelShortcut={onCancel}
        ariaLabel="Menu escape"
      />,
    );
    const textbox = await screen.findByRole("textbox", { name: "Menu escape" });
    const moreTrigger = screen.getByRole("button", { name: "More formatting" });

    fireEvent.click(moreTrigger);
    expect(moreTrigger).toHaveAttribute("aria-expanded", "true");
    expect(screen.getByRole("menu", { name: "More formatting" })).toBeInTheDocument();

    fireEvent.keyDown(textbox, { key: "Escape" });
    expect(onCancel).not.toHaveBeenCalled();
    await waitFor(() => {
      expect(moreTrigger).toHaveAttribute("aria-expanded", "false");
    });
    expect(screen.queryByRole("menu")).toBeNull();
    expect(screen.getByRole("textbox", { name: "Menu escape" })).toBeInTheDocument();

    fireEvent.keyDown(textbox, { key: "Escape" });
    expect(onCancel).toHaveBeenCalledTimes(1);
  });

  it("forwards Escape to an enclosing dialog when no onCancelShortcut is provided", async () => {
    const onDialogKeyDown = vi.fn();
    await renderWithI18n(
      <dialog open onKeyDown={onDialogKeyDown}>
        <RichTextEditor
          value={sampleDoc}
          onChange={vi.fn()}
          variant="full"
          maxRunes={2000}
          ariaLabel="Dialog editor"
        />
      </dialog>,
    );
    const textbox = await screen.findByRole("textbox", { name: "Dialog editor" });
    fireEvent.keyDown(textbox, { key: "Escape" });
    await waitFor(() => {
      expect(onDialogKeyDown).toHaveBeenCalledWith(
        expect.objectContaining({
          key: "Escape",
          defaultPrevented: false,
        }),
      );
    });
  });

  it("emits WYSIWYG classes for tables, code blocks, dividers, and links without inline styles", async () => {
    const richDoc: RichDoc = {
      version: RICHTEXT_VERSION,
      type: "doc",
      content: [
        {
          type: "paragraph",
          content: [
            {
              type: "text",
              text: "Ext",
              marks: [{ type: "link", attrs: { href: "https://example.com/a" } }],
            },
            {
              type: "text",
              text: "Int",
              marks: [{ type: "link", attrs: { href: "/lexicon/kanji/k1" } }],
            },
          ],
        },
        { type: "codeBlock", content: [{ type: "text", text: "const x = 1;" }] },
        { type: "horizontalRule" },
        {
          type: "table",
          content: [
            {
              type: "tableRow",
              content: [
                {
                  type: "tableHeader",
                  content: [{ type: "paragraph", content: [{ type: "text", text: "H" }] }],
                },
              ],
            },
            {
              type: "tableRow",
              content: [
                {
                  type: "tableCell",
                  content: [{ type: "paragraph", content: [{ type: "text", text: "C" }] }],
                },
              ],
            },
          ],
        },
      ],
    };
    const { container } = await renderWithI18n(
      <RichTextEditor value={richDoc} onChange={vi.fn()} maxRunes={2000} ariaLabel="Parity" />,
    );
    const textbox = await screen.findByRole("textbox", { name: "Parity" });
    expect(textbox).toHaveClass("rich-text");
    expect(textbox.querySelector("table")).toHaveClass("rich-text-table");
    expect(textbox.querySelector("pre")).toHaveClass("rich-text-code-block");
    expect(textbox.querySelector("hr")).toHaveClass("rich-text-divider");
    const [external, internal] = Array.from(textbox.querySelectorAll("a"));
    expect(external).toHaveClass("rich-text-link");
    expect(external).toHaveAttribute("href", "https://example.com/a");
    expect(external).toHaveAttribute("rel", "noopener noreferrer");
    expect(internal).toHaveClass("rich-text-link");
    expect(internal).toHaveAttribute("href", "/lexicon/kanji/k1");
    expect(internal).not.toHaveAttribute("rel");
    expect(textbox.querySelector("th, td")).not.toHaveAttribute("colwidth");
    expect(container.querySelector("[style]")).toBeNull();
  });

  it("marks the full toolbar Table trigger pressed only while the cursor is in a table", async () => {
    await renderWithI18n(
      <RichTextEditor
        value={sampleDoc}
        onChange={vi.fn()}
        maxRunes={2000}
        ariaLabel="Table state"
      />,
    );
    await screen.findByRole("textbox", { name: "Table state" });
    const tableTrigger = screen.getByRole("button", { name: "Table" });
    expect(tableTrigger).toHaveAttribute("aria-pressed", "false");
    fireEvent.click(tableTrigger);
    expect(screen.queryByRole("menuitem", { name: "Delete table" })).toBeNull();
    fireEvent.click(screen.getByRole("menuitem", { name: "Insert table" }));
    await waitFor(() => {
      expect(screen.getByRole("button", { name: "Table" })).toHaveAttribute("aria-pressed", "true");
    });
  });

  it("hides Clear while empty and shows a short visible label with the field-specific name otherwise", async () => {
    const onClear = vi.fn();
    const { rerender } = await renderWithI18n(
      <RichTextEditor
        value={null}
        onChange={vi.fn()}
        maxRunes={2000}
        clearLabel="Clear meaning mnemonic"
        onClear={onClear}
        ariaLabel="Empty"
      />,
    );
    await screen.findByRole("textbox", { name: "Empty" });
    expect(screen.queryByRole("button", { name: /^clear/i })).toBeNull();
    rerender(
      <I18nextProvider i18n={await createI18nInstance({ lng: "en", plugins: [initReactI18next] })}>
        <RichTextEditor
          value={sampleDoc}
          onChange={vi.fn()}
          maxRunes={2000}
          clearLabel="Clear meaning mnemonic"
          onClear={onClear}
          ariaLabel="Empty"
        />
      </I18nextProvider>,
    );
    const clearBtn = await screen.findByRole("button", { name: "Clear meaning mnemonic" });
    expect(clearBtn).toHaveTextContent(/^Clear$/);
  });

  it("focuses the editor when pressing anywhere inside the writing surface", async () => {
    const { container } = await renderWithI18n(
      <RichTextEditor value={null} onChange={vi.fn()} maxRunes={2000} ariaLabel="Surface" />,
    );
    const textbox = await screen.findByRole("textbox", { name: "Surface" });
    const surface = container.querySelector<HTMLElement>(".rte-surface");
    expect(surface).toBeInTheDocument();
    expect(document.activeElement).not.toBe(textbox);
    fireEvent.mouseDown(surface as HTMLElement);
    await waitFor(() => {
      expect(document.activeElement).toBe(textbox);
    });
  });

  it.each(["full", "compact"] as const)(
    "applies, switches, toggles off, and removes termHighlight via Highlight menu in %s variant",
    async (variant) => {
      const onChange = vi.fn();
      const { container } = await renderWithI18n(
        <RichTextEditor
          value={sampleDoc}
          onChange={onChange}
          variant={variant}
          maxRunes={2000}
          ariaLabel="Highlight editor"
        />,
      );

      const textbox = await screen.findByRole("textbox", { name: "Highlight editor" });
      selectAllEditorText(textbox);

      // Apply Bold first so we can verify canonical mark ordering (bold before termHighlight).
      fireEvent.click(screen.getByRole("button", { name: "Bold" }));
      await waitFor(() => {
        expect(textbox.querySelector("strong")).toBeInTheDocument();
      });

      const getHighlightTrigger = () => screen.getByRole("button", { name: /^Highlight term/ });
      expect(getHighlightTrigger()).toHaveAttribute("aria-pressed", "false");

      // Open menu: Remove highlight should be disabled when inactive.
      fireEvent.click(getHighlightTrigger());
      expect(screen.getByRole("menu", { name: "Highlight term" })).toBeInTheDocument();
      expect(screen.getByRole("menuitem", { name: "Remove highlight" })).toBeDisabled();
      expect(await axe(container)).toHaveNoViolations();

      // Apply radical highlight.
      fireEvent.click(screen.getByRole("menuitemradio", { name: "Radical" }));
      await waitFor(() => {
        const mark = textbox.querySelector('mark.rich-text-highlight[data-term-kind="radical"]');
        expect(mark).toBeInTheDocument();
        expect(mark).not.toHaveAttribute("style");
      });
      expect(getHighlightTrigger()).toHaveAttribute("aria-pressed", "true");
      expect(onChange).toHaveBeenLastCalledWith({
        version: RICHTEXT_VERSION,
        type: "doc",
        content: [
          {
            type: "paragraph",
            content: [
              {
                type: "text",
                text: "Hello kanji",
                marks: [{ type: "bold" }, { type: "termHighlight", attrs: { kind: "radical" } }],
              },
            ],
          },
        ],
      });

      // Switch to kanji.
      fireEvent.click(getHighlightTrigger());
      expect(screen.getByRole("menuitemradio", { name: "Radical" })).toHaveAttribute(
        "aria-checked",
        "true",
      );
      expect(screen.getByRole("menuitem", { name: "Remove highlight" })).toBeEnabled();
      fireEvent.click(screen.getByRole("menuitemradio", { name: "Kanji" }));
      await waitFor(() => {
        expect(
          textbox.querySelector('mark.rich-text-highlight[data-term-kind="kanji"]'),
        ).toBeInTheDocument();
      });
      expect(onChange).toHaveBeenLastCalledWith({
        version: RICHTEXT_VERSION,
        type: "doc",
        content: [
          {
            type: "paragraph",
            content: [
              {
                type: "text",
                text: "Hello kanji",
                marks: [{ type: "bold" }, { type: "termHighlight", attrs: { kind: "kanji" } }],
              },
            ],
          },
        ],
      });

      // Toggle kanji off.
      fireEvent.click(getHighlightTrigger());
      expect(screen.getByRole("menuitemradio", { name: "Kanji" })).toHaveAttribute(
        "aria-checked",
        "true",
      );
      fireEvent.click(screen.getByRole("menuitemradio", { name: "Kanji" }));
      await waitFor(() => {
        expect(textbox.querySelector("mark")).toBeNull();
      });
      expect(getHighlightTrigger()).toHaveAttribute("aria-pressed", "false");

      // Apply vocab and remove via "Remove highlight".
      fireEvent.click(getHighlightTrigger());
      fireEvent.click(screen.getByRole("menuitemradio", { name: "Vocabulary" }));
      await waitFor(() => {
        expect(
          textbox.querySelector('mark.rich-text-highlight[data-term-kind="vocab"]'),
        ).toBeInTheDocument();
      });
      fireEvent.click(getHighlightTrigger());
      fireEvent.click(screen.getByRole("menuitem", { name: "Remove highlight" }));
      await waitFor(() => {
        expect(textbox.querySelector("mark")).toBeNull();
      });
      expect(getHighlightTrigger()).toHaveAttribute("aria-pressed", "false");
      expect(onChange).toHaveBeenLastCalledWith({
        version: RICHTEXT_VERSION,
        type: "doc",
        content: [
          {
            type: "paragraph",
            content: [
              {
                type: "text",
                text: "Hello kanji",
                marks: [{ type: "bold" }],
              },
            ],
          },
        ],
      });
      expect(container.querySelector("[style]")).toBeNull();
    },
  );

  it("closes an open Highlight menu on Escape before calling onCancelShortcut", async () => {
    const onCancel = vi.fn();
    await renderWithI18n(
      <RichTextEditor
        value={sampleDoc}
        onChange={vi.fn()}
        variant="full"
        maxRunes={2000}
        onCancelShortcut={onCancel}
        ariaLabel="Highlight escape"
      />,
    );

    const textbox = await screen.findByRole("textbox", { name: "Highlight escape" });
    const highlightTrigger = screen.getByRole("button", { name: "Highlight term" });

    fireEvent.click(highlightTrigger);
    expect(highlightTrigger).toHaveAttribute("aria-expanded", "true");
    expect(screen.getByRole("menu", { name: "Highlight term" })).toBeInTheDocument();

    fireEvent.keyDown(textbox, { key: "Escape" });
    expect(onCancel).not.toHaveBeenCalled();
    await waitFor(() => {
      expect(highlightTrigger).toHaveAttribute("aria-expanded", "false");
    });
    expect(screen.queryByRole("menu")).toBeNull();

    fireEvent.keyDown(textbox, { key: "Escape" });
    expect(onCancel).toHaveBeenCalledTimes(1);
  });

  it("preserves safe <ruby> tags in transformPastedHTML while stripping unsafe attributes", () => {
    const clean = transformPastedHTML(
      '<p><ruby style="color:red" onclick="evil()">学生<rp>(</rp><rt class="x">がくせい</rt><rp>)</rp></ruby></p>',
    );
    expect(clean).toContain("<ruby>");
    expect(clean).toContain("<rt>がくせい</rt>");
    expect(clean).toContain("<rp>(</rp>");
    expect(clean).not.toMatch(/style=|onclick=|class=/i);
  });

  it("inserts, edits, and removes ruby furigana via RubyBar with IME-safe Enter/Escape and passes axe", async () => {
    const onChange = vi.fn();
    const { container } = await renderWithI18n(
      <RichTextEditor
        value={null}
        onChange={onChange}
        variant="full"
        maxRunes={2000}
        ariaLabel="Ruby editor"
      />,
    );

    const textbox = await screen.findByRole("textbox", { name: "Ruby editor" });
    const rubyTrigger = screen.getByRole("button", { name: "Furigana" });
    fireEvent.click(rubyTrigger);

    const baseInput = screen.getByLabelText("Base text");
    const rtInput = screen.getByLabelText("Reading");
    const applyBtn = screen.getByRole("button", { name: "Apply" });
    expect(applyBtn).toBeDisabled();

    fireEvent.change(baseInput, { target: { value: "学生" } });
    expect(screen.getByRole("alert")).toHaveTextContent("Enter both base text and reading.");
    fireEvent.change(rtInput, { target: { value: "がくせい" } });
    expect(applyBtn).toBeEnabled();
    expect(await axe(container)).toHaveNoViolations();

    // IME Enter must not submit.
    fireEvent.keyDown(rtInput, { key: "Enter", isComposing: true });
    expect(screen.getByLabelText("Base text")).toBeInTheDocument();

    fireEvent.click(applyBtn);
    await waitFor(() => {
      expect(textbox.querySelector("ruby.rich-text-ruby")).toBeInTheDocument();
    });
    expect(textbox.querySelector("ruby rt")?.textContent).toBe("がくせい");
    expect(onChange).toHaveBeenLastCalledWith({
      version: RICHTEXT_VERSION,
      type: "doc",
      content: [
        {
          type: "paragraph",
          content: [{ type: "ruby", attrs: { base: "学生", rt: "がくせい" } }],
        },
      ],
    });
    expect(container.querySelector("[style]")).toBeNull();
  });

  it("preserves inline marks when wrapping selected text in ruby and removing it", async () => {
    const onChange = vi.fn();
    const markedDoc: RichDoc = {
      version: RICHTEXT_VERSION,
      type: "doc",
      content: [
        {
          type: "paragraph",
          content: [
            {
              type: "text",
              text: "学生",
              marks: [{ type: "bold" }, { type: "termHighlight", attrs: { kind: "vocab" } }],
            },
          ],
        },
      ],
    };

    const { container } = await renderWithI18n(
      <RichTextEditor
        value={markedDoc}
        onChange={onChange}
        variant="full"
        maxRunes={2000}
        ariaLabel="Marked ruby editor"
      />,
    );

    const textbox = await screen.findByRole("textbox", { name: "Marked ruby editor" });
    const selectParagraphContents = () => {
      textbox.focus();
      const paragraph = textbox.querySelector("p");
      expect(paragraph).toBeInTheDocument();
      const range = document.createRange();
      range.selectNodeContents(paragraph as HTMLElement);
      const selection = window.getSelection();
      selection?.removeAllRanges();
      selection?.addRange(range);
      fireEvent(document, new Event("selectionchange"));
    };
    selectParagraphContents();

    // Open Furigana bar with selected marked text, enter reading, apply.
    fireEvent.click(screen.getByRole("button", { name: "Furigana" }));
    expect(screen.getByLabelText("Base text")).toHaveValue("学生");
    fireEvent.change(screen.getByLabelText("Reading"), { target: { value: "がくせい" } });
    fireEvent.click(screen.getByRole("button", { name: "Apply" }));

    await waitFor(() => {
      expect(textbox.querySelector("ruby.rich-text-ruby")).toBeInTheDocument();
    });
    expect(onChange).toHaveBeenLastCalledWith({
      version: RICHTEXT_VERSION,
      type: "doc",
      content: [
        {
          type: "paragraph",
          content: [
            {
              type: "ruby",
              attrs: { base: "学生", rt: "がくせい" },
              marks: [{ type: "bold" }, { type: "termHighlight", attrs: { kind: "vocab" } }],
            },
          ],
        },
      ],
    });
    expect(container.querySelector("[style]")).toBeNull();

    // Verify removeRuby preserves marks on the restored text node when selected via NodeSelection.
    const headless = new Editor({
      extensions: createRichTextExtensions(),
      content: {
        type: "doc",
        content: [
          {
            type: "paragraph",
            content: [
              {
                type: "ruby",
                attrs: { base: "学生", rt: "がくせい" },
                marks: [{ type: "bold" }, { type: "termHighlight", attrs: { kind: "vocab" } }],
              },
            ],
          },
        ],
      },
    });
    try {
      headless.view.dispatch(
        headless.state.tr.setSelection(NodeSelection.create(headless.state.doc, 1)),
      );
      expect(headless.commands.removeRuby()).toBe(true);
      expect(headless.getJSON()).toEqual({
        type: "doc",
        content: [
          {
            type: "paragraph",
            content: [
              {
                type: "text",
                text: "学生",
                marks: [{ type: "bold" }, { type: "termHighlight", attrs: { kind: "vocab" } }],
              },
            ],
          },
        ],
      });
    } finally {
      headless.destroy();
    }
  });

  it("wraps, switches tone, edits/clears title, and removes callout blocks via toolbar menu and passes axe", async () => {
    const onChange = vi.fn();
    const { container } = await renderWithI18n(
      <RichTextEditor
        value={sampleDoc}
        onChange={onChange}
        variant="full"
        maxRunes={2000}
        ariaLabel="Callout editor"
      />,
    );

    const textbox = await screen.findByRole("textbox", { name: "Callout editor" });
    const getCalloutTrigger = () => screen.getByRole("button", { name: /^Callout/ });

    // Wrap paragraph in a Note callout.
    fireEvent.click(getCalloutTrigger());
    fireEvent.click(screen.getByRole("menuitemradio", { name: "Note" }));
    await waitFor(() => {
      expect(
        textbox.querySelector('aside.rich-text-callout[data-tone="note"]'),
      ).toBeInTheDocument();
    });
    // Verify ZERO inline style attributes WHILE the callout NodeView is mounted!
    expect(container.querySelector("[style]")).toBeNull();
    expect(getCalloutTrigger()).toHaveAttribute("aria-pressed", "true");
    expect(await axe(container)).toHaveNoViolations();

    // Switch tone to Tip.
    fireEvent.click(getCalloutTrigger());
    fireEvent.click(screen.getByRole("menuitemradio", { name: "Tip" }));
    await waitFor(() => {
      expect(textbox.querySelector('aside.rich-text-callout[data-tone="tip"]')).toBeInTheDocument();
    });

    // Edit title with IME-safe Enter guard.
    fireEvent.click(getCalloutTrigger());
    fireEvent.click(screen.getByRole("menuitem", { name: "Edit title…" }));
    const titleInput = screen.getByLabelText("Callout title");
    fireEvent.change(titleInput, { target: { value: "Study tip" } });
    fireEvent.keyDown(titleInput, { key: "Enter", isComposing: true });
    expect(screen.getByLabelText("Callout title")).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Apply" }));
    await waitFor(() => {
      expect(textbox.querySelector(".rich-text-callout-title")?.textContent).toBe("Study tip");
    });

    // Switching tone preserves existing title.
    fireEvent.click(getCalloutTrigger());
    fireEvent.click(screen.getByRole("menuitemradio", { name: "Warning" }));
    await waitFor(() => {
      expect(
        textbox.querySelector('aside.rich-text-callout[data-tone="warning"]'),
      ).toBeInTheDocument();
    });
    expect(textbox.querySelector(".rich-text-callout-title")?.textContent).toBe("Study tip");

    expect(onChange).toHaveBeenLastCalledWith({
      version: RICHTEXT_VERSION,
      type: "doc",
      content: [
        {
          type: "callout",
          attrs: { tone: "warning", title: "Study tip" },
          content: [{ type: "paragraph", content: [{ type: "text", text: "Hello kanji" }] }],
        },
      ],
    });

    // Clear title omits title cleanly.
    fireEvent.click(getCalloutTrigger());
    fireEvent.click(screen.getByRole("menuitem", { name: "Edit title…" }));
    fireEvent.click(screen.getByRole("button", { name: "Clear title" }));
    await waitFor(() => {
      expect(textbox.querySelector(".rich-text-callout-title")?.textContent).toBe("Warning");
    });

    // Toggle off active tone removes callout.
    fireEvent.click(getCalloutTrigger());
    fireEvent.click(screen.getByRole("menuitemradio", { name: "Warning" }));
    await waitFor(() => {
      expect(textbox.querySelector("aside.rich-text-callout")).toBeNull();
    });
    expect(container.querySelector("[style]")).toBeNull();
  });

  it("unwraps multi-block callout containing ruby, bulletList, and codeBlock without breaking lists", async () => {
    const onChange = vi.fn();
    const multiBlockDoc: RichDoc = {
      version: RICHTEXT_VERSION,
      type: "doc",
      content: [
        {
          type: "callout",
          attrs: { tone: "note", title: "Combo" },
          content: [
            {
              type: "paragraph",
              content: [{ type: "ruby", attrs: { base: "海", rt: "うみ" } }],
            },
            {
              type: "bulletList",
              content: [
                {
                  type: "listItem",
                  content: [{ type: "paragraph", content: [{ type: "text", text: "Item 1" }] }],
                },
              ],
            },
            {
              type: "codeBlock",
              content: [{ type: "text", text: "x = 1" }],
            },
          ],
        },
      ],
    };

    const { container } = await renderWithI18n(
      <RichTextEditor
        value={multiBlockDoc}
        onChange={onChange}
        variant="full"
        maxRunes={2000}
        ariaLabel="Multi-block callout"
      />,
    );

    const textbox = await screen.findByRole("textbox", { name: "Multi-block callout" });
    expect(textbox.querySelector("aside.rich-text-callout")).toBeInTheDocument();
    expect(container.querySelector("[style]")).toBeNull();

    // Remove callout unwraps ALL 3 inner blocks intact (list preserved, no split callout).
    fireEvent.click(screen.getByRole("button", { name: /^Callout/ }));
    fireEvent.click(screen.getByRole("menuitem", { name: "Remove callout" }));
    await waitFor(() => {
      expect(textbox.querySelector("aside.rich-text-callout")).toBeNull();
    });
    expect(textbox.querySelector("ruby rt")?.textContent).toBe("うみ");
    expect(textbox.querySelector("ul li")?.textContent).toBe("Item 1");
    expect(textbox.querySelector("pre code")?.textContent).toBe("x = 1");
  });

  it("caps oversized pasted HTML and nested depth in transformPastedHTML", () => {
    const huge = `<p>${"a".repeat(260 * 1024)}</p>`;
    expect(transformPastedHTML(huge)).toBe("");

    const deep = `${"<div>".repeat(45)}<span>deep</span>${"</div>".repeat(45)}`;
    const cleaned = transformPastedHTML(deep);
    expect(cleaned).not.toContain("deep");
  });

  it("exposes grouped Callout items inside the compact overflow menu", async () => {
    await renderWithI18n(
      <RichTextEditor
        value={sampleDoc}
        onChange={vi.fn()}
        variant="compact"
        maxRunes={2000}
        ariaLabel="Compact callout editor"
      />,
    );

    await screen.findByRole("textbox", { name: "Compact callout editor" });
    fireEvent.click(screen.getByRole("button", { name: "More formatting" }));
    expect(screen.getByRole("group", { name: "Heading" })).toBeInTheDocument();
    expect(screen.getByRole("group", { name: "Callout" })).toBeInTheDocument();
    expect(screen.getByRole("menuitemradio", { name: "Tip" })).toBeInTheDocument();
  });

  it("preserves safe callout attrs in transformPastedHTML while stripping invalid tones and styles", () => {
    const clean = transformPastedHTML(
      '<aside data-callout-tone="warning" data-callout-title="Watch out" style="color:red"><p>Text</p></aside><div data-callout-tone="evil" data-callout-title="Bad"><p>X</p></div>',
    );
    expect(clean).toContain('data-callout-tone="warning"');
    expect(clean).toContain('data-callout-title="Watch out"');
    expect(clean).not.toContain("style=");
    expect(clean).not.toContain("evil");
  });
});
