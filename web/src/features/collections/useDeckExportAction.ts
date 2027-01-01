import { buildDeckExportFilename } from "@momiji/core/collections";
import { useExportCollection } from "@momiji/react/collections";
import { useRef } from "react";
import { useTranslation } from "react-i18next";
import { apiClient } from "../../lib/api";
import { downloadJsonFile } from "../../lib/downloadJson";
import { useToast } from "../../ui";

export interface ExportableDeckTarget {
  id: string;
  title: string;
}

/** Wraps `useExportCollection` with JSON file download and success/error toast feedback. */
export function useDeckExportAction() {
  const { t } = useTranslation("collections");
  const toast = useToast();
  const exportMutation = useExportCollection(apiClient);
  const inFlightRef = useRef(false);

  const exportDeck = async (target: ExportableDeckTarget) => {
    if (inFlightRef.current || exportMutation.isPending) {
      return;
    }
    inFlightRef.current = true;
    try {
      const exported = await exportMutation.mutateAsync({ collectionId: target.id });
      downloadJsonFile(buildDeckExportFilename(target.title), exported);
      toast.show(t("actions.exported_toast", { title: target.title }), "success");
    } catch {
      toast.show(t("actions.export_failed_toast"), "error");
    } finally {
      inFlightRef.current = false;
    }
  };

  return {
    exportDeck,
    isPending: exportMutation.isPending,
  };
}
