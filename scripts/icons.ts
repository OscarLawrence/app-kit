// Renders icons/icon.svg to the PNG files that the manifest names.
import { readFileSync } from "node:fs";
import { chromium } from "@playwright/test";

const svg = readFileSync("icons/icon.svg", "utf8");
const browser = await chromium.launch({ channel: "chromium" });
for (const [name, size, radius] of [
  ["icon-192", 192, "20%"],
  ["icon-512", 512, "20%"],
  ["icon-maskable", 512, "0"],
] as const) {
  const page = await browser.newPage({ viewport: { width: size, height: size } });
  await page.setContent(
    `<style>body{margin:0}svg{display:block;border-radius:${radius}}</style>${svg}`,
  );
  await page.screenshot({ path: `public/${name}.png`, omitBackground: true });
}
await browser.close();
