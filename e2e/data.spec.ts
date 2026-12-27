import { readFile } from "node:fs/promises";
import type { Page } from "@playwright/test";
import { APP_ID } from "../src/app/data.ts";
import { expect, test } from "./fixtures.ts";
import { addNote } from "./notes.ts";

async function chooseFile(page: Page, text: string) {
  const chooser = page.waitForEvent("filechooser");
  await page.getByRole("button", { name: "Load backup" }).click();
  await (await chooser).setFiles({
    name: "backup.json",
    mimeType: "application/json",
    buffer: Buffer.from(text),
  });
}

test("notes survive a reload, and deleting can be undone", async ({ page, site }) => {
  await page.goto(site.url);
  await addNote(page, "Milk");
  await addNote(page, "Bread");
  await page.reload();
  await expect(page.getByRole("listitem")).toHaveCount(2);

  await page.getByRole("button", { name: "Edit: Milk" }).click();
  await expect(page.getByRole("textbox")).toHaveValue("Milk");
  await page.getByRole("textbox").fill("Oat milk");
  await page.getByRole("button", { name: "Save" }).click();
  await page.getByRole("button", { name: "Delete: Bread" }).click();
  await expect(page.getByRole("listitem")).toHaveText([/Oat milk/]);
  await page.getByRole("button", { name: "Undo" }).click();
  await expect(page.getByRole("listitem")).toHaveText([/Bread/, /Oat milk/]);
  await page.reload();
  await expect(page.getByRole("listitem")).toHaveText([/Bread/, /Oat milk/]);

  await page.getByRole("button", { name: "Delete: Bread" }).click();
  await expect(page.getByText("Note deleted.")).toBeVisible();
  await page.reload();
  await expect(page.getByRole("listitem")).toHaveText([/Oat milk/]);
});

test("quick taps do no harm", async ({ page, site }) => {
  await page.goto(site.url);
  await addNote(page, "One");
  await addNote(page, "Two");
  await page.evaluate(() => {
    for (const button of document.querySelectorAll<HTMLElement>("[aria-label^=Delete]"))
      button.click();
  });
  await expect(page.getByText("No notes yet.")).toBeVisible();
  await page.getByRole("button", { name: "Add note" }).click();
  await page.getByRole("button", { name: "Cancel" }).dblclick();
  await expect(page.getByRole("heading", { name: "Notes" })).toBeVisible();
  await page.getByRole("button", { name: "Add note" }).click();
  await page.getByRole("textbox").fill("Once");
  await page.getByRole("button", { name: "Save" }).dblclick();
  await expect(page.getByRole("listitem")).toHaveText([/Once/]);
});

test("a failed write is shown and loses nothing", async ({ page, site, problems }) => {
  await page.goto(site.url);
  await page.evaluate(() => {
    const { put } = IDBObjectStore.prototype;
    IDBObjectStore.prototype.put = () => {
      IDBObjectStore.prototype.put = put;
      throw new DOMException("Full", "QuotaExceededError");
    };
  });
  await page.getByRole("button", { name: "Add note" }).click();
  await page.getByRole("textbox").fill("Important");
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByRole("alert")).toContainText("This wasn't saved.");
  await expect(page.getByRole("textbox")).toHaveValue("Important");
  expect(problems.splice(0)).toHaveLength(1);
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByRole("listitem")).toHaveText([/Important/]);
  await expect(page.getByRole("alert")).toBeEmpty();
});

test("exports, asks before importing, and replaces everything", async ({ page, site }) => {
  await page.goto(site.url);
  await addNote(page, "In the backup");
  await page.getByRole("button", { name: "Settings" }).click();
  await page.getByRole("checkbox", { name: "Keep the screen on" }).click();
  await expect(page.getByRole("checkbox")).toBeChecked();
  const download = page.waitForEvent("download");
  await page.getByRole("button", { name: "Save backup" }).click();
  const file = await download;
  expect(file.suggestedFilename()).toMatch(new RegExp(`^${APP_ID}-\\d{4}-\\d\\d-\\d\\d\\.json$`));
  const text = await readFile(await file.path(), "utf8");

  await page.getByRole("checkbox").click();
  await expect(page.getByRole("checkbox")).not.toBeChecked();
  await page.getByRole("button", { name: "Back", exact: true }).click();
  await page.getByRole("button", { name: "Delete: In the backup" }).click();
  await addNote(page, "Later 1");
  await addNote(page, "Later 2");
  await page.getByRole("button", { name: "Settings" }).click();

  await chooseFile(page, text);
  const dialog = page.getByRole("dialog", { name: "Replace all data?" });
  await expect(dialog).toContainText("On this device: 2 notes");
  await expect(dialog).toContainText("In the backup: 1 note");
  await expect(dialog.getByRole("heading")).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(dialog).toBeHidden();
  await expect(page.getByRole("checkbox")).not.toBeChecked();

  await chooseFile(page, text);
  await dialog.getByRole("button", { name: "Replace" }).click();
  await expect(page.getByText("Backup loaded.")).toBeVisible();
  await expect(page.getByRole("checkbox")).toBeChecked();
  await page.reload();
  await expect(page.getByRole("checkbox")).toBeChecked();
  await page.getByRole("button", { name: "Back", exact: true }).click();
  await expect(page.getByRole("listitem")).toHaveText([/In the backup/]);
});

test("a damaged or newer file changes nothing", async ({ page, site }) => {
  await page.goto(site.url);
  await addNote(page, "Still here");
  await page.getByRole("button", { name: "Settings" }).click();
  // Without a filter, Chrome on Android asks for permission to use the camera.
  await expect(page.locator("input[type=file]")).toHaveAttribute("accept", /application\/json/);
  const damaged = {
    app: APP_ID,
    version: 1,
    exportedAt: "2026-01-01T00:00:00.000Z",
    data: { notes: [{ id: "a", text: "Good", createdAt: 1 }, { id: "b" }], settings: [] },
  };
  for (const text of [JSON.stringify(damaged), JSON.stringify(damaged).slice(0, 80), "\0\xff"]) {
    await chooseFile(page, text);
    await expect(page.getByRole("alert")).toContainText("damaged");
    await page.getByRole("alert").getByRole("button", { name: "Close" }).click();
  }
  await chooseFile(page, JSON.stringify({ ...damaged, version: 2 }));
  await expect(page.getByRole("alert")).toContainText("newer version");
  await expect(page.getByRole("dialog")).toBeHidden();
  await page.reload();
  await page.getByRole("button", { name: "Back", exact: true }).click();
  await expect(page.getByRole("listitem")).toHaveText([/Still here/]);
});

test("data from a newer app version isn't touched", async ({ page, site, problems }) => {
  await page.goto(`${site.url}icon-192.png`);
  await page.evaluate(
    (name) =>
      new Promise((resolve) => {
        const request = indexedDB.open(name, 99);
        request.onsuccess = () => resolve(request.result.close());
      }),
    APP_ID,
  );
  // Chromium looks for a favicon next to a bare image, which isn't about the app.
  problems.length = 0;
  await page.goto(site.url);
  await expect(page.getByRole("heading", { name: "Your data can't be opened" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Try again" })).toBeVisible();
  await page.screenshot({ path: "screenshots/start-failure.png" });
  expect(problems.splice(0)).toHaveLength(1);
});
