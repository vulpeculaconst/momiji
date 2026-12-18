import "./settings.css";
import type { AdminPatchUserInput } from "@momiji/core/api";
import {
  type AdminUser,
  formatTtlDuration,
  type GeneratedTokenLink,
  type GlobalRole,
} from "@momiji/core/auth";
import { useInfiniteQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useId, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { ApiErrorBanner, useApiFieldError } from "../../lib/ApiErrorBanner";
import { apiClient } from "../../lib/api";
import { useDebouncedSearch } from "../../lib/useDebouncedSearch";
import { useDocumentTitle } from "../../lib/useDocumentTitle";
import {
  Button,
  ConfirmDialog,
  CopyField,
  EmptyState,
  FormField,
  ListPagination,
  ModalDialog,
  SegmentedControl,
  type SegmentedControlOption,
  Surface,
  ThemedSelect,
  type ThemedSelectOption,
  UserIdentity,
  useLocaleDateFormatter,
  useToast,
} from "../../ui";
import { ME_QUERY_KEY, useAuth } from "../auth";
import { resolveGeneratedLinkUrl } from "./generatedTokenLink";
import { SettingsLayout } from "./SettingsLayout";
import { useAdminConfigQuery } from "./useAdminConfigQuery";

const ADMIN_USERS_QUERY_KEY = ["admin", "users"] as const;

const RESET_TTL_PRESETS = [
  { seconds: 900, key: "admin_users.ttl_15m" },
  { seconds: 3600, key: "admin_users.ttl_1h" },
  { seconds: 86_400, key: "admin_users.ttl_24h" },
  { seconds: 604_800, key: "admin_users.ttl_7d" },
] as const;

interface CreateUserVars {
  username: string;
  displayName: string;
  email: string;
  role: GlobalRole;
  credentialMode: "password" | "reset";
  password: string;
  mustChange: boolean;
  resetTtl: string;
}

interface EditUserVars {
  userId: string;
  patch: AdminPatchUserInput;
}

interface ResetLinkVars {
  userId: string;
  ttlSeconds?: number;
}

interface RevokeSessionsVars {
  target: AdminUser;
}

function buildDirtyUserPatch(
  target: AdminUser,
  next: {
    displayName: string;
    email: string;
    role: GlobalRole;
    mustChange: boolean;
    disabled: boolean;
  },
): AdminPatchUserInput {
  const patch: AdminPatchUserInput = {};
  const trimmedDisplayName = next.displayName.trim();
  if (trimmedDisplayName !== (target.displayName ?? "")) {
    patch.displayName = trimmedDisplayName;
  }
  const trimmedEmail = next.email.trim();
  const prevEmail = target.email ?? "";
  if (trimmedEmail !== prevEmail) {
    patch.email = trimmedEmail === "" ? null : trimmedEmail;
  }
  if (next.role !== target.globalRole) {
    patch.globalRole = next.role;
  }
  if (next.mustChange !== target.mustChangePassword) {
    patch.mustChangePassword = next.mustChange;
  }
  if (next.disabled !== Boolean(target.disabledAt)) {
    patch.disabled = next.disabled;
  }
  return patch;
}

export function AdminUsersPage() {
  const { t } = useTranslation("auth");
  const { user: currentUser } = useAuth();
  const queryClient = useQueryClient();
  const toast = useToast();
  const formatDate = useLocaleDateFormatter();
  const getFieldError = useApiFieldError("auth");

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

  const [createOpen, setCreateOpen] = useState(false);
  const [createUsername, setCreateUsername] = useState("");
  const [createDisplayName, setCreateDisplayName] = useState("");
  const [createEmail, setCreateEmail] = useState("");
  const [createRole, setCreateRole] = useState<GlobalRole>("user");
  const [createCredentialMode, setCreateCredentialMode] = useState<"password" | "reset">(
    "password",
  );
  const [createPassword, setCreatePassword] = useState("");
  const [createMustChange, setCreateMustChange] = useState(true);
  const [createResetTtl, setCreateResetTtl] = useState("");
  const [createdResetLink, setCreatedResetLink] = useState<GeneratedTokenLink | null>(null);

  const [editTarget, setEditTarget] = useState<AdminUser | null>(null);
  const [editDisplayName, setEditDisplayName] = useState("");
  const [editEmail, setEditEmail] = useState("");
  const [editRole, setEditRole] = useState<GlobalRole>("user");
  const [editMustChange, setEditMustChange] = useState(false);
  const [editDisabled, setEditDisabled] = useState(false);

  const [resetTarget, setResetTarget] = useState<AdminUser | null>(null);
  const [resetTtl, setResetTtl] = useState("");
  const [mintedResetLink, setMintedResetLink] = useState<GeneratedTokenLink | null>(null);

  const [revokeTarget, setRevokeTarget] = useState<AdminUser | null>(null);

  useDocumentTitle(t("admin_users.meta_title"));

  const adminConfigQuery = useAdminConfigQuery();

  const roleFilterOptions = useMemo<readonly ThemedSelectOption<"" | GlobalRole>[]>(
    () => [
      { value: "", label: t("admin_users.all_roles") },
      { value: "user", label: t("roles.user") },
      { value: "curator", label: t("roles.curator") },
      { value: "admin", label: t("roles.admin") },
    ],
    [t],
  );

  const statusFilterOptions = useMemo<
    readonly SegmentedControlOption<"" | "active" | "disabled">[]
  >(
    () => [
      { value: "", label: t("admin_users.all_statuses") },
      { value: "active", label: t("admin_users.status_active") },
      { value: "disabled", label: t("admin_users.status_disabled") },
    ],
    [t],
  );

  const globalRoleOptions = useMemo<readonly SegmentedControlOption<GlobalRole>[]>(
    () => [
      { value: "user", label: t("roles.user") },
      { value: "curator", label: t("roles.curator") },
      { value: "admin", label: t("roles.admin") },
    ],
    [t],
  );

  const credentialModeOptions = useMemo<readonly SegmentedControlOption<"password" | "reset">[]>(
    () => [
      { value: "password", label: t("admin_users.credential_mode_password") },
      { value: "reset", label: t("admin_users.credential_mode_reset") },
    ],
    [t],
  );

  const resetTtlOptions = useMemo<readonly ThemedSelectOption<string>[]>(() => {
    const config = adminConfigQuery.data;
    const defaultLabel = config
      ? t("admin_users.ttl_default_value", {
          duration: formatTtlDuration(config.resetLinkDefaultTtlSeconds),
        })
      : t("admin_users.ttl_default");
    const options: ThemedSelectOption<string>[] = [{ value: "", label: defaultLabel }];

    if (!config) {
      for (const preset of RESET_TTL_PRESETS) {
        options.push({ value: String(preset.seconds), label: t(preset.key) });
      }
      return options;
    }

    const maxSeconds = config.resetLinkMaxTtlSeconds;
    const defaultSeconds = config.resetLinkDefaultTtlSeconds;
    const keptSeconds = new Set<number>();

    for (const preset of RESET_TTL_PRESETS) {
      if (preset.seconds <= maxSeconds && preset.seconds !== defaultSeconds) {
        options.push({ value: String(preset.seconds), label: t(preset.key) });
        keptSeconds.add(preset.seconds);
      }
    }

    if (maxSeconds > 0 && maxSeconds !== defaultSeconds && !keptSeconds.has(maxSeconds)) {
      options.push({ value: String(maxSeconds), label: formatTtlDuration(maxSeconds) });
    }

    return options;
  }, [adminConfigQuery.data, t]);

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

  const resetCreateForm = () => {
    setCreateUsername("");
    setCreateDisplayName("");
    setCreateEmail("");
    setCreateRole("user");
    setCreateCredentialMode("password");
    setCreatePassword("");
    setCreateMustChange(true);
    setCreateResetTtl("");
    setCreatedResetLink(null);
  };

  const createMutation = useMutation({
    mutationFn: (vars: CreateUserVars) =>
      apiClient.admin.createUser({
        username: vars.username.trim(),
        globalRole: vars.role,
        ...(vars.displayName.trim() ? { displayName: vars.displayName.trim() } : {}),
        ...(vars.email.trim() ? { email: vars.email.trim() } : {}),
        ...(vars.credentialMode === "reset"
          ? {
              generateResetLink: true,
              ...(vars.resetTtl ? { resetLinkTtlSeconds: Number(vars.resetTtl) } : {}),
            }
          : {
              password: vars.password,
              mustChangePassword: vars.mustChange,
            }),
      }),
    onSuccess: async (res) => {
      toast.show(t("admin_users.user_created", { username: res.user.username }), "success");
      await queryClient.invalidateQueries({ queryKey: ADMIN_USERS_QUERY_KEY });
      if (res.resetLink) {
        setCreatedResetLink(res.resetLink);
      } else {
        setCreateOpen(false);
        resetCreateForm();
      }
    },
  });

  const openEdit = (target: AdminUser) => {
    setEditTarget(target);
    setEditDisplayName(target.displayName ?? "");
    setEditEmail(target.email ?? "");
    setEditRole(target.globalRole);
    setEditMustChange(target.mustChangePassword);
    setEditDisabled(Boolean(target.disabledAt));
    editMutation.reset();
  };

  const editMutation = useMutation({
    mutationFn: (vars: EditUserVars) => apiClient.admin.patchUser(vars.userId, vars.patch),
    onSuccess: async (updated) => {
      setEditTarget(null);
      toast.show(t("admin_users.user_updated", { username: updated.username }), "success");
      await queryClient.invalidateQueries({ queryKey: ADMIN_USERS_QUERY_KEY });
      if (currentUser && updated.id === currentUser.id) {
        await queryClient.invalidateQueries({ queryKey: ME_QUERY_KEY });
      }
    },
  });

  const resetLinkMutation = useMutation({
    mutationFn: (vars: ResetLinkVars) =>
      apiClient.admin.createResetLink(
        vars.userId,
        vars.ttlSeconds !== undefined ? { ttlSeconds: vars.ttlSeconds } : {},
      ),
    onSuccess: (link) => {
      setMintedResetLink(link);
    },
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
  const isEditingSelf = Boolean(editTarget && currentUser && editTarget.id === currentUser.id);

  const createRoleError = getFieldError(createMutation.error, "globalRole");
  const editRoleError = getFieldError(editMutation.error, "globalRole");

  const handleEditSubmit = (e: FormEvent) => {
    e.preventDefault();
    if (!editTarget) {
      return;
    }
    const patch = buildDirtyUserPatch(editTarget, {
      displayName: editDisplayName,
      email: editEmail,
      role: editRole,
      mustChange: editMustChange,
      disabled: editDisabled,
    });
    if (Object.keys(patch).length === 0) {
      setEditTarget(null);
      return;
    }
    editMutation.mutate({ userId: editTarget.id, patch });
  };

  return (
    <SettingsLayout
      headingId={headingId}
      eyebrow={t("admin_users.eyebrow")}
      title={t("admin_users.title")}
      lead={t("admin_users.lead")}
      actions={
        <Button
          variant="primary"
          leadingIcon="plus"
          onClick={() => {
            resetCreateForm();
            createMutation.reset();
            setCreateOpen(true);
          }}
        >
          {t("admin_users.create_button")}
        </Button>
      }
    >
      <div className="settings-toolbar">
        <FormField as="search" className="settings-toolbar-search">
          <FormField.Label>{t("admin_users.search_label")}</FormField.Label>
          <FormField.Input
            type="search"
            startIcon="search"
            onClear={clearSearch}
            placeholder={t("admin_users.search_placeholder")}
            value={searchInput}
            onChange={(e) => handleSearchChange(e.target.value)}
            onCompositionStart={handleSearchCompositionStart}
            onCompositionEnd={(e) => handleSearchCompositionEnd(e.currentTarget.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter") {
                e.preventDefault();
                commitSearchNow(e.currentTarget.value);
              }
            }}
          />
        </FormField>

        <FormField>
          <FormField.Label>{t("admin_users.role_filter")}</FormField.Label>
          <ThemedSelect value={roleFilter} options={roleFilterOptions} onChange={setRoleFilter} />
        </FormField>

        <FormField>
          <FormField.Group as="div" label={t("admin_users.status_filter")}>
            <SegmentedControl
              mode="toggle"
              value={statusFilter}
              options={statusFilterOptions}
              onChange={setStatusFilter}
            />
          </FormField.Group>
        </FormField>
      </div>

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
            <Surface
              as="li"
              key={account.id}
              variant="well"
              padding="md"
              radius="squircle-sm"
              className="settings-row"
            >
              <div className="settings-row-main">
                <UserIdentity
                  displayName={account.displayName}
                  username={account.username}
                  size="sm"
                  trailingBadge={
                    <>
                      <span className="badge badge-muted">{t(`roles.${account.globalRole}`)}</span>
                      {account.disabledAt ? (
                        <span className="badge badge-danger">
                          {t("admin_users.status_disabled")}
                        </span>
                      ) : (
                        <span className="badge badge-success">
                          {t("admin_users.status_active")}
                        </span>
                      )}
                      {account.mustChangePassword && (
                        <span className="badge">{t("admin_users.must_change_badge")}</span>
                      )}
                    </>
                  }
                />
                <div className="settings-row-meta">
                  {account.email && <span>{account.email}</span>}
                  {account.lastLoginAt ? (
                    <time dateTime={account.lastLoginAt}>
                      {t("admin_users.last_login", { date: formatDate(account.lastLoginAt) })}
                    </time>
                  ) : (
                    <span>{t("admin_users.never_logged_in")}</span>
                  )}
                </div>
              </div>

              <div className="settings-row-actions">
                <Button variant="secondary" leadingIcon="pencil" onClick={() => openEdit(account)}>
                  {t("admin_users.edit_action")}
                </Button>
                <Button
                  variant="secondary"
                  leadingIcon="key"
                  disabled={Boolean(account.disabledAt)}
                  onClick={() => {
                    setResetTarget(account);
                    setResetTtl("");
                    setMintedResetLink(null);
                    resetLinkMutation.reset();
                  }}
                >
                  {t("admin_users.reset_link_action")}
                </Button>
                <Button
                  variant="danger-ghost"
                  leadingIcon="log-out"
                  onClick={() => {
                    revokeSessionsMutation.reset();
                    setRevokeTarget(account);
                  }}
                >
                  {t("admin_users.revoke_sessions_action")}
                </Button>
              </div>
            </Surface>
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

      <ModalDialog
        open={createOpen}
        title={t("admin_users.create_dialog_title")}
        busy={createMutation.isPending}
        size="md"
        closeLabel={t("actions.close")}
        onClose={() => {
          setCreateOpen(false);
          resetCreateForm();
        }}
      >
        {createdResetLink ? (
          <>
            <ModalDialog.Body>
              <CopyField
                label={t("admin_users.generated_link_heading")}
                value={resolveGeneratedLinkUrl(createdResetLink)}
                copyLabel={t("actions.copy")}
                copiedLabel={t("actions.copied")}
                unavailableLabel={t("links.clipboard_unavailable")}
                onCopy={() => toast.show(t("actions.copied"), "success")}
                note={
                  createdResetLink.expiresAt ? (
                    <>
                      {t("admin_users.generated_link_once_note")}{" "}
                      <time dateTime={createdResetLink.expiresAt}>
                        {t("account.session_expires", {
                          date: formatDate(createdResetLink.expiresAt),
                        })}
                      </time>
                    </>
                  ) : (
                    t("admin_users.generated_link_once_note")
                  )
                }
              />
            </ModalDialog.Body>
            <ModalDialog.Footer>
              <Button
                variant="primary"
                onClick={() => {
                  setCreateOpen(false);
                  resetCreateForm();
                }}
              >
                {t("actions.close")}
              </Button>
            </ModalDialog.Footer>
          </>
        ) : (
          <form
            onSubmit={(e: FormEvent) => {
              e.preventDefault();
              createMutation.mutate({
                username: createUsername,
                displayName: createDisplayName,
                email: createEmail,
                role: createRole,
                credentialMode: createCredentialMode,
                password: createPassword,
                mustChange: createMustChange,
                resetTtl: createResetTtl,
              });
            }}
          >
            <ModalDialog.Body>
              <ApiErrorBanner
                namespace="auth"
                error={createMutation.error}
                highlightedFields={
                  createCredentialMode === "password"
                    ? ["username", "displayName", "email", "globalRole", "password"]
                    : ["username", "displayName", "email", "globalRole", "resetLinkTtlSeconds"]
                }
              />

              <div className="settings-modal-grid">
                <FormField error={getFieldError(createMutation.error, "username")}>
                  <FormField.Label>{t("fields.username")}</FormField.Label>
                  <FormField.Input
                    type="text"
                    required
                    value={createUsername}
                    onChange={(e) => setCreateUsername(e.target.value)}
                  />
                  <FormField.Error />
                </FormField>

                <FormField error={getFieldError(createMutation.error, "displayName")}>
                  <FormField.Label>{t("fields.display_name_optional")}</FormField.Label>
                  <FormField.Input
                    type="text"
                    value={createDisplayName}
                    onChange={(e) => setCreateDisplayName(e.target.value)}
                  />
                  <FormField.Error />
                </FormField>

                <FormField
                  className="settings-modal-field-full"
                  error={getFieldError(createMutation.error, "email")}
                >
                  <FormField.Label>{t("fields.email_optional")}</FormField.Label>
                  <FormField.Input
                    type="email"
                    value={createEmail}
                    onChange={(e) => setCreateEmail(e.target.value)}
                  />
                  <FormField.Error />
                </FormField>

                <FormField
                  className="settings-modal-field-full"
                  error={createRoleError}
                  disabled={createMutation.isPending}
                >
                  <FormField.Group as="div" label={t("fields.role")}>
                    <SegmentedControl
                      mode="radio"
                      ariaLabel={t("fields.role")}
                      value={createRole}
                      options={globalRoleOptions}
                      invalid={Boolean(createRoleError)}
                      disabled={createMutation.isPending}
                      onChange={setCreateRole}
                    />
                  </FormField.Group>
                  <FormField.Error />
                </FormField>

                <FormField
                  className="settings-modal-field-full"
                  disabled={createMutation.isPending}
                >
                  <FormField.Group as="div" label={t("admin_users.credential_mode_label")}>
                    <SegmentedControl
                      mode="radio"
                      ariaLabel={t("admin_users.credential_mode_label")}
                      value={createCredentialMode}
                      options={credentialModeOptions}
                      disabled={createMutation.isPending}
                      onChange={setCreateCredentialMode}
                    />
                  </FormField.Group>
                </FormField>

                {createCredentialMode === "password" ? (
                  <>
                    <FormField
                      className="settings-modal-field-full"
                      error={getFieldError(createMutation.error, "password")}
                    >
                      <FormField.Label>{t("fields.password")}</FormField.Label>
                      <FormField.Input
                        type="password"
                        autoComplete="new-password"
                        required
                        value={createPassword}
                        onChange={(e) => setCreatePassword(e.target.value)}
                      />
                      <FormField.Error />
                    </FormField>
                    <label className="check-row settings-modal-field-full">
                      <input
                        type="checkbox"
                        checked={createMustChange}
                        onChange={(e) => setCreateMustChange(e.target.checked)}
                      />
                      <span>{t("admin_users.must_change_checkbox")}</span>
                    </label>
                  </>
                ) : (
                  <FormField
                    className="settings-modal-field-full"
                    error={getFieldError(createMutation.error, "resetLinkTtlSeconds")}
                    disabled={createMutation.isPending}
                  >
                    <FormField.Label>{t("fields.reset_link_ttl")}</FormField.Label>
                    <ThemedSelect
                      value={createResetTtl}
                      options={resetTtlOptions}
                      onChange={setCreateResetTtl}
                    />
                    <FormField.Error />
                  </FormField>
                )}
              </div>
            </ModalDialog.Body>

            <ModalDialog.Footer>
              <Button
                variant="ghost"
                disabled={createMutation.isPending}
                onClick={() => {
                  setCreateOpen(false);
                  resetCreateForm();
                }}
              >
                {t("actions.cancel")}
              </Button>
              <Button
                type="submit"
                variant="primary"
                disabled={createMutation.isPending}
                aria-busy={createMutation.isPending || undefined}
              >
                {t("actions.create_user")}
              </Button>
            </ModalDialog.Footer>
          </form>
        )}
      </ModalDialog>

      <ModalDialog
        open={editTarget !== null}
        title={t("admin_users.edit_dialog_title", { username: editTarget?.username ?? "" })}
        busy={editMutation.isPending}
        size="md"
        closeLabel={t("actions.close")}
        onClose={() => setEditTarget(null)}
      >
        <form onSubmit={handleEditSubmit}>
          <ModalDialog.Body>
            <ApiErrorBanner
              namespace="auth"
              error={editMutation.error}
              highlightedFields={["displayName", "email", "globalRole"]}
            />

            <div className="settings-modal-grid">
              <FormField error={getFieldError(editMutation.error, "displayName")}>
                <FormField.Label>{t("fields.display_name_optional")}</FormField.Label>
                <FormField.Input
                  type="text"
                  value={editDisplayName}
                  onChange={(e) => setEditDisplayName(e.target.value)}
                />
                <FormField.Error />
              </FormField>

              <FormField error={getFieldError(editMutation.error, "email")}>
                <FormField.Label>{t("fields.email_optional")}</FormField.Label>
                <FormField.Input
                  type="email"
                  value={editEmail}
                  onChange={(e) => setEditEmail(e.target.value)}
                />
                <FormField.Error />
              </FormField>

              <FormField
                className="settings-modal-field-full"
                error={editRoleError}
                disabled={isEditingSelf || editMutation.isPending}
              >
                <FormField.Group as="div" label={t("fields.role")}>
                  <SegmentedControl
                    mode="radio"
                    ariaLabel={t("fields.role")}
                    value={editRole}
                    options={globalRoleOptions}
                    invalid={Boolean(editRoleError)}
                    disabled={isEditingSelf || editMutation.isPending}
                    onChange={setEditRole}
                  />
                </FormField.Group>
                <FormField.Error />
              </FormField>

              <label className="check-row settings-modal-field-full">
                <input
                  type="checkbox"
                  checked={editMustChange}
                  onChange={(e) => setEditMustChange(e.target.checked)}
                />
                <span>{t("admin_users.must_change_checkbox")}</span>
              </label>

              <label className="check-row settings-modal-field-full">
                <input
                  type="checkbox"
                  disabled={isEditingSelf}
                  checked={editDisabled}
                  onChange={(e) => setEditDisabled(e.target.checked)}
                />
                <span>{t("admin_users.disable_checkbox")}</span>
              </label>
            </div>
          </ModalDialog.Body>

          <ModalDialog.Footer>
            <Button
              variant="ghost"
              disabled={editMutation.isPending}
              onClick={() => setEditTarget(null)}
            >
              {t("actions.cancel")}
            </Button>
            <Button
              type="submit"
              variant="primary"
              disabled={editMutation.isPending}
              aria-busy={editMutation.isPending || undefined}
            >
              {t("actions.save_changes")}
            </Button>
          </ModalDialog.Footer>
        </form>
      </ModalDialog>

      <ModalDialog
        open={resetTarget !== null}
        title={t("admin_users.reset_dialog_title")}
        busy={resetLinkMutation.isPending}
        size="md"
        closeLabel={t("actions.close")}
        onClose={() => {
          setResetTarget(null);
          setMintedResetLink(null);
        }}
      >
        {mintedResetLink ? (
          <>
            <ModalDialog.Body>
              <CopyField
                label={t("admin_users.generated_link_heading")}
                value={resolveGeneratedLinkUrl(mintedResetLink)}
                copyLabel={t("actions.copy")}
                copiedLabel={t("actions.copied")}
                unavailableLabel={t("links.clipboard_unavailable")}
                onCopy={() => toast.show(t("actions.copied"), "success")}
                note={
                  mintedResetLink.expiresAt ? (
                    <>
                      {t("admin_users.generated_link_once_note")}{" "}
                      <time dateTime={mintedResetLink.expiresAt}>
                        {t("account.session_expires", {
                          date: formatDate(mintedResetLink.expiresAt),
                        })}
                      </time>
                    </>
                  ) : (
                    t("admin_users.generated_link_once_note")
                  )
                }
              />
            </ModalDialog.Body>
            <ModalDialog.Footer>
              <Button
                variant="primary"
                onClick={() => {
                  setResetTarget(null);
                  setMintedResetLink(null);
                }}
              >
                {t("actions.close")}
              </Button>
            </ModalDialog.Footer>
          </>
        ) : (
          <form
            onSubmit={(e: FormEvent) => {
              e.preventDefault();
              if (!resetTarget) {
                return;
              }
              resetLinkMutation.mutate({
                userId: resetTarget.id,
                ...(resetTtl ? { ttlSeconds: Number(resetTtl) } : {}),
              });
            }}
          >
            <ModalDialog.Body>
              <p className="settings-modal-intro">
                {t("admin_users.reset_dialog_body", { username: resetTarget?.username ?? "" })}
              </p>
              <ApiErrorBanner
                namespace="auth"
                error={resetLinkMutation.error}
                highlightedFields={["ttlSeconds"]}
              />
              <FormField
                error={getFieldError(resetLinkMutation.error, "ttlSeconds")}
                disabled={resetLinkMutation.isPending}
              >
                <FormField.Label>{t("fields.reset_link_ttl")}</FormField.Label>
                <ThemedSelect value={resetTtl} options={resetTtlOptions} onChange={setResetTtl} />
                <FormField.Error />
              </FormField>
            </ModalDialog.Body>
            <ModalDialog.Footer>
              <Button
                variant="ghost"
                disabled={resetLinkMutation.isPending}
                onClick={() => setResetTarget(null)}
              >
                {t("actions.cancel")}
              </Button>
              <Button
                type="submit"
                variant="primary"
                disabled={resetLinkMutation.isPending}
                aria-busy={resetLinkMutation.isPending || undefined}
              >
                {t("actions.mint_reset_link")}
              </Button>
            </ModalDialog.Footer>
          </form>
        )}
      </ModalDialog>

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
