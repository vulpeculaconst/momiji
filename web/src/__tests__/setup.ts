import { ReadableStream, TransformStream, WritableStream } from "node:stream/web";
import { expect } from "vitest";
import { configureAxe } from "vitest-axe";
import * as axeMatchers from "vitest-axe/matchers";

// Vitest's vmThreads/vmForks jsdom sandbox omits Web Streams globals needed by msw v3.
if (typeof globalThis.ReadableStream === "undefined") {
  Object.defineProperty(globalThis, "ReadableStream", {
    configurable: true,
    writable: true,
    value: ReadableStream,
  });
}
if (typeof globalThis.WritableStream === "undefined") {
  Object.defineProperty(globalThis, "WritableStream", {
    configurable: true,
    writable: true,
    value: WritableStream,
  });
}
if (typeof globalThis.TransformStream === "undefined") {
  Object.defineProperty(globalThis, "TransformStream", {
    configurable: true,
    writable: true,
    value: TransformStream,
  });
}

expect.extend(axeMatchers);

// jsdom does not implement HTMLCanvasElement.prototype.getContext or compute real
// CSS layout/colors; disable color-contrast and label-content-name-mismatch (which
// invokes axe-core's _isIconLigature() canvas path and fails to incomplete in jsdom)
// so axe-core checks DOM a11y semantics without spurious jsdom not-implemented errors.
configureAxe({
  globalOptions: {
    rules: [
      { id: "color-contrast", enabled: false },
      { id: "label-content-name-mismatch", enabled: false },
    ],
  },
});

// Quiet fallback for callers checking HTMLCanvasElement.getContext in jsdom
// (configurable/writable so tests using vi.spyOn + vi.restoreAllMocks work cleanly).
if (typeof HTMLCanvasElement !== "undefined") {
  Object.defineProperty(HTMLCanvasElement.prototype, "getContext", {
    configurable: true,
    writable: true,
    value: () => null,
  });
}

// Keep Vitest css: false for speed while satisfying ProseMirror's checkCSS() white-space check.
if (typeof document !== "undefined" && document.head) {
  const pmStyle = document.createElement("style");
  pmStyle.textContent = ".ProseMirror { white-space: pre-wrap; }";
  document.head.appendChild(pmStyle);
}

// Shared ProseMirror/TipTap jsdom polyfills.
if (typeof Range !== "undefined") {
  const emptyRect = {
    x: 0,
    y: 0,
    top: 0,
    left: 0,
    right: 0,
    bottom: 0,
    width: 0,
    height: 0,
    toJSON: () => ({}),
  } as DOMRect;
  const emptyRectList = () =>
    ({
      length: 0,
      item: () => null,
      [Symbol.iterator]: function* () {},
    }) as DOMRectList;
  if (!Range.prototype.getClientRects) {
    Object.defineProperty(Range.prototype, "getClientRects", {
      configurable: true,
      writable: true,
      value: emptyRectList,
    });
  }
  if (!Range.prototype.getBoundingClientRect) {
    Object.defineProperty(Range.prototype, "getBoundingClientRect", {
      configurable: true,
      writable: true,
      value: () => emptyRect,
    });
  }
}
if (typeof Text !== "undefined" && !("getClientRects" in Text.prototype)) {
  Object.defineProperty(Text.prototype, "getClientRects", {
    configurable: true,
    writable: true,
    value: () =>
      ({
        length: 0,
        item: () => null,
        [Symbol.iterator]: function* () {},
      }) as DOMRectList,
  });
}
if (typeof Element !== "undefined" && !Element.prototype.scrollIntoView) {
  Object.defineProperty(Element.prototype, "scrollIntoView", {
    configurable: true,
    writable: true,
    value: () => {},
  });
}
if (typeof document !== "undefined" && !("elementFromPoint" in document)) {
  Object.defineProperty(document, "elementFromPoint", {
    configurable: true,
    value: () => null,
  });
}

// Bridge jsdom's AbortSignal to Node's native Request/undici AbortSignal in Vitest.
const OriginalRequest = globalThis.Request;

if (typeof OriginalRequest === "function") {
  function sanitizeRequestInit(
    input: RequestInfo | URL,
    init?: RequestInit,
  ): RequestInit | undefined {
    if (!init?.signal) {
      return init;
    }
    try {
      new OriginalRequest(input, init);
      return init;
    } catch {
      const { signal: _crossRealmSignal, ...rest } = init;
      return rest;
    }
  }

  class CompatRequest extends OriginalRequest {
    constructor(input: RequestInfo | URL, init?: RequestInit) {
      super(input, sanitizeRequestInit(input, init));
    }
  }

  Object.defineProperty(globalThis, "Request", {
    configurable: true,
    writable: true,
    value: CompatRequest,
  });
}

// jsdom does not yet register the HTML <search> landmark element in its element map,
// returning HTMLUnknownElement instead of HTMLElement and triggering React 19's unknown-tag error.
if (
  typeof Document !== "undefined" &&
  typeof HTMLElement !== "undefined" &&
  typeof document !== "undefined" &&
  Object.prototype.toString.call(document.createElement("search")) === "[object HTMLUnknownElement]"
) {
  const originalCreateElement = Document.prototype.createElement;
  Document.prototype.createElement = function createElement(
    tagName: string,
    options?: ElementCreationOptions,
  ) {
    const element = originalCreateElement.call(this, tagName, options);
    if (
      typeof tagName === "string" &&
      tagName.toLowerCase() === "search" &&
      Object.prototype.toString.call(element) === "[object HTMLUnknownElement]"
    ) {
      Object.setPrototypeOf(element, HTMLElement.prototype);
    }
    return element;
  };
}
