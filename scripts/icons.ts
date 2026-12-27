// Renders icons/icon.svg to the PNG files that the manifest names, on its background color.
import { readFileSync } from "node:fs";
import { chromium } from "@playwright/test";

const svg = readFileSync("icons/icon.svg", "utf8");
const { background_color: background } = JSON.parse(
  readFileSync("public/manifest.webmanifest", "utf8"),
);
const browser = await chromium.launch({ channel: "chromium" });
for (const [name, size, radius, picture] of [
  ["icon-192", 192, "20%", "100%"],
  ["icon-512", 512, "20%", "100%"],
  // Android cuts this one to any shape. Only a circle of 80 % of the width always stays visible.
  ["icon-maskable", 512, "0", "80%"],
] as const) {
  const page = await browser.newPage({ viewport: { width: size, height: size } });
  await page.setContent(
    `<style>
      body { margin: 0; height: 100vh; display: grid; place-items: center; background: ${background}; border-radius: ${radius} }
      html { background: transparent }
      svg { width: ${picture}; height: ${picture} }
    </style>${svg}`,
  );
  await page.screenshot({ path: `public/${name}.png`, omitBackground: true });
}
await browser.close();
