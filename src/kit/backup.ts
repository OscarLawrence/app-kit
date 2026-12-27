import type { Contents, Schema } from "./database.ts";

/** One check per store. TypeScript demands an entry for every store of the schema. */
export type Checks<S extends Schema> = { [K in keyof S]: (value: unknown) => value is S[K] };

export type Backup<S extends Schema> = { exportedAt: string; data: Contents<S> };
export type BackupFormat<S extends Schema> = { app: string; version: number; checks: Checks<S> };
export type ParsedBackup<S extends Schema> =
  { ok: true; backup: Backup<S> } | { ok: false; reason: "invalid" | "newer" };

/** True for an object with exactly these fields, so nothing is imported or dropped unnoticed. */
export function hasExactly<K extends string>(
  value: unknown,
  ...fields: K[]
): value is Record<K, unknown> {
  return (
    typeof value === "object" &&
    value !== null &&
    Object.keys(value).length === fields.length &&
    fields.every((field) => Object.hasOwn(value, field))
  );
}

export function createBackup<S extends Schema>(
  { app, version }: BackupFormat<S>,
  data: Contents<S>,
): string {
  return JSON.stringify({ app, version, exportedAt: new Date().toISOString(), data }, null, 2);
}

/** Checks the whole file without changing anything. */
export function parseBackup<S extends Schema>(
  { app, version, checks }: BackupFormat<S>,
  text: string,
): ParsedBackup<S> {
  const invalid = { ok: false, reason: "invalid" } as const;
  let file: unknown;
  try {
    file = JSON.parse(text);
  } catch {
    return invalid;
  }
  if (typeof file !== "object" || file === null) return invalid;
  if (!("app" in file && "version" in file) || file.app !== app) return invalid;
  // A newer format may look different, so this comes before any other check.
  if (Number.isInteger(file.version) && Number(file.version) > version)
    return { ok: false, reason: "newer" };
  if (file.version !== version || !hasExactly(file, "app", "version", "exportedAt", "data"))
    return invalid;
  const { exportedAt, data } = file;
  if (typeof exportedAt !== "string" || Number.isNaN(Date.parse(exportedAt))) return invalid;
  const stores = Object.keys(checks);
  if (!hasExactly(data, ...stores)) return invalid;
  for (const store of stores) {
    const records = data[store];
    const check = checks[store];
    if (!check || !Array.isArray(records) || !records.every(check)) return invalid;
    if (new Set(records.map(({ id }) => id)).size !== records.length) return invalid;
  }
  return { ok: true, backup: { exportedAt, data: data as Contents<S> } };
}

/** Saves text as a file through the browser's normal download. */
export function downloadFile(name: string, text: string): void {
  const url = URL.createObjectURL(new Blob([text], { type: "application/json" }));
  const link = document.createElement("a");
  link.href = url;
  link.download = name;
  link.click();
  // The browser reads the file after the click, so the address has to stay valid for a while.
  setTimeout(() => URL.revokeObjectURL(url), 60_000);
}
