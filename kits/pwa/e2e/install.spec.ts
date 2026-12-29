import { expect, test } from "./fixtures.ts";

test("captures the prompt before Settings opens and falls back after dismissal", async ({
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
  await page.getByRole("button", { name: "Settings" }).click();
  await page.getByRole("button", { name: "Install app" }).click();
  await expect(page.locator("html")).toHaveAttribute("data-prompted", "yes");
  await expect(page.getByText(/Open the browser menu/)).toBeVisible();
  await page.evaluate(() => window.dispatchEvent(new Event("appinstalled")));
  await expect(page.getByText("The app is installed.")).toBeVisible();
  await expect(page.getByRole("button", { name: "Install app" })).toHaveCount(0);
});

test("shows Home Screen steps for an iPad requesting the desktop site", async ({ page, site }) => {
  await page.addInitScript(() => {
    Object.defineProperty(navigator, "userAgent", { value: "Macintosh Safari" });
    Object.defineProperty(navigator, "maxTouchPoints", { value: 5 });
    window.addEventListener("beforeinstallprompt", (event) => event.stopImmediatePropagation());
  });
  await page.goto(site.url);
  await page.getByRole("button", { name: "Settings" }).click();
  await page.getByRole("button", { name: "Install app" }).click();
  await expect(page.getByText(/Open the browser’s Share menu/)).toBeVisible();
});
