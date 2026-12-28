import "fake-indexeddb/auto";
import { expect, test } from "vitest";
import { type Migration, openDatabase } from "../src/kit/database.ts";

type Schema = { items: { id: string; size?: number } };
const create: Migration = (database) => database.createObjectStore("items", { keyPath: "id" });
const name = () => crypto.randomUUID();

test("stores, replaces and deletes records", async () => {
  const database = await openDatabase<Schema>(name(), [create]);
  await database.put("items", { id: "a", size: 1 });
  await database.put("items", { id: "a", size: 2 });
  await database.put("items", { id: "b" });
  expect(await database.read()).toEqual({ items: [{ id: "a", size: 2 }, { id: "b" }] });
  await database.delete("items", "a");
  expect(await database.read()).toEqual({ items: [{ id: "b" }] });
  await database.replace({ items: [{ id: "c" }] });
  expect(await database.read()).toEqual({ items: [{ id: "c" }] });
});

test("runs only the missing migrations and keeps the data", async () => {
  const id = name();
  const first = await openDatabase<Schema>(id, [create]);
  await first.put("items", { id: "a" });
  first.close();
  const second = await openDatabase<Schema>(id, [
    create,
    (_, transaction) => transaction.objectStore("items").put({ id: "b", size: 2 }),
  ]);
  expect(await second.read()).toEqual({ items: [{ id: "a" }, { id: "b", size: 2 }] });
});

test("keeps the old data when a migration fails", async () => {
  const id = name();
  const first = await openDatabase<Schema>(id, [create]);
  await first.put("items", { id: "a" });
  first.close();
  const broken: Migration = (_, transaction) => {
    transaction.objectStore("items").clear();
    throw new Error("broken");
  };
  await expect(openDatabase(id, [create, broken])).rejects.toThrow();
  const again = await openDatabase<Schema>(id, [create]);
  expect(await again.read()).toEqual({ items: [{ id: "a" }] });
});

test("refuses data from a newer version", async () => {
  const id = name();
  (await openDatabase(id, [create, () => {}])).close();
  await expect(openDatabase(id, [create])).rejects.toThrow();
});

test("a failed replacement changes nothing", async () => {
  const database = await openDatabase<Schema>(name(), [create]);
  await database.put("items", { id: "a" });
  const unstorable = { id: "c", size: (() => 1) as unknown as number };
  await expect(database.replace({ items: [{ id: "b" }, unstorable] })).rejects.toThrow();
  expect(await database.read()).toEqual({ items: [{ id: "a" }] });
});

test("steps aside for a newer version, and later writes fail visibly", async () => {
  const id = name();
  const old = await openDatabase<Schema>(id, [create]);
  await openDatabase(id, [create, () => {}]);
  await expect(old.put("items", { id: "a" })).rejects.toThrow();
});
