/** Record type of each object store. Every record is stored under its own id. */
export type Schema = Record<string, { id: string }>;
export type Contents<S extends Schema> = { [K in keyof S]: S[K][] };

/** Changes the database by one version. Never edit one that has been released, add another. */
export type Migration = (database: IDBDatabase, transaction: IDBTransaction) => void;

export class Database<S extends Schema> {
  readonly #connection: IDBDatabase;

  constructor(connection: IDBDatabase) {
    this.#connection = connection;
  }

  /** Reads every store in one transaction. */
  async read(): Promise<Contents<S>> {
    const requests: [string, IDBRequest][] = [];
    await this.#run("readonly", (transaction) => {
      for (const name of transaction.objectStoreNames)
        requests.push([name, transaction.objectStore(name).getAll()]);
    });
    return Object.fromEntries(requests.map(([name, { result }]) => [name, result])) as Contents<S>;
  }

  put<K extends keyof S & string>(store: K, record: S[K]): Promise<void> {
    return this.#run("readwrite", (transaction) => transaction.objectStore(store).put(record));
  }

  delete(store: keyof S & string, id: string): Promise<void> {
    return this.#run("readwrite", (transaction) => transaction.objectStore(store).delete(id));
  }

  /** Replaces everything, or changes nothing if any part fails. */
  replace(contents: Contents<S>): Promise<void> {
    return this.#run("readwrite", (transaction) => {
      for (const name of transaction.objectStoreNames) {
        const store = transaction.objectStore(name);
        store.clear();
        for (const record of contents[name] ?? []) store.put(record);
      }
    });
  }

  close(): void {
    this.#connection.close();
  }

  /** Resolves only once the transaction is complete, so a resolved write is a stored write. */
  async #run(
    mode: "readonly" | "readwrite",
    action: (transaction: IDBTransaction) => void,
  ): Promise<void> {
    const transaction = this.#connection.transaction(this.#connection.objectStoreNames, mode, {
      durability: "strict",
    });
    const { promise, resolve, reject } = Promise.withResolvers<void>();
    transaction.oncomplete = () => resolve();
    transaction.onabort = () => reject(transaction.error ?? new Error("Transaction aborted"));
    try {
      action(transaction);
    } catch (error) {
      reject(error);
      transaction.abort();
    }
    await promise;
  }
}

/** The schema version is the number of migrations. Data from a newer app version is refused. */
export function openDatabase<S extends Schema>(
  name: string,
  migrations: readonly Migration[],
): Promise<Database<S>> {
  const { promise, resolve, reject } = Promise.withResolvers<Database<S>>();
  const request = indexedDB.open(name, migrations.length);
  let failed = false;
  request.onupgradeneeded = ({ oldVersion }) => {
    const { result, transaction } = request;
    if (transaction)
      for (const migrate of migrations.slice(oldVersion)) migrate(result, transaction);
  };
  request.onblocked = () => {
    failed = true;
    reject(new Error("Another window still uses the previous version of the database"));
  };
  request.onerror = () => reject(request.error);
  request.onsuccess = () => {
    const connection = request.result;
    // Lets a newer version in another window migrate. Writes from this window then fail visibly.
    connection.onversionchange = () => connection.close();
    if (failed) connection.close();
    else resolve(new Database<S>(connection));
  };
  return promise;
}

/** Asks the browser not to delete the data when space runs short. */
export async function persistStorage(): Promise<boolean> {
  if (!navigator.storage?.persist) return false;
  return (await navigator.storage.persisted()) || navigator.storage.persist();
}
