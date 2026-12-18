import { overlayKeys } from "@momiji/core/overlays";
import { useQuery } from "@tanstack/react-query";
import { apiClient } from "../../lib/api";

export function useOverlayTags(enabled: boolean) {
  return useQuery({
    queryKey: overlayKeys.tags(),
    enabled,
    queryFn: ({ signal }) => apiClient.overlays.listTags({ signal }),
  });
}
