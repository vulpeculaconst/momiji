import "@testing-library/jest-dom/vitest";
import type { OverlayDTO, VocabDetail } from "@momiji/core/api";
import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { describe, expect, it } from "vitest";
import { axe } from "vitest-axe";
import { setupMswServer } from "../../__tests__/mswServer";
import {
  AUTH_STATUS_PUBLIC,
  ME_HANA,
  registerLexiconTestLifecycle,
  renderLexiconWithAuth,
} from "./lexiconTestHarness";

registerLexiconTestLifecycle();

const server = setupMswServer();

const SAMPLE_OISHII: VocabDetail = {
  id: "voc_oishii",
  displayForm: "おいしい",
  primaryReading: "おいしい",
  isCommon: true,
  usuallyKana: true,
  frequencyRank: 450,
  jlptLevel: 5,
  resolvedLocale: "en",
  meaningMnemonic: "Oh, is she enjoying this delicious meal?",
  readingMnemonic: "",
  usageNote: "Often written in hiragana in everyday Japanese.",
  forms: [
    {
      text: "美味しい",
      isPrimary: true,
      isCommon: true,
      isSearchOnly: false,
      infoTags: [],
      priorityTags: ["ichi1"],
      sortOrder: 0,
    },
    {
      text: "旨い",
      isPrimary: false,
      isCommon: false,
      isSearchOnly: false,
      infoTags: [],
      priorityTags: [],
      sortOrder: 1,
    },
  ],
  readings: [
    {
      text: "おいしい",
      isPrimary: true,
      isCommon: true,
      isSearchOnly: false,
      noKanji: false,
      appliesToForms: [],
      infoTags: [],
      priorityTags: ["ichi1"],
      sortOrder: 0,
    },
    {
      text: "おいしー",
      isPrimary: false,
      isCommon: false,
      isSearchOnly: false,
      noKanji: true,
      appliesToForms: [],
      infoTags: [],
      priorityTags: [],
      sortOrder: 1,
    },
  ],
  senses: [
    {
      sortOrder: 0,
      pos: ["adj-i"],
      misc: ["uk"],
      field: [],
      dialect: [],
      appliesToForms: [],
      appliesToReadings: [],
      resolvedLocale: "en",
      glosses: [
        { text: "delicious", isExpl: false, sortOrder: 0 },
        { text: "tasty", isExpl: false, sortOrder: 1 },
      ],
      glossesByLocale: {
        en: [
          { text: "delicious", isExpl: false, sortOrder: 0 },
          { text: "tasty", isExpl: false, sortOrder: 1 },
        ],
      },
    },
  ],
  kanji: [
    {
      id: "k_bi",
      character: "美",
      strokeCount: 9,
      jlptLevel: 3,
      joyoGrade: 3,
      primaryMeaning: "beauty",
      inPrimaryForm: true,
      sortOrder: 0,
    },
    {
      id: "k_mi",
      character: "味",
      strokeCount: 8,
      jlptLevel: 3,
      joyoGrade: 3,
      primaryMeaning: "flavor",
      inPrimaryForm: true,
      sortOrder: 1,
    },
  ],
  tags: [{ key: "topic", value: "food" }],
  translations: {},
  createdAt: "2026-12-21T00:00:00Z",
  updatedAt: "2026-12-21T00:00:00Z",
};

const EMPTY_OVERLAY: OverlayDTO = {
  entryId: "voc_oishii",
  entryKind: "vocab",
  exists: false,
  bookmarked: false,
  meaningMnemonic: "",
  readingMnemonic: "",
  note: "",
  synonyms: [],
  tags: [],
  readingSelectionMode: "all_except_hidden",
  readingRules: [],
  customReadings: [],
  meaningSelectionMode: "all_except_hidden",
  meaningRules: [],
  createdAt: "2026-12-21T00:00:00Z",
  updatedAt: "2026-12-21T00:00:00Z",
};

describe("VocabDetailPage", () => {
  it("renders open editorial monograph with friendly POS labels, unified kana-first note, other forms, and constituent kanji links", async () => {
    server.use(
      http.get("*/api/v1/auth/status", () => HttpResponse.json(AUTH_STATUS_PUBLIC)),
      http.get("*/api/v1/me", () => HttpResponse.json(ME_HANA)),
      http.get("*/api/v1/vocab/voc_oishii", () => HttpResponse.json(SAMPLE_OISHII)),
      http.get("*/api/v1/me/overlays/voc_oishii", () => HttpResponse.json(EMPTY_OVERLAY)),
    );

    const { container } = await renderLexiconWithAuth("/lexicon/vocab/voc_oishii");

    expect(
      await screen.findByRole("heading", { level: 1, name: "delicious; tasty" }),
    ).toBeVisible();
    // Hero omits duplicate reading above kana-first headword.
    expect(container.querySelector(".entity-specimen-reading")).toBeNull();
    expect(container.querySelector(".entity-specimen-glyph")).toHaveTextContent("おいしい");

    // Quiet metadata row & usually-kana note.
    expect(screen.getByText("Common")).toBeVisible();
    expect(screen.getByText("JLPT N5")).toBeVisible();
    expect(screen.getByText("Freq #450")).toBeVisible();
    expect(screen.getByText(/Commonly written in kana/)).toBeVisible();

    // Friendly POS labels (never raw JMdict codes like adj-i).
    expect(screen.getByText("i-adjective")).toBeVisible();
    expect(screen.queryByText("adj-i")).not.toBeInTheDocument();

    // Other forms & constituent kanji links.
    expect(screen.getByText("Other Forms")).toBeVisible();
    expect(screen.getByText("美味しい")).toBeVisible();
    expect(screen.getByText("旨い")).toBeVisible();
    expect(screen.getByRole("link", { name: /美/ })).toHaveAttribute("href", "/lexicon/kanji/k_bi");
    expect(screen.getByRole("link", { name: /味/ })).toHaveAttribute("href", "/lexicon/kanji/k_mi");

    expect(container.querySelectorAll("[style]")).toHaveLength(0);
    expect(await axe(container)).toHaveNoViolations();
  });

  it("supports toggling vocab reading visibility via overlay manage controls", async () => {
    const user = userEvent.setup();
    let patchedBody: unknown = null;

    server.use(
      http.get("*/api/v1/auth/status", () => HttpResponse.json(AUTH_STATUS_PUBLIC)),
      http.get("*/api/v1/me", () => HttpResponse.json(ME_HANA)),
      http.get("*/api/v1/vocab/voc_oishii", () => HttpResponse.json(SAMPLE_OISHII)),
      http.get("*/api/v1/me/overlays/voc_oishii", () => HttpResponse.json(EMPTY_OVERLAY)),
      http.patch("*/api/v1/me/overlays/voc_oishii", async ({ request }) => {
        patchedBody = await request.json();
        return HttpResponse.json({
          ...EMPTY_OVERLAY,
          exists: true,
          readingRules: [{ readingType: "vocab", reading: "おいしー", okurigana: "" }],
        });
      }),
    );

    await renderLexiconWithAuth("/lexicon/vocab/voc_oishii");

    await screen.findByRole("heading", { level: 1, name: "delicious; tasty" });
    await user.click(await screen.findByRole("button", { name: "Manage readings" }));
    await user.click(await screen.findByRole("button", { name: "Hide reading おいしー" }));

    await waitFor(() => {
      expect(patchedBody).toEqual({
        readingSelectionMode: "all_except_hidden",
        readingRules: [{ readingType: "vocab", reading: "おいしー", okurigana: "" }],
      });
    });
  });
});
