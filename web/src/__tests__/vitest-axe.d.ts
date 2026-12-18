import "vitest";

declare module "vitest" {
  interface Matchers<R = unknown, T = unknown> {
    toHaveNoViolations(): R;
  }
}
