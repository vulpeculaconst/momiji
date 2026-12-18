import { useQuery } from "@tanstack/react-query";
import { apiClient } from "../../lib/api";

export const ADMIN_CONFIG_QUERY_KEY = ["admin", "config"] as const;

export function useAdminConfigQuery() {
  return useQuery({
    queryKey: ADMIN_CONFIG_QUERY_KEY,
    queryFn: ({ signal }) => apiClient.admin.getConfig({ signal }),
    staleTime: Number.POSITIVE_INFINITY,
  });
}
