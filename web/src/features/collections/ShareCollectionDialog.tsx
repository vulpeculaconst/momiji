import "./collections.css";
import type { CollectionMemberRole } from "@momiji/core/api";
import { COLLECTION_MEMBER_ROLES, collectionKeys } from "@momiji/core/collections";
import { useApiFieldError, useLocale } from "@momiji/react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, Fragment, useEffect, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { apiClient } from "../../lib/api";
import {
  ApiErrorBanner,
  Button,
  Divider,
  FormField,
  ModalDialog,
  SegmentedControl,
  type SegmentedControlOption,
  UserIdentity,
} from "../../ui";
import { SegmentedFieldGroup } from "./CollectionPolicyFields";
import { ExternalKanjiWarningBanner } from "./ExternalKanjiWarningBanner";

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
  const locale = useLocale();
  const queryClient = useQueryClient();
  const fieldError = useApiFieldError("collections");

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
        <Button variant="secondary" disabled={busy} onClick={onClose}>
          {t("collections:actions.done")}
        </Button>
      }
    >
      <div className="collection-dialog-form">
        <ExternalKanjiWarningBanner
          collectionId={collectionId}
          locale={locale}
          variant="share"
          enabled={open}
        />

        <form className="collection-dialog-form" onSubmit={handleAddMember}>
          <FormField error={fieldError(addMemberMutation.error, "username")} disabled={busy}>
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

          <SegmentedFieldGroup
            label={t("collections:share_dialog.role_label")}
            value={role}
            options={roleOptions}
            disabled={busy}
            onChange={setRole}
          />

          <div>
            <Button
              type="submit"
              variant="primary"
              disabled={busy || !username.trim()}
              aria-busy={addMemberMutation.isPending || undefined}
            >
              {t("collections:share_dialog.invite_action")}
            </Button>
          </div>
        </form>

        {activeError && (
          <ApiErrorBanner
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
            {members.map((member, index) => (
              <Fragment key={member.userId}>
                {index > 0 && (
                  <li aria-hidden="true">
                    <Divider variant="subtle" spacing="none" />
                  </li>
                )}
                <li className="collection-member-row">
                  <UserIdentity
                    displayName={member.displayName}
                    username={member.username}
                    size="sm"
                  />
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
                    <Button
                      variant="danger-ghost"
                      leadingIcon="trash"
                      disabled={busy}
                      aria-label={`${t("collections:share_dialog.remove_member")} ${member.username}`}
                      onClick={() => {
                        addMemberMutation.reset();
                        updateMemberMutation.reset();
                        removeMemberMutation.mutate(member.userId);
                      }}
                    >
                      {t("collections:share_dialog.remove_member")}
                    </Button>
                  </div>
                </li>
              </Fragment>
            ))}
          </ul>
        )}
      </div>
    </ModalDialog>
  );
}
