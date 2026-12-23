import "@testing-library/jest-dom/vitest";
import type { RadicalNamingCardDTO, StudySessionSettingsDTO } from "@momiji/core/api";
import { createI18nInstance } from "@momiji/core/i18n";
import type { ApiRichDoc } from "@momiji/core/overlays";
import { plainTextToRichDoc, type RichDoc } from "@momiji/core/richtext";
import { useStudyCardController } from "@momiji/react/study";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, beforeAll, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { StudyRadicalCard } from "./StudyRadicalCard";

function rt(text: string): ApiRichDoc {
  const doc = plainTextToRichDoc(text);
  if (!doc) {
    throw new Error(`Expected non-empty RichDoc for "${text}"`);
  }
  return doc as unknown as ApiRichDoc;
}

const DEFAULT_SETTINGS: StudySessionSettingsDTO = {
  modality: "typed",
  meaningStrictness: "any_one",
  readingStrictness: "count_shown",
  okuriganaMode: "guided",
};

function makeRadicalCard(overrides: Partial<RadicalNamingCardDTO> = {}): RadicalNamingCardDTO {
  return {
    id: "card_rad_1",
    entryId: "rad_water",
    entryKind: "radical",
    cardType: "radical_naming",
    facetKey: "name",
    sourceCollectionId: "col_1",
    status: "pending",
    attemptCount: 0,
    wrongCount: 0,
    lastOutcome: null,
    lastOverridden: false,
    payload: {
      activeLocale: "en",
      resolvedMeaningLocale: "en",
      character: "氵",
      slug: "sanzui",
      japaneseName: "さんずい",
      kangxiNumber: 85,
      strokeCount: 3,
      positions: ["hen"],
      originKanji: {
        entryId: "k_water",
        character: "水",
        primaryMeaning: "water",
      },
      meanings: [
        { text: "water", isPrimary: true, source: "base" },
        { text: "liquid", isPrimary: false, source: "collection" },
        { text: "water", isPrimary: false, source: "collection" },
      ],
      userSynonyms: ["splash"],
      meaningMnemonic: rt("Three droplets splashing along the left side."),
      meaningMnemonicLocale: "en",
      meaningMnemonicSource: "base",
      userMeaningMnemonic: null,
      deckNote: rt("Common in weather and drink kanji."),
      sourceCollectionId: "col_1",
      sourceCollectionTitle: "Radicals 101",
    },
    ...overrides,
  };
}

function Harness({
  initialCard,
  settings = DEFAULT_SETTINGS,
  onAddSynonym = vi.fn(),
  onAddUserSynonym = vi.fn().mockResolvedValue(undefined),
  onRemoveUserSynonym = vi.fn().mockResolvedValue(undefined),
  onSaveUserMnemonic = vi.fn().mockResolvedValue(undefined),
  onNextCard = vi.fn(),
}: {
  initialCard: RadicalNamingCardDTO;
  settings?: StudySessionSettingsDTO;
  onAddSynonym?: (candidate: string) => void;
  onAddUserSynonym?: (synonym: string) => Promise<void>;
  onRemoveUserSynonym?: (synonym: string, index: number) => Promise<void>;
  onSaveUserMnemonic?: (nextValue: RichDoc | null) => Promise<void>;
  onNextCard?: () => void;
}) {
  const [card, setCard] = useState(initialCard);
  const controller = useStudyCardController({ card, settings });
  const synonymCandidate =
    controller.evaluation?.outcome === "incorrect" && controller.singleValue.trim()
      ? controller.singleValue.trim()
      : null;

  return (
    <StudyRadicalCard
      card={card}
      phase={controller.phase}
      modality={settings.modality}
      settings={settings}
      sourceCollectionId="col_1"
      retryMissed
      submitting={false}
      singleValue={controller.singleValue}
      slotValues={controller.slotValues}
      chipEntries={controller.chipEntries}
      chipDraft={controller.chipDraft}
      guard={controller.guard}
      evaluation={controller.evaluation}
      settledOutcome={controller.settledOutcome}
      overridden={controller.overridden}
      synonymCandidate={synonymCandidate}
      synonymAdded={controller.synonymAdded}
      addingSynonym={false}
      savingUserOverlay={false}
      onSingleValueChange={controller.setSingleValue}
      onSlotValueChange={controller.setSlotValue}
      onChipDraftChange={controller.setChipDraft}
      onAddChipEntry={controller.addChipEntry}
      onRemoveChipEntry={controller.removeChipEntry}
      onSubmitTyped={controller.submitTyped}
      onDontKnow={controller.submitDontKnow}
      onRevealFlip={controller.revealFlip}
      onGradeFlip={controller.gradeFlip}
      onToggleOverride={controller.toggleOverride}
      onNextCard={onNextCard}
      onAddSynonym={
        synonymCandidate
          ? () => {
              onAddSynonym(synonymCandidate);
              setCard((prev) => ({
                ...prev,
                payload: {
                  ...prev.payload,
                  userSynonyms: [...prev.payload.userSynonyms, synonymCandidate],
                },
              }));
              controller.markSynonymAdded(synonymCandidate);
              if (!controller.overridden) {
                controller.toggleOverride();
              }
            }
          : undefined
      }
      onAddUserSynonym={async (syn) => {
        await onAddUserSynonym(syn);
        setCard((prev) => ({
          ...prev,
          payload: { ...prev.payload, userSynonyms: [...prev.payload.userSynonyms, syn] },
        }));
      }}
      onRemoveUserSynonym={async (syn, idx) => {
        await onRemoveUserSynonym(syn, idx);
        setCard((prev) => ({
          ...prev,
          payload: {
            ...prev.payload,
            userSynonyms: prev.payload.userSynonyms.filter((_, i) => i !== idx),
          },
        }));
      }}
      onSaveUserMnemonic={async (next) => {
        await onSaveUserMnemonic(next);
        setCard((prev) => ({
          ...prev,
          payload: { ...prev.payload, userMeaningMnemonic: next as unknown as ApiRichDoc | null },
        }));
      }}
    />
  );
}

async function renderHarness(props: Parameters<typeof Harness>[0]) {
  const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
  return render(
    <I18nextProvider i18n={i18n}>
      <Harness {...props} />
    </I18nextProvider>,
  );
}

describe("StudyRadicalCard", () => {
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
    if (typeof document !== "undefined" && !("elementFromPoint" in document)) {
      Object.defineProperty(document, "elementFromPoint", {
        configurable: true,
        value: () => null,
      });
    }
  });

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("renders Matsu-Ba Front with Radical name placeholder, grades exact/typo pass, and shows full Back with zero axe violations", async () => {
    const user = userEvent.setup();
    const { container } = await renderHarness({ initialCard: makeRadicalCard() });

    const cardEl = container.querySelector(".study-card");
    expect(cardEl).toHaveAttribute("data-entity", "radical");
    expect(cardEl).toHaveAttribute("data-phase", "front");
    expect(container.querySelector(".study-cap-cue")?.textContent).toBe("Radical name");
    expect(container.querySelectorAll(".study-cap-chip")).toHaveLength(0);

    const input = screen.getByPlaceholderText("Radical name");
    expect(input).toHaveFocus();
    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();

    // 1-char typo (>= 5 chars) passes with Close enough badge
    await user.type(input, "watet");
    await user.click(screen.getByRole("button", { name: "Submit" }));

    expect(screen.getByText("Close enough")).toBeInTheDocument();
    expect(container.querySelector(".study-verdict-bar")).toHaveAttribute(
      "data-verdict",
      "correct",
    );

    // Cap meta chips on Back
    const capChips = Array.from(container.querySelectorAll(".study-cap-chip")).map(
      (el) => el.textContent,
    );
    expect(capChips).toContain("3 strokes");
    expect(capChips).toContain("Kangxi #85");
    expect(capChips.some((text) => text?.includes("さんずい"))).toBe(true);

    // Base names + deduplicated Deck synonyms + personal synonym pill
    expect(container.querySelector(".study-kanji-meaning-text")?.textContent).toBe("water");
    expect(screen.getByText("Deck synonyms: liquid")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Remove synonym splash" })).toBeInTheDocument();

    // Mnemonic and Deck note in left pane
    expect(screen.getByText("Three droplets splashing along the left side.")).toBeInTheDocument();
    expect(screen.getByText("Common in weather and drink kanji.")).toBeInTheDocument();

    // Right pane: structural position icon + clickable originKanji chip with ?deck=
    const positionChip = container.querySelector(".study-position-chip");
    expect(positionChip).not.toBeNull();
    expect(positionChip?.querySelector("svg")).not.toBeNull();
    const originLink = screen.getByRole("link", { name: /水 water/i });
    expect(originLink).toHaveAttribute("data-entity", "kanji");
    expect(originLink).toHaveAttribute("href", "/lexicon/kanji/k_water?deck=col_1");
    expect(originLink).toHaveAttribute("target", "_blank");
    expect(originLink).toHaveAttribute("rel", "noopener noreferrer");

    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();
  });

  it("supports wrong answer + one-tap Add synonym, inline mnemonic editing, and missing positions/originKanji", async () => {
    const user = userEvent.setup();
    const onAddSynonym = vi.fn();
    const onSaveUserMnemonic = vi.fn().mockResolvedValue(undefined);
    const bareCard = makeRadicalCard({
      payload: {
        ...makeRadicalCard().payload,
        character: "",
        kangxiNumber: null,
        japaneseName: "",
        positions: [],
        originKanji: undefined,
        deckNote: null,
      },
    });

    const { container } = await renderHarness({
      initialCard: bareCard,
      onAddSynonym,
      onSaveUserMnemonic,
    });

    // Characterless radical renders bare radical mark without leaking slug in Front aria-label or text
    const heroMark = container.querySelector(".study-radical-hero-mark");
    expect(heroMark).not.toBeNull();
    expect(heroMark).toHaveAttribute("aria-label", "Radical");
    expect(heroMark?.getAttribute("aria-label")).not.toContain("sanzui");
    expect(container.textContent).not.toContain("sanzui");

    const input = screen.getByPlaceholderText("Radical name");
    await user.type(input, "droplets");
    await user.click(screen.getByRole("button", { name: "Submit" }));

    expect(container.querySelector(".study-cap-meta .study-cap-chip--mono")?.textContent).toBe(
      "sanzui",
    );

    expect(container.querySelector(".study-verdict-bar")).toHaveAttribute("data-verdict", "wrong");
    expect(container.querySelector(".study-desk-grid")).toHaveClass("study-desk-grid--single");
    expect(screen.queryByText("Positions")).toBeNull();
    expect(screen.queryByText("Origin kanji")).toBeNull();

    // One-tap + Add synonym saves and flips verdict to correct
    await user.click(screen.getByRole("button", { name: /Add "droplets" as synonym/i }));
    expect(onAddSynonym).toHaveBeenCalledWith("droplets");
    expect(container.querySelector(".study-verdict-bar")).toHaveAttribute(
      "data-verdict",
      "correct",
    );
    expect(screen.getByRole("button", { name: "Remove synonym droplets" })).toBeInTheDocument();

    // Edit personal meaning mnemonic
    await user.click(screen.getByRole("button", { name: "Add yours" }));
    const editor = await screen.findByRole("textbox", { name: "Meaning mnemonic" });
    await user.click(editor);
    await user.type(editor, "My water story.");
    await user.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() => {
      expect(onSaveUserMnemonic).toHaveBeenCalledWith(rt("My water story."));
    });
    expect(screen.getByText("My water story.")).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();
  });

  it("supports Flip modality reveal and self-grading", async () => {
    const user = userEvent.setup();
    const { container } = await renderHarness({
      initialCard: makeRadicalCard(),
      settings: { ...DEFAULT_SETTINGS, modality: "flip" },
    });

    expect(screen.queryByPlaceholderText("Radical name")).toBeNull();
    await user.click(screen.getByRole("button", { name: "Reveal answer" }));
    expect(screen.getByRole("button", { name: "Missed it" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Got it" })).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();

    await user.click(screen.getByRole("button", { name: "Got it" }));
    expect(screen.getByRole("button", { name: "Next card" })).toBeInTheDocument();
  });
});
