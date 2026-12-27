import { type BackupFormat, hasExactly } from "../kit/backup.ts";
import type { Contents, Migration } from "../kit/database.ts";

/** Names the database and marks backup files. It must never change once people use the app. */
export const APP_ID = "pwa-app-kit";

export type Note = { id: string; text: string; createdAt: number };
/** A single record with the id "settings". */
export type Settings = { id: string; keepScreenOn: boolean };
export type AppSchema = { notes: Note; settings: Settings };
export type AppContents = Contents<AppSchema>;

export const DEFAULT_SETTINGS: Settings = { id: "settings", keepScreenOn: false };

export const MIGRATIONS: readonly Migration[] = [
  (database) => {
    database.createObjectStore("notes", { keyPath: "id" });
    database.createObjectStore("settings", { keyPath: "id" });
  },
];

const isNote = (value: unknown): value is Note =>
  hasExactly(value, "id", "text", "createdAt") &&
  typeof value.id === "string" &&
  typeof value.text === "string" &&
  Number.isSafeInteger(value.createdAt) &&
  !Number.isNaN(new Date(Number(value.createdAt)).getTime());

const isSettings = (value: unknown): value is Settings =>
  hasExactly(value, "id", "keepScreenOn") &&
  value.id === "settings" &&
  typeof value.keepScreenOn === "boolean";

export const BACKUP: BackupFormat<AppSchema> = {
  app: APP_ID,
  version: 1,
  checks: { notes: isNote, settings: isSettings },
};
