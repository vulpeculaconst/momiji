import type { GeneratedTokenLink, GlobalRole } from "@momiji/core/auth";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { ApiErrorBanner, useApiFieldError } from "../../lib/ApiErrorBanner";
import { apiClient } from "../../lib/api";
import {
  Button,
  CopyField,
  FormField,
  ModalDialog,
  SegmentedControl,
  type SegmentedControlOption,
  ThemedSelect,
  type ThemedSelectOption,
  useLocaleDateFormatter,
  useToast,
} from "../../ui";
import { ADMIN_USERS_QUERY_KEY } from "./adminUsersPatch";
import { resolveGeneratedLinkUrl } from "./generatedTokenLink";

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

export interface CreateAdminUserDialogProps {
  open: boolean;
  resetTtlOptions: readonly ThemedSelectOption<string>[];
  onClose: () => void;
}

export function CreateAdminUserDialog({
  open,
  resetTtlOptions,
  onClose,
}: CreateAdminUserDialogProps) {
  const { t } = useTranslation("auth");
  const queryClient = useQueryClient();
  const toast = useToast();
  const formatDate = useLocaleDateFormatter();
  const getFieldError = useApiFieldError("auth");

  const [username, setUsername] = useState("");
  const [displayName, setDisplayName] = useState("");
  const [email, setEmail] = useState("");
  const [role, setRole] = useState<GlobalRole>("user");
  const [credentialMode, setCredentialMode] = useState<"password" | "reset">("password");
  const [password, setPassword] = useState("");
  const [mustChange, setMustChange] = useState(true);
  const [resetTtl, setResetTtl] = useState("");
  const [createdResetLink, setCreatedResetLink] = useState<GeneratedTokenLink | null>(null);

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

  const resetForm = () => {
    setUsername("");
    setDisplayName("");
    setEmail("");
    setRole("user");
    setCredentialMode("password");
    setPassword("");
    setMustChange(true);
    setResetTtl("");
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
        resetForm();
        onClose();
      }
    },
  });

  const handleClose = () => {
    resetForm();
    createMutation.reset();
    onClose();
  };

  const roleError = getFieldError(createMutation.error, "globalRole");

  return (
    <ModalDialog
      open={open}
      title={t("admin_users.create_dialog_title")}
      busy={createMutation.isPending}
      size="md"
      closeLabel={t("actions.close")}
      onClose={handleClose}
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
            <Button variant="primary" onClick={handleClose}>
              {t("actions.close")}
            </Button>
          </ModalDialog.Footer>
        </>
      ) : (
        <form
          onSubmit={(e: FormEvent) => {
            e.preventDefault();
            createMutation.mutate({
              username,
              displayName,
              email,
              role,
              credentialMode,
              password,
              mustChange,
              resetTtl,
            });
          }}
        >
          <ModalDialog.Body>
            <ApiErrorBanner
              namespace="auth"
              error={createMutation.error}
              highlightedFields={
                credentialMode === "password"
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
                  value={username}
                  onChange={(e) => setUsername(e.target.value)}
                />
                <FormField.Error />
              </FormField>

              <FormField error={getFieldError(createMutation.error, "displayName")}>
                <FormField.Label>{t("fields.display_name_optional")}</FormField.Label>
                <FormField.Input
                  type="text"
                  value={displayName}
                  onChange={(e) => setDisplayName(e.target.value)}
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
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                />
                <FormField.Error />
              </FormField>

              <FormField
                className="settings-modal-field-full"
                error={roleError}
                disabled={createMutation.isPending}
              >
                <FormField.Group as="div" label={t("fields.role")}>
                  <SegmentedControl
                    mode="radio"
                    ariaLabel={t("fields.role")}
                    value={role}
                    options={globalRoleOptions}
                    invalid={Boolean(roleError)}
                    disabled={createMutation.isPending}
                    onChange={setRole}
                  />
                </FormField.Group>
                <FormField.Error />
              </FormField>

              <FormField className="settings-modal-field-full" disabled={createMutation.isPending}>
                <FormField.Group as="div" label={t("admin_users.credential_mode_label")}>
                  <SegmentedControl
                    mode="radio"
                    ariaLabel={t("admin_users.credential_mode_label")}
                    value={credentialMode}
                    options={credentialModeOptions}
                    disabled={createMutation.isPending}
                    onChange={setCredentialMode}
                  />
                </FormField.Group>
              </FormField>

              {credentialMode === "password" ? (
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
                      value={password}
                      onChange={(e) => setPassword(e.target.value)}
                    />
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
                </>
              ) : (
                <FormField
                  className="settings-modal-field-full"
                  error={getFieldError(createMutation.error, "resetLinkTtlSeconds")}
                  disabled={createMutation.isPending}
                >
                  <FormField.Label>{t("fields.reset_link_ttl")}</FormField.Label>
                  <ThemedSelect value={resetTtl} options={resetTtlOptions} onChange={setResetTtl} />
                  <FormField.Error />
                </FormField>
              )}
            </div>
          </ModalDialog.Body>

          <ModalDialog.Footer>
            <Button variant="ghost" disabled={createMutation.isPending} onClick={handleClose}>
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
  );
}
