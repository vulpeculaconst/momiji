import { defineConfig } from "vitest/config";

export default defineConfig({
  test: {
    environment: "node",
    pool: "threads",
    isolate: false,
    fsModuleCache: true,
    include: ["src/**/*.test.ts"],
  },
});
