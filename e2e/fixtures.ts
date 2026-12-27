import { readFile } from "node:fs/promises";
import { createServer } from "node:http";
import type { AddressInfo } from "node:net";
import { extname, join } from "node:path";
import { test as base, type CDPSession, expect, type Page } from "@playwright/test";

const TYPES: Record<string, string> = {
  ".html": "text/html",
  ".js": "text/javascript",
  ".css": "text/css",
  ".png": "image/png",
  ".webmanifest": "application/manifest+json",
};

export type Site = {
  /** Address of the app, in a folder, as on many simple hosts. */
  url: string;
  publish: (version: "v1" | "v2") => void;
  /** Stops the server. Nothing can be loaded from the network after that. */
  stop: () => Promise<void>;
};

export const test = base.extend<{ site: Site; problems: string[] }>({
  // biome-ignore lint/correctness/noEmptyPattern: Playwright requires a pattern here.
  site: async ({}, use) => {
    let folder = ".e2e/v1";
    const server = createServer(async (request, response) => {
      const { pathname } = new URL(request.url ?? "/", "http://localhost");
      const file = pathname.replace(/^\/app\//, "") || "index.html";
      try {
        const body = await readFile(join(folder, file));
        response.writeHead(200, { "Content-Type": TYPES[extname(file)] ?? "" }).end(body);
      } catch {
        response.writeHead(404).end();
      }
    });
    await new Promise<void>((resolve) => server.listen(0, "localhost", resolve));
    const stop = async () => {
      server.closeAllConnections();
      await new Promise((resolve) => server.close(resolve));
    };
    await use({
      url: `http://localhost:${(server.address() as AddressInfo).port}/app/`,
      publish: (version) => {
        folder = `.e2e/${version}`;
      },
      stop,
    });
    if (server.listening) await stop();
  },
  /** In every test: no error, nothing blocked by the security policy, no request elsewhere. */
  problems: [
    async ({ context, site }, use) => {
      const problems: string[] = [];
      context.on("console", (message) => {
        if (message.type() === "error") problems.push(message.text());
      });
      context.on("weberror", (error) => problems.push(String(error.error())));
      context.on("request", (request) => {
        const url = request.url();
        if (!url.startsWith(site.url) && !url.startsWith("blob:")) problems.push(`Request: ${url}`);
      });
      await use(problems);
      expect(problems).toEqual([]);
    },
    { auto: true },
  ],
});

export { expect };

/** Opens the app and waits until it can start offline. */
export async function visit(page: Page, url: string) {
  await page.goto(url);
  await page.evaluate(() => navigator.serviceWorker.ready);
}

export async function addNote(page: Page, text: string) {
  await page.getByRole("button", { name: /^(Add note|Neue Notiz)$/ }).click();
  await page.getByRole("textbox").fill(text);
  await page.getByRole("button", { name: /^(Save|Speichern)$/ }).click();
  await expect(page.getByRole("listitem").filter({ hasText: text })).toBeVisible();
}

/** What a larger default text size does. */
export async function setTextSize(page: Page, size: number) {
  const session: CDPSession = await page.context().newCDPSession(page);
  await session.send("Page.setFontSizes", { fontSizes: { standard: size } });
}
