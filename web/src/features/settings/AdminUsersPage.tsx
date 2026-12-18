import "./settings.css";
import type { AdminUser, GlobalRole } from "@momiji/core/auth";
import { useInfiniteQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { useId, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { ApiErrorBanner } from "../../lib/ApiErrorBanner";
import { apiClient } from "../../lib/api";
import { useDebouncedSearch } from "../../lib/useDebouncedSearch";
import { useDocumentTitle } from "../../lib/useDocumentTitle";
import { Button, ConfirmDialog, EmptyState, ListPagination, useToast } from "../../ui";
import { useAuth } from "../auth";
import { AdminUserRow } from "./AdminUserRow";
import { AdminUsersToolbar } from "./AdminUsersToolbar";
import { ADMIN_USERS_QUERY_KEY, buildResetTtlOptions } from "./adminUsersPatch";
import { CreateAdminUserDialog } from "./CreateAdminUserDialog";
import { EditAdminUserDialog } from "./EditAdminUserDialog";
import { MintResetLinkDialog } from "./MintResetLinkDialog";
import { SettingsLayout } from "./SettingsLayout";
import { useAdminConfigQuery } from "./useAdminConfigQuery";

interface RevokeSessionsVars {
  target: AdminUser;
}

export function AdminUsersPage() {
  const { t } = useTranslation("auth");
  const { user: currentUser } = useAuth();
  const queryClient = useQueryClient();
  const toast = useToast();

  const headingId = useId();

  const [committedSearch, setCommittedSearch] = useState<string | undefined>(undefined);
  const {
    inputValue: searchInput,
    handleChange: handleSearchChange,
    handleCompositionStart: handleSearchCompositionStart,
    handleCompositionEnd: handleSearchCompositionEnd,
    commitNow: commitSearchNow,
    clear: clearSearch,
  } = useDebouncedSearch(committedSearch, setCommittedSearch);

  const [roleFilter, setRoleFilter] = useState<"" | GlobalRole>("");
  const [statusFilter, setStatusFilter] = useState<"" | "active" | "disabled">("");

  const [isCreateOpen, setIsCreateOpen] = useState(false);
  const [editTarget, setEditTarget] = useState<AdminUser | null>(null);
  const [resetTarget, setResetTarget] = useState<AdminUser | null>(null);
  const [revokeTarget, setRevokeTarget] = useState<AdminUser | null>(null);

  useDocumentTitle(t("admin_users.meta_title"));

  const adminConfigQuery = useAdminConfigQuery();

  const resetTtlOptions = useMemo(
    () =>
      buildResetTtlOptions(adminConfigQuery.data, (key, params) =>
        params ? t(key, params) : t(key),
      ),
    [adminConfigQuery.data, t],
  );

  const usersQuery = useInfiniteQuery({
    queryKey: [
      ...ADMIN_USERS_QUERY_KEY,
      { q: committedSearch ?? "", role: roleFilter, status: statusFilter },
    ],
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam, signal }) =>
      apiClient.admin.listUsers(
        {
          ...(committedSearch ? { q: committedSearch } : {}),
          ...(roleFilter ? { role: roleFilter } : {}),
          ...(statusFilter ? { status: statusFilter } : {}),
          ...(pageParam ? { cursor: pageParam } : {}),
          limit: 20,
        },
        { signal },
      ),
    getNextPageParam: (lastPage) => lastPage.nextCursor || undefined,
  });

  const revokeSessionsMutation = useMutation({
    mutationFn: (vars: RevokeSessionsVars) => apiClient.admin.revokeUserSessions(vars.target.id),
    onSuccess: async (_res, vars) => {
      setRevokeTarget(null);
      toast.show(t("admin_users.sessions_revoked", { username: vars.target.username }), "success");
      await queryClient.invalidateQueries({ queryKey: ADMIN_USERS_QUERY_KEY });
    },
  });

  const items = usersQuery.data?.pages.flatMap((page) => page.items) ?? [];
  const total = usersQuery.data?.pages[0]?.total;

  return (
    <SettingsLayout
      headingId={headingId}
      eyebrow={t("admin_users.eyebrow")}
      title={t("admin_users.title")}
      lead={t("admin_users.lead")}
      actions={
        <Button variant="primary" leadingIcon="plus" onClick={() => setIsCreateOpen(true)}>
          {t("admin_users.create_button")}
        </Button>
      }
    >
      <AdminUsersToolbar
        searchInput={searchInput}
        onSearchChange={handleSearchChange}
        onSearchCompositionStart={handleSearchCompositionStart}
        onSearchCompositionEnd={handleSearchCompositionEnd}
        onSearchCommitNow={commitSearchNow}
        onSearchClear={clearSearch}
        roleFilter={roleFilter}
        onRoleFilterChange={setRoleFilter}
        statusFilter={statusFilter}
        onStatusFilterChange={setStatusFilter}
      />

      <ApiErrorBanner namespace="auth" error={usersQuery.error} />

      {usersQuery.isPending && items.length === 0 ? (
        <p className="loading-indicator" role="status">
          {t("admin_users.loading")}
        </p>
      ) : items.length === 0 ? (
        <EmptyState density="compact" illustration="fallen-leaves" title={t("admin_users.empty")} />
      ) : (
        <ul className="settings-list">
          {items.map((account) => (
            <AdminUserRow
              key={account.id}
              account={account}
              onEdit={setEditTarget}
              onResetLink={setResetTarget}
              onRevokeSessions={(target) => {
                revokeSessionsMutation.reset();
                setRevokeTarget(target);
              }}
            />
          ))}
        </ul>
      )}

      {(total !== undefined || usersQuery.hasNextPage) && items.length > 0 && (
        <ListPagination
          summary={total !== undefined ? t("admin_users.total", { count: total }) : undefined}
          hasMore={Boolean(usersQuery.hasNextPage)}
          isLoading={usersQuery.isFetchingNextPage}
          onLoadMore={() => void usersQuery.fetchNextPage()}
          loadMoreLabel={t("admin_users.load_more")}
        />
      )}

      <CreateAdminUserDialog
        open={isCreateOpen}
        resetTtlOptions={resetTtlOptions}
        onClose={() => setIsCreateOpen(false)}
      />

      <EditAdminUserDialog
        target={editTarget}
        currentUserId={currentUser?.id}
        onClose={() => setEditTarget(null)}
      />

      <MintResetLinkDialog
        target={resetTarget}
        resetTtlOptions={resetTtlOptions}
        onClose={() => setResetTarget(null)}
      />

      <ConfirmDialog
        open={revokeTarget !== null}
        title={t("admin_users.revoke_sessions_title", { username: revokeTarget?.username ?? "" })}
        description={t("admin_users.revoke_sessions_body", {
          username: revokeTarget?.username ?? "",
        })}
        confirmLabel={t("actions.revoke_all_sessions")}
        cancelLabel={t("actions.cancel")}
        closeLabel={t("actions.close")}
        variant="danger"
        confirmIcon="log-out"
        busy={revokeSessionsMutation.isPending}
        onConfirm={() => {
          if (revokeTarget) {
            revokeSessionsMutation.mutate({ target: revokeTarget });
          }
        }}
        onCancel={() => setRevokeTarget(null)}
      >
        <ApiErrorBanner namespace="auth" error={revokeSessionsMutation.error} />
      </ConfirmDialog>
    </SettingsLayout>
  );
}
