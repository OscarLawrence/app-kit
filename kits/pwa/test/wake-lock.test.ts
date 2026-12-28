import { afterEach, expect, test, vi } from "vitest";
import { createWakeLock } from "../src/kit/wake-lock.ts";

afterEach(() => vi.unstubAllGlobals());

function fakeBrowser() {
  const page = Object.assign(new EventTarget(), { visibilityState: "visible" });
  const locks: { released: boolean }[] = [];
  const request = vi.fn(async () => {
    const lock = {
      released: false,
      release: async () => {
        lock.released = true;
      },
    };
    locks.push(lock);
    return lock;
  });
  vi.stubGlobal("document", page);
  vi.stubGlobal("navigator", { wakeLock: { request } });
  const show = (state: "visible" | "hidden") => {
    if (state === "hidden") for (const lock of locks) lock.released = true;
    page.visibilityState = state;
    page.dispatchEvent(new Event("visibilitychange"));
  };
  return { request, show, held: () => locks.filter(({ released }) => !released).length };
}

test("takes the lock again when the app becomes visible", async () => {
  const { request, show, held } = fakeBrowser();
  const keepOn = createWakeLock();
  await keepOn(true);
  expect(held()).toBe(1);
  show("hidden");
  show("visible");
  await vi.waitFor(() => expect(held()).toBe(1));
  expect(request).toHaveBeenCalledTimes(2);
  await keepOn(false);
  show("hidden");
  show("visible");
  await keepOn(false);
  expect(held()).toBe(0);
  expect(request).toHaveBeenCalledTimes(2);
});

test("leaves no lock behind when switched quickly", async () => {
  const { held } = fakeBrowser();
  const keepOn = createWakeLock();
  await Promise.all([keepOn(true), keepOn(false)]);
  expect(held()).toBe(0);
});

test("survives a refusal and tries again later", async () => {
  const { request, show, held } = fakeBrowser();
  request.mockRejectedValueOnce(new Error("Battery saver"));
  const keepOn = createWakeLock();
  await keepOn(true);
  expect(held()).toBe(0);
  show("visible");
  await vi.waitFor(() => expect(held()).toBe(1));
});

test("does nothing where it isn't supported", async () => {
  vi.stubGlobal("navigator", {});
  await expect(createWakeLock()(true)).resolves.toBeUndefined();
});
