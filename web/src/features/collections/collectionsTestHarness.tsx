import "@testing-library/jest-dom/vitest";
import type {
  CollectionDetailDTO,
  CollectionItemDTO,
  CollectionSummaryDTO,
} from "@momiji/core/api";
import { createI18nInstance } from "@momiji/core/i18n";
import { ApiClientProvider } from "@momiji/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render } from "@testing-library/react";
import type { ReactElement } from "react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { MemoryRouter, Route, Routes, useLocation } from "react-router";
import { vi } from "vitest";
import { apiClient, subscribeAuthError } from "../../lib/api";
import { ToastProvider } from "../../ui";
import { AuthProvider, RequireAuth } from "../auth";
import { CollectionEditPage } from "./CollectionEditPage";
import { CollectionsHubPage } from "./CollectionsHubPage";
import { CollectionViewPage } from "./CollectionViewPage";

export function jsonResponse(payload: unknown, status = 200): Response {
  return new Response(JSON.stringify(payload), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

export function installCollectionsMatchMediaStub(): void {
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

export function makeSummary(overrides: Partial<CollectionSummaryDTO> = {}): CollectionSummaryDTO {
  return {
    id: "col_root",
    title: "JLPT N5 Foundation",
    description: "Core beginner path",
    visibility: "published",
    publishedAt: "2026-12-13T00:00:00Z",
    owner: { id: "usr_1", username: "hana", displayName: "Hana Sato" },
    myRole: "",
    isSubscribed: false,
    itemCount: 48,
    childCount: 4,
    subscriberCount: 3,
    settings: {
      defaultIncludeComponents: "none",
      defaultSkipEarlierItems: true,
      learnerOverlayPolicy: {
        allowOverlays: true,
        allowReadings: true,
        allowMeanings: true,
        allowMnemonics: true,
      },
    },
    effectiveSettings: {
      defaultIncludeComponents: "none",
      defaultSkipEarlierItems: true,
      learnerOverlayPolicy: {
        allowOverlays: true,
        allowReadings: true,
        allowMeanings: true,
        allowMnemonics: true,
      },
    },
    permissions: {
      canEdit: true,
      canDelete: true,
      canManageMembers: true,
      canChangeVisibility: true,
      canSubscribe: false,
      canClone: true,
    },
    createdAt: "2026-12-13T00:00:00Z",
    updatedAt: "2026-12-13T09:00:00Z",
    ...overrides,
  };
}

export function makeDetail(overrides: Partial<CollectionDetailDTO> = {}): CollectionDetailDTO {
  return {
    id: "col_root",
    title: "JLPT N5 Foundation",
    description: "Core beginner path",
    visibility: "private",
    publishedAt: null,
    owner: { id: "usr_1", username: "hana", displayName: "Hana Sato" },
    myRole: "",
    isSubscribed: false,
    applyPersonalOverlays: true,
    parentId: null,
    depth: 0,
    position: null,
    ancestors: [],
    itemCount: 1,
    totalItemCount: 3,
    childCount: 2,
    totalChildCount: 2,
    earlierCollectionCount: 0,
    subscriberCount: 0,
    children: [
      {
        id: "col_child_1",
        title: "Nature Radicals",
        description: "Elements",
        position: 0,
        itemCount: 1,
        totalItemCount: 1,
        childCount: 0,
        settings: {
          defaultIncludeComponents: null,
          defaultSkipEarlierItems: null,
          learnerOverlayPolicy: {
            allowOverlays: null,
            allowReadings: null,
            allowMeanings: null,
            allowMnemonics: null,
          },
        },
        effectiveSettings: {
          defaultIncludeComponents: "none",
          defaultSkipEarlierItems: true,
          learnerOverlayPolicy: {
            allowOverlays: true,
            allowReadings: true,
            allowMeanings: true,
            allowMnemonics: true,
          },
        },
        updatedAt: "2026-12-13T09:00:00Z",
      },
      {
        id: "col_child_2",
        title: "Motion Kanji",
        description: "",
        position: 1,
        itemCount: 1,
        totalItemCount: 1,
        childCount: 0,
        settings: {
          defaultIncludeComponents: null,
          defaultSkipEarlierItems: null,
          learnerOverlayPolicy: {
            allowOverlays: null,
            allowReadings: null,
            allowMeanings: null,
            allowMnemonics: null,
          },
        },
        effectiveSettings: {
          defaultIncludeComponents: "none",
          defaultSkipEarlierItems: true,
          learnerOverlayPolicy: {
            allowOverlays: true,
            allowReadings: true,
            allowMeanings: true,
            allowMnemonics: true,
          },
        },
        updatedAt: "2026-12-13T09:00:00Z",
      },
    ],
    settings: {
      defaultIncludeComponents: "none",
      defaultSkipEarlierItems: true,
      learnerOverlayPolicy: {
        allowOverlays: true,
        allowReadings: true,
        allowMeanings: true,
        allowMnemonics: true,
      },
    },
    effectiveSettings: {
      defaultIncludeComponents: "none",
      defaultSkipEarlierItems: true,
      learnerOverlayPolicy: {
        allowOverlays: true,
        allowReadings: true,
        allowMeanings: true,
        allowMnemonics: true,
      },
    },
    permissions: {
      canEdit: true,
      canDelete: true,
      canManageMembers: true,
      canChangeVisibility: true,
      canSubscribe: false,
      canClone: true,
    },
    createdAt: "2026-12-13T00:00:00Z",
    updatedAt: "2026-12-13T09:00:00Z",
    ...overrides,
  };
}

export function makeItem(overrides: Partial<CollectionItemDTO> = {}): CollectionItemDTO {
  return {
    position: 0,
    note: "Spring tree",
    createdAt: "2026-12-13T08:00:00Z",
    updatedAt: "2026-12-13T09:00:00Z",
    entry: {
      id: "k_sakura",
      kind: "kanji",
      character: "桜",
      slug: null,
      displayName: "cherry blossom",
      strokeCount: 10,
      jlptLevel: 2,
      positions: [],
      meanings: [{ text: "cherry blossom", isPrimary: true, sortOrder: 0 }],
      readings: [
        { type: "on", reading: "オウ", okurigana: "", isPrimary: true, isJoyo: true, sortOrder: 0 },
        {
          type: "kun",
          reading: "さくら",
          okurigana: "",
          isPrimary: true,
          isJoyo: true,
          sortOrder: 1,
        },
      ],
    },
    overlaySummary: {
      hasOverlay: true,
      activeReadingCount: 1,
      totalReadingCount: 2,
      customReadings: [
        { readingType: "kun", reading: "はな", okurigana: "びら", isPrimary: false, sortOrder: 0 },
      ],
      hasMnemonic: false,
      hasNote: true,
    },
    ...overrides,
  };
}

function LocationProbe() {
  const location = useLocation();
  return <output data-testid="router-location">{`${location.pathname}${location.search}`}</output>;
}

export async function renderDecksRoutes(initialEntry: string) {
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
                <LocationProbe />
                <Routes>
                  <Route element={<RequireAuth />}>
                    <Route path="/decks" element={<CollectionsHubPage />} />
                    <Route path="/decks/:collectionId" element={<CollectionViewPage />} />
                    <Route path="/decks/:collectionId/edit" element={<CollectionEditPage />} />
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

export async function renderCollectionsHarness(
  ui: ReactElement,
  { withRouter = false }: { withRouter?: boolean } = {},
) {
  const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });

  const wrap = (node: ReactElement) => {
    const content = withRouter ? <MemoryRouter>{node}</MemoryRouter> : node;
    return (
      <I18nextProvider i18n={i18n}>
        <QueryClientProvider client={queryClient}>
          <ToastProvider>
            <ApiClientProvider client={apiClient}>{content}</ApiClientProvider>
          </ToastProvider>
        </QueryClientProvider>
      </I18nextProvider>
    );
  };

  const result = render(wrap(ui));
  return {
    ...result,
    i18n,
    queryClient,
    rerenderWithHarness: (nextUi: ReactElement) => result.rerender(wrap(nextUi)),
  };
}
