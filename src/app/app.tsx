import { useEffect, useRef, useState } from "preact/hooks";
import { type Database, persistStorage } from "../kit/database.ts";
import { t } from "../kit/language.ts";
import { createWakeLock } from "../kit/wake-lock.ts";
import { type AppContents, type AppSchema, DEFAULT_SETTINGS, type Note } from "./data.ts";
import { NoteEditor, NoteList } from "./notes.tsx";
import { SettingsPage } from "./settings.tsx";
import { UpdateNotice } from "./update-notice.tsx";

/** Kept in the browser history, so the phone's back button leads back to the list. */
type View = { name: "list" } | { name: "editor"; id?: string } | { name: "settings" };

const LIST: View = { name: "list" };
const currentView = (): View => history.state ?? LIST;
const keepScreenOn = createWakeLock();

type Props = { database: Database<AppSchema>; initial: AppContents };

export function App({ database, initial }: Props) {
  const [view, setView] = useState(currentView);
  const [data, setData] = useState(initial);
  const [deleted, setDeleted] = useState<Note>();
  const [message, setMessage] = useState<string>();
  const [error, setError] = useState<string>();
  const leaving = useRef(false);
  const undoButton = useRef<HTMLButtonElement>(null);
  const settings = data.settings[0] ?? DEFAULT_SETTINGS;

  const clearNotices = () => {
    setDeleted(undefined);
    setMessage(undefined);
    setError(undefined);
  };

  useEffect(() => {
    const follow = () => {
      leaving.current = false;
      clearNotices();
      setView(currentView());
    };
    addEventListener("popstate", follow);
    return () => removeEventListener("popstate", follow);
  }, []);

  useEffect(() => {
    keepScreenOn(settings.keepScreenOn);
  }, [settings.keepScreenOn]);

  // The button that had the focus is gone with the note.
  useEffect(() => {
    if (deleted) undoButton.current?.focus();
  }, [deleted]);

  const open = (next: View) => {
    clearNotices();
    history.pushState(next, "");
    setView(next);
  };
  /** Does nothing if the person has already gone back, because one step more would leave the app. */
  const back = () => {
    if (!history.state || leaving.current) return;
    leaving.current = true;
    history.back();
  };

  /** Shows the new state only after it is stored, and says so if storing failed. */
  async function store(
    write: Promise<void>,
    change: (data: AppContents) => AppContents,
  ): Promise<boolean> {
    clearNotices();
    try {
      await write;
    } catch (cause) {
      console.error(cause);
      setError(
        t("This wasn't saved. Try again. If that doesn't help, close the app and open it again."),
      );
      return false;
    }
    setData(change);
    persistStorage().catch(console.error);
    return true;
  }

  const without = (notes: Note[], id: string) => notes.filter((note) => note.id !== id);
  const saveNote = (note: Note) =>
    store(database.put("notes", note), (data) => ({
      ...data,
      notes: [...without(data.notes, note.id), note],
    }));

  async function deleteNote(note: Note) {
    if (
      await store(database.delete("notes", note.id), (data) => ({
        ...data,
        notes: without(data.notes, note.id),
      }))
    )
      setDeleted(note);
  }

  async function undo(note: Note) {
    if (await saveNote(note)) document.querySelector("h1")?.focus();
    else setDeleted(note);
  }

  return (
    <>
      <UpdateNotice busy={view.name === "editor" || deleted !== undefined} />
      {view.name === "list" && (
        <NoteList
          notes={data.notes}
          onAdd={() => open({ name: "editor" })}
          onEdit={({ id }) => open({ name: "editor", id })}
          onDelete={deleteNote}
          onSettings={() => open({ name: "settings" })}
        />
      )}
      {view.name === "editor" && (
        <NoteEditor
          note={data.notes.find(({ id }) => id === view.id)}
          onSave={async (note) => {
            if (await saveNote(note)) back();
          }}
          onCancel={back}
        />
      )}
      {view.name === "settings" && (
        <SettingsPage
          data={data}
          settings={settings}
          onChange={(next) =>
            store(database.put("settings", next), (data) => ({ ...data, settings: [next] }))
          }
          onImport={async (next) => {
            if (await store(database.replace(next), () => next)) setMessage(t("Backup loaded."));
          }}
          onError={(text) => {
            clearNotices();
            setError(text);
          }}
          onBack={back}
        />
      )}
      <div class="messages">
        <div role="alert">
          {error && (
            <div class="notice error">
              <p>{error}</p>
              <button type="button" onClick={() => setError(undefined)}>
                {t("Close")}
              </button>
            </div>
          )}
        </div>
        <div role="status">
          {deleted && (
            <div class="notice">
              <p>{t("Note deleted.")}</p>
              <button type="button" ref={undoButton} onClick={() => undo(deleted)}>
                {t("Undo")}
              </button>
            </div>
          )}
          {message && (
            <div class="notice success">
              <p>{message}</p>
              <button type="button" onClick={() => setMessage(undefined)}>
                {t("Close")}
              </button>
            </div>
          )}
        </div>
      </div>
    </>
  );
}
