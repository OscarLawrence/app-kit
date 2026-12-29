import { useEffect, useState } from "preact/hooks";
import { installState, requestInstall, watchInstall } from "../kit/install.ts";
import { t } from "../kit/language.ts";

function instructions() {
  const agent = navigator.userAgent;
  // iPad Safari can identify itself as a Mac when requesting desktop sites.
  if (/iPhone|iPad|iPod/.test(agent) || (/Mac/.test(agent) && navigator.maxTouchPoints > 1))
    return t(
      "Open the browser’s Share menu and choose Add to Home Screen. If you see Open as Web App, turn it on, then tap Add. If the option is missing, open this page in Safari.",
    );
  if (/Android/.test(agent))
    return t(
      "Open the browser menu and choose Install app or Add to Home screen. If offered a choice, tap Install. If the option is missing, try opening this page in Chrome.",
    );
  if (/Mac/.test(agent) && /Safari/.test(agent) && !/Chrome|Chromium|Edg|OPR/.test(agent))
    return t(
      "In Safari on macOS Sonoma or later, choose File, then Add to Dock. If that option is missing, try opening this page in Chrome or Edge.",
    );
  return t(
    "Look for an install icon in the address bar or an Install app option in the browser menu. If neither appears, try Chrome or Edge. You can also keep using the app in this tab.",
  );
}

export function InstallCard() {
  const [state, setState] = useState(installState);
  const [pending, setPending] = useState(false);
  const [showSteps, setShowSteps] = useState(false);
  const [accepted, setAccepted] = useState(false);
  useEffect(() => watchInstall(() => setState(installState())), []);

  async function install() {
    if (installState() !== "ready") {
      setAccepted(false);
      setShowSteps((shown) => accepted || !shown);
      return;
    }
    setPending(true);
    try {
      const result = await requestInstall();
      setAccepted(result?.outcome === "accepted");
    } catch {
      setAccepted(false);
    } finally {
      setPending(false);
      setShowSteps(true);
    }
  }

  return (
    <section class="card">
      <h2>{t("Install app")}</h2>
      <div role="status">
        {state === "installed" && <p>{t("The app is installed.")}</p>}
        {state !== "installed" && accepted && (
          <p>{t("Follow any remaining steps in your browser.")}</p>
        )}
      </div>
      {state !== "installed" && (
        <>
          <button
            type="button"
            onClick={install}
            disabled={pending}
            aria-expanded={state === "manual" ? showSteps && !pending && !accepted : undefined}
            aria-controls="install-steps"
          >
            {t("Install app")}
          </button>
          <div id="install-steps" hidden={!showSteps || pending || accepted}>
            <p>{instructions()}</p>
          </div>
        </>
      )}
    </section>
  );
}
