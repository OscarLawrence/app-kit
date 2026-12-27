import { expect, test } from "vitest";
import { type AppContents, BACKUP } from "../src/app/data.ts";
import { createBackup, parseBackup } from "../src/kit/backup.ts";

const data: AppContents = {
  notes: [{ id: "a", text: "Äpfel", createdAt: 1 }],
  settings: [{ id: "settings", keepScreenOn: true }],
};
const parse = (value: unknown) =>
  parseBackup(BACKUP, typeof value === "string" ? value : JSON.stringify(value));
const file = JSON.parse(createBackup(BACKUP, data));

test("reads back what it wrote", () => {
  expect(parse(file)).toEqual({ ok: true, backup: { exportedAt: file.exportedAt, data } });
});

test("recognises a newer format, whatever else it contains", () => {
  expect(parse({ app: BACKUP.app, version: 2, other: 1 })).toEqual({ ok: false, reason: "newer" });
});

const note = data.notes[0];
test.each<[string, unknown]>([
  ["an empty file", ""],
  ["a truncated file", JSON.stringify(file).slice(0, -20)],
  ["null", null],
  ["a list", []],
  ["another app", { ...file, app: "other" }],
  ["an unknown old format", { ...file, version: 0 }],
  ["a format version that is text", { ...file, version: "2" }],
  ["an invalid date", { ...file, exportedAt: "yesterday" }],
  ["an additional field", { ...file, extra: 1 }],
  ["a missing store", { ...file, data: { notes: [] } }],
  ["an unknown store", { ...file, data: { ...data, other: [] } }],
  ["a store that isn't a list", { ...file, data: { ...data, notes: {} } }],
  [
    "a record with a wrong type",
    { ...file, data: { ...data, notes: [note, { ...note, text: 1 }] } },
  ],
  ["a record with an unknown field", { ...file, data: { ...data, notes: [{ ...note, x: 1 }] } }],
  ["an impossible date", { ...file, data: { ...data, notes: [{ ...note, createdAt: 9e15 }] } }],
  ["the same id twice", { ...file, data: { ...data, notes: [note, note] } }],
])("refuses %s", (_, value) => {
  expect(parse(value)).toEqual({ ok: false, reason: "invalid" });
});
