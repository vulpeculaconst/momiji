import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { toApiRichDoc } from "@momiji/core/overlays";
import { plainTextToRichDoc } from "@momiji/core/richtext";
import type { EntryInfoTabId } from "@momiji/core/srs";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { useState } from "react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter } from "react-router";
import { afterEach, describe, expect, it } from "vitest";
import { axe } from "vitest-axe";
import { type EntryInfoEntry, EntryInfoTabs } from "./EntryInfoTabs";

const radicalEntry: EntryInfoEntry = {
  entryKind: "radical",
  targetFacets: [{ cardType: "radical_naming", facetKey: "name" }],
  payload: {
    entryKind: "radical",
    character: "氵",
    slug: "water",
    japaneseName: "さんずい",
    strokeCount: 3,
    kangxiNumber: 85,
    positions: ["hen"],
    originKanji: { entryId: "kan_mizu", character: "水", primaryMeaning: "Water" },
    activeLocale: "en",
    resolvedMeaningLocale: "en",
    meanings: [
      { text: "Water", isPrimary: true, source: "base" },
      { text: "Three drops", isPrimary: false, source: "collection" },
    ],
    userSynonyms: [],
    meaningMnemonic: toApiRichDoc(plainTextToRichDoc("Three splashes of water on the left.")),
    meaningMnemonicLocale: "en",
    meaningMnemonicSource: "base",
    userMeaningMnemonic: null,
    deckNote: toApiRichDoc(plainTextToRichDoc("Very common in weather kanji.")),
  },
};

const kanjiEntry: EntryInfoEntry = {
  entryKind: "kanji",
  targetFacets: [{ cardType: "kanji_writing", facetKey: "writing" }],
  payload: {
    entryKind: "kanji",
    character: "日",
    strokeCount: 4,
    strokePaths: [
      "M 25 20 L 25 85",
      "M 25 20 L 80 20 L 80 85",
      "M 25 52 L 80 52",
      "M 25 85 L 80 85",
    ],
    components: [
      {
        componentId: "rad_sun",
        kind: "radical",
        character: "日",
        displayName: "Sun",
        position: "standalone",
        role: "semantic",
        sortOrder: 0,
      },
    ],
    activeLocale: "en",
    resolvedMeaningLocale: "en",
    meanings: [{ text: "Sun", isPrimary: true, source: "base" }],
    userSynonyms: [],
    readings: [
      {
        reading: "ニチ",
        okurigana: "",
        isPrimary: true,
        isJoyo: true,
        source: "base",
      },
    ],
    meaningMnemonic: toApiRichDoc(plainTextToRichDoc("A bright window to the sun.")),
    meaningMnemonicLocale: "en",
    meaningMnemonicSource: "base",
    userMeaningMnemonic: null,
    readingMnemonic: null,
    readingMnemonicLocale: "en",
    readingMnemonicSource: "base",
    userReadingMnemonic: null,
    deckNote: toApiRichDoc(plainTextToRichDoc("Keep strokes balanced.")),
    attachedVocab: [
      {
        entryId: "voc_nihon",
        displayForm: "日本",
        primaryReading: "にほん",
        primaryMeaning: "Japan",
        readings: [
          {
            kanjiEntryId: "kan_hi",
            kanjiCharacter: "日",
            charIndex: 0,
            readingKana: "に",
            readingType: "on",
            isIrregular: false,
            reusedFromKanji: true,
            source: "base",
          },
        ],
      },
    ],
  },
};

const vocabEntry: EntryInfoEntry = {
  entryKind: "vocab",
  targetFacets: [{ cardType: "vocab_reading", facetKey: "reading:vocab" }],
  payload: {
    entryKind: "vocab",
    displayForm: "日本",
    primaryReading: "にほん",
    furiganaSegments: [{ text: "日本", ruby: "にほん" }],
    usuallyKana: false,
    activeLocale: "en",
    resolvedMeaningLocale: "en",
    meanings: [{ text: "Japan", isPrimary: true, source: "base" }],
    userSynonyms: [],
    senses: [],
    readings: [
      {
        reading: "にほん",
        okurigana: "",
        isPrimary: true,
        isJoyo: true,
        source: "base",
      },
    ],
    kanji: [{ entryId: "kan_hi", character: "日", primaryMeaning: "Sun" }],
    kanjiReadingHints: [
      {
        kanjiEntryId: "kan_hi",
        kanjiCharacter: "日",
        charIndex: 0,
        readingKana: "に",
        readingType: "on",
        isIrregular: false,
        reusedFromKanji: true,
        source: "base",
      },
    ],
    meaningMnemonic: null,
    meaningMnemonicLocale: "en",
    meaningMnemonicSource: "base",
    userMeaningMnemonic: null,
    readingMnemonic: null,
    readingMnemonicLocale: "en",
    readingMnemonicSource: "base",
    userReadingMnemonic: null,
    deckNote: null,
  },
};

function Harness({
  entry,
  mode,
  initialTab = "meaning",
  hideRubyLead = false,
  newTabIds,
}: {
  entry: EntryInfoEntry;
  mode: "intro" | "review";
  initialTab?: EntryInfoTabId;
  hideRubyLead?: boolean;
  newTabIds?: ReadonlySet<EntryInfoTabId>;
}) {
  const [tab, setTab] = useState<EntryInfoTabId>(initialTab);
  const [practice, setPractice] = useState(false);

  return (
    <EntryInfoTabs
      entry={entry}
      mode={mode}
      activeTabId={tab}
      onTabChange={setTab}
      newTabIds={newTabIds}
      hideRubyLead={hideRubyLead}
      reviewPracticeStrokes={practice}
      onToggleReviewPracticeStrokes={setPractice}
    />
  );
}

async function renderHarness(props: Parameters<typeof Harness>[0]) {
  const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
  return render(
    <I18nextProvider i18n={i18n}>
      <MemoryRouter>
        <Harness {...props} />
      </MemoryRouter>
    </I18nextProvider>,
  );
}

describe("EntryInfoTabs", () => {
  afterEach(() => {
    cleanup();
  });

  it("renders Radical as a single sheet with neutral position chip and single deck note", async () => {
    const { container } = await renderHarness({ entry: radicalEntry, mode: "intro" });

    expect(screen.queryByRole("tablist")).not.toBeInTheDocument();
    expect(container.querySelector(".study-position-chip")).not.toBeNull();
    expect(screen.getByText("さんずい")).toBeInTheDocument();
    expect(screen.getByText("Water")).toBeInTheDocument();
    expect(screen.getByText("Also: Three drops")).toBeInTheDocument();
    expect(screen.getAllByText("Very common in weather kanji.")).toHaveLength(1);
    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();
  });

  it("renders Kanji tabs with New badge, optional Vocab tab, and Review stroke practice toggle", async () => {
    const { container } = await renderHarness({
      entry: kanjiEntry,
      mode: "review",
      initialTab: "strokes",
      newTabIds: new Set<EntryInfoTabId>(["strokes"]),
    });

    expect(screen.getByRole("tab", { name: /Strokes.*New/ })).toHaveAttribute(
      "aria-selected",
      "true",
    );
    expect(screen.getByRole("tab", { name: "Vocab" })).toBeInTheDocument();
    expect(screen.getAllByText("Keep strokes balanced.")).toHaveLength(1);

    // Defaults to StrokeOrderDiagram in review mode and toggles to GuidedStrokeTrace in-place.
    fireEvent.click(screen.getByRole("button", { name: "Practice strokes" }));
    expect(screen.getByRole("button", { name: "Trace guidance mode: Guided" })).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Stroke order" }));
    expect(screen.getByRole("button", { name: "Practice strokes" })).toBeInTheDocument();

    // Switch to Vocab tab.
    fireEvent.click(screen.getByRole("tab", { name: "Vocab" }));
    expect(screen.getByText("日本")).toBeInTheDocument();
    expect(screen.getByText("Japan")).toBeInTheDocument();
    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();
  });

  it("omits duplicate furigana lead in Vocab reading tab when hideRubyLead is true", async () => {
    const { container } = await renderHarness({
      entry: vocabEntry,
      mode: "review",
      initialTab: "reading",
      hideRubyLead: true,
    });

    expect(container.querySelector(".srs-ruby-lead")).toBeNull();
    expect(container.querySelector("rt")).toBeNull();
    expect(screen.getByText("Reused reading")).toBeInTheDocument();
    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();
  });
});
