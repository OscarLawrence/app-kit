import { defineConfig, devices } from "@playwright/test";

export default defineConfig({
  testDir: "e2e",
  globalSetup: "./e2e/build.ts",
  fullyParallel: true,
  workers: 4,
  timeout: 20_000,
  forbidOnly: !!process.env.CI,
  // The full browser, because the smaller headless shell differs in what it supports.
  use: { ...devices["Pixel 7"], channel: "chromium", trace: "retain-on-failure" },
});
