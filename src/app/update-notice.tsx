import { useEffect, useState } from "preact/hooks";
import { t } from "../kit/language.ts";
import { applyUpdate, watchForUpdate } from "../kit/updates.ts";

/** Announces a new version. While `busy`, it waits, because updating restarts the app. */
export function UpdateNotice({ busy = false }: { busy?: boolean }) {
  const [ready, setReady] = useState(false);
  useEffect(() => {
    // Without a service worker the app still works, only not offline.
    watchForUpdate(() => setReady(true)).catch(console.error);
  }, []);
  return (
    <div role="status">
      {ready && !busy && (
        <div class="notice">
          <p>{t("A new version is ready.")}</p>
          <button type="button" onClick={applyUpdate}>
            {t("Update now")}
          </button>
        </div>
      )}
    </div>
  );
}
