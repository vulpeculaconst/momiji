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
