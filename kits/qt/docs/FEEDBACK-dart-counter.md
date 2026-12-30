# Feedback from the dart counter

Date: 2026-12-30. App: `qt/` in the darts repository, made with `app-kit new qt` from commit `97e0d64`. It has every
feature of the web version: seven screens, bots, statistics, backups, English and German.

**How this was checked:** on Omarchy x86-64 with Qt 6.12.1. Tests of rules and storage, window tests that click through
whole matches, pictures of every page at 380 and 900 px, a native Wayland window, and `makepkg` with its tests. Screen
readers, file dialogs, macOS, Windows, phones and the CI were not checked. "Seen" means observed, "read" means found in
the code.

## Verdict

The base holds: theme, window, `atomicSave`, `readDocument`, translations, packaging and the strict window test all
worked without changes to the kit. What is missing is the layer above: every control, card, field and dialog had to be
written before the first screen.

## Problems, most important first

1. **Packages can lose their translations without a warning (seen).** The generated PKGBUILD and CI don't install
   `qt6-tools`. Without it the build prints one status line and continues in English only. Add it to `makedepends` and
   to the CI, and make the `package` preset fail when a catalog can't be built.
2. **An app inside a bigger repository is not supported (read).** GitHub ignores `.github/workflows` in a subfolder, so
   nothing runs. `prepare-arch` packs only the app's folder, so tests that use files next to it fail. The generated
   workflow also carries the steps that build the kit itself. Let the generator write a workflow for the app alone,
   with its folder as a value.
3. **No controls (seen).** The app needed `ActionButton`, `Card`, `Field`, `Options`, `Heading`, `Paragraph`,
   `ValueRow` and `Question`, about 400 lines. Button with focus ring, labelled field and confirm dialog are the ones
   every app needs. The versions in the app are a start.
4. **`AdaptivePage` scrolls only to a text cursor (read).** Tabbing to a button below the fold leaves it out of view.
   The app adds this in `PageFrame.qml`. It belongs in the kit.
5. **No example of storage (read).** `atomicSave` exists, but not what surrounds it: a lock against a second window,
   "show the new state only once it is stored", damaged data that is kept, and a backup. See `Store` and
   `Counter::change` in the app.
6. **`--capture` shows only the first page (seen).** Pictures of the other pages found four layout mistakes that no test
   noticed. The app takes them in its window tests. A capture that can start at a named page would be better.
7. **No way to keep the screen on (read).** The app says so in its settings.

## Small things

- The package check takes a picture of 520x360. An app with a larger minimum height fails it on every system, with only
  "did not create a PNG capture" as the reason (seen in CI). Use the app's own minimum size.
- `Theme` has no documented way to set the app's own colors, so the app looks like the kit and not like its web version.
- The starter's German file has no entry for "Unexpected positional arguments."
- The PKGBUILD lists `MIT` twice if the app uses MIT, too.
- `%1` placeholders can't share translations with the web kit, which uses names like `{name}`. A small `fill` helper
  solved it.

## What worked and should stay

- A window test that fails on any Qt warning. It found a layout loop at once.
- `qmllint` as a target. It is clean for the whole app.
- Checking the licenses as part of the package.

## Kit follow-up

| Feedback | Result |
| --- | --- |
| Translations lost in packages | `qt6-tools` is in the PKGBUILD's `makedepends` and in the generated CI. The `package` preset and the PKGBUILD set `NAK_REQUIRE_TRANSLATIONS`, which stops the configuration when LinguistTools are missing. Development builds still work without them. `app-kit doctor qt` looks for `lrelease`. |
| German "Unexpected positional arguments." | The entry is there, but the message still appears in English: `main` checks the arguments before it loads a language (read). |
| `MIT` listed twice | Listed once when the app uses MIT. |
| No example of storage | `nak::Store` in the toolkit locks the data, saves atomically and keeps files it can't read. Its `change` edits a copy, stores it and only then keeps it. The starter is a checklist that uses it, with a versioned backup that is checked before it replaces anything. |
| No controls | The toolkit's QML module has `ActionButton`, `TextInputField`, `Card`, `Notice`, `ConfirmDialog` and `FocusRing`, and the starter uses them. |
| `AdaptivePage` only follows a text cursor | It also brings a control into view that gets the focus from the keyboard. A click doesn't scroll. |
| No pictures of every page | `PICTURES=<folder> ctest --preset dev` draws each page and dialog offscreen, 360 pixels wide in German and 900 wide in English. |
| The workflow builds the kit, too | A new app gets a workflow for itself alone. The kit's own steps are only in the workflow of App Kit. |
| An app in a subfolder | Move the workflow to the root of the repository and set `APP` in it. `prepare-arch` packs the whole repository and tells the PKGBUILD where the app is, so its tests find the files next to it. |
| No way to keep the screen on | Not added, see below. |

Verified on 2026-12-30 with a fresh app on Omarchy x86-64 and Qt 6.12.1. With the system's Qt, which has no
LinguistTools here, `dev-make` built and passed its tests, and `package` stopped with the new message. With a Qt SDK that
has them, `package` built, passed its tests and `qmllint`, and a capture with `--language de` showed German. In a clean
Arch container, `makepkg -s` installed `qt6-tools`, built and passed. The changed CI workflow has not run, and macOS and
Windows were not checked.

Storage, on the same host: the starter's tests cover a restart, a second window, a failed save, damaged, empty and newer
data, and eight kinds of wrong backups. File dialogs, Android, iOS, macOS and Windows were not checked.

Controls, on the same host: a starter test tabs through a long list in a 320 x 300 window in both directions, and fails
with the older `AdaptivePage`. A screen reader was not tried.

Pictures, on the same host: all 14 were drawn with the Qt SDK, and the seven narrow German ones were looked at.

Workflow: its Linux steps ran in a clean Arch container, once for an app in the root of a repository and once for an app
in `apps/qt` that needs a file next to its folder. Both passed, with the Arch package. On GitHub, App Kit's own Qt workflow, which
has the same steps, passed on Linux. On Windows, two starter tests failed because they deleted a folder with an open lock
file. They now make saving fail in another way, which has not run on Windows yet. macOS was not checked.

### Keeping the screen on

Qt 6.12.1 has nothing for it in its public headers or QML modules (searched in the SDK). It needs code for each platform:

- **Linux:** ask the desktop portal over D-Bus (`org.freedesktop.portal.Inhibit`, flag 8, "idle"). It needs Qt D-Bus but no
  other library. Tried on Omarchy without an app: the request reached the screen saver service and was released when the
  program ended. Other desktops were not tried.
- **macOS, Windows, Android, iOS:** each has a call for it (`IOPMAssertionCreateWithName`, `SetThreadExecutionState`,
  `FLAG_KEEP_SCREEN_ON`, `idleTimerDisabled`). From their documentation as known, not tried.

A small `nak::ScreenAwake` in the toolkit could hide this. Start with Linux, once an app needs it.
