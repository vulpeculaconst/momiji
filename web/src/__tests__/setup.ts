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

// jsdom 26 does not yet register the HTML <search> landmark element in its element map,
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
