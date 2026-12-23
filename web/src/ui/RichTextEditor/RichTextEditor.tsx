import "./RichTextEditor.css";
import type { RichDoc } from "@momiji/core/richtext";
import { lazy, Suspense, useId } from "react";
import { useTranslation } from "react-i18next";
import { useOptionalFormField } from "../FormField/FormField";

export type RichTextEditorVariant = "full" | "compact";

export interface RichTextEditorProps {
  value: RichDoc | null;
  onChange: (next: RichDoc | null) => void;
  variant?: RichTextEditorVariant;
  maxRunes: number;
  placeholder?: string;
  disabled?: boolean;
  invalid?: boolean;
  describedBy?: string;
  id?: string;
  clearLabel?: string;
  onClear?: () => void;
  onCommitShortcut?: () => void;
  onCancelShortcut?: () => void;
  autoFocus?: boolean;
  className?: string;
  ariaLabel?: string;
}

const LazyRichTextEditorCore = lazy(() =>
  import("./RichTextEditorCore").then((mod) => ({ default: mod.RichTextEditorCore })),
);

function RichTextEditorSkeleton({
  variant,
  loadingLabel,
  className,
}: {
  variant: RichTextEditorVariant;
  loadingLabel: string;
  className?: string;
}) {
  const classes = [
    "rte-frame",
    "rte-skeleton",
    variant === "compact" ? "rte-frame--compact" : "rte-frame--full",
    className,
  ]
    .filter(Boolean)
    .join(" ");

  return (
    <div className={classes} role="status" aria-live="polite">
      <div className="rte-skeleton-toolbar" aria-hidden="true" />
      <div className="rte-skeleton-body">
        <span className="loading-indicator">{loadingLabel}</span>
      </div>
      <div className="rte-skeleton-footer" aria-hidden="true" />
    </div>
  );
}

/**
 * Lazy-loaded rich-text editor shell with zero TipTap imports so read-only
 * routes never pay the ProseMirror/TipTap bundle cost. Automatically integrates
 * with an enclosing `<FormField>` when present.
 */
export function RichTextEditor({
  variant = "full",
  disabled,
  invalid,
  describedBy,
  id,
  className,
  ariaLabel,
  ...rest
}: RichTextEditorProps) {
  const { t } = useTranslation("common");
  const formField = useOptionalFormField();
  const generatedId = useId();

  const resolvedId = id ?? formField?.inputId ?? generatedId;
  const resolvedDisabled = disabled ?? formField?.disabled ?? false;
  const resolvedInvalid = invalid ?? formField?.isInvalid ?? false;
  const resolvedDescribedBy = formField ? formField.getDescribedBy(describedBy) : describedBy;
  const resolvedLabelledBy = ariaLabel ? undefined : formField?.labelId;

  return (
    <Suspense
      fallback={
        <RichTextEditorSkeleton
          variant={variant}
          loadingLabel={t("richtext_editor.loading", "Loading editor…")}
          className={className}
        />
      }
    >
      <LazyRichTextEditorCore
        {...rest}
        variant={variant}
        id={resolvedId}
        disabled={resolvedDisabled}
        invalid={resolvedInvalid}
        describedBy={resolvedDescribedBy}
        ariaLabel={ariaLabel}
        ariaLabelledBy={resolvedLabelledBy}
        className={className}
      />
    </Suspense>
  );
}
