import { describe, expect, it } from "vitest";
import { convertKanaInput, finalizeKanaInput } from "./index.js";

describe("convertKanaInput", () => {
  it("converts lowercase romaji to Hiragana in auto mode", () => {
    expect(convertKanaInput("taberu", 6)).toEqual({ value: "たべる", caret: 3 });
    expect(convertKanaInput("shoku", 5)).toEqual({ value: "しょく", caret: 3 });
    expect(convertKanaInput("kitte", 5)).toEqual({ value: "きって", caret: 3 });
    expect(convertKanaInput("kanji", 5)).toEqual({ value: "かんじ", caret: 3 });
    expect(convertKanaInput("nn", 2)).toEqual({ value: "ん", caret: 1 });
    expect(convertKanaInput("n'", 2)).toEqual({ value: "ん", caret: 1 });
    expect(convertKanaInput("nihon", 5)).toEqual({ value: "にほn", caret: 3 });
  });

  it("converts UPPERCASE romaji to Katakana in auto mode", () => {
    expect(convertKanaInput("SHOKU", 5)).toEqual({ value: "ショク", caret: 3 });
    expect(convertKanaInput("KITTE", 5)).toEqual({ value: "キッテ", caret: 3 });
    expect(convertKanaInput("KO-HI-", 6)).toEqual({ value: "コーヒー", caret: 4 });
    expect(convertKanaInput("NN", 2)).toEqual({ value: "ン", caret: 1 });
    expect(convertKanaInput("NIHON", 5)).toEqual({ value: "ニホN", caret: 3 });
  });

  it("handles N'/n' and N space accurately across modes", () => {
    expect(convertKanaInput("N'", 2)).toEqual({ value: "ン", caret: 1 });
    expect(convertKanaInput("KAN'I", 5)).toEqual({ value: "カンイ", caret: 3 });
    expect(convertKanaInput("HON'YAKU", 8)).toEqual({ value: "ホンヤク", caret: 4 });
    expect(convertKanaInput("N ", 2)).toEqual({ value: "ン", caret: 1 });

    expect(convertKanaInput("n'", 2, { mode: "katakana" })).toEqual({ value: "ン", caret: 1 });
    expect(convertKanaInput("kan'i", 5, { mode: "katakana" })).toEqual({
      value: "カンイ",
      caret: 3,
    });
    expect(convertKanaInput("hon'yaku", 8, { mode: "katakana" })).toEqual({
      value: "ホンヤク",
      caret: 4,
    });
    expect(convertKanaInput("n ", 2, { mode: "katakana" })).toEqual({ value: "ン", caret: 1 });

    expect(convertKanaInput("N'", 2, { mode: "hiragana" })).toEqual({ value: "ん", caret: 1 });
    expect(convertKanaInput("KAN'I", 5, { mode: "hiragana" })).toEqual({
      value: "かんい",
      caret: 3,
    });
  });

  it("covers standard syllables, small kana, sokuon, standalone hyphen, and mixed-case syllables", () => {
    expect(convertKanaInput("naninuneno", 10)).toEqual({ value: "なにぬねの", caret: 5 });
    expect(convertKanaInput("nya", 3)).toEqual({ value: "にゃ", caret: 2 });
    expect(convertKanaInput("npa", 3)).toEqual({ value: "んぱ", caret: 2 });
    expect(convertKanaInput("bba", 3)).toEqual({ value: "っば", caret: 2 });
    expect(convertKanaInput("ltsu", 4)).toEqual({ value: "っ", caret: 1 });
    expect(convertKanaInput("xtsu", 4)).toEqual({ value: "っ", caret: 1 });
    expect(convertKanaInput("xa", 2)).toEqual({ value: "ぁ", caret: 1 });
    expect(convertKanaInput("la", 2)).toEqual({ value: "ぁ", caret: 1 });
    expect(convertKanaInput("-", 1)).toEqual({ value: "ー", caret: 1 });
    expect(convertKanaInput("Ka", 2)).toEqual({ value: "か", caret: 1 });
    expect(convertKanaInput("Shoku", 5)).toEqual({ value: "しょく", caret: 3 });
  });

  it("supports mixed Hiragana and Katakana in a single string", () => {
    expect(convertKanaInput("SHOKU.beru", 10)).toEqual({ value: "ショク.べる", caret: 6 });
    expect(convertKanaInput("taberuKATA", 10)).toEqual({ value: "たべるカタ", caret: 5 });
  });

  it("forces target script in hiragana and katakana modes", () => {
    expect(convertKanaInput("SHOKU", 5, { mode: "hiragana" })).toEqual({
      value: "しょく",
      caret: 3,
    });
    expect(convertKanaInput("taberu", 6, { mode: "katakana" })).toEqual({
      value: "タベル",
      caret: 3,
    });
    expect(convertKanaInput("KO-HI-", 6, { mode: "hiragana" })).toEqual({
      value: "こーひー",
      caret: 4,
    });
  });

  it("preserves ASCII dot by default and converts hyphen to long vowel mark", () => {
    expect(convertKanaInput("ta.beru", 7)).toEqual({ value: "た.べる", caret: 4 });
    expect(convertKanaInput("nihon.go", 8)).toEqual({ value: "にほん.ご", caret: 5 });
    expect(convertKanaInput("NIHON.GO", 8)).toEqual({ value: "ニホン.ゴ", caret: 5 });
    expect(convertKanaInput("n.", 2, { mode: "katakana" })).toEqual({ value: "ン.", caret: 2 });
    expect(convertKanaInput("N.", 2, { mode: "hiragana" })).toEqual({ value: "ん.", caret: 2 });
    expect(convertKanaInput("ta.beru", 7, { preserveDot: false })).toEqual({
      value: "た。べる",
      caret: 4,
    });
  });

  it("splits at caret to preserve mid-string edits and guards non-finite caret values", () => {
    expect(convertKanaInput("たkaべる", 3)).toEqual({ value: "たかべる", caret: 2 });
    expect(convertKanaInput("たnべる", 2)).toEqual({ value: "たnべる", caret: 2 });
    expect(convertKanaInput("たべru", -5)).toEqual({ value: "たべru", caret: 0 });
    expect(convertKanaInput("ta", 99)).toEqual({ value: "た", caret: 1 });
    expect(convertKanaInput("ta", Number.NaN)).toEqual({ value: "た", caret: 1 });
    expect(convertKanaInput("ta", Number.POSITIVE_INFINITY)).toEqual({ value: "た", caret: 1 });
  });

  it("passes existing kana and kanji through untouched", () => {
    expect(convertKanaInput("食べる", 3)).toEqual({ value: "食べる", caret: 3 });
    expect(convertKanaInput("た.べます", 5)).toEqual({ value: "た.べます", caret: 5 });
    expect(convertKanaInput("ショク", 3, { mode: "hiragana" })).toEqual({
      value: "ショク",
      caret: 3,
    });
    expect(convertKanaInput("たべる", 3, { mode: "katakana" })).toEqual({
      value: "たべる",
      caret: 3,
    });
  });

  it("chunks very long ASCII pastes without overflowing the call stack", () => {
    const longInput = "ka".repeat(6000);
    const result = convertKanaInput(longInput, longInput.length);
    expect(result.value).toBe("か".repeat(6000));
    expect(result.caret).toBe(6000);
  });
});

describe("finalizeKanaInput", () => {
  it("flushes trailing n and N across all modes", () => {
    expect(finalizeKanaInput("nihon")).toBe("にほん");
    expect(finalizeKanaInput("NIHON")).toBe("ニホン");
    expect(finalizeKanaInput("にほんn")).toBe("にほんん");
    expect(finalizeKanaInput("にほN")).toBe("にほン");

    expect(finalizeKanaInput("NIHON", { mode: "hiragana" })).toBe("にほん");
    expect(finalizeKanaInput("ショクN", { mode: "hiragana" })).toBe("ショクん");

    expect(finalizeKanaInput("nihon", { mode: "katakana" })).toBe("ニホン");
    expect(finalizeKanaInput("たべn", { mode: "katakana" })).toBe("たべン");
  });

  it("finalizes N'/n' accurately in katakana and auto modes", () => {
    expect(finalizeKanaInput("N'", { mode: "katakana" })).toBe("ン");
    expect(finalizeKanaInput("KAN'I", { mode: "katakana" })).toBe("カンイ");
    expect(finalizeKanaInput("HON'YAKU", { mode: "katakana" })).toBe("ホンヤク");
    expect(finalizeKanaInput("hon'yaku", { mode: "katakana" })).toBe("ホンヤク");
    expect(finalizeKanaInput("KAN'I", { mode: "auto" })).toBe("カンイ");
    expect(finalizeKanaInput("KAN'I", { mode: "hiragana" })).toBe("かんい");
  });

  it("flushes n/N before dot while keeping literal dot when preserveDot is true", () => {
    expect(finalizeKanaInput("nihon.go")).toBe("にほん.ご");
    expect(finalizeKanaInput("on.yomi")).toBe("おん.よみ");
    expect(finalizeKanaInput("ON.YOMI", { mode: "katakana" })).toBe("オン.ヨミ");
    expect(finalizeKanaInput("nihon.go", { preserveDot: false })).toBe("にほん。ご");
  });

  it("chunks very long finalize inputs without overflowing the call stack", () => {
    const longInput = `${"a".repeat(11000)}n`;
    const result = finalizeKanaInput(longInput);
    expect(result).toBe(`${"あ".repeat(11000)}ん`);
  });

  it("returns empty string and existing kana/kanji unchanged", () => {
    expect(finalizeKanaInput("")).toBe("");
    expect(finalizeKanaInput("食べる")).toBe("食べる");
    expect(finalizeKanaInput("ショク")).toBe("ショク");
    expect(finalizeKanaInput("た.べます")).toBe("た.べます");
  });
});
