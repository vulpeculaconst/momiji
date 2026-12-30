import "./collections.css";
import type {
  CollectionVisibility,
  DeckImportResultDTO,
  ImportCollectionInput,
  UnresolvedEntryPolicy,
} from "@momiji/core/api";
import {
  COLLECTION_LIMITS,
  canPublishCollections,
  type DeckImportParseErrorCode,
  type DeckImportParseResult,
  MAX_DECK_IMPORT_BYTES,
  parseDeckImportJson,
} from "@momiji/core/collections";
import { useApiFieldError } from "@momiji/react";
import { useImportCollection } from "@momiji/react/collections";
import {
  type ChangeEvent,
  type DragEvent,
  type FormEvent,
  useEffect,
  useId,
  useMemo,
  useRef,
  useState,
} from "react";
import { useTranslation } from "react-i18next";
import { useNavigate } from "react-router";
import { apiClient } from "../../lib/api";
import {
  AlertBanner,
  ApiErrorBanner,
  Button,
  Divider,
  FormField,
  Icon,
  ModalDialog,
  SegmentedControl,
  type SegmentedControlOption,
  Surface,
  useToast,
} from "../../ui";
import { useAuth } from "../auth";
import { SegmentedFieldGroup } from "./CollectionPolicyFields";

type ImportSourceTab = "upload" | "paste";
type ClientParseError = DeckImportParseErrorCode | "read_failed";
type UploadParseState = DeckImportParseResult | { ok: false; errorCode: ClientParseError };

export interface ImportCollectionDialogProps {
  open: boolean;
  onClose: () => void;
  parentId?: string;
  parentTitle?: string;
}

function withUniqueKeys<T>(
  items: readonly T[],
  baseKey: (item: T) => string,
): Array<{ key: string; item: T }> {
  const seen = new Map<string, number>();
  return items.map((item) => {
    const base = baseKey(item);
    const count = (seen.get(base) ?? 0) + 1;
    seen.set(base, count);
    return { key: count === 1 ? base : `${base}#${count}`, item };
  });
}

async function readFileAsText(file: File): Promise<string> {
  if (typeof file.text === "function") {
    return file.text();
  }
  return new Promise<string>((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(typeof reader.result === "string" ? reader.result : "");
    reader.onerror = () => reject(reader.error ?? new Error("File read failed"));
    reader.readAsText(file);
  });
}

export function ImportCollectionDialog({
  open,
  onClose,
  parentId,
  parentTitle,
}: ImportCollectionDialogProps) {
  const { t } = useTranslation(["collections", "common"]);
  const { user } = useAuth();
  const navigate = useNavigate();
  const toast = useToast();
  const fieldError = useApiFieldError("collections");

  const fileInputId = useId();
  const fileInputRef = useRef<HTMLInputElement>(null);
  const readSeqRef = useRef(0);
  const dragDepthRef = useRef(0);
  const wasOpenRef = useRef(false);

  const importMutation = useImportCollection(apiClient);
  const resetImport = importMutation.reset;

  const [sourceTab, setSourceTab] = useState<ImportSourceTab>("upload");
  const [uploadFilename, setUploadFilename] = useState<string | null>(null);
  const [uploadState, setUploadState] = useState<UploadParseState | null>(null);
  const [pasteText, setPasteText] = useState("");
  const [isReadingFile, setIsReadingFile] = useState(false);
  const [isDragging, setIsDragging] = useState(false);
  const [titleOverride, setTitleOverride] = useState("");
  const [visibility, setVisibility] = useState<CollectionVisibility>("private");
  const [includeNotes, setIncludeNotes] = useState(true);
  const [policy, setPolicy] = useState<UnresolvedEntryPolicy>("skip");
  const [report, setReport] = useState<DeckImportResultDTO | null>(null);

  const allowPublish = !parentId && canPublishCollections(user);

  useEffect(() => {
    const wasOpen = wasOpenRef.current;
    wasOpenRef.current = open;
    if (wasOpen && !open) {
      readSeqRef.current += 1;
      dragDepthRef.current = 0;
      resetImport();
      return;
    }
    if (!open || wasOpen) {
      return;
    }
    readSeqRef.current += 1;
    dragDepthRef.current = 0;
    resetImport();
    setSourceTab("upload");
    setUploadFilename(null);
    setUploadState(null);
    setPasteText("");
    setIsReadingFile(false);
    setIsDragging(false);
    setTitleOverride("");
    setVisibility("private");
    setIncludeNotes(true);
    setPolicy("skip");
    setReport(null);
    if (fileInputRef.current) {
      fileInputRef.current.value = "";
    }
  }, [open, resetImport]);

  const pasteResult = useMemo<DeckImportParseResult | null>(() => {
    if (pasteText.trim().length === 0) {
      return null;
    }
    return parseDeckImportJson(pasteText);
  }, [pasteText]);

  const activeParseResult: UploadParseState | null =
    sourceTab === "upload" ? uploadState : pasteResult;
  const parsedPayload = activeParseResult?.ok ? activeParseResult.payload : null;
  const parsedSummary = activeParseResult?.ok ? activeParseResult.summary : null;
  const parseErrorCode: ClientParseError | null =
    activeParseResult && !activeParseResult.ok ? activeParseResult.errorCode : null;

  const isBusy = isReadingFile || importMutation.isPending;

  const sourceTabOptions = useMemo<readonly SegmentedControlOption<ImportSourceTab>[]>(
    () => [
      { value: "upload", label: t("collections:import_dialog.tab_upload"), icon: "upload" },
      { value: "paste", label: t("collections:import_dialog.tab_paste"), icon: "code" },
    ],
    [t],
  );

  const visibilityOptions = useMemo<readonly SegmentedControlOption<CollectionVisibility>[]>(
    () => [
      { value: "private", label: t("collections:visibility.private") },
      { value: "published", label: t("collections:visibility.published") },
    ],
    [t],
  );

  const policyOptions = useMemo<readonly SegmentedControlOption<UnresolvedEntryPolicy>[]>(
    () => [
      { value: "skip", label: t("collections:import_dialog.policy_skip") },
      { value: "fail", label: t("collections:import_dialog.policy_fail") },
    ],
    [t],
  );

  const handleFileSelected = async (file: File) => {
    const seq = ++readSeqRef.current;
    resetImport();
    setUploadFilename(file.name);

    if (file.size > MAX_DECK_IMPORT_BYTES) {
      setIsReadingFile(false);
      setUploadState({ ok: false, errorCode: "too_large" });
      return;
    }

    setIsReadingFile(true);
    setUploadState(null);

    try {
      const rawText = await readFileAsText(file);
      if (seq !== readSeqRef.current) {
        return;
      }
      setUploadState(parseDeckImportJson(rawText));
    } catch {
      if (seq !== readSeqRef.current) {
        return;
      }
      setUploadState({ ok: false, errorCode: "read_failed" });
    } finally {
      if (seq === readSeqRef.current) {
        setIsReadingFile(false);
      }
    }
  };

  const handleFileInputChange = (event: ChangeEvent<HTMLInputElement>) => {
    const file = event.currentTarget.files?.[0];
    event.currentTarget.value = "";
    if (file && !isBusy) {
      void handleFileSelected(file);
    }
  };

  const handleDragEnter = (event: DragEvent<HTMLDivElement>) => {
    event.preventDefault();
    if (isBusy) {
      return;
    }
    dragDepthRef.current += 1;
    setIsDragging(true);
  };

  const handleDragOver = (event: DragEvent<HTMLDivElement>) => {
    event.preventDefault();
  };

  const handleDragLeave = (event: DragEvent<HTMLDivElement>) => {
    event.preventDefault();
    dragDepthRef.current = Math.max(0, dragDepthRef.current - 1);
    if (dragDepthRef.current === 0) {
      setIsDragging(false);
    }
  };

  const handleDrop = (event: DragEvent<HTMLDivElement>) => {
    event.preventDefault();
    dragDepthRef.current = 0;
    setIsDragging(false);
    if (isBusy) {
      return;
    }
    const file = event.dataTransfer?.files?.[0];
    if (file) {
      void handleFileSelected(file);
    }
  };

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (!parsedPayload || isBusy) {
      return;
    }

    const trimmedTitle = titleOverride.trim();
    const body: ImportCollectionInput = {
      payload: parsedPayload,
      unresolvedEntryPolicy: policy,
      includeNotes,
      ...(parentId ? { parentId } : {}),
      ...(trimmedTitle ? { titleOverride: trimmedTitle } : {}),
      ...(allowPublish ? { visibility } : {}),
    };

    try {
      const result = await importMutation.mutateAsync(body);
      const hasReportDetails =
        result.unresolvedItems.length > 0 ||
        result.warnings.length > 0 ||
        result.skippedDuplicateCount > 0;

      if (!hasReportDetails) {
        onClose();
        toast.show(
          t("collections:actions.imported_toast", { title: result.collection.title }),
          "success",
        );
        void navigate(`/decks/${encodeURIComponent(result.collection.id)}`);
        return;
      }

      setReport(result);
    } catch {
      // Handled reactively via importMutation.error + ApiErrorBanner while preserving inputs.
    }
  };

  const handleOpenImportedDeck = () => {
    if (!report) {
      return;
    }
    const destination = `/decks/${encodeURIComponent(report.collection.id)}`;
    onClose();
    void navigate(destination);
  };

  const dialogTitle =
    parentId && parentTitle
      ? t("collections:import_dialog.title_subdeck", { parentTitle })
      : t("collections:import_dialog.title");

  const dialogDescription = report
    ? undefined
    : parentId && parentTitle
      ? t("collections:import_dialog.subtitle_subdeck", { parentTitle })
      : t("collections:import_dialog.subtitle");

  const dropzoneClasses = [
    "deck-import-dropzone",
    isDragging ? "deck-import-dropzone--dragging" : undefined,
    uploadFilename && parsedSummary ? "deck-import-dropzone--loaded" : undefined,
    isBusy ? "deck-import-dropzone--disabled" : undefined,
  ]
    .filter(Boolean)
    .join(" ");

  const highlightedFields = allowPublish
    ? ["titleOverride", "visibility", "unresolvedEntryPolicy"]
    : ["titleOverride", "unresolvedEntryPolicy"];

  return (
    <ModalDialog
      open={open}
      onClose={onClose}
      busy={isBusy}
      size="md"
      mobilePresentation="sheet"
      title={dialogTitle}
      description={dialogDescription}
    >
      {open &&
        (report ? (
          <>
            <ModalDialog.Body className="collection-dialog-form">
              <AlertBanner
                tone="success"
                title={t("collections:import_dialog.report.heading_with_issues")}
              >
                {report.collection.title}
              </AlertBanner>

              <div className="deck-import-report-metrics">
                <span className="chip collection-tabular-meta">
                  {t("collections:import_dialog.report.decks_created", {
                    count: report.deckCount,
                  })}
                </span>
                <span className="chip collection-tabular-meta">
                  {t("collections:import_dialog.report.items_imported", {
                    count: report.importedItemCount,
                  })}
                </span>
                {report.skippedDuplicateCount > 0 && (
                  <span className="badge collection-tabular-meta">
                    {t("collections:import_dialog.report.duplicates_skipped", {
                      count: report.skippedDuplicateCount,
                    })}
                  </span>
                )}
              </div>

              {report.unresolvedItems.length > 0 && (
                <section className="deck-import-report-section">
                  <h3 className="deck-import-report-heading">
                    {t("collections:import_dialog.report.unresolved_heading", {
                      count: report.unresolvedItems.length,
                    })}
                  </h3>
                  <ul className="deck-import-issue-list">
                    {withUniqueKeys(
                      report.unresolvedItems,
                      (item) => `${item.deckPath}|${item.kind}|${item.key}|${item.reason}`,
                    ).map(({ key, item }) => (
                      <li key={key} className="deck-import-issue-row">
                        <div className="deck-import-issue-top">
                          <span className="badge">{item.kind}</span>
                          <span className="deck-import-issue-label">{item.label || item.key}</span>
                          {item.key && item.label && item.key !== item.label && (
                            <code className="deck-import-issue-key">{item.key}</code>
                          )}
                        </div>
                        <div className="deck-import-issue-meta">
                          <span className="deck-import-issue-path">{item.deckPath}</span>
                          <span className="deck-import-issue-reason">
                            {t(
                              `collections:import_dialog.report.unresolved_reasons.${item.reason}`,
                            )}
                          </span>
                        </div>
                      </li>
                    ))}
                  </ul>
                </section>
              )}

              {report.warnings.length > 0 && (
                <section className="deck-import-report-section">
                  <h3 className="deck-import-report-heading">
                    {t("collections:import_dialog.report.warnings_heading", {
                      count: report.warnings.length,
                    })}
                  </h3>
                  <ul className="deck-import-warning-list">
                    {withUniqueKeys(
                      report.warnings,
                      (warning) => `${warning.code}|${warning.deckPath}|${warning.detail}`,
                    ).map(({ key, item: warning }) => (
                      <li key={key} className="deck-import-warning-row">
                        {t(`collections:import_dialog.report.warnings.${warning.code}`, {
                          deckPath: warning.deckPath,
                          detail: warning.detail,
                        })}
                      </li>
                    ))}
                  </ul>
                </section>
              )}
            </ModalDialog.Body>

            <ModalDialog.Footer>
              <Button variant="secondary" onClick={onClose}>
                {t("collections:import_dialog.close")}
              </Button>
              <Button variant="primary" onClick={handleOpenImportedDeck}>
                {t("collections:import_dialog.open_deck")}
              </Button>
            </ModalDialog.Footer>
          </>
        ) : (
          <form onSubmit={(event) => void handleSubmit(event)}>
            <ModalDialog.Body className="collection-dialog-form">
              <SegmentedControl
                mode="toggle"
                ariaLabel={t("collections:import_dialog.source_tabs_label")}
                value={sourceTab}
                options={sourceTabOptions}
                disabled={isBusy}
                onChange={(nextTab) => {
                  resetImport();
                  setSourceTab(nextTab);
                }}
              />

              {sourceTab === "upload" ? (
                <div className="deck-import-source-block">
                  <section
                    className={dropzoneClasses}
                    aria-label={t("collections:import_dialog.tab_upload")}
                    onDragEnter={handleDragEnter}
                    onDragOver={handleDragOver}
                    onDragLeave={handleDragLeave}
                    onDrop={handleDrop}
                  >
                    <input
                      ref={fileInputRef}
                      id={fileInputId}
                      type="file"
                      accept=".json,application/json"
                      className="visually-hidden"
                      aria-label={t("collections:import_dialog.dropzone_browse")}
                      disabled={isBusy}
                      onChange={handleFileInputChange}
                    />
                    <Icon name="upload" className="icon-md deck-import-dropzone-icon" />
                    <p className="deck-import-dropzone-prompt">
                      {uploadFilename
                        ? t("collections:import_dialog.selected_file_label", {
                            filename: uploadFilename,
                          })
                        : t("collections:import_dialog.dropzone_prompt")}
                    </p>
                    <Button
                      variant="secondary"
                      disabled={isBusy}
                      onClick={() => fileInputRef.current?.click()}
                    >
                      {uploadFilename
                        ? t("collections:import_dialog.dropzone_replace")
                        : t("collections:import_dialog.dropzone_browse")}
                    </Button>
                    <p className="field-hint">{t("collections:import_dialog.file_limit_hint")}</p>
                  </section>
                </div>
              ) : (
                <FormField disabled={isBusy} invalid={Boolean(parseErrorCode)}>
                  <FormField.Label>{t("collections:import_dialog.paste_label")}</FormField.Label>
                  <FormField.Textarea
                    className="deck-import-textarea"
                    rows={6}
                    placeholder={t("collections:import_dialog.paste_placeholder")}
                    value={pasteText}
                    onChange={(event) => {
                      resetImport();
                      setPasteText(event.target.value);
                    }}
                  />
                </FormField>
              )}

              {isReadingFile && (
                <div className="deck-import-status" role="status" aria-live="polite">
                  <span className="deck-import-spinner" aria-hidden="true" />
                  <span>{t("collections:import_dialog.progress.reading")}</span>
                </div>
              )}

              {parseErrorCode && (
                <AlertBanner tone="error">
                  {t(`collections:import_dialog.parse_errors.${parseErrorCode}`)}
                </AlertBanner>
              )}

              {parsedSummary && (
                <Surface
                  variant="well"
                  tone="recessed"
                  padding="sm"
                  radius="squircle-sm"
                  className="deck-import-summary"
                >
                  <p className="deck-import-summary-title">
                    {t("collections:import_dialog.summary_title", {
                      title: parsedSummary.title,
                    })}
                  </p>
                  <p className="deck-import-summary-meta collection-tabular-meta">
                    {t("collections:import_dialog.summary_counts", {
                      decks: t("collections:import_dialog.summary_decks", {
                        count: parsedSummary.deckCount,
                      }),
                      items: t("collections:import_dialog.summary_items", {
                        count: parsedSummary.itemCount,
                      }),
                    })}
                  </p>
                </Surface>
              )}

              <Divider variant="inset" spacing="none" />

              <FormField
                disabled={isBusy}
                error={fieldError(importMutation.error, "titleOverride")}
              >
                <FormField.Label>
                  {t("collections:import_dialog.title_override_label")}
                </FormField.Label>
                <FormField.Input
                  type="text"
                  maxLength={COLLECTION_LIMITS.maxTitle}
                  placeholder={
                    parsedSummary
                      ? t("collections:import_dialog.title_override_placeholder", {
                          title: parsedSummary.title,
                        })
                      : t("collections:import_dialog.title_override_placeholder_empty")
                  }
                  value={titleOverride}
                  onChange={(event) => setTitleOverride(event.target.value)}
                />
                <FormField.Error />
              </FormField>

              {allowPublish && (
                <div className="deck-import-option-stack">
                  <SegmentedFieldGroup
                    label={t("collections:form.visibility_label")}
                    value={visibility}
                    options={visibilityOptions}
                    error={fieldError(importMutation.error, "visibility")}
                    disabled={isBusy}
                    onChange={setVisibility}
                  />
                  <p className="field-hint">{t("collections:import_dialog.visibility_hint")}</p>
                </div>
              )}

              <label className="check-row">
                <input
                  type="checkbox"
                  checked={includeNotes}
                  disabled={isBusy}
                  onChange={(event) => setIncludeNotes(event.target.checked)}
                />
                <span>{t("collections:import_dialog.include_notes_label")}</span>
              </label>

              <div className="deck-import-policy-group">
                <SegmentedFieldGroup
                  label={t("collections:import_dialog.policy_label")}
                  value={policy}
                  options={policyOptions}
                  error={fieldError(importMutation.error, "unresolvedEntryPolicy")}
                  disabled={isBusy}
                  onChange={(nextPolicy) => {
                    resetImport();
                    setPolicy(nextPolicy);
                  }}
                />
              </div>

              {importMutation.isPending && (
                <div className="deck-import-status" role="status" aria-live="polite">
                  <span className="deck-import-spinner" aria-hidden="true" />
                  <span>{t("collections:import_dialog.progress.importing")}</span>
                </div>
              )}

              {importMutation.isError && (
                <ApiErrorBanner
                  error={importMutation.error}
                  namespace="collections"
                  highlightedFields={highlightedFields}
                />
              )}
            </ModalDialog.Body>

            <ModalDialog.Footer>
              <Button variant="ghost" disabled={isBusy} onClick={onClose}>
                {t("collections:actions.cancel")}
              </Button>
              <Button
                type="submit"
                variant="primary"
                disabled={isBusy || !parsedPayload}
                aria-busy={importMutation.isPending || undefined}
              >
                {t("collections:import_dialog.submit")}
              </Button>
            </ModalDialog.Footer>
          </form>
        ))}
    </ModalDialog>
  );
}
