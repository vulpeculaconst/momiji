import type { CollectionItemDTO } from "@momiji/core/api";
import { cleanup, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { afterEach, beforeEach, describe, expect, it } from "vitest";
import { setupMswServer } from "../../__tests__/mswServer";
import {
  installCollectionsMatchMediaStub,
  makeDetail,
  makeItem,
  mswAuthHandlers,
  renderDecksRoutes,
} from "./collectionsTestHarness";

const server = setupMswServer();

function makeRadicalItem({
  id,
  character,
  slug,
  displayName,
  position,
  parentEntryId = null,
  parentRole = null,
}: {
  id: string;
  character: string;
  slug: string;
  displayName: string;
  position: number;
  parentEntryId?: string | null;
  parentRole?: CollectionItemDTO["parentRole"];
}): CollectionItemDTO {
  return makeItem({
    position,
    parentEntryId,
    parentRole,
    entry: {
      id,
      kind: "radical",
      character,
      slug,
      displayName,
      strokeCount: 3,
      jlptLevel: null,
      positions: [],
      meanings: [{ text: displayName, isPrimary: true, sortOrder: 0 }],
      readings: [],
    },
    overlaySummary: {
      hasOverlay: false,
      readingSelectionMode: "all_except_hidden",
      activeReadingCount: 0,
      totalReadingCount: 0,
      activeReadings: [],
      customReadings: [],
      effectiveMeanings: [],
      hasMnemonic: false,
      hasNote: false,
    },
  });
}

function makeVocabItem({
  id,
  displayForm,
  reading,
  gloss,
  position,
  parentEntryId = null,
  kanjiIds = [],
}: {
  id: string;
  displayForm: string;
  reading: string;
  gloss: string;
  position: number;
  parentEntryId?: string | null;
  kanjiIds?: string[];
}): CollectionItemDTO {
  return makeItem({
    position,
    parentEntryId,
    parentRole: parentEntryId ? "vocab" : null,
    entry: {
      id,
      kind: "vocab",
      character: null,
      slug: null,
      displayName: gloss,
      strokeCount: null,
      jlptLevel: 5,
      positions: [],
      meanings: [{ text: gloss, isPrimary: true, sortOrder: 0 }],
      readings: [
        {
          type: "vocab",
          reading,
          okurigana: "",
          isPrimary: true,
          isJoyo: true,
          sortOrder: 0,
        },
      ],
      vocab: {
        displayForm,
        primaryReading: reading,
        isCommon: true,
        usuallyKana: false,
        jlptLevel: 5,
        frequencyRank: 120,
        pos: ["n"],
        primaryGlosses: [gloss],
        kanjiIds,
      },
    },
    overlaySummary: {
      hasOverlay: false,
      readingSelectionMode: "all_except_hidden",
      activeReadingCount: 1,
      totalReadingCount: 1,
      activeReadings: [
        {
          readingType: "vocab",
          reading,
          okurigana: "",
          isPrimary: true,
          isJoyo: true,
          sortOrder: 0,
          source: "base",
        },
      ],
      customReadings: [],
      effectiveMeanings: [],
      hasMnemonic: false,
      hasNote: false,
    },
  });
}

function makeSeiKanji(): CollectionItemDTO {
  return makeItem({
    position: 0,
    entry: {
      id: "k_sei",
      kind: "kanji",
      character: "生",
      slug: null,
      displayName: "life",
      strokeCount: 5,
      jlptLevel: 5,
      positions: [],
      meanings: [{ text: "life", isPrimary: true, sortOrder: 0 }],
      readings: [
        {
          type: "on",
          reading: "セイ",
          okurigana: "",
          isPrimary: true,
          isJoyo: true,
          sortOrder: 0,
        },
        {
          type: "kun",
          reading: "い",
          okurigana: "きる",
          isPrimary: false,
          isJoyo: true,
          sortOrder: 1,
        },
      ],
    },
    overlaySummary: {
      hasOverlay: false,
      readingSelectionMode: "all_except_hidden",
      activeReadingCount: 2,
      totalReadingCount: 2,
      activeReadings: [
        {
          readingType: "on",
          reading: "セイ",
          okurigana: "",
          isPrimary: true,
          isJoyo: true,
          sortOrder: 0,
          source: "base",
        },
        {
          readingType: "kun",
          reading: "い",
          okurigana: "きる",
          isPrimary: false,
          isJoyo: true,
          sortOrder: 1,
          source: "base",
        },
      ],
      customReadings: [],
      effectiveMeanings: [],
      hasMnemonic: false,
      hasNote: false,
    },
  });
}

function makeEffectiveResponse(item: CollectionItemDTO) {
  return {
    enabledLocales: ["en"],
    primaryLocale: "en",
    activeLocale: "en",
    resolvedMeaningLocale: "en",
    canonicalMeaningMnemonic: "",
    canonicalReadingMnemonic: "",
    deckNote: "",
    deckOverlay: {
      note: null,
      readingSelectionMode: item.overlaySummary.readingSelectionMode,
      readingRules: [],
      customReadings: [],
      translations: {},
    },
    entry: item.entry,
    hiddenCanonicalMeanings: [],
    hiddenCanonicalReadings: [],
    meaningMnemonic: "",
    meaningMnemonicSource: "base",
    meaningMnemonicLocale: "en",
    meanings: item.entry.meanings.map((meaning) => ({
      isPrimary: meaning.isPrimary,
      locale: "en",
      meaning: meaning.text,
      sortOrder: meaning.sortOrder,
      source: "base",
    })),
    readingMnemonic: "",
    readingMnemonicSource: "base",
    readingMnemonicLocale: "en",
    readings: [],
  };
}

function useDeckRowsHandlers(items: readonly CollectionItemDTO[]) {
  server.use(
    ...mswAuthHandlers(),
    http.get("*/api/v1/collections/col_rows", () =>
      HttpResponse.json(makeDetail({ id: "col_rows", title: "Row Actions Deck", children: [] })),
    ),
    http.get("*/api/v1/collections/col_rows/items", () =>
      HttpResponse.json({ items, total: items.length }),
    ),
    http.get("*/api/v1/collections/col_rows/items/:entryId/effective", ({ params }) => {
      const entryId = String(params.entryId);
      const item = items.find((candidate) => candidate.entry.id === entryId);
      if (!item) {
        return HttpResponse.json({ code: "not_found", message: "Not found" }, { status: 404 });
      }
      return HttpResponse.json(makeEffectiveResponse(item));
    }),
    http.get("*/api/v1/me/overlays/:entryId", () =>
      HttpResponse.json({ code: "not_found", message: "Not found" }, { status: 404 }),
    ),
  );
}

async function cancelOverlayDialog(
  user: ReturnType<typeof userEvent.setup>,
  name: string,
): Promise<void> {
  const dialog = await screen.findByRole("dialog", { name });
  const footer = dialog.querySelector(".modal-dialog-footer") as HTMLElement;
  await user.click(within(footer).getByRole("button", { name: "Cancel" }));
  await waitFor(() => {
    expect(screen.queryByRole("dialog", { name })).not.toBeInTheDocument();
  });
}

describe("UnifiedDeckRows editable row interactions", () => {
  beforeEach(() => {
    installCollectionsMatchMediaStub();
  });

  afterEach(() => {
    cleanup();
  });

  it("opens the card overlay from editable flat row mains by click, Enter, and Space", async () => {
    const user = userEvent.setup();
    useDeckRowsHandlers([
      makeRadicalItem({
        id: "rad_hand",
        character: "手",
        slug: "hand",
        displayName: "Hand",
        position: 0,
      }),
      makeVocabItem({
        id: "v_gakusei",
        displayForm: "学生",
        reading: "がくせい",
        gloss: "student",
        position: 1,
      }),
    ]);

    await renderDecksRoutes("/decks/col_rows/edit");

    const radicalMain = await screen.findByRole("button", {
      name: "Edit card overlay for 手",
    });
    expect(radicalMain).toHaveAttribute("aria-haspopup", "dialog");
    await user.click(radicalMain);
    expect(await screen.findByRole("dialog", { name: "Hand" })).toBeInTheDocument();
    await cancelOverlayDialog(user, "Hand");

    const vocabMain = screen.getByRole("button", { name: "Edit card overlay for 学生" });
    expect(vocabMain).toHaveAttribute("aria-haspopup", "dialog");
    vocabMain.focus();
    await user.keyboard("{Enter}");
    expect(await screen.findByRole("dialog", { name: "student" })).toBeInTheDocument();
    await cancelOverlayDialog(user, "student");

    radicalMain.focus();
    await user.keyboard(" ");
    expect(await screen.findByRole("dialog", { name: "Hand" })).toBeInTheDocument();
  });

  it("opens the overlay from an editable kanji title and attached subrows while chevron and sibling controls stay independent", async () => {
    const user = userEvent.setup();
    const sei = makeSeiKanji();
    const again = makeRadicalItem({
      id: "r_again",
      character: "又",
      slug: "again",
      displayName: "again",
      position: 1,
      parentEntryId: "k_sei",
      parentRole: "component",
    });
    const sensei = makeVocabItem({
      id: "v_sensei",
      displayForm: "先生",
      reading: "せんせい",
      gloss: "teacher",
      position: 2,
      parentEntryId: "k_sei",
      kanjiIds: ["k_sei"],
    });
    useDeckRowsHandlers([sei, again, sensei]);

    await renderDecksRoutes("/decks/col_rows/edit");

    const titleButton = await screen.findByRole("button", { name: "Edit card overlay for 生" });
    expect(titleButton).toHaveAttribute("aria-haspopup", "dialog");
    expect(titleButton).not.toHaveAttribute("aria-expanded");
    expect(titleButton).not.toHaveAttribute("aria-controls");

    await user.click(titleButton);
    expect(await screen.findByRole("dialog", { name: "life" })).toBeInTheDocument();
    await cancelOverlayDialog(user, "life");
    expect(screen.queryByRole("dialog", { name: "life" })).not.toBeInTheDocument();

    const expandButton = screen.getByRole("button", { name: "Expand 生" });
    expect(expandButton).toHaveAttribute("aria-expanded", "false");
    await user.click(expandButton);
    expect(screen.getByRole("button", { name: "Collapse 生" })).toHaveAttribute(
      "aria-expanded",
      "true",
    );
    expect(document.getElementById("deck-kanji-panel-k_sei")).not.toHaveAttribute("hidden");
    expect(screen.queryByRole("dialog", { name: "life" })).not.toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "Edit card overlay for 又" }));
    expect(await screen.findByRole("dialog", { name: "again" })).toBeInTheDocument();
    await cancelOverlayDialog(user, "again");

    await user.click(screen.getByRole("button", { name: "Edit card overlay for 先生" }));
    expect(await screen.findByRole("dialog", { name: "teacher" })).toBeInTheDocument();
    await cancelOverlayDialog(user, "teacher");

    // The row menu still opens the overlay, and its trigger alone does not.
    await user.click(screen.getByRole("button", { name: "Actions for 生" }));
    const menu = await screen.findByRole("menu", { name: "Actions for 生" });
    expect(screen.queryByRole("dialog", { name: "life" })).not.toBeInTheDocument();
    await user.click(within(menu).getByRole("menuitem", { name: "Edit card overlay…" }));
    expect(await screen.findByRole("dialog", { name: "life" })).toBeInTheDocument();
    await cancelOverlayDialog(user, "life");

    // Readings trigger opens its own popover, not the card overlay.
    await user.click(screen.getByRole("button", { name: "Edit active readings for 生" }));
    expect(
      await screen.findByRole("dialog", { name: "Toggle active kanji readings" }),
    ).toBeInTheDocument();
    expect(screen.queryByRole("dialog", { name: "life" })).not.toBeInTheDocument();
    await user.click(
      within(screen.getByRole("dialog", { name: "Toggle active kanji readings" })).getByRole(
        "button",
        { name: "Done" },
      ),
    );
  });
});
