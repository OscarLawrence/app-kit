import { useEffect, useRef, useState } from "preact/hooks";
import { type Backup, createBackup, downloadFile, parseBackup } from "../kit/backup.ts";
import { persistStorage } from "../kit/database.ts";
import { formatDate, t } from "../kit/language.ts";
import { wakeLockSupported } from "../kit/wake-lock.ts";
import { APP_ID, type AppContents, type AppSchema, BACKUP, type Settings } from "./data.ts";
import { Heading } from "./heading.tsx";
import { InstallCard } from "./install-card.tsx";

type Props = {
  data: AppContents;
  settings: Settings;
  onChange: (settings: Settings) => void;
  onImport: (data: AppContents) => void;
  onError: (message: string) => void;
  onBack: () => void;
};

export function SettingsPage({ data, settings, onChange, onImport, onError, onBack }: Props) {
  const [backup, setBackup] = useState<Backup<AppSchema>>();
  const [persistent, setPersistent] = useState<boolean>();
  const file = useRef<HTMLInputElement>(null);

  useEffect(() => {
    persistStorage().then(setPersistent, () => setPersistent(false));
  }, []);

  async function readFile(input: HTMLInputElement) {
    const text = await input.files?.[0]?.text().catch(() => "");
    // Otherwise choosing the same file again would do nothing.
    input.value = "";
    if (text === undefined) return;
    const result = parseBackup(BACKUP, text);
    if (result.ok) setBackup(result.backup);
    else if (result.reason === "newer")
      onError(
        t(
          "This backup comes from a newer version of the app. Update the app first. Nothing was changed.",
        ),
      );
    else onError(t("This file is damaged or isn't a backup of this app. Nothing was changed."));
  }

  return (
    <>
      <header>
        <Heading>{t("Settings")}</Heading>
        <button type="button" onClick={onBack}>
          {t("Back")}
        </button>
      </header>
      <main>
        <InstallCard />
        <section class="card">
          <h2>{t("Screen")}</h2>
          {wakeLockSupported() ? (
            <label class="switch">
              <input
                type="checkbox"
                checked={settings.keepScreenOn}
                onChange={(event) => {
                  // The box follows the stored setting, so it stays as it was if storing fails.
                  event.currentTarget.checked = settings.keepScreenOn;
                  onChange({ ...settings, keepScreenOn: !settings.keepScreenOn });
                }}
              />
              {t("Keep the screen on")}
            </label>
          ) : (
            <p>{t("This device doesn't support keeping the screen on.")}</p>
          )}
        </section>
        <section class="card">
          <h2>{t("Backup")}</h2>
          <p>
            {t(
              "Your data is stored only on this device. Save a backup now and then, and keep it somewhere else.",
            )}
          </p>
          {persistent !== undefined && (
            <p class="muted">
              {persistent
                ? t("The browser protects your data from being cleared automatically.")
                : t(
                    "The browser may delete your data if space runs short. Save a backup regularly.",
                  )}
            </p>
          )}
          <div class="actions">
            <button
              type="button"
              onClick={() =>
                downloadFile(
                  `${APP_ID}-${new Date().toLocaleDateString("sv")}.json`,
                  createBackup(BACKUP, data),
                )
              }
            >
              {t("Save backup")}
            </button>
            <button type="button" onClick={() => file.current?.click()}>
              {t("Load backup")}
            </button>
          </div>
          <p class="muted">{t("You find saved backups in the Downloads folder.")}</p>
          {/* Without a filter, Android asks for the camera first. With application/octet-stream it
              lists every photo. */}
          <input
            type="file"
            accept="application/json,text/plain"
            hidden
            ref={file}
            onChange={(event) => readFile(event.currentTarget)}
          />
        </section>
        <p class="muted">{t("Version {version}", { version: APP_VERSION })}</p>
      </main>
      {backup && (
        <ImportDialog
          current={data.notes.length}
          backup={backup}
          onReplace={() => onImport(backup.data)}
          onClose={() => setBackup(undefined)}
        />
      )}
    </>
  );
}

type DialogProps = {
  current: number;
  backup: Backup<AppSchema>;
  onReplace: () => void;
  onClose: () => void;
};

function ImportDialog({ current, backup, onReplace, onClose }: DialogProps) {
  const dialog = useRef<HTMLDialogElement>(null);
  const title = useRef<HTMLHeadingElement>(null);
  const next = backup.data.notes.length;
  useEffect(() => {
    dialog.current?.showModal();
    // With enlarged text, focusing a button would scroll past the explanation.
    title.current?.focus();
  }, []);
  return (
    <dialog ref={dialog} aria-labelledby="import-title" onClose={onClose}>
      <h2 id="import-title" ref={title} tabIndex={-1}>
        {t("Replace all data?")}
      </h2>
      <p>{t("Backup from {date}", { date: formatDate(backup.exportedAt) })}</p>
      <ul>
        <li>
          {current === 1
            ? t("On this device: 1 note")
            : t("On this device: {count} notes", { count: current })}
        </li>
        <li>
          {next === 1
            ? t("In the backup: 1 note")
            : t("In the backup: {count} notes", { count: next })}
        </li>
      </ul>
      <p>{t("All notes and settings on this device will be replaced. This can't be undone.")}</p>
      <div class="actions">
        <button type="button" onClick={() => dialog.current?.close()}>
          {t("Cancel")}
        </button>
        <button
          type="button"
          class="primary"
          onClick={() => {
            onReplace();
            dialog.current?.close();
          }}
        >
          {t("Replace")}
        </button>
      </div>
    </dialog>
  );
}
