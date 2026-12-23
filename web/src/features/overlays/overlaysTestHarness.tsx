import type { KanjiDetail, KanjiList, RadicalDetail } from "@momiji/core/api";
import { createI18nInstance } from "@momiji/core/i18n";
import type { ApiRichDoc } from "@momiji/core/overlays";
import { plainTextToRichDoc, type RichDoc } from "@momiji/core/richtext";
import { ApiClientProvider } from "@momiji/react";

export function rt(text: string): ApiRichDoc {
  const doc = plainTextToRichDoc(text);
  if (!doc) {
    throw new Error(`Expected non-empty RichDoc for "${text}"`);
  }
  return doc as unknown as ApiRichDoc;
}

export function rtDoc(text: string): RichDoc {
  const doc = plainTextToRichDoc(text);
  if (!doc) {
    throw new Error(`Expected non-empty RichDoc for "${text}"`);
  }
  return doc;
}

import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render } from "@testing-library/react";
import { HttpResponse, http } from "msw";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter, Route, Routes } from "react-router";
import { expect, vi } from "vitest";
import { apiClient, subscribeAuthError } from "../../lib/api";
import { ToastProvider } from "../../ui";
import { AuthProvider, LexiconAccessGate, RequireAuth } from "../auth";
import {
  KanjiDetailPage,
  LexiconLayout,
  LexiconListRedirect,
  LexiconPage,
  RadicalDetailPage,
} from "../lexicon";
import { BookmarksPage } from "./BookmarksPage";

export function jsonResponse(payload: unknown, status = 200): Response {
  return new Response(JSON.stringify(payload), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

/** Field-specific stored-XSS payloads for overlays; each must render strictly as inert text. */
export const OVERLAY_XSS = {
  note: '<img src=x onerror=alert("note")>',
  meaningMnemonic: '<script>alert("meaningMnemonic")</script>',
  readingMnemonic: '<svg onload=alert("readingMnemonic")>',
  synonym: '<img src=x onerror=alert("synonym")>',
  tag: '<img src=x onerror=alert("tag")>',
  styled: '<span style="color:red">styled</span>',
} as const;

/** Asserts no injected markup (img/script/event handlers) and no inline `style` attributes (strict CSP). */
export function expectNoInjectedMarkup(root: ParentNode = document.body): void {
  expect(root.querySelector('img[src="x"]')).toBeNull();
  expect(root.querySelector("script")).toBeNull();
  expect(root.querySelector("[onerror]")).toBeNull();
  expect(root.querySelector("[onload]")).toBeNull();
  expect(root.querySelector("[style]")).toBeNull();
}

export function mswOverlayAuthHandlers() {
  return [
    http.get("*/api/v1/auth/status", () =>
      HttpResponse.json({
        setupRequired: false,
        registrationMode: "invite",
        publicLexiconRead: false,
      }),
    ),
    http.get("*/api/v1/me", () =>
      HttpResponse.json({
        id: "usr_1",
        username: "hana",
        displayName: "Hana",
        globalRole: "user",
        mustChangePassword: false,
        capabilities: ["lexicon.read"],
        createdAt: "2026-12-13T00:00:00Z",
        updatedAt: "2026-12-13T00:00:00Z",
      }),
    ),
  ];
}

export function mswOverlayApiError(status: 401 | 403, code: string) {
  return HttpResponse.json({ code, message: "Denied" }, { status });
}

function createMemoryStorage(): Storage {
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

export function installOverlayTestEnvironment() {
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
      matches: false,
      media: query,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
    })),
  });
}

export const SAMPLE_KANJI_SAKURA: KanjiDetail = {
  id: "k_sakura",
  character: "桜",
  codepoint: "U+685C",
  strokeCount: 10,
  jlptLevel: 2,
  joyoGrade: 5,
  frequencyRank: 900,
  compositionType: "phono_semantic",
  resolvedLocale: "en",
  meaningMnemonic: rt("Canonical meaning mnemonic."),
  readingMnemonic: rt("Canonical reading mnemonic."),
  etymologyNote: null,
  usedInKanjiCount: 0,
  usedInVocabCount: 0,
  createdAt: "2026-12-13T00:00:00Z",
  updatedAt: "2026-12-13T00:00:00Z",
  meanings: [{ text: "cherry blossom", isPrimary: true, sortOrder: 0 }],
  readings: [
    { type: "on", reading: "オウ", okurigana: "", isPrimary: true, isJoyo: true, sortOrder: 0 },
    { type: "kun", reading: "さくら", okurigana: "", isPrimary: true, isJoyo: true, sortOrder: 0 },
    { type: "nanori", reading: "さ", okurigana: "", isPrimary: false, isJoyo: false, sortOrder: 0 },
  ],
  components: [],
  derivedRadicals: [],
  tags: [],
  strokePaths: [],
  translations: {},
};

export const SAMPLE_RADICAL_KI: RadicalDetail = {
  id: "rad_ki",
  slug: "tree",
  character: "木",
  japaneseName: "き",
  kangxiNumber: 75,
  strokeCount: 4,
  canonicalRadicalId: null,
  positions: ["hen"],
  resolvedLocale: "en",
  name: "Tree",
  mnemonic: rt("Four branches of a tree."),
  tags: [],
  variants: [],
  usedInKanjiCount: 0,
  translations: {},
  createdAt: "2026-12-13T00:00:00Z",
  updatedAt: "2026-12-13T00:00:00Z",
};

export const SAMPLE_KANJI_LIST: KanjiList = {
  total: 2,
  items: [
    {
      id: "k_sakura",
      character: "桜",
      codepoint: "U+685C",
      strokeCount: 10,
      jlptLevel: 2,
      joyoGrade: 5,
      frequencyRank: 900,
      compositionType: "phono_semantic",
      kangxiRadicalId: "rad_ki",
      resolvedLocale: "en",
      createdAt: "2026-12-13T00:00:00Z",
      updatedAt: "2026-12-13T00:00:00Z",
      meanings: [{ text: "cherry blossom", isPrimary: true, sortOrder: 0 }],
      readings: [
        { type: "on", reading: "オウ", okurigana: "", isPrimary: true, isJoyo: true, sortOrder: 0 },
      ],
      tags: [],
    },
    {
      id: "k_mizu",
      character: "水",
      codepoint: "U+6C34",
      strokeCount: 4,
      jlptLevel: 5,
      joyoGrade: 1,
      frequencyRank: 120,
      compositionType: "pictograph",
      kangxiRadicalId: "rad_mizu",
      resolvedLocale: "en",
      createdAt: "2026-12-13T00:00:00Z",
      updatedAt: "2026-12-13T00:00:00Z",
      meanings: [{ text: "water", isPrimary: true, sortOrder: 0 }],
      readings: [
        { type: "on", reading: "スイ", okurigana: "", isPrimary: true, isJoyo: true, sortOrder: 0 },
      ],
      tags: [],
    },
  ],
};

export async function renderOverlayRoutes(initialEntry: string) {
  const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
  const qc = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });

  return render(
    <I18nextProvider i18n={i18n}>
      <QueryClientProvider client={qc}>
        <MemoryRouter initialEntries={[initialEntry]}>
          <ToastProvider>
            <ApiClientProvider client={apiClient}>
              <AuthProvider subscribeAuthError={subscribeAuthError}>
                <Routes>
                  <Route element={<LexiconAccessGate />}>
                    <Route path="/lexicon" element={<LexiconLayout />}>
                      <Route index element={<LexiconPage />} />
                      <Route path="kanji" element={<LexiconListRedirect scope="kanji" />} />
                      <Route path="kanji/:kanjiId" element={<KanjiDetailPage />} />
                      <Route path="radicals" element={<LexiconListRedirect scope="radicals" />} />
                      <Route path="radicals/:radicalId" element={<RadicalDetailPage />} />
                    </Route>
                  </Route>
                  <Route element={<RequireAuth />}>
                    <Route path="/bookmarks" element={<BookmarksPage />} />
                  </Route>
                </Routes>
              </AuthProvider>
            </ApiClientProvider>
          </ToastProvider>
        </MemoryRouter>
      </QueryClientProvider>
    </I18nextProvider>,
  );
}
