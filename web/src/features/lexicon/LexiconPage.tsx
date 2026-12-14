import { buildLexiconPath, type LexiconScope, parseLexiconScope } from "@momiji/core/lexicon";
import { Navigate, useLocation, useSearchParams } from "react-router";
import { KanjiListPage } from "./KanjiListPage";
import { LexiconAllPage } from "./LexiconAllPage";
import { RadicalsListPage } from "./RadicalsListPage";

/**
 * Unified `/lexicon` index view that selects `All`, `Kanji`, or `Radicals`
 * from the canonical `kind` URL query parameter (`kanji`, `radical`, or omitted for `all`).
 */
export function LexiconPage() {
  const [searchParams] = useSearchParams();
  const scope = parseLexiconScope(searchParams);

  switch (scope) {
    case "kanji":
      return <KanjiListPage />;
    case "radicals":
      return <RadicalsListPage />;
    default:
      return <LexiconAllPage />;
  }
}

export interface LexiconListRedirectProps {
  scope: Exclude<LexiconScope, "all">;
}

/** Query-preserving redirect from legacy `/lexicon/kanji` and `/lexicon/radicals` list paths. */
export function LexiconListRedirect({ scope }: LexiconListRedirectProps) {
  const location = useLocation();
  const path = buildLexiconPath(scope, new URLSearchParams(location.search));
  const target = location.hash ? `${path}${location.hash}` : path;
  return <Navigate to={target} replace />;
}
