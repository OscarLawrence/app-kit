# Changelog

This project follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).
Versioning rules are in [Releasing](docs/RELEASING.md#versioning).

## Unreleased

### Added

- `new` asks for or accepts the copyright holder, app license and Qt license
  (`--qt-license`). New commands: `license`, `qt-notices`, `source-offer` and
  `relink-kit`.
- Generated apps have an About and licenses view, a German catalog,
  `REPLACING-QT.md`, a Qt terms clause for legal review and, on request, a Linux
  package that carries Qt (`NAK_BUNDLE_QT`).
- The package check covers APK, AAB and iOS bundles and has an `explain` command.

### Changed

- The CLI moved to [App Kit](https://github.com/OscarLawrence/app-kit), which
  serves several kits. Use `app-kit new qt`, `app-kit doctor qt` and
  `app-kit qt <command>`. The skill `make-app` replaces `make-qt-app`.
- `check --release` also requires current Qt notices, `legal_review` and, for
  mobile or static Qt, `relink_url`.
- Debugging, TLS, network information and virtual keyboard plugins are removed
  from deployed packages. Apps that use HTTPS must keep `tls`.

### Removed

- `app-kit-for-qt`, `make-qt-app`, `tools/build-cli.sh` and the `cli.yml`
  workflow. The executables of earlier releases keep working.

## 0.2.0 - 2026-12-26

Maintenance release. See the [release notes](docs/RELEASE_NOTES.md) for what is
supported, the upgrade note and the known limitations.

### Changed

- The toolkit header `document.h` is now `document_io.h`. It no longer collides
  with an app file named `Document.h` on macOS and Windows. Existing apps that
  include it must change the include name.
- The pinned `actions/checkout` (v5.1.0) and `actions/upload-artifact` (v6.0.0)
  actions now run on Node.js 24. `ilammy/msvc-dev-cmd` stays on v1.13.0 because
  it has no newer release.

### Fixed

- All window tests and the generated template now allow the intermittent Qt
  offscreen animation timer warning, as Image Converter already did.

## 0.1.0 - 2026-12-26

First public version. See the [release notes](docs/RELEASE_NOTES.md) for what is
supported.

### Added

- `app-kit-for-qt`, a single Go executable with `new`, `install-skill`,
  `doctor`, `verify-snapshot` and `version` (also `--version`).
- Desktop project generation for Linux, macOS and Windows with packaging,
  licensing checks and CI, and optional Android and iOS targets.
- A pinned, vendored toolkit and the `make-qt-app` agent skill.
- Focus, Markdown and Image Converter reference applications.

### Changed

- Reinstalling the skill over an existing copy now says how to upgrade.

### Fixed

- A Windows checkout no longer changes line endings in sources the CLI embeds.
- Image Converter clipped format names in compact windows.
- An intermittent Image Converter window test failure caused by a Qt animation
  timer warning.
