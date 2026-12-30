import type { LocaleCode } from "@momiji/core/i18n";
import type { MDXProps } from "mdx/types";
import { type ComponentType, type LazyExoticComponent, lazy } from "react";
import type { IconName } from "../../ui";

export type GuideSlug =
  "deck-authoring" | "study-and-practice" | "srs-and-scheduling" | "lexicon-search";

export interface GuideSectionMeta {
  readonly id: string;
  readonly labelKey: string;
}

export interface GuideDefinition {
  readonly slug: GuideSlug;
  readonly icon: IconName;
  readonly i18nKey:
    | "deck_authoring"
    | "study_and_practice"
    | "srs_and_scheduling"
    | "lexicon_search";
  readonly sections: readonly GuideSectionMeta[];
  readonly loaders: Record<LocaleCode, () => Promise<{ default: ComponentType<MDXProps> }>>;
}

export const GUIDES: readonly GuideDefinition[] = [
  {
    slug: "deck-authoring",
    icon: "layers",
    i18nKey: "deck_authoring",
    sections: [
      { id: "why-momiji", labelKey: "items.deck_authoring.sections.why_momiji" },
      { id: "anchor-reading", labelKey: "items.deck_authoring.sections.anchor_reading" },
      { id: "vocab-curation", labelKey: "items.deck_authoring.sections.vocab_curation" },
      { id: "mnemonic-craft", labelKey: "items.deck_authoring.sections.mnemonic_craft" },
      { id: "course-trees", labelKey: "items.deck_authoring.sections.course_trees" },
      { id: "workbench-workflow", labelKey: "items.deck_authoring.sections.workbench_workflow" },
      {
        id: "overlays-and-locales",
        labelKey: "items.deck_authoring.sections.overlays_and_locales",
      },
    ],
    loaders: {
      en: () => import("./content/en/deck-authoring.mdx"),
      de: () => import("./content/de/deck-authoring.mdx"),
    },
  },
  {
    slug: "study-and-practice",
    icon: "flip-card",
    i18nKey: "study_and_practice",
    sections: [
      { id: "entity-system", labelKey: "items.study_and_practice.sections.entity_system" },
      { id: "card-types", labelKey: "items.study_and_practice.sections.card_types" },
      { id: "interactive-cards", labelKey: "items.study_and_practice.sections.interactive_cards" },
      {
        id: "grading-and-strictness",
        labelKey: "items.study_and_practice.sections.grading_and_strictness",
      },
      { id: "escape-hatches", labelKey: "items.study_and_practice.sections.escape_hatches" },
      { id: "personal-aids", labelKey: "items.study_and_practice.sections.personal_aids" },
    ],
    loaders: {
      en: () => import("./content/en/study-and-practice.mdx"),
      de: () => import("./content/de/study-and-practice.mdx"),
    },
  },
  {
    slug: "srs-and-scheduling",
    icon: "sliders",
    i18nKey: "srs_and_scheduling",
    sections: [
      { id: "how-srs-works", labelKey: "items.srs_and_scheduling.sections.how_srs_works" },
      {
        id: "grading-and-ratings",
        labelKey: "items.srs_and_scheduling.sections.grading_and_ratings",
      },
      {
        id: "everyday-questions",
        labelKey: "items.srs_and_scheduling.sections.everyday_questions",
      },
      { id: "safe-to-customize", labelKey: "items.srs_and_scheduling.sections.safe_to_customize" },
      { id: "leave-at-defaults", labelKey: "items.srs_and_scheduling.sections.leave_at_defaults" },
      { id: "deck-overrides", labelKey: "items.srs_and_scheduling.sections.deck_overrides" },
    ],
    loaders: {
      en: () => import("./content/en/srs-and-scheduling.mdx"),
      de: () => import("./content/de/srs-and-scheduling.mdx"),
    },
  },
  {
    slug: "lexicon-search",
    icon: "search",
    i18nKey: "lexicon_search",
    sections: [
      { id: "quick-basics", labelKey: "items.lexicon_search.sections.quick_basics" },
      { id: "filter-prefixes", labelKey: "items.lexicon_search.sections.filter_prefixes" },
      { id: "spotlight-shortcuts", labelKey: "items.lexicon_search.sections.spotlight_shortcuts" },
      { id: "try-queries", labelKey: "items.lexicon_search.sections.try_queries" },
    ],
    loaders: {
      en: () => import("./content/en/lexicon-search.mdx"),
      de: () => import("./content/de/lexicon-search.mdx"),
    },
  },
];

export function findGuideBySlug(slug: string | undefined): GuideDefinition | undefined {
  if (!slug) {
    return undefined;
  }
  return GUIDES.find((guide) => guide.slug === slug);
}

export function getAdjacentGuides(slug: GuideSlug): {
  previous: GuideDefinition | null;
  next: GuideDefinition | null;
} {
  const index = GUIDES.findIndex((guide) => guide.slug === slug);
  if (index === -1) {
    return { previous: null, next: null };
  }
  return {
    previous: index > 0 ? (GUIDES[index - 1] ?? null) : null,
    next: index < GUIDES.length - 1 ? (GUIDES[index + 1] ?? null) : null,
  };
}

const lazyGuideCache = new Map<string, LazyExoticComponent<ComponentType<MDXProps>>>();

/** Returns a stable cached React.lazy component for the given guide slug and locale. */
export function getLazyGuideComponent(
  guide: GuideDefinition,
  locale: LocaleCode,
): LazyExoticComponent<ComponentType<MDXProps>> {
  const resolvedLocale: LocaleCode = locale in guide.loaders ? locale : "en";
  const cacheKey = `${resolvedLocale}:${guide.slug}`;
  const cached = lazyGuideCache.get(cacheKey);
  if (cached) {
    return cached;
  }
  const component = lazy(guide.loaders[resolvedLocale]);
  lazyGuideCache.set(cacheKey, component);
  return component;
}
