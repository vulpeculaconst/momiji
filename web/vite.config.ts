import mdx from "@mdx-js/rollup";
import react from "@vitejs/plugin-react";
import rehypeSlug from "rehype-slug";
import remarkGfm from "remark-gfm";
import { defineConfig, loadEnv } from "vite";
import { VitePWA } from "vite-plugin-pwa";
import svgr from "vite-plugin-svgr";

async function readRootVersionFile(): Promise<string> {
  try {
    const fsModuleId = "node:fs/promises";
    const fs = (await import(fsModuleId)) as {
      readFile: (path: URL, encoding: string) => Promise<string>;
    };
    return (await fs.readFile(new URL("../VERSION", import.meta.url), "utf8")).trim();
  } catch {
    return "";
  }
}

export default defineConfig(async ({ mode }) => {
  const env = loadEnv(mode, false, "MOMIJI_");
  const appVersion = env.MOMIJI_VERSION?.trim() || (await readRootVersionFile()) || "dev";
  const appCommit = env.MOMIJI_COMMIT?.trim() || "";
  const appBuildDate = env.MOMIJI_BUILD_DATE?.trim() || "";

  return {
    base: "/",
    define: {
      __MOMIJI_VERSION__: JSON.stringify(appVersion),
      __MOMIJI_COMMIT__: JSON.stringify(appCommit),
      __MOMIJI_BUILD_DATE__: JSON.stringify(appBuildDate),
    },
    plugins: [
      {
        enforce: "pre",
        ...mdx({
          providerImportSource: "@mdx-js/react",
          remarkPlugins: [remarkGfm],
          rehypePlugins: [rehypeSlug],
        }),
      },
      react({ include: /\.(jsx|js|mdx|md|tsx|ts)$/ }),
      svgr(),
      VitePWA({
        registerType: "prompt",
        injectRegister: "auto",
        manifest: {
          name: "Momiji — Kanji & Radical SRS",
          short_name: "Momiji",
          description: "Multi-user Kanji & Radical Spaced Repetition System",
          theme_color: "#FAF7F0",
          background_color: "#FAF7F0",
          display: "standalone",
          start_url: "/",
          scope: "/",
          icons: [
            {
              src: "/icons/icon-192.png",
              sizes: "192x192",
              type: "image/png",
            },
            {
              src: "/icons/icon-512.png",
              sizes: "512x512",
              type: "image/png",
            },
            {
              src: "/icons/icon-maskable-512.png",
              sizes: "512x512",
              type: "image/png",
              purpose: "maskable",
            },
          ],
        },
        workbox: {
          // Keep CJK font subsets out of the initial install precache; cache them on demand.
          globPatterns: ["**/*.{js,css,html,svg,png}"],
          navigateFallback: "/index.html",
          navigateFallbackDenylist: [/^\/api(?:\/|$)/, /^\/healthz$/],
          runtimeCaching: [
            {
              urlPattern: /\/assets\/.*\.(?:woff2|woff)$/,
              handler: "CacheFirst",
              options: {
                cacheName: "momiji-fonts",
                expiration: {
                  maxEntries: 400,
                  maxAgeSeconds: 60 * 60 * 24 * 365,
                },
              },
            },
          ],
        },
      }),
    ],
    build: {
      outDir: "dist",
      emptyOutDir: true,
      sourcemap: false,
      assetsInlineLimit: 0,
    },
    server: {
      host: "127.0.0.1",
      port: 5173,
      proxy: {
        "/api": "http://127.0.0.1:8080",
        "/healthz": "http://127.0.0.1:8080",
      },
    },
  };
});
