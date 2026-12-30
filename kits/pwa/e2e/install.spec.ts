import { expect, test } from "./fixtures.ts";

test("captures the prompt before activation and falls back after dismissal", async ({
  page,
  site,
}) => {
  await page.goto(site.url);
  await expect(page.getByRole("heading", { name: "Notes" })).toBeVisible();
  expect(
    await page.evaluate(() => {
      const event = Object.assign(new Event("beforeinstallprompt", { cancelable: true }), {
        async prompt() {
          document.documentElement.dataset.prompted = "yes";
          return { outcome: "dismissed" };
        },
      });
      return window.dispatchEvent(event);
    }),
  ).toBe(false);
  await page.getByRole("button", { name: "Install app" }).click();
  await expect(page.locator("html")).toHaveAttribute("data-prompted", "yes");
  await expect(page.getByText(/Open your browser’s menu/)).toBeVisible();
  await page.screenshot({ path: "screenshots/install-guide.png" });
  await page.evaluate(() => window.dispatchEvent(new Event("appinstalled")));
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Install app" })).toHaveCount(0);
});

test("shows Home Screen steps for an iPad requesting the desktop site", async ({ page, site }) => {
  await page.addInitScript(() => {
    Object.defineProperty(navigator, "userAgent", { value: "Macintosh Safari" });
    Object.defineProperty(navigator, "maxTouchPoints", { value: 5 });
    window.addEventListener("beforeinstallprompt", (event) => event.stopImmediatePropagation());
  });
  await page.goto(site.url);
  await page.getByRole("button", { name: "Install app" }).click();
  const dialog = page.getByRole("dialog", { name: "Install app" });
  await expect(dialog.getByText(/Open the browser’s Share menu/)).toBeVisible();
  await expect(dialog.getByRole("heading")).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(dialog).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Install app" })).toBeFocused();
});

test("the install button is hidden when launched as an installed app", async ({ page, site }) => {
  await page.addInitScript(() => Object.defineProperty(navigator, "standalone", { value: true }));
  await page.goto(site.url);
  await expect(page.locator("app-install")).toBeAttached();
  await expect(page.getByRole("button", { name: "Install app" })).toHaveCount(0);
});
