import type { KanjiDetail, KanjiListItem, RadicalDetail } from "@momiji/core/api";
import { createI18nInstance } from "@momiji/core/i18n";
import type { ApiRichDoc } from "@momiji/core/overlays";
import { plainTextToRichDoc } from "@momiji/core/richtext";
import { ApiClientProvider } from "@momiji/react";

export function rt(text: string): ApiRichDoc {
  const doc = plainTextToRichDoc(text);
  if (!doc) {
    throw new Error(`Expected non-empty RichDoc for "${text}"`);
  }
  return doc as unknown as ApiRichDoc;
}

import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render } from "@testing-library/react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter, Route, Routes, useLocation } from "react-router";
import { afterEach, beforeEach, expect, vi } from "vitest";
import { apiClient, subscribeAuthError } from "../../lib/api";
import { ToastProvider } from "../../ui";
import { AuthProvider } from "../auth";
import {
  KanjiDetailPage,
  LexiconLayout,
  LexiconListRedirect,
  LexiconPage,
  RadicalDetailPage,
  VocabDetailPage,
} from "./index";

function LocationDisplay() {
  const location = useLocation();
  return <div data-testid="lexicon-location">{`${location.pathname}${location.search}`}</div>;
}

export function createMemoryStorage(): Storage {
  const store = new Map<string, string>();
  return {
    get length() {
      return store.size;
    },
    clear() {
      store.clear();
    },
    getItem(key: string) {
      return store.get(key) ?? null;
    },
    key(index: number) {
      return [...store.keys()][index] ?? null;
    },
    removeItem(key: string) {
      store.delete(key);
    },
    setItem(key: string, value: string) {
      store.set(key, String(value));
    },
  };
}

export function jsonResponse(payload: unknown, status = 200): Response {
  return new Response(JSON.stringify(payload), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

export function registerLexiconTestLifecycle(): void {
  beforeEach(() => {
    const storage = createMemoryStorage();
    Object.defineProperty(globalThis, "localStorage", {
      configurable: true,
      writable: true,
      value: storage,
    });
    Object.defineProperty(window, "localStorage", {
      configurable: true,
      writable: true,
      value: storage,
    });
    Object.defineProperty(window, "matchMedia", {
      writable: true,
      value: vi.fn().mockImplementation((query: string) => ({
        matches: query.includes("min-width: 56rem"),
        media: query,
        addEventListener: vi.fn(),
        removeEventListener: vi.fn(),
      })),
    });
  });

  afterEach(() => {
    cleanup();
    vi.useRealTimers();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
    for (const canvas of document.querySelectorAll(".momiji-confetti-canvas")) {
      canvas.remove();
    }
  });
}

export async function renderLexicon(initialEntry: string, locale: "en" | "de" = "en") {
  const i18n = await createI18nInstance({
    lng: locale,
    plugins: [initReactI18next],
  });
  const qc = new QueryClient({
    defaultOptions: {
      queries: { retry: false },
      mutations: { retry: false },
    },
  });

  return {
    i18n,
    ...render(
      <I18nextProvider i18n={i18n}>
        <QueryClientProvider client={qc}>
          <ApiClientProvider client={apiClient}>
            <MemoryRouter initialEntries={[initialEntry]}>
              <Routes>
                <Route path="/lexicon" element={<LexiconLayout />}>
                  <Route index element={<LexiconPage />} />
                  <Route path="kanji" element={<LexiconListRedirect scope="kanji" />} />
                  <Route path="kanji/:kanjiId" element={<KanjiDetailPage />} />
                  <Route path="radicals" element={<LexiconListRedirect scope="radicals" />} />
                  <Route path="radicals/:radicalId" element={<RadicalDetailPage />} />
                  <Route path="vocab" element={<LexiconListRedirect scope="vocab" />} />
                  <Route path="vocab/:vocabId" element={<VocabDetailPage />} />
                </Route>
              </Routes>
              <LocationDisplay />
            </MemoryRouter>
          </ApiClientProvider>
        </QueryClientProvider>
      </I18nextProvider>,
    ),
  };
}

export async function renderLexiconWithAuth(initialEntry: string, locale: "en" | "de" = "en") {
  const i18n = await createI18nInstance({
    lng: locale,
    plugins: [initReactI18next],
  });
  const qc = new QueryClient({
    defaultOptions: {
      queries: { retry: false },
      mutations: { retry: false },
    },
  });

  return {
    i18n,
    ...render(
      <I18nextProvider i18n={i18n}>
        <QueryClientProvider client={qc}>
          <MemoryRouter initialEntries={[initialEntry]}>
            <ToastProvider>
              <ApiClientProvider client={apiClient}>
                <AuthProvider subscribeAuthError={subscribeAuthError}>
                  <Routes>
                    <Route path="/lexicon/kanji/:kanjiId" element={<KanjiDetailPage />} />
                    <Route path="/lexicon/radicals/:radicalId" element={<RadicalDetailPage />} />
                    <Route path="/lexicon/vocab/:vocabId" element={<VocabDetailPage />} />
                  </Routes>
                </AuthProvider>
              </ApiClientProvider>
            </ToastProvider>
          </MemoryRouter>
        </QueryClientProvider>
      </I18nextProvider>,
    ),
  };
}

/** Markup-shaped payloads that must always render strictly as inert text. */
export const XSS_IMG_PAYLOAD = "<img src=x onerror=alert(1)>";
export const XSS_SCRIPT_PAYLOAD = '"><script>alert("xss")</script>';
export const XSS_STYLE_PAYLOAD = '<b style="color:red" onclick="alert(1)">bold</b>';

/** Asserts that no injected markup (img/script/inline style/inline handler) reached the DOM. */
export function expectNoInjectedMarkup(root: ParentNode = document.body): void {
  expect(root.querySelectorAll("img, script, iframe, b")).toHaveLength(0);
  expect(root.querySelectorAll("[style]")).toHaveLength(0);
  expect(root.querySelectorAll("[onerror], [onclick], [onload]")).toHaveLength(0);
}

export const AUTH_STATUS_PUBLIC = {
  setupRequired: false,
  registrationMode: "invite",
  publicLexiconRead: true,
} as const;

export const ME_HANA = {
  id: "usr_1",
  username: "hana",
  displayName: "Hana",
  globalRole: "user",
  mustChangePassword: false,
  capabilities: ["lexicon.read"],
  createdAt: "2026-12-13T00:00:00Z",
  updatedAt: "2026-12-13T00:00:00Z",
} as const;

export const UNAUTHORIZED_BODY = {
  code: "auth.unauthorized",
  message: "Authentication required",
} as const;

export const FORBIDDEN_BODY = {
  code: "auth.forbidden",
  message: "Forbidden",
} as const;

export function makeKanjiListItem(
  id: string,
  character: string,
  meaning: string,
  overrides: Partial<KanjiListItem> = {},
): KanjiListItem {
  return {
    id,
    character,
    codepoint: `U+${(character.codePointAt(0) ?? 0).toString(16).toUpperCase()}`,
    strokeCount: 4,
    jlptLevel: 5,
    joyoGrade: 1,
    frequencyRank: 100,
    compositionType: "pictograph",
    kangxiRadicalId: null,
    resolvedLocale: "en",
    createdAt: "2026-12-13T00:00:00Z",
    updatedAt: "2026-12-13T00:00:00Z",
    meanings: [{ text: meaning, isPrimary: true, sortOrder: 0 }],
    readings: [
      { type: "on", reading: "スイ", okurigana: "", isPrimary: true, isJoyo: true, sortOrder: 0 },
    ],
    tags: [],
    ...overrides,
  };
}

export const SAMPLE_KANJI_HIBIKI: KanjiDetail = {
  id: "k_hibiki",
  character: "響",
  codepoint: "U+97FF",
  strokeCount: 20,
  jlptLevel: 1,
  joyoGrade: 8,
  frequencyRank: 1120,
  compositionType: "phono_semantic",
  resolvedLocale: "en",
  meaningMnemonic: rt("Sound returning from the hometown valley."),
  readingMnemonic: rt("Resounds across KYO."),
  etymologyNote: rt("Phono-semantic compound of 郷 (phonetic) and 音 (semantic)."),
  usedInKanjiCount: 2,
  usedInVocabCount: 0,
  createdAt: "2026-12-13T00:00:00Z",
  updatedAt: "2026-12-13T00:00:00Z",
  meanings: [
    { text: "echo", isPrimary: true, sortOrder: 0 },
    { text: "resound", isPrimary: true, sortOrder: 1 },
    { text: "reverberate", isPrimary: false, sortOrder: 2 },
  ],
  readings: [
    { type: "on", reading: "キョウ", okurigana: "", isPrimary: true, isJoyo: true, sortOrder: 0 },
    { type: "kun", reading: "ひび", okurigana: "く", isPrimary: true, isJoyo: true, sortOrder: 0 },
    {
      type: "nanori",
      reading: "おと",
      okurigana: "",
      isPrimary: false,
      isJoyo: false,
      sortOrder: 0,
    },
  ],
  kangxiRadical: {
    id: "rad_oto",
    character: "音",
    slug: "sound",
    name: "Sound",
    kangxiNumber: 180,
  },
  components: [
    {
      componentId: "k_kyo",
      kind: "kanji",
      character: "郷",
      slug: null,
      displayName: "Hometown",
      role: "phonetic",
      position: "kanmuri",
      sortOrder: 0,
    },
    {
      componentId: "rad_oto",
      kind: "radical",
      character: "音",
      slug: "sound",
      displayName: "Sound",
      role: "semantic",
      position: "ashi",
      sortOrder: 1,
    },
  ],
  derivedRadicals: [],
  tags: [{ key: "style", value: "literary" }],
  strokePaths: [],
  translations: {},
};

export const SAMPLE_KANJI_FALLBACK: KanjiDetail = {
  ...SAMPLE_KANJI_HIBIKI,
  id: "k_kurenai",
  character: "紅",
  codepoint: "U+7D05",
  strokeCount: 9,
  jlptLevel: 2,
  joyoGrade: 6,
  frequencyRank: 1450,
  resolvedLocale: "en",
  meaningMnemonic: null,
  readingMnemonic: null,
  etymologyNote: null,
  usedInKanjiCount: 0,
  meanings: [{ text: "crimson", isPrimary: true, sortOrder: 0 }],
  readings: [
    { type: "on", reading: "コウ", okurigana: "", isPrimary: true, isJoyo: true, sortOrder: 0 },
  ],
  components: [],
  derivedRadicals: [],
  tags: [],
};

export const SAMPLE_RADICAL_SANZUI: RadicalDetail = {
  id: "rad_sanzui",
  slug: "three-drop-water",
  character: "氵",
  japaneseName: "さんずい",
  kangxiNumber: 85,
  strokeCount: 3,
  canonicalRadicalId: "rad_mizu",
  positions: ["hen"],
  resolvedLocale: "en",
  name: "Water",
  mnemonic: rt("Three droplets splashing beside a river bank."),
  usedInKanjiCount: 2,
  createdAt: "2026-12-13T00:00:00Z",
  updatedAt: "2026-12-13T00:00:00Z",
  originKanji: {
    id: "k_mizu",
    character: "水",
    strokeCount: 4,
  },
  variants: [],
  tags: [{ key: "element", value: "water" }],
  translations: {},
};

export const SAMPLE_RADICAL_CANONICAL: RadicalDetail = {
  id: "rad_mizu",
  slug: "water",
  character: "水",
  japaneseName: "みず",
  kangxiNumber: 85,
  strokeCount: 4,
  canonicalRadicalId: null,
  positions: ["standalone", "ashi"],
  resolvedLocale: "en",
  name: "Water",
  mnemonic: rt("Flowing river stream."),
  usedInKanjiCount: 1,
  createdAt: "2026-12-13T00:00:00Z",
  updatedAt: "2026-12-13T00:00:00Z",
  variants: [
    {
      id: "rad_sanzui",
      slug: "three-drop-water",
      character: "氵",
      strokeCount: 3,
      japaneseName: "さんずい",
      resolvedLocale: "en",
      name: "Three-drop Water",
      positions: ["hen"],
    },
    {
      id: "rad_shita_mizu",
      slug: "bottom-water",
      character: null,
      strokeCount: 4,
      japaneseName: "したみず",
      resolvedLocale: "en",
      name: "Bottom Water",
      positions: ["ashi"],
    },
  ],
  tags: [],
  translations: {},
};
