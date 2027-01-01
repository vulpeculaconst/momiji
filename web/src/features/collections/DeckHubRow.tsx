import "./collections.css";
import type { CollectionSummaryDTO } from "@momiji/core/api";
import { type RichDoc, richDocExcerpt } from "@momiji/core/richtext";
import { useToggleCollectionSubscription } from "@momiji/react/collections";
import { useUpsertSRSEnrollmentMutation } from "@momiji/react/srs";
import { useEffect, useRef } from "react";
import { useTranslation } from "react-i18next";
import { Link, useNavigate } from "react-router";
import { Button, FormattedTime, Icon, UserIdentity, useToast } from "../../ui";
import { DeckOverflowMenu } from "./DeckOverflowMenu";
import { useDeckExportAction } from "./useDeckExportAction";

export type DeckHubEnrollmentState = "loading" | "error" | "unenrolled" | "active" | "paused";

export interface DeckHubRowProps {
  collection: CollectionSummaryDTO;
  enrollmentState: DeckHubEnrollmentState;
  linkRef?: (el: HTMLAnchorElement | null) => void;
  onPractice: (collection: CollectionSummaryDTO) => void;
  onShare: (collection: CollectionSummaryDTO) => void;
  onClone: (collection: CollectionSummaryDTO) => void;
  onImportSubdeck: (collection: CollectionSummaryDTO) => void;
  onUnenroll: (collection: CollectionSummaryDTO) => void;
  onDelete: (collection: CollectionSummaryDTO) => void;
}

/**
 * Single row on `/decks` pairing the deck link + metadata with an atomic 2-control trailing rail:
 * one contextual `.btn-secondary` action (`Enroll` | `Practice` | `Edit`) plus the `⋮` overflow menu.
 * Owns per-row mutations so pending/error state never disables sibling rows.
 */
export function DeckHubRow({
  collection,
  enrollmentState,
  linkRef,
  onPractice,
  onShare,
  onClone,
  onImportSubdeck,
  onUnenroll,
  onDelete,
}: DeckHubRowProps) {
  const { t } = useTranslation(["collections", "study", "srs"]);
  const navigate = useNavigate();
  const toast = useToast();

  const enrollMutation = useUpsertSRSEnrollmentMutation();
  const subscribeMutation = useToggleCollectionSubscription();
  const exportAction = useDeckExportAction();

  const primaryActionRef = useRef<HTMLButtonElement | null>(null);
  const restoreFocusAfterEnrollRef = useRef(false);

  // Restore focus to the swapped Practice button once enrollment settles as active,
  // unless the user intentionally moved focus elsewhere while the request was in flight.
  useEffect(() => {
    if (
      restoreFocusAfterEnrollRef.current &&
      (enrollmentState === "active" || enrollmentState === "paused" || enrollmentState === "error")
    ) {
      restoreFocusAfterEnrollRef.current = false;
      if (enrollmentState !== "error") {
        const active = document.activeElement;
        if (
          !active ||
          active === document.body ||
          active === document.documentElement ||
          active === primaryActionRef.current
        ) {
          primaryActionRef.current?.focus({ preventScroll: true });
        }
      }
    }
  }, [enrollmentState]);

  // CollectionSummaryDTO.itemCount is already the recursive subtree total.
  const canStudy = collection.itemCount > 0;
  const editPath = `/decks/${encodeURIComponent(collection.id)}/edit`;
  const descriptionExcerpt = richDocExcerpt(collection.description as RichDoc | null, 180);

  const handleEnroll = async () => {
    if (enrollMutation.isPending) {
      return;
    }
    restoreFocusAfterEnrollRef.current = document.activeElement === primaryActionRef.current;
    try {
      await enrollMutation.mutateAsync({
        collectionId: collection.id,
        body: { status: "active" },
      });
      toast.show(t("srs:deck.enrolled_toast", { title: collection.title }), "success", {
        action: {
          label: t("srs:deck.go_to_study"),
          onClick: () => void navigate("/"),
        },
      });
    } catch {
      restoreFocusAfterEnrollRef.current = false;
      toast.show(t("srs:deck.enroll_failed_toast"), "error");
    }
  };

  const handleToggleSubscribe = async () => {
    if (subscribeMutation.isPending) {
      return;
    }
    const nextSubscribed = !collection.isSubscribed;
    try {
      await subscribeMutation.mutateAsync({
        collectionId: collection.id,
        subscribe: nextSubscribed,
      });
      toast.show(
        nextSubscribed
          ? t("collections:actions.subscribed_toast", { title: collection.title })
          : t("collections:actions.unsubscribed_toast", { title: collection.title }),
        "success",
      );
    } catch {
      toast.show(t("collections:actions.subscribe_failed_toast"), "error");
    }
  };

  const inlineControl = canStudy ? (
    enrollmentState === "loading" ? (
      <span className="collection-card-action-placeholder" aria-hidden="true" />
    ) : enrollmentState === "unenrolled" ? (
      <Button
        ref={primaryActionRef}
        variant="secondary"
        leadingIcon="plus"
        className="collection-card-primary-action"
        disabled={enrollMutation.isPending}
        aria-busy={enrollMutation.isPending || undefined}
        aria-label={t("srs:deck.enroll_aria", { title: collection.title })}
        onClick={() => void handleEnroll()}
      >
        {enrollMutation.isPending ? t("srs:deck.enrolling") : t("srs:deck.enroll")}
      </Button>
    ) : (
      <Button
        ref={primaryActionRef}
        variant="secondary"
        leadingIcon="play"
        className="collection-card-primary-action"
        aria-label={t("study:actions.practice_aria", { title: collection.title })}
        onClick={() => onPractice(collection)}
      >
        {t("study:actions.practice")}
      </Button>
    )
  ) : collection.permissions.canEdit ? (
    <Button
      as={Link}
      to={editPath}
      variant="secondary"
      leadingIcon="pencil"
      className="collection-card-primary-action"
      aria-label={t("collections:actions.edit_aria", { title: collection.title })}
    >
      {t("collections:actions.edit")}
    </Button>
  ) : null;

  return (
    <li className="collection-card-row">
      <Link
        ref={linkRef}
        className="collection-card-link"
        to={`/decks/${encodeURIComponent(collection.id)}`}
      >
        <div className="collection-card-top">
          <span className="collection-card-title">{collection.title}</span>
          <span className="collection-card-badges">
            <span className="badge">{t(`collections:visibility.${collection.visibility}`)}</span>
            {enrollmentState === "active" && (
              <span className="badge badge-success">{t("srs:deck.enrolled_badge")}</span>
            )}
            {enrollmentState === "paused" && <span className="badge">{t("srs:home.paused")}</span>}
            {collection.isSubscribed && (
              <span className="chip">
                <Icon name="bookmark-shiori" className="icon-sm" />
                <span>{t("collections:actions.subscribed")}</span>
              </span>
            )}
          </span>
        </div>

        {descriptionExcerpt && <p className="collection-card-desc prose">{descriptionExcerpt}</p>}

        <div className="collection-card-meta">
          <UserIdentity
            displayName={collection.owner.displayName}
            username={collection.owner.username}
            size="xs"
          />

          <span className="collection-tabular-meta">
            {collection.childCount > 0
              ? `${t("collections:counts.decks", { count: collection.childCount })} · ${t("collections:counts.items", { count: collection.itemCount })}`
              : t("collections:counts.items", { count: collection.itemCount })}
          </span>

          <FormattedTime
            value={collection.updatedAt}
            mode="auto"
            className="collection-tabular-meta"
          />
        </div>
      </Link>

      <div className="collection-card-actions">
        {inlineControl}
        <DeckOverflowMenu
          triggerVariant="row"
          ariaLabel={t("collections:actions.more_actions_for", { title: collection.title })}
          onPractice={
            canStudy && enrollmentState === "unenrolled" ? () => onPractice(collection) : undefined
          }
          editTo={collection.permissions.canEdit && canStudy ? editPath : undefined}
          onShare={collection.permissions.canManageMembers ? () => onShare(collection) : undefined}
          onToggleSubscribe={
            collection.permissions.canSubscribe ? () => void handleToggleSubscribe() : undefined
          }
          isSubscribed={collection.isSubscribed}
          isSubscribing={subscribeMutation.isPending}
          onClone={collection.permissions.canClone ? () => onClone(collection) : undefined}
          onExport={
            collection.permissions.canClone
              ? () => void exportAction.exportDeck({ id: collection.id, title: collection.title })
              : undefined
          }
          isExporting={exportAction.isPending}
          // /decks only lists root collections (depth === 0), so nested import is always within maxDepth.
          onImportSubdeck={
            collection.permissions.canEdit ? () => onImportSubdeck(collection) : undefined
          }
          onUnenroll={
            enrollmentState === "active" || enrollmentState === "paused"
              ? () => onUnenroll(collection)
              : undefined
          }
          onDelete={collection.permissions.canDelete ? () => onDelete(collection) : undefined}
        />
      </div>
    </li>
  );
}
