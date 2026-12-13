import "./settings.css";
import type { GeneratedTokenLink, InviteItem } from "@momiji/core/auth";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useEffect, useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { apiClient } from "../../lib/api";
import { Icon, useToast } from "../../ui";
import { FieldErrorText, FormErrorBanner, hasFieldError } from "../auth";
import {
  CopyOnceLinkBox,
  SettingsDialog,
  SettingsTabs,
  useLocaleDateFormatter,
} from "./SettingsShared";

const ADMIN_INVITES_QUERY_KEY = ["admin", "invites"] as const;

type InviteStatus = "active" | "revoked" | "expired" | "exhausted";

function resolveInviteStatus(invite: InviteItem, nowMs: number): InviteStatus {
  if (invite.revokedAt) {
    return "revoked";
  }
  if (invite.expiresAt) {
    const exp = Date.parse(invite.expiresAt);
    if (!Number.isNaN(exp) && exp <= nowMs) {
      return "expired";
    }
  }
  if (invite.maxUses !== undefined && invite.useCount >= invite.maxUses) {
    return "exhausted";
  }
  return "active";
}

interface CreateInviteVars {
  role: "user" | "curator";
  maxUses: string;
  expiresInSeconds: string;
  noExpiry: boolean;
  note: string;
}

export function AdminInvitesPage() {
  const { t } = useTranslation("auth");
  const queryClient = useQueryClient();
  const toast = useToast();
  const formatDate = useLocaleDateFormatter();

  const headingId = useId();
  const inviteRoleId = useId();
  const inviteMaxUsesId = useId();
  const inviteMaxUsesErrId = useId();
  const inviteExpiresInId = useId();
  const inviteNoteId = useId();
  const inviteNoteErrId = useId();

  const [createOpen, setCreateOpen] = useState(false);
  const [role, setRole] = useState<"user" | "curator">("user");
  const [maxUses, setMaxUses] = useState("1");
  const [expiresInSeconds, setExpiresInSeconds] = useState("604800");
  const [noExpiry, setNoExpiry] = useState(false);
  const [note, setNote] = useState("");
  const [createdLink, setCreatedLink] = useState<GeneratedTokenLink | null>(null);
  const [revokeTarget, setRevokeTarget] = useState<InviteItem | null>(null);
  const [nowMs, setNowMs] = useState(() => Date.now());

  useEffect(() => {
    document.title = t("admin_invites.meta_title");
  }, [t]);

  const invitesQuery = useQuery({
    queryKey: ADMIN_INVITES_QUERY_KEY,
    queryFn: ({ signal }) => apiClient.admin.listInvites({ limit: 50 }, { signal }),
  });

  useEffect(() => {
    if (invitesQuery.dataUpdatedAt > 0) {
      setNowMs(Date.now());
    }
  }, [invitesQuery.dataUpdatedAt]);

  const resetCreateForm = () => {
    setRole("user");
    setMaxUses("1");
    setExpiresInSeconds("604800");
    setNoExpiry(false);
    setNote("");
    setCreatedLink(null);
  };

  const createMutation = useMutation({
    mutationFn: (vars: CreateInviteVars) => {
      const parsedUses = Number.parseInt(vars.maxUses, 10);
      return apiClient.admin.createInvite({
        role: vars.role,
        maxUses: Number.isFinite(parsedUses) && parsedUses >= 1 ? parsedUses : 1,
        noExpiry: vars.noExpiry,
        ...(!vars.noExpiry ? { expiresInSeconds: Number(vars.expiresInSeconds) } : {}),
        ...(vars.note.trim() ? { note: vars.note.trim() } : {}),
      });
    },
    onSuccess: async (res) => {
      setCreatedLink(res.link);
      await queryClient.invalidateQueries({ queryKey: ADMIN_INVITES_QUERY_KEY });
    },
  });

  const revokeMutation = useMutation({
    mutationFn: (inviteId: string) => apiClient.admin.revokeInvite(inviteId),
    onSuccess: async () => {
      setRevokeTarget(null);
      toast.show(t("admin_invites.invite_revoked"), "success");
      await queryClient.invalidateQueries({ queryKey: ADMIN_INVITES_QUERY_KEY });
    },
  });

  const items = invitesQuery.data?.items ?? [];
  const totalInvites = invitesQuery.data?.total;

  return (
    <section className="settings-page" aria-labelledby={headingId}>
      <div className="settings-head">
        <span className="eyebrow">{t("admin_invites.eyebrow")}</span>
        <div className="settings-section-head">
          <div className="settings-section-title">
            <h1 id={headingId}>{t("admin_invites.title")}</h1>
            <p className="hero-lead prose">{t("admin_invites.lead")}</p>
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
            <Icon name="link" className="icon-sm" />
            <span>{t("admin_invites.create_button")}</span>
          </button>
        </div>
        <SettingsTabs />
      </div>

      <FormErrorBanner error={invitesQuery.error} />

      {totalInvites !== undefined && totalInvites > items.length && (
        <p className="field-hint">
          {t("admin_invites.truncated_notice", { shown: items.length, total: totalInvites })}
        </p>
      )}

      {invitesQuery.isPending ? (
        <p className="loading-indicator">{t("status.loading")}</p>
      ) : items.length === 0 ? (
        <p className="status-card-body">{t("admin_invites.empty")}</p>
      ) : (
        <ul className="settings-list">
          {items.map((invite) => {
            const status = resolveInviteStatus(invite, nowMs);
            return (
              <li key={invite.id} className="settings-row">
                <div className="settings-row-main">
                  <div className="settings-row-title">
                    <span>{invite.note || invite.id}</span>
                    <span className="badge badge-muted">{t(`roles.${invite.role}`)}</span>
                    <span
                      className={
                        status === "active"
                          ? "badge badge-success"
                          : status === "revoked"
                            ? "badge badge-danger"
                            : "badge badge-muted"
                      }
                    >
                      {t(`admin_invites.status_${status}`)}
                    </span>
                  </div>
                  <div className="settings-row-meta">
                    <span>
                      {invite.maxUses !== undefined
                        ? t("admin_invites.uses_count", {
                            used: invite.useCount,
                            max: invite.maxUses,
                          })
                        : t("admin_invites.unlimited_uses", { used: invite.useCount })}
                    </span>
                    {invite.expiresAt ? (
                      <time dateTime={invite.expiresAt}>
                        {t("admin_invites.expires_at", { date: formatDate(invite.expiresAt) })}
                      </time>
                    ) : (
                      <span>{t("admin_invites.expires_never")}</span>
                    )}
                    {invite.createdByUsername && (
                      <span>
                        {t("admin_invites.created_by", { username: invite.createdByUsername })}
                      </span>
                    )}
                  </div>
                </div>

                {status === "active" && (
                  <div className="settings-row-actions">
                    <button
                      type="button"
                      className="btn btn-danger"
                      onClick={() => {
                        revokeMutation.reset();
                        setRevokeTarget(invite);
                      }}
                    >
                      {t("admin_invites.revoke_action")}
                    </button>
                  </div>
                )}
              </li>
            );
          })}
        </ul>
      )}

      <SettingsDialog
        open={createOpen}
        title={t("admin_invites.create_dialog_title")}
        preventClose={createMutation.isPending}
        onClose={() => {
          setCreateOpen(false);
          resetCreateForm();
        }}
      >
        {createdLink ? (
          <>
            <CopyOnceLinkBox
              heading={t("admin_invites.generated_link_heading")}
              note={t("admin_invites.generated_link_once_note")}
              link={createdLink}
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
              createMutation.mutate({ role, maxUses, expiresInSeconds, noExpiry, note });
            }}
          >
            <FormErrorBanner error={createMutation.error} />

            <div className="field-stack">
              <label className="field-label" htmlFor={inviteRoleId}>
                {t("fields.role")}
              </label>
              <select
                id={inviteRoleId}
                className="field-control"
                value={role}
                onChange={(e) => setRole(e.target.value as "user" | "curator")}
              >
                <option value="user">{t("roles.user")}</option>
                <option value="curator">{t("roles.curator")}</option>
              </select>
            </div>

            <div className="field-stack">
              <label className="field-label" htmlFor={inviteMaxUsesId}>
                {t("fields.max_uses")}
              </label>
              <input
                id={inviteMaxUsesId}
                type="number"
                min={1}
                className="field-control"
                aria-invalid={hasFieldError(createMutation.error, "maxUses") || undefined}
                aria-describedby={
                  hasFieldError(createMutation.error, "maxUses") ? inviteMaxUsesErrId : undefined
                }
                value={maxUses}
                onChange={(e) => setMaxUses(e.target.value)}
              />
              <FieldErrorText
                id={inviteMaxUsesErrId}
                error={createMutation.error}
                field="maxUses"
              />
            </div>

            <label className="check-row">
              <input
                type="checkbox"
                checked={noExpiry}
                onChange={(e) => setNoExpiry(e.target.checked)}
              />
              <span>{t("fields.no_expiry")}</span>
            </label>

            {!noExpiry && (
              <div className="field-stack">
                <label className="field-label" htmlFor={inviteExpiresInId}>
                  {t("fields.expires_in")}
                </label>
                <select
                  id={inviteExpiresInId}
                  className="field-control"
                  value={expiresInSeconds}
                  onChange={(e) => setExpiresInSeconds(e.target.value)}
                >
                  <option value="86400">{t("admin_invites.ttl_1d")}</option>
                  <option value="604800">{t("admin_invites.ttl_7d")}</option>
                  <option value="2592000">{t("admin_invites.ttl_30d")}</option>
                </select>
              </div>
            )}

            <div className="field-stack">
              <label className="field-label" htmlFor={inviteNoteId}>
                {t("fields.note")}
              </label>
              <input
                id={inviteNoteId}
                type="text"
                className="field-control"
                aria-invalid={hasFieldError(createMutation.error, "note") || undefined}
                aria-describedby={
                  hasFieldError(createMutation.error, "note") ? inviteNoteErrId : undefined
                }
                value={note}
                onChange={(e) => setNote(e.target.value)}
              />
              <FieldErrorText id={inviteNoteErrId} error={createMutation.error} field="note" />
            </div>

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
                {t("actions.create_invite")}
              </button>
            </div>
          </form>
        )}
      </SettingsDialog>

      <SettingsDialog
        open={revokeTarget !== null}
        title={t("admin_invites.revoke_dialog_title")}
        preventClose={revokeMutation.isPending}
        onClose={() => setRevokeTarget(null)}
      >
        <p className="status-card-body">{t("admin_invites.revoke_dialog_body")}</p>
        <FormErrorBanner error={revokeMutation.error} />
        <div className="settings-dialog-actions">
          <button
            type="button"
            className="btn btn-ghost"
            disabled={revokeMutation.isPending}
            onClick={() => setRevokeTarget(null)}
          >
            {t("actions.cancel")}
          </button>
          <button
            type="button"
            className="btn btn-danger"
            disabled={revokeMutation.isPending}
            onClick={() => {
              if (revokeTarget) {
                revokeMutation.mutate(revokeTarget.id);
              }
            }}
          >
            {t("actions.revoke_invite")}
          </button>
        </div>
      </SettingsDialog>
    </section>
  );
}
