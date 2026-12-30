import { createHash } from "node:crypto";
import { readdirSync, readFileSync } from "node:fs";
import { join, relative } from "node:path";
import { build, type Plugin } from "vite";
import { defineConfig } from "vitest/config";
import manifest from "./package.json" with { type: "json" };

/** Only what the app needs. A meta element works on every host; development needs inline styles. */
const POLICY = [
  "default-src 'none'",
  "script-src 'self'",
  "style-src 'self'",
  "img-src 'self'",
  "manifest-src 'self'",
  "worker-src 'self'",
  "base-uri 'none'",
  "form-action 'none'",
].join("; ");

const contentSecurityPolicy = (): Plugin => ({
  name: "content-security-policy",
  apply: "build",
  transformIndexHtml: () => [
    {
      tag: "meta",
      attrs: { "http-equiv": "Content-Security-Policy", content: POLICY },
      injectTo: "head-prepend",
    },
  ],
});

/** Builds sw.js last, with the digests of all built files and a version derived from their content. */
const serviceWorker = (): Plugin => ({
  name: "service-worker",
  apply: "build",
  writeBundle: {
    order: "post",
    sequential: true,
    async handler({ dir = "dist" }) {
      const files = readdirSync(dir, { recursive: true, withFileTypes: true })
        .filter((entry) => entry.isFile())
        .map((entry) => relative(dir, join(entry.parentPath, entry.name)).replaceAll("\\", "/"))
        .filter((file) => file !== "sw.js")
        .sort();
      const hash = createHash("sha256");
      const entries = files.map((file) => {
        const content = readFileSync(join(dir, file));
        hash.update(file).update(content);
        const integrity = `sha256-${createHash("sha256").update(content).digest("base64")}`;
        // Many hosts redirect index.html to its folder, and a redirected page can't be served offline.
        return [file === "index.html" ? "./" : file, integrity];
      });
      await build({
        configFile: false,
        logLevel: "warn",
        publicDir: false,
        define: {
          BUILD: JSON.stringify(hash.digest("hex").slice(0, 16)),
          FILES: JSON.stringify(entries),
        },
        build: {
          outDir: dir,
          emptyOutDir: false,
          rolldownOptions: {
            input: "src/kit/service-worker.ts",
            output: { format: "iife", entryFileNames: "sw.js" },
          },
        },
      });
    },
  },
});

export default defineConfig({
  base: "./",
  define: { APP_VERSION: JSON.stringify(process.env.APP_VERSION ?? manifest.version) },
  build: { assetsInlineLimit: 0, modulePreload: { polyfill: false } },
  plugins: [contentSecurityPolicy(), serviceWorker()],
  test: { include: ["test/**/*.test.ts"] },
});
