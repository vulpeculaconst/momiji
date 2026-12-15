import { useEffect } from "react";

/** Synchronizes `document.title` when running in a DOM environment. */
export function useDocumentTitle(title: string): void {
  useEffect(() => {
    if (typeof document !== "undefined") {
      document.title = title;
    }
  }, [title]);
}
