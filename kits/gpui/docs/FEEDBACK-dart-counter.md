# Feedback from the dart counter

Date: 2026-12-30. App: `gpui/` in the darts repository, made with `app-kit new gpui` from commit `97e0d64`. It has every
feature of the web version: seven screens, bots, statistics, backups, English and German.

**How this was checked:** on Omarchy x86-64 with GPUI 0.3.0. Tests of rules and storage, window tests that click through
whole matches, pictures of every page at 380 and 900 px, and a native Wayland window. Screen readers, file dialogs, the
Arch package of this app and the CI were not checked. "Seen" means observed, "read" means found in the code.

## Verdict

GPUI carries a real app, but the starter stops after opening a window. Text fields, dialogs, storage, languages and
tests with a window all had to be found or written first.

## Problems, most important first

1. **No controls, and no hint where to get them (seen).** GPUI has no text field. `gpui-base` 1.1.0 uses the same GPUI
   version and brings button, field, dialog and focus handling without a look of its own. Recommend it, or use it in the
   starter. It needs `gpui_base::init` and `Root` as the first view, or Tab and the dialog's focus don't work.
2. **Text is invisible to screen readers by default (read).** Plain strings have no accessible name. `text!` and
   `role`/`aria_label` do. The starter should show this, because nothing warns about it.
3. **No storage (seen).** The contract demands that data is never lost silently. The app has a store with a lock, atomic
   saves, damaged data that is kept, and backups. `src/store.rs` is a good start for the kit.
4. **No test with a window (seen).** `TestAppContext` can click and type. Two traps: a button reacts to the release of a
   key, which `simulate_keystrokes` doesn't send, and something outside the visible area can't be clicked.
5. **No pictures (seen).** `HeadlessAppContext` with the wgpu renderer draws pages without a screen. The app does this in
   `src/ui/screenshots.rs`. It found labels running out of the window that no test noticed.
6. **No languages (seen).** The app has a table and a test that every text has a translation.
7. **No CI (read).** The Qt kit generates one, this kit doesn't.
8. **No way found to keep the screen on (read).**

## Small things

- The palette has six colors. Surface, border, danger and focus are missing.
- Long words push a flex row out of the window unless the items get `min_w_0`. A shared button should have it.
- `app-kit new gpui` has no `--display-name`, so the launcher shows `dart-counter`.
- The generated `Cargo.lock` changes on the first build without `--locked`.
- The PKGBUILD lists `MIT` twice if the app uses MIT, too.

## Suggested order

1. Controls with `gpui-base`, accessible names and a full palette.
2. Storage and a window test in the starter.
3. Pictures, languages, CI.

## Kit follow-up

| Feedback | Result |
| --- | --- |
| No `--display-name` | Added. It sets the launcher entry, the window title and the text in the window. |
| `Cargo.lock` changes on the first build | The generator renamed the kit's entry in place, but Cargo sorts entries by name and moved it. The generator now sorts it. A slug that is also the name of a crate in the lockfile, such as `serde`, could never be built with `--locked`, so it is refused. |
| `MIT` listed twice | Listed once when the app uses MIT. |
| No storage | `src/kit/store.rs` locks the data, saves atomically and keeps files it can't read. Its `change` edits a copy, stores it and only then keeps it. The starter is a checklist that uses it, with a versioned backup that is checked before it replaces anything. |
| Two generators | The older one in this kit is gone. `app-kit new gpui` is the only one, and `scripts/verify-generated-app.sh` uses it. |
| No controls | The kit uses gpui-base 1.1.0. `src/kit/widgets.rs` has a button, checkbox, labelled field, card, notice, confirm dialog and a page that follows the keyboard focus. |
| Text is hidden from screen readers | `label` and `heading` give text a name, and every control has one. |
| The palette is too small | It has colors for surfaces, borders, focus, success and danger. A test checks their contrast in light and dark. |
| No test of the window | `src/ui/tests.rs` clicks, types and presses keys in a window that is not on the screen. |
| No pictures of every page | `cargo test pictures -- --ignored` draws each page and dialog without a window, on Linux with a graphics driver. |
| No languages | English and German, following the desktop. `src/german.rs` has the translations, and a test finds every text in the sources without one. |
| No CI | A new app gets a workflow that tests it, draws every page and builds the Arch package. For an app in a subfolder, move it to the root of the repository and set `APP` in it. |
| No way found to keep the screen on | Not added, see below. |

Verified on 2026-12-30 with a fresh app on Omarchy x86-64 and Rust 1.100.1: build and test without `--locked` left
`Cargo.lock` unchanged, `makepkg` built and tested the package, and Hyprland reported a native Wayland window titled
`Sample Näme`.

Storage, on the same host: unit tests cover a restart, a second window, a failed save, damaged and newer data, and wrong
backups. Two running copies of the app were native Wayland windows, and the second one refused to open the data. File
dialogs were not checked.

Controls, on the same host: the window tests cover adding, ticking, deleting, a failed save, restoring, and using only the
keyboard. They found that gpui-base closes a dialog on Enter even when another button has the focus. The kit turns that
off, but Dart Counter, which uses the same dialog, was not checked for it. A screen reader was not tried.

Pictures, on the same host: all 12 were drawn, and the six narrow ones were looked at, in English.

Languages, on the same host: the narrow pictures are now in German. They showed "wiederherstellen" broken inside the word,
so the two backup buttons now go below each other when they need the room.

Workflow: its steps ran in a clean Arch container for an app in `apps/gpui`: tests, pictures with a software driver, and the
Arch package. The first run found that the window tests fail in release builds, because GPUI records where things are only
in debug builds. The package now leaves them out. The workflow has not run on GitHub.

### Keeping the screen on

The finding is only half right: GPUI 0.3.0 has `App::prevent_idle_sleep`, but it keeps the computer awake, not the screen.
On Linux it asks the desktop portal only not to suspend, and on macOS and Windows it asks for the system and not for the
display (read in the source). On Omarchy, that request never reached the screen saver service. The same portal request
with the flag for "idle" did, and was released when the program ended (tried without an app).

So it is possible on Linux with `ashpd`, which GPUI already brings, and `InhibitFlags::Idle`. Other desktops were not
tried.
