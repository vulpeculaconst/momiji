import "./collections.css";
import type { CollectionVisibility, IncludeComponentsMode } from "@momiji/core/api";
import {
  COLLECTION_LIMITS,
  type CollectionFilterState,
  type CollectionScope,
  collectionKeys,
  countActiveCollectionFilters,
  INCLUDE_COMPONENTS_MODES,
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
  FormField,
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
import {
  CollectionFieldError,
  getCollectionFieldErrorText,
  hasCollectionFieldError,
} from "./CollectionFieldError";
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
  const createVisLabelId = useId();
  const createVisErrId = useId();
  const createCompLabelId = useId();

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
  const [newTitle, setNewTitle] = useState("");
  const [newDescription, setNewDescription] = useState("");
  const [newVisibility, setNewVisibility] = useState<CollectionVisibility>("private");
  const [newIncludeComponents, setNewIncludeComponents] = useState<IncludeComponentsMode>("none");
  const [newSkipEarlier, setNewSkipEarlier] = useState(true);
  const [allowOverlays, setAllowOverlays] = useState(true);
  const [allowReadings, setAllowReadings] = useState(true);
  const [allowMeanings, setAllowMeanings] = useState(true);
  const [allowMnemonics, setAllowMnemonics] = useState(true);

  const allowPublish = canPublishCollections(user);

  const createMutation = useMutation({
    mutationFn: () =>
      apiClient.collections.create({
        title: newTitle.trim(),
        description: newDescription.trim() || undefined,
        visibility: allowPublish ? newVisibility : "private",
        settings: {
          defaultIncludeComponents: newIncludeComponents,
          defaultSkipEarlierItems: newSkipEarlier,
          learnerOverlayPolicy: {
            allowOverlays,
            allowReadings,
            allowMeanings,
            allowMnemonics,
          },
        },
      }),
    onSuccess: async (created) => {
      setCreateOpen(false);
      await queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
      toast.show(created.title, "success");
      void navigate(`/decks/${encodeURIComponent(created.id)}/edit`);
    },
  });

  const visibilityOptions = useMemo<readonly SegmentedControlOption<CollectionVisibility>[]>(
    () => [
      { value: "private", label: t("collections:visibility.private") },
      { value: "published", label: t("collections:visibility.published") },
    ],
    [t],
  );

  const includeCompOptions = useMemo<readonly SegmentedControlOption<IncludeComponentsMode>[]>(
    () =>
      INCLUDE_COMPONENTS_MODES.map((mode) => ({
        value: mode,
        label: t(`collections:add_dialog.include_${mode}`),
      })),
    [t],
  );

  const titleError = getCollectionFieldErrorText(createMutation.error, "title", t);
  const descError = getCollectionFieldErrorText(createMutation.error, "description", t);
  const hasCreateVisErr = hasCollectionFieldError(createMutation.error, "visibility");

  const handleOpenCreate = () => {
    createMutation.reset();
    setNewTitle("");
    setNewDescription("");
    setNewVisibility("private");
    setNewIncludeComponents("none");
    setNewSkipEarlier(true);
    setAllowOverlays(true);
    setAllowReadings(true);
    setAllowMeanings(true);
    setAllowMnemonics(true);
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
            <FormField error={titleError} disabled={createMutation.isPending}>
              <FormField.Label>{t("collections:form.title_label")}</FormField.Label>
              <FormField.Input
                type="text"
                maxLength={COLLECTION_LIMITS.maxTitle}
                placeholder={t("collections:form.title_placeholder")}
                required
                value={newTitle}
                onChange={(event) => setNewTitle(event.target.value)}
                onClear={() => setNewTitle("")}
              />
              <FormField.Error />
            </FormField>

            <FormField error={descError} disabled={createMutation.isPending}>
              <FormField.Label>{t("collections:form.description_label")}</FormField.Label>
              <FormField.Textarea
                className="collection-textarea"
                maxLength={COLLECTION_LIMITS.maxDescription}
                placeholder={t("collections:form.description_placeholder")}
                value={newDescription}
                onChange={(event) => setNewDescription(event.target.value)}
                onClear={() => setNewDescription("")}
              />
              <FormField.Error />
            </FormField>

            <details className="collections-details">
              <summary className="collections-details-summary">
                <Icon name="sliders" className="icon-sm" />
                <span>{t("collections:form.more_options")}</span>
              </summary>
              <div className="collections-details-body">
                {allowPublish && (
                  <div className="momiji-field">
                    <span id={createVisLabelId} className="field-label">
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

                <div className="momiji-field">
                  <span id={createCompLabelId} className="field-label">
                    {t("collections:settings.default_components_label")}
                  </span>
                  <SegmentedControl
                    mode="radio"
                    ariaLabelledBy={createCompLabelId}
                    value={newIncludeComponents}
                    options={includeCompOptions}
                    disabled={createMutation.isPending}
                    onChange={setNewIncludeComponents}
                  />
                </div>

                <label className="check-row">
                  <input
                    type="checkbox"
                    checked={newSkipEarlier}
                    disabled={createMutation.isPending}
                    onChange={(event) => setNewSkipEarlier(event.target.checked)}
                  />
                  <span>{t("collections:settings.default_skip_earlier_label")}</span>
                </label>

                <div className="collection-settings-group">
                  <h3 className="collection-settings-group-title">
                    {t("collections:settings.learner_policy_heading")}
                  </h3>
                  <label className="check-row">
                    <input
                      type="checkbox"
                      checked={allowOverlays}
                      disabled={createMutation.isPending}
                      onChange={(event) => setAllowOverlays(event.target.checked)}
                    />
                    <span>{t("collections:settings.allow_overlays_label")}</span>
                  </label>
                  <div className="collection-policy-checks">
                    <label className="check-row">
                      <input
                        type="checkbox"
                        checked={allowReadings}
                        disabled={createMutation.isPending || !allowOverlays}
                        onChange={(event) => setAllowReadings(event.target.checked)}
                      />
                      <span>{t("collections:settings.allow_readings_label")}</span>
                    </label>
                    <label className="check-row">
                      <input
                        type="checkbox"
                        checked={allowMeanings}
                        disabled={createMutation.isPending || !allowOverlays}
                        onChange={(event) => setAllowMeanings(event.target.checked)}
                      />
                      <span>{t("collections:settings.allow_meanings_label")}</span>
                    </label>
                    <label className="check-row">
                      <input
                        type="checkbox"
                        checked={allowMnemonics}
                        disabled={createMutation.isPending || !allowOverlays}
                        onChange={(event) => setAllowMnemonics(event.target.checked)}
                      />
                      <span>{t("collections:settings.allow_mnemonics_label")}</span>
                    </label>
                  </div>
                </div>
              </div>
            </details>

            {createMutation.isError && (
              <OverlayErrorBanner
                error={createMutation.error}
                namespace="collections"
                highlightedFields={
                  allowPublish ? ["title", "description", "visibility"] : ["title", "description"]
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
