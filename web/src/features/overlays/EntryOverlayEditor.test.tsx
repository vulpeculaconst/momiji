import "@testing-library/jest-dom/vitest";
import type { KanjiMeaning, KanjiReading } from "@momiji/core/api";
import { createI18nInstance } from "@momiji/core/i18n";
import { createEmptyOverlayValue, type EntryOverlayValue } from "@momiji/core/overlays";
import { act, cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { createRef } from "react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, beforeAll, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import {
  EntryOverlayEditor,
  type EntryOverlayEditorHandle,
  type EntryOverlayEditorProps,
} from "./EntryOverlayEditor";
import { expectNoInjectedMarkup, OVERLAY_XSS, rtDoc as rt } from "./overlaysTestHarness";

function installTipTapDomPolyfills() {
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
  if (typeof document !== "undefined" && !("elementFromPoint" in document)) {
    Object.defineProperty(document, "elementFromPoint", {
      configurable: true,
      value: () => null,
    });
  }
}

const SAMPLE_READINGS: readonly KanjiReading[] = [
  { type: "on", reading: "ショク", okurigana: "", isPrimary: true, isJoyo: true, sortOrder: 0 },
  { type: "on", reading: "ジキ", okurigana: "", isPrimary: false, isJoyo: true, sortOrder: 1 },
  { type: "kun", reading: "た", okurigana: "べる", isPrimary: true, isJoyo: true, sortOrder: 0 },
  { type: "kun", reading: "く", okurigana: "う", isPrimary: false, isJoyo: true, sortOrder: 1 },
];

const SAMPLE_MEANINGS: readonly KanjiMeaning[] = [
  { text: "eat", isPrimary: true, sortOrder: 0 },
  { text: "food", isPrimary: true, sortOrder: 1 },
  { text: "meal", isPrimary: false, sortOrder: 2 },
];

const EMPTY_VALUE: EntryOverlayValue = createEmptyOverlayValue();

async function renderEditor(overrides: Partial<EntryOverlayEditorProps> = {}) {
  const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
  const onSave = vi.fn();
  const onCancel = vi.fn();

  const view = render(
    <I18nextProvider i18n={i18n}>
      <EntryOverlayEditor
        mode="collection"
        entryKind="kanji"
        canonicalReadings={SAMPLE_READINGS}
        canonicalMeanings={SAMPLE_MEANINGS}
        value={EMPTY_VALUE}
        onSave={onSave}
        onCancel={onCancel}
        {...overrides}
      />
    </I18nextProvider>,
  );

  return { i18n, onSave, onCancel, ...view };
}

describe("EntryOverlayEditor", () => {
  beforeAll(() => {
    installTipTapDomPolyfills();
  });

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("toggles canonical readings as frozen selected_only, adds dot-notation custom reading and custom meaning, expands mnemonics, and saves", async () => {
    const user = userEvent.setup();
    const { onSave } = await renderEditor();

    // Only ONE .btn-primary in the editor footer.
    expect(document.querySelectorAll(".btn-primary")).toHaveLength(1);

    // Without nanori readings, the "All" preset button is active and "4 taught" is shown.
    const readingsRegion = screen.getByRole("region", { name: "Readings" });
    expect(within(readingsRegion).queryByRole("button", { name: "Primary only" })).toBeNull();
    expect(within(readingsRegion).queryByRole("button", { name: "On & Kun" })).toBeNull();
    expect(within(readingsRegion).getByRole("button", { name: "All" })).toHaveAttribute(
      "aria-pressed",
      "true",
    );
    expect(within(readingsRegion).getByText("4 taught")).toBeInTheDocument();
    // No "Future dictionary updates" selection-mode radios.
    expect(within(readingsRegion).queryByRole("radio", { name: "Selected only" })).toBeNull();

    fireEvent.click(within(readingsRegion).getByRole("button", { name: "ジキ" }));
    fireEvent.click(within(readingsRegion).getByRole("button", { name: "く.う" }));
    expect(within(readingsRegion).getByRole("button", { name: "All" })).toHaveAttribute(
      "aria-pressed",
      "false",
    );
    expect(within(readingsRegion).getByText("2 taught")).toBeInTheDocument();

    // Open "+ Add custom reading", type た.べます, verify dot-notation live preview た.べます, and commit without redundant Kun tag.
    fireEvent.click(within(readingsRegion).getByRole("button", { name: "Add custom reading" }));
    const dotInput = within(readingsRegion).getByLabelText("Dot-notation reading");
    fireEvent.change(dotInput, { target: { value: "た.べます" } });
    expect(within(readingsRegion).getByText("た.べます")).toBeInTheDocument();
    fireEvent.click(within(readingsRegion).getByRole("button", { name: "Add reading" }));
    expect(within(readingsRegion).getByText("た.べます")).toBeInTheDocument();
    expect(within(readingsRegion).getByText("3 taught")).toBeInTheDocument();

    // Narrow canonical meanings & add custom meaning via symmetrical inline composer.
    const meaningsRegion = screen.getByRole("region", { name: "Meanings" });
    expect(within(meaningsRegion).queryByRole("radio", { name: "Selected only" })).toBeNull();
    fireEvent.click(within(meaningsRegion).getByRole("button", { name: "meal" }));
    fireEvent.click(within(meaningsRegion).getByRole("button", { name: "Add custom meaning" }));
    const meaningInput = within(meaningsRegion).getByLabelText("Custom meanings");
    fireEvent.change(meaningInput, { target: { value: "dine" } });
    fireEvent.click(within(meaningsRegion).getByRole("button", { name: "Add" }));
    expect(within(meaningsRegion).getByText("dine")).toBeInTheDocument();

    // Mnemonics & study note starts collapsed when empty; expand and fill.
    const mnemonicsRegion = screen.getByRole("region", { name: "Mnemonics & study note" });
    const mnemonicsDetails = mnemonicsRegion.querySelector("details") as HTMLDetailsElement;
    expect(mnemonicsDetails.open).toBe(false);
    fireEvent.click(within(mnemonicsRegion).getByText("Mnemonics & study note"));
    expect(mnemonicsDetails.open).toBe(true);

    const meaningEditor = await screen.findByRole("textbox", { name: "Meaning mnemonic" });
    await user.click(meaningEditor);
    await user.type(meaningEditor, "Good food under a roof");
    const readingEditor = await screen.findByRole("textbox", { name: "Reading mnemonic" });
    await user.click(readingEditor);
    await user.type(readingEditor, "Shoku like shock");
    const noteEditor = await screen.findByRole("textbox", { name: "Study note" });
    await user.click(noteEditor);
    await user.type(noteEditor, "Lesson 4 polite verb");

    fireEvent.click(screen.getByRole("button", { name: "Save" }));
    expect(onSave).toHaveBeenCalledTimes(1);
    expect(onSave).toHaveBeenCalledWith({
      readingSelectionMode: "selected_only",
      readingRules: [
        { type: "on", reading: "ショク", okurigana: "" },
        { type: "kun", reading: "た", okurigana: "べる" },
      ],
      customReadings: [
        { type: "kun", reading: "た", okurigana: "べます", isPrimary: true, sortOrder: 0 },
      ],
      meaningSelectionMode: "selected_only",
      meaningRules: [
        { locale: "en", meaningNorm: "eat" },
        { locale: "en", meaningNorm: "food" },
      ],
      synonyms: ["dine"],
      meaningMnemonic: rt("Good food under a roof"),
      readingMnemonic: rt("Shoku like shock"),
      note: rt("Lesson 4 polite verb"),
    });
  });

  it("converts romaji custom readings based on reading type, previews finalized n, and restores focus", async () => {
    const { container, onSave } = await renderEditor();
    const readingsRegion = screen.getByRole("region", { name: "Readings" });

    // Kun reading converts lowercase romaji to Hiragana and preserves dot notation.
    fireEvent.click(within(readingsRegion).getByRole("button", { name: "Add custom reading" }));
    const kunInput = within(readingsRegion).getByLabelText(
      "Dot-notation reading",
    ) as HTMLInputElement;
    fireEvent.change(kunInput, { target: { value: "ta.bemasu", selectionStart: 9 } });
    expect(kunInput.value).toBe("た.べます");
    expect(within(readingsRegion).getByText("た.べます")).toBeInTheDocument();
    expect((await axe(container)).violations).toHaveLength(0);
    fireEvent.click(within(readingsRegion).getByRole("button", { name: "Add reading" }));
    expect(
      within(readingsRegion).getByRole("button", { name: "Add custom reading" }),
    ).toHaveFocus();

    // On reading forces Katakana even for lowercase romaji (including n' -> ン).
    fireEvent.click(within(readingsRegion).getByRole("button", { name: "Add custom reading" }));
    fireEvent.click(within(readingsRegion).getByRole("radio", { name: "On'yomi" }));
    const onInput = within(readingsRegion).getByLabelText(
      "Dot-notation reading",
    ) as HTMLInputElement;
    fireEvent.change(onInput, { target: { value: "kan'i", selectionStart: 5 } });
    expect(onInput.value).toBe("カンイ");
    fireEvent.keyDown(onInput, { key: "Enter" });

    // Reopening resets type back to Kun'yomi; pending 'n' previews finalized ほん and commits on Enter.
    fireEvent.click(within(readingsRegion).getByRole("button", { name: "Add custom reading" }));
    expect(within(readingsRegion).getByRole("radio", { name: "Kun'yomi" })).toBeChecked();
    const nInput = within(readingsRegion).getByLabelText(
      "Dot-notation reading",
    ) as HTMLInputElement;
    fireEvent.change(nInput, { target: { value: "hon", selectionStart: 3 } });
    expect(nInput.value).toBe("ほn");
    expect(within(readingsRegion).getByText("ほん")).toBeInTheDocument();
    fireEvent.keyDown(nInput, { key: "Enter" });

    // Escape closes the composer and restores focus to the trigger button.
    fireEvent.click(within(readingsRegion).getByRole("button", { name: "Add custom reading" }));
    fireEvent.click(within(readingsRegion).getByRole("radio", { name: "On'yomi" }));
    const escInput = within(readingsRegion).getByLabelText("Dot-notation reading");
    fireEvent.keyDown(escInput, { key: "Escape" });
    expect(
      within(readingsRegion).getByRole("button", { name: "Add custom reading" }),
    ).toHaveFocus();

    // Confirm customType reset to Kun'yomi after Escape.
    fireEvent.click(within(readingsRegion).getByRole("button", { name: "Add custom reading" }));
    expect(within(readingsRegion).getByRole("radio", { name: "Kun'yomi" })).toBeChecked();
    fireEvent.click(within(readingsRegion).getByRole("button", { name: "Cancel" }));

    fireEvent.click(screen.getByRole("button", { name: "Save" }));
    expect(onSave).toHaveBeenCalledTimes(1);
    expect(onSave).toHaveBeenCalledWith(
      expect.objectContaining({
        customReadings: [
          { type: "kun", reading: "た", okurigana: "べます", isPrimary: true, sortOrder: 0 },
          { type: "on", reading: "カンイ", okurigana: "", isPrimary: true, sortOrder: 1 },
          { type: "kun", reading: "ほん", okurigana: "", isPrimary: true, sortOrder: 2 },
        ],
      }),
    );
  });

  it("validates custom reading composer errors, supports Escape cancel, and removes custom readings", async () => {
    const { onSave } = await renderEditor();
    const readingsRegion = screen.getByRole("region", { name: "Readings" });

    // Open composer, submit invalid dot syntax, then cancel with Escape.
    fireEvent.click(within(readingsRegion).getByRole("button", { name: "Add custom reading" }));
    const dotInput = within(readingsRegion).getByLabelText("Dot-notation reading");
    fireEvent.change(dotInput, { target: { value: "た..べます" } });
    fireEvent.keyDown(dotInput, { key: "Enter" });
    expect(
      within(readingsRegion).getByText(
        "Use at most one dot to separate reading stem and okurigana (e.g. た.べます).",
      ),
    ).toBeInTheDocument();

    fireEvent.keyDown(dotInput, { key: "Escape" });
    expect(within(readingsRegion).queryByLabelText("Dot-notation reading")).not.toBeInTheDocument();

    // Add valid reading via Enter, reject duplicate, then remove it.
    fireEvent.click(within(readingsRegion).getByRole("button", { name: "Add custom reading" }));
    const reopenedInput = within(readingsRegion).getByLabelText("Dot-notation reading");
    fireEvent.change(reopenedInput, { target: { value: "た.べます" } });
    fireEvent.keyDown(reopenedInput, { key: "Enter" });
    expect(within(readingsRegion).getByText("た.べます")).toBeInTheDocument();

    fireEvent.click(within(readingsRegion).getByRole("button", { name: "Add custom reading" }));
    const dupInput = within(readingsRegion).getByLabelText("Dot-notation reading");
    fireEvent.change(dupInput, { target: { value: "た.べます" } });
    fireEvent.keyDown(dupInput, { key: "Enter" });
    expect(
      within(readingsRegion).getByText("This custom reading is already added."),
    ).toBeInTheDocument();

    fireEvent.click(within(readingsRegion).getByRole("button", { name: "Cancel" }));
    fireEvent.click(
      within(readingsRegion).getByRole("button", { name: "Remove custom reading た.べます" }),
    );
    expect(within(readingsRegion).queryByText("た.べます")).not.toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "Save" }));
    expect(onSave).toHaveBeenCalledWith(expect.objectContaining({ customReadings: [] }));
  });

  it("supports meanings quick presets and locked meanings read-only view", async () => {
    const { i18n, onSave, rerender } = await renderEditor();
    const meaningsRegion = screen.getByRole("region", { name: "Meanings" });

    fireEvent.click(within(meaningsRegion).getByRole("button", { name: "Primary only" }));
    expect(within(meaningsRegion).getByRole("button", { name: "eat" })).toHaveAttribute(
      "aria-pressed",
      "true",
    );
    expect(within(meaningsRegion).getByRole("button", { name: "meal" })).toHaveAttribute(
      "aria-pressed",
      "false",
    );

    fireEvent.click(screen.getByRole("button", { name: "Save" }));
    expect(onSave).toHaveBeenCalledWith(
      expect.objectContaining({
        meaningSelectionMode: "selected_only",
        meaningRules: [
          { locale: "en", meaningNorm: "eat" },
          { locale: "en", meaningNorm: "food" },
        ],
      }),
    );

    // Re-render in locked personal mode for meanings and mnemonics without deck reference text.
    rerender(
      <I18nextProvider i18n={i18n}>
        <EntryOverlayEditor
          mode="personal"
          entryKind="kanji"
          canonicalReadings={SAMPLE_READINGS}
          canonicalMeanings={SAMPLE_MEANINGS}
          value={EMPTY_VALUE}
          resetKey="locked-case"
          deckReference={{
            lockedCategories: ["meanings", "mnemonics"],
            lockedByDeckTitle: "Core 2k",
            effectiveMeanings: ["nourish"],
          }}
          onSave={onSave}
        />
      </I18nextProvider>,
    );

    const lockedMeaningsRegion = screen.getByRole("region", { name: "Meanings" });
    expect(within(lockedMeaningsRegion).getByText("Locked by Core 2k")).toBeInTheDocument();
    expect(within(lockedMeaningsRegion).getByText("nourish")).toBeInTheDocument();
    expect(
      within(lockedMeaningsRegion).queryByRole("button", { name: "Add custom meaning" }),
    ).not.toBeInTheDocument();

    const lockedMnemonicsRegion = screen.getByRole("region", { name: "Mnemonics & study note" });
    expect(within(lockedMnemonicsRegion).getByText("Locked by Core 2k")).toBeInTheDocument();
    expect(within(lockedMnemonicsRegion).getByText("No overrides set.")).toBeInTheDocument();
  });

  it("renders locked categories read-only with deck attribution and deck reference in personal mode", async () => {
    const { onSave } = await renderEditor({
      mode: "personal",
      value: {
        ...EMPTY_VALUE,
        meaningMnemonic: rt("My personal mnemonic"),
      },
      deckReference: {
        lockedCategories: ["readings"],
        lockedByDeckTitle: "Genki I — Ch. 4",
        meaningMnemonic: rt("Deck meaning cue"),
        effectiveReadings: [
          { type: "kun", reading: "た", okurigana: "べます", isPrimary: true, sortOrder: 0 },
        ],
      },
    });

    const readingsRegion = screen.getByRole("region", { name: "Readings" });
    expect(within(readingsRegion).getByText("Locked by Genki I — Ch. 4")).toBeInTheDocument();
    expect(within(readingsRegion).getByText("た.べます")).toBeInTheDocument();
    // Read-only locked section must not render editable toggle buttons or add-reading controls.
    expect(
      within(readingsRegion).queryByRole("button", { name: "Add custom reading" }),
    ).not.toBeInTheDocument();

    // Deck reference block & Reset to deck action are shown in personal mode.
    expect(screen.getByText("From Genki I — Ch. 4")).toBeInTheDocument();
    expect(screen.getByText("Deck meaning cue")).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "Reset to deck" }));
    fireEvent.click(screen.getByRole("button", { name: "Save" }));
    expect(onSave).toHaveBeenCalledWith(
      expect.objectContaining({
        meaningMnemonic: null,
      }),
    );
  });

  it("supports hideFooter imperative submit/resetPersonal and resetKey draft syncing", async () => {
    const user = userEvent.setup();
    const editorRef = createRef<EntryOverlayEditorHandle>();
    const { i18n, onSave, rerender } = await renderEditor({
      ref: editorRef,
      mode: "personal",
      hideFooter: true,
      resetKey: "entry-1",
      value: { ...EMPTY_VALUE, note: rt("Initial note") },
    });

    expect(screen.queryByRole("button", { name: "Save" })).not.toBeInTheDocument();
    const noteField = await screen.findByRole("textbox", { name: "Study note" });
    await user.click(noteField);
    await user.type(noteField, "Dirty ");

    // Changing value prop without changing resetKey preserves dirty edits.
    rerender(
      <I18nextProvider i18n={i18n}>
        <EntryOverlayEditor
          ref={editorRef}
          mode="personal"
          entryKind="kanji"
          canonicalReadings={SAMPLE_READINGS}
          canonicalMeanings={SAMPLE_MEANINGS}
          hideFooter
          resetKey="entry-1"
          value={{ ...EMPTY_VALUE, note: rt("Updated prop value") }}
          onSave={onSave}
        />
      </I18nextProvider>,
    );
    expect(await screen.findByRole("textbox", { name: "Study note" })).toHaveTextContent(
      "Dirty Initial note",
    );

    // Changing resetKey resets draft to the new prop value.
    rerender(
      <I18nextProvider i18n={i18n}>
        <EntryOverlayEditor
          ref={editorRef}
          mode="personal"
          entryKind="kanji"
          canonicalReadings={SAMPLE_READINGS}
          canonicalMeanings={SAMPLE_MEANINGS}
          hideFooter
          resetKey="entry-2"
          value={{ ...EMPTY_VALUE, note: rt("Fresh entry") }}
          onSave={onSave}
        />
      </I18nextProvider>,
    );
    expect(await screen.findByRole("textbox", { name: "Study note" })).toHaveTextContent(
      "Fresh entry",
    );

    act(() => {
      editorRef.current?.resetPersonal();
    });
    act(() => {
      editorRef.current?.submit();
    });
    expect(onSave).toHaveBeenCalledWith(expect.objectContaining({ note: null }));
  });

  it("discloses nanori readings progressively, supports Select all / Clear, auto-opens when selected, and passes axe", async () => {
    const readingsWithNanori: readonly KanjiReading[] = [
      ...SAMPLE_READINGS,
      {
        type: "nanori",
        reading: "さき",
        okurigana: "",
        isPrimary: false,
        isJoyo: false,
        sortOrder: 0,
      },
      {
        type: "nanori",
        reading: "たべ",
        okurigana: "",
        isPrimary: false,
        isJoyo: false,
        sortOrder: 1,
      },
    ];

    const { container, i18n, onSave, rerender } = await renderEditor({
      canonicalReadings: readingsWithNanori,
      resetKey: "nanori-empty",
    });
    const readingsRegion = screen.getByRole("region", { name: "Readings" });
    const details = readingsRegion.querySelector(
      "details.entry-overlay-disclosure",
    ) as HTMLDetailsElement | null;
    expect(details).not.toBeNull();
    expect(details?.open).toBe(false);
    expect(within(readingsRegion).getByText("0/2")).toBeInTheDocument();
    expect(within(readingsRegion).getByRole("button", { name: "On & Kun" })).toHaveAttribute(
      "aria-pressed",
      "true",
    );
    expect(await axe(container)).toHaveNoViolations();

    // Expand nanori, use Select all / Clear, and confirm presets update.
    fireEvent.click(within(readingsRegion).getByText("Nanori (names)"));
    expect(details?.open).toBe(true);
    expect(
      within(readingsRegion).getByText("Name readings are excluded by default."),
    ).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();

    const nanoriPanel = details as HTMLElement;
    fireEvent.click(within(nanoriPanel).getByRole("button", { name: "Select all" }));
    expect(within(readingsRegion).getByText("2/2")).toHaveAttribute("data-active", "true");
    expect(within(readingsRegion).getByRole("button", { name: "さき" })).toHaveAttribute(
      "aria-pressed",
      "true",
    );
    expect(within(readingsRegion).getByRole("button", { name: "たべ" })).toHaveAttribute(
      "aria-pressed",
      "true",
    );
    fireEvent.click(screen.getByRole("button", { name: "Save" }));
    expect(onSave).toHaveBeenLastCalledWith(
      expect.objectContaining({
        readingSelectionMode: "selected_only",
        readingRules: expect.arrayContaining([
          { type: "nanori", reading: "さき", okurigana: "" },
          { type: "nanori", reading: "たべ", okurigana: "" },
        ]),
      }),
    );

    fireEvent.click(within(nanoriPanel).getByRole("button", { name: "Clear" }));
    expect(within(readingsRegion).getByText("0/2")).not.toHaveAttribute("data-active");
    expect(within(readingsRegion).getByRole("button", { name: "On & Kun" })).toHaveAttribute(
      "aria-pressed",
      "true",
    );

    // Changing resetKey to a value with an opted-in nanori auto-opens the disclosure.
    rerender(
      <I18nextProvider i18n={i18n}>
        <EntryOverlayEditor
          mode="collection"
          entryKind="kanji"
          canonicalReadings={readingsWithNanori}
          canonicalMeanings={SAMPLE_MEANINGS}
          resetKey="nanori-selected"
          value={{
            ...EMPTY_VALUE,
            readingRules: [{ type: "nanori", reading: "さき", okurigana: "" }],
          }}
          onSave={onSave}
        />
      </I18nextProvider>,
    );
    const updatedDetails = screen
      .getByRole("region", { name: "Readings" })
      .querySelector("details.entry-overlay-disclosure") as HTMLDetailsElement;
    expect(updatedDetails.open).toBe(true);
    expect(screen.getByText("1/2")).toHaveAttribute("data-active", "true");
  });

  it("omits readings and reading mnemonic for radical entries and displays string errors", async () => {
    await renderEditor({
      entryKind: "radical",
      canonicalReadings: [],
      canonicalMeanings: [],
      error: "Custom save error",
    });

    expect(screen.queryByRole("region", { name: "Readings" })).not.toBeInTheDocument();
    expect(screen.queryByRole("textbox", { name: "Reading mnemonic" })).not.toBeInTheDocument();
    expect(await screen.findByRole("textbox", { name: "Meaning mnemonic" })).toBeInTheDocument();
    expect(await screen.findByRole("textbox", { name: "Study note" })).toBeInTheDocument();
    expect(screen.getByRole("alert")).toHaveTextContent("Custom save error");
  });

  it("handles Enter and IME composition in custom meaning composer without implicit form submit", async () => {
    const user = userEvent.setup();
    const { onSave } = await renderEditor();
    const meaningsRegion = screen.getByRole("region", { name: "Meanings" });

    // Valid custom meaning committed with Enter adds chip, closes composer, restores focus, does not submit form.
    await user.click(within(meaningsRegion).getByRole("button", { name: "Add custom meaning" }));
    const meaningInput = within(meaningsRegion).getByRole("textbox", { name: "Custom meanings" });
    await user.type(meaningInput, "nourish{Enter}");

    expect(within(meaningsRegion).getByText("nourish")).toBeInTheDocument();
    expect(
      within(meaningsRegion).queryByRole("textbox", { name: "Custom meanings" }),
    ).not.toBeInTheDocument();
    expect(
      within(meaningsRegion).getByRole("button", { name: "Add custom meaning" }),
    ).toHaveFocus();
    expect(onSave).toHaveBeenCalledTimes(0);

    // Pressing Enter on duplicate input shows error and never submits the form.
    await user.click(within(meaningsRegion).getByRole("button", { name: "Add custom meaning" }));
    const dupInput = within(meaningsRegion).getByRole("textbox", { name: "Custom meanings" });
    await user.type(dupInput, "nourish{Enter}");
    expect(within(meaningsRegion).getByText("Already added.")).toBeInTheDocument();
    expect(onSave).toHaveBeenCalledTimes(0);

    // Pressing Enter on empty input closes composer without submitting the form.
    await user.clear(dupInput);
    await user.keyboard("{Enter}");
    expect(
      within(meaningsRegion).queryByRole("textbox", { name: "Custom meanings" }),
    ).not.toBeInTheDocument();
    expect(onSave).toHaveBeenCalledTimes(0);

    // IME composition Enter (isComposing / keyCode 229) never commits or submits the form.
    await user.click(within(meaningsRegion).getByRole("button", { name: "Add custom meaning" }));
    const imeInput = within(meaningsRegion).getByRole("textbox", { name: "Custom meanings" });
    await user.type(imeInput, "supper");
    fireEvent.keyDown(imeInput, { key: "Enter", isComposing: true });
    fireEvent.keyDown(imeInput, { key: "Enter", keyCode: 229 });
    expect(within(meaningsRegion).queryByText("supper")).not.toBeInTheDocument();
    expect(onSave).toHaveBeenCalledTimes(0);

    // Enter on the focused Save button still submits once with the added synonym.
    const saveButton = screen.getByRole("button", { name: "Save" });
    saveButton.focus();
    await user.keyboard("{Enter}");
    expect(onSave).toHaveBeenCalledTimes(1);
    expect(onSave).toHaveBeenCalledWith(expect.objectContaining({ synonyms: ["nourish"] }));
  });
});

describe("EntryOverlayEditor accessibility & security", () => {
  beforeAll(() => {
    installTipTapDomPolyfills();
  });

  afterEach(() => {
    cleanup();
  });

  const xssValue: EntryOverlayValue = {
    ...EMPTY_VALUE,
    note: rt(OVERLAY_XSS.note),
    meaningMnemonic: rt(OVERLAY_XSS.meaningMnemonic),
    readingMnemonic: rt(OVERLAY_XSS.readingMnemonic),
    synonyms: [OVERLAY_XSS.synonym, OVERLAY_XSS.styled],
  };

  it("passes axe and renders XSS payloads strictly as text in personal mode", async () => {
    const { container } = await renderEditor({
      mode: "personal",
      value: xssValue,
    });

    expect(await screen.findByRole("textbox", { name: "Study note" })).toHaveTextContent(
      OVERLAY_XSS.note,
    );
    expect(await screen.findByRole("textbox", { name: "Meaning mnemonic" })).toHaveTextContent(
      OVERLAY_XSS.meaningMnemonic,
    );
    expect(await screen.findByRole("textbox", { name: "Reading mnemonic" })).toHaveTextContent(
      OVERLAY_XSS.readingMnemonic,
    );
    expect(screen.getByText((text) => text.includes(OVERLAY_XSS.synonym))).toBeInTheDocument();
    expect(screen.getByText((text) => text.includes(OVERLAY_XSS.styled))).toBeInTheDocument();
    expectNoInjectedMarkup(container);
    expect(await axe(container)).toHaveNoViolations();
  });

  it("passes axe and renders XSS payloads strictly as text in collection mode", async () => {
    const { container } = await renderEditor({
      mode: "collection",
      value: xssValue,
    });

    expect(await screen.findByRole("textbox", { name: "Study note" })).toHaveTextContent(
      OVERLAY_XSS.note,
    );
    expect(await screen.findByRole("textbox", { name: "Meaning mnemonic" })).toHaveTextContent(
      OVERLAY_XSS.meaningMnemonic,
    );
    expect(await screen.findByRole("textbox", { name: "Reading mnemonic" })).toHaveTextContent(
      OVERLAY_XSS.readingMnemonic,
    );
    expect(screen.getByText((text) => text.includes(OVERLAY_XSS.synonym))).toBeInTheDocument();
    expectNoInjectedMarkup(container);
    expect(await axe(container)).toHaveNoViolations();
  });

  it("passes axe and renders XSS payloads strictly as text in locked state", async () => {
    const { container } = await renderEditor({
      mode: "personal",
      value: xssValue,
      deckReference: {
        lockedCategories: ["readings", "meanings", "mnemonics"],
        lockedByDeckTitle: OVERLAY_XSS.note,
      },
    });

    expect(screen.getAllByText(`Locked by ${OVERLAY_XSS.note}`).length).toBeGreaterThanOrEqual(1);
    expect(screen.queryByRole("textbox", { name: "Study note" })).not.toBeInTheDocument();
    expect(screen.queryByRole("textbox", { name: "Meaning mnemonic" })).not.toBeInTheDocument();
    expect(screen.queryByRole("textbox", { name: "Reading mnemonic" })).not.toBeInTheDocument();
    expect(screen.getByText((text) => text.includes(OVERLAY_XSS.synonym))).toBeInTheDocument();
    expectNoInjectedMarkup(container);
    expect(await axe(container)).toHaveNoViolations();
  });

  it("edits vocabulary readings in flat kana mode without on/kun/nanori selector and enables readingMnemonic", async () => {
    const user = userEvent.setup();
    const { onSave } = await renderEditor({
      entryKind: "vocab",
      canonicalReadings: [
        { type: "vocab", reading: "たべる", okurigana: "", isPrimary: true, sortOrder: 0 },
      ],
      canonicalMeanings: [{ text: "to eat", isPrimary: true, sortOrder: 0 }],
    });

    const readingsRegion = screen.getByRole("region", { name: "Readings" });
    expect(within(readingsRegion).queryByText("On'yomi")).toBeNull();
    expect(within(readingsRegion).queryByText("Kun'yomi")).toBeNull();
    expect(within(readingsRegion).getByRole("button", { name: "たべる" })).toBeInTheDocument();

    fireEvent.click(within(readingsRegion).getByRole("button", { name: "Add custom reading" }));
    // No reading type selector for vocab.
    expect(within(readingsRegion).queryByRole("radiogroup", { name: "Reading type" })).toBeNull();
    const kanaInput = within(readingsRegion).getByLabelText("Reading (kana)");

    // Reject dot notation.
    fireEvent.change(kanaInput, { target: { value: "た.べる" } });
    fireEvent.click(within(readingsRegion).getByRole("button", { name: "Add reading" }));
    expect(
      within(readingsRegion).getByText(
        "Enter a reading in hiragana or katakana (no dot notation).",
      ),
    ).toBeInTheDocument();

    // Accept middle-dot kana reading.
    fireEvent.change(kanaInput, { target: { value: "パー・ティ" } });
    fireEvent.click(within(readingsRegion).getByRole("button", { name: "Add reading" }));
    expect(within(readingsRegion).getByText("パー・ティ")).toBeInTheDocument();

    // Reading mnemonic field is present for vocab.
    const mnemonicsRegion = screen.getByRole("region", { name: "Mnemonics & study note" });
    fireEvent.click(within(mnemonicsRegion).getByText("Mnemonics & study note"));
    const readingEditor = await screen.findByRole("textbox", { name: "Reading mnemonic" });
    await user.click(readingEditor);
    await user.type(readingEditor, "Taberu mnemonic");

    fireEvent.click(screen.getByRole("button", { name: "Save" }));
    expect(onSave).toHaveBeenCalledWith(
      expect.objectContaining({
        customReadings: [
          { type: "vocab", reading: "パー・ティ", okurigana: "", isPrimary: true, sortOrder: 0 },
        ],
        readingMnemonic: rt("Taberu mnemonic"),
      }),
    );
  });

  it("prevents custom reading composer Enter, NumpadEnter, IME Enter, and Escape from submitting the editor form", async () => {
    const user = userEvent.setup();
    const { onSave } = await renderEditor();

    const readingsRegion = screen.getByRole("region", { name: "Readings" });

    // Standard Enter commits custom reading without submitting the form.
    await user.click(within(readingsRegion).getByRole("button", { name: "Add custom reading" }));
    const firstInput = within(readingsRegion).getByLabelText("Dot-notation reading");
    await user.type(firstInput, "た.べます");
    await user.keyboard("{Enter}");
    expect(within(readingsRegion).getByText("た.べます")).toBeInTheDocument();
    expect(onSave).not.toHaveBeenCalled();

    // NumpadEnter commits custom reading without submitting the form.
    await user.click(within(readingsRegion).getByRole("button", { name: "Add custom reading" }));
    await user.click(within(readingsRegion).getByRole("radio", { name: "On'yomi" }));
    const secondInput = within(readingsRegion).getByLabelText("Dot-notation reading");
    fireEvent.change(secondInput, { target: { value: "カイ" } });
    fireEvent.keyDown(secondInput, { key: "Enter", code: "NumpadEnter" });
    expect(within(readingsRegion).getByText("カイ")).toBeInTheDocument();
    expect(onSave).not.toHaveBeenCalled();

    // IME composing Enter neither commits nor submits the form.
    await user.click(within(readingsRegion).getByRole("button", { name: "Add custom reading" }));
    const thirdInput = within(readingsRegion).getByLabelText("Dot-notation reading");
    fireEvent.change(thirdInput, { target: { value: "み" } });
    fireEvent.keyDown(thirdInput, { key: "Enter", isComposing: true });
    expect(within(readingsRegion).getByLabelText("Dot-notation reading")).toBeInTheDocument();
    expect(onSave).not.toHaveBeenCalled();

    // Escape closes the composer without submitting the form.
    thirdInput.focus();
    await user.keyboard("{Escape}");
    expect(within(readingsRegion).queryByLabelText("Dot-notation reading")).not.toBeInTheDocument();
    expect(onSave).not.toHaveBeenCalled();
  });
});
