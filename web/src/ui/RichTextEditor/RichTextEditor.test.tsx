import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { RICHTEXT_VERSION, type RichDoc } from "@momiji/core/richtext";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import type { ReactNode } from "react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, beforeAll, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { FormField } from "../FormField/FormField";
import { isImeComposingProseMirror, transformPastedHTML } from "./extensions";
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
      '<a href="data:text/html,hi">BadData</a> ',
      '<a href="//evil.example/x">BadProto</a> ',
      '<a href="https://example.com/ok" rel="opener" class="lnk">GoodExt</a> ',
      '<a href="/lexicon/kanji/k1">GoodInt</a>',
      "</p>",
      "<script>alert(1)</script>",
      "<style>body{display:none}</style>",
      '<iframe src="https://evil.example"></iframe>',
      '<img src="x" onerror="alert(1)">',
      "<svg><script>alert(1)</script></svg>",
      '<object data="x"></object>',
      '<embed src="x">',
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
    expect(clean).not.toMatch(/javascript:/i);
    expect(clean).not.toMatch(/data:text/i);
    expect(clean).not.toMatch(/\/\/evil\.example/i);

    expect(clean).toContain("<strong>Keep</strong>");
    expect(clean).toContain("BadJS");
    expect(clean).toContain("BadData");
    expect(clean).toContain("BadProto");
    expect(clean).toContain('<a href="https://example.com/ok">GoodExt</a>');
    expect(clean).toContain('<a href="/lexicon/kanji/k1">GoodInt</a>');
    expect(clean).toContain('<ol start="3">');
    expect(clean).toContain('<th colspan="2">H</th>');
    expect(clean).not.toContain('rowspan="99"');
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
    const buttons = Array.from(toolbar.querySelectorAll<HTMLButtonElement>("button"));
    expect(buttons[0]).toHaveAttribute("tabindex", "0");
    expect(buttons[1]).toHaveAttribute("tabindex", "-1");

    buttons[0]?.focus();
    fireEvent.keyDown(toolbar, { key: "ArrowRight" });
    expect(document.activeElement).toBe(buttons[1]);
    expect(buttons[1]).toHaveAttribute("tabindex", "0");
    expect(buttons[0]).toHaveAttribute("tabindex", "-1");

    // IME composition must not move toolbar focus.
    fireEvent.keyDown(toolbar, { key: "ArrowRight", isComposing: true });
    expect(document.activeElement).toBe(buttons[1]);

    fireEvent.keyDown(toolbar, { key: "End" });
    expect(document.activeElement).toBe(buttons[buttons.length - 1]);

    fireEvent.keyDown(toolbar, { key: "Home" });
    expect(document.activeElement).toBe(buttons[0]);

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

    const moreTrigger = screen.getByRole("button", { name: "More formatting" });
    fireEvent.click(moreTrigger);

    // Every remaining action is available in the overflow menu.
    expect(screen.getByRole("menuitemradio", { name: "Heading 2" })).toBeInTheDocument();
    expect(screen.getByRole("menuitemradio", { name: "Heading 3" })).toBeInTheDocument();
    expect(screen.getByRole("menuitemradio", { name: "Heading 4" })).toBeInTheDocument();
    expect(screen.getByRole("menuitemcheckbox", { name: "Numbered list" })).toBeInTheDocument();
    expect(screen.getByRole("menuitemcheckbox", { name: "Blockquote" })).toBeInTheDocument();
    expect(screen.getByRole("menuitemcheckbox", { name: "Code block" })).toBeInTheDocument();
    expect(screen.getByRole("menuitem", { name: "Horizontal rule" })).toBeInTheDocument();
    expect(screen.getByRole("menuitem", { name: "Insert table" })).toBeInTheDocument();
    expect(screen.getByRole("menuitem", { name: "Undo" })).toBeInTheDocument();
    expect(screen.getByRole("menuitem", { name: "Redo" })).toBeInTheDocument();

    // Triggering blockquote from overflow updates the doc.
    fireEvent.click(screen.getByRole("menuitemcheckbox", { name: "Blockquote" }));
    expect(textbox.querySelector("blockquote")).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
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
    expect(urlInput).toHaveValue("https://example.com/old");

    // Block javascript: URL.
    fireEvent.change(urlInput, { target: { value: "javascript:alert(1)" } });
    expect(urlInput).toHaveAttribute("aria-invalid", "true");
    expect(screen.getByRole("alert")).toHaveTextContent(/valid http/i);
    expect(applyBtn).toBeDisabled();

    // Accept internal / path.
    fireEvent.change(urlInput, { target: { value: "/lexicon/kanji/kanji-42" } });
    expect(urlInput).not.toHaveAttribute("aria-invalid");
    expect(applyBtn).toBeEnabled();
    expect(await axe(container)).toHaveNoViolations();

    fireEvent.click(applyBtn);
    await waitFor(() => {
      expect(screen.queryByLabelText("Link URL")).toBeNull();
    });

    // Reopen and remove link.
    fireEvent.click(screen.getByRole("button", { name: "Add link" }));
    const unlinkBtn = screen.getByRole("button", { name: "Remove link" });
    fireEvent.click(unlinkBtn);
    expect(textbox.querySelector("a")).toBeNull();

    // Reopen and close with Escape (must restore focus to editor).
    fireEvent.click(screen.getByRole("button", { name: "Add link" }));
    const reopenedInput = screen.getByLabelText("Link URL");
    fireEvent.keyDown(reopenedInput, { key: "Escape", isComposing: true });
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

    expect(await axe(container)).toHaveNoViolations();
  });
});
