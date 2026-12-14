import type {
  CollectionDetailDTO,
  CollectionSummaryDTO,
  EffectiveCollectionSettingsDTO,
} from "@momiji/core/api";
import { collectionKeys } from "@momiji/core/collections";
import { useQuery } from "@tanstack/react-query";
import { apiClient } from "../../lib/api";

export interface EditableDeckNode {
  id: string;
  title: string;
  depth: number;
  itemCount: number;
  totalItemCount: number;
  childCount: number;
  parentId: string | null;
  containsEntry: boolean;
  effectiveSettings: EffectiveCollectionSettingsDTO;
}

const EMPTY_NODES: readonly EditableDeckNode[] = [];

async function collectDescendants(
  parent: CollectionDetailDTO,
  out: EditableDeckNode[],
  signal?: AbortSignal,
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
      const childDetail = await apiClient.collections.get(child.id, undefined, { signal });
      await collectDescendants(childDetail, out, signal);
    }
  }
}

async function fetchEditableDeckTree(
  containsEntryId?: string,
  signal?: AbortSignal,
): Promise<EditableDeckNode[]> {
  const list = await apiClient.collections.list(
    {
      editableOnly: true,
      ...(containsEntryId ? { containsEntryId } : {}),
      limit: 50,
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
      const detail = await apiClient.collections.get(root.id, undefined, { signal });
      await collectDescendants(detail, nodes, signal);
    }
  }

  return nodes;
}

export function useEditableDeckTree(enabled: boolean, containsEntryId?: string) {
  const query = useQuery({
    queryKey: [...collectionKeys.lists(), "editableTree", containsEntryId ?? ""] as const,
    enabled,
    queryFn: ({ signal }) => fetchEditableDeckTree(containsEntryId, signal),
  });

  return {
    ...query,
    nodes: (query.data ?? EMPTY_NODES) as readonly EditableDeckNode[],
  };
}

export function isRootDeckSummary(col: CollectionSummaryDTO): boolean {
  return col.childCount >= 0;
}
