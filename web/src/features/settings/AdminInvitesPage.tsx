import "./settings.css";
import { formatTtlDuration, type GeneratedTokenLink, type InviteItem } from "@momiji/core/auth";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useEffect, useId, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { apiClient } from "../../lib/api";
import {
  ConfirmDialog,
  Icon,
  ModalDialog,
  SegmentedControl,
  type SegmentedControlOption,
  useToast,
} from "../../ui";
import { FieldErrorText, FormErrorBanner, hasFieldError } from "../auth";
import {
  CopyOnceLinkBox,
  SettingsLayout,
  useAdminConfigQuery,
  useLocaleDateFormatter,
} from "./SettingsShared";

const ADMIN_INVITES_QUERY_KEY = ["admin", "invites"] as const;

const INVITE_TTL_PRESETS = [
  { seconds: 86_400, key: "admin_invites.ttl_1d" },
  { seconds: 604_800, key: "admin_invites.ttl_7d" },
  { seconds: 2_592_000, key: "admin_invites.ttl_30d" },
] as const;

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
  const inviteRoleLabelId = useId();
  const inviteRoleErrId = useId();
  const inviteMaxUsesId = useId();
  const inviteMaxUsesErrId = useId();
  const inviteExpiresInLabelId = useId();
  const inviteExpiresInErrId = useId();
  const inviteNoteId = useId();
  const inviteNoteErrId = useId();

  const [createOpen, setCreateOpen] = useState(false);
  const [role, setRole] = useState<"user" | "curator">("user");
  const [maxUses, setMaxUses] = useState("1");
  const [expiresInSeconds, setExpiresInSeconds] = useState("");
  const [noExpiry, setNoExpiry] = useState(false);
  const [note, setNote] = useState("");
  const [createdLink, setCreatedLink] = useState<GeneratedTokenLink | null>(null);
  const [revokeTarget, setRevokeTarget] = useState<InviteItem | null>(null);
  const [nowMs, setNowMs] = useState(() => Date.now());

  useEffect(() => {
    document.title = t("admin_invites.meta_title");
  }, [t]);

  const adminConfigQuery = useAdminConfigQuery();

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
    setExpiresInSeconds("");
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
        ...(!vars.noExpiry && vars.expiresInSeconds
          ? { expiresInSeconds: Number(vars.expiresInSeconds) }
          : {}),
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

  const inviteRoleOptions = useMemo<readonly SegmentedControlOption<"user" | "curator">[]>(
    () => [
      { value: "user", label: t("roles.user") },
      { value: "curator", label: t("roles.curator") },
    ],
    [t],
  );

  const inviteTtlOptions = useMemo<readonly SegmentedControlOption<string>[]>(() => {
    const config = adminConfigQuery.data;
    const defaultLabel = config
      ? t("admin_invites.ttl_default_value", {
          duration: formatTtlDuration(config.inviteDefaultTtlSeconds),
        })
      : t("admin_invites.ttl_default");
    const options: SegmentedControlOption<string>[] = [{ value: "", label: defaultLabel }];
    const defaultSeconds = config?.inviteDefaultTtlSeconds;

    for (const preset of INVITE_TTL_PRESETS) {
      if (preset.seconds !== defaultSeconds) {
        options.push({ value: String(preset.seconds), label: t(preset.key) });
      }
    }
    return options;
  }, [adminConfigQuery.data, t]);

  const items = invitesQuery.data?.items ?? [];
  const totalInvites = invitesQuery.data?.total;

  return (
    <SettingsLayout
      headingId={headingId}
      eyebrow={t("admin_invites.eyebrow")}
      title={t("admin_invites.title")}
      lead={t("admin_invites.lead")}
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
          <span>{t("admin_invites.create_button")}</span>
        </button>
      }
    >
      <FormErrorBanner error={invitesQuery.error} />

      {totalInvites !== undefined && totalInvites > items.length && (
        <p className="field-hint">
          {t("admin_invites.truncated_notice", { shown: items.length, total: totalInvites })}
        </p>
      )}

      {invitesQuery.isPending ? (
        <p className="loading-indicator" role="status">
          {t("admin_invites.loading")}
        </p>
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
                      className="btn btn-danger-ghost"
                      onClick={() => {
                        revokeMutation.reset();
                        setRevokeTarget(invite);
                      }}
                    >
                      <Icon name="trash" className="icon-sm" />
                      <span>{t("admin_invites.revoke_action")}</span>
                    </button>
                  </div>
                )}
              </li>
            );
          })}
        </ul>
      )}

      <ModalDialog
        open={createOpen}
        title={t("admin_invites.create_dialog_title")}
        busy={createMutation.isPending}
        size="md"
        closeLabel={t("actions.close")}
        onClose={() => {
          setCreateOpen(false);
          resetCreateForm();
        }}
      >
        {createdLink ? (
          <>
            <ModalDialog.Body>
              <CopyOnceLinkBox
                heading={t("admin_invites.generated_link_heading")}
                note={t("admin_invites.generated_link_once_note")}
                link={createdLink}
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
              createMutation.mutate({ role, maxUses, expiresInSeconds, noExpiry, note });
            }}
          >
            <ModalDialog.Body>
              <FormErrorBanner
                error={createMutation.error}
                highlightedFields={
                  noExpiry
                    ? ["role", "maxUses", "note"]
                    : ["role", "maxUses", "expiresInSeconds", "note"]
                }
              />

              <div className="field-stack">
                <span id={inviteRoleLabelId} className="field-label">
                  {t("fields.role")}
                </span>
                <SegmentedControl
                  mode="radio"
                  ariaLabelledBy={inviteRoleLabelId}
                  value={role}
                  options={inviteRoleOptions}
                  invalid={hasFieldError(createMutation.error, "role")}
                  describedBy={
                    hasFieldError(createMutation.error, "role") ? inviteRoleErrId : undefined
                  }
                  disabled={createMutation.isPending}
                  onChange={setRole}
                />
                <FieldErrorText id={inviteRoleErrId} error={createMutation.error} field="role" />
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
                  <span id={inviteExpiresInLabelId} className="field-label">
                    {t("fields.expires_in")}
                  </span>
                  <SegmentedControl
                    mode="radio"
                    ariaLabelledBy={inviteExpiresInLabelId}
                    value={expiresInSeconds}
                    options={inviteTtlOptions}
                    invalid={hasFieldError(createMutation.error, "expiresInSeconds")}
                    describedBy={
                      hasFieldError(createMutation.error, "expiresInSeconds")
                        ? inviteExpiresInErrId
                        : undefined
                    }
                    disabled={createMutation.isPending}
                    onChange={setExpiresInSeconds}
                  />
                  <FieldErrorText
                    id={inviteExpiresInErrId}
                    error={createMutation.error}
                    field="expiresInSeconds"
                  />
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
                {t("actions.create_invite")}
              </button>
            </ModalDialog.Footer>
          </form>
        )}
      </ModalDialog>

      <ConfirmDialog
        open={revokeTarget !== null}
        title={t("admin_invites.revoke_dialog_title")}
        description={t("admin_invites.revoke_dialog_body")}
        confirmLabel={t("actions.revoke_invite")}
        cancelLabel={t("actions.cancel")}
        closeLabel={t("actions.close")}
        variant="danger"
        busy={revokeMutation.isPending}
        onConfirm={() => {
          if (revokeTarget) {
            revokeMutation.mutate(revokeTarget.id);
          }
        }}
        onCancel={() => setRevokeTarget(null)}
      >
        <FormErrorBanner error={revokeMutation.error} />
      </ConfirmDialog>
    </SettingsLayout>
  );
}
