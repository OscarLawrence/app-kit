import { h } from "preact";
import { useEffect, useRef, useState } from "preact/hooks";
import { formatDate, t } from "../kit/language.ts";
import type { Note } from "./data.ts";
import { Heading } from "./heading.tsx";

type ListProps = {
  notes: Note[];
  onAdd: () => void;
  onEdit: (note: Note) => void;
  onDelete: (note: Note) => void;
  onSettings: () => void;
};

export function NoteList({ notes, onAdd, onEdit, onDelete, onSettings }: ListProps) {
  return (
    <>
      <header>
        <Heading>{t("Notes")}</Heading>
        <div class="actions">
          <button type="button" onClick={onSettings}>
            {t("Settings")}
          </button>
          {h("app-install", null)}
        </div>
      </header>
      <main>
        {notes.length === 0 && <p class="muted">{t("No notes yet.")}</p>}
        <ul class="notes">
          {notes
            .toSorted((a, b) => b.createdAt - a.createdAt)
            .map((note) => (
              <li key={note.id} class="card">
                <p class="note-text">{note.text}</p>
                <p class="muted">{formatDate(note.createdAt)}</p>
                <div class="actions">
                  <button
                    type="button"
                    aria-label={t("Edit: {text}", { text: note.text })}
                    onClick={() => onEdit(note)}
                  >
                    {t("Edit")}
                  </button>
                  <button
                    type="button"
                    aria-label={t("Delete: {text}", { text: note.text })}
                    onClick={() => onDelete(note)}
                  >
                    {t("Delete")}
                  </button>
                </div>
              </li>
            ))}
        </ul>
        <button type="button" class="primary add" onClick={onAdd}>
          {t("Add note")}
        </button>
      </main>
    </>
  );
}

type EditorProps = {
  note: Note | undefined;
  onSave: (note: Note) => void;
  onCancel: () => void;
};

export function NoteEditor({ note, onSave, onCancel }: EditorProps) {
  const [text, setText] = useState(note?.text ?? "");
  // Fixed for this editor, so saving again after a failure can't create a second note.
  const [identity] = useState(note ?? { id: crypto.randomUUID(), createdAt: Date.now() });
  const field = useRef<HTMLTextAreaElement>(null);
  useEffect(() => field.current?.focus(), []);
  return (
    <>
      <header>
        <h1>{note ? t("Edit note") : t("Add note")}</h1>
      </header>
      <main>
        <form
          onSubmit={(event) => {
            event.preventDefault();
            onSave({ ...identity, text: text.trim() });
          }}
        >
          <label for="text">{t("Note")}</label>
          <textarea
            id="text"
            ref={field}
            rows={5}
            value={text}
            onInput={(event) => setText(event.currentTarget.value)}
          />
          <div class="actions">
            <button type="submit" class="primary" disabled={text.trim() === ""}>
              {t("Save")}
            </button>
            <button type="button" onClick={onCancel}>
              {t("Cancel")}
            </button>
          </div>
        </form>
      </main>
    </>
  );
}
