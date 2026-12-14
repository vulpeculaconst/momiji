import "./SpotlightDialog.css";
import type { KanjiListItem, RadicalListItem } from "@momiji/core/api";
import { isSupportedLocale, type LocaleCode, resolveApiErrorTranslation } from "@momiji/core/i18n";
import { formatReadingDisplay, groupKanjiReadings, splitKanjiMeanings } from "@momiji/core/lexicon";
import { isImeComposingEvent } from "@momiji/core/shortcuts";
import { useInfiniteQuery } from "@tanstack/react-query";
import {
  type KeyboardEvent as ReactKeyboardEvent,
  type PointerEvent as ReactPointerEvent,
  useCallback,
  useEffect,
  useId,
  useMemo,
  useRef,
  useState,
} from "react";
import { useTranslation } from "react-i18next";
import { useNavigate } from "react-router";
import { apiClient } from "../../lib/api";
import { useShortcut } from "../../lib/shortcuts";
import { Icon } from "../../ui";
import { useOptionalAuth } from "../auth";
import { FallenLeavesIllustration } from "../lexicon/components";
import { appendSearchSnippet, SearchSyntaxHelp } from "../lexicon/SearchSyntaxHelp";

export interface SpotlightDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

type SpotlightOption =
  | {
      id: string;
      kind: "kanji";
      to: string;
      item: KanjiListItem;
    }
  | {
      id: string;
      kind: "radical";
      to: string;
      item: RadicalListItem;
    }
  | {
      id: string;
      kind: "action";
      to: string;
      label: string;
    };

const EMPTY_KANJI_ITEMS: readonly KanjiListItem[] = [];
const EMPTY_RADICAL_ITEMS: readonly RadicalListItem[] = [];
const SUBSEQUENT_PAGE_LIMIT = 10;

function formatKanjiSubtitle(item: KanjiListItem): string {
  const grouped = groupKanjiReadings(item.readings);
  const parts: string[] = [];
  for (const reading of grouped.on.slice(0, 2)) {
    parts.push(formatReadingDisplay(reading));
  }
  for (const reading of grouped.kun.slice(0, 2)) {
    parts.push(formatReadingDisplay(reading));
  }
  return parts.join(" · ");
}

function formatKanjiTitle(item: KanjiListItem): string {
  const { primary, secondary } = splitKanjiMeanings(item.meanings);
  const meanings = primary.length > 0 ? primary : secondary;
  return meanings
    .slice(0, 3)
    .map((m) => m.text)
    .join(", ");
}

function isOutsideDialog(
  event: ReactPointerEvent<HTMLDialogElement>,
  dialog: HTMLDialogElement | null,
): boolean {
  if (!dialog || event.target !== dialog) {
    return false;
  }
  const rect = dialog.getBoundingClientRect();
  if (rect.width === 0 && rect.height === 0) {
    return true;
  }
  return (
    event.clientX < rect.left ||
    event.clientX > rect.right ||
    event.clientY < rect.top ||
    event.clientY > rect.bottom
  );
}

export function SpotlightDialog({ open, onOpenChange }: SpotlightDialogProps) {
  const { t, i18n } = useTranslation(["common", "lexicon"]);
  const navigate = useNavigate();
  const auth = useOptionalAuth();
  const canAccessPersonal = Boolean(auth?.user && !auth.user.mustChangePassword);

  const titleId = useId();
  const inputId = useId();
  const listboxId = useId();
  const kanjiGroupId = useId();
  const radicalsGroupId = useId();

  const dialogRef = useRef<HTMLDialogElement | null>(null);
  const inputRef = useRef<HTMLInputElement | null>(null);
  const optionRefs = useRef(new Map<string, HTMLButtonElement>());
  const previousFocusRef = useRef<HTMLElement | null>(null);
  const pointerDownOutsideRef = useRef(false);

  const [query, setQuery] = useState("");
  const [debouncedQuery, setDebouncedQuery] = useState("");
  const [activeIndex, setActiveIndex] = useState(0);
  const [helpOpen, setHelpOpen] = useState(false);

  const locale: LocaleCode = isSupportedLocale(i18n.resolvedLanguage)
    ? i18n.resolvedLanguage
    : "en";
  const trimmedQuery = query.trim();
  const initialLimit = debouncedQuery ? 6 : 4;

  const closeDialog = useCallback(() => {
    setHelpOpen(false);
    onOpenChange(false);
  }, [onOpenChange]);

  useShortcut({
    id: "spotlight.toggle",
    binding: "Mod+K",
    scope: "global",
    allowInInputs: true,
    allowInDialog: open,
    handler: () => {
      onOpenChange(!open);
    },
  });

  useShortcut({
    id: "spotlight.close",
    binding: "Escape",
    scope: "dialog",
    allowInInputs: true,
    enabled: open && !helpOpen,
    handler: closeDialog,
  });

  useEffect(() => {
    if (!open) {
      setQuery("");
      setDebouncedQuery("");
      setActiveIndex(0);
      setHelpOpen(false);
      return;
    }

    if (!trimmedQuery) {
      setDebouncedQuery("");
      return;
    }

    const timer = window.setTimeout(() => {
      setDebouncedQuery(trimmedQuery);
    }, 180);

    return () => {
      window.clearTimeout(timer);
    };
  }, [open, trimmedQuery]);

  useEffect(() => {
    const dialog = dialogRef.current;
    if (!dialog) {
      return;
    }

    if (open) {
      if (!dialog.open) {
        previousFocusRef.current =
          document.activeElement instanceof HTMLElement ? document.activeElement : null;
        if (typeof dialog.showModal === "function") {
          dialog.showModal();
        } else {
          dialog.setAttribute("open", "");
        }
      }
      inputRef.current?.focus();
    } else if (dialog.open) {
      if (typeof dialog.close === "function") {
        dialog.close();
      } else {
        dialog.removeAttribute("open");
      }
      const prev = previousFocusRef.current;
      previousFocusRef.current = null;
      if (prev?.isConnected) {
        queueMicrotask(() => prev.focus());
      }
    }
  }, [open]);

  const kanjiQuery = useInfiniteQuery({
    queryKey: ["spotlight", "kanji", locale, debouncedQuery, initialLimit],
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam, signal }) =>
      apiClient.kanji.list(
        {
          q: debouncedQuery || undefined,
          locale,
          sort: debouncedQuery ? "relevance" : "frequency",
          cursor: pageParam,
          limit: pageParam === undefined ? initialLimit : SUBSEQUENT_PAGE_LIMIT,
        },
        { signal },
      ),
    getNextPageParam: (lastPage) => lastPage.nextCursor || undefined,
    enabled: open,
  });

  const radicalsQuery = useInfiniteQuery({
    queryKey: ["spotlight", "radicals", locale, debouncedQuery, initialLimit],
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam, signal }) =>
      apiClient.radicals.list(
        {
          q: debouncedQuery || undefined,
          locale,
          sort: debouncedQuery ? "relevance" : "kangxi",
          cursor: pageParam,
          limit: pageParam === undefined ? initialLimit : SUBSEQUENT_PAGE_LIMIT,
        },
        { signal },
      ),
    getNextPageParam: (lastPage) => lastPage.nextCursor || undefined,
    enabled: open,
  });

  const kanjiItems = useMemo(
    () => kanjiQuery.data?.pages.flatMap((page) => page.items) ?? EMPTY_KANJI_ITEMS,
    [kanjiQuery.data],
  );
  const radicalItems = useMemo(
    () => radicalsQuery.data?.pages.flatMap((page) => page.items) ?? EMPTY_RADICAL_ITEMS,
    [radicalsQuery.data],
  );

  const kanjiTotal = kanjiQuery.data?.pages[0]?.total ?? kanjiItems.length;
  const radicalsTotal = radicalsQuery.data?.pages[0]?.total ?? radicalItems.length;

  const options = useMemo<SpotlightOption[]>(() => {
    const list: SpotlightOption[] = [];

    for (const item of kanjiItems) {
      list.push({
        id: `spotlight-kanji-${item.id}`,
        kind: "kanji",
        to: `/lexicon/kanji/${encodeURIComponent(item.id)}`,
        item,
      });
    }

    for (const item of radicalItems) {
      list.push({
        id: `spotlight-radical-${item.id}`,
        kind: "radical",
        to: `/lexicon/radicals/${encodeURIComponent(item.id)}`,
        item,
      });
    }

    const encodedQuery = trimmedQuery.length > 0 ? encodeURIComponent(trimmedQuery) : "";
    const kanjiTarget = encodedQuery ? `/lexicon/kanji?q=${encodedQuery}` : "/lexicon/kanji";
    const radicalsTarget = encodedQuery
      ? `/lexicon/radicals?q=${encodedQuery}`
      : "/lexicon/radicals";

    if (kanjiTotal > kanjiItems.length) {
      list.push({
        id: "spotlight-open-all-kanji",
        kind: "action",
        to: kanjiTarget,
        label: t("spotlight.open_all_kanji", { count: kanjiTotal }),
      });
    }

    if (radicalsTotal > radicalItems.length) {
      list.push({
        id: "spotlight-open-all-radicals",
        kind: "action",
        to: radicalsTarget,
        label: t("spotlight.open_all_radicals", { count: radicalsTotal }),
      });
    }

    if (trimmedQuery.length > 0) {
      list.push({
        id: "spotlight-open-all-lexicon",
        kind: "action",
        to: `/lexicon?q=${encodedQuery}`,
        label: t("spotlight.open_all_lexicon"),
      });
    } else if (
      !kanjiQuery.isPending &&
      !radicalsQuery.isPending &&
      kanjiItems.length === 0 &&
      radicalItems.length === 0
    ) {
      list.push({
        id: "spotlight-browse-kanji",
        kind: "action",
        to: "/lexicon/kanji",
        label: t("home.jumps.browse_kanji"),
      });
      list.push({
        id: "spotlight-browse-radicals",
        kind: "action",
        to: "/lexicon/radicals",
        label: t("home.jumps.browse_radicals"),
      });
    }

    if (canAccessPersonal) {
      const normalizedQuery = trimmedQuery.toLowerCase();
      const collectionsLabel = t("nav.collections");
      const bookmarksLabel = t("nav.bookmarks");
      if (!normalizedQuery || collectionsLabel.toLowerCase().includes(normalizedQuery)) {
        list.push({
          id: "spotlight-go-collections",
          kind: "action",
          to: "/collections",
          label: collectionsLabel,
        });
      }
      if (!normalizedQuery || bookmarksLabel.toLowerCase().includes(normalizedQuery)) {
        list.push({
          id: "spotlight-go-bookmarks",
          kind: "action",
          to: "/bookmarks",
          label: bookmarksLabel,
        });
      }
    }

    return list;
  }, [
    canAccessPersonal,
    kanjiItems,
    kanjiTotal,
    radicalItems,
    radicalsTotal,
    trimmedQuery,
    kanjiQuery.isPending,
    radicalsQuery.isPending,
    t,
  ]);

  const optionIndexById = useMemo(() => {
    const map = new Map<string, number>();
    options.forEach((opt, idx) => {
      map.set(opt.id, idx);
    });
    return map;
  }, [options]);

  const safeActiveIndex =
    options.length > 0 ? Math.min(Math.max(activeIndex, 0), options.length - 1) : -1;
  const activeOption = safeActiveIndex >= 0 ? options[safeActiveIndex] : undefined;

  useEffect(() => {
    if (!activeOption) {
      return;
    }
    const el = optionRefs.current.get(activeOption.id);
    if (el && typeof el.scrollIntoView === "function") {
      el.scrollIntoView({ block: "nearest" });
    }
  }, [activeOption]);

  const handleSelectOption = useCallback(
    (option: SpotlightOption) => {
      setHelpOpen(false);
      onOpenChange(false);
      void navigate(option.to);
    },
    [navigate, onOpenChange],
  );

  const handleInsertExample = useCallback(
    (snippet: string) => {
      const nextValue = appendSearchSnippet(query, snippet);
      setQuery(nextValue);
      setDebouncedQuery(nextValue.trim());
      setActiveIndex(0);
      inputRef.current?.focus();
    },
    [query],
  );

  const handleInputKeyDown = (event: ReactKeyboardEvent<HTMLInputElement>) => {
    if (isImeComposingEvent(event.nativeEvent)) {
      return;
    }

    if (event.key === "ArrowDown") {
      if (options.length === 0) {
        return;
      }
      event.preventDefault();
      setActiveIndex((prev) => (prev + 1) % options.length);
      return;
    }

    if (event.key === "ArrowUp") {
      if (options.length === 0) {
        return;
      }
      event.preventDefault();
      setActiveIndex((prev) => (prev - 1 + options.length) % options.length);
      return;
    }

    if (event.key === "Enter" && activeOption) {
      event.preventDefault();
      handleSelectOption(activeOption);
    }
  };

  const isLoading =
    trimmedQuery !== debouncedQuery ||
    kanjiQuery.isPending ||
    radicalsQuery.isPending ||
    (kanjiQuery.isFetching && !kanjiQuery.isFetchingNextPage) ||
    (radicalsQuery.isFetching && !radicalsQuery.isFetchingNextPage);
  const matchCount = kanjiItems.length + radicalItems.length;
  const firstError = kanjiQuery.error ?? radicalsQuery.error;
  const errorLookup = firstError ? resolveApiErrorTranslation(firstError, "common") : null;

  const kanjiOptions = options.filter((opt) => opt.kind === "kanji");
  const radicalOptions = options.filter((opt) => opt.kind === "radical");
  const actionOptions = options.filter((opt) => opt.kind === "action");

  return (
    <dialog
      ref={dialogRef}
      className="momiji-dialog"
      aria-labelledby={titleId}
      onClose={() => {
        if (open) {
          closeDialog();
        }
      }}
      onPointerDown={(event) => {
        pointerDownOutsideRef.current = isOutsideDialog(event, dialogRef.current);
      }}
      onPointerUp={(event) => {
        if (pointerDownOutsideRef.current && isOutsideDialog(event, dialogRef.current)) {
          closeDialog();
        }
        pointerDownOutsideRef.current = false;
      }}
    >
      <div className="spotlight-dialog-inner">
        <div className="spotlight-dialog-header">
          <h2 className="spotlight-dialog-title" id={titleId}>
            {t("spotlight.title")}
          </h2>
          <button
            type="button"
            className="spotlight-close-btn"
            aria-label={t("spotlight.close")}
            onClick={closeDialog}
          >
            <Icon name="close" className="icon-sm" />
          </button>
        </div>

        <div className="spotlight-dialog-body">
          <search>
            <label className="visually-hidden" htmlFor={inputId}>
              {t("spotlight.input_label")}
            </label>
            <div className="spotlight-search-row">
              <div className="spotlight-search-wrap">
                <Icon name="search" className="icon-sm spotlight-search-icon" />
                <input
                  ref={inputRef}
                  id={inputId}
                  type="search"
                  className="field-control"
                  role="combobox"
                  aria-expanded={open}
                  aria-controls={listboxId}
                  aria-autocomplete="list"
                  aria-activedescendant={activeOption?.id}
                  placeholder={t("spotlight.placeholder")}
                  autoComplete="off"
                  value={query}
                  onChange={(event) => {
                    setQuery(event.target.value);
                    setActiveIndex(0);
                  }}
                  onKeyDown={handleInputKeyDown}
                />
                {query.length > 0 && (
                  <button
                    type="button"
                    className="spotlight-search-clear"
                    aria-label={t("spotlight.clear_search")}
                    onClick={() => {
                      setQuery("");
                      setDebouncedQuery("");
                      setActiveIndex(0);
                      inputRef.current?.focus();
                    }}
                  >
                    <Icon name="close" className="icon-sm" />
                  </button>
                )}
              </div>
              <SearchSyntaxHelp
                scope="all"
                align="end"
                open={helpOpen}
                onOpenChange={setHelpOpen}
                onInsertExample={handleInsertExample}
              />
            </div>
          </search>

          {isLoading && <p className="spotlight-status-line">{t("spotlight.loading")}</p>}

          {errorLookup && (
            <p className="spotlight-status-line" role="alert">
              {t(errorLookup.keys, errorLookup.params)}
            </p>
          )}

          {!isLoading &&
            !errorLookup &&
            matchCount === 0 &&
            (debouncedQuery ? (
              <div className="spotlight-empty-state" aria-live="polite">
                <FallenLeavesIllustration />
                <p className="spotlight-status-line">
                  {t("spotlight.no_results", { query: debouncedQuery })}
                </p>
              </div>
            ) : (
              <p className="spotlight-status-line">{t("spotlight.empty_prompt")}</p>
            ))}

          {!isLoading && matchCount > 0 && (
            <p className="visually-hidden" aria-live="polite">
              {t("spotlight.results_summary", { count: matchCount })}
            </p>
          )}

          <div
            id={listboxId}
            className="spotlight-listbox"
            role="listbox"
            aria-label={t("spotlight.title")}
          >
            {kanjiOptions.length > 0 && (
              /* biome-ignore lint/a11y/useSemanticElements: ARIA listbox group inside custom combobox */
              <div className="spotlight-results-group" role="group" aria-labelledby={kanjiGroupId}>
                <div className="spotlight-group-label" id={kanjiGroupId}>
                  {t("spotlight.groups.kanji_with_count", { total: kanjiTotal })}
                </div>
                <ul className="spotlight-result-list" role="presentation">
                  {kanjiOptions.map((opt) => {
                    const idx = optionIndexById.get(opt.id) ?? -1;
                    const isActive = idx === safeActiveIndex;
                    const meaning = formatKanjiTitle(opt.item);
                    const reading = formatKanjiSubtitle(opt.item);

                    return (
                      <li key={opt.id} role="presentation">
                        <button
                          ref={(node) => {
                            if (node) {
                              optionRefs.current.set(opt.id, node);
                            } else {
                              optionRefs.current.delete(opt.id);
                            }
                          }}
                          id={opt.id}
                          type="button"
                          role="option"
                          tabIndex={-1}
                          aria-selected={isActive}
                          data-active={isActive ? "true" : undefined}
                          className="spotlight-result-btn"
                          onMouseEnter={() => {
                            if (idx >= 0) {
                              setActiveIndex(idx);
                            }
                          }}
                          onClick={() => handleSelectOption(opt)}
                        >
                          <span className="spotlight-result-main">
                            <span className="spotlight-char" lang="ja">
                              {opt.item.character}
                            </span>
                            <span className="spotlight-result-copy">
                              <span className="spotlight-result-meaning">{meaning}</span>
                              {reading && (
                                <span className="spotlight-result-sub" lang="ja">
                                  {reading}
                                </span>
                              )}
                            </span>
                          </span>
                          <span className="spotlight-result-meta">
                            {opt.item.jlptLevel !== null && opt.item.jlptLevel !== undefined && (
                              <span className="badge">
                                {t("lexicon:jlpt.short", { level: opt.item.jlptLevel })}
                              </span>
                            )}
                            <span className="badge">
                              {t("lexicon:counts.strokes", { count: opt.item.strokeCount })}
                            </span>
                          </span>
                        </button>
                      </li>
                    );
                  })}
                </ul>
                {kanjiTotal > kanjiItems.length && Boolean(kanjiQuery.hasNextPage) && (
                  <button
                    type="button"
                    className="btn btn-secondary spotlight-show-more-btn"
                    disabled={kanjiQuery.isFetchingNextPage}
                    onClick={() => void kanjiQuery.fetchNextPage()}
                  >
                    {kanjiQuery.isFetchingNextPage
                      ? t("spotlight.loading_more")
                      : t("spotlight.show_more_kanji")}
                  </button>
                )}
              </div>
            )}

            {radicalOptions.length > 0 && (
              /* biome-ignore lint/a11y/useSemanticElements: ARIA listbox group inside custom combobox */
              <div
                className="spotlight-results-group"
                role="group"
                aria-labelledby={radicalsGroupId}
              >
                <div className="spotlight-group-label" id={radicalsGroupId}>
                  {t("spotlight.groups.radicals_with_count", { total: radicalsTotal })}
                </div>
                <ul className="spotlight-result-list" role="presentation">
                  {radicalOptions.map((opt) => {
                    const idx = optionIndexById.get(opt.id) ?? -1;
                    const isActive = idx === safeActiveIndex;

                    return (
                      <li key={opt.id} role="presentation">
                        <button
                          ref={(node) => {
                            if (node) {
                              optionRefs.current.set(opt.id, node);
                            } else {
                              optionRefs.current.delete(opt.id);
                            }
                          }}
                          id={opt.id}
                          type="button"
                          role="option"
                          tabIndex={-1}
                          aria-selected={isActive}
                          data-active={isActive ? "true" : undefined}
                          className="spotlight-result-btn"
                          onMouseEnter={() => {
                            if (idx >= 0) {
                              setActiveIndex(idx);
                            }
                          }}
                          onClick={() => handleSelectOption(opt)}
                        >
                          <span className="spotlight-result-main">
                            <span className="spotlight-char" lang="ja">
                              {opt.item.character ?? "部"}
                            </span>
                            <span className="spotlight-result-copy">
                              <span className="spotlight-result-meaning">{opt.item.name}</span>
                              {opt.item.japaneseName && (
                                <span className="spotlight-result-sub" lang="ja">
                                  {opt.item.japaneseName}
                                </span>
                              )}
                            </span>
                          </span>
                          <span className="spotlight-result-meta">
                            {opt.item.kangxiNumber !== null && (
                              <span className="badge">
                                {t("lexicon:radical_detail.kangxi_number", {
                                  number: opt.item.kangxiNumber,
                                })}
                              </span>
                            )}
                            <span className="badge">
                              {t("lexicon:counts.strokes", { count: opt.item.strokeCount })}
                            </span>
                          </span>
                        </button>
                      </li>
                    );
                  })}
                </ul>
                {radicalsTotal > radicalItems.length && Boolean(radicalsQuery.hasNextPage) && (
                  <button
                    type="button"
                    className="btn btn-secondary spotlight-show-more-btn"
                    disabled={radicalsQuery.isFetchingNextPage}
                    onClick={() => void radicalsQuery.fetchNextPage()}
                  >
                    {radicalsQuery.isFetchingNextPage
                      ? t("spotlight.loading_more")
                      : t("spotlight.show_more_radicals")}
                  </button>
                )}
              </div>
            )}

            {actionOptions.length > 0 && (
              <ul className="spotlight-result-list" role="presentation">
                {actionOptions.map((opt) => {
                  const idx = optionIndexById.get(opt.id) ?? -1;
                  const isActive = idx === safeActiveIndex;

                  return (
                    <li key={opt.id} role="presentation">
                      <button
                        ref={(node) => {
                          if (node) {
                            optionRefs.current.set(opt.id, node);
                          } else {
                            optionRefs.current.delete(opt.id);
                          }
                        }}
                        id={opt.id}
                        type="button"
                        role="option"
                        tabIndex={-1}
                        aria-selected={isActive}
                        data-active={isActive ? "true" : undefined}
                        className="spotlight-result-btn spotlight-action-btn"
                        onMouseEnter={() => {
                          if (idx >= 0) {
                            setActiveIndex(idx);
                          }
                        }}
                        onClick={() => handleSelectOption(opt)}
                      >
                        <span>{opt.label}</span>
                        <Icon name="arrow-right" className="icon-sm" />
                      </button>
                    </li>
                  );
                })}
              </ul>
            )}
          </div>
        </div>

        <div className="spotlight-dialog-footer">
          <span>
            <kbd className="kbd-pill">↑</kbd> <kbd className="kbd-pill">↓</kbd>{" "}
            {t("spotlight.hints.navigate")} · <kbd className="kbd-pill">Enter</kbd>{" "}
            {t("spotlight.hints.open")}
          </span>
          <span>
            <kbd className="kbd-pill">Esc</kbd> {t("spotlight.hints.close")}
          </span>
        </div>
      </div>
    </dialog>
  );
}
