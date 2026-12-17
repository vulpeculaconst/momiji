import "./FormField.css";
import {
  createContext,
  type HTMLAttributes,
  type InputHTMLAttributes,
  type LabelHTMLAttributes,
  type ReactNode,
  type Ref,
  type TextareaHTMLAttributes,
  useCallback,
  useContext,
  useId,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import { useTranslation } from "react-i18next";
import { Icon, type IconName } from "../Icon/Icon";

export type FormFieldElement = "div" | "search";

export interface FormFieldProps {
  id?: string;
  invalid?: boolean;
  disabled?: boolean;
  error?: ReactNode;
  hint?: ReactNode;
  as?: FormFieldElement;
  className?: string;
  children: ReactNode;
}

export interface FormFieldContextValue {
  inputId: string;
  labelId: string;
  hintId: string;
  errorId: string;
  isInvalid: boolean;
  disabled: boolean;
  hint?: ReactNode;
  error?: ReactNode;
  getDescribedBy: (extraDescribedBy?: string) => string | undefined;
}

export type FormFieldLabelProps = LabelHTMLAttributes<HTMLLabelElement>;

export interface FormFieldInputProps extends InputHTMLAttributes<HTMLInputElement> {
  ref?: Ref<HTMLInputElement>;
  startIcon?: IconName;
  endIcon?: IconName;
  onClear?: () => void;
  clearLabel?: string;
  showClear?: boolean;
}

export interface FieldInputFrameProps extends InputHTMLAttributes<HTMLInputElement> {
  ref?: Ref<HTMLInputElement>;
  frameRef?: Ref<HTMLElement>;
  startIcon?: IconName;
  endIcon?: IconName;
  onClear?: () => void;
  clearLabel?: string;
  showClear?: boolean;
}

export interface FormFieldTextareaProps extends TextareaHTMLAttributes<HTMLTextAreaElement> {
  ref?: Ref<HTMLTextAreaElement>;
  onClear?: () => void;
  clearLabel?: string;
  showClear?: boolean;
}

export type FormFieldHintProps = HTMLAttributes<HTMLParagraphElement>;
export type FormFieldErrorProps = HTMLAttributes<HTMLParagraphElement>;

export interface FormFieldGroupProps extends HTMLAttributes<HTMLElement> {
  label?: ReactNode;
  labelId?: string;
  as?: "fieldset" | "div";
  invalid?: boolean;
  disabled?: boolean;
}

interface FormFieldRegistrationContextValue {
  setMountedHint: (mounted: boolean) => void;
  setMountedError: (mounted: boolean) => void;
}

const FormFieldContext = createContext<FormFieldContextValue | null>(null);
const FormFieldRegistrationContext = createContext<FormFieldRegistrationContextValue | null>(null);

/** Returns the nearest enclosing `<FormField>` context for custom controls (e.g. `ThemedSelect`). */
export function useFormField(): FormFieldContextValue {
  const ctx = useContext(FormFieldContext);
  if (!ctx) {
    throw new Error("useFormField must be used within FormField");
  }
  return ctx;
}

/** Returns the nearest enclosing `<FormField>` context, or `null` when used standalone. */
export function useOptionalFormField(): FormFieldContextValue | null {
  return useContext(FormFieldContext);
}

function useMergedRef<T>(externalRef: Ref<T> | undefined) {
  const localRef = useRef<T | null>(null);
  const refCallback = useCallback(
    (node: T | null) => {
      localRef.current = node;
      if (typeof externalRef === "function") {
        return externalRef(node);
      }
      if (externalRef) {
        const refObject = externalRef;
        refObject.current = node;
      }
      return undefined;
    },
    [externalRef],
  );
  return { localRef, refCallback };
}

function buildControlClassName(
  className: string | undefined,
  ...extraClasses: Array<string | false | undefined>
): string {
  const tokens = className ? className.trim().split(/\s+/).filter(Boolean) : [];
  const classes: string[] = [];
  if (!tokens.includes("field-control")) {
    classes.push("field-control");
  }
  classes.push(...tokens);
  for (const extraClass of extraClasses) {
    if (extraClass && !tokens.includes(extraClass) && !classes.includes(extraClass)) {
      classes.push(extraClass);
    }
  }
  return classes.join(" ");
}

function ClearFieldButton({
  label,
  disabled,
  onClick,
}: {
  label: string;
  disabled: boolean;
  onClick: () => void;
}) {
  return (
    <button
      type="button"
      className="field-clear-btn"
      aria-label={label}
      title={label}
      disabled={disabled}
      onPointerDown={(event) => {
        event.preventDefault();
      }}
      onClick={onClick}
    >
      <Icon name="close" className="icon-sm" />
    </button>
  );
}

function FormFieldLabel({ id, htmlFor, className, ...props }: FormFieldLabelProps) {
  const ctx = useFormField();
  return (
    // biome-ignore lint/a11y/noLabelWithoutControl: htmlFor wires the label to ctx.inputId inside FormField
    <label
      id={id ?? ctx.labelId}
      htmlFor={htmlFor ?? ctx.inputId}
      className={className ? `field-label ${className}` : "field-label"}
      {...props}
    />
  );
}

function assignRef<T>(ref: Ref<T> | undefined, node: T | null) {
  if (typeof ref === "function") {
    ref(node);
    return;
  }
  if (ref) {
    ref.current = node;
  }
}

/**
 * Shared input + optional affix/clear frame used by `FormField.Input` and `Combobox.Input`
 * so both controls reuse the same `.field-control` / `.field-clear-*` visual grammar.
 */
export function FieldInputFrame({
  id,
  className,
  disabled,
  ref: externalRef,
  frameRef,
  startIcon,
  endIcon,
  onClear,
  clearLabel,
  showClear,
  value,
  ...rest
}: FieldInputFrameProps) {
  const { t } = useTranslation("common");
  const { localRef, refCallback } = useMergedRef(externalRef);
  const inputNodeRef = useRef<HTMLInputElement | null>(null);
  const wrapperNodeRef = useRef<HTMLDivElement | null>(null);

  const shouldShowClear = Boolean(
    onClear && (showClear ?? (typeof value === "string" && value.length > 0)),
  );
  const shouldShowEndIcon = Boolean(endIcon && !shouldShowClear);
  const hasAffixWrapper = Boolean(onClear || startIcon || endIcon);
  const resolvedClearLabel = clearLabel ?? t("actions.clear", "Clear");

  const setInputRef = useCallback(
    (node: HTMLInputElement | null) => {
      inputNodeRef.current = node;
      refCallback(node);
    },
    [refCallback],
  );

  const setFrameElementRef = useCallback((node: HTMLDivElement | null) => {
    wrapperNodeRef.current = node;
  }, []);

  useLayoutEffect(() => {
    const frameNode = hasAffixWrapper ? wrapperNodeRef.current : inputNodeRef.current;
    assignRef(frameRef, frameNode);
    return () => {
      assignRef(frameRef, null);
    };
  }, [frameRef, hasAffixWrapper]);

  const inputElement = (
    <input
      ref={setInputRef}
      id={id}
      className={buildControlClassName(
        className,
        startIcon ? "field-has-start-icon" : undefined,
        shouldShowEndIcon ? "field-has-end-icon" : undefined,
        shouldShowClear ? "field-clear-input" : undefined,
      )}
      disabled={disabled}
      value={value}
      {...rest}
    />
  );

  if (!hasAffixWrapper) {
    return inputElement;
  }

  return (
    <div ref={setFrameElementRef} className="field-clear-wrap">
      {startIcon && (
        <Icon name={startIcon} className="icon-sm field-affix-icon field-affix-icon--start" />
      )}
      {inputElement}
      {shouldShowEndIcon && endIcon && (
        <Icon name={endIcon} className="icon-sm field-affix-icon field-affix-icon--end" />
      )}
      {shouldShowClear && (
        <ClearFieldButton
          label={resolvedClearLabel}
          disabled={Boolean(disabled)}
          onClick={() => {
            if (disabled) {
              return;
            }
            onClear?.();
            localRef.current?.focus();
          }}
        />
      )}
    </div>
  );
}

function FormFieldInput({
  id,
  className,
  disabled,
  ref: externalRef,
  startIcon,
  endIcon,
  onClear,
  clearLabel,
  showClear,
  "aria-invalid": ariaInvalid,
  "aria-describedby": ariaDescribedBy,
  ...rest
}: FormFieldInputProps) {
  const ctx = useFormField();
  const resolvedDisabled = disabled ?? ctx.disabled;

  return (
    <FieldInputFrame
      ref={externalRef}
      id={id ?? ctx.inputId}
      className={className}
      disabled={resolvedDisabled}
      aria-invalid={ariaInvalid ?? (ctx.isInvalid || undefined)}
      aria-describedby={ctx.getDescribedBy(ariaDescribedBy)}
      startIcon={startIcon}
      endIcon={endIcon}
      onClear={onClear}
      clearLabel={clearLabel}
      showClear={showClear}
      {...rest}
    />
  );
}

function FormFieldTextarea({
  id,
  className,
  disabled,
  ref: externalRef,
  onClear,
  clearLabel,
  showClear,
  "aria-invalid": ariaInvalid,
  "aria-describedby": ariaDescribedBy,
  ...rest
}: FormFieldTextareaProps) {
  const ctx = useFormField();
  const { t } = useTranslation("common");
  const { localRef, refCallback } = useMergedRef(externalRef);

  const resolvedDisabled = disabled ?? ctx.disabled;
  const shouldShowClear = Boolean(
    onClear && (showClear ?? (typeof rest.value === "string" && rest.value.length > 0)),
  );
  const resolvedClearLabel = clearLabel ?? t("actions.clear", "Clear");

  const textareaElement = (
    <textarea
      ref={refCallback}
      id={id ?? ctx.inputId}
      className={buildControlClassName(
        className,
        shouldShowClear ? "field-clear-textarea" : undefined,
      )}
      disabled={resolvedDisabled}
      aria-invalid={ariaInvalid ?? (ctx.isInvalid || undefined)}
      aria-describedby={ctx.getDescribedBy(ariaDescribedBy)}
      {...rest}
    />
  );

  if (!onClear) {
    return textareaElement;
  }

  return (
    <div className="field-clear-wrap field-clear-wrap--multiline">
      {textareaElement}
      {shouldShowClear && (
        <ClearFieldButton
          label={resolvedClearLabel}
          disabled={resolvedDisabled}
          onClick={() => {
            if (resolvedDisabled) {
              return;
            }
            onClear();
            localRef.current?.focus();
          }}
        />
      )}
    </div>
  );
}

function FormFieldHint({ id, className, children, ...props }: FormFieldHintProps) {
  const ctx = useFormField();
  const reg = useContext(FormFieldRegistrationContext);
  const content = children ?? ctx.hint;
  const hasContent = Boolean(content);
  const hasHintProp = Boolean(ctx.hint);

  useLayoutEffect(() => {
    if (hasHintProp || !hasContent) {
      return;
    }
    reg?.setMountedHint(true);
    return () => {
      reg?.setMountedHint(false);
    };
  }, [hasContent, hasHintProp, reg]);

  if (!hasContent) {
    return null;
  }

  return (
    <p
      id={id ?? ctx.hintId}
      className={className ? `field-hint ${className}` : "field-hint"}
      {...props}
    >
      {content}
    </p>
  );
}

function FormFieldError({ id, className, role, children, ...props }: FormFieldErrorProps) {
  const ctx = useFormField();
  const reg = useContext(FormFieldRegistrationContext);
  const content = children ?? ctx.error;
  const hasContent = Boolean(content);
  const hasErrorProp = Boolean(ctx.error);

  useLayoutEffect(() => {
    if (hasErrorProp || !hasContent) {
      return;
    }
    reg?.setMountedError(true);
    return () => {
      reg?.setMountedError(false);
    };
  }, [hasContent, hasErrorProp, reg]);

  if (!hasContent) {
    return null;
  }

  return (
    <p
      id={id ?? ctx.errorId}
      className={className ? `field-error ${className}` : "field-error"}
      role={role ?? "alert"}
      {...props}
    >
      <Icon name="alert" className="icon-sm" />
      <span>{content}</span>
    </p>
  );
}

/**
 * Semantic group wrapper (`<fieldset>` by default, or `div[role="group"]`) with
 * `<span id={labelId} className="field-label">` so non-`<input>` controls like `SegmentedControl`
 * or button lists inherit `aria-labelledby`, `aria-describedby`, and `aria-invalid` inside `<FormField>`.
 */
function FormFieldGroup({
  label,
  labelId,
  as = "fieldset",
  invalid,
  disabled,
  className,
  "aria-label": ariaLabel,
  "aria-labelledby": ariaLabelledBy,
  "aria-invalid": ariaInvalid,
  "aria-describedby": ariaDescribedBy,
  children,
  ...rest
}: FormFieldGroupProps) {
  const ctx = useFormField();
  const resolvedLabelId = labelId ?? ctx.labelId;
  const resolvedInvalid = invalid ?? ctx.isInvalid;
  const resolvedDisabled = disabled ?? ctx.disabled;
  const groupClassName = className ? `field-group ${className}` : "field-group";
  const hasLabel = label !== undefined && label !== null && label !== false;
  const resolvedAriaLabelledBy = ariaLabelledBy ?? (hasLabel ? resolvedLabelId : undefined);
  const resolvedAriaLabel = !resolvedAriaLabelledBy ? ariaLabel : undefined;
  const resolvedDescribedBy = ctx.getDescribedBy(ariaDescribedBy);

  const groupElement =
    as === "fieldset" ? (
      <fieldset
        className={groupClassName}
        disabled={resolvedDisabled}
        aria-label={resolvedAriaLabel}
        aria-labelledby={resolvedAriaLabelledBy}
        aria-invalid={ariaInvalid ?? (resolvedInvalid || undefined)}
        aria-describedby={resolvedDescribedBy}
        data-invalid={resolvedInvalid ? "true" : undefined}
        data-disabled={resolvedDisabled ? "true" : undefined}
        {...rest}
      >
        {children}
      </fieldset>
    ) : (
      // biome-ignore lint/a11y/useSemanticElements: callers may opt into div[role="group"] when avoiding nested fieldsets
      <div
        role="group"
        className={groupClassName}
        aria-label={resolvedAriaLabel}
        aria-labelledby={resolvedAriaLabelledBy}
        aria-invalid={ariaInvalid ?? (resolvedInvalid || undefined)}
        aria-describedby={resolvedDescribedBy}
        aria-disabled={resolvedDisabled || undefined}
        data-invalid={resolvedInvalid ? "true" : undefined}
        data-disabled={resolvedDisabled ? "true" : undefined}
        {...rest}
      >
        {children}
      </div>
    );

  return (
    <>
      {hasLabel && (
        <span id={resolvedLabelId} className="field-label">
          {label}
        </span>
      )}
      {groupElement}
    </>
  );
}

/**
 * Compound form field wrapper providing shared `useId()` wiring, `aria-invalid`/`aria-describedby`
 * context, accessible validation alerts, and zero-reflow inset clear buttons.
 */
function FormFieldRoot({
  id,
  invalid = false,
  disabled = false,
  error,
  hint,
  as = "div",
  className,
  children,
}: FormFieldProps) {
  const generatedId = useId();
  const inputId = id ?? generatedId;
  const labelId = `${inputId}-label`;
  const hintId = `${inputId}-hint`;
  const errorId = `${inputId}-error`;

  const [mountedHint, setMountedHint] = useState(false);
  const [mountedError, setMountedError] = useState(false);

  const hasHint = Boolean(hint) || mountedHint;
  const hasError = Boolean(error) || mountedError;
  const isInvalid = Boolean(invalid || hasError);

  const getDescribedBy = useCallback(
    (extraDescribedBy?: string) => {
      const ids: string[] = [];
      if (hasHint) {
        ids.push(hintId);
      }
      if (hasError) {
        ids.push(errorId);
      }
      if (extraDescribedBy) {
        for (const token of extraDescribedBy.trim().split(/\s+/)) {
          if (token && !ids.includes(token)) {
            ids.push(token);
          }
        }
      }
      return ids.length > 0 ? ids.join(" ") : undefined;
    },
    [errorId, hasError, hasHint, hintId],
  );

  const contextValue = useMemo<FormFieldContextValue>(
    () => ({
      inputId,
      labelId,
      hintId,
      errorId,
      isInvalid,
      disabled,
      hint,
      error,
      getDescribedBy,
    }),
    [disabled, error, errorId, getDescribedBy, hint, hintId, inputId, isInvalid, labelId],
  );

  const registrationValue = useMemo<FormFieldRegistrationContextValue>(
    () => ({
      setMountedHint,
      setMountedError,
    }),
    [],
  );

  const rootClassName = className ? `momiji-field ${className}` : "momiji-field";

  return (
    <FormFieldRegistrationContext.Provider value={registrationValue}>
      <FormFieldContext.Provider value={contextValue}>
        {as === "search" ? (
          <search className={rootClassName}>{children}</search>
        ) : (
          <div className={rootClassName}>{children}</div>
        )}
      </FormFieldContext.Provider>
    </FormFieldRegistrationContext.Provider>
  );
}

export const FormField = Object.assign(FormFieldRoot, {
  Label: FormFieldLabel,
  Input: FormFieldInput,
  Textarea: FormFieldTextarea,
  Hint: FormFieldHint,
  Error: FormFieldError,
  Group: FormFieldGroup,
});
