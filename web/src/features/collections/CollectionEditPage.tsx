import "./collections.css";
import {
  ApiError,
  type CollectionDetailDTO,
  type CollectionItemDTO,
  type CollectionVisibility,
  type CourseUnitSummaryDTO,
  type IncludeComponentsMode,
  type OverlayEntryKind,
} from "@momiji/core/api";
import {
  type AddItemsOutcomeSummary,
  COLLECTION_LIMITS,
  collectionKeys,
  formatAddItemsOutcome,
  INCLUDE_COMPONENTS_MODES,
  moveIdByOffset,
  reorderIdsByIndex,
} from "@momiji/core/collections";
import { splitKanjiMeanings } from "@momiji/core/lexicon";
import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useCallback, useEffect, useId, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useParams } from "react-router";
import { apiClient } from "../../lib/api";
import { useDebouncedSearch } from "../../lib/useDebouncedSearch";
import {
  ConfirmDialog,
  Icon,
  ReorderControls,
  SegmentedControl,
  type SegmentedControlOption,
  ThemedSelect,
  type ThemedSelectOption,
} from "../../ui";
import { useAuth } from "../auth";
import { OverlayErrorBanner } from "../overlays/OverlayErrorBanner";
import { CollectionFieldError, hasCollectionFieldError } from "./CollectionFieldError";
import { canPublishCollections, useCollectionsLocale, useDocumentTitle } from "./shared";

const EDIT_ITEMS_PAGE_SIZE = 200;

export function CollectionEditPage() {
  const { collectionId } = useParams<{ collectionId: string }>();
  const { t } = useTranslation(["collections", "overlays", "lexicon", "common"]);
  const { user } = useAuth();
  const locale = useCollectionsLocale();
  const queryClient = useQueryClient();

  const detailQuery = useQuery({
    queryKey: collectionKeys.detail(collectionId ?? "", locale),
    enabled: Boolean(collectionId),
    queryFn: ({ signal }) => apiClient.collections.get(collectionId ?? "", { locale }, { signal }),
  });

  const collection = detailQuery.data;

  useDocumentTitle(
    collection
      ? t("collections:meta.detail_title", { title: collection.title })
      : t("collections:meta.hub_title"),
  );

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
    const isNotFound = detailQuery.error instanceof ApiError && detailQuery.error.status === 404;
    return (
      <section className="collections-page">
        <div className="collection-breadcrumb">
          <Link className="collection-back-link" to="/collections">
            <Icon name="arrow-left" className="icon-sm" />
            <span>{t("collections:actions.back_to_collections")}</span>
          </Link>
        </div>
        {isNotFound ? (
          <div className="collections-empty">
            <h1>{t("collections:err.collection.not_found")}</h1>
            <Link className="btn btn-secondary" to="/collections">
              {t("collections:actions.back_to_collections")}
            </Link>
          </div>
        ) : (
          <OverlayErrorBanner error={detailQuery.error} namespace="collections" />
        )}
      </section>
    );
  }

  if (!collection) {
    return null;
  }

  // Mandatory #46 guardrail: when permissions.canEdit is false, render calm read-only notice and NEVER fire edit mutations.
  if (!collection.permissions.canEdit) {
    return (
      <section className="collections-page">
        <div className="collection-breadcrumb">
          <Link
            className="collection-back-link"
            to={`/collections/${encodeURIComponent(collection.id)}`}
          >
            <Icon name="arrow-left" className="icon-sm" />
            <span>{collection.title}</span>
          </Link>
        </div>
        <div className="collections-empty">
          <h1>{t("common:err.auth.forbidden")}</h1>
          <Link
            className="btn btn-secondary"
            to={`/collections/${encodeURIComponent(collection.id)}`}
          >
            {t("collections:actions.done")}
          </Link>
        </div>
      </section>
    );
  }

  return (
    <CollectionEditWorkbench
      collection={collection}
      locale={locale}
      allowPublish={canPublishCollections(user)}
      queryClient={queryClient}
    />
  );
}

function CollectionEditWorkbench({
  collection,
  locale,
  allowPublish,
  queryClient,
}: {
  collection: CollectionDetailDTO;
  locale: ReturnType<typeof useCollectionsLocale>;
  allowPublish: boolean;
  queryClient: ReturnType<typeof useQueryClient>;
}) {
  const { t } = useTranslation(["collections", "overlays", "lexicon", "common"]);

  const headingId = useId();
  const titleId = useId();
  const titleErrId = useId();
  const descId = useId();
  const descErrId = useId();
  const visLabelId = useId();
  const visErrId = useId();
  const posId = useId();
  const posLabelId = useId();
  const posErrId = useId();
  const newUnitTitleId = useId();
  const newUnitTitleErrId = useId();
  const newUnitDescId = useId();
  const newUnitDescErrId = useId();
  const pickerSearchId = useId();
  const pickerCompLabelId = useId();

  const [title, setTitle] = useState(collection.title);
  const [description, setDescription] = useState(collection.description);
  const [visibility, setVisibility] = useState<CollectionVisibility>(collection.visibility);
  const [position, setPosition] = useState<number>(collection.position ?? 0);
  const [savedNotice, setSavedNotice] = useState(false);

  useEffect(() => {
    setTitle(collection.title);
    setDescription(collection.description);
    setVisibility(collection.visibility);
    setPosition(collection.position ?? 0);
  }, [collection.description, collection.position, collection.title, collection.visibility]);

  const isChildUnit = Boolean(collection.parent);
  const isDirty =
    title !== collection.title ||
    description !== collection.description ||
    (!isChildUnit &&
      collection.permissions.canChangeVisibility &&
      visibility !== collection.visibility) ||
    (isChildUnit && position !== (collection.position ?? 0));

  const patchMetadataMutation = useMutation({
    mutationFn: () =>
      apiClient.collections.patch(collection.id, {
        ...(title !== collection.title ? { title: title.trim() } : {}),
        ...(description !== collection.description ? { description } : {}),
        ...(!isChildUnit &&
        collection.permissions.canChangeVisibility &&
        visibility !== collection.visibility
          ? { visibility }
          : {}),
        ...(isChildUnit && position !== (collection.position ?? 0) ? { position } : {}),
      }),
    onSuccess: async (updated) => {
      setSavedNotice(true);
      queryClient.setQueryData(collectionKeys.detail(collection.id, locale), updated);
      await queryClient.invalidateQueries({ queryKey: collectionKeys.details() });
      await queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
    },
  });

  const handleMetadataSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (!isDirty || !title.trim()) {
      return;
    }
    setSavedNotice(false);
    patchMetadataMutation.mutate();
  };

  const visibilityOptions = useMemo<readonly SegmentedControlOption<CollectionVisibility>[]>(() => {
    const opts: SegmentedControlOption<CollectionVisibility>[] = [
      { value: "private", label: t("collections:visibility.private") },
    ];
    if (allowPublish || collection.visibility === "published") {
      opts.push({ value: "published", label: t("collections:visibility.published") });
    }
    return opts;
  }, [allowPublish, collection.visibility, t]);

  const positionOptions = useMemo<readonly ThemedSelectOption<string>[]>(() => {
    const count = collection.parent?.unitCount ?? 1;
    return Array.from({ length: count }, (_, idx) => ({
      value: String(idx),
      label: t("collections:course.unit_position", { position: idx + 1 }),
    }));
  }, [collection.parent?.unitCount, t]);

  // --- Course Units State & Mutations ---
  const [unitsDraft, setUnitsDraft] = useState<CourseUnitSummaryDTO[]>(collection.units);
  const [draggingUnitId, setDraggingUnitId] = useState<string | null>(null);
  const [newUnitTitle, setNewUnitTitle] = useState("");
  const [newUnitDesc, setNewUnitDesc] = useState("");
  const [unitToDelete, setUnitToDelete] = useState<CourseUnitSummaryDTO | null>(null);

  useEffect(() => {
    setUnitsDraft(collection.units);
  }, [collection.units]);

  const createUnitMutation = useMutation({
    mutationFn: () =>
      apiClient.collections.createUnit(collection.id, {
        title: newUnitTitle.trim(),
        description: newUnitDesc.trim() || undefined,
      }),
    onSuccess: async () => {
      setNewUnitTitle("");
      setNewUnitDesc("");
      await queryClient.invalidateQueries({ queryKey: collectionKeys.detail(collection.id) });
      await queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
    },
  });

  const reorderUnitsMutation = useMutation({
    mutationFn: (unitIds: string[]) =>
      apiClient.collections.reorderUnits(collection.id, { unitIds }),
    onError: () => {
      setUnitsDraft(collection.units);
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: collectionKeys.detail(collection.id) });
      await queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
    },
  });

  const deleteUnitMutation = useMutation({
    mutationFn: (unitId: string) => apiClient.collections.delete(unitId),
    onSuccess: async () => {
      setUnitToDelete(null);
      await queryClient.invalidateQueries({ queryKey: collectionKeys.detail(collection.id) });
      await queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
    },
  });

  const commitUnitOrder = (nextIds: string[]) => {
    const byId = new Map(unitsDraft.map((u) => [u.id, u]));
    const reordered = nextIds
      .map((id, idx) => {
        const unit = byId.get(id);
        return unit ? { ...unit, position: idx } : null;
      })
      .filter((u): u is CourseUnitSummaryDTO => u !== null);
    setUnitsDraft(reordered);
    reorderUnitsMutation.mutate(nextIds);
  };

  // --- Deck / Unit Items State & Mutations ---
  const isDeck = collection.kind === "deck";
  const itemsQuery = useInfiniteQuery({
    queryKey: collectionKeys.itemList(collection.id, { locale, limit: EDIT_ITEMS_PAGE_SIZE }),
    enabled: isDeck,
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam, signal }) =>
      apiClient.collections.listItems(
        collection.id,
        { locale, limit: EDIT_ITEMS_PAGE_SIZE, cursor: pageParam },
        { signal },
      ),
    getNextPageParam: (lastPage) => lastPage.nextCursor || undefined,
  });

  useEffect(() => {
    if (
      isDeck &&
      itemsQuery.hasNextPage &&
      !itemsQuery.isFetchingNextPage &&
      !itemsQuery.isFetchNextPageError &&
      !itemsQuery.isError
    ) {
      void itemsQuery.fetchNextPage();
    }
  }, [
    isDeck,
    itemsQuery.hasNextPage,
    itemsQuery.isFetchingNextPage,
    itemsQuery.isFetchNextPageError,
    itemsQuery.isError,
    itemsQuery.fetchNextPage,
  ]);

  const serverItems = useMemo(
    () => itemsQuery.data?.pages.flatMap((page) => page.items) ?? [],
    [itemsQuery.data],
  );
  const [itemsDraft, setItemsDraft] = useState<CollectionItemDTO[]>(serverItems);
  const [draggingEntryId, setDraggingEntryId] = useState<string | null>(null);
  const [editingNoteEntryId, setEditingNoteEntryId] = useState<string | null>(null);
  const [noteDraft, setNoteDraft] = useState("");

  useEffect(() => {
    setItemsDraft(serverItems);
  }, [serverItems]);

  const reorderItemsMutation = useMutation({
    mutationFn: (entryIds: string[]) =>
      apiClient.collections.reorderItems(collection.id, { entryIds }),
    onError: () => {
      setItemsDraft(serverItems);
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: collectionKeys.items(collection.id) });
    },
  });

  const patchItemNoteMutation = useMutation({
    mutationFn: ({ entryId, note }: { entryId: string; note: string }) =>
      apiClient.collections.patchItem(collection.id, entryId, { note }, { locale }),
    onSuccess: async () => {
      setEditingNoteEntryId(null);
      await queryClient.invalidateQueries({ queryKey: collectionKeys.items(collection.id) });
    },
  });

  const removeItemMutation = useMutation({
    mutationFn: (entryId: string) => apiClient.collections.removeItem(collection.id, entryId),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: collectionKeys.items(collection.id) });
      await queryClient.invalidateQueries({ queryKey: collectionKeys.detail(collection.id) });
      await queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
    },
  });

  const commitItemOrder = (nextIds: string[]) => {
    const byId = new Map(itemsDraft.map((item) => [item.entry.id, item]));
    const reordered = nextIds
      .map((id, idx) => {
        const item = byId.get(id);
        return item ? { ...item, position: idx } : null;
      })
      .filter((item): item is CollectionItemDTO => item !== null);
    setItemsDraft(reordered);
    reorderItemsMutation.mutate(nextIds);
  };

  // --- Inline Add Entry Picker ---
  const [pickerKind, setPickerKind] = useState<OverlayEntryKind>("kanji");
  const [pickerDebouncedQ, setPickerDebouncedQ] = useState<string | undefined>(undefined);
  const [pickerIncludeComponents, setPickerIncludeComponents] =
    useState<IncludeComponentsMode>("none");
  const [pickerSkipEarlier, setPickerSkipEarlier] = useState(true);
  const [pickerOutcome, setPickerOutcome] = useState<AddItemsOutcomeSummary | null>(null);

  const pickerSearch = useDebouncedSearch(
    pickerDebouncedQ,
    useCallback((nextQ) => {
      setPickerDebouncedQ(nextQ);
    }, []),
  );

  const pickerKanjiQuery = useQuery({
    queryKey: ["collections", "picker", "kanji", locale, pickerDebouncedQ],
    enabled: isDeck && pickerKind === "kanji",
    queryFn: ({ signal }) =>
      apiClient.kanji.list({ q: pickerDebouncedQ, locale, limit: 8 }, { signal }),
  });

  const pickerRadicalsQuery = useQuery({
    queryKey: ["collections", "picker", "radicals", locale, pickerDebouncedQ],
    enabled: isDeck && pickerKind === "radical",
    queryFn: ({ signal }) =>
      apiClient.radicals.list({ q: pickerDebouncedQ, locale, limit: 8 }, { signal }),
  });

  const addEntryMutation = useMutation({
    mutationFn: (entryId: string) =>
      apiClient.collections.addItems(
        collection.id,
        {
          entries: [{ entryId }],
          includeComponents: pickerKind === "kanji" ? pickerIncludeComponents : "none",
          ...(isChildUnit ? { skipEarlierUnits: pickerSkipEarlier } : {}),
        },
        { locale },
      ),
    onSuccess: async (result) => {
      setPickerOutcome(formatAddItemsOutcome(result));
      await queryClient.invalidateQueries({ queryKey: collectionKeys.items(collection.id) });
      await queryClient.invalidateQueries({ queryKey: collectionKeys.detail(collection.id) });
      await queryClient.invalidateQueries({ queryKey: collectionKeys.lists() });
    },
  });

  const pickerKindOptions = useMemo<readonly SegmentedControlOption<OverlayEntryKind>[]>(
    () => [
      { value: "kanji", label: t("lexicon:tabs.kanji") },
      { value: "radical", label: t("lexicon:tabs.radicals") },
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

  const hasMetaTitleErr = hasCollectionFieldError(patchMetadataMutation.error, "title");
  const hasMetaDescErr = hasCollectionFieldError(patchMetadataMutation.error, "description");
  const hasMetaVisErr = hasCollectionFieldError(patchMetadataMutation.error, "visibility");
  const hasMetaPosErr = hasCollectionFieldError(patchMetadataMutation.error, "position");
  const hasUnitTitleErr = hasCollectionFieldError(createUnitMutation.error, "title");
  const hasUnitDescErr = hasCollectionFieldError(createUnitMutation.error, "description");

  const existingEntrySet = useMemo(
    () => new Set(itemsDraft.map((item) => item.entry.id)),
    [itemsDraft],
  );

  const allItemsLoaded = !itemsQuery.hasNextPage;

  return (
    <section className="collections-page" aria-labelledby={headingId}>
      <nav
        className="collection-breadcrumb"
        aria-label={t("collections:actions.back_to_collections")}
      >
        {collection.parent ? (
          <Link
            className="collection-back-link"
            to={`/collections/${encodeURIComponent(collection.parent.id)}/edit`}
          >
            <Icon name="arrow-left" className="icon-sm" />
            <span>
              {t("collections:actions.back_to_course", { title: collection.parent.title })}
            </span>
          </Link>
        ) : (
          <Link
            className="collection-back-link"
            to={`/collections/${encodeURIComponent(collection.id)}`}
          >
            <Icon name="arrow-left" className="icon-sm" />
            <span>{t("collections:actions.back_to_collections")}</span>
          </Link>
        )}
      </nav>

      <header className="collections-head">
        <div className="collections-head-copy">
          <span className="eyebrow">{t(`collections:kind.${collection.kind}`)}</span>
          <h1 id={headingId}>{collection.title}</h1>
        </div>
        <div className="collections-head-actions">
          <Link
            className="btn btn-secondary"
            to={`/collections/${encodeURIComponent(collection.id)}`}
          >
            {t("collections:actions.done")}
          </Link>
        </div>
      </header>

      <section className="collection-section">
        <h2>{t("collections:form.edit_metadata_heading")}</h2>
        <form className="collection-form-grid" onSubmit={handleMetadataSubmit}>
          <div className="collection-field">
            <label className="collection-field-label" htmlFor={titleId}>
              {t("collections:form.title_label")}
            </label>
            <input
              id={titleId}
              type="text"
              className="field-control"
              maxLength={COLLECTION_LIMITS.maxTitle}
              required
              disabled={patchMetadataMutation.isPending}
              aria-invalid={hasMetaTitleErr || undefined}
              aria-describedby={hasMetaTitleErr ? titleErrId : undefined}
              value={title}
              onChange={(event) => {
                setSavedNotice(false);
                setTitle(event.target.value);
              }}
            />
            <CollectionFieldError
              id={titleErrId}
              error={patchMetadataMutation.error}
              field="title"
            />
          </div>

          <div className="collection-field">
            <label className="collection-field-label" htmlFor={descId}>
              {t("collections:form.description_label")}
            </label>
            <textarea
              id={descId}
              className="field-control collection-textarea"
              maxLength={COLLECTION_LIMITS.maxDescription}
              disabled={patchMetadataMutation.isPending}
              aria-invalid={hasMetaDescErr || undefined}
              aria-describedby={hasMetaDescErr ? descErrId : undefined}
              value={description}
              onChange={(event) => {
                setSavedNotice(false);
                setDescription(event.target.value);
              }}
            />
            <CollectionFieldError
              id={descErrId}
              error={patchMetadataMutation.error}
              field="description"
            />
          </div>

          {!isChildUnit && collection.permissions.canChangeVisibility && (
            <div className="collection-field">
              <span id={visLabelId} className="collection-field-label">
                {t("collections:form.visibility_label")}
              </span>
              <SegmentedControl
                mode="radio"
                ariaLabelledBy={visLabelId}
                value={visibility}
                options={visibilityOptions}
                invalid={hasMetaVisErr}
                describedBy={hasMetaVisErr ? visErrId : undefined}
                disabled={patchMetadataMutation.isPending}
                onChange={(val) => {
                  setSavedNotice(false);
                  setVisibility(val);
                }}
              />
              <CollectionFieldError
                id={visErrId}
                error={patchMetadataMutation.error}
                field="visibility"
              />
            </div>
          )}

          {isChildUnit && (
            <div className="collection-field">
              <label id={posLabelId} className="collection-field-label" htmlFor={posId}>
                {t("collections:course.units_heading")}
              </label>
              <ThemedSelect
                id={posId}
                labelId={posLabelId}
                value={String(position)}
                options={positionOptions}
                invalid={hasMetaPosErr}
                describedBy={hasMetaPosErr ? posErrId : undefined}
                disabled={patchMetadataMutation.isPending}
                onChange={(val) => {
                  setSavedNotice(false);
                  setPosition(Number.parseInt(val, 10));
                }}
              />
              <CollectionFieldError
                id={posErrId}
                error={patchMetadataMutation.error}
                field="position"
              />
            </div>
          )}

          {patchMetadataMutation.isError && (
            <OverlayErrorBanner
              error={patchMetadataMutation.error}
              namespace="collections"
              highlightedFields={
                isChildUnit
                  ? ["title", "description", "position"]
                  : ["title", "description", "visibility"]
              }
            />
          )}

          <div className="collection-save-row">
            <button
              type="submit"
              className="btn btn-primary"
              disabled={!isDirty || !title.trim() || patchMetadataMutation.isPending}
              aria-busy={patchMetadataMutation.isPending || undefined}
            >
              {t("collections:actions.save")}
            </button>
            {savedNotice && !isDirty && (
              <span className="collection-saved-status" role="status">
                <Icon name="check" className="icon-sm" />
                <span>{t("collections:actions.saved")}</span>
              </span>
            )}
          </div>
        </form>
      </section>

      {collection.kind === "course" ? (
        <section className="collection-section">
          <h2>{t("collections:course.units_heading")}</h2>

          {reorderUnitsMutation.isError && (
            <OverlayErrorBanner error={reorderUnitsMutation.error} namespace="collections" />
          )}

          {unitsDraft.length === 0 ? (
            <div className="collections-empty">
              <h3>{t("collections:course.empty_units_title")}</h3>
              <p className="prose">{t("collections:course.empty_units_body")}</p>
            </div>
          ) : (
            <ul
              className="collection-unit-list"
              aria-label={t("collections:course.reorder_units_label")}
            >
              {unitsDraft.map((unit, idx) => {
                const unitIds = unitsDraft.map((u) => u.id);
                return (
                  <li
                    key={unit.id}
                    draggable={!reorderUnitsMutation.isPending}
                    className={
                      draggingUnitId === unit.id
                        ? "collection-unit-row collection-dragging-row"
                        : "collection-unit-row"
                    }
                    onDragStart={(event) => {
                      setDraggingUnitId(unit.id);
                      event.dataTransfer?.setData("text/plain", unit.id);
                    }}
                    onDragOver={(event) => {
                      event.preventDefault();
                    }}
                    onDrop={(event) => {
                      event.preventDefault();
                      const sourceId =
                        draggingUnitId ?? event.dataTransfer?.getData("text/plain") ?? "";
                      setDraggingUnitId(null);
                      const fromIndex = unitIds.indexOf(sourceId);
                      if (fromIndex !== -1 && fromIndex !== idx) {
                        commitUnitOrder(reorderIdsByIndex(unitIds, fromIndex, idx));
                      }
                    }}
                    onDragEnd={() => setDraggingUnitId(null)}
                  >
                    <div className="collection-unit-link">
                      <span className="collection-unit-title-row">
                        <span className="collection-unit-pos">
                          {t("collections:course.unit_position", { position: idx + 1 })}
                        </span>
                        <span className="collection-unit-title">{unit.title}</span>
                        <span className="badge collection-tabular-meta">
                          {t("collections:counts.items", { count: unit.itemCount })}
                        </span>
                      </span>
                      {unit.description?.trim() && (
                        <span className="collection-card-desc prose">{unit.description}</span>
                      )}
                    </div>

                    <div className="collection-item-actions">
                      <ReorderControls
                        showDragHandle
                        index={idx}
                        total={unitsDraft.length}
                        itemLabel={unit.title}
                        dragHandleLabel={t("collections:actions.reorder_item", {
                          item: unit.title,
                        })}
                        disabled={reorderUnitsMutation.isPending}
                        onMoveUp={() => commitUnitOrder(moveIdByOffset(unitIds, unit.id, -1))}
                        onMoveDown={() => commitUnitOrder(moveIdByOffset(unitIds, unit.id, 1))}
                      />
                      <Link
                        className="btn btn-secondary"
                        to={`/collections/${encodeURIComponent(unit.id)}/edit`}
                      >
                        <Icon name="pencil" className="icon-sm" />
                        <span>{t("collections:actions.edit")}</span>
                      </Link>
                      <button
                        type="button"
                        className="btn btn-danger-ghost"
                        aria-label={`${t("collections:actions.delete")} ${unit.title}`}
                        onClick={() => {
                          deleteUnitMutation.reset();
                          setUnitToDelete(unit);
                        }}
                      >
                        <Icon name="trash" className="icon-sm" />
                        <span>{t("collections:actions.delete")}</span>
                      </button>
                    </div>
                  </li>
                );
              })}
            </ul>
          )}

          <form
            className="collection-add-unit-form"
            onSubmit={(event) => {
              event.preventDefault();
              if (!newUnitTitle.trim()) {
                return;
              }
              createUnitMutation.mutate();
            }}
          >
            <h3>{t("collections:course.new_unit_title")}</h3>
            <div className="collection-field">
              <label className="collection-field-label" htmlFor={newUnitTitleId}>
                {t("collections:course.unit_title_label")}
              </label>
              <input
                id={newUnitTitleId}
                type="text"
                className="field-control"
                maxLength={COLLECTION_LIMITS.maxTitle}
                placeholder={t("collections:course.unit_title_placeholder")}
                disabled={createUnitMutation.isPending}
                aria-invalid={hasUnitTitleErr || undefined}
                aria-describedby={hasUnitTitleErr ? newUnitTitleErrId : undefined}
                value={newUnitTitle}
                onChange={(event) => setNewUnitTitle(event.target.value)}
              />
              <CollectionFieldError
                id={newUnitTitleErrId}
                error={createUnitMutation.error}
                field="title"
              />
            </div>
            <div className="collection-field">
              <label className="collection-field-label" htmlFor={newUnitDescId}>
                {t("collections:course.unit_description_label")}
              </label>
              <input
                id={newUnitDescId}
                type="text"
                className="field-control"
                maxLength={COLLECTION_LIMITS.maxDescription}
                disabled={createUnitMutation.isPending}
                aria-invalid={hasUnitDescErr || undefined}
                aria-describedby={hasUnitDescErr ? newUnitDescErrId : undefined}
                value={newUnitDesc}
                onChange={(event) => setNewUnitDesc(event.target.value)}
              />
              <CollectionFieldError
                id={newUnitDescErrId}
                error={createUnitMutation.error}
                field="description"
              />
            </div>
            {createUnitMutation.isError && (
              <OverlayErrorBanner
                error={createUnitMutation.error}
                namespace="collections"
                highlightedFields={["title", "description"]}
              />
            )}
            <div>
              <button
                type="submit"
                className="btn btn-secondary"
                disabled={createUnitMutation.isPending || !newUnitTitle.trim()}
                aria-busy={createUnitMutation.isPending || undefined}
              >
                <Icon name="plus" className="icon-sm" />
                <span>{t("collections:course.add_unit")}</span>
              </button>
            </div>
          </form>

          <ConfirmDialog
            open={unitToDelete !== null}
            title={t("collections:course.delete_unit_title")}
            description={
              unitToDelete
                ? t("collections:course.delete_unit_body", { title: unitToDelete.title })
                : undefined
            }
            confirmLabel={t("collections:actions.delete")}
            cancelLabel={t("collections:actions.cancel")}
            variant="danger"
            busy={deleteUnitMutation.isPending}
            onConfirm={() => {
              if (unitToDelete) {
                deleteUnitMutation.mutate(unitToDelete.id);
              }
            }}
            onCancel={() => {
              deleteUnitMutation.reset();
              setUnitToDelete(null);
            }}
          >
            {deleteUnitMutation.isError && (
              <OverlayErrorBanner error={deleteUnitMutation.error} namespace="collections" />
            )}
          </ConfirmDialog>
        </section>
      ) : (
        <section className="collection-section">
          <div className="collection-section-head">
            <h2>{t("collections:items.heading")}</h2>
            <span className="collection-tabular-meta">
              {t("collections:counts.items", { count: itemsDraft.length })}
            </span>
          </div>

          <div className="collection-picker-panel">
            <div className="collection-picker-controls">
              <SegmentedControl
                mode="toggle"
                ariaLabel={t("collections:items.kind_filter_label")}
                value={pickerKind}
                options={pickerKindOptions}
                onChange={(nextKind) => {
                  setPickerKind(nextKind);
                  setPickerOutcome(null);
                }}
              />

              <search className="collections-search-field">
                <label className="visually-hidden" htmlFor={pickerSearchId}>
                  {pickerKind === "kanji"
                    ? t("lexicon:filters.search_kanji_label")
                    : t("lexicon:filters.search_radicals_label")}
                </label>
                <input
                  id={pickerSearchId}
                  type="search"
                  className="field-control"
                  placeholder={
                    pickerKind === "kanji"
                      ? t("lexicon:filters.search_kanji_placeholder")
                      : t("lexicon:filters.search_radicals_placeholder")
                  }
                  autoComplete="off"
                  value={pickerSearch.inputValue}
                  onChange={(event) => pickerSearch.handleChange(event.target.value)}
                  onCompositionStart={pickerSearch.handleCompositionStart}
                  onCompositionEnd={(event) =>
                    pickerSearch.handleCompositionEnd(event.currentTarget.value)
                  }
                />
              </search>

              {pickerKind === "kanji" && (
                <div className="collection-field">
                  <span id={pickerCompLabelId} className="collection-field-label">
                    {t("collections:add_dialog.include_components_label")}
                  </span>
                  <SegmentedControl
                    mode="radio"
                    ariaLabelledBy={pickerCompLabelId}
                    value={pickerIncludeComponents}
                    options={includeCompOptions}
                    onChange={setPickerIncludeComponents}
                  />
                </div>
              )}
            </div>

            {isChildUnit && (
              <label className="check-row">
                <input
                  type="checkbox"
                  checked={pickerSkipEarlier}
                  onChange={(event) => setPickerSkipEarlier(event.target.checked)}
                />
                <span>{t("collections:add_dialog.skip_earlier_units")}</span>
              </label>
            )}

            {addEntryMutation.isError && (
              <OverlayErrorBanner error={addEntryMutation.error} namespace="collections" />
            )}

            {pickerOutcome && (
              <div className="collection-outcome-box" role="status">
                <p>
                  {pickerOutcome.componentAddedCount > 0
                    ? t("collections:outcome.added_with_components", {
                        count: pickerOutcome.addedCount,
                        components: pickerOutcome.componentAddedCount,
                      })
                    : t("collections:outcome.added", { count: pickerOutcome.addedCount })}
                </p>
              </div>
            )}

            {pickerKind === "kanji" && pickerKanjiQuery.data && (
              <ul className="collection-picker-results">
                {pickerKanjiQuery.data.items.map((item) => {
                  const split = splitKanjiMeanings(item.meanings);
                  const gloss = (split.primary.length > 0 ? split.primary : split.secondary)
                    .map((m) => m.text)
                    .join(", ");
                  const alreadyInList = existingEntrySet.has(item.id);
                  return (
                    <li key={item.id} className="collection-picker-result-row">
                      <span className="collection-picker-result-info">
                        <span className="collection-item-glyph" lang="ja">
                          {item.character}
                        </span>
                        <span>{gloss}</span>
                      </span>
                      <button
                        type="button"
                        className="btn btn-secondary"
                        disabled={addEntryMutation.isPending || alreadyInList}
                        onClick={() => addEntryMutation.mutate(item.id)}
                      >
                        {alreadyInList
                          ? t("collections:items.already_in_collection")
                          : t("collections:actions.add")}
                      </button>
                    </li>
                  );
                })}
              </ul>
            )}

            {pickerKind === "radical" && pickerRadicalsQuery.data && (
              <ul className="collection-picker-results">
                {pickerRadicalsQuery.data.items.map((item) => {
                  const alreadyInList = existingEntrySet.has(item.id);
                  return (
                    <li key={item.id} className="collection-picker-result-row">
                      <span className="collection-picker-result-info">
                        {item.character ? (
                          <span className="collection-item-glyph" lang="ja">
                            {item.character}
                          </span>
                        ) : (
                          <span className="collection-item-slug">{item.slug}</span>
                        )}
                        <span>{item.name}</span>
                      </span>
                      <button
                        type="button"
                        className="btn btn-secondary"
                        disabled={addEntryMutation.isPending || alreadyInList}
                        onClick={() => addEntryMutation.mutate(item.id)}
                      >
                        {alreadyInList
                          ? t("collections:items.already_in_collection")
                          : t("collections:actions.add")}
                      </button>
                    </li>
                  );
                })}
              </ul>
            )}
          </div>

          {itemsQuery.isError && (
            <OverlayErrorBanner error={itemsQuery.error} namespace="collections" />
          )}
          {reorderItemsMutation.isError && (
            <OverlayErrorBanner error={reorderItemsMutation.error} namespace="collections" />
          )}
          {patchItemNoteMutation.isError && (
            <OverlayErrorBanner error={patchItemNoteMutation.error} namespace="collections" />
          )}
          {removeItemMutation.isError && (
            <OverlayErrorBanner error={removeItemMutation.error} namespace="collections" />
          )}

          {itemsQuery.isPending ? (
            <p className="loading-indicator" role="status">
              {t("collections:hub.loading")}
            </p>
          ) : itemsDraft.length === 0 ? (
            <div className="collections-empty">
              <h3>{t("collections:items.empty_title")}</h3>
              <p className="prose">{t("collections:items.empty_body")}</p>
            </div>
          ) : (
            <ul
              className="collection-items-list"
              aria-label={t("collections:items.reorder_items_label")}
            >
              {itemsDraft.map((item, idx) => {
                const entryIds = itemsDraft.map((entryItem) => entryItem.entry.id);
                const isEditingNote = editingNoteEntryId === item.entry.id;

                return (
                  <li
                    key={item.entry.id}
                    draggable={allItemsLoaded && !reorderItemsMutation.isPending}
                    className={
                      draggingEntryId === item.entry.id
                        ? "collection-item-row collection-dragging-row"
                        : "collection-item-row"
                    }
                    onDragStart={(event) => {
                      setDraggingEntryId(item.entry.id);
                      event.dataTransfer?.setData("text/plain", item.entry.id);
                    }}
                    onDragOver={(event) => {
                      event.preventDefault();
                    }}
                    onDrop={(event) => {
                      event.preventDefault();
                      const sourceId =
                        draggingEntryId ?? event.dataTransfer?.getData("text/plain") ?? "";
                      setDraggingEntryId(null);
                      const fromIndex = entryIds.indexOf(sourceId);
                      if (allItemsLoaded && fromIndex !== -1 && fromIndex !== idx) {
                        commitItemOrder(reorderIdsByIndex(entryIds, fromIndex, idx));
                      }
                    }}
                    onDragEnd={() => setDraggingEntryId(null)}
                  >
                    <div className="collection-item-main">
                      <div className="collection-item-link">
                        {item.entry.character ? (
                          <span className="collection-item-glyph" lang="ja">
                            {item.entry.character}
                          </span>
                        ) : (
                          <span className="collection-item-slug">{item.entry.slug}</span>
                        )}
                        <span className="collection-item-copy">
                          <span className="collection-item-title">{item.entry.displayName}</span>
                        </span>
                      </div>

                      {isEditingNote ? (
                        <form
                          className="collection-item-note-editor"
                          onSubmit={(event) => {
                            event.preventDefault();
                            patchItemNoteMutation.mutate({
                              entryId: item.entry.id,
                              note: noteDraft,
                            });
                          }}
                        >
                          <input
                            type="text"
                            className="field-control"
                            maxLength={COLLECTION_LIMITS.maxItemNote}
                            aria-label={t("collections:items.note_label")}
                            placeholder={t("collections:items.note_placeholder")}
                            disabled={patchItemNoteMutation.isPending}
                            value={noteDraft}
                            onChange={(event) => setNoteDraft(event.target.value)}
                          />
                          <button
                            type="submit"
                            className="btn btn-primary"
                            disabled={patchItemNoteMutation.isPending}
                            aria-busy={patchItemNoteMutation.isPending || undefined}
                          >
                            {t("collections:items.save_note")}
                          </button>
                          <button
                            type="button"
                            className="btn btn-ghost"
                            disabled={patchItemNoteMutation.isPending}
                            onClick={() => setEditingNoteEntryId(null)}
                          >
                            {t("collections:actions.cancel")}
                          </button>
                        </form>
                      ) : (
                        item.note.trim() && (
                          <p className="collection-item-note prose">{item.note}</p>
                        )
                      )}
                    </div>

                    <div className="collection-item-actions">
                      <ReorderControls
                        showDragHandle
                        index={idx}
                        total={itemsDraft.length}
                        itemLabel={item.entry.displayName}
                        dragHandleLabel={t("collections:actions.reorder_item", {
                          item: item.entry.displayName,
                        })}
                        disabled={!allItemsLoaded || reorderItemsMutation.isPending}
                        onMoveUp={() =>
                          commitItemOrder(moveIdByOffset(entryIds, item.entry.id, -1))
                        }
                        onMoveDown={() =>
                          commitItemOrder(moveIdByOffset(entryIds, item.entry.id, 1))
                        }
                      />
                      {!isEditingNote && (
                        <button
                          type="button"
                          className="btn btn-secondary"
                          onClick={() => {
                            patchItemNoteMutation.reset();
                            setEditingNoteEntryId(item.entry.id);
                            setNoteDraft(item.note);
                          }}
                        >
                          <Icon name="pencil" className="icon-sm" />
                          <span>{t("collections:items.edit_note")}</span>
                        </button>
                      )}
                      <button
                        type="button"
                        className="btn btn-danger-ghost collection-icon-remove-btn"
                        disabled={removeItemMutation.isPending}
                        aria-label={`${t("collections:items.remove_item")} ${item.entry.displayName}`}
                        onClick={() => removeItemMutation.mutate(item.entry.id)}
                      >
                        <Icon name="trash" className="icon-sm" />
                      </button>
                    </div>
                  </li>
                );
              })}
            </ul>
          )}
        </section>
      )}
    </section>
  );
}
