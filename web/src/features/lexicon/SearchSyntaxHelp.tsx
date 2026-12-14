import "./SearchSyntaxHelp.css";
import type { LexiconScope } from "@momiji/core/lexicon";
import { useId, useMemo } from "react";
import { useTranslation } from "react-i18next";
import { Icon, Popover, type PopoverAlign, type PopoverPlacement } from "../../ui";

interface SyntaxExample {
  id: string;
  labelKey: string;
  snippet: string;
  scopes: readonly LexiconScope[];
}

const SYNTAX_EXAMPLES: readonly SyntaxExample[] = [
  {
    id: "on",
    labelKey: "search_help.examples.on",
    snippet: "on:ichi",
    scopes: ["all", "kanji"],
  },
  {
    id: "kun",
    labelKey: "search_help.examples.kun",
    snippet: "kun:hito",
    scopes: ["all", "kanji"],
  },
  {
    id: "meaning",
    labelKey: "search_help.examples.meaning",
    snippet: 'meaning:"rising sun"',
    scopes: ["all", "kanji"],
  },
  {
    id: "ja",
    labelKey: "search_help.examples.ja",
    snippet: "ja:sanzui",
    scopes: ["all", "radicals"],
  },
  {
    id: "mnemonic",
    labelKey: "search_help.examples.mnemonic",
    snippet: 'mnemonic:"tree"',
    scopes: ["all", "kanji", "radicals"],
  },
  {
    id: "jlpt",
    labelKey: "search_help.examples.jlpt",
    snippet: "jlpt:n5",
    scopes: ["all", "kanji"],
  },
  {
    id: "strokes",
    labelKey: "search_help.examples.strokes",
    snippet: "strokes:4..8",
    scopes: ["all", "kanji", "radicals"],
  },
  {
    id: "kangxi",
    labelKey: "search_help.examples.kangxi",
    snippet: "kangxi:85",
    scopes: ["all", "radicals"],
  },
  {
    id: "pos",
    labelKey: "search_help.examples.pos",
    snippet: "pos:hen",
    scopes: ["all", "radicals"],
  },
];

/** Appends a syntax snippet cleanly to an existing search query without duplicating trailing tokens. */
export function appendSearchSnippet(currentQuery: string, snippet: string): string {
  const trimmed = currentQuery.trim();
  if (!trimmed) {
    return snippet;
  }
  if (trimmed === snippet || trimmed.endsWith(` ${snippet}`)) {
    return trimmed;
  }
  return `${trimmed} ${snippet}`;
}

export interface SearchSyntaxHelpProps {
  scope: LexiconScope;
  onInsertExample?: (snippet: string) => void;
  placement?: PopoverPlacement;
  align?: PopoverAlign;
  open?: boolean;
  onOpenChange?: (open: boolean) => void;
  className?: string;
}

/** Calm `?` syntax & romaji help disclosure popover for lexicon search inputs and Spotlight. */
export function SearchSyntaxHelp({
  scope,
  onInsertExample,
  placement = "bottom",
  align = "end",
  open,
  onOpenChange,
  className,
}: SearchSyntaxHelpProps) {
  const { t } = useTranslation("lexicon");
  const titleId = useId();

  const examples = useMemo(
    () => SYNTAX_EXAMPLES.filter((item) => item.scopes.includes(scope)),
    [scope],
  );

  return (
    <Popover
      placement={placement}
      align={align}
      open={open}
      onOpenChange={onOpenChange}
      className={className}
    >
      <Popover.Trigger className="search-help-trigger" aria-label={t("search_help.trigger_aria")}>
        <Icon name="help-circle" className="icon-sm" />
      </Popover.Trigger>
      <Popover.Content ariaLabelledBy={titleId} className="search-help-popover">
        {({ close }) => (
          <div className="search-help-body">
            <div className="search-help-head">
              <h3 id={titleId} className="search-help-title">
                {t("search_help.title")}
              </h3>
              <Popover.Close className="search-help-close" aria-label={t("search_help.close")}>
                <Icon name="close" className="icon-sm" />
              </Popover.Close>
            </div>
            <p className="search-help-rule">{t("search_help.kana_rule")}</p>
            <div className="search-help-examples">
              <p className="search-help-examples-heading">{t("search_help.examples_heading")}</p>
              <ul className="search-help-list">
                {examples.map((example) => (
                  <li key={example.id}>
                    <button
                      type="button"
                      className="search-help-chip"
                      onClick={() => {
                        onInsertExample?.(example.snippet);
                        close();
                      }}
                    >
                      <code className="search-help-code">{example.snippet}</code>
                      <span className="search-help-chip-label">{t(example.labelKey)}</span>
                    </button>
                  </li>
                ))}
              </ul>
            </div>
          </div>
        )}
      </Popover.Content>
    </Popover>
  );
}
