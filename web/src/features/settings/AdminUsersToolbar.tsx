import type { GlobalRole } from "@momiji/core/auth";
import { useMemo } from "react";
import { useTranslation } from "react-i18next";
import {
  FormField,
  SegmentedControl,
  type SegmentedControlOption,
  ThemedSelect,
  type ThemedSelectOption,
} from "../../ui";

export interface AdminUsersToolbarProps {
  searchInput: string;
  onSearchChange: (value: string) => void;
  onSearchCompositionStart: () => void;
  onSearchCompositionEnd: (value: string) => void;
  onSearchCommitNow: (value: string) => void;
  onSearchClear: () => void;
  roleFilter: "" | GlobalRole;
  onRoleFilterChange: (role: "" | GlobalRole) => void;
  statusFilter: "" | "active" | "disabled";
  onStatusFilterChange: (status: "" | "active" | "disabled") => void;
}

export function AdminUsersToolbar({
  searchInput,
  onSearchChange,
  onSearchCompositionStart,
  onSearchCompositionEnd,
  onSearchCommitNow,
  onSearchClear,
  roleFilter,
  onRoleFilterChange,
  statusFilter,
  onStatusFilterChange,
}: AdminUsersToolbarProps) {
  const { t } = useTranslation("auth");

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

  return (
    <div className="settings-toolbar">
      <FormField as="search" className="settings-toolbar-search">
        <FormField.Label>{t("admin_users.search_label")}</FormField.Label>
        <FormField.Input
          type="search"
          startIcon="search"
          onClear={onSearchClear}
          placeholder={t("admin_users.search_placeholder")}
          value={searchInput}
          onChange={(e) => onSearchChange(e.target.value)}
          onCompositionStart={onSearchCompositionStart}
          onCompositionEnd={(e) => onSearchCompositionEnd(e.currentTarget.value)}
          onKeyDown={(e) => {
            if (e.key === "Enter") {
              e.preventDefault();
              onSearchCommitNow(e.currentTarget.value);
            }
          }}
        />
      </FormField>

      <FormField>
        <FormField.Label>{t("admin_users.role_filter")}</FormField.Label>
        <ThemedSelect
          value={roleFilter}
          options={roleFilterOptions}
          onChange={onRoleFilterChange}
        />
      </FormField>

      <FormField>
        <FormField.Group as="div" label={t("admin_users.status_filter")}>
          <SegmentedControl
            mode="toggle"
            value={statusFilter}
            options={statusFilterOptions}
            onChange={onStatusFilterChange}
          />
        </FormField.Group>
      </FormField>
    </div>
  );
}
