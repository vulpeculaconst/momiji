/**
 * Triggers a browser download of pretty-printed JSON using a transient Blob object URL.
 * Uses zero inline styles to remain strictly compatible with Momiji's static CSP.
 */
export function downloadJsonFile(filename: string, data: unknown): void {
  const payload = `${JSON.stringify(data, null, 2)}\n`;
  const blob = new Blob([payload], { type: "application/json" });
  const url = URL.createObjectURL(blob);

  const anchor = document.createElement("a");
  anchor.href = url;
  anchor.download = filename;
  anchor.rel = "noopener";
  anchor.hidden = true;

  document.body.append(anchor);
  try {
    anchor.click();
  } finally {
    anchor.remove();
    window.setTimeout(() => {
      URL.revokeObjectURL(url);
    }, 0);
  }
}
