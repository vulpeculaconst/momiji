import type { AnyHandler } from "msw";
import { type SetupServer, setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll } from "vitest";

/**
 * Creates a standalone MSW Node server with the given request handlers without
 * registering Vitest lifecycle hooks. Useful when a suite manages `listen` /
 * `resetHandlers` / `close` manually.
 */
export function createMswServer(...handlers: AnyHandler[]): SetupServer {
  return setupServer(...handlers);
}

/**
 * Opt-in Vitest helper that creates an MSW Node server and binds `beforeAll`,
 * `afterEach`, and `afterAll` lifecycle hooks (`onUnhandledFrame: "error"`).
 * Suites that do not call `setupMswServer` keep native/stubbed `fetch` untouched.
 */
export function setupMswServer(...handlers: AnyHandler[]): SetupServer {
  const server = createMswServer(...handlers);

  beforeAll(() => {
    server.listen({ onUnhandledFrame: "error" });
  });

  afterEach(() => {
    server.resetHandlers();
  });

  afterAll(() => {
    server.close();
  });

  return server;
}
