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
