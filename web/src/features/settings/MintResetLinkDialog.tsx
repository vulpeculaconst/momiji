import type { AdminUser, GeneratedTokenLink } from "@momiji/core/auth";
import { useMutation } from "@tanstack/react-query";
import { type FormEvent, useState } from "react";
import { useTranslation } from "react-i18next";
import { ApiErrorBanner, useApiFieldError } from "../../lib/ApiErrorBanner";
import { apiClient } from "../../lib/api";
import {
  Button,
  CopyField,
  FormField,
  ModalDialog,
  ThemedSelect,
  type ThemedSelectOption,
  useLocaleDateFormatter,
  useToast,
} from "../../ui";
import { resolveGeneratedLinkUrl } from "./generatedTokenLink";

interface ResetLinkVars {
  userId: string;
  ttlSeconds?: number;
}

export interface MintResetLinkDialogProps {
  target: AdminUser | null;
  resetTtlOptions: readonly ThemedSelectOption<string>[];
  onClose: () => void;
}

export function MintResetLinkDialog({
  target,
  resetTtlOptions,
  onClose,
}: MintResetLinkDialogProps) {
  const { t } = useTranslation("auth");
  const toast = useToast();
  const formatDate = useLocaleDateFormatter();
  const getFieldError = useApiFieldError("auth");

  const [prevTarget, setPrevTarget] = useState<AdminUser | null>(null);
  const [resetTtl, setResetTtl] = useState("");
  const [mintedResetLink, setMintedResetLink] = useState<GeneratedTokenLink | null>(null);

  if (target !== prevTarget) {
    setPrevTarget(target);
    if (target) {
      setResetTtl("");
      setMintedResetLink(null);
    }
  }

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

  const handleClose = () => {
    setMintedResetLink(null);
    resetLinkMutation.reset();
    onClose();
  };

  return (
    <ModalDialog
      open={target !== null}
      title={t("admin_users.reset_dialog_title")}
      busy={resetLinkMutation.isPending}
      size="md"
      closeLabel={t("actions.close")}
      onClose={handleClose}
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
            <Button variant="primary" onClick={handleClose}>
              {t("actions.close")}
            </Button>
          </ModalDialog.Footer>
        </>
      ) : (
        <form
          onSubmit={(e: FormEvent) => {
            e.preventDefault();
            if (!target) {
              return;
            }
            resetLinkMutation.mutate({
              userId: target.id,
              ...(resetTtl ? { ttlSeconds: Number(resetTtl) } : {}),
            });
          }}
        >
          <ModalDialog.Body>
            <p className="settings-modal-intro">
              {t("admin_users.reset_dialog_body", { username: target?.username ?? "" })}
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
            <Button variant="ghost" disabled={resetLinkMutation.isPending} onClick={handleClose}>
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
  );
}
