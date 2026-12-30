import { afterEach, describe, expect, it, vi } from "vitest";
import { downloadJsonFile } from "./downloadJson";

describe("downloadJsonFile", () => {
  afterEach(() => {
    vi.useRealTimers();
    vi.restoreAllMocks();
  });

  it("downloads pretty-printed JSON via Blob URL without inline styles and revokes the URL", async () => {
    vi.useFakeTimers();

    const capturedBlobs: Blob[] = [];
    const createObjectURL = vi.spyOn(URL, "createObjectURL").mockImplementation((blob) => {
      capturedBlobs.push(blob as Blob);
      return "blob:https://example.test/deck-123";
    });
    const revokeObjectURL = vi.spyOn(URL, "revokeObjectURL").mockImplementation(() => {});

    let clickedHref = "";
    let clickedDownload = "";
    let hadStyleAttr = true;
    const clickSpy = vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(function (
      this: HTMLAnchorElement,
    ) {
      clickedHref = this.href;
      clickedDownload = this.download;
      hadStyleAttr = this.hasAttribute("style");
    });

    downloadJsonFile("JLPT-N5.momiji-deck.json", { format: "momiji.deck.v1", count: 1 });

    expect(createObjectURL).toHaveBeenCalledTimes(1);
    expect(clickSpy).toHaveBeenCalledTimes(1);
    expect(clickedHref).toBe("blob:https://example.test/deck-123");
    expect(clickedDownload).toBe("JLPT-N5.momiji-deck.json");
    expect(hadStyleAttr).toBe(false);
    expect(document.body.querySelector('a[download="JLPT-N5.momiji-deck.json"]')).toBeNull();

    expect(revokeObjectURL).not.toHaveBeenCalled();
    vi.runAllTimers();
    expect(revokeObjectURL).toHaveBeenCalledWith("blob:https://example.test/deck-123");

    vi.useRealTimers();
    const capturedBlob = capturedBlobs[0];
    expect(capturedBlob).toBeDefined();
    expect(capturedBlob?.type).toBe("application/json");
    const serialized = await new Promise<string>((resolve, reject) => {
      const reader = new FileReader();
      reader.onload = () => resolve(String(reader.result ?? ""));
      reader.onerror = () => reject(reader.error);
      reader.readAsText(capturedBlob as Blob);
    });
    expect(serialized).toBe('{\n  "format": "momiji.deck.v1",\n  "count": 1\n}\n');
  });
});
