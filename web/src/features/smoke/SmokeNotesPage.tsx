import "./SmokeNotesPage.css";
import { useId, useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Trans, useTranslation } from "react-i18next";
import { ApiError } from "@momiji/core/api";
import {
  resolveApiErrorTranslation,
  resolveValidationIssueTranslation,
} from "@momiji/core/i18n";
import { apiClient } from "../../lib/api";
import { Icon, useToast } from "../../ui";

const NOTES_QUERY_KEY = ["smoke", "notes"] as const;

export function SmokeNotesPage() {
  const { t, i18n } = useTranslation(["smoke", "common"]);
  const toast = useToast();
  const qc = useQueryClient();

  const [body, setBody] = useState("");
  const [bodyError, setBodyError] = useState<string | null>(null);

  const inputId = useId();
  const hintId = useId();
  const errorId = useId();

  const translateApiError = (err: unknown): string => {
    const lookup = resolveApiErrorTranslation(err, "smoke");
    return t(lookup.keys, lookup.params);
  };

  const notesQuery = useQuery({
    queryKey: NOTES_QUERY_KEY,
    queryFn: () => apiClient.smoke.listNotes(),
  });

  const createMutation = useMutation({
    mutationFn: (text: string) => apiClient.smoke.createNote({ body: text }),
    onSuccess: async () => {
      setBody("");
      setBodyError(null);
      await qc.invalidateQueries({ queryKey: NOTES_QUERY_KEY });
      toast.show(t("smoke:notes.toast_saved"), "success");
    },
    onError: (err) => {
      if (err instanceof ApiError && err.isValidationError) {
        const issue = err.issueFor("body");
        if (issue) {
          const lookup = resolveValidationIssueTranslation(issue, "smoke");
          setBodyError(t(lookup.keys, lookup.params));
          return;
        }
      }
      toast.show(translateApiError(err), "error");
    },
  });

  const deleteMutation = useMutation({
    mutationFn: (noteId: number) => apiClient.smoke.deleteNote(noteId),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: NOTES_QUERY_KEY });
      toast.show(t("smoke:notes.toast_removed"), "info");
    },
    onError: (err) => {
      toast.show(translateApiError(err), "error");
    },
  });

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (createMutation.isPending) {
      return;
    }
    setBodyError(null);
    createMutation.mutate(body);
  };

  const notes = notesQuery.data?.items ?? [];
  const total = notesQuery.data?.total ?? 0;

  const formatTimestamp = (iso: string): string => {
    const parsed = new Date(iso);
    if (Number.isNaN(parsed.getTime())) {
      return iso;
    }
    return new Intl.DateTimeFormat(i18n.resolvedLanguage || "en", {
      dateStyle: "medium",
      timeStyle: "short",
    }).format(parsed);
  };

  const describedBy = bodyError ? `${hintId} ${errorId}` : hintId;

  return (
    <>
      <section className="page-hero">
        <p className="eyebrow">
          <Icon name="leaf" className="icon-sm" />
          {t("smoke:hero.eyebrow")}
        </p>
        <h1>
          <Trans
            i18nKey="smoke:hero.title"
            components={{
              kanji: (
                <span className="heading-ja" lang="ja">
                  紅葉
                </span>
              ),
            }}
          />
        </h1>
        <p className="hero-lead">{t("smoke:hero.lead")}</p>
      </section>

      <ul className="status-grid">
        <li className="status-card">
          <div className="status-card-header">
            <Icon name="check" className="status-icon icon-md" />
            <h2>{t("smoke:cards.http.title")}</h2>
          </div>
          <p className="status-card-body">
            <Trans
              i18nKey="smoke:cards.http.body"
              components={{
                net_http: <code>net/http</code>,
                openapi: <code>api/openapi.yaml</code>,
              }}
            />
          </p>
        </li>
        <li className="status-card">
          <div className="status-card-header">
            <Icon name="db" className="status-icon icon-md" />
            <h2>{t("smoke:cards.db.title")}</h2>
          </div>
          <p className="status-card-body">
            <Trans
              i18nKey="smoke:cards.db.body"
              components={{
                goose: <code>goose</code>,
              }}
            />
          </p>
        </li>
        <li className="status-card">
          <div className="status-card-header">
            <Icon name="layers" className="status-icon icon-md" />
            <h2>{t("smoke:cards.core.title")}</h2>
          </div>
          <p className="status-card-body">
            <Trans
              i18nKey="smoke:cards.core.body"
              components={{
                core_pkg: <code>@momiji/core</code>,
                openapi_fetch: <code>openapi-fetch</code>,
                i18next: <code>i18next</code>,
              }}
            />
          </p>
        </li>
        <li className="status-card">
          <div className="status-card-header">
            <Icon name="leaf" className="status-icon icon-md" />
            <h2>{t("smoke:cards.web.title")}</h2>
          </div>
          <p className="status-card-body">
            <Trans
              i18nKey="smoke:cards.web.body"
              components={{
                light_dark: <code>light-dark()</code>,
              }}
            />
          </p>
        </li>
      </ul>

      <figure className="architecture-figure">
        <Icon name="architecture-loop" className="architecture-diagram" />
        <figcaption className="architecture-caption">
          <Trans
            i18nKey="smoke:architecture.caption"
            components={{
              openapi: <code>api/openapi.yaml</code>,
              core_pkg: <code>@momiji/core</code>,
            }}
          />
        </figcaption>
      </figure>

      <section id="smoke-notes-section" className="surface-card smoke-section">
        <div className="smoke-section-header">
          <h2>{t("smoke:notes.heading")}</h2>
          <div className="smoke-section-meta">
            <span className="chip">
              <Trans
                i18nKey="smoke:notes.removable_badge"
                components={{
                  slice: <code>internal/smoke</code>,
                }}
              />
            </span>
            <span className="badge" aria-live="polite">
              {t("smoke:notes.saved_count", { count: total })}
            </span>
          </div>
        </div>

        <form className="note-form" onSubmit={handleSubmit} noValidate>
          <div className="field">
            <label className="field-label" htmlFor={inputId}>
              {t("smoke:notes.field_label")}
            </label>
            <p className="field-hint" id={hintId}>
              {t("smoke:notes.field_hint")}
            </p>
            <div className="input-row">
              <input
                id={inputId}
                name="body"
                type="text"
                className="text-input"
                value={body}
                placeholder={t("smoke:notes.placeholder")}
                aria-describedby={describedBy}
                aria-invalid={bodyError ? "true" : undefined}
                onChange={(event) => {
                  setBody(event.target.value);
                  if (bodyError) {
                    setBodyError(null);
                  }
                }}
              />
              <div className="form-actions">
                <button
                  type="submit"
                  className="btn btn-primary"
                  disabled={createMutation.isPending}
                >
                  {createMutation.isPending ? t("smoke:notes.saving") : t("smoke:notes.submit")}
                </button>
              </div>
            </div>
            {bodyError && (
              <div id={errorId} className="field-error" role="alert">
                <Icon name="alert" className="icon-sm" />
                <span>{bodyError}</span>
              </div>
            )}
          </div>
        </form>

        {notesQuery.isPending ? (
          <p className="loading-indicator">{t("smoke:notes.loading")}</p>
        ) : notesQuery.isError ? (
          <div className="field-error" role="alert">
            <Icon name="alert" className="icon-sm" />
            <span>{translateApiError(notesQuery.error)}</span>
          </div>
        ) : notes.length === 0 ? (
          <p className="empty-state">{t("smoke:notes.empty")}</p>
        ) : (
          <ul className="notes-list">
            {notes.map((note) => (
              <li key={note.id} className="note-item">
                <div className="note-content">
                  <span className="note-body">{note.body}</span>
                  <time className="note-time" dateTime={note.createdAt}>
                    {formatTimestamp(note.createdAt)}
                  </time>
                </div>
                <button
                  type="button"
                  className="btn btn-danger-ghost"
                  aria-label={t("smoke:notes.delete_aria", { body: note.body })}
                  disabled={
                    deleteMutation.isPending && deleteMutation.variables === note.id
                  }
                  onClick={() => deleteMutation.mutate(note.id)}
                >
                  <Icon name="trash" className="icon-sm" />
                  <span>{t("smoke:notes.delete")}</span>
                </button>
              </li>
            ))}
          </ul>
        )}
      </section>
    </>
  );
}
