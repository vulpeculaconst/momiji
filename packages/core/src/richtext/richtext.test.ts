import { describe, expect, it } from "vitest";
import { createI18nInstance, resolveValidationIssueTranslation } from "../i18n/index.js";
import {
  areRichDocsEqual,
  countRichDocRunes,
  isEmptyRichDoc,
  isRichDocTermHighlightKind,
  isSafeRichTextUrl,
  normalizeRichDoc,
  plainTextToRichDoc,
  RICHTEXT_LIMITS,
  RICHTEXT_MARK_ORDER,
  RICHTEXT_VERSION,
  type RichDoc,
  type RichDocNode,
  richDocExcerpt,
  richDocToPlainText,
} from "./index.js";

function doc(...content: RichDocNode[]): RichDoc {
  return { version: RICHTEXT_VERSION, type: "doc", content };
}

function p(...content: RichDocNode[]): RichDocNode {
  return { type: "paragraph", content };
}

function t(text: string, marks?: RichDocNode["marks"]): RichDocNode {
  return marks ? { type: "text", text, marks } : { type: "text", text };
}

describe("richtext constants", () => {
  it("exposes locked RichDoc v1 version, limits, and mark order", () => {
    expect(RICHTEXT_VERSION).toBe(1);
    expect(RICHTEXT_LIMITS.description.maxRunes).toBe(2000);
    expect(RICHTEXT_LIMITS.description.maxBytes).toBe(32768);
    expect(RICHTEXT_LIMITS.mnemonic.maxRunes).toBe(4000);
    expect(RICHTEXT_LIMITS.mnemonic.maxBytes).toBe(65536);
    expect(RICHTEXT_LIMITS.note.maxRunes).toBe(8000);
    expect(RICHTEXT_LIMITS.note.maxBytes).toBe(131072);
    expect(RICHTEXT_LIMITS.maxDepth).toBe(16);
    expect(RICHTEXT_LIMITS.maxNodes).toBe(2000);
    expect(RICHTEXT_LIMITS.maxUrlLen).toBe(2048);
    expect(RICHTEXT_LIMITS.maxColSpan).toBe(10);
    expect(RICHTEXT_LIMITS.maxRowSpan).toBe(10);
    expect(RICHTEXT_LIMITS.maxOrderedListStart).toBe(9999);
    expect(RICHTEXT_LIMITS.maxCodeLanguageLen).toBe(32);
    expect(RICHTEXT_MARK_ORDER).toEqual([
      "bold",
      "italic",
      "strike",
      "code",
      "link",
      "termHighlight",
    ]);
  });
});

describe("isEmptyRichDoc", () => {
  it("treats null, undefined, empty, and whitespace-only docs as empty", () => {
    expect(isEmptyRichDoc(null)).toBe(true);
    expect(isEmptyRichDoc(undefined)).toBe(true);
    expect(isEmptyRichDoc(doc())).toBe(true);
    expect(isEmptyRichDoc(doc({ type: "paragraph" }))).toBe(true);
    expect(isEmptyRichDoc(doc(p(t("   \t\n\u00a0  "))))).toBe(true);
    expect(isEmptyRichDoc(doc(p({ type: "hardBreak" })))).toBe(true);
    expect(isEmptyRichDoc(doc({ type: "codeBlock", content: [t("   \n\t  ")] }))).toBe(true);
  });

  it("treats horizontalRule and non-whitespace text as non-empty", () => {
    expect(isEmptyRichDoc(doc({ type: "horizontalRule" }))).toBe(false);
    expect(isEmptyRichDoc(doc(p(t("海"))))).toBe(false);
    expect(isEmptyRichDoc(doc(p(t("  a  "))))).toBe(false);
    expect(isEmptyRichDoc(doc({ type: "blockquote", content: [p(t("Note"))] }))).toBe(false);
  });
});

describe("richDocToPlainText and countRichDocRunes", () => {
  it("extracts clean prose across all allowed block and inline nodes without mark or URL noise", () => {
    const sample = doc(
      { type: "heading", attrs: { level: 2 }, content: [t("Kanji "), t("海", [{ type: "bold" }])] },
      p(
        t("Read "),
        t("umi", [
          { type: "italic" },
          { type: "link", attrs: { href: "https://example.com/umi" } },
        ]),
        { type: "hardBreak" },
        t("See "),
        t("水", [{ type: "strike" }, { type: "code" }]),
      ),
      {
        type: "bulletList",
        content: [
          { type: "listItem", content: [p(t("Water radical"))] },
          { type: "listItem", content: [p(t("Every component"))] },
        ],
      },
      {
        type: "orderedList",
        attrs: { start: 2 },
        content: [{ type: "listItem", content: [p(t("Step two"))] }],
      },
      { type: "blockquote", content: [p(t("Remember the waves."))] },
      { type: "codeBlock", attrs: { language: "go" }, content: [t("fmt.Println(1)")] },
      { type: "horizontalRule" },
      {
        type: "table",
        content: [
          {
            type: "tableRow",
            content: [
              { type: "tableHeader", content: [p(t("On"))] },
              { type: "tableHeader", content: [p(t("Kun"))] },
            ],
          },
          {
            type: "tableRow",
            content: [
              { type: "tableCell", content: [p(t("カイ"))] },
              { type: "tableCell", content: [p(t("うみ"))] },
            ],
          },
        ],
      },
    );

    const plain = richDocToPlainText(sample);
    expect(plain).toBe(
      [
        "Kanji 海",
        "Read umi\nSee 水",
        "Water radical\n\nEvery component",
        "Step two",
        "Remember the waves.",
        "fmt.Println(1)",
        "On Kun\n\nカイ うみ",
      ].join("\n\n"),
    );
    expect(plain).not.toContain("https://example.com/umi");
    expect(plain).not.toContain("bold");
    expect(plain).not.toContain("paragraph");
    expect(countRichDocRunes(sample)).toBe(Array.from(plain).length);
  });

  it("omits termHighlight kind metadata when converting to plain text", () => {
    const sample = doc(
      p(
        t("氵", [{ type: "termHighlight", attrs: { kind: "radical" } }]),
        t(" and "),
        t("海", [{ type: "termHighlight", attrs: { kind: "kanji" } }]),
        t(" in "),
        t("海水", [{ type: "termHighlight", attrs: { kind: "vocab" } }]),
        t(" ("),
        t("うみ", [{ type: "termHighlight", attrs: { kind: "reading" } }]),
        t(")"),
      ),
    );
    const plain = richDocToPlainText(sample);
    expect(plain).toBe("氵 and 海 in 海水 (うみ)");
    expect(plain).not.toContain("radical");
    expect(plain).not.toContain("kanji");
    expect(plain).not.toContain("vocab");
    expect(plain).not.toContain("reading");
    expect(plain).not.toContain("termHighlight");
  });

  it("counts surrogate pairs (emoji and CJK Extension B) as single runes", () => {
    const sample = doc(p(t("𠀋🍁")));
    expect("𠀋🍁".length).toBe(4);
    expect(countRichDocRunes(sample)).toBe(2);
  });

  it("returns empty string and 0 runes for null/undefined/empty docs", () => {
    expect(richDocToPlainText(null)).toBe("");
    expect(richDocToPlainText(undefined)).toBe("");
    expect(countRichDocRunes(null)).toBe(0);
    expect(countRichDocRunes(doc())).toBe(0);
  });
});

describe("richDocExcerpt", () => {
  it("collapses whitespace and newlines and leaves short text untouched", () => {
    const sample = doc(p(t("First\n\nline"), { type: "hardBreak" }, t("  second   line  ")));
    expect(richDocExcerpt(sample)).toBe("First line second line");
  });

  it("truncates at word boundaries with ellipsis", () => {
    const sample = doc(p(t("Hello world from Momiji lexicon")));
    expect(richDocExcerpt(sample, 12)).toBe("Hello world…");
    expect(richDocExcerpt(sample, 10)).toBe("Hello…");
    expect(richDocExcerpt(sample, 1)).toBe("…");
    expect(richDocExcerpt(sample, 0)).toBe("");
  });

  it("never splits surrogate pairs when hard-truncating continuous text", () => {
    const sample = doc(p(t("𠀋🍁🌊𠀋🍁")));
    const excerpt = richDocExcerpt(sample, 4);
    expect(excerpt).toBe("𠀋🍁🌊…");
    expect(Array.from(excerpt)).toHaveLength(4);
  });

  it("truncates continuous Japanese text cleanly", () => {
    const sample = doc(p(t("日本語の長い文章です")));
    expect(richDocExcerpt(sample, 5)).toBe("日本語の…");
  });
});

describe("plainTextToRichDoc", () => {
  it("returns null for empty or whitespace-only strings", () => {
    expect(plainTextToRichDoc("")).toBeNull();
    expect(plainTextToRichDoc("  \r\n\t\n  ")).toBeNull();
  });

  it("normalizes CRLF/CR, replaces tabs, NFC-normalizes Japanese, trims, and splits whitespace-only blank lines", () => {
    const nfd = "か\u3099"; // が in NFD
    const input = `  First line\r\nSecond\tline\r   \r\nThird ${nfd}  `;
    const result = plainTextToRichDoc(input);
    expect(result).toEqual(
      doc(p(t("First line"), { type: "hardBreak" }, t("Second line")), p(t("Third が"))),
    );
  });
});

describe("isSafeRichTextUrl", () => {
  it("allows http, https, mailto, and single-slash relative URLs", () => {
    const allowed = [
      "http://example.com",
      "https://example.com/path?a=1&b=2#top",
      "https://example.com:8443/kanji",
      "https://[2001:db8::1]/path",
      "https://example.com/@curator",
      "https://日本語.jp/漢字",
      "mailto:hello@example.com",
      "mailto:hello@example.com?subject=Momiji",
      "/",
      "/lexicon/kanji/海",
      "/guides/intro#sec-2",
    ];
    for (const url of allowed) {
      expect(isSafeRichTextUrl(url), url).toBe(true);
    }
  });

  it("enforces the 2048-rune URL ceiling", () => {
    const prefix = "https://example.com/";
    const exact = `${prefix}${"a".repeat(2048 - prefix.length)}`;
    const tooLong = `${prefix}${"a".repeat(2049 - prefix.length)}`;
    expect(isSafeRichTextUrl(exact)).toBe(true);
    expect(isSafeRichTextUrl(tooLong)).toBe(false);
  });

  it("rejects dangerous schemes, protocol-relative, backslashes, whitespace, controls, and bidi", () => {
    const rejected = [
      "",
      "//evil.com",
      "/\\evil.com",
      "javascript:alert(1)",
      "JavaScript:alert(1)",
      "data:text/html,<script>alert(1)</script>",
      "vbscript:msgbox(1)",
      "file:///etc/passwd",
      "ftp://example.com/file",
      "example.com",
      "http://",
      "https://",
      "https:///foo",
      "https://user:pass@example.com",
      "https://trusted.com@evil.com",
      "https://example.com:abc",
      "https://example.com:99999",
      "https://:80",
      "mailto:",
      "mailto:?subject=hi",
      "mailto://evil.com",
      "mailto:#frag",
      "/foo%ZZ",
      "/foo%2",
      "https://[not-ipv6]",
      "https://evil.com%40good.com",
      "https://@example.com",
      "https://example.com:0",
      "https://example.com/\uFEFFfoo",
      " https://example.com",
      "https://example.com/a b",
      "https://example.com\n",
      "https://example.com/\u0000",
      "https://example.com/\u0007",
      "https://example.com/\u007f",
      "https://example.com/\u009f",
      "https://example.com/\u202e",
      "https://example.com/\u2066",
      "https://example.com/\u061c",
      "https://example.com\\evil",
    ];
    for (const url of rejected) {
      expect(isSafeRichTextUrl(url), JSON.stringify(url)).toBe(false);
    }
  });
});

describe("normalizeRichDoc strict version and heading level", () => {
  it("rejects non-v1 documents and drops headings without valid level 2..4", () => {
    expect(
      normalizeRichDoc({
        version: 2,
        type: "doc",
        content: [p(t("future"))],
      } as unknown as RichDoc),
    ).toBeNull();
    expect(
      normalizeRichDoc(doc({ type: "heading", attrs: { level: 1 }, content: [t("h1")] })),
    ).toBeNull();
    expect(normalizeRichDoc(doc({ type: "heading", content: [t("missing")] }))).toBeNull();
  });
});

describe("normalizeRichDoc and areRichDocsEqual", () => {
  it("normalizes NFC Japanese, sorts marks deterministically, strips disallowed attrs, and omits defaults", () => {
    const raw = {
      version: 1,
      type: "doc",
      content: [
        {
          type: "heading",
          attrs: { level: 2, class: "bad" },
          content: [
            { type: "text", text: "" },
            {
              type: "text",
              text: "か\u3099は\u309a",
              marks: [
                {
                  type: "link",
                  attrs: {
                    href: "/lexicon/kanji/か\u3099",
                    target: "_blank",
                    rel: "noopener",
                    style: "color:red",
                  },
                },
                { type: "code", attrs: { class: "bad" } },
                { type: "strike" },
                { type: "italic" },
                { type: "bold" },
                { type: "bold" },
                { type: "textStyle" },
              ],
            },
          ],
        },
        {
          type: "orderedList",
          attrs: { start: 1 },
          content: [{ type: "listItem", content: [p(t("one"))] }],
        },
        {
          type: "codeBlock",
          attrs: { language: "" },
          content: [t("const x = 1;", [{ type: "bold" }])],
        },
        {
          type: "codeBlock",
          attrs: { language: "ts", extra: true },
          content: [t("const y = 2;")],
        },
        {
          type: "table",
          content: [
            {
              type: "tableRow",
              content: [
                {
                  type: "tableCell",
                  attrs: { colspan: 1, rowspan: 1, colwidth: [120] },
                  content: [p(t("a"))],
                },
                {
                  type: "tableCell",
                  attrs: { colspan: 2, rowspan: 3, style: "width:50%" },
                  content: [p(t("b"))],
                },
              ],
            },
          ],
        },
        { type: "script", content: [p(t("drop me"))] },
        p(t("safe", [{ type: "link", attrs: { href: "javascript:alert(1)" } }])),
      ],
    } as unknown as RichDoc;

    expect(normalizeRichDoc(raw)).toEqual(
      doc(
        {
          type: "heading",
          attrs: { level: 2 },
          content: [
            t("がぱ", [
              { type: "bold" },
              { type: "italic" },
              { type: "strike" },
              { type: "code" },
              { type: "link", attrs: { href: "/lexicon/kanji/が" } },
            ]),
          ],
        },
        {
          type: "orderedList",
          content: [{ type: "listItem", content: [p(t("one"))] }],
        },
        {
          type: "codeBlock",
          content: [t("const x = 1;")],
        },
        {
          type: "codeBlock",
          attrs: { language: "ts" },
          content: [t("const y = 2;")],
        },
        {
          type: "table",
          content: [
            {
              type: "tableRow",
              content: [
                { type: "tableCell", content: [p(t("a"))] },
                { type: "tableCell", attrs: { colspan: 2, rowspan: 3 }, content: [p(t("b"))] },
              ],
            },
          ],
        },
        p(t("safe")),
      ),
    );
  });

  it("canonicalizes empty docs to null while preserving horizontalRule", () => {
    expect(normalizeRichDoc(doc(p(t("   "))))).toBeNull();
    expect(normalizeRichDoc(doc({ type: "horizontalRule" }))).toEqual(
      doc({ type: "horizontalRule" }),
    );
  });

  it("treats semantically identical docs as equal for dirty checks", () => {
    expect(areRichDocsEqual(null, undefined)).toBe(true);
    expect(areRichDocsEqual(null, doc(p(t("  "))))).toBe(true);
    expect(areRichDocsEqual(null, doc({ type: "horizontalRule" }))).toBe(false);

    const a = doc({
      type: "orderedList",
      attrs: { start: 1 },
      content: [
        {
          type: "listItem",
          content: [p(t("か\u3099", [{ type: "italic" }, { type: "bold" }]))],
        },
      ],
    });
    const b = {
      content: [
        {
          content: [
            {
              content: [
                {
                  content: [
                    {
                      marks: [{ type: "bold" }, { type: "italic" }],
                      text: "が",
                      type: "text",
                    },
                  ],
                  type: "paragraph",
                },
              ],
              type: "listItem",
            },
          ],
          type: "orderedList",
        },
      ],
      type: "doc",
      version: 1,
    } as unknown as RichDoc;

    expect(areRichDocsEqual(a, b)).toBe(true);
    expect(areRichDocsEqual(a, doc(p(t("ぎ"))))).toBe(false);
  });

  it("validates termHighlight kinds, preserves attrs.kind, strips extra attrs, drops invalid marks, and distinguishes kinds", () => {
    expect(isRichDocTermHighlightKind("radical")).toBe(true);
    expect(isRichDocTermHighlightKind("kanji")).toBe(true);
    expect(isRichDocTermHighlightKind("vocab")).toBe(true);
    expect(isRichDocTermHighlightKind("reading")).toBe(true);

    expect(isRichDocTermHighlightKind("script")).toBe(false);
    expect(isRichDocTermHighlightKind("Radical")).toBe(false);
    expect(isRichDocTermHighlightKind("")).toBe(false);
    expect(isRichDocTermHighlightKind(null)).toBe(false);
    expect(isRichDocTermHighlightKind(1)).toBe(false);

    const raw = doc(
      p(
        t("海", [
          { type: "termHighlight", attrs: { kind: "kanji", style: "color:red" } },
          { type: "bold" },
        ]),
        t("drop-bad", [
          { type: "termHighlight", attrs: { kind: "script" } },
          { type: "termHighlight" },
        ]),
      ),
    );

    expect(normalizeRichDoc(raw)).toEqual(
      doc(
        p(
          t("海", [{ type: "bold" }, { type: "termHighlight", attrs: { kind: "kanji" } }]),
          t("drop-bad"),
        ),
      ),
    );

    const asRadical = doc(p(t("水", [{ type: "termHighlight", attrs: { kind: "radical" } }])));
    const asKanji = doc(p(t("水", [{ type: "termHighlight", attrs: { kind: "kanji" } }])));
    expect(areRichDocsEqual(asRadical, asKanji)).toBe(false);
    expect(areRichDocsEqual(asRadical, asRadical)).toBe(true);
  });

  it("normalizes ruby attrs, allows non-code marks, strips code/invalid ruby, and extracts base(rt)", () => {
    const raw: RichDoc = {
      version: RICHTEXT_VERSION,
      type: "doc",
      content: [
        {
          type: "paragraph",
          content: [
            {
              type: "ruby",
              attrs: { base: " か\u3099 ", rt: " か\u3099く " },
              marks: [
                { type: "termHighlight", attrs: { kind: "kanji" } },
                { type: "code" },
                { type: "bold" },
              ],
            },
            {
              type: "ruby",
              attrs: { base: "漢", rt: "   " },
            },
            {
              type: "ruby",
              attrs: { base: "漢", rt: "か\u202eん" },
            },
            {
              type: "ruby",
              attrs: { base: "漢", rt: "あ".repeat(129) },
            },
          ],
        },
      ],
    };

    const normalized = normalizeRichDoc(raw);
    expect(normalized).toEqual({
      version: RICHTEXT_VERSION,
      type: "doc",
      content: [
        {
          type: "paragraph",
          content: [
            {
              type: "ruby",
              attrs: { base: "が", rt: "がく" },
              marks: [{ type: "bold" }, { type: "termHighlight", attrs: { kind: "kanji" } }],
            },
          ],
        },
      ],
    });
    expect(richDocToPlainText(normalized)).toBe("が(がく)");
    expect(countRichDocRunes(normalized)).toBe(5);
    expect(isEmptyRichDoc(normalized)).toBe(false);
  });

  it("normalizes callout tones, strips blank/invalid titles, filters disallowed children, and keeps title-only callouts non-empty", () => {
    const raw: RichDoc = {
      version: RICHTEXT_VERSION,
      type: "doc",
      content: [
        {
          type: "callout",
          attrs: { tone: "tip", title: "  Note\u0020title  " },
          content: [
            { type: "paragraph", content: [{ type: "text", text: "Body" }] },
            {
              type: "callout",
              attrs: { tone: "warning" },
              content: [{ type: "paragraph", content: [{ type: "text", text: "Nested" }] }],
            },
            {
              type: "blockquote",
              content: [{ type: "paragraph", content: [{ type: "text", text: "Quote" }] }],
            },
          ],
        },
        {
          type: "callout",
          attrs: { tone: "note", title: "Header only" },
          content: [{ type: "paragraph" }],
        },
        {
          type: "callout",
          attrs: { tone: "warning", title: "   " },
          content: [{ type: "paragraph", content: [{ type: "text", text: "Watch" }] }],
        },
        {
          type: "callout",
          attrs: { tone: "bogus" },
          content: [{ type: "paragraph", content: [{ type: "text", text: "Dropped" }] }],
        },
      ],
    };

    const normalized = normalizeRichDoc(raw);
    expect(normalized).toEqual({
      version: RICHTEXT_VERSION,
      type: "doc",
      content: [
        {
          type: "callout",
          attrs: { tone: "tip", title: "Note title" },
          content: [{ type: "paragraph", content: [{ type: "text", text: "Body" }] }],
        },
        {
          type: "callout",
          attrs: { tone: "note", title: "Header only" },
          content: [{ type: "paragraph" }],
        },
        {
          type: "callout",
          attrs: { tone: "warning" },
          content: [{ type: "paragraph", content: [{ type: "text", text: "Watch" }] }],
        },
      ],
    });
    expect(richDocToPlainText(normalized)).toBe("Note title\n\nBody\n\nHeader only\n\nWatch");
    expect(isEmptyRichDoc(normalized)).toBe(false);
    expect(
      isEmptyRichDoc({
        version: RICHTEXT_VERSION,
        type: "doc",
        content: [
          {
            type: "callout",
            attrs: { tone: "note", title: "Only Title" },
            content: [{ type: "paragraph" }],
          },
        ],
      }),
    ).toBe(false);
  });
});

describe("richtext i18n keys", () => {
  it("resolves all richtext.* error codes in en and de", async () => {
    const codes = [
      "richtext.invalid_json",
      "richtext.unsupported_version",
      "richtext.payload_too_large",
      "richtext.nesting_too_deep",
      "richtext.too_many_nodes",
      "richtext.too_long",
      "richtext.unsupported_node",
      "richtext.unsupported_mark",
      "richtext.invalid_attrs",
      "richtext.invalid_structure",
      "richtext.invalid_url",
      "richtext.control_char_disallowed",
    ] as const;

    const i18nEn = await createI18nInstance({ lng: "en" });
    const i18nDe = await createI18nInstance({ lng: "de" });

    for (const code of codes) {
      const lookup = resolveValidationIssueTranslation({
        field: "mnemonic",
        code,
        params: code === "richtext.too_long" ? { max: 4000 } : undefined,
      });
      const en = i18nEn.t(lookup.keys, lookup.params);
      const de = i18nDe.t(lookup.keys, lookup.params);
      expect(en, `en ${code}`).not.toBe("Invalid value.");
      expect(de, `de ${code}`).not.toBe("Ungültiger Wert.");
      if (code === "richtext.too_long") {
        expect(en).toContain("4000");
        expect(de).toContain("4000");
      }
    }
  });
});
