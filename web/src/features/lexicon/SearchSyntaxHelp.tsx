import "./SearchSyntaxHelp.css";
import { appendSearchSnippet, type LexiconScope } from "@momiji/core/lexicon";
import { Fragment, type ReactNode, useId, useMemo } from "react";
import { Trans, useTranslation } from "react-i18next";
import { Link, useInRouterContext } from "react-router";
import { Divider, Icon, Popover, type PopoverAlign, type PopoverPlacement } from "../../ui";

export { appendSearchSnippet };

type FilterValueHint =
  { kind: "tokens"; tokens: readonly string[] } | { kind: "jlpt" } | { kind: "strokes" };

interface FilterReferenceItem {
  id: string;
  prefix: string;
  descriptionKey: string;
  aliases?: readonly string[];
  values?: FilterValueHint;
}

interface FilterReferenceGroup {
  id: string;
  headingKey: string;
  items: readonly FilterReferenceItem[];
}

const SHARED_FILTERS: readonly FilterReferenceItem[] = [
  {
    id: "mnemonic",
    prefix: "mnemonic:",
    descriptionKey: "search_help.filters.mnemonic",
  },
  {
    id: "tag",
    prefix: "tag:",
    descriptionKey: "search_help.filters.tag",
  },
  {
    id: "strokes",
    prefix: "strokes:",
    descriptionKey: "search_help.filters.strokes",
    values: { kind: "strokes" },
  },
];

const KANJI_FILTERS: readonly FilterReferenceItem[] = [
  {
    id: "on",
    prefix: "on:",
    descriptionKey: "search_help.filters.on",
  },
  {
    id: "kun",
    prefix: "kun:",
    descriptionKey: "search_help.filters.kun",
  },
  {
    id: "nanori",
    prefix: "nanori:",
    descriptionKey: "search_help.filters.nanori",
  },
  {
    id: "reading",
    prefix: "reading:",
    aliases: ["r:"],
    descriptionKey: "search_help.filters.reading",
  },
  {
    id: "meaning",
    prefix: "meaning:",
    aliases: ["m:"],
    descriptionKey: "search_help.filters.meaning",
  },
  {
    id: "etymology",
    prefix: "etymology:",
    aliases: ["ety:"],
    descriptionKey: "search_help.filters.etymology",
  },
  {
    id: "jlpt",
    prefix: "jlpt:",
    descriptionKey: "search_help.filters.jlpt",
    values: { kind: "jlpt" },
  },
  {
    id: "grade",
    prefix: "grade:",
    descriptionKey: "search_help.filters.grade",
    values: { kind: "tokens", tokens: ["1–6", "8"] },
  },
  {
    id: "type",
    prefix: "type:",
    aliases: ["comp:"],
    descriptionKey: "search_help.filters.type",
    values: {
      kind: "tokens",
      tokens: [
        "pictograph",
        "ideograph",
        "compound_ideograph",
        "phono_semantic",
        "derivative",
        "borrowing",
      ],
    },
  },
];

const RADICAL_FILTERS: readonly FilterReferenceItem[] = [
  {
    id: "name",
    prefix: "name:",
    descriptionKey: "search_help.filters.name",
  },
  {
    id: "ja",
    prefix: "ja:",
    aliases: ["reading:", "r:"],
    descriptionKey: "search_help.filters.ja",
  },
  {
    id: "slug",
    prefix: "slug:",
    descriptionKey: "search_help.filters.slug",
  },
  {
    id: "kangxi",
    prefix: "kangxi:",
    descriptionKey: "search_help.filters.kangxi",
    values: { kind: "tokens", tokens: ["1–214"] },
  },
  {
    id: "pos",
    prefix: "pos:",
    aliases: ["position:"],
    descriptionKey: "search_help.filters.pos",
    values: {
      kind: "tokens",
      tokens: ["hen", "tsukuri", "kanmuri", "ashi", "tare", "nyou", "kamae", "standalone"],
    },
  },
];

const VOCAB_FILTERS: readonly FilterReferenceItem[] = [
  {
    id: "vocab-reading",
    prefix: "reading:",
    aliases: ["r:"],
    descriptionKey: "search_help.filters.reading",
  },
  {
    id: "vocab-meaning",
    prefix: "meaning:",
    aliases: ["m:"],
    descriptionKey: "search_help.filters.meaning",
  },
  {
    id: "vocab-pos",
    prefix: "pos:",
    descriptionKey: "search_help.filters.vocab_pos",
    values: {
      kind: "tokens",
      tokens: ["noun", "verb", "i_adjective", "na_adjective", "adverb", "expression"],
    },
  },
  {
    id: "vocab-jlpt",
    prefix: "jlpt:",
    descriptionKey: "search_help.filters.jlpt",
    values: { kind: "jlpt" },
  },
  {
    id: "vocab-tag",
    prefix: "tag:",
    descriptionKey: "search_help.filters.tag",
  },
  {
    id: "vocab-mnemonic",
    prefix: "mnemonic:",
    descriptionKey: "search_help.filters.mnemonic",
  },
];

function buildGroupsForScope(scope: LexiconScope): readonly FilterReferenceGroup[] {
  if (scope === "kanji") {
    return [
      {
        id: "kanji",
        headingKey: "search_help.groups.kanji",
        items: [...KANJI_FILTERS, ...SHARED_FILTERS],
      },
    ];
  }
  if (scope === "radicals") {
    return [
      {
        id: "radicals",
        headingKey: "search_help.groups.radicals",
        items: [...RADICAL_FILTERS, ...SHARED_FILTERS],
      },
    ];
  }
  if (scope === "vocab") {
    return [
      {
        id: "vocab",
        headingKey: "search_help.groups.vocab",
        items: VOCAB_FILTERS,
      },
    ];
  }
  return [
    {
      id: "shared",
      headingKey: "search_help.groups.shared",
      items: SHARED_FILTERS,
    },
    {
      id: "kanji",
      headingKey: "search_help.groups.kanji",
      items: KANJI_FILTERS,
    },
    {
      id: "radicals",
      headingKey: "search_help.groups.radicals",
      items: RADICAL_FILTERS,
    },
  ];
}

function renderValueHint(hint: FilterValueHint, scope: LexiconScope): ReactNode {
  if (hint.kind === "tokens") {
    return hint.tokens.map((token, idx) => (
      <Fragment key={token}>
        {idx > 0 ? ", " : null}
        <code className="search-help-inline-code">{token}</code>
      </Fragment>
    ));
  }

  if (hint.kind === "jlpt") {
    return (
      <Trans
        i18nKey="lexicon:search_help.filters.jlpt_values"
        components={{
          num: <code className="search-help-inline-code">1–5</code>,
          n: <code className="search-help-inline-code">n1–n5</code>,
        }}
      />
    );
  }

  if (scope === "radicals") {
    return (
      <Trans
        i18nKey="lexicon:search_help.filters.strokes_values_radicals"
        components={{
          exact: <code className="search-help-inline-code">1–32</code>,
        }}
      />
    );
  }

  const strokesKey =
    scope === "kanji"
      ? "lexicon:search_help.filters.strokes_values_kanji"
      : "lexicon:search_help.filters.strokes_values_all";

  return (
    <Trans
      i18nKey={strokesKey}
      components={{
        exact: <code className="search-help-inline-code">4</code>,
        range: <code className="search-help-inline-code">4..8</code>,
        min: <code className="search-help-inline-code">&gt;=4</code>,
        max: <code className="search-help-inline-code">&lt;=8</code>,
      }}
    />
  );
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

/** Calm `?` syntax, romaji & filter reference popover for lexicon search inputs and Spotlight. */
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
  const inRouter = useInRouterContext();

  const groups = useMemo(() => buildGroupsForScope(scope), [scope]);

  return (
    <Popover
      placement={placement}
      align={align}
      open={open}
      onOpenChange={onOpenChange}
      className={className}
    >
      <Popover.Trigger
        className="btn btn-secondary btn-icon search-help-trigger"
        aria-label={t("search_help.trigger_aria")}
      >
        <Icon name="help-circle" className="icon-sm" />
      </Popover.Trigger>
      <Popover.Content ariaLabelledBy={titleId} className="search-help-popover">
        {({ close }) => (
          <div className="search-help-body">
            <div className="search-help-head">
              <h2 id={titleId} className="search-help-title">
                {t("search_help.title")}
              </h2>
              <Popover.Close
                className="btn btn-ghost btn-icon search-help-close"
                aria-label={t("search_help.close")}
              >
                <Icon name="close" className="icon-sm" />
              </Popover.Close>
            </div>
            <Divider variant="inset" spacing="none" />
            <div className="search-help-content">
              <div className="search-help-rules">
                <p className="search-help-rule">{t("search_help.kana_rule")}</p>
                <p className="search-help-rule">
                  <Trans
                    i18nKey="lexicon:search_help.syntax_rule"
                    components={{
                      quote: <code className="search-help-inline-code" />,
                      range: <code className="search-help-inline-code">4..8</code>,
                      min: <code className="search-help-inline-code">&gt;=4</code>,
                      max: <code className="search-help-inline-code">&lt;=8</code>,
                    }}
                  />
                </p>
                {onInsertExample ? (
                  <p className="search-help-hint">{t("search_help.insert_hint")}</p>
                ) : null}
              </div>

              <Divider variant="inset" spacing="none" />

              <div className="search-help-groups">
                {groups.map((group) => (
                  <section key={group.id} className="search-help-group">
                    <h3 className="field-kicker search-help-group-heading">
                      {t(group.headingKey)}
                    </h3>
                    <dl className="search-help-dl">
                      {group.items.map((item) => (
                        <div key={item.id} className="search-help-row">
                          <dt className="search-help-term">
                            <button
                              type="button"
                              className="search-help-key"
                              aria-label={t("search_help.insert_filter_aria", {
                                prefix: item.prefix,
                              })}
                              onClick={() => {
                                onInsertExample?.(item.prefix);
                                close();
                              }}
                            >
                              <code>{item.prefix}</code>
                            </button>
                          </dt>
                          <dd className="search-help-desc">
                            <div className="search-help-desc-line">
                              <span className="search-help-desc-text">
                                {t(item.descriptionKey)}
                              </span>
                              {item.aliases && item.aliases.length > 0 ? (
                                <span className="search-help-aliases">
                                  ({t("search_help.alias", { count: item.aliases.length })}{" "}
                                  {item.aliases.map((alias, idx) => (
                                    <Fragment key={alias}>
                                      {idx > 0 ? ", " : null}
                                      <code className="search-help-inline-code">{alias}</code>
                                    </Fragment>
                                  ))}
                                  )
                                </span>
                              ) : null}
                            </div>
                            {item.values ? (
                              <div className="search-help-values">
                                {renderValueHint(item.values, scope)}
                              </div>
                            ) : null}
                          </dd>
                        </div>
                      ))}
                    </dl>
                  </section>
                ))}
              </div>
              <Divider variant="inset" spacing="none" />
              <div className="search-help-footer">
                {inRouter ? (
                  <Link
                    to="/guides/lexicon-search"
                    className="search-help-guide-link"
                    onClick={close}
                  >
                    <Icon name="book-open" className="icon-sm" />
                    <span>{t("search_help.full_guide_link")}</span>
                  </Link>
                ) : (
                  <a
                    href="/guides/lexicon-search"
                    className="search-help-guide-link"
                    onClick={close}
                  >
                    <Icon name="book-open" className="icon-sm" />
                    <span>{t("search_help.full_guide_link")}</span>
                  </a>
                )}
              </div>
            </div>
          </div>
        )}
      </Popover.Content>
    </Popover>
  );
}
