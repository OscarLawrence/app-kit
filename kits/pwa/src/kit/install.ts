type InstallPrompt = Event & {
  prompt(): Promise<{ outcome: "accepted" | "dismissed" }>;
};

const standalone = matchMedia(
  "(display-mode: standalone), (display-mode: window-controls-overlay)",
);
let prompt: InstallPrompt | undefined;
let installed = false;
const changes = new EventTarget();

function notify() {
  changes.dispatchEvent(new Event("change"));
}

// Capture the event when the app loads, even if Settings has never been opened.
addEventListener("beforeinstallprompt", (event) => {
  event.preventDefault();
  prompt = event as InstallPrompt;
  installed = false;
  notify();
});
addEventListener("appinstalled", () => {
  installed = true;
  prompt = undefined;
  notify();
});
standalone.addEventListener("change", notify);

export function installState() {
  const apple = navigator as Navigator & { standalone?: boolean };
  if (installed || standalone.matches || apple.standalone) return "installed";
  return prompt ? "ready" : "manual";
}

export function watchInstall(listener: () => void) {
  changes.addEventListener("change", listener);
  listener();
  return () => changes.removeEventListener("change", listener);
}

export async function requestInstall() {
  const current = prompt;
  if (!current) return;
  prompt = undefined;
  notify();
  return current.prompt();
}
