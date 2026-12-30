import "./collections.css";
import "./deckAuthoring.css";
import type { CollectionItemDTO, OverlayEntryKind } from "@momiji/core/api";
import {
  buildDeckExportFilename,
  buildUnifiedDeckEntries,
  COLLECTION_LIMITS,
  COLLECTION_VIEW_ITEMS_PAGE_SIZE,
  collectionKeys,
  flattenDeckRadicalsWithParent,
  flattenDeckVocabWithParent,
} from "@momiji/core/collections";
import { isEmptyRichDoc, type RichDoc, richDocExcerpt } from "@momiji/core/richtext";
import { useDebouncedSearch, useLocale } from "@momiji/react";
import {
  collectionDetailQueryOptions,
  collectionItemsInfiniteOptions,
  useExportCollection,
} from "@momiji/react/collections";
import {
  useSRSDeckSummaryQuery,
  useSRSEnrollmentsQuery,
  useUpsertSRSEnrollmentMutation,
} from "@momiji/react/srs";
import { useActiveStudySessionsQuery } from "@momiji/react/study";
import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Fragment, useCallback, useEffect, useId, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useParams } from "react-router";
import { apiClient } from "../../lib/api";
import { downloadJsonFile } from "../../lib/downloadJson";
import { useDocumentTitle } from "../../lib/useDocumentTitle";
import {
  ApiErrorBanner,
  Button,
  Divider,
  EmptyState,
  EntryRow,
  FormattedTime,
  FormField,
  Icon,
  ListPagination,
  Menu,
  PageHeader,
  RichTextRenderer,
  SegmentedControl,
  type SegmentedControlOption,
  UserIdentity,
  useToast,
} from "../../ui";
import { DeckSRSPanel } from "../srs/DeckSRSPanel";
import { ActivePracticeSessionsBar } from "../study/ActivePracticeSessionsBar";
import { StudyLaunchDialog } from "../study/StudyLaunchDialog";
import { CloneCollectionDialog } from "./CloneCollectionDialog";
import { CollectionNotFoundState } from "./CollectionNotFoundState";
import { DeleteCollectionConfirm } from "./DeleteCollectionConfirm";
import { ImportCollectionDialog } from "./ImportCollectionDialog";
import { ShareCollectionDialog } from "./ShareCollectionDialog";
import {
  DeckAttachedComponentSubrow,
  DeckAttachedVocabSubrow,
  DeckKanjiGroupRow,
  DeckLearnerKanjiFlatRow,
  DeckRadicalRow,
  DeckStandaloneVocabRow,
} from "./UnifiedDeckRows";
import { useDeleteCollectionDialog } from "./useDeleteCollectionDialog";

const EMPTY_ITEMS: CollectionItemDTO[] = [];

export function CollectionViewPage() {
  const { collectionId } = useParams<{ collectionId: string }>();
  const { t } = useTranslation(["collections", "lexicon", "study", "srs", "common"]);
  const locale = useLocale();
  const queryClient = useQueryClient();
  const toast = useToast();

  const headingId = useId();

  const [kindFilter, setKindFilter] = useState<"" | OverlayEntryKind>("");
  const [debouncedQuery, setDebouncedQuery] = useState<string | undefined>(undefined);
  const [shareOpen, setShareOpen] = useState(false);
  const [cloneOpen, setCloneOpen] = useState(false);
  const [importSubdeckOpen, setImportSubdeckOpen] = useState(false);
  const [practiceOpen, setPracticeOpen] = useState(false);
  const [openKanjiIds, setOpenKanjiIds] = useState<ReadonlySet<string>>(() => new Set());

  const prevCollectionIdRef = useRef(collectionId);
  useEffect(() => {
    if (prevCollectionIdRef.current !== collectionId) {
      prevCollectionIdRef.current = collectionId;
      setImportSubdeckOpen(false);
    }
  }, [collectionId]);

  const search = useDebouncedSearch(
    debouncedQuery,
    useCallback((nextQ) => {
      setDebouncedQuery(nextQ);
    }, []),
  );

  const detailQuery = useQuery(collectionDetailQueryOptions(apiClient, collectionId, locale));

  const collection = detailQuery.data;

  const canFetchSrs = Boolean(
    collection && (collection.totalItemCount > 0 || collection.itemCount > 0),
  );
  const deckSummaryQuery = useSRSDeckSummaryQuery(collectionId, canFetchSrs);
  const isEnrolledInSrs = Boolean(deckSummaryQuery.data?.enrolled);
  const enrollmentsQuery = useSRSEnrollmentsQuery(canFetchSrs && isEnrolledInSrs);
  const rootCollectionId = collection?.ancestors[0]?.id ?? collection?.id ?? "";
  const rootCollectionTitle = collection?.ancestors[0]?.title ?? collection?.title ?? "";
  const matchingEnrollment = useMemo(
    () =>
      enrollmentsQuery.data?.items.find((enr) => enr.rootCollectionId === rootCollectionId) ??
      undefined,
    [enrollmentsQuery.data?.items, rootCollectionId],
  );
  const enrollMutation = useUpsertSRSEnrollmentMutation();

  const activeSessionsQuery = useActiveStudySessionsQuery(collectionId, Boolean(collection));
  const activeSessions = activeSessionsQuery.data?.items ?? [];

  useDocumentTitle(
    collection
      ? t("collections:meta.detail_title", { title: collection.title })
      : t("collections:meta.hub_title"),
  );

  // Load unified items unfiltered when showing All, Radicals, or Vocab so parent-kanji context
  // stays intact for `In <kanji>` / `Under <kanji>` chips and expandable Kanji groups.
  const itemListParams = useMemo(
    () => ({
      locale,
      ...(kindFilter === "kanji" ? { kind: kindFilter } : {}),
      ...(debouncedQuery ? { q: debouncedQuery } : {}),
      limit: COLLECTION_VIEW_ITEMS_PAGE_SIZE,
    }),
    [debouncedQuery, kindFilter, locale],
  );

  const itemsQuery = useInfiniteQuery(
    collectionItemsInfiniteOptions(apiClient, collectionId, itemListParams, Boolean(collection)),
  );

  const items = useMemo(
    () => itemsQuery.data?.pages.flatMap((page) => page.items) ?? EMPTY_ITEMS,
    [itemsQuery.data],
  );
  const itemTotal = itemsQuery.data?.pages[0]?.total ?? 0;

  const deckNodes = useMemo(() => buildUnifiedDeckEntries(items), [items]);
  const flattenedRadicals = useMemo(() => flattenDeckRadicalsWithParent(deckNodes), [deckNodes]);
  const flattenedVocab = useMemo(() => flattenDeckVocabWithParent(deckNodes), [deckNodes]);

  const kindFilterOptions = useMemo<readonly SegmentedControlOption<"" | OverlayEntryKind>[]>(
    () => [
      { value: "", label: t("collections:items.filter_all") },
      { value: "radical", label: t("collections:items.filter_radicals") },
      { value: "kanji", label: t("collections:items.filter_kanji") },
      { value: "vocab", label: t("collections:items.filter_vocab") },
    ],
    [t],
  );

  const subscribeMutation = useMutation({
    mutationFn: async (nextSubscribed: boolean): Promise<void> => {
      if (nextSubscribed) {
        await apiClient.collections.subscribe(collectionId ?? "");
      } else {
        await apiClient.collections.unsubscribe(collectionId ?? "");
      }
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: collectionKeys.detail(collectionId ?? "") });
      await queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
    },
  });

  const deleteDialog = useDeleteCollectionDialog(collection);
  const exportMutation = useExportCollection(apiClient);

  const handleExportJson = async () => {
    if (!collection || exportMutation.isPending) {
      return;
    }
    try {
      const exported = await exportMutation.mutateAsync({ collectionId: collection.id });
      downloadJsonFile(buildDeckExportFilename(collection.title), exported);
      toast.show(t("collections:actions.exported_toast", { title: collection.title }), "success");
    } catch {
      toast.show(t("collections:actions.export_failed_toast"), "error");
    }
  };

  const handleEnroll = async () => {
    if (!rootCollectionId || enrollMutation.isPending) {
      return;
    }
    try {
      await enrollMutation.mutateAsync({
        collectionId: rootCollectionId,
        body: { status: "active" },
      });
      toast.show(t("srs:deck.enrolled_toast", { title: rootCollectionTitle }), "success");
    } catch {
      // Error surfaced inline via ApiErrorBanner
    }
  };

  const handleToggleKanji = (kanjiId: string) => {
    setOpenKanjiIds((prev) => {
      const next = new Set(prev);
      if (next.has(kanjiId)) {
        next.delete(kanjiId);
      } else {
        next.add(kanjiId);
      }
      return next;
    });
  };

  if (detailQuery.isPending) {
    return (
      <section className="collections-page">
        <p className="loading-indicator" role="status">
          {t("collections:hub.loading")}
        </p>
      </section>
    );
  }

  if (detailQuery.isError) {
    return <CollectionNotFoundState error={detailQuery.error} />;
  }

  if (!collection) {
    return null;
  }

  const descriptionDoc = collection.description as RichDoc | null;
  const hasChildren = collection.children.length > 0;
  const canPractice = collection.totalItemCount > 0 || collection.itemCount > 0;
  const canEnroll = Boolean(canPractice && deckSummaryQuery.data && !isEnrolledInSrs);
  const showEntriesSection =
    items.length > 0 || !hasChildren || Boolean(kindFilter) || Boolean(debouncedQuery);
  const canImportSubdeck =
    collection.permissions.canEdit && collection.depth < COLLECTION_LIMITS.maxDepth;
  const showOverflowMenu =
    collection.permissions.canClone || collection.permissions.canDelete || canImportSubdeck;
  const displayedCount =
    kindFilter === "vocab"
      ? flattenedVocab.length
      : kindFilter === "radical"
        ? flattenedRadicals.length
        : items.length;
  const isPartialClientFilter =
    (kindFilter === "vocab" || kindFilter === "radical") && itemsQuery.hasNextPage;

  return (
    <section className="collections-page" aria-labelledby={headingId}>
      {collection.ancestors.length > 0 && (
        <nav
          className="collection-breadcrumb"
          aria-label={t("collections:actions.back_to_collections")}
        >
          <Link className="collection-breadcrumb-link" to="/decks">
            {t("collections:hub.title")}
          </Link>
          {collection.ancestors.map((ancestor) => (
            <Fragment key={ancestor.id}>
              <span className="collection-breadcrumb-sep" aria-hidden="true">
                /
              </span>
              <Link
                className="collection-breadcrumb-link"
                to={`/decks/${encodeURIComponent(ancestor.id)}`}
              >
                {ancestor.title}
              </Link>
            </Fragment>
          ))}
          <span className="collection-breadcrumb-sep" aria-hidden="true">
            /
          </span>
          <span className="collection-breadcrumb-current" aria-current="page">
            {collection.title}
          </span>
        </nav>
      )}

      <PageHeader
        backLink={
          collection.ancestors.length === 0
            ? { to: "/decks", label: t("collections:actions.back_to_collections") }
            : undefined
        }
        title={collection.title}
        titleId={headingId}
        divider
        actions={
          <div className="collections-head-actions">
            {canEnroll && (
              <Button
                variant="primary"
                leadingIcon="plus"
                disabled={enrollMutation.isPending}
                aria-busy={enrollMutation.isPending || undefined}
                onClick={() => void handleEnroll()}
              >
                {t("srs:deck.enroll")}
              </Button>
            )}
            {canPractice && (
              <Button variant="secondary" onClick={() => setPracticeOpen(true)}>
                {t("study:actions.practice_deck")}
              </Button>
            )}
            {collection.permissions.canEdit && (
              <Button
                as={Link}
                variant="secondary"
                leadingIcon="pencil"
                to={`/decks/${encodeURIComponent(collection.id)}/edit`}
              >
                {t("collections:actions.edit")}
              </Button>
            )}
            {collection.permissions.canManageMembers && (
              <Button variant="secondary" leadingIcon="users" onClick={() => setShareOpen(true)}>
                {t("collections:actions.share")}
              </Button>
            )}
            {collection.permissions.canSubscribe && (
              <Button
                variant="secondary"
                leadingIcon={collection.isSubscribed ? "check" : "plus"}
                aria-pressed={collection.isSubscribed}
                disabled={subscribeMutation.isPending}
                onClick={() => subscribeMutation.mutate(!collection.isSubscribed)}
              >
                {collection.isSubscribed
                  ? t("collections:actions.subscribed")
                  : t("collections:actions.subscribe")}
              </Button>
            )}
            {showOverflowMenu && (
              <Menu align="end">
                <Menu.Trigger
                  className="btn btn-secondary btn-icon"
                  aria-label={t("collections:actions.more_actions")}
                >
                  <Icon name="ellipsis-horizontal" className="icon-sm" />
                </Menu.Trigger>
                <Menu.Content ariaLabel={t("collections:actions.more_actions")}>
                  {collection.permissions.canClone && (
                    <Menu.Item icon="copy" onClick={() => setCloneOpen(true)}>
                      {t("collections:actions.clone")}
                    </Menu.Item>
                  )}

                  {collection.permissions.canClone && (
                    <Menu.Item
                      icon="download"
                      disabled={exportMutation.isPending}
                      onClick={() => void handleExportJson()}
                    >
                      {exportMutation.isPending
                        ? t("collections:actions.exporting")
                        : t("collections:actions.export_json")}
                    </Menu.Item>
                  )}

                  {canImportSubdeck && (
                    <Menu.Item icon="upload" onClick={() => setImportSubdeckOpen(true)}>
                      {t("collections:actions.import_subdeck")}
                    </Menu.Item>
                  )}

                  {collection.permissions.canDelete && (
                    <Menu.Item variant="danger" icon="trash" onClick={deleteDialog.openConfirm}>
                      {t("collections:actions.delete")}
                    </Menu.Item>
                  )}
                </Menu.Content>
              </Menu>
            )}
          </div>
        }
      />

      {!isEmptyRichDoc(descriptionDoc) && (
        <RichTextRenderer
          doc={descriptionDoc}
          headingLevelOffset={0}
          className="collection-view-description prose"
        />
      )}

      <div className="collection-card-meta">
        <span className="collection-card-badges">
          <span className="badge">{t(`collections:visibility.${collection.visibility}`)}</span>
          {collection.isSubscribed && (
            <span className="chip">
              <Icon name="bookmark-shiori" className="icon-sm" />
              <span>{t("collections:actions.subscribed")}</span>
            </span>
          )}
        </span>

        <UserIdentity
          displayName={collection.owner.displayName}
          username={collection.owner.username}
          size="xs"
        />

        <span className="collection-tabular-meta">
          {collection.childCount > 0
            ? `${t("collections:counts.decks", { count: collection.childCount })} · ${t("collections:counts.items", { count: collection.totalItemCount })}`
            : t("collections:counts.items", { count: collection.itemCount })}
        </span>

        <FormattedTime
          value={collection.updatedAt}
          mode="auto"
          className="collection-tabular-meta"
        />
      </div>

      {subscribeMutation.isError && (
        <ApiErrorBanner error={subscribeMutation.error} namespace="collections" />
      )}

      {enrollMutation.isError && <ApiErrorBanner error={enrollMutation.error} namespace="srs" />}

      {canPractice && deckSummaryQuery.data && (
        <DeckSRSPanel
          collectionId={collection.id}
          summary={deckSummaryQuery.data}
          enrollment={matchingEnrollment}
        />
      )}

      {activeSessions.length > 0 && (
        <ActivePracticeSessionsBar sessions={activeSessions} showDeckTitle={false} />
      )}

      {hasChildren && (
        <section className="collection-section">
          <div className="collection-section-head">
            <h2>{t("collections:decks_tree.heading")}</h2>
            <span className="collection-tabular-meta">
              {t("collections:counts.decks", { count: collection.children.length })}
            </span>
          </div>

          <ul className="collection-entry-list">
            {collection.children.map((child) => (
              <li key={child.id} className="collection-entry-list-item">
                <EntryRow
                  className="collection-child-row"
                  to={`/decks/${encodeURIComponent(child.id)}`}
                  emblem={
                    <span className="entry-row-deck-frame">
                      <Icon name="book-wahon" className="icon-md" />
                    </span>
                  }
                  title={child.title}
                  subtitle={richDocExcerpt(child.description as RichDoc | null, 160) || undefined}
                  meta={
                    <span className="badge collection-tabular-meta">
                      {child.childCount > 0
                        ? `${t("collections:counts.decks", { count: child.childCount })} · ${t("collections:counts.items", { count: child.totalItemCount })}`
                        : t("collections:counts.items", { count: child.itemCount })}
                    </span>
                  }
                />
              </li>
            ))}
          </ul>
        </section>
      )}

      {hasChildren && showEntriesSection && <Divider variant="section" spacing="none" />}

      {showEntriesSection && (
        <section className="collection-section">
          <div className="collection-section-head">
            <h2>{t("collections:items.heading")}</h2>
            <span className="collection-tabular-meta">
              {isPartialClientFilter
                ? t("collections:hub.showing", { shown: items.length, total: itemTotal })
                : t("collections:counts.items", {
                    count:
                      kindFilter === "vocab"
                        ? flattenedVocab.length
                        : kindFilter === "radical"
                          ? flattenedRadicals.length
                          : itemTotal,
                  })}
            </span>
          </div>

          {(collection.itemCount > 0 || Boolean(kindFilter) || Boolean(debouncedQuery)) && (
            <div className="collections-toolbar">
              <FormField as="search" className="collections-search-field">
                <FormField.Label className="visually-hidden">
                  {t("collections:items.search_placeholder")}
                </FormField.Label>
                <FormField.Input
                  type="search"
                  startIcon="search"
                  placeholder={t("collections:items.search_placeholder")}
                  autoComplete="off"
                  value={search.inputValue}
                  onChange={(event) => search.handleChange(event.target.value)}
                  onClear={search.clear}
                  clearLabel={t("common:spotlight.clear_search")}
                  onCompositionStart={search.handleCompositionStart}
                  onCompositionEnd={(event) =>
                    search.handleCompositionEnd(event.currentTarget.value)
                  }
                />
              </FormField>

              <SegmentedControl
                mode="toggle"
                ariaLabel={t("collections:items.filter_label")}
                value={kindFilter}
                options={kindFilterOptions}
                onChange={setKindFilter}
              />
            </div>
          )}

          {itemsQuery.isError && (
            <ApiErrorBanner error={itemsQuery.error} namespace="collections" />
          )}

          {itemsQuery.isPending ? (
            <p className="loading-indicator" role="status">
              {t("collections:hub.loading")}
            </p>
          ) : displayedCount === 0 && !isPartialClientFilter ? (
            <EmptyState
              density="compact"
              title={t("collections:items.empty_title")}
              description={t("collections:items.view_empty_body")}
            />
          ) : displayedCount === 0 ? null : kindFilter === "radical" ? (
            <ul className="deck-group-list">
              {flattenedRadicals.map(({ item, parentKanjiChar }) => (
                <li key={item.entry.id}>
                  <DeckRadicalRow
                    item={item}
                    collectionId={collection.id}
                    showSeal={false}
                    parentKanjiChar={parentKanjiChar}
                  />
                </li>
              ))}
            </ul>
          ) : kindFilter === "kanji" ? (
            <ul className="deck-group-list">
              {items.map((item) => (
                <li key={item.entry.id}>
                  <DeckLearnerKanjiFlatRow item={item} collectionId={collection.id} />
                </li>
              ))}
            </ul>
          ) : kindFilter === "vocab" ? (
            <ul className="deck-group-list">
              {flattenedVocab.map(({ item, parentKanjiChar }) => (
                <li key={item.entry.id}>
                  <DeckStandaloneVocabRow
                    item={item}
                    collectionId={collection.id}
                    showSeal={false}
                    parentKanjiChar={parentKanjiChar}
                  />
                </li>
              ))}
            </ul>
          ) : (
            <ul className="deck-group-list">
              {deckNodes.map((node) => {
                if (node.kind === "radical") {
                  return (
                    <li key={node.id}>
                      <DeckRadicalRow item={node.item} collectionId={collection.id} showSeal />
                    </li>
                  );
                }
                if (node.kind === "vocab") {
                  return (
                    <li key={node.id}>
                      <DeckStandaloneVocabRow
                        item={node.item}
                        collectionId={collection.id}
                        showSeal
                      />
                    </li>
                  );
                }
                return (
                  <li key={node.id}>
                    <DeckKanjiGroupRow
                      item={node.item}
                      attachedComponents={node.attachedComponents}
                      attachedVocab={node.attachedVocab}
                      collectionId={collection.id}
                      locale={locale}
                      panelId={`learner-kanji-panel-${node.id}`}
                      isOpen={openKanjiIds.has(node.id)}
                      showSeal
                      onToggleOpen={() => handleToggleKanji(node.id)}
                      renderAttachedComponent={(componentItem) => (
                        <DeckAttachedComponentSubrow
                          item={componentItem}
                          collectionId={collection.id}
                        />
                      )}
                      renderAttachedItem={(vocabItem) => (
                        <DeckAttachedVocabSubrow item={vocabItem} collectionId={collection.id} />
                      )}
                    />
                  </li>
                );
              })}
            </ul>
          )}

          {(displayedCount > 0 || isPartialClientFilter) && (
            <ListPagination
              summary={
                isPartialClientFilter
                  ? t(
                      kindFilter === "radical"
                        ? "collections:items.radicals_showing_partial"
                        : "collections:items.vocab_showing_partial",
                      {
                        count:
                          kindFilter === "radical"
                            ? flattenedRadicals.length
                            : flattenedVocab.length,
                        shown: items.length,
                        total: itemTotal,
                      },
                    )
                  : t("collections:hub.showing", {
                      shown: displayedCount,
                      total:
                        kindFilter === "vocab"
                          ? flattenedVocab.length
                          : kindFilter === "radical"
                            ? flattenedRadicals.length
                            : itemTotal,
                    })
              }
              hasMore={itemsQuery.hasNextPage}
              isLoading={itemsQuery.isFetchingNextPage}
              onLoadMore={() => void itemsQuery.fetchNextPage()}
              loadMoreLabel={t("collections:hub.load_more")}
            />
          )}
        </section>
      )}

      {(collection.prevSibling || collection.nextSibling) && (
        <>
          <Divider variant="section" spacing="none" />
          <nav className="collection-unit-nav" aria-label={t("collections:decks_tree.heading")}>
            {collection.prevSibling ? (
              <Button
                as={Link}
                variant="secondary"
                leadingIcon="arrow-left"
                to={`/decks/${encodeURIComponent(collection.prevSibling.id)}`}
              >
                {t("collections:decks_tree.prev_sibling", {
                  title: collection.prevSibling.title,
                })}
              </Button>
            ) : (
              <span />
            )}
            {collection.nextSibling && (
              <Button
                as={Link}
                variant="secondary"
                trailingIcon="arrow-right"
                to={`/decks/${encodeURIComponent(collection.nextSibling.id)}`}
              >
                {t("collections:decks_tree.next_sibling", {
                  title: collection.nextSibling.title,
                })}
              </Button>
            )}
          </nav>
        </>
      )}

      <StudyLaunchDialog
        open={practiceOpen}
        onClose={() => setPracticeOpen(false)}
        collection={collection}
        activeSessions={activeSessions}
      />

      <ShareCollectionDialog
        open={shareOpen}
        onClose={() => setShareOpen(false)}
        collectionId={collection.id}
        collectionTitle={collection.title}
      />

      <CloneCollectionDialog
        open={cloneOpen}
        onClose={() => setCloneOpen(false)}
        collectionId={collection.id}
        initialTitle={collection.title}
        initialDescription={descriptionDoc}
      />

      {canImportSubdeck && (
        <ImportCollectionDialog
          key={collection.id}
          open={importSubdeckOpen}
          onClose={() => setImportSubdeckOpen(false)}
          parentId={collection.id}
          parentTitle={collection.title}
        />
      )}

      <DeleteCollectionConfirm
        open={deleteDialog.open}
        collectionTitle={collection.title}
        isNested={hasChildren || collection.depth > 0}
        isPending={deleteDialog.isPending}
        error={deleteDialog.error}
        onConfirm={deleteDialog.confirmDelete}
        onCancel={deleteDialog.closeConfirm}
      />
    </section>
  );
}
