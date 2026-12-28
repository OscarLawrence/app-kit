import { expect, type Page } from "@playwright/test";

/** Belongs to the example. An app replaces it with steps of its own. */
export async function addNote(page: Page, text: string) {
  await page.getByRole("button", { name: /^(Add note|Neue Notiz)$/ }).click();
  await page.getByRole("textbox").fill(text);
  await page.getByRole("button", { name: /^(Save|Speichern)$/ }).click();
  await expect(page.getByRole("listitem").filter({ hasText: text })).toBeVisible();
}
