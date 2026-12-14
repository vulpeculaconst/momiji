import "./collections.css";
import type { CollectionKind, CollectionVisibility } from "@momiji/core/api";
import {
  COLLECTION_KINDS,
  COLLECTION_LIMITS,
  type CollectionFilterState,
  type CollectionScope,
  collectionKeys,
  countActiveCollectionFilters,
  parseCollectionFilters,
  serializeCollectionFilters,
  toCollectionListParams,
} from "@momiji/core/collections";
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
import CollectionPublishedEmptySvg from "../../icons/collection-published-empty.svg?react";
import CollectionSharedEmptySvg from "../../icons/collection-shared-empty.svg?react";
import CollectionSubscribedEmptySvg from "../../icons/collection-subscribed-empty.svg?react";
import CollectionWahonEmptySvg from "../../icons/collection-wahon-empty.svg?react";
import { apiClient } from "../../lib/api";
import { useDebouncedSearch } from "../../lib/useDebouncedSearch";
import {
  FallenLeavesIllustration,
  FormattedTime,
  getTabId,
  Icon,
  type IconName,
  ModalDialog,
  SegmentedControl,
  type SegmentedControlOption,
  type TabItem,
  Tabs,
  UserAvatar,
  useToast,
} from "../../ui";
import { useAuth } from "../auth";
import { OverlayErrorBanner } from "../overlays/OverlayErrorBanner";
import { CollectionFieldError, hasCollectionFieldError } from "./CollectionFieldError";
import { canPublishCollections, useDocumentTitle } from "./shared";

const COLLECTIONS_PAGE_SIZE = 24;
const HUB_TABS: readonly CollectionScope[] = [
  "accessible",
  "mine",
  "shared",
  "subscribed",
  "published",
];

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
  const { t } = useTranslation(["collections", "common"]);
  const { user } = useAuth();
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const toast = useToast();

  const headingId = useId();
  const tabBaseId = useId();
  const tabPanelId = useId();
  const searchId = useId();
  const createKindLabelId = useId();
  const createKindErrId = useId();
  const createTitleId = useId();
  const createTitleErrId = useId();
  const createDescId = useId();
  const createDescErrId = useId();
  const createVisLabelId = useId();
  const createVisErrId = useId();

  useDocumentTitle(t("collections:meta.hub_title"));

  const [searchParams, setSearchParams] = useSearchParams();
  const parsedFilters = useMemo(() => parseCollectionFilters(searchParams), [searchParams]);
  const activeScope: CollectionScope = parsedFilters.scope ?? "accessible";

  const effectiveFilters: CollectionFilterState = useMemo(
    () => ({
      scope: activeScope,
      kind: parsedFilters.kind,
      q: parsedFilters.q,
    }),
    [activeScope, parsedFilters.kind, parsedFilters.q],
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

  const listParams = useMemo(
    () => toCollectionListParams(effectiveFilters, { limit: COLLECTIONS_PAGE_SIZE }),
    [effectiveFilters],
  );

  const collectionsQuery = useInfiniteQuery({
    queryKey: collectionKeys.list(listParams),
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam, signal }) =>
      apiClient.collections.list(
        toCollectionListParams(effectiveFilters, {
          cursor: pageParam,
          limit: COLLECTIONS_PAGE_SIZE,
        }),
        { signal },
      ),
    getNextPageParam: (lastPage) => lastPage.nextCursor || undefined,
  });

  const items = useMemo(
    () => collectionsQuery.data?.pages.flatMap((page) => page.items) ?? [],
    [collectionsQuery.data],
  );
  const total = collectionsQuery.data?.pages[0]?.total ?? 0;
  const activeFilterCount = countActiveCollectionFilters(effectiveFilters);

  const [createOpen, setCreateOpen] = useState(false);
  const [newKind, setNewKind] = useState<CollectionKind>("deck");
  const [newTitle, setNewTitle] = useState("");
  const [newDescription, setNewDescription] = useState("");
  const [newVisibility, setNewVisibility] = useState<CollectionVisibility>("private");

  const allowPublish = canPublishCollections(user);

  const createMutation = useMutation({
    mutationFn: () =>
      apiClient.collections.create({
        kind: newKind,
        title: newTitle.trim(),
        description: newDescription.trim() || undefined,
        visibility: allowPublish ? newVisibility : "private",
      }),
    onSuccess: async (created) => {
      setCreateOpen(false);
      setNewTitle("");
      setNewDescription("");
      setNewKind("deck");
      setNewVisibility("private");
      await queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
      toast.show(created.title, "success");
      void navigate(`/collections/${encodeURIComponent(created.id)}/edit`);
    },
  });

  const kindFilterOptions = useMemo<readonly SegmentedControlOption<"" | CollectionKind>[]>(
    () => [
      { value: "", label: t("collections:hub.filters.kind_all") },
      ...COLLECTION_KINDS.map((kind) => ({
        value: kind,
        label: t(`collections:hub.filters.kind_${kind}`),
      })),
    ],
    [t],
  );

  const kindOptions = useMemo<readonly SegmentedControlOption<CollectionKind>[]>(
    () =>
      COLLECTION_KINDS.map((kind) => ({
        value: kind,
        label: t(`collections:kind.${kind}`),
      })),
    [t],
  );

  const visibilityOptions = useMemo<readonly SegmentedControlOption<CollectionVisibility>[]>(
    () => [
      { value: "private", label: t("collections:visibility.private") },
      { value: "published", label: t("collections:visibility.published") },
    ],
    [t],
  );

  const hasCreateKindErr = hasCollectionFieldError(createMutation.error, "kind");
  const hasCreateTitleErr = hasCollectionFieldError(createMutation.error, "title");
  const hasCreateDescErr = hasCollectionFieldError(createMutation.error, "description");
  const hasCreateVisErr = hasCollectionFieldError(createMutation.error, "visibility");

  const handleOpenCreate = () => {
    createMutation.reset();
    setNewKind("deck");
    setNewTitle("");
    setNewDescription("");
    setNewVisibility("private");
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
      HUB_TABS.map((scope) => ({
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

  return (
    <section className="collections-page" aria-labelledby={headingId}>
      <header className="collections-head">
        <div className="collections-head-copy">
          <span className="eyebrow">{t("collections:hub.eyebrow")}</span>
          <h1 id={headingId}>{t("collections:hub.title")}</h1>
          <p className="hero-lead prose">{t("collections:hub.lead")}</p>
        </div>
        <div className="collections-head-actions">
          <button type="button" className="btn btn-primary" onClick={handleOpenCreate}>
            <Icon name="plus" className="icon-sm" />
            <span>{t("collections:hub.new_collection")}</span>
          </button>
        </div>
      </header>

      <Tabs
        idBase={tabBaseId}
        panelId={tabPanelId}
        ariaLabel={t("collections:hub.tabs.label")}
        bordered
        items={tabItems}
        value={activeScope}
        onChange={(scope) => updateFilters({ ...effectiveFilters, scope })}
        endSlot={
          <SegmentedControl
            mode="toggle"
            ariaLabel={t("collections:hub.filters.kind_label")}
            value={effectiveFilters.kind ?? ""}
            options={kindFilterOptions}
            onChange={(val) => updateFilters({ ...effectiveFilters, kind: val || undefined })}
          />
        }
      />

      <div
        id={tabPanelId}
        role="tabpanel"
        aria-labelledby={getTabId(tabBaseId, activeScope)}
        className="collections-tabpanel"
      >
        <div className="collections-toolbar">
          <search className="collections-search-field">
            <label className="collection-field-label" htmlFor={searchId}>
              {t("collections:hub.filters.search_label")}
            </label>
            <div className="collections-search-wrap">
              <input
                id={searchId}
                type="search"
                className="field-control collections-search-input"
                placeholder={t("collections:hub.filters.search_placeholder")}
                autoComplete="off"
                value={search.inputValue}
                onChange={(event) => search.handleChange(event.target.value)}
                onCompositionStart={search.handleCompositionStart}
                onCompositionEnd={(event) => search.handleCompositionEnd(event.currentTarget.value)}
              />
              {search.inputValue.length > 0 && (
                <button
                  type="button"
                  className="collections-search-clear"
                  aria-label={t("common:spotlight.clear_search")}
                  onClick={search.clear}
                >
                  <Icon name="close" className="icon-sm" />
                </button>
              )}
            </div>
          </search>

          <button
            type="button"
            className="btn btn-ghost"
            disabled={activeFilterCount === 0}
            aria-label={t("collections:hub.empty.clear_filters")}
            onClick={clearFilters}
          >
            {t("collections:hub.filters.clear")}
          </button>
        </div>

        {collectionsQuery.isError && (
          <OverlayErrorBanner error={collectionsQuery.error} namespace="collections" />
        )}

        {collectionsQuery.isPending && (
          <p className="loading-indicator" role="status">
            {t("collections:hub.loading")}
          </p>
        )}

        {!collectionsQuery.isPending && !collectionsQuery.isError && items.length === 0 && (
          <section
            className="collections-empty collections-empty--illustrated"
            aria-label={emptyTitle}
            aria-live="polite"
          >
            <div className="collections-empty-top">
              {activeFilterCount > 0 ? (
                <FallenLeavesIllustration />
              ) : (
                <EmptyArtSvg
                  className="collections-empty-art"
                  data-illustration={emptyArt.id}
                  aria-hidden="true"
                  focusable="false"
                />
              )}
              <div className="collections-empty-copy">
                <h2>{emptyTitle}</h2>
                <p className="prose">{emptyBody}</p>
              </div>
            </div>
            {(activeFilterCount > 0 || activeScope === "mine") && (
              <div className="collections-empty-actions">
                {activeFilterCount > 0 ? (
                  <button type="button" className="btn btn-secondary" onClick={clearFilters}>
                    {t("collections:hub.empty.clear_filters")}
                  </button>
                ) : (
                  <button type="button" className="btn btn-primary" onClick={handleOpenCreate}>
                    <Icon name="plus" className="icon-sm" />
                    <span>{t("collections:hub.new_collection")}</span>
                  </button>
                )}
              </div>
            )}
          </section>
        )}

        {items.length > 0 && (
          <ul className="collections-list">
            {items.map((col) => {
              const ownerName = col.owner.displayName.trim() || `@${col.owner.username}`;
              return (
                <li key={col.id} className="collection-card-row">
                  <Link
                    className="collection-card-link"
                    to={`/collections/${encodeURIComponent(col.id)}`}
                  >
                    <div className="collection-card-top">
                      <span className="collection-card-title">{col.title}</span>
                      <span className="collection-card-badges">
                        <span className="chip">{t(`collections:kind.${col.kind}`)}</span>
                        <span className="badge">
                          {t(`collections:visibility.${col.visibility}`)}
                        </span>
                        {col.isSubscribed && (
                          <span className="chip chip-phonetic">
                            {t("collections:actions.subscribed")}
                          </span>
                        )}
                      </span>
                    </div>

                    {col.description.trim() && (
                      <p className="collection-card-desc prose">{col.description}</p>
                    )}

                    <div className="collection-card-meta">
                      <span className="collection-owner-inline">
                        <UserAvatar
                          username={col.owner.username}
                          displayName={col.owner.displayName}
                          size="xs"
                        />
                        <span>{ownerName}</span>
                      </span>

                      <span className="collection-tabular-meta">
                        {col.kind === "course"
                          ? `${t("collections:counts.units", { count: col.unitCount })} · ${t("collections:counts.items", { count: col.itemCount })}`
                          : t("collections:counts.items", { count: col.itemCount })}
                      </span>

                      <FormattedTime
                        value={col.updatedAt}
                        mode="auto"
                        className="collection-tabular-meta"
                      />
                    </div>
                  </Link>
                </li>
              );
            })}
          </ul>
        )}

        {items.length > 0 && (
          <div className="bookmarks-pagination">
            <p className="collection-tabular-meta">
              {t("collections:hub.showing", { shown: items.length, total })}
            </p>
            {collectionsQuery.hasNextPage && (
              <button
                type="button"
                className="btn btn-secondary"
                disabled={collectionsQuery.isFetchingNextPage}
                onClick={() => void collectionsQuery.fetchNextPage()}
              >
                {t("collections:hub.load_more")}
              </button>
            )}
          </div>
        )}
      </div>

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
        <form onSubmit={handleCreateSubmit}>
          <ModalDialog.Body className="collection-dialog-form">
            <div className="collection-field">
              <span id={createKindLabelId} className="collection-field-label">
                {t("collections:form.kind_label")}
              </span>
              <SegmentedControl
                mode="radio"
                ariaLabelledBy={createKindLabelId}
                value={newKind}
                options={kindOptions}
                invalid={hasCreateKindErr}
                describedBy={hasCreateKindErr ? createKindErrId : undefined}
                disabled={createMutation.isPending}
                onChange={setNewKind}
              />
              <p className="loading-indicator">{t(`collections:form.kind_${newKind}_help`)}</p>
              <CollectionFieldError
                id={createKindErrId}
                error={createMutation.error}
                field="kind"
              />
            </div>

            <div className="collection-field">
              <label className="collection-field-label" htmlFor={createTitleId}>
                {t("collections:form.title_label")}
              </label>
              <input
                id={createTitleId}
                type="text"
                className="field-control"
                maxLength={COLLECTION_LIMITS.maxTitle}
                placeholder={t("collections:form.title_placeholder")}
                required
                disabled={createMutation.isPending}
                aria-invalid={hasCreateTitleErr || undefined}
                aria-describedby={hasCreateTitleErr ? createTitleErrId : undefined}
                value={newTitle}
                onChange={(event) => setNewTitle(event.target.value)}
              />
              <CollectionFieldError
                id={createTitleErrId}
                error={createMutation.error}
                field="title"
              />
            </div>

            <div className="collection-field">
              <label className="collection-field-label" htmlFor={createDescId}>
                {t("collections:form.description_label")}
              </label>
              <textarea
                id={createDescId}
                className="field-control collection-textarea"
                maxLength={COLLECTION_LIMITS.maxDescription}
                placeholder={t("collections:form.description_placeholder")}
                disabled={createMutation.isPending}
                aria-invalid={hasCreateDescErr || undefined}
                aria-describedby={hasCreateDescErr ? createDescErrId : undefined}
                value={newDescription}
                onChange={(event) => setNewDescription(event.target.value)}
              />
              <CollectionFieldError
                id={createDescErrId}
                error={createMutation.error}
                field="description"
              />
            </div>

            {allowPublish && (
              <div className="collection-field">
                <span id={createVisLabelId} className="collection-field-label">
                  {t("collections:form.visibility_label")}
                </span>
                <SegmentedControl
                  mode="radio"
                  ariaLabelledBy={createVisLabelId}
                  value={newVisibility}
                  options={visibilityOptions}
                  invalid={hasCreateVisErr}
                  describedBy={hasCreateVisErr ? createVisErrId : undefined}
                  disabled={createMutation.isPending}
                  onChange={setNewVisibility}
                />
                <CollectionFieldError
                  id={createVisErrId}
                  error={createMutation.error}
                  field="visibility"
                />
              </div>
            )}

            {createMutation.isError && (
              <OverlayErrorBanner
                error={createMutation.error}
                namespace="collections"
                highlightedFields={
                  allowPublish
                    ? ["kind", "title", "description", "visibility"]
                    : ["kind", "title", "description"]
                }
              />
            )}
          </ModalDialog.Body>

          <ModalDialog.Footer>
            <button
              type="button"
              className="btn btn-ghost"
              disabled={createMutation.isPending}
              onClick={() => {
                createMutation.reset();
                setCreateOpen(false);
              }}
            >
              {t("collections:actions.cancel")}
            </button>
            <button
              type="submit"
              className="btn btn-primary"
              disabled={createMutation.isPending || !newTitle.trim()}
              aria-busy={createMutation.isPending || undefined}
            >
              {t("collections:form.create_submit")}
            </button>
          </ModalDialog.Footer>
        </form>
      </ModalDialog>
    </section>
  );
}
