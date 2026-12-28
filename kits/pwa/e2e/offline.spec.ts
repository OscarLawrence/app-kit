import { expect, test, visit } from "./fixtures.ts";
import { addNote } from "./notes.ts";

test("starts and works offline after the first visit", async ({ page, context, site }) => {
  await visit(page, site.url);
  await page.close();
  await site.stop();
  const offline = await context.newPage();
  await offline.goto(site.url);
  await addNote(offline, "Written offline");
  await offline.reload();
  await expect(offline.getByText("Written offline")).toBeVisible();
  // The icons are part of the offline copy, too.
  await offline.evaluate(() => {
    const image = new Image();
    image.src = "./icon-512.png";
    return image.decode();
  });
});

test("Chromium considers the app installable", async ({ page, context, site }) => {
  await visit(page, site.url);
  const session = await context.newCDPSession(page);
  const { errors, url } = await session.send("Page.getAppManifest");
  expect(url).toBe(`${site.url}manifest.webmanifest`);
  expect(errors).toEqual([]);
  const { installabilityErrors } = await session.send("Page.getInstallabilityErrors");
  // Test contexts are private windows, where Chromium never installs anything.
  expect(installabilityErrors.filter(({ errorId }) => errorId !== "in-incognito")).toEqual([]);
});
