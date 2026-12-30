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
import type { EntityKind } from "@momiji/core/lexicon";
import { useApiFieldError } from "@momiji/react";
import { useImportCollection } from "@momiji/react/collections";
import {
  type ChangeEvent,
  type DragEvent,
  type FormEvent,
  useEffect,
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
  EntityStamp,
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
type DragKind = "file" | "text" | null;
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

function isKnownEntityKind(kind: string): kind is EntityKind {
  return kind === "radical" || kind === "kanji" || kind === "vocab";
}

function getTransferTypes(dataTransfer: DataTransfer | null): string[] {
  return dataTransfer ? Array.from(dataTransfer.types ?? []) : [];
}

function isTextInputTarget(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) {
    return false;
  }
  return Boolean(target.closest("textarea, input[type='text'], input[type='search']"));
}

function resolveDragKind(event: DragEvent<HTMLElement>, sourceTab: ImportSourceTab): DragKind {
  const types = getTransferTypes(event.dataTransfer);
  if (types.includes("Files")) {
    return "file";
  }
  if (types.includes("text/plain")) {
    if (sourceTab === "paste" && isTextInputTarget(event.target)) {
      return null;
    }
    if (isTextInputTarget(event.target)) {
      return null;
    }
    return "text";
  }
  return null;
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

  const fileInputRef = useRef<HTMLInputElement>(null);
  const reportFocusRef = useRef<HTMLDivElement>(null);
  const readSeqRef = useRef(0);
  const dragDepthRef = useRef(0);
  const wasOpenRef = useRef(false);
  const hadReportRef = useRef(false);

  const importMutation = useImportCollection(apiClient);
  const resetImport = importMutation.reset;

  const [sourceTab, setSourceTab] = useState<ImportSourceTab>("upload");
  const [uploadFilename, setUploadFilename] = useState<string | null>(null);
  const [uploadState, setUploadState] = useState<UploadParseState | null>(null);
  const [pasteText, setPasteText] = useState("");
  const [isReadingFile, setIsReadingFile] = useState(false);
  const [dragKind, setDragKind] = useState<DragKind>(null);
  const [optionsOpen, setOptionsOpen] = useState(false);
  const [titleOverride, setTitleOverride] = useState("");
  const [visibility, setVisibility] = useState<CollectionVisibility>("private");
  const [includeNotes, setIncludeNotes] = useState(true);
  const [policy, setPolicy] = useState<UnresolvedEntryPolicy>("skip");
  const [report, setReport] = useState<DeckImportResultDTO | null>(null);

  const allowPublish = !parentId && canPublishCollections(user);

  const titleOverrideError = fieldError(importMutation.error, "titleOverride");
  const visibilityError = allowPublish ? fieldError(importMutation.error, "visibility") : undefined;
  const policyError = fieldError(importMutation.error, "unresolvedEntryPolicy");
  const hasOptionFieldError = Boolean(titleOverrideError || visibilityError || policyError);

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
    setDragKind(null);
    setOptionsOpen(false);
    setTitleOverride("");
    setVisibility("private");
    setIncludeNotes(true);
    setPolicy("skip");
    setReport(null);
    if (fileInputRef.current) {
      fileInputRef.current.value = "";
    }
  }, [open, resetImport]);

  useEffect(() => {
    const hasReport = Boolean(open && report);
    if (hasReport && !hadReportRef.current) {
      reportFocusRef.current?.focus({ preventScroll: true });
    }
    hadReportRef.current = hasReport;
  }, [open, report]);

  useEffect(() => {
    if (hasOptionFieldError) {
      setOptionsOpen(true);
    }
  }, [hasOptionFieldError]);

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

  const handleFormDragEnter = (event: DragEvent<HTMLFormElement>) => {
    const kind = resolveDragKind(event, sourceTab);
    if (!kind) {
      return;
    }
    event.preventDefault();
    event.dataTransfer.dropEffect = isBusy ? "none" : "copy";
    if (isBusy) {
      return;
    }
    dragDepthRef.current += 1;
    setDragKind(kind);
  };

  const handleFormDragOver = (event: DragEvent<HTMLFormElement>) => {
    const kind = resolveDragKind(event, sourceTab);
    if (!kind) {
      return;
    }
    event.preventDefault();
    event.dataTransfer.dropEffect = isBusy ? "none" : "copy";
  };

  const handleFormDragLeave = (event: DragEvent<HTMLFormElement>) => {
    if (dragDepthRef.current === 0 && dragKind === null) {
      return;
    }
    event.preventDefault();
    dragDepthRef.current = Math.max(0, dragDepthRef.current - 1);
    if (dragDepthRef.current === 0) {
      setDragKind(null);
    }
  };

  const handleFormDrop = (event: DragEvent<HTMLFormElement>) => {
    const kind = resolveDragKind(event, sourceTab);
    if (!kind) {
      return;
    }
    event.preventDefault();
    dragDepthRef.current = 0;
    setDragKind(null);
    if (isBusy) {
      return;
    }

    if (kind === "file") {
      const file = event.dataTransfer.files?.[0];
      if (file) {
        setSourceTab("upload");
        void handleFileSelected(file);
      }
      return;
    }

    const droppedText = event.dataTransfer.getData("text/plain");
    if (droppedText.trim().length > 0) {
      resetImport();
      setPasteText(droppedText);
      setSourceTab("paste");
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

  const parseErrorMessage = parseErrorCode
    ? t(`collections:import_dialog.parse_errors.${parseErrorCode}`)
    : undefined;

  const dialogTitle =
    parentId && parentTitle
      ? t("collections:import_dialog.title_subdeck", { parentTitle })
      : t("collections:import_dialog.title");

  const dialogDescription =
    !report && parentId && parentTitle
      ? t("collections:import_dialog.subtitle_subdeck", { parentTitle })
      : undefined;

  const dragCueMessage =
    dragKind === "file"
      ? t("collections:import_dialog.drag_hint_file")
      : dragKind === "text"
        ? t("collections:import_dialog.drag_hint_text")
        : null;

  const dropzoneClasses = [
    "deck-import-dropzone",
    dragKind !== null ? "deck-import-dropzone--dragging" : undefined,
    isBusy ? "deck-import-dropzone--disabled" : undefined,
  ]
    .filter(Boolean)
    .join(" ");

  const highlightedFields = allowPublish
    ? ["titleOverride", "visibility", "unresolvedEntryPolicy"]
    : ["titleOverride", "unresolvedEntryPolicy"];

  const reportSummaryLine = useMemo(() => {
    if (!report) {
      return "";
    }
    const parts = [
      t("collections:counts.decks", { count: report.deckCount }),
      t("collections:import_dialog.report.items_imported", { count: report.importedItemCount }),
    ];
    if (report.skippedDuplicateCount > 0) {
      parts.push(
        t("collections:import_dialog.report.duplicates_skipped", {
          count: report.skippedDuplicateCount,
        }),
      );
    }
    return parts.join(" · ");
  }, [report, t]);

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
              <div ref={reportFocusRef} tabIndex={-1} className="deck-import-report-focus">
                <AlertBanner
                  tone={report.unresolvedItems.length > 0 ? "info" : "success"}
                  surface="recessed"
                  icon={report.unresolvedItems.length > 0 ? "info" : undefined}
                  title={t("collections:import_dialog.report.heading_with_issues")}
                >
                  {report.collection.title}
                </AlertBanner>
              </div>

              <p className="deck-import-report-summary collection-tabular-meta">
                {reportSummaryLine}
              </p>

              {report.unresolvedItems.length > 0 && (
                <section className="deck-import-report-section">
                  <h3 className="deck-import-report-heading">
                    {t("collections:import_dialog.report.unresolved_heading", {
                      count: report.unresolvedItems.length,
                    })}
                  </h3>
                  <Surface variant="well" tone="recessed" padding="sm" radius="squircle-sm">
                    <ul className="deck-import-issue-list">
                      {withUniqueKeys(
                        report.unresolvedItems,
                        (item) => `${item.deckPath}|${item.kind}|${item.key}|${item.reason}`,
                      ).map(({ key, item }, index) => (
                        <li key={key} className="deck-import-issue-row">
                          {index > 0 && <Divider variant="subtle" spacing="none" />}
                          <div className="deck-import-issue-body">
                            <div className="deck-import-issue-top">
                              {isKnownEntityKind(item.kind) ? (
                                <EntityStamp kind={item.kind} size="sm" />
                              ) : (
                                <span className="badge">{item.kind}</span>
                              )}
                              <span className="deck-import-issue-label">
                                {item.label || item.key}
                              </span>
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
                          </div>
                        </li>
                      ))}
                    </ul>
                  </Surface>
                </section>
              )}

              {report.warnings.length > 0 && (
                <section className="deck-import-report-section">
                  <h3 className="deck-import-report-heading">
                    {t("collections:import_dialog.report.warnings_heading", {
                      count: report.warnings.length,
                    })}
                  </h3>
                  <Surface variant="well" tone="recessed" padding="sm" radius="squircle-sm">
                    <ul className="deck-import-warning-list">
                      {withUniqueKeys(
                        report.warnings,
                        (warning) => `${warning.code}|${warning.deckPath}|${warning.detail}`,
                      ).map(({ key, item: warning }, index) => (
                        <li key={key} className="deck-import-warning-row">
                          {index > 0 && <Divider variant="subtle" spacing="none" />}
                          <p className="deck-import-warning-body">
                            {t(`collections:import_dialog.report.warnings.${warning.code}`, {
                              deckPath: warning.deckPath,
                              detail: warning.detail,
                            })}
                          </p>
                        </li>
                      ))}
                    </ul>
                  </Surface>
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
          <form
            onSubmit={(event) => void handleSubmit(event)}
            onDragEnter={handleFormDragEnter}
            onDragOver={handleFormDragOver}
            onDragLeave={handleFormDragLeave}
            onDrop={handleFormDrop}
          >
            <ModalDialog.Body className="collection-dialog-form">
              <SegmentedControl
                mode="toggle"
                ariaLabel={t("collections:import_dialog.source_tabs_label")}
                value={sourceTab}
                options={sourceTabOptions}
                disabled={isBusy}
                onChange={(nextTab) => {
                  dragDepthRef.current = 0;
                  setDragKind(null);
                  resetImport();
                  setSourceTab(nextTab);
                }}
              />

              {sourceTab === "upload" ? (
                <div className="deck-import-source-block">
                  <div className={dropzoneClasses}>
                    <input
                      ref={fileInputRef}
                      type="file"
                      accept=".json,application/json"
                      className="visually-hidden"
                      tabIndex={-1}
                      aria-hidden="true"
                      disabled={isBusy}
                      onChange={handleFileInputChange}
                    />
                    <p className="deck-import-dropzone-prompt">
                      {dragCueMessage
                        ? dragCueMessage
                        : uploadFilename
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
                  </div>
                </div>
              ) : (
                <div className="deck-import-source-block">
                  {dragCueMessage && (
                    <div className="deck-import-drag-cue" role="status" aria-live="polite">
                      {dragCueMessage}
                    </div>
                  )}
                  <FormField disabled={isBusy} error={parseErrorMessage}>
                    <FormField.Label>{t("collections:import_dialog.paste_label")}</FormField.Label>
                    <FormField.Textarea
                      className="deck-import-textarea"
                      rows={5}
                      spellCheck={false}
                      autoCorrect="off"
                      autoCapitalize="off"
                      placeholder={t("collections:import_dialog.paste_placeholder")}
                      value={pasteText}
                      onChange={(event) => {
                        resetImport();
                        setPasteText(event.target.value);
                      }}
                      onClear={() => {
                        resetImport();
                        setPasteText("");
                      }}
                      clearLabel={t("collections:import_dialog.clear_paste")}
                    />
                    <FormField.Error />
                  </FormField>
                </div>
              )}

              {isReadingFile && (
                <div className="deck-import-status" role="status" aria-live="polite">
                  <span className="deck-import-spinner" aria-hidden="true" />
                  <span>{t("collections:import_dialog.progress.reading")}</span>
                </div>
              )}

              {sourceTab === "upload" && parseErrorMessage && (
                <AlertBanner tone="error">{parseErrorMessage}</AlertBanner>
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

              <Surface variant="well" tone="recessed" padding="none" radius="squircle-sm">
                <details
                  className="collections-details"
                  open={optionsOpen}
                  onToggle={(event) => setOptionsOpen(event.currentTarget.open)}
                >
                  <summary className="collections-details-summary">
                    <Icon name="sliders" className="icon-sm" />
                    <span>{t("collections:import_dialog.options_heading")}</span>
                  </summary>
                  <Divider variant="inset" spacing="none" />
                  <div className="collections-details-body">
                    <FormField disabled={isBusy} error={titleOverrideError}>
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
                        onClear={() => setTitleOverride("")}
                        clearLabel={t("collections:import_dialog.clear_title_override")}
                      />
                      <FormField.Error />
                    </FormField>

                    {allowPublish && (
                      <SegmentedFieldGroup
                        label={t("collections:form.visibility_label")}
                        value={visibility}
                        options={visibilityOptions}
                        error={visibilityError}
                        disabled={isBusy}
                        onChange={setVisibility}
                      />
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

                    <SegmentedFieldGroup
                      label={t("collections:import_dialog.policy_label")}
                      value={policy}
                      options={policyOptions}
                      error={policyError}
                      disabled={isBusy}
                      onChange={(nextPolicy) => {
                        resetImport();
                        setPolicy(nextPolicy);
                      }}
                    />
                  </div>
                </details>
              </Surface>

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
