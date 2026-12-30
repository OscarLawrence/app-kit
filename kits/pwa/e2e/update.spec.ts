import type { Page } from "@playwright/test";
import { expect, test, visit } from "./fixtures.ts";
import { addNote } from "./notes.ts";

const update = (page: Page) => page.getByRole("button", { name: "Update now" });
/** Leaving the app and coming back makes it look for a new version. */
const comeBack = (page: Page) =>
  page.evaluate(() => document.dispatchEvent(new Event("visibilitychange")));

async function expectVersion(page: Page, version: string) {
  await page.getByRole("button", { name: "Settings" }).click();
  await expect(page.getByText(`Version ${version}`)).toBeVisible();
  await page.getByRole("button", { name: "Back", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Notes" })).toBeVisible();
}

test("a new version waits for consent, even across restarts", async ({ page, context, site }) => {
  await visit(page, site.url);
  await addNote(page, "Survives the update");
  await expect(update(page)).toBeHidden();
  site.publish("v2");
  await comeBack(page);
  await expect(update(page)).toBeVisible();
  await page.screenshot({ path: "screenshots/update.png" });
  await expectVersion(page, "1.0.0");

  await page.close();
  const next = await context.newPage();
  await next.goto(site.url);
  await expect(update(next)).toBeVisible();
  await expectVersion(next, "1.0.0");

  await update(next).click();
  await expect(update(next)).toBeHidden();
  await expectVersion(next, "2.0.0");
  await expect(next.getByText("Survives the update")).toBeVisible();

  await site.stop();
  await next.reload();
  await expectVersion(next, "2.0.0");
});

test("a new version isn't offered while a note is being written", async ({ page, site }) => {
  await visit(page, site.url);
  await page.getByRole("button", { name: "Add note" }).click();
  await page.getByRole("textbox").fill("Half a tho");
  site.publish("v2");
  await comeBack(page);
  await expect.poll(() => page.evaluate(async () => (await caches.keys()).length)).toBe(2);
  // The new version is complete once its worker is active.
  await expect
    .poll(() =>
      page.evaluate(async () => {
        const registration = await navigator.serviceWorker.getRegistration();
        return !registration?.installing && !registration?.waiting;
      }),
    )
    .toBe(true);
  await expect(update(page)).toBeHidden();
  await expect(page.getByRole("textbox")).toHaveValue("Half a tho");
  await page.getByRole("button", { name: "Cancel" }).click();
  await expect(update(page)).toBeVisible();
});

test("withdrawing a new version withdraws the offer", async ({ page, context, site }) => {
  await visit(page, site.url);
  site.publish("v2");
  await comeBack(page);
  await expect(update(page)).toBeVisible();
  site.publish("v1");
  await comeBack(page);
  await expect.poll(() => page.evaluate(async () => (await caches.keys()).length)).toBe(1);
  const next = await context.newPage();
  await visit(next, site.url);
  await expectVersion(next, "1.0.0");
  await expect(update(next)).toBeHidden();
});

test("a half-finished deployment is not installed", async ({ page, site, problems }) => {
  await visit(page, site.url);
  site.publish("v2");
  site.mix("index.html", "v1");
  const state = await page.evaluate(async () => {
    const registration = await navigator.serviceWorker.ready;
    return new Promise((resolve) => {
      registration.addEventListener(
        "updatefound",
        () => {
          const worker = registration.installing;
          worker?.addEventListener("statechange", () => resolve(worker.state));
        },
        { once: true },
      );
      registration.update().catch(() => {});
    });
  });
  expect(state).toBe("redundant");
  await expect(update(page)).toBeHidden();
  // Chromium reports the failed check, which is the point of this test.
  expect(problems.filter((problem) => !/integrity|digest/i.test(problem))).toEqual([]);
  problems.length = 0;

  site.publish("v2");
  await comeBack(page);
  await expect(update(page)).toBeVisible();
});
