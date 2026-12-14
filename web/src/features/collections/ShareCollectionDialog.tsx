import "./collections.css";
import type { CollectionMemberRole } from "@momiji/core/api";
import { COLLECTION_MEMBER_ROLES, collectionKeys } from "@momiji/core/collections";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useEffect, useId, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { apiClient } from "../../lib/api";
import {
  FormField,
  Icon,
  ModalDialog,
  SegmentedControl,
  type SegmentedControlOption,
  UserAvatar,
} from "../../ui";
import { OverlayErrorBanner } from "../overlays/OverlayErrorBanner";
import { getCollectionFieldErrorText } from "./CollectionFieldError";

export interface ShareCollectionDialogProps {
  open: boolean;
  onClose: () => void;
  collectionId: string;
  collectionTitle: string;
}

export function ShareCollectionDialog({
  open,
  onClose,
  collectionId,
  collectionTitle,
}: ShareCollectionDialogProps) {
  const { t } = useTranslation(["collections", "common"]);
  const queryClient = useQueryClient();

  const roleLabelId = useId();

  const [username, setUsername] = useState("");
  const [role, setRole] = useState<CollectionMemberRole>("viewer");

  const membersQuery = useQuery({
    queryKey: collectionKeys.members(collectionId),
    enabled: open && Boolean(collectionId),
    queryFn: ({ signal }) => apiClient.collections.listMembers(collectionId, { signal }),
  });

  const addMemberMutation = useMutation({
    mutationFn: (vars: { username: string; role: CollectionMemberRole }) =>
      apiClient.collections.addMember(collectionId, {
        username: vars.username.trim(),
        role: vars.role,
      }),
    onSuccess: async () => {
      setUsername("");
      await queryClient.invalidateQueries({ queryKey: collectionKeys.members(collectionId) });
    },
  });

  const updateMemberMutation = useMutation({
    mutationFn: (vars: { userId: string; role: CollectionMemberRole }) =>
      apiClient.collections.updateMember(collectionId, vars.userId, { role: vars.role }),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: collectionKeys.members(collectionId) });
    },
  });

  const removeMemberMutation = useMutation({
    mutationFn: (userId: string) => apiClient.collections.removeMember(collectionId, userId),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: collectionKeys.members(collectionId) });
    },
  });

  const resetAddMember = addMemberMutation.reset;
  const resetUpdateMember = updateMemberMutation.reset;
  const resetRemoveMember = removeMemberMutation.reset;
  const wasOpenRef = useRef(open);

  useEffect(() => {
    const wasOpen = wasOpenRef.current;
    wasOpenRef.current = open;
    if (wasOpen && !open) {
      resetAddMember();
      resetUpdateMember();
      resetRemoveMember();
      setUsername("");
      setRole("viewer");
    } else if (!wasOpen && open) {
      resetAddMember();
      resetUpdateMember();
      resetRemoveMember();
    }
  }, [open, resetAddMember, resetRemoveMember, resetUpdateMember]);

  const roleOptions = useMemo<readonly SegmentedControlOption<CollectionMemberRole>[]>(
    () =>
      COLLECTION_MEMBER_ROLES.map((memberRole) => ({
        value: memberRole,
        label: t(`collections:roles.${memberRole}`),
      })),
    [t],
  );

  const busy =
    addMemberMutation.isPending || updateMemberMutation.isPending || removeMemberMutation.isPending;

  const activeError =
    addMemberMutation.error ??
    updateMemberMutation.error ??
    removeMemberMutation.error ??
    membersQuery.error;

  const usernameError = getCollectionFieldErrorText(addMemberMutation.error, "username", t);

  const handleAddMember = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (!username.trim()) {
      return;
    }
    updateMemberMutation.reset();
    removeMemberMutation.reset();
    addMemberMutation.mutate({ username, role });
  };

  const members = membersQuery.data?.items ?? [];

  return (
    <ModalDialog
      open={open}
      onClose={onClose}
      busy={busy}
      size="md"
      title={t("collections:share_dialog.title")}
      description={collectionTitle}
      footer={
        <button type="button" className="btn btn-secondary" disabled={busy} onClick={onClose}>
          {t("collections:actions.done")}
        </button>
      }
    >
      <div className="collection-dialog-form">
        <form className="collection-dialog-form" onSubmit={handleAddMember}>
          <FormField error={usernameError} disabled={busy}>
            <FormField.Label>{t("collections:share_dialog.username_label")}</FormField.Label>
            <FormField.Input
              type="text"
              placeholder={t("collections:share_dialog.username_placeholder")}
              autoComplete="off"
              value={username}
              onChange={(event) => setUsername(event.target.value)}
              onClear={() => setUsername("")}
            />
            <FormField.Error />
          </FormField>

          <div className="momiji-field">
            <span id={roleLabelId} className="field-label">
              {t("collections:share_dialog.role_label")}
            </span>
            <SegmentedControl
              mode="radio"
              ariaLabelledBy={roleLabelId}
              value={role}
              options={roleOptions}
              disabled={busy}
              onChange={setRole}
            />
          </div>

          <div>
            <button
              type="submit"
              className="btn btn-primary"
              disabled={busy || !username.trim()}
              aria-busy={addMemberMutation.isPending || undefined}
            >
              <Icon name="plus" className="icon-sm" />
              <span>{t("collections:share_dialog.invite_action")}</span>
            </button>
          </div>
        </form>

        {activeError && (
          <OverlayErrorBanner
            error={activeError}
            namespace="collections"
            highlightedFields={["username"]}
          />
        )}

        {membersQuery.isPending ? (
          <p className="loading-indicator" role="status">
            {t("collections:hub.loading")}
          </p>
        ) : members.length === 0 ? (
          <p className="field-hint">{t("collections:share_dialog.empty_members")}</p>
        ) : (
          <ul className="collection-members-list">
            {members.map((member) => {
              const display = member.displayName.trim() || `@${member.username}`;
              return (
                <li key={member.userId} className="collection-member-row">
                  <div className="collection-member-identity">
                    <UserAvatar
                      username={member.username}
                      displayName={member.displayName}
                      size="sm"
                    />
                    <div className="collection-member-names">
                      <strong>{display}</strong>
                      <span className="collection-member-username">@{member.username}</span>
                    </div>
                  </div>
                  <div className="collection-member-controls">
                    <SegmentedControl
                      size="sm"
                      mode="radio"
                      ariaLabel={`${t("collections:share_dialog.role_label")} — ${member.username}`}
                      value={member.role}
                      options={roleOptions}
                      disabled={busy}
                      onChange={(nextRole) => {
                        addMemberMutation.reset();
                        removeMemberMutation.reset();
                        updateMemberMutation.mutate({ userId: member.userId, role: nextRole });
                      }}
                    />
                    <button
                      type="button"
                      className="btn btn-danger-ghost"
                      disabled={busy}
                      aria-label={`${t("collections:share_dialog.remove_member")} ${member.username}`}
                      onClick={() => {
                        addMemberMutation.reset();
                        updateMemberMutation.reset();
                        removeMemberMutation.mutate(member.userId);
                      }}
                    >
                      <Icon name="trash" className="icon-sm" />
                      <span>{t("collections:share_dialog.remove_member")}</span>
                    </button>
                  </div>
                </li>
              );
            })}
          </ul>
        )}
      </div>
    </ModalDialog>
  );
}
