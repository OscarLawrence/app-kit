import { versions } from "./versions.ts";

const scope = () => new URL("./", location.href).href;

/** Registers the service worker and reports when a new version is ready to use. */
export async function watchForUpdate(onReady: () => void): Promise<void> {
  if (!import.meta.env.PROD || !("serviceWorker" in navigator)) return;
  const check = async () => {
    if ((await versions(scope())).length > 1) onReady();
  };
  const registration = await navigator.serviceWorker.register("./sw.js");
  const follow = () => registration.installing?.addEventListener("statechange", check);
  registration.addEventListener("updatefound", follow);
  follow();
  // An installed app can stay open for days, so look again whenever the person returns to it.
  document.addEventListener("visibilitychange", () => {
    // Being offline is normal here. The next return tries again.
    if (document.visibilityState === "visible") registration.update().catch(() => {});
  });
  await check();
}

/** Switches to the newest version. Call it only when the person has agreed. */
export async function applyUpdate(): Promise<void> {
  const outdated = (await versions(scope())).slice(0, -1);
  await Promise.all(outdated.map((name) => caches.delete(name)));
  location.reload();
}
