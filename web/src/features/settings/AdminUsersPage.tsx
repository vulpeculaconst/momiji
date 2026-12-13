import "./settings.css";
import type { AdminPatchUserInput } from "@momiji/core/api";
import type { AdminUser, GeneratedTokenLink, GlobalRole } from "@momiji/core/auth";
import { useInfiniteQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useEffect, useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { apiClient } from "../../lib/api";
import { useDebouncedSearch } from "../../lib/useDebouncedSearch";
import { Icon, useToast } from "../../ui";
import { FieldErrorText, FormErrorBanner, hasFieldError, ME_QUERY_KEY, useAuth } from "../auth";
import {
  CopyOnceLinkBox,
  SettingsDialog,
  SettingsTabs,
  useLocaleDateFormatter,
} from "./SettingsShared";

const ADMIN_USERS_QUERY_KEY = ["admin", "users"] as const;

const RESET_TTL_OPTIONS = [
  { value: "", key: "admin_users.ttl_default" },
  { value: "900", key: "admin_users.ttl_15m" },
  { value: "3600", key: "admin_users.ttl_1h" },
  { value: "86400", key: "admin_users.ttl_24h" },
  { value: "604800", key: "admin_users.ttl_7d" },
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
  const statusFilterId = useId();

  const createUsernameId = useId();
  const createUsernameErrId = useId();
  const createDisplayNameId = useId();
  const createDisplayNameErrId = useId();
  const createEmailId = useId();
  const createEmailErrId = useId();
  const createRoleId = useId();
  const createRoleErrId = useId();
  const createPasswordId = useId();
  const createPasswordErrId = useId();
  const createResetTtlId = useId();
  const createResetTtlErrId = useId();

  const editDisplayNameId = useId();
  const editDisplayNameErrId = useId();
  const editEmailId = useId();
  const editEmailErrId = useId();
  const editRoleId = useId();
  const editRoleErrId = useId();

  const mintResetTtlId = useId();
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
    <section className="settings-page" aria-labelledby={headingId}>
      <div className="settings-head">
        <span className="eyebrow">{t("admin_users.eyebrow")}</span>
        <div className="settings-section-head">
          <div className="settings-section-title">
            <h1 id={headingId}>{t("admin_users.title")}</h1>
            <p className="hero-lead prose">{t("admin_users.lead")}</p>
          </div>
          <button
            type="button"
            className="btn btn-primary"
            onClick={() => {
              resetCreateForm();
              createMutation.reset();
              setCreateOpen(true);
            }}
          >
            <Icon name="user" className="icon-sm" />
            <span>{t("admin_users.create_button")}</span>
          </button>
        </div>
        <SettingsTabs />
      </div>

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
          <label className="field-label" htmlFor={roleFilterId}>
            {t("admin_users.role_filter")}
          </label>
          <select
            id={roleFilterId}
            className="field-control"
            value={roleFilter}
            onChange={(e) => setRoleFilter(e.target.value as "" | GlobalRole)}
          >
            <option value="">{t("admin_users.all_roles")}</option>
            <option value="user">{t("roles.user")}</option>
            <option value="curator">{t("roles.curator")}</option>
            <option value="admin">{t("roles.admin")}</option>
          </select>
        </div>

        <div className="field-stack">
          <label className="field-label" htmlFor={statusFilterId}>
            {t("admin_users.status_filter")}
          </label>
          <select
            id={statusFilterId}
            className="field-control"
            value={statusFilter}
            onChange={(e) => setStatusFilter(e.target.value as "" | "active" | "disabled")}
          >
            <option value="">{t("admin_users.all_statuses")}</option>
            <option value="active">{t("admin_users.status_active")}</option>
            <option value="disabled">{t("admin_users.status_disabled")}</option>
          </select>
        </div>
      </div>

      {total !== undefined && (
        <p className="field-hint">{t("admin_users.total", { count: total })}</p>
      )}

      <FormErrorBanner error={usersQuery.error} />

      {usersQuery.isPending && items.length === 0 ? (
        <p className="loading-indicator">{t("status.loading")}</p>
      ) : items.length === 0 ? (
        <p className="status-card-body">{t("admin_users.empty")}</p>
      ) : (
        <ul className="settings-list">
          {items.map((account) => (
            <li key={account.id} className="settings-row">
              <div className="settings-row-main">
                <div className="settings-row-title">
                  <span>{account.username}</span>
                  {account.displayName && account.displayName !== account.username && (
                    <span className="field-hint">({account.displayName})</span>
                  )}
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

              <div className="settings-row-actions">
                <button
                  type="button"
                  className="btn btn-secondary"
                  onClick={() => openEdit(account)}
                >
                  {t("admin_users.edit_action")}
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
                  {t("admin_users.reset_link_action")}
                </button>
                <button
                  type="button"
                  className="btn btn-danger"
                  onClick={() => {
                    revokeSessionsMutation.reset();
                    setRevokeTarget(account);
                  }}
                >
                  {t("admin_users.revoke_sessions_action")}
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

      <SettingsDialog
        open={createOpen}
        title={t("admin_users.create_dialog_title")}
        preventClose={createMutation.isPending}
        onClose={() => {
          setCreateOpen(false);
          resetCreateForm();
        }}
      >
        {createdResetLink ? (
          <>
            <CopyOnceLinkBox
              heading={t("admin_users.generated_link_heading")}
              note={t("admin_users.generated_link_once_note")}
              link={createdResetLink}
            />
            <div className="settings-dialog-actions">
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
            </div>
          </>
        ) : (
          <form
            className="auth-form"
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
            <FormErrorBanner error={createMutation.error} />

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
                  hasFieldError(createMutation.error, "username") ? createUsernameErrId : undefined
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

            <div className="field-stack">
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
              <FieldErrorText id={createEmailErrId} error={createMutation.error} field="email" />
            </div>

            <div className="field-stack">
              <label className="field-label" htmlFor={createRoleId}>
                {t("fields.role")}
              </label>
              <select
                id={createRoleId}
                className="field-control"
                aria-invalid={hasFieldError(createMutation.error, "globalRole") || undefined}
                aria-describedby={
                  hasFieldError(createMutation.error, "globalRole") ? createRoleErrId : undefined
                }
                value={createRole}
                onChange={(e) => setCreateRole(e.target.value as GlobalRole)}
              >
                <option value="user">{t("roles.user")}</option>
                <option value="curator">{t("roles.curator")}</option>
                <option value="admin">{t("roles.admin")}</option>
              </select>
              <FieldErrorText
                id={createRoleErrId}
                error={createMutation.error}
                field="globalRole"
              />
            </div>

            <fieldset className="settings-radio-group">
              <legend className="field-label">{t("admin_users.credential_mode_label")}</legend>
              <label className="settings-radio-row">
                <input
                  type="radio"
                  name="create-credential-mode"
                  checked={createCredentialMode === "password"}
                  onChange={() => setCreateCredentialMode("password")}
                />
                <span>{t("admin_users.credential_mode_password")}</span>
              </label>
              <label className="settings-radio-row">
                <input
                  type="radio"
                  name="create-credential-mode"
                  checked={createCredentialMode === "reset"}
                  onChange={() => setCreateCredentialMode("reset")}
                />
                <span>{t("admin_users.credential_mode_reset")}</span>
              </label>
            </fieldset>

            {createCredentialMode === "password" ? (
              <>
                <div className="field-stack">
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
                <label className="check-row">
                  <input
                    type="checkbox"
                    checked={createMustChange}
                    onChange={(e) => setCreateMustChange(e.target.checked)}
                  />
                  <span>{t("admin_users.must_change_checkbox")}</span>
                </label>
              </>
            ) : (
              <div className="field-stack">
                <label className="field-label" htmlFor={createResetTtlId}>
                  {t("fields.reset_link_ttl")}
                </label>
                <select
                  id={createResetTtlId}
                  className="field-control"
                  aria-invalid={
                    hasFieldError(createMutation.error, "resetLinkTtlSeconds") || undefined
                  }
                  aria-describedby={
                    hasFieldError(createMutation.error, "resetLinkTtlSeconds")
                      ? createResetTtlErrId
                      : undefined
                  }
                  value={createResetTtl}
                  onChange={(e) => setCreateResetTtl(e.target.value)}
                >
                  {RESET_TTL_OPTIONS.map((opt) => (
                    <option key={opt.value || "default"} value={opt.value}>
                      {t(opt.key)}
                    </option>
                  ))}
                </select>
                <FieldErrorText
                  id={createResetTtlErrId}
                  error={createMutation.error}
                  field="resetLinkTtlSeconds"
                />
              </div>
            )}

            <div className="settings-dialog-actions">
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
              <button type="submit" className="btn btn-primary" disabled={createMutation.isPending}>
                {t("actions.create_user")}
              </button>
            </div>
          </form>
        )}
      </SettingsDialog>

      <SettingsDialog
        open={editTarget !== null}
        title={t("admin_users.edit_dialog_title", { username: editTarget?.username ?? "" })}
        preventClose={editMutation.isPending}
        onClose={() => setEditTarget(null)}
      >
        <form className="auth-form" onSubmit={handleEditSubmit}>
          <FormErrorBanner error={editMutation.error} />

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
                hasFieldError(editMutation.error, "displayName") ? editDisplayNameErrId : undefined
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

          <div className="field-stack">
            <label className="field-label" htmlFor={editRoleId}>
              {t("fields.role")}
            </label>
            <select
              id={editRoleId}
              className="field-control"
              disabled={isEditingSelf}
              aria-invalid={hasFieldError(editMutation.error, "globalRole") || undefined}
              aria-describedby={
                hasFieldError(editMutation.error, "globalRole") ? editRoleErrId : undefined
              }
              value={editRole}
              onChange={(e) => setEditRole(e.target.value as GlobalRole)}
            >
              <option value="user">{t("roles.user")}</option>
              <option value="curator">{t("roles.curator")}</option>
              <option value="admin">{t("roles.admin")}</option>
            </select>
            <FieldErrorText id={editRoleErrId} error={editMutation.error} field="globalRole" />
          </div>

          <label className="check-row">
            <input
              type="checkbox"
              checked={editMustChange}
              onChange={(e) => setEditMustChange(e.target.checked)}
            />
            <span>{t("admin_users.must_change_checkbox")}</span>
          </label>

          <label className="check-row">
            <input
              type="checkbox"
              disabled={isEditingSelf}
              checked={editDisabled}
              onChange={(e) => setEditDisabled(e.target.checked)}
            />
            <span>{t("admin_users.disable_checkbox")}</span>
          </label>

          <div className="settings-dialog-actions">
            <button
              type="button"
              className="btn btn-ghost"
              disabled={editMutation.isPending}
              onClick={() => setEditTarget(null)}
            >
              {t("actions.cancel")}
            </button>
            <button type="submit" className="btn btn-primary" disabled={editMutation.isPending}>
              {t("actions.save_changes")}
            </button>
          </div>
        </form>
      </SettingsDialog>

      <SettingsDialog
        open={resetTarget !== null}
        title={t("admin_users.reset_dialog_title")}
        preventClose={resetLinkMutation.isPending}
        onClose={() => {
          setResetTarget(null);
          setMintedResetLink(null);
        }}
      >
        {mintedResetLink ? (
          <>
            <CopyOnceLinkBox
              heading={t("admin_users.generated_link_heading")}
              note={t("admin_users.generated_link_once_note")}
              link={mintedResetLink}
            />
            <div className="settings-dialog-actions">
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
            </div>
          </>
        ) : (
          <form
            className="auth-form"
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
            <p className="status-card-body">
              {t("admin_users.reset_dialog_body", { username: resetTarget?.username ?? "" })}
            </p>
            <FormErrorBanner error={resetLinkMutation.error} />
            <div className="field-stack">
              <label className="field-label" htmlFor={mintResetTtlId}>
                {t("fields.reset_link_ttl")}
              </label>
              <select
                id={mintResetTtlId}
                className="field-control"
                aria-invalid={hasFieldError(resetLinkMutation.error, "ttlSeconds") || undefined}
                aria-describedby={
                  hasFieldError(resetLinkMutation.error, "ttlSeconds")
                    ? mintResetTtlErrId
                    : undefined
                }
                value={resetTtl}
                onChange={(e) => setResetTtl(e.target.value)}
              >
                {RESET_TTL_OPTIONS.map((opt) => (
                  <option key={opt.value || "default"} value={opt.value}>
                    {t(opt.key)}
                  </option>
                ))}
              </select>
              <FieldErrorText
                id={mintResetTtlErrId}
                error={resetLinkMutation.error}
                field="ttlSeconds"
              />
            </div>
            <div className="settings-dialog-actions">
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
              >
                {t("actions.mint_reset_link")}
              </button>
            </div>
          </form>
        )}
      </SettingsDialog>

      <SettingsDialog
        open={revokeTarget !== null}
        title={t("admin_users.revoke_sessions_title", { username: revokeTarget?.username ?? "" })}
        preventClose={revokeSessionsMutation.isPending}
        onClose={() => setRevokeTarget(null)}
      >
        <p className="status-card-body">
          {t("admin_users.revoke_sessions_body", { username: revokeTarget?.username ?? "" })}
        </p>
        <FormErrorBanner error={revokeSessionsMutation.error} />
        <div className="settings-dialog-actions">
          <button
            type="button"
            className="btn btn-ghost"
            disabled={revokeSessionsMutation.isPending}
            onClick={() => setRevokeTarget(null)}
          >
            {t("actions.cancel")}
          </button>
          <button
            type="button"
            className="btn btn-danger"
            disabled={revokeSessionsMutation.isPending}
            onClick={() => {
              if (revokeTarget) {
                revokeSessionsMutation.mutate({ target: revokeTarget });
              }
            }}
          >
            {t("actions.revoke_all_sessions")}
          </button>
        </div>
      </SettingsDialog>
    </section>
  );
}
