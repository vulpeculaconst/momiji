import type { CollectionDetailDTO, MomijiApiClient, RequestSignal } from "@momiji/core/api";
import { collectionKeys, type EditableDeckNode } from "@momiji/core/collections";
import { queryOptions, useQuery } from "@tanstack/react-query";
import { useApiClient } from "../api/ApiClientProvider.js";

const EMPTY_NODES: readonly EditableDeckNode[] = [];
const EDITABLE_ROOTS_LIMIT = 50;

async function collectDescendants(
  client: MomijiApiClient,
  parent: CollectionDetailDTO,
  out: EditableDeckNode[],
  signal?: RequestSignal,
): Promise<void> {
  for (const child of parent.children) {
    out.push({
      id: child.id,
      title: child.title,
      depth: parent.depth + 1,
      itemCount: child.itemCount,
      totalItemCount: child.totalItemCount,
      childCount: child.childCount,
      parentId: parent.id,
      containsEntry: false,
      effectiveSettings: child.effectiveSettings,
    });
    if (child.childCount > 0) {
      const childDetail = await client.collections.get(child.id, undefined, { signal });
      await collectDescendants(client, childDetail, out, signal);
    }
  }
}

/** Fetches editable root decks and flattens their nested descendants depth-first. */
export async function fetchEditableDeckTree(
  client: MomijiApiClient,
  containsEntryId?: string,
  signal?: RequestSignal,
): Promise<EditableDeckNode[]> {
  const list = await client.collections.list(
    {
      editableOnly: true,
      ...(containsEntryId ? { containsEntryId } : {}),
      limit: EDITABLE_ROOTS_LIMIT,
    },
    { signal },
  );

  const nodes: EditableDeckNode[] = [];
  for (const root of list.items) {
    nodes.push({
      id: root.id,
      title: root.title,
      depth: 0,
      itemCount: root.itemCount,
      totalItemCount: root.itemCount,
      childCount: root.childCount,
      parentId: null,
      containsEntry: root.containsEntry === true,
      effectiveSettings: root.effectiveSettings,
    });

    if (root.childCount > 0) {
      const detail = await client.collections.get(root.id, undefined, { signal });
      await collectDescendants(client, detail, nodes, signal);
    }
  }

  return nodes;
}

/** Query options for the flattened editable deck tree (optionally flagging decks containing an entry). */
export function editableDeckTreeQueryOptions(
  client: MomijiApiClient,
  enabled: boolean,
  containsEntryId?: string,
) {
  return queryOptions({
    queryKey: collectionKeys.editableTree(containsEntryId),
    enabled,
    queryFn: ({ signal }) => fetchEditableDeckTree(client, containsEntryId, signal),
  });
}

/** Loads the flattened editable deck tree with a stable empty `nodes` fallback. */
export function useEditableDeckTree(enabled: boolean, containsEntryId?: string) {
  const apiClient = useApiClient();
  const query = useQuery(editableDeckTreeQueryOptions(apiClient, enabled, containsEntryId));

  return {
    ...query,
    nodes: query.data ?? EMPTY_NODES,
  };
}
