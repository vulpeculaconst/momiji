import type { BuildInfo } from "@momiji/core/version";

export const appBuildInfo: BuildInfo = {
  version: typeof __MOMIJI_VERSION__ !== "undefined" ? __MOMIJI_VERSION__ : "dev",
  commit: typeof __MOMIJI_COMMIT__ !== "undefined" ? __MOMIJI_COMMIT__ : "",
  buildDate: typeof __MOMIJI_BUILD_DATE__ !== "undefined" ? __MOMIJI_BUILD_DATE__ : "",
};
