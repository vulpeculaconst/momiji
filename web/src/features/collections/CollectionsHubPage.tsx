import "./collections.css";
import type {
  CollectionSummaryDTO,
  CollectionVisibility,
  IncludeComponentsMode,
} from "@momiji/core/api";
import {
  COLLECTION_HUB_TABS,
  type CollectionFilterState,
  type CollectionScope,
  canPublishCollections,
  collectionKeys,
  countActiveCollectionFilters,
  parseCollectionFilters,
  serializeCollectionFilters,
} from "@momiji/core/collections";
import { type RichDoc, richDocExcerpt } from "@momiji/core/richtext";
import CollectionPublishedEmptySvg from "@momiji/icons/collection-published-empty.svg?react";
import CollectionSharedEmptySvg from "@momiji/icons/collection-shared-empty.svg?react";
import CollectionSubscribedEmptySvg from "@momiji/icons/collection-subscribed-empty.svg?react";
import CollectionWahonEmptySvg from "@momiji/icons/collection-wahon-empty.svg?react";
import { useDebouncedSearch, useLocale } from "@momiji/react";
import { collectionListInfiniteOptions } from "@momiji/react/collections";
import { useActiveStudySessionsQuery } from "@momiji/react/study";
import { useInfiniteQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import {
  type ComponentType,
  type FormEvent,
  type SVGProps,
  useCallback,
  useId,
  useMemo,
  useState,
} from "react";
import { useTranslation } from "react-i18next";
import { Link, useNavigate, useSearchParams } from "react-router";
import { apiClient } from "../../lib/api";
import { useDocumentTitle } from "../../lib/useDocumentTitle";
import {
  ApiErrorBanner,
  Button,
  Divider,
  EmptyState,
  FormattedTime,
  FormField,
  getTabId,
  Icon,
  type IconName,
  ListPagination,
  ModalDialog,
  PageHeader,
  Surface,
  type TabItem,
  Tabs,
  UserIdentity,
  useToast,
} from "../../ui";
import { useAuth } from "../auth";
import { ActivePracticeSessionsBar } from "../study/ActivePracticeSessionsBar";
import { StudyLaunchDialog } from "../study/StudyLaunchDialog";
import { CollectionMetaFields, toApiRichDoc } from "./CollectionMetaFields";
import { CollectionPolicyFields } from "./CollectionPolicyFields";
import { ImportCollectionDialog } from "./ImportCollectionDialog";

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

export function CollectionsHubPage() {
  const { t } = useTranslation(["collections", "common", "study"]);
  const locale = useLocale();
  const { user } = useAuth();
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const toast = useToast();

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
  const activeSessionsQuery = useActiveStudySessionsQuery();
  const activeSessions = activeSessionsQuery.data?.items ?? [];

  const items = useMemo(
    () => collectionsQuery.data?.pages.flatMap((page) => page.items) ?? [],
    [collectionsQuery.data],
  );
  const total = collectionsQuery.data?.pages[0]?.total ?? 0;
  const activeFilterCount = countActiveCollectionFilters(effectiveFilters);

  const [createOpen, setCreateOpen] = useState(false);
  const [importOpen, setImportOpen] = useState(false);
  const [practiceTarget, setPracticeTarget] = useState<CollectionSummaryDTO | null>(null);
  const [newTitle, setNewTitle] = useState("");
  const [newDescription, setNewDescription] = useState<RichDoc | null>(null);
  const [newVisibility, setNewVisibility] = useState<CollectionVisibility>("private");
  const [newIncludeComponents, setNewIncludeComponents] = useState<IncludeComponentsMode>("none");
  const [newSkipEarlier, setNewSkipEarlier] = useState(true);
  const [newEnabledLocales, setNewEnabledLocales] = useState<string[]>([locale]);
  const [newPrimaryLocale, setNewPrimaryLocale] = useState<string>(locale);

  const allowPublish = canPublishCollections(user);

  const createMutation = useMutation({
    mutationFn: () =>
      apiClient.collections.create({
        title: newTitle.trim(),
        description: newDescription ? toApiRichDoc(newDescription) : undefined,
        visibility: allowPublish ? newVisibility : "private",
        settings: {
          defaultIncludeComponents: newIncludeComponents,
          defaultSkipEarlierItems: newSkipEarlier,
          enabledLocales: newEnabledLocales,
          primaryLocale: newPrimaryLocale,
        },
      }),
    onSuccess: async (created) => {
      setCreateOpen(false);
      await queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
      toast.show(t("collections:form.created_toast", { title: created.title }), "success");
      void navigate(`/decks/${encodeURIComponent(created.id)}/edit`);
    },
  });

  const handleOpenCreate = () => {
    createMutation.reset();
    setNewTitle("");
    setNewDescription(null);
    setNewVisibility("private");
    setNewIncludeComponents("none");
    setNewSkipEarlier(true);
    setNewEnabledLocales([locale]);
    setNewPrimaryLocale(locale);
    setCreateOpen(true);
  };

  const handleCreateSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (!newTitle.trim()) {
      return;
    }
    createMutation.mutate();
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
        <Button variant="primary" leadingIcon="plus" onClick={handleOpenCreate}>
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
            <Button variant="primary" leadingIcon="plus" onClick={handleOpenCreate}>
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
            {items.map((col) => {
              // CollectionSummaryDTO.itemCount is already the recursive subtree total.
              const canPractice = col.itemCount > 0;
              const descriptionExcerpt = richDocExcerpt(col.description as RichDoc | null, 180);
              return (
                <li key={col.id} className="collection-card-row">
                  <Link
                    className="collection-card-link"
                    to={`/decks/${encodeURIComponent(col.id)}`}
                  >
                    <div className="collection-card-top">
                      <span className="collection-card-title">{col.title}</span>
                      <span className="collection-card-badges">
                        <span className="badge">
                          {t(`collections:visibility.${col.visibility}`)}
                        </span>
                        {col.isSubscribed && (
                          <span className="chip">
                            <Icon name="bookmark-shiori" className="icon-sm" />
                            <span>{t("collections:actions.subscribed")}</span>
                          </span>
                        )}
                      </span>
                    </div>

                    {descriptionExcerpt && (
                      <p className="collection-card-desc prose">{descriptionExcerpt}</p>
                    )}

                    <div className="collection-card-meta">
                      <UserIdentity
                        displayName={col.owner.displayName}
                        username={col.owner.username}
                        size="xs"
                      />

                      <span className="collection-tabular-meta">
                        {col.childCount > 0
                          ? `${t("collections:counts.decks", { count: col.childCount })} · ${t("collections:counts.items", { count: col.itemCount })}`
                          : t("collections:counts.items", { count: col.itemCount })}
                      </span>

                      <FormattedTime
                        value={col.updatedAt}
                        mode="auto"
                        className="collection-tabular-meta"
                      />
                    </div>
                  </Link>

                  {canPractice && (
                    <Button
                      variant="secondary"
                      className="collection-card-practice-btn"
                      aria-label={t("study:actions.practice_aria", { title: col.title })}
                      onClick={() => setPracticeTarget(col)}
                    >
                      {t("study:actions.practice")}
                    </Button>
                  )}
                </li>
              );
            })}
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

      {practiceTarget && (
        <StudyLaunchDialog
          open
          onClose={() => setPracticeTarget(null)}
          collection={practiceTarget}
          activeSessions={activeSessions.filter((s) => s.source.collectionId === practiceTarget.id)}
        />
      )}

      <ImportCollectionDialog open={importOpen} onClose={() => setImportOpen(false)} />

      <ModalDialog
        open={createOpen}
        onClose={() => {
          createMutation.reset();
          setCreateOpen(false);
        }}
        busy={createMutation.isPending}
        size="md"
        title={t("collections:form.create_title")}
      >
        {createOpen && (
          <form onSubmit={handleCreateSubmit}>
            <ModalDialog.Body className="collection-dialog-form">
              <CollectionMetaFields
                title={newTitle}
                onTitleChange={setNewTitle}
                description={newDescription}
                onDescriptionChange={setNewDescription}
                descriptionEditorVariant="compact"
                error={createMutation.error}
                disabled={createMutation.isPending}
              />

              <Surface variant="well" tone="recessed" padding="none" radius="squircle-sm">
                <details className="collections-details">
                  <summary className="collections-details-summary">
                    <Icon name="sliders" className="icon-sm" />
                    <span>{t("collections:form.more_options")}</span>
                  </summary>
                  <Divider variant="inset" spacing="none" />
                  <div className="collections-details-body">
                    <CollectionPolicyFields
                      variant="modal"
                      showVisibility={allowPublish}
                      visibility={newVisibility}
                      onVisibilityChange={setNewVisibility}
                      allowPublishedOption={allowPublish}
                      defaultIncludeComponents={newIncludeComponents}
                      onDefaultIncludeComponentsChange={setNewIncludeComponents}
                      defaultSkipEarlier={newSkipEarlier}
                      onDefaultSkipEarlierChange={setNewSkipEarlier}
                      enabledLocales={newEnabledLocales}
                      onEnabledLocalesChange={setNewEnabledLocales}
                      primaryLocale={newPrimaryLocale}
                      onPrimaryLocaleChange={setNewPrimaryLocale}
                      error={createMutation.error}
                      disabled={createMutation.isPending}
                    />
                  </div>
                </details>
              </Surface>

              {createMutation.isError && (
                <ApiErrorBanner
                  error={createMutation.error}
                  namespace="collections"
                  highlightedFields={
                    allowPublish ? ["title", "description", "visibility"] : ["title", "description"]
                  }
                />
              )}
            </ModalDialog.Body>

            <ModalDialog.Footer>
              <Button
                variant="ghost"
                disabled={createMutation.isPending}
                onClick={() => {
                  createMutation.reset();
                  setCreateOpen(false);
                }}
              >
                {t("collections:actions.cancel")}
              </Button>
              <Button
                type="submit"
                variant="primary"
                disabled={createMutation.isPending || !newTitle.trim()}
                aria-busy={createMutation.isPending || undefined}
              >
                {t("collections:form.create_submit")}
              </Button>
            </ModalDialog.Footer>
          </form>
        )}
      </ModalDialog>
    </section>
  );
}
