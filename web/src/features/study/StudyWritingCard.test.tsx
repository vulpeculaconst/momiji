import "@testing-library/jest-dom/vitest";
import type { KanjiWritingCardDTO, StudySessionSettingsDTO } from "@momiji/core/api";
import { createI18nInstance } from "@momiji/core/i18n";
import { toApiRichDoc } from "@momiji/core/overlays";
import { plainTextToRichDoc } from "@momiji/core/richtext";
import type { StrokeEvaluator, WritingHandedness } from "@momiji/core/writing";
import { useStudyCardController } from "@momiji/react/study";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter } from "react-router";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { RichTextEditor } from "../../ui/RichTextEditor";
import { StudyWritingCard } from "./StudyWritingCard";

class MockPointerEvent extends MouseEvent {
  readonly pointerId: number;
  readonly pointerType: string;
  readonly pressure: number;

  constructor(
    type: string,
    init: MouseEventInit & {
      pointerId?: number;
      pointerType?: string;
      pressure?: number;
    } = {},
  ) {
    super(type, init);
    this.pointerId = init.pointerId ?? 1;
    this.pointerType = init.pointerType ?? "pen";
    this.pressure = init.pressure ?? 0.5;
  }
}

function mockCanvasRect(container: HTMLElement) {
  const svg = container.querySelector(".stroke-canvas-svg") as SVGSVGElement;
  vi.spyOn(svg, "getBoundingClientRect").mockReturnValue({
    x: 0,
    y: 0,
    left: 0,
    top: 0,
    right: 109,
    bottom: 109,
    width: 109,
    height: 109,
    toJSON: () => ({}),
  } as DOMRect);
  return svg;
}

function drawOnSvg(svg: SVGSVGElement, start = { x: 20, y: 40 }, end = { x: 85, y: 37 }) {
  fireEvent.pointerDown(svg, {
    pointerId: 1,
    pointerType: "pen",
    button: 0,
    clientX: start.x,
    clientY: start.y,
    pressure: 0.7,
  });
  fireEvent.pointerMove(svg, {
    pointerId: 1,
    pointerType: "pen",
    button: 0,
    clientX: end.x,
    clientY: end.y,
    pressure: 0.7,
  });
  fireEvent.pointerUp(svg, {
    pointerId: 1,
    pointerType: "pen",
    button: 0,
    clientX: end.x,
    clientY: end.y,
    pressure: 0.7,
  });
}

function createScriptedEvaluator(results: boolean[]): StrokeEvaluator {
  let cursor = 0;
  return {
    evaluate: () => {
      const ok = results[cursor] ?? true;
      cursor += 1;
      return ok
        ? { accepted: true, score: 1 }
        : { accepted: false, score: 0.1, reason: "wrong_direction" };
    },
  };
}

const TWO_STROKES = ["M19.5,39.86L87.12,36.65", "M51.75,10.5L53.5,98.75"];

function makeWritingCard(overrides: Partial<KanjiWritingCardDTO> = {}): KanjiWritingCardDTO {
  return {
    id: "card_w_1",
    entryId: "k_ten",
    entryKind: "kanji",
    cardType: "kanji_writing",
    facetKey: "writing",
    sourceCollectionId: "col_1",
    status: "pending",
    attemptCount: 0,
    wrongCount: 0,
    lastOutcome: null,
    lastOverridden: false,
    payload: {
      activeLocale: "en",
      resolvedMeaningLocale: "en",
      character: "十",
      jlptLevel: 5,
      joyoGrade: 1,
      strokeCount: 2,
      strokePaths: TWO_STROKES,
      meanings: ["ten"],
      readings: [
        { reading: "ジュウ", okurigana: "", readingType: "on" },
        { reading: "とお", okurigana: "", readingType: "kun" },
      ],
      components: [
        {
          componentId: "rad_one",
          kind: "radical",
          character: "一",
          displayName: "one",
          role: "semantic",
          sortOrder: 0,
        },
        {
          componentId: "k_line",
          kind: "kanji",
          character: "十",
          displayName: "cross",
          role: "phonetic",
          sortOrder: 1,
        },
      ],
      meaningMnemonic: toApiRichDoc(plainTextToRichDoc("Two crossed lines make ten.")),
      meaningMnemonicLocale: "en",
      meaningMnemonicSource: "base",
      userMeaningMnemonic: null,
      deckNote: toApiRichDoc(plainTextToRichDoc("Draw horizontal before vertical.")),
      sourceCollectionId: "col_1",
      sourceCollectionTitle: "N5 Core",
    },
    ...overrides,
  };
}

function Harness({
  initialCard,
  modality = "typed",
  evaluator,
  initialFocusCanvas = false,
  initialHandedness = "right",
  onFocusCanvasSpy,
  onDontKnowSpy,
}: {
  initialCard: KanjiWritingCardDTO;
  modality?: StudySessionSettingsDTO["modality"];
  evaluator?: StrokeEvaluator;
  initialFocusCanvas?: boolean;
  initialHandedness?: WritingHandedness;
  onFocusCanvasSpy?: (next: boolean) => void;
  onDontKnowSpy?: () => void;
}) {
  const [card, setCard] = useState(initialCard);
  const [focusCanvas, setFocusCanvas] = useState(initialFocusCanvas);
  const [handedness, setHandedness] = useState<WritingHandedness>(initialHandedness);
  const controller = useStudyCardController({
    card,
    settings: {
      meaningStrictness: "any_one",
      readingStrictness: "count_shown",
      okuriganaMode: "guided",
    },
  });

  return (
    <>
      <button
        type="button"
        onClick={() =>
          setCard((prev) => ({
            ...prev,
            id: `${prev.id}-next`,
            attemptCount: prev.attemptCount + 1,
          }))
        }
      >
        Load next fixture
      </button>
      <StudyWritingCard
        card={card}
        phase={controller.phase}
        modality={modality}
        sourceCollectionId="col_1"
        retryMissed
        submitting={false}
        evaluation={controller.evaluation}
        settledOutcome={controller.settledOutcome}
        overridden={controller.overridden}
        savingUserOverlay={false}
        handedness={handedness}
        focusCanvas={focusCanvas}
        evaluator={evaluator}
        rejectedFlashMs={0}
        onHandednessChange={setHandedness}
        onFocusCanvasChange={(next) => {
          onFocusCanvasSpy?.(next);
          setFocusCanvas(next);
        }}
        onCompleteWriting={controller.completeWriting}
        onDontKnow={() => {
          onDontKnowSpy?.();
          controller.submitDontKnow();
        }}
        onRevealFlip={controller.revealFlip}
        onGradeFlip={controller.gradeFlip}
        onToggleOverride={controller.toggleOverride}
        onNextCard={() => undefined}
        onSaveUserMnemonic={async () => undefined}
      />
    </>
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

describe("StudyWritingCard", () => {
  beforeEach(() => {
    vi.stubGlobal("PointerEvent", MockPointerEvent);
  });

  afterEach(() => {
    cleanup();
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  it("renders drawing front without spoiling target glyph, passes unassisted, shows StrokeOrderDiagram & Mark incorrect on Back, and passes axe", async () => {
    const user = userEvent.setup();
    const { container } = await renderHarness({
      initialCard: makeWritingCard(),
      evaluator: createScriptedEvaluator([true, true]),
    });

    // Target glyph 十 and stroke count/index must not appear anywhere on the front DOM before Hint 1
    const frontSection = container.querySelector(".study-writing") as HTMLElement;
    expect(frontSection.textContent).not.toContain("十");
    expect(frontSection.textContent).not.toContain("0 / 2");
    expect(frontSection.textContent).not.toMatch(/of 2|2 strokes/i);
    expect(container.querySelector(".study-write-counter")).toBeNull();
    expect(container.querySelector(".study-write-dots")).toBeNull();
    expect(screen.getByRole("img", { name: "Write the kanji" })).toBeInTheDocument();
    expect(screen.getByText("ten")).toBeInTheDocument();
    expect(screen.getByText("ジュウ")).toBeInTheDocument();
    expect(screen.getByText("とお")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Hint 0/3" })).toBeInTheDocument();
    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();

    const svg = mockCanvasRect(container);
    drawOnSvg(svg);
    // Still zero stroke-count or stroke-index leakage after accepting stroke 1 while hintLevel === 0
    expect(container.querySelector(".study-write-counter")).toBeNull();
    expect(container.querySelector(".study-write-dots")).toBeNull();
    expect(screen.getByRole("status")).toHaveTextContent("Stroke accepted.");
    expect(screen.getByRole("status").textContent).not.toMatch(/\d/);

    drawOnSvg(svg);
    // Automatically reveals Back as Correct with StrokeOrderDiagram & Mark incorrect escape
    expect(container.querySelector(".study-verdict-bar")).toHaveAttribute(
      "data-verdict",
      "correct",
    );
    expect(container.querySelector(".study-kanji-glyph")?.textContent).toBe("十");
    expect(container.querySelector(".stroke-order-grid")).not.toBeNull();
    expect(screen.getByRole("button", { name: "Mark incorrect" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: /cross/i })).toHaveClass("study-ref-chip--phonetic");
    expect(screen.getByText("N5")).toBeInTheDocument();
    expect(screen.getByText("2 strokes")).toBeInTheDocument();
    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();

    // Mark incorrect flips verdict to wrong
    await user.click(screen.getByRole("button", { name: "Mark incorrect" }));
    expect(container.querySelector(".study-verdict-bar")).toHaveAttribute("data-verdict", "wrong");
    expect(screen.getByText("Marked incorrect")).toBeInTheDocument();
  });

  it("steps through progressive hints without spoiling target kanji, keeps assisted sticky across Clear, and allows Mark correct override", async () => {
    const user = userEvent.setup();
    const { container } = await renderHarness({
      initialCard: makeWritingCard(),
      evaluator: createScriptedEvaluator([true, true, true]),
    });

    expect(container.querySelector(".study-write-counter")).toBeNull();
    expect(container.querySelector(".study-write-dots")).toBeNull();

    await user.click(screen.getByRole("button", { name: "Hint 0/3" }));
    expect(container.querySelector(".study-write-hint-pill")?.textContent).toBe("2 strokes");
    expect(container.querySelector(".study-write-counter")?.textContent).toContain("0 / 2");
    expect(container.querySelector(".study-write-dots")).not.toBeNull();
    expect(screen.getByRole("button", { name: "Hint 1/3" })).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "Hint 1/3" }));
    // Component names appear; self-referential glyph 十 is hidden on front!
    const hintsRegion = container.querySelector(".study-write-hints") as HTMLElement;
    expect(hintsRegion.textContent).toContain("one");
    expect(hintsRegion.textContent).toContain("cross");
    expect(hintsRegion.textContent).not.toContain("十");

    await user.click(screen.getByRole("button", { name: "Hint 2/3" }));
    expect(container.querySelector(".stroke-canvas-guide-next")).not.toBeNull();
    expect(screen.getByRole("button", { name: "Hint 3/3" })).toBeDisabled();

    // Draw stroke 1, then Clear -> assisted stays sticky!
    const svg = mockCanvasRect(container);
    drawOnSvg(svg);
    expect(container.querySelector(".study-write-counter")?.textContent).toContain("1 / 2");
    await user.click(screen.getByRole("button", { name: "Clear" }));
    expect(container.querySelector(".study-write-counter")?.textContent).toContain("0 / 2");

    // Complete 2 strokes -> graded wrong with "Hint used" badge
    drawOnSvg(svg);
    drawOnSvg(svg);
    expect(container.querySelector(".study-verdict-bar")).toHaveAttribute("data-verdict", "wrong");
    expect(screen.getByText("Hint used")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Mark correct" }));
    expect(container.querySelector(".study-verdict-bar")).toHaveAttribute(
      "data-verdict",
      "correct",
    );
    expect(screen.queryByText("Hint used")).toBeNull();
  });

  it("omits components hint step when kanji has no components and triggers auto-ghost after 2 misses", async () => {
    const noComponentsCard = makeWritingCard({
      payload: { ...makeWritingCard().payload, components: [] },
    });
    const { container } = await renderHarness({
      initialCard: noComponentsCard,
      evaluator: createScriptedEvaluator([false, false, true, true]),
    });

    expect(screen.getByRole("button", { name: "Hint 0/2" })).toBeInTheDocument();
    const svg = mockCanvasRect(container);
    drawOnSvg(svg);
    expect(container.querySelector(".stroke-canvas-guide-next")).toBeNull();
    drawOnSvg(svg);
    expect(container.querySelector(".stroke-canvas-guide-next")).not.toBeNull();

    drawOnSvg(svg);
    drawOnSvg(svg);
    expect(container.querySelector(".study-verdict-bar")).toHaveAttribute("data-verdict", "wrong");
    expect(screen.getByText("Hint used")).toBeInTheDocument();
  });

  it("toggles icon-only Focus Canvas & handedness, disengages Focus overlay on reveal while persisting preference", async () => {
    const user = userEvent.setup();
    const focusSpy = vi.fn();
    const { container } = await renderHarness({
      initialCard: makeWritingCard(),
      evaluator: createScriptedEvaluator([true, true]),
      onFocusCanvasSpy: focusSpy,
    });

    const section = () => container.querySelector(".study-writing");
    expect(section()).toHaveAttribute("data-hand", "right");
    expect(section()).not.toHaveAttribute("data-focus-canvas");

    const swapBtn = container.querySelector(".study-write-hand-toggle") as HTMLButtonElement;
    expect(swapBtn).toHaveAttribute("aria-label", "Swap layout");
    fireEvent.click(swapBtn);
    expect(section()).toHaveAttribute("data-hand", "left");

    const focusBtn = screen.getByRole("button", { name: "Focus canvas" });
    expect(focusBtn.textContent).toBe("");
    expect(focusBtn).toHaveAttribute("aria-pressed", "false");
    await user.click(focusBtn);
    expect(focusSpy).toHaveBeenCalledWith(true);
    expect(section()).toHaveAttribute("data-focus-canvas", "true");
    expect(screen.getByRole("button", { name: "Exit focus" })).toHaveAttribute(
      "aria-pressed",
      "true",
    );
    expect(await axe(container)).toHaveNoViolations();

    // Completing disengages Focus Canvas overlay on revealed Back
    const svg = mockCanvasRect(container);
    drawOnSvg(svg);
    drawOnSvg(svg);
    expect(container.querySelector(".study-writing--focus")).toBeNull();
    expect(container.querySelector(".study-card")).toHaveAttribute("data-phase", "revealed");

    // Next writing card still inherits focusCanvas=true preference!
    await user.click(screen.getByRole("button", { name: "Load next fixture" }));
    expect(container.querySelector(".study-writing--focus")).toHaveAttribute(
      "data-focus-canvas",
      "true",
    );
  });

  it("supports Flip modality cue front, I don't know, and zero axe violations", async () => {
    const user = userEvent.setup();
    const onDontKnowSpy = vi.fn();
    const { container, unmount } = await renderHarness({
      initialCard: makeWritingCard(),
      modality: "flip",
      onDontKnowSpy,
    });

    expect(container.querySelector(".study-card")?.textContent).not.toContain("十");
    expect(
      screen.getByText("Draw in your mind, then flip to check stroke order."),
    ).toBeInTheDocument();
    expect(await axe(container)).toHaveNoViolations();

    await user.click(screen.getByRole("button", { name: "I don't know" }));
    expect(onDontKnowSpy).toHaveBeenCalledTimes(1);
    expect(screen.getByText("Shown answer")).toBeInTheDocument();
    expect(container.querySelector(".study-kanji-glyph")?.textContent).toBe("十");
    unmount();

    const revealed = await renderHarness({
      initialCard: makeWritingCard(),
      modality: "flip",
    });
    await user.click(screen.getByRole("button", { name: "Reveal answer" }));
    expect(revealed.container.querySelector(".study-kanji-glyph")?.textContent).toBe("十");
    expect(revealed.container.querySelector(".stroke-order-grid")).not.toBeNull();
    expect(await axe(revealed.container)).toHaveNoViolations();
  });

  it("renders misses badge on unassisted completion after 1 rejected stroke", async () => {
    const { container } = await renderHarness({
      initialCard: makeWritingCard(),
      evaluator: createScriptedEvaluator([false, true, true]),
    });

    const svg = mockCanvasRect(container);
    drawOnSvg(svg);
    drawOnSvg(svg);
    drawOnSvg(svg);

    expect(container.querySelector(".study-verdict-bar")).toHaveAttribute(
      "data-verdict",
      "correct",
    );
    expect(screen.getByText("1 miss")).toBeInTheDocument();
  });

  it("supports Undo button, H/Z/R hotkeys, and componentless 2-click hint progression", async () => {
    const user = userEvent.setup();
    const { container, unmount } = await renderHarness({
      initialCard: makeWritingCard(),
      evaluator: createScriptedEvaluator([true, true, true, true]),
    });

    expect(screen.getByRole("toolbar", { name: "Drawing controls" })).toBeInTheDocument();

    fireEvent.keyDown(window, { key: "h" });
    expect(screen.getByRole("button", { name: "Hint 1/3" })).toBeInTheDocument();
    expect(container.querySelector(".study-write-hint-pill")?.textContent).toBe("2 strokes");

    const svg = mockCanvasRect(container);
    drawOnSvg(svg);
    expect(container.querySelector(".study-write-counter")?.textContent).toContain("1 / 2");

    await user.click(screen.getByRole("button", { name: "Undo" }));
    expect(container.querySelector(".study-write-counter")?.textContent).toContain("0 / 2");

    drawOnSvg(svg);
    expect(container.querySelector(".study-write-counter")?.textContent).toContain("1 / 2");
    fireEvent.keyDown(window, { key: "z" });
    expect(container.querySelector(".study-write-counter")?.textContent).toContain("0 / 2");

    drawOnSvg(svg);
    expect(container.querySelector(".study-write-counter")?.textContent).toContain("1 / 2");
    fireEvent.keyDown(window, { key: "r" });
    expect(container.querySelector(".study-write-counter")?.textContent).toContain("0 / 2");
    unmount();

    const noComponentsCard = makeWritingCard({
      payload: { ...makeWritingCard().payload, components: [] },
    });
    const noComp = await renderHarness({
      initialCard: noComponentsCard,
      evaluator: createScriptedEvaluator([true, true]),
    });

    await user.click(screen.getByRole("button", { name: "Hint 0/2" }));
    expect(noComp.container.querySelector(".study-write-hint-pill")?.textContent).toBe("2 strokes");
    expect(noComp.container.querySelector(".stroke-canvas-guide-next")).toBeNull();

    await user.click(screen.getByRole("button", { name: "Hint 1/2" }));
    expect(noComp.container.querySelector(".stroke-canvas-guide-next")).not.toBeNull();
    expect(screen.getByRole("button", { name: "Hint 2/2" })).toBeDisabled();
  });

  it("reuses expandable KanjiWriteSection practice well (Try/Guided/Trace) on Back without mutating settled verdict", async () => {
    const user = userEvent.setup();
    const { container } = await renderHarness({
      initialCard: makeWritingCard(),
      evaluator: createScriptedEvaluator([true, true]),
    });

    const svg = mockCanvasRect(container);
    drawOnSvg(svg);
    drawOnSvg(svg);

    expect(container.querySelector(".study-verdict-bar")).toHaveAttribute(
      "data-verdict",
      "correct",
    );
    // Collapsed to a calm Write button by default on Back
    expect(container.querySelector(".kanji-write-well")).toBeNull();
    const writeBtn = screen.getByRole("button", { name: "Write" });
    expect(writeBtn).toHaveAttribute("aria-expanded", "false");

    await user.click(writeBtn);
    const well = container.querySelector(".kanji-write-well") as HTMLElement;
    expect(well).not.toBeNull();
    expect(screen.getByRole("radio", { name: "Try" })).toHaveAttribute("aria-checked", "true");
    expect(screen.getByRole("radio", { name: "Guided" })).toBeInTheDocument();
    expect(screen.getByRole("radio", { name: "Trace" })).toBeInTheDocument();
    await user.click(screen.getByRole("radio", { name: "Trace" }));
    expect(screen.getByRole("radio", { name: "Trace" })).toHaveAttribute("aria-checked", "true");
    expect(container.querySelector(".study-verdict-bar")).toHaveAttribute(
      "data-verdict",
      "correct",
    );
    expect(await axe(container)).toHaveNoViolations();

    // Escape closes the practice well and restores focus to Write without altering verdict
    fireEvent.keyDown(well, { key: "Escape" });
    expect(container.querySelector(".kanji-write-well")).toBeNull();
    expect(screen.getByRole("button", { name: "Write" })).toHaveFocus();
    expect(container.querySelector(".study-verdict-bar")).toHaveAttribute(
      "data-verdict",
      "correct",
    );
  });

  it("ignores H/Z/R writing hotkeys when target is inside a TipTap RichTextEditor", async () => {
    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    const { container } = render(
      <I18nextProvider i18n={i18n}>
        <MemoryRouter>
          <Harness
            initialCard={makeWritingCard()}
            evaluator={createScriptedEvaluator([true, true])}
          />
          <RichTextEditor value={null} onChange={vi.fn()} maxRunes={2000} ariaLabel="Draft note" />
        </MemoryRouter>
      </I18nextProvider>,
    );

    const editor = await screen.findByRole("textbox", { name: "Draft note" });
    const svg = mockCanvasRect(container);
    drawOnSvg(svg);

    editor.focus();
    fireEvent.keyDown(editor, { key: "h" });
    fireEvent.keyDown(editor, { key: "z" });
    fireEvent.keyDown(editor, { key: "r" });
    expect(screen.getByRole("button", { name: "Hint 0/3" })).toBeInTheDocument();

    // Outside the editor, H/Z/R continue working normally.
    fireEvent.keyDown(window, { key: "h" });
    expect(screen.getByRole("button", { name: "Hint 1/3" })).toBeInTheDocument();
    expect(container.querySelector(".study-write-counter")?.textContent).toContain("1 / 2");
    fireEvent.keyDown(window, { key: "z" });
    expect(container.querySelector(".study-write-counter")?.textContent).toContain("0 / 2");
  });
});
