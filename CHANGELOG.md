# Changelog

The newest version here is the current one: CI releases it once it is on `main` and all tests pass. See
[Release](README.md#release).

## Unreleased

### Added

- PWA and Blood web apps include a reusable install button on the main screen, with a browser prompt or browser-specific instructions.

- The `blood` kit: installable web apps (PWA) and optional Linux desktop apps in Blood.
- `app-kit new gpui --display-name` sets the name in the launcher and the window title. Without it, the name is made from
  the slug.

### Changed

- New Qt and GPUI apps start as a small checklist that stores its items. The data is locked against a second window,
  saved atomically and shown only once it is stored. Damaged data is reported and kept, and backups are checked before
  they replace anything.
- New GPUI apps use [gpui-base](https://crates.io/crates/gpui-base) for buttons and text input, and keep what belongs to
  the kit in `src/kit`.
- New Qt and GPUI apps have a button with a visible focus, a labelled text field, a card, a notice and a dialog that asks
  before something is deleted or replaced. Pages scroll to the control that gets the keyboard focus.
- New GPUI apps have tests that click and type in a window that is not on the screen.
- New Qt and GPUI apps can draw a picture of every page without a screen.
- New GPUI apps are in English and German, follow the desktop's language, and get a GitHub workflow that tests and
  packages them.
- The GitHub workflow of new Qt apps no longer has the steps that build the kit. It and the Arch package also work for an
  app in a subfolder of a repository.
- The kits moved from their own repositories into `kits/`.
- New PWA and Blood web apps check every downloaded file against the build, so a half-finished deployment is never
  installed. Hosts must serve the files unchanged.
- New Qt apps: the `package` preset and the Arch package fail when Qt's LinguistTools are missing, instead of silently
  shipping without translations. `app-kit doctor qt` looks for the tools.
- New Blood apps save the checklist locally, offer offline updates with consent, follow web system appearance,
  and include backups, German labels, a browser wake lock, and unit and browser tests.

### Fixed

- Arch packages of new Qt, GPUI and Blood apps name the GCC runtime libraries they use instead of `gcc-libs`, which Arch
  split up and no longer installs everywhere.
- New Qt apps: the Arch package and the CI install `qt6-tools`, so the translations are built.
- New Qt and GPUI apps under the MIT license name it once in the PKGBUILD.
- New GPUI apps: the first build no longer reorders `Cargo.lock`. A slug that is also the name of a crate the app uses,
  such as `serde`, is refused, because it could not be built with `--locked`.

## 0.1.1

### Changed

- New web apps: `npm run icons` takes any picture, adds the manifest's background color and leaves room for the shapes
  that Android cuts. Only `icons/icon.svg` needs replacing.
- New web apps: the browser test steps of the notes example are in `e2e/notes.ts`, so `e2e/fixtures.ts` needs no edits.

### Fixed

- New web apps: the browser tests can serve SVG files.

## 0.1.0

The first release of the shared command line for the web, Qt and GPUI kits: `new`, `doctor`, `install-skill` and the
Qt licensing commands.
