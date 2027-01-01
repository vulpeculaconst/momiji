import "./collections.css";
import type {
  CollectionSummaryDTO,
  SRSEnrollmentDTO,
  StudySessionSummaryDTO,
} from "@momiji/core/api";
import {
  COLLECTION_HUB_TABS,
  type CollectionFilterState,
  type CollectionScope,
  countActiveCollectionFilters,
  parseCollectionFilters,
  serializeCollectionFilters,
} from "@momiji/core/collections";
import type { RichDoc } from "@momiji/core/richtext";
import CollectionPublishedEmptySvg from "@momiji/icons/collection-published-empty.svg?react";
import CollectionSharedEmptySvg from "@momiji/icons/collection-shared-empty.svg?react";
import CollectionSubscribedEmptySvg from "@momiji/icons/collection-subscribed-empty.svg?react";
import CollectionWahonEmptySvg from "@momiji/icons/collection-wahon-empty.svg?react";
import { useDebouncedSearch } from "@momiji/react";
import { collectionListInfiniteOptions } from "@momiji/react/collections";
import { useSRSEnrollmentsQuery } from "@momiji/react/srs";
import { useActiveStudySessionsQuery } from "@momiji/react/study";
import { useInfiniteQuery } from "@tanstack/react-query";
import {
  type ComponentType,
  type SVGProps,
  useCallback,
  useEffect,
  useId,
  useMemo,
  useRef,
  useState,
} from "react";
import { useTranslation } from "react-i18next";
import { Link, useSearchParams } from "react-router";
import { apiClient } from "../../lib/api";
import { useDocumentTitle } from "../../lib/useDocumentTitle";
import {
  ApiErrorBanner,
  Button,
  EmptyState,
  FormField,
  getTabId,
  type IconName,
  ListPagination,
  PageHeader,
  type TabItem,
  Tabs,
} from "../../ui";
import { UnenrollDeckDialog } from "../srs";
import { ActivePracticeSessionsBar } from "../study/ActivePracticeSessionsBar";
import { StudyLaunchDialog } from "../study/StudyLaunchDialog";
import { CloneCollectionDialog } from "./CloneCollectionDialog";
import { CreateCollectionDialog } from "./CreateCollectionDialog";
import { type DeckHubEnrollmentState, DeckHubRow } from "./DeckHubRow";
import { DeleteCollectionConfirm } from "./DeleteCollectionConfirm";
import { ImportCollectionDialog } from "./ImportCollectionDialog";
import { ShareCollectionDialog } from "./ShareCollectionDialog";
import { useDeleteCollectionDialog } from "./useDeleteCollectionDialog";

const EMPTY_ITEMS: CollectionSummaryDTO[] = [];
const EMPTY_ENROLLMENTS: SRSEnrollmentDTO[] = [];
const EMPTY_SESSIONS: StudySessionSummaryDTO[] = [];

const HUB_TAB_ICONS: Record<CollectionScope, IconName> = {
  accessible: "layers",
  mine: "book-wahon",
  shared: "users",
  subscribed: "bookmark-shiori",
  published: "globe",
};

const EMPTY_ART_BY_SCOPE: Record<
  CollectionScope,
  { id: string; Component: ComponentType<SVGProps<SVGSVGElement>> }
> = {
  accessible: { id: "wahon", Component: CollectionWahonEmptySvg },
  mine: { id: "wahon", Component: CollectionWahonEmptySvg },
  shared: { id: "shared", Component: CollectionSharedEmptySvg },
  subscribed: { id: "subscribed", Component: CollectionSubscribedEmptySvg },
  published: { id: "published", Component: CollectionPublishedEmptySvg },
};

interface RowDialogState {
  open: boolean;
  target: CollectionSummaryDTO | null;
}

const CLOSED_DIALOG: RowDialogState = { open: false, target: null };

export function CollectionsHubPage() {
  const { t } = useTranslation(["collections", "common"]);

  const headingId = useId();
  const tabBaseId = useId();
  const tabPanelId = useId();

  useDocumentTitle(t("collections:meta.hub_title"));

  const [searchParams, setSearchParams] = useSearchParams();
  const parsedFilters = useMemo(() => parseCollectionFilters(searchParams), [searchParams]);
  const activeScope: CollectionScope = parsedFilters.scope ?? "accessible";

  const effectiveFilters: CollectionFilterState = useMemo(
    () => ({
      scope: activeScope,
      q: parsedFilters.q,
    }),
    [activeScope, parsedFilters.q],
  );

  const updateFilters = useCallback(
    (next: CollectionFilterState, replace = false) => {
      setSearchParams(serializeCollectionFilters(next), { replace });
    },
    [setSearchParams],
  );

  const search = useDebouncedSearch(
    parsedFilters.q,
    useCallback(
      (nextQ) => {
        updateFilters({ ...effectiveFilters, q: nextQ }, true);
      },
      [effectiveFilters, updateFilters],
    ),
  );

  const collectionsQuery = useInfiniteQuery(
    collectionListInfiniteOptions(apiClient, effectiveFilters),
  );
  const enrollmentsQuery = useSRSEnrollmentsQuery();
  const activeSessionsQuery = useActiveStudySessionsQuery();
  const activeSessions = activeSessionsQuery.data?.items ?? EMPTY_SESSIONS;

  const items = useMemo(
    () => collectionsQuery.data?.pages.flatMap((page) => page.items) ?? EMPTY_ITEMS,
    [collectionsQuery.data],
  );
  const total = collectionsQuery.data?.pages[0]?.total ?? 0;
  const activeFilterCount = countActiveCollectionFilters(effectiveFilters);

  const enrollmentById = useMemo(() => {
    const map = new Map<string, SRSEnrollmentDTO>();
    for (const enrollment of enrollmentsQuery.data?.items ?? EMPTY_ENROLLMENTS) {
      map.set(enrollment.rootCollectionId, enrollment);
    }
    return map;
  }, [enrollmentsQuery.data?.items]);

  const resolveEnrollmentState = (collectionId: string): DeckHubEnrollmentState => {
    if (enrollmentsQuery.isPending) {
      return "loading";
    }
    if (enrollmentsQuery.isError) {
      return "error";
    }
    const enrollment = enrollmentById.get(collectionId);
    if (!enrollment) {
      return "unenrolled";
    }
    return enrollment.status;
  };

  const [createOpen, setCreateOpen] = useState(false);
  const [importOpen, setImportOpen] = useState(false);

  // Retain target while closing so ModalDialog stays mounted to restore focus to the row trigger.
  const [practiceDialog, setPracticeDialog] = useState<RowDialogState>(CLOSED_DIALOG);
  const [shareDialog, setShareDialog] = useState<RowDialogState>(CLOSED_DIALOG);
  const [cloneDialog, setCloneDialog] = useState<RowDialogState>(CLOSED_DIALOG);
  const [importSubdeckDialog, setImportSubdeckDialog] = useState<RowDialogState>(CLOSED_DIALOG);
  const [unenrollDialog, setUnenrollDialog] = useState<RowDialogState>(CLOSED_DIALOG);
  const [deleteTargetIsNested, setDeleteTargetIsNested] = useState(false);

  const rowLinkRefs = useRef(new Map<string, HTMLAnchorElement>());
  const searchInputRef = useRef<HTMLInputElement | null>(null);
  // Capture neighbor IDs BEFORE delete mutation/invalidation runs so list refetches cannot race.
  const preDeleteFallbacksRef = useRef<Map<string, string[]>>(new Map());
  const [pendingFocusAfterDelete, setPendingFocusAfterDelete] = useState<{
    deletedId: string;
    fallbackIds: string[];
  } | null>(null);

  const deleteDialog = useDeleteCollectionDialog(undefined, {
    navigateOnDelete: false,
    onAfterDelete: (deleted) => {
      const fallbackIds = preDeleteFallbacksRef.current.get(deleted.id) ?? [];
      preDeleteFallbacksRef.current.delete(deleted.id);
      setPendingFocusAfterDelete({ deletedId: deleted.id, fallbackIds });
    },
  });

  useEffect(() => {
    if (!pendingFocusAfterDelete) {
      return;
    }
    if (items.some((item) => item.id === pendingFocusAfterDelete.deletedId)) {
      return;
    }
    const { fallbackIds } = pendingFocusAfterDelete;
    setPendingFocusAfterDelete(null);
    for (const candidateId of fallbackIds) {
      const el = rowLinkRefs.current.get(candidateId);
      if (el?.isConnected) {
        el.focus({ preventScroll: true });
        return;
      }
    }
    searchInputRef.current?.focus({ preventScroll: true });
  }, [items, pendingFocusAfterDelete]);

  const handleOpenDelete = (collection: CollectionSummaryDTO) => {
    const idx = items.findIndex((item) => item.id === collection.id);
    const fallbackIds: string[] = [];
    if (idx >= 0) {
      const nextItem = items[idx + 1];
      const prevItem = items[idx - 1];
      if (nextItem) {
        fallbackIds.push(nextItem.id);
      }
      if (prevItem) {
        fallbackIds.push(prevItem.id);
      }
    }
    preDeleteFallbacksRef.current.set(collection.id, fallbackIds);
    setDeleteTargetIsNested(collection.childCount > 0);
    deleteDialog.openConfirmFor({
      id: collection.id,
      title: collection.title,
      parentId: null,
    });
  };

  const clearFilters = () => {
    updateFilters({ scope: activeScope });
  };

  const tabItems = useMemo<readonly TabItem<CollectionScope>[]>(
    () =>
      COLLECTION_HUB_TABS.map((scope) => ({
        id: scope,
        label: t(`collections:hub.tabs.${scope}`),
        icon: HUB_TAB_ICONS[scope],
        count:
          activeScope === scope && !collectionsQuery.isPending && !collectionsQuery.isError
            ? total
            : undefined,
      })),
    [t, activeScope, collectionsQuery.isPending, collectionsQuery.isError, total],
  );

  const emptyTitle =
    activeFilterCount > 0
      ? t("collections:hub.empty.filtered_title")
      : t(`collections:hub.empty.${activeScope}_title`);
  const emptyBody =
    activeFilterCount > 0
      ? t("collections:hub.empty.filtered_body")
      : t(`collections:hub.empty.${activeScope}_body`);
  const emptyArt = EMPTY_ART_BY_SCOPE[activeScope];
  const EmptyArtSvg = emptyArt.Component;

  const emptyAction =
    activeFilterCount > 0 ? (
      <Button variant="secondary" onClick={clearFilters}>
        {t("collections:hub.empty.clear_filters")}
      </Button>
    ) : activeScope === "mine" ? (
      <>
        <Button variant="primary" leadingIcon="plus" onClick={() => setCreateOpen(true)}>
          {t("collections:hub.new_collection")}
        </Button>
        <Button as={Link} to="/guides/deck-authoring" variant="ghost" leadingIcon="book-open">
          {t("collections:guides.authoring_link")}
        </Button>
      </>
    ) : activeScope === "accessible" ? (
      <Button as={Link} to="/guides/deck-authoring" variant="secondary" leadingIcon="book-open">
        {t("collections:guides.authoring_link")}
      </Button>
    ) : undefined;

  return (
    <section className="collections-page" aria-labelledby={headingId}>
      <PageHeader
        title={t("collections:hub.title")}
        titleId={headingId}
        lead={t("collections:hub.lead")}
        divider={false}
        actions={
          <div className="collections-head-actions">
            <Button variant="secondary" leadingIcon="upload" onClick={() => setImportOpen(true)}>
              {t("collections:actions.import")}
            </Button>
            <Button variant="primary" leadingIcon="plus" onClick={() => setCreateOpen(true)}>
              {t("collections:hub.new_collection")}
            </Button>
          </div>
        }
      />

      <ActivePracticeSessionsBar sessions={activeSessions} showDeckTitle />

      <Tabs
        idBase={tabBaseId}
        panelId={tabPanelId}
        ariaLabel={t("collections:hub.tabs.label")}
        bordered
        items={tabItems}
        value={activeScope}
        onChange={(scope) => updateFilters({ ...effectiveFilters, scope })}
      />

      <div
        id={tabPanelId}
        role="tabpanel"
        aria-labelledby={getTabId(tabBaseId, activeScope)}
        className="collections-tabpanel"
      >
        <div className="collections-toolbar">
          <FormField as="search" className="collections-search-field">
            <FormField.Label>{t("collections:hub.filters.search_label")}</FormField.Label>
            <FormField.Input
              ref={searchInputRef}
              type="search"
              startIcon="search"
              placeholder={t("collections:hub.filters.search_placeholder")}
              autoComplete="off"
              value={search.inputValue}
              onChange={(event) => search.handleChange(event.target.value)}
              onClear={search.clear}
              clearLabel={t("common:spotlight.clear_search")}
              onCompositionStart={search.handleCompositionStart}
              onCompositionEnd={(event) => search.handleCompositionEnd(event.currentTarget.value)}
            />
          </FormField>

          <Button
            variant="ghost"
            disabled={activeFilterCount === 0}
            aria-label={t("collections:hub.empty.clear_filters")}
            onClick={clearFilters}
          >
            {t("collections:hub.filters.clear")}
          </Button>
        </div>

        {collectionsQuery.isError && (
          <ApiErrorBanner error={collectionsQuery.error} namespace="collections" />
        )}

        {collectionsQuery.isPending && (
          <p className="loading-indicator" role="status">
            {t("collections:hub.loading")}
          </p>
        )}

        {!collectionsQuery.isPending && !collectionsQuery.isError && items.length === 0 && (
          <EmptyState
            illustration={
              activeFilterCount > 0 ? (
                "fallen-leaves"
              ) : (
                <EmptyArtSvg
                  className="collections-empty-art"
                  data-illustration={emptyArt.id}
                  aria-hidden="true"
                  focusable="false"
                />
              )
            }
            title={emptyTitle}
            description={emptyBody}
            aria-label={emptyTitle}
            action={emptyAction}
          />
        )}

        {items.length > 0 && (
          <ul className="collections-list">
            {items.map((col) => (
              <DeckHubRow
                key={col.id}
                collection={col}
                enrollmentState={resolveEnrollmentState(col.id)}
                linkRef={(el) => {
                  if (el) {
                    rowLinkRefs.current.set(col.id, el);
                  } else {
                    rowLinkRefs.current.delete(col.id);
                  }
                }}
                onPractice={(target) => setPracticeDialog({ open: true, target })}
                onShare={(target) => setShareDialog({ open: true, target })}
                onClone={(target) => setCloneDialog({ open: true, target })}
                onImportSubdeck={(target) => setImportSubdeckDialog({ open: true, target })}
                onUnenroll={(target) => setUnenrollDialog({ open: true, target })}
                onDelete={handleOpenDelete}
              />
            ))}
          </ul>
        )}

        {items.length > 0 && (
          <ListPagination
            summary={t("collections:hub.showing", { shown: items.length, total })}
            hasMore={collectionsQuery.hasNextPage}
            isLoading={collectionsQuery.isFetchingNextPage}
            onLoadMore={() => void collectionsQuery.fetchNextPage()}
            loadMoreLabel={t("collections:hub.load_more")}
          />
        )}
      </div>

      {practiceDialog.target && (
        <StudyLaunchDialog
          key={`practice-${practiceDialog.target.id}`}
          open={practiceDialog.open}
          onClose={() => setPracticeDialog((prev) => ({ ...prev, open: false }))}
          collection={practiceDialog.target}
          activeSessions={activeSessions.filter(
            (s) => s.source.collectionId === practiceDialog.target?.id,
          )}
        />
      )}

      {shareDialog.target && (
        <ShareCollectionDialog
          key={`share-${shareDialog.target.id}`}
          open={shareDialog.open}
          onClose={() => setShareDialog((prev) => ({ ...prev, open: false }))}
          collectionId={shareDialog.target.id}
          collectionTitle={shareDialog.target.title}
        />
      )}

      {cloneDialog.target && (
        <CloneCollectionDialog
          key={`clone-${cloneDialog.target.id}`}
          open={cloneDialog.open}
          onClose={() => setCloneDialog((prev) => ({ ...prev, open: false }))}
          collectionId={cloneDialog.target.id}
          initialTitle={cloneDialog.target.title}
          initialDescription={cloneDialog.target.description as RichDoc | null}
        />
      )}

      {importSubdeckDialog.target && (
        <ImportCollectionDialog
          key={`import-${importSubdeckDialog.target.id}`}
          open={importSubdeckDialog.open}
          onClose={() => setImportSubdeckDialog((prev) => ({ ...prev, open: false }))}
          parentId={importSubdeckDialog.target.id}
          parentTitle={importSubdeckDialog.target.title}
        />
      )}

      {unenrollDialog.target && (
        <UnenrollDeckDialog
          key={`unenroll-${unenrollDialog.target.id}`}
          open={unenrollDialog.open}
          collectionId={unenrollDialog.target.id}
          deckTitle={unenrollDialog.target.title}
          onClose={() => setUnenrollDialog((prev) => ({ ...prev, open: false }))}
        />
      )}

      <DeleteCollectionConfirm
        open={deleteDialog.open}
        collectionTitle={deleteDialog.target?.title ?? ""}
        isNested={deleteTargetIsNested}
        isPending={deleteDialog.isPending}
        error={deleteDialog.error}
        onConfirm={deleteDialog.confirmDelete}
        onCancel={deleteDialog.closeConfirm}
      />

      <ImportCollectionDialog open={importOpen} onClose={() => setImportOpen(false)} />
      <CreateCollectionDialog open={createOpen} onClose={() => setCreateOpen(false)} />
    </section>
  );
}
