import { overlayKeys } from "@momiji/core/overlays";
import { useQuery } from "@tanstack/react-query";
import { apiClient } from "../../lib/api";

export function useEntryOverlay(entryId: string | undefined, enabled: boolean) {
  return useQuery({
    queryKey: overlayKeys.detail(entryId ?? ""),
    enabled: Boolean(enabled && entryId),
    queryFn: ({ signal }) => apiClient.overlays.get(entryId ?? "", { signal }),
  });
}
