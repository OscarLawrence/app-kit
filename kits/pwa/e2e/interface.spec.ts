import type { Page } from "@playwright/test";
import { APP_ID } from "../src/app/data.ts";
import { expect, setTextSize, test } from "./fixtures.ts";
import { addNote } from "./notes.ts";

const TEXTS = {
  "de-DE": { settings: "Einstellungen", add: "Neue Notiz", load: "Sicherung laden" },
  "en-US": { settings: "Settings", add: "Add note", load: "Load backup" },
};
const BACKUP = JSON.stringify({
  app: APP_ID,
  version: 1,
  exportedAt: "2026-01-01T12:00:00.000Z",
  data: { notes: [], settings: [] },
});

/** Nothing sticks out sideways, and everything to touch is large enough. */
async function expectGoodLayout(page: Page) {
  expect(
    await page.evaluate(() => {
      const width = document.documentElement.clientWidth;
      const problems = [];
      for (const element of document.querySelectorAll("body *")) {
        if (!element.getClientRects().length) continue;
        const box = element.getBoundingClientRect();
        if (box.right > width + 0.5 || box.left < -0.5)
          problems.push(`Too wide: ${element.outerHTML}`);
        if (element.scrollWidth > element.clientWidth + 1 && element.clientWidth > 0)
          problems.push(`Clipped: ${element.outerHTML}`);
        if (element.matches("button, .switch, textarea") && (box.height < 48 || box.width < 48))
          problems.push(`Too small: ${element.outerHTML}`);
      }
      return problems;
    }),
  ).toEqual([]);
}

for (const locale of ["de-DE", "en-US"] as const)
  for (const colorScheme of ["light", "dark"] as const)
    for (const textSize of [16, 32]) {
      const name = `${locale.slice(0, 2)}-${colorScheme}${textSize > 16 ? "-large" : ""}`;
      test.describe(name, () => {
        test.use({ locale, colorScheme });
        test("every page fits the phone", async ({ page, site }) => {
          const texts = TEXTS[locale];
          const capture = async (view: string) => {
            await expectGoodLayout(page);
            await page.screenshot({ path: `screenshots/${name}-${view}.png` });
          };
          await setTextSize(page, textSize);
          await page.goto(site.url);
          await expect(page.locator("html")).toHaveAttribute("lang", locale.slice(0, 2));
          await expect(page.locator("html")).toHaveCSS("font-size", `${textSize * 1.125}px`);
          await capture("empty");
          await addNote(page, locale === "de-DE" ? "Milch und Brot kaufen" : "Buy milk and bread");
          await addNote(
            page,
            locale === "de-DE"
              ? "Geschwindigkeitsbegrenzung auf dem Heimweg beachten\nund Tante Erna anrufen"
              : "Call the dentist\nand ask about Thursday",
          );
          await capture("list");
          await page.getByRole("button", { name: /^(Delete|Löschen): (Milch|Buy)/ }).click();
          await expect(page.getByRole("button", { name: /^(Undo|Rückgängig)$/ })).toBeFocused();
          await capture("undo");
          await page.getByRole("button", { name: texts.add }).click();
          await capture("editor");
          await page.goBack();
          await page.getByRole("button", { name: texts.settings }).click();
          await expect(page.getByText(/^Version/)).toBeVisible();
          await page.getByRole("checkbox").click();
          await expect(page.getByRole("checkbox")).toBeChecked();
          await capture("settings");
          await page.locator("input[type=file]").setInputFiles({
            name: "backup.json",
            mimeType: "application/json",
            buffer: Buffer.from("{"),
          });
          await expect(page.getByRole("alert").locator("p")).toBeVisible();
          await capture("error");
          await page.locator("input[type=file]").setInputFiles({
            name: "backup.json",
            mimeType: "application/json",
            buffer: Buffer.from(BACKUP),
          });
          await expect(page.getByRole("dialog")).toBeVisible();
          await capture("import");
        });
      });
    }

test("works with the keyboard alone, with visible focus", async ({ page, site }) => {
  await page.goto(site.url);
  await expect(page.getByRole("heading", { name: "Notes" })).toBeVisible();
  const focus = async (name: string) => {
    await page.keyboard.press("Tab");
    const button = page.getByRole("button", { name, exact: true });
    await expect(button).toBeFocused();
    await expect(button).toHaveCSS("outline-style", "solid");
    await expect(button).toHaveCSS("outline-width", "3px");
  };
  await focus("Settings");
  await focus("Install app");
  await focus("Add note");
  await page.keyboard.press("Enter");
  await expect(page.getByRole("textbox", { name: "Note" })).toBeFocused();
  await page.keyboard.type("Typed");
  await focus("Save");
  await page.keyboard.press("Enter");
  await expect(page.getByRole("heading", { name: "Notes" })).toBeFocused();
  await focus("Settings");
  await focus("Install app");
  await focus("Edit: Typed");
  await focus("Delete: Typed");
  await page.keyboard.press("Enter");
  await expect(page.getByRole("button", { name: "Undo" })).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(page.getByRole("heading", { name: "Notes" })).toBeFocused();
  await focus("Settings");
  await page.keyboard.press("Space");
  await expect(page.getByRole("heading", { name: "Settings" })).toBeFocused();
  await focus("Back");
  await page.keyboard.press("Tab");
  await expect(page.getByRole("checkbox", { name: "Keep the screen on" })).toBeFocused();
  await page.keyboard.press("Space");
  await expect(page.getByRole("checkbox")).toBeChecked();
});

test("screen readers get names, roles and structure", async ({ page, site }) => {
  await page.goto(site.url);
  await addNote(page, "Milk");
  await expect(page.locator("body")).toMatchAriaSnapshot(`
    - banner:
      - heading "Notes" [level=1]
      - button "Settings"
      - button "Install app"
    - main:
      - list:
        - listitem:
          - paragraph: Milk
          - 'button "Edit: Milk"'
          - 'button "Delete: Milk"'
      - button "Add note"
  `);
  await page.getByRole("button", { name: "Settings" }).click();
  await expect(page.locator("body")).toMatchAriaSnapshot(`
    - banner:
      - heading "Settings" [level=1]
      - button "Back"
    - main:
      - heading "Screen" [level=2]
      - checkbox "Keep the screen on"
      - heading "Backup" [level=2]
      - button "Save backup"
      - button "Load backup"
  `);
});

test("keeps the screen on only while the setting is on", async ({ page, site }) => {
  await page.addInitScript(() => {
    const { request } = WakeLock.prototype;
    WakeLock.prototype.request = async function (type) {
      const lock = await request.call(this, type);
      document.documentElement.dataset.lock = "held";
      lock.addEventListener("release", () => {
        document.documentElement.dataset.lock = "released";
      });
      return lock;
    };
  });
  await page.goto(site.url);
  await page.getByRole("button", { name: "Settings" }).click();
  await page.getByRole("checkbox").click();
  await expect(page.locator("html")).toHaveAttribute("data-lock", "held");
  await page.reload();
  await expect(page.locator("html")).toHaveAttribute("data-lock", "held");
  await page.getByRole("checkbox").click();
  await expect(page.locator("html")).toHaveAttribute("data-lock", "released");
});

test.describe("reduced motion", () => {
  test("turns transitions off", async ({ page, site }) => {
    await page.emulateMedia({ reducedMotion: "reduce" });
    await page.goto(site.url);
    await expect(page.getByRole("button").first()).toHaveCSS("transition-duration", "0s");
  });
});
