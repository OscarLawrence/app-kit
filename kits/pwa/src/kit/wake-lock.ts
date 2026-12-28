export const wakeLockSupported = (): boolean => "wakeLock" in navigator;

/** Returns a switch that keeps the screen on. It does nothing where that isn't supported. */
export function createWakeLock(): (on: boolean) => Promise<void> {
  let wanted = false;
  let lock: WakeLockSentinel | undefined;
  let queue = Promise.resolve();

  async function sync() {
    if (!wanted) {
      await lock?.release();
      lock = undefined;
    } else if (document.visibilityState === "visible" && (!lock || lock.released)) {
      // The browser may refuse, for example to save battery. The next return to the app tries again.
      lock = await navigator.wakeLock.request("screen").catch(() => undefined);
    }
  }
  /** One at a time, so switching quickly can't leave a lock behind. */
  const enqueue = () => {
    queue = queue.then(sync);
    return queue;
  };

  if (!wakeLockSupported()) return async () => {};
  // The browser releases the lock whenever the app is hidden.
  document.addEventListener("visibilitychange", enqueue);
  return (on) => {
    wanted = on;
    return enqueue();
  };
}
