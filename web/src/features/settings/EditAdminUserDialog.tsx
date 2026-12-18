import type { AdminPatchUserInput } from "@momiji/core/api";
import type { AdminUser, GlobalRole } from "@momiji/core/auth";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { ApiErrorBanner, useApiFieldError } from "../../lib/ApiErrorBanner";
import { apiClient } from "../../lib/api";
import {
  Button,
  FormField,
  ModalDialog,
  SegmentedControl,
  type SegmentedControlOption,
  useToast,
} from "../../ui";
import { ME_QUERY_KEY } from "../auth";
import { ADMIN_USERS_QUERY_KEY, buildDirtyUserPatch } from "./adminUsersPatch";

interface EditUserVars {
  userId: string;
  patch: AdminPatchUserInput;
}

export interface EditAdminUserDialogProps {
  target: AdminUser | null;
  currentUserId: string | undefined;
  onClose: () => void;
}

export function EditAdminUserDialog({ target, currentUserId, onClose }: EditAdminUserDialogProps) {
  const { t } = useTranslation("auth");
  const queryClient = useQueryClient();
  const toast = useToast();
  const getFieldError = useApiFieldError("auth");

  const [prevTarget, setPrevTarget] = useState<AdminUser | null>(null);
  const [displayName, setDisplayName] = useState("");
  const [email, setEmail] = useState("");
  const [role, setRole] = useState<GlobalRole>("user");
  const [mustChange, setMustChange] = useState(false);
  const [disabled, setDisabled] = useState(false);

  if (target !== prevTarget) {
    setPrevTarget(target);
    if (target) {
      setDisplayName(target.displayName ?? "");
      setEmail(target.email ?? "");
      setRole(target.globalRole);
      setMustChange(target.mustChangePassword);
      setDisabled(Boolean(target.disabledAt));
    }
  }

  const globalRoleOptions = useMemo<readonly SegmentedControlOption<GlobalRole>[]>(
    () => [
      { value: "user", label: t("roles.user") },
      { value: "curator", label: t("roles.curator") },
      { value: "admin", label: t("roles.admin") },
    ],
    [t],
  );

  const editMutation = useMutation({
    mutationFn: (vars: EditUserVars) => apiClient.admin.patchUser(vars.userId, vars.patch),
    onSuccess: async (updated) => {
      onClose();
      toast.show(t("admin_users.user_updated", { username: updated.username }), "success");
      await queryClient.invalidateQueries({ queryKey: ADMIN_USERS_QUERY_KEY });
      if (currentUserId && updated.id === currentUserId) {
        await queryClient.invalidateQueries({ queryKey: ME_QUERY_KEY });
      }
    },
  });

  const handleClose = () => {
    editMutation.reset();
    onClose();
  };

  const isEditingSelf = Boolean(target && currentUserId && target.id === currentUserId);
  const roleError = getFieldError(editMutation.error, "globalRole");

  const handleSubmit = (e: FormEvent) => {
    e.preventDefault();
    if (!target) {
      return;
    }
    const patch = buildDirtyUserPatch(target, {
      displayName,
      email,
      role,
      mustChange,
      disabled,
    });
    if (Object.keys(patch).length === 0) {
      handleClose();
      return;
    }
    editMutation.mutate({ userId: target.id, patch });
  };

  return (
    <ModalDialog
      open={target !== null}
      title={t("admin_users.edit_dialog_title", { username: target?.username ?? "" })}
      busy={editMutation.isPending}
      size="md"
      closeLabel={t("actions.close")}
      onClose={handleClose}
    >
      <form onSubmit={handleSubmit}>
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
                value={displayName}
                onChange={(e) => setDisplayName(e.target.value)}
              />
              <FormField.Error />
            </FormField>

            <FormField error={getFieldError(editMutation.error, "email")}>
              <FormField.Label>{t("fields.email_optional")}</FormField.Label>
              <FormField.Input
                type="email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
              />
              <FormField.Error />
            </FormField>

            <FormField
              className="settings-modal-field-full"
              error={roleError}
              disabled={isEditingSelf || editMutation.isPending}
            >
              <FormField.Group as="div" label={t("fields.role")}>
                <SegmentedControl
                  mode="radio"
                  ariaLabel={t("fields.role")}
                  value={role}
                  options={globalRoleOptions}
                  invalid={Boolean(roleError)}
                  disabled={isEditingSelf || editMutation.isPending}
                  onChange={setRole}
                />
              </FormField.Group>
              <FormField.Error />
            </FormField>

            <label className="check-row settings-modal-field-full">
              <input
                type="checkbox"
                checked={mustChange}
                onChange={(e) => setMustChange(e.target.checked)}
              />
              <span>{t("admin_users.must_change_checkbox")}</span>
            </label>

            <label className="check-row settings-modal-field-full">
              <input
                type="checkbox"
                disabled={isEditingSelf}
                checked={disabled}
                onChange={(e) => setDisabled(e.target.checked)}
              />
              <span>{t("admin_users.disable_checkbox")}</span>
            </label>
          </div>
        </ModalDialog.Body>

        <ModalDialog.Footer>
          <Button variant="ghost" disabled={editMutation.isPending} onClick={handleClose}>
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
  );
}
