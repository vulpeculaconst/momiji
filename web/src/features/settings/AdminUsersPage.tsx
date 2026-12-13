import "./settings.css";
import type { AdminPatchUserInput } from "@momiji/core/api";
import {
  type AdminUser,
  formatTtlDuration,
  type GeneratedTokenLink,
  type GlobalRole,
} from "@momiji/core/auth";
import { useInfiniteQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useEffect, useId, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { apiClient } from "../../lib/api";
import { useDebouncedSearch } from "../../lib/useDebouncedSearch";
import {
  ConfirmDialog,
  Icon,
  ModalDialog,
  SegmentedControl,
  type SegmentedControlOption,
  ThemedSelect,
  type ThemedSelectOption,
  UserAvatar,
  useToast,
} from "../../ui";
import { FieldErrorText, FormErrorBanner, hasFieldError, ME_QUERY_KEY, useAuth } from "../auth";
import {
  CopyOnceLinkBox,
  SettingsLayout,
  useAdminConfigQuery,
  useLocaleDateFormatter,
} from "./SettingsShared";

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

  const headingId = useId();
  const searchId = useId();
  const roleFilterId = useId();
  const roleFilterLabelId = useId();
  const statusFilterLabelId = useId();

  const createUsernameId = useId();
  const createUsernameErrId = useId();
  const createDisplayNameId = useId();
  const createDisplayNameErrId = useId();
  const createEmailId = useId();
  const createEmailErrId = useId();
  const createRoleLabelId = useId();
  const createRoleErrId = useId();
  const createCredentialModeLabelId = useId();
  const createPasswordId = useId();
  const createPasswordErrId = useId();
  const createResetTtlId = useId();
  const createResetTtlLabelId = useId();
  const createResetTtlErrId = useId();

  const editDisplayNameId = useId();
  const editDisplayNameErrId = useId();
  const editEmailId = useId();
  const editEmailErrId = useId();
  const editRoleLabelId = useId();
  const editRoleErrId = useId();

  const mintResetTtlId = useId();
  const mintResetTtlLabelId = useId();
  const mintResetTtlErrId = useId();

  const [committedSearch, setCommittedSearch] = useState<string | undefined>(undefined);
  const {
    inputValue: searchInput,
    handleChange: handleSearchChange,
    handleCompositionStart: handleSearchCompositionStart,
    handleCompositionEnd: handleSearchCompositionEnd,
    commitNow: commitSearchNow,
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

  useEffect(() => {
    document.title = t("admin_users.meta_title");
  }, [t]);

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
        <button
          type="button"
          className="btn btn-primary"
          onClick={() => {
            resetCreateForm();
            createMutation.reset();
            setCreateOpen(true);
          }}
        >
          <Icon name="plus" className="icon-sm" />
          <span>{t("admin_users.create_button")}</span>
        </button>
      }
    >
      <div className="settings-toolbar">
        <div className="field-stack settings-toolbar-search">
          <label className="field-label" htmlFor={searchId}>
            {t("admin_users.search_label")}
          </label>
          <input
            id={searchId}
            type="search"
            className="field-control"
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
        </div>

        <div className="field-stack">
          <label id={roleFilterLabelId} className="field-label" htmlFor={roleFilterId}>
            {t("admin_users.role_filter")}
          </label>
          <ThemedSelect
            id={roleFilterId}
            labelId={roleFilterLabelId}
            value={roleFilter}
            options={roleFilterOptions}
            onChange={setRoleFilter}
          />
        </div>

        <div className="field-stack">
          <span id={statusFilterLabelId} className="field-label">
            {t("admin_users.status_filter")}
          </span>
          <SegmentedControl
            mode="toggle"
            ariaLabelledBy={statusFilterLabelId}
            value={statusFilter}
            options={statusFilterOptions}
            onChange={setStatusFilter}
          />
        </div>
      </div>

      {total !== undefined && (
        <p className="field-hint">{t("admin_users.total", { count: total })}</p>
      )}

      <FormErrorBanner error={usersQuery.error} />

      {usersQuery.isPending && items.length === 0 ? (
        <p className="loading-indicator" role="status">
          {t("admin_users.loading")}
        </p>
      ) : items.length === 0 ? (
        <p className="status-card-body">{t("admin_users.empty")}</p>
      ) : (
        <ul className="settings-list">
          {items.map((account) => (
            <li key={account.id} className="settings-row">
              <div className="settings-user-identity">
                <UserAvatar
                  username={account.username}
                  displayName={account.displayName}
                  size="sm"
                />
                <div className="settings-row-main">
                  <div className="settings-row-title">
                    <span>{account.displayName?.trim() || account.username}</span>
                    <span className="settings-profile-username">
                      @<span>{account.username}</span>
                    </span>
                    <span className="badge badge-muted">{t(`roles.${account.globalRole}`)}</span>
                    {account.disabledAt ? (
                      <span className="badge badge-danger">{t("admin_users.status_disabled")}</span>
                    ) : (
                      <span className="badge badge-success">{t("admin_users.status_active")}</span>
                    )}
                    {account.mustChangePassword && (
                      <span className="badge">{t("admin_users.must_change_badge")}</span>
                    )}
                  </div>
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
              </div>

              <div className="settings-row-actions">
                <button
                  type="button"
                  className="btn btn-secondary"
                  onClick={() => openEdit(account)}
                >
                  <Icon name="pencil" className="icon-sm" />
                  <span>{t("admin_users.edit_action")}</span>
                </button>
                <button
                  type="button"
                  className="btn btn-secondary"
                  disabled={Boolean(account.disabledAt)}
                  onClick={() => {
                    setResetTarget(account);
                    setResetTtl("");
                    setMintedResetLink(null);
                    resetLinkMutation.reset();
                  }}
                >
                  <Icon name="key" className="icon-sm" />
                  <span>{t("admin_users.reset_link_action")}</span>
                </button>
                <button
                  type="button"
                  className="btn btn-danger-ghost"
                  onClick={() => {
                    revokeSessionsMutation.reset();
                    setRevokeTarget(account);
                  }}
                >
                  <Icon name="log-out" className="icon-sm" />
                  <span>{t("admin_users.revoke_sessions_action")}</span>
                </button>
              </div>
            </li>
          ))}
        </ul>
      )}

      {usersQuery.hasNextPage && (
        <div>
          <button
            type="button"
            className="btn btn-secondary"
            disabled={usersQuery.isFetchingNextPage}
            onClick={() => void usersQuery.fetchNextPage()}
          >
            {t("admin_users.load_more")}
          </button>
        </div>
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
              <CopyOnceLinkBox
                heading={t("admin_users.generated_link_heading")}
                note={t("admin_users.generated_link_once_note")}
                link={createdResetLink}
              />
            </ModalDialog.Body>
            <ModalDialog.Footer>
              <button
                type="button"
                className="btn btn-primary"
                onClick={() => {
                  setCreateOpen(false);
                  resetCreateForm();
                }}
              >
                {t("actions.close")}
              </button>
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
              <FormErrorBanner
                error={createMutation.error}
                highlightedFields={
                  createCredentialMode === "password"
                    ? ["username", "displayName", "email", "globalRole", "password"]
                    : ["username", "displayName", "email", "globalRole", "resetLinkTtlSeconds"]
                }
              />

              <div className="settings-modal-grid">
                <div className="field-stack">
                  <label className="field-label" htmlFor={createUsernameId}>
                    {t("fields.username")}
                  </label>
                  <input
                    id={createUsernameId}
                    type="text"
                    className="field-control"
                    required
                    aria-invalid={hasFieldError(createMutation.error, "username") || undefined}
                    aria-describedby={
                      hasFieldError(createMutation.error, "username")
                        ? createUsernameErrId
                        : undefined
                    }
                    value={createUsername}
                    onChange={(e) => setCreateUsername(e.target.value)}
                  />
                  <FieldErrorText
                    id={createUsernameErrId}
                    error={createMutation.error}
                    field="username"
                  />
                </div>

                <div className="field-stack">
                  <label className="field-label" htmlFor={createDisplayNameId}>
                    {t("fields.display_name_optional")}
                  </label>
                  <input
                    id={createDisplayNameId}
                    type="text"
                    className="field-control"
                    aria-invalid={hasFieldError(createMutation.error, "displayName") || undefined}
                    aria-describedby={
                      hasFieldError(createMutation.error, "displayName")
                        ? createDisplayNameErrId
                        : undefined
                    }
                    value={createDisplayName}
                    onChange={(e) => setCreateDisplayName(e.target.value)}
                  />
                  <FieldErrorText
                    id={createDisplayNameErrId}
                    error={createMutation.error}
                    field="displayName"
                  />
                </div>

                <div className="field-stack settings-modal-field-full">
                  <label className="field-label" htmlFor={createEmailId}>
                    {t("fields.email_optional")}
                  </label>
                  <input
                    id={createEmailId}
                    type="email"
                    className="field-control"
                    aria-invalid={hasFieldError(createMutation.error, "email") || undefined}
                    aria-describedby={
                      hasFieldError(createMutation.error, "email") ? createEmailErrId : undefined
                    }
                    value={createEmail}
                    onChange={(e) => setCreateEmail(e.target.value)}
                  />
                  <FieldErrorText
                    id={createEmailErrId}
                    error={createMutation.error}
                    field="email"
                  />
                </div>

                <div className="field-stack settings-modal-field-full">
                  <span id={createRoleLabelId} className="field-label">
                    {t("fields.role")}
                  </span>
                  <SegmentedControl
                    mode="radio"
                    ariaLabelledBy={createRoleLabelId}
                    value={createRole}
                    options={globalRoleOptions}
                    invalid={hasFieldError(createMutation.error, "globalRole")}
                    describedBy={
                      hasFieldError(createMutation.error, "globalRole")
                        ? createRoleErrId
                        : undefined
                    }
                    disabled={createMutation.isPending}
                    onChange={setCreateRole}
                  />
                  <FieldErrorText
                    id={createRoleErrId}
                    error={createMutation.error}
                    field="globalRole"
                  />
                </div>

                <div className="field-stack settings-modal-field-full">
                  <span id={createCredentialModeLabelId} className="field-label">
                    {t("admin_users.credential_mode_label")}
                  </span>
                  <SegmentedControl
                    mode="radio"
                    ariaLabelledBy={createCredentialModeLabelId}
                    value={createCredentialMode}
                    options={credentialModeOptions}
                    disabled={createMutation.isPending}
                    onChange={setCreateCredentialMode}
                  />
                </div>

                {createCredentialMode === "password" ? (
                  <>
                    <div className="field-stack settings-modal-field-full">
                      <label className="field-label" htmlFor={createPasswordId}>
                        {t("fields.password")}
                      </label>
                      <input
                        id={createPasswordId}
                        type="password"
                        className="field-control"
                        autoComplete="new-password"
                        required
                        aria-invalid={hasFieldError(createMutation.error, "password") || undefined}
                        aria-describedby={
                          hasFieldError(createMutation.error, "password")
                            ? createPasswordErrId
                            : undefined
                        }
                        value={createPassword}
                        onChange={(e) => setCreatePassword(e.target.value)}
                      />
                      <FieldErrorText
                        id={createPasswordErrId}
                        error={createMutation.error}
                        field="password"
                      />
                    </div>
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
                  <div className="field-stack settings-modal-field-full">
                    <label
                      id={createResetTtlLabelId}
                      className="field-label"
                      htmlFor={createResetTtlId}
                    >
                      {t("fields.reset_link_ttl")}
                    </label>
                    <ThemedSelect
                      id={createResetTtlId}
                      labelId={createResetTtlLabelId}
                      value={createResetTtl}
                      options={resetTtlOptions}
                      invalid={hasFieldError(createMutation.error, "resetLinkTtlSeconds")}
                      describedBy={
                        hasFieldError(createMutation.error, "resetLinkTtlSeconds")
                          ? createResetTtlErrId
                          : undefined
                      }
                      disabled={createMutation.isPending}
                      onChange={setCreateResetTtl}
                    />
                    <FieldErrorText
                      id={createResetTtlErrId}
                      error={createMutation.error}
                      field="resetLinkTtlSeconds"
                    />
                  </div>
                )}
              </div>
            </ModalDialog.Body>

            <ModalDialog.Footer>
              <button
                type="button"
                className="btn btn-ghost"
                disabled={createMutation.isPending}
                onClick={() => {
                  setCreateOpen(false);
                  resetCreateForm();
                }}
              >
                {t("actions.cancel")}
              </button>
              <button
                type="submit"
                className="btn btn-primary"
                disabled={createMutation.isPending}
                aria-busy={createMutation.isPending || undefined}
              >
                {t("actions.create_user")}
              </button>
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
            <FormErrorBanner
              error={editMutation.error}
              highlightedFields={["displayName", "email", "globalRole"]}
            />

            <div className="settings-modal-grid">
              <div className="field-stack">
                <label className="field-label" htmlFor={editDisplayNameId}>
                  {t("fields.display_name_optional")}
                </label>
                <input
                  id={editDisplayNameId}
                  type="text"
                  className="field-control"
                  aria-invalid={hasFieldError(editMutation.error, "displayName") || undefined}
                  aria-describedby={
                    hasFieldError(editMutation.error, "displayName")
                      ? editDisplayNameErrId
                      : undefined
                  }
                  value={editDisplayName}
                  onChange={(e) => setEditDisplayName(e.target.value)}
                />
                <FieldErrorText
                  id={editDisplayNameErrId}
                  error={editMutation.error}
                  field="displayName"
                />
              </div>

              <div className="field-stack">
                <label className="field-label" htmlFor={editEmailId}>
                  {t("fields.email_optional")}
                </label>
                <input
                  id={editEmailId}
                  type="email"
                  className="field-control"
                  aria-invalid={hasFieldError(editMutation.error, "email") || undefined}
                  aria-describedby={
                    hasFieldError(editMutation.error, "email") ? editEmailErrId : undefined
                  }
                  value={editEmail}
                  onChange={(e) => setEditEmail(e.target.value)}
                />
                <FieldErrorText id={editEmailErrId} error={editMutation.error} field="email" />
              </div>

              <div className="field-stack settings-modal-field-full">
                <span id={editRoleLabelId} className="field-label">
                  {t("fields.role")}
                </span>
                <SegmentedControl
                  mode="radio"
                  ariaLabelledBy={editRoleLabelId}
                  value={editRole}
                  options={globalRoleOptions}
                  invalid={hasFieldError(editMutation.error, "globalRole")}
                  describedBy={
                    hasFieldError(editMutation.error, "globalRole") ? editRoleErrId : undefined
                  }
                  disabled={isEditingSelf || editMutation.isPending}
                  onChange={setEditRole}
                />
                <FieldErrorText id={editRoleErrId} error={editMutation.error} field="globalRole" />
              </div>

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
            <button
              type="button"
              className="btn btn-ghost"
              disabled={editMutation.isPending}
              onClick={() => setEditTarget(null)}
            >
              {t("actions.cancel")}
            </button>
            <button
              type="submit"
              className="btn btn-primary"
              disabled={editMutation.isPending}
              aria-busy={editMutation.isPending || undefined}
            >
              {t("actions.save_changes")}
            </button>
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
              <CopyOnceLinkBox
                heading={t("admin_users.generated_link_heading")}
                note={t("admin_users.generated_link_once_note")}
                link={mintedResetLink}
              />
            </ModalDialog.Body>
            <ModalDialog.Footer>
              <button
                type="button"
                className="btn btn-primary"
                onClick={() => {
                  setResetTarget(null);
                  setMintedResetLink(null);
                }}
              >
                {t("actions.close")}
              </button>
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
              <p className="status-card-body">
                {t("admin_users.reset_dialog_body", { username: resetTarget?.username ?? "" })}
              </p>
              <FormErrorBanner error={resetLinkMutation.error} highlightedFields={["ttlSeconds"]} />
              <div className="field-stack">
                <label id={mintResetTtlLabelId} className="field-label" htmlFor={mintResetTtlId}>
                  {t("fields.reset_link_ttl")}
                </label>
                <ThemedSelect
                  id={mintResetTtlId}
                  labelId={mintResetTtlLabelId}
                  value={resetTtl}
                  options={resetTtlOptions}
                  invalid={hasFieldError(resetLinkMutation.error, "ttlSeconds")}
                  describedBy={
                    hasFieldError(resetLinkMutation.error, "ttlSeconds")
                      ? mintResetTtlErrId
                      : undefined
                  }
                  disabled={resetLinkMutation.isPending}
                  onChange={setResetTtl}
                />
                <FieldErrorText
                  id={mintResetTtlErrId}
                  error={resetLinkMutation.error}
                  field="ttlSeconds"
                />
              </div>
            </ModalDialog.Body>
            <ModalDialog.Footer>
              <button
                type="button"
                className="btn btn-ghost"
                disabled={resetLinkMutation.isPending}
                onClick={() => setResetTarget(null)}
              >
                {t("actions.cancel")}
              </button>
              <button
                type="submit"
                className="btn btn-primary"
                disabled={resetLinkMutation.isPending}
                aria-busy={resetLinkMutation.isPending || undefined}
              >
                {t("actions.mint_reset_link")}
              </button>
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
        <FormErrorBanner error={revokeSessionsMutation.error} />
      </ConfirmDialog>
    </SettingsLayout>
  );
}
