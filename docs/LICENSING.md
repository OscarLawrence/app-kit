# Licensing

Guidance for people who build and distribute apps with App Kit for Qt.
**This is not legal advice**, and nothing here or in the tooling makes an app
compliant. The detailed analysis is in the [Qt licensing audit](QT_LICENSING_AUDIT.md).

## The kit's own license

App Kit for Qt's code, templates, skill, documentation and placeholder icons are
under the [MIT license](../LICENSE). You may use, change, sell and redistribute
them, including in proprietary apps, if you keep the copyright and permission
notice with copies of the kit's code. MIT covers the kit only: not Qt, other
dependencies or SDKs. A generated app does not inherit it.

## What you decide

`app-kit-for-qt new` asks these when run in a terminal, or takes flags:

```sh
app-kit-for-qt new sample-tool --display-name "Sample Tool" \
  --copyright-holder "Your Name" --license proprietary --qt-license lgpl
```

### 1. Open-source or proprietary app

`--license proprietary` (default, all rights reserved) or `mit`. For another
license replace `LICENSE`, set `app_license` in `licensing/licensing.json` and
update `license=` in the Arch PKGBUILD.

### 2. LGPL or commercial Qt

| | Qt under LGPLv3 (`lgpl`) | Commercial Qt (`commercial`) |
|---|---|---|
| Cost | None | Per developer, from The Qt Company |
| Open-source app | License must be compatible with LGPLv3 and GPLv3 | Possible, see Qt's terms |
| Proprietary app | Possible when users can replace Qt; your terms must allow modifying Qt and reverse engineering to debug that | Possible |
| GPL-only Qt modules | Not for proprietary apps. The check rejects them | Per your commercial license |
| Source offer, relink, Qt notice | Yes, when your package contains Qt | No. Third-party notices remain |

Qt's [open-source FAQ](https://www.qt.io/faq/qt-open-source-licensing) limits
moving a project from open-source to commercial terms, so decide early. The kit
does not require a commercial license.

For a proprietary LGPL app, `new` adds a Qt clause to `LICENSE`. It is a
template: **have a lawyer review it**.

### 3. What each platform allows

| Platform | Does your package contain Qt? | Can a user replace it? |
|---|---|---|
| Linux, system Qt | No | Yes, the system's library |
| Linux, bundled Qt (`-DNAK_BUNDLE_QT=ON`), AppImage, Flatpak | Yes | Copy libraries into the package |
| Windows | Yes | Replace DLLs; store (MSIX) packaging is an open question |
| macOS | Yes | Replace frameworks and re-sign; hardened runtime can block this |
| Android | Yes | Only by rebuilding from a relink kit and re-signing |
| iOS | Yes, linked statically | Only by relinking. No demonstrated compliant path for proprietary apps |

## Who does what

| The kit handles | Stays with you |
|---|---|
| App license file, Qt clause template, Qt notice and license texts | Choosing the licenses; having the terms reviewed |
| `REPLACING-QT.md` and an About view with the notices | Not blocking replaced libraries in your own changes |
| Trimming debugging, networking and virtual keyboard plugins | Adding back what you use |
| Qt third-party notices from the SDK SBOM and Qt sources | Reading them; declaring your own components |
| Source-offer page with checksums and retention guidance | Hosting it under your control and keeping it online |
| Relink kit (script for Ninja builds; object files for Xcode) | Testing it on the target and hosting it |
| Package inventory, SBOM, release check for desktop, APK/AAB and iOS `.app` | Runtime and store terms; patents, trademarks, export rules |

The commands and order are in the generated `THIRD_PARTY.md`, under "Preparing
a release". `app-kit-for-qt license <project>` shows the state and the next
step for each missing item.

### What the check cannot see

It does not test that a replaced library works, that an address still serves the
source, that a relink kit relinks, what is compiled into a binary, or whether
`legal_review` and `reviewed_runtimes` are true. It reads those as statements you
made.

## When to get legal advice

Before selling a proprietary app, publishing through an app store, linking Qt
statically, modifying Qt, using a GPL-only module or distributing on behalf of
others.

## Readiness by platform

Status of the current source on 2026-12-26 (not yet released). "Addressed"
means handled technically by the tooling, not legally cleared.

| Platform | Tested on target | Artifact checked | Licensing tooling | Legal review | Public distribution |
|---|---|---|---|---|---|
| Linux x86-64, system Qt | Yes | Arch package and stage (0.2.0) | Notices, inventory, SBOM | Advisable for proprietary sales | Releases contain no app binaries |
| Linux x86-64, bundled Qt | Sandbox without Qt, offscreen | Stage, `--release` | Notices, source offer, replacement demonstrated | Needed | Not recommended yet |
| Windows x86-64 | Hosted runner (0.2.0) | Not rechecked | Trimming untested on Windows | Needed | Not recommended |
| macOS arm64 | Hosted runner (0.2.0) | Not rechecked | Trimming and re-signing untested on macOS | Needed | Not recommended |
| Android | Emulator and one phone (earlier) | See [verification](DEVELOPMENT.md#milestone-18-verification) | Notices, check; relink kit untested on Android | Needed | Not recommended |
| iOS | Simulator only (earlier) | Not rechecked | Xcode relink kit unverified; static Qt | Needed | Not recommended |

See [verification](DEVELOPMENT.md#milestone-18-verification) for exactly what was
run.

## Open questions

The full list is at the end of
[ADR 0015](decisions/0015-framework-licensing.md#open-legal-questions). In short:
the App Store with statically linked Qt; whether installation information is
owed for app-only mobile distribution; bundled desktop libraries versus supplying
relink material; and Play App Signing or MSIX signing.

## Inventory

| Part | License | Shipped in apps |
|---|---|---|
| Kit code, templates, icons | MIT | Toolkit code yes; generator no |
| Qt runtime modules and plugins (list in the [audit](QT_LICENSING_AUDIT.md#qt-components-in-use)) | LGPL-3.0 chosen; GPL and commercial also offered | Windows, macOS, Android, iOS, bundled Linux: yes |
| Third-party code within Qt | Various, including MPL-2.0 data | With Qt |
| ICU (Linux Qt SDK) | Unicode-3.0 | Bundled Linux |
| Fonts | None bundled | — |
| Linux system libraries | Their own | No; listed in the SBOM comment |
| MSVC and Direct3D runtimes | Microsoft terms | Windows |
| Android C++ runtime, AndroidX, Kotlin | NDK notices; Apache-2.0 | Android |
| NSIS installer stub | zlib/libpng and others ([NSIS license](https://nsis.sourceforge.io/License)) | Windows installer |
| CMake, Ninja, Make, compilers, Go, aqtinstall, XcodeGen, CI actions, Qt Test and Qt build tools | Their own | No, development only |

No Qt source is modified by the kit. No upstream source or assets are imported
([provenance](UPSTREAM_SOURCES.md)).

## Sources

Checked 2026-12-25; terms change, so check again for each release.

- [Qt 6.12 licensing](https://doc.qt.io/qt-6/licensing.html) and
  [LGPL obligations](https://www.qt.io/licensing/open-source-lgpl-obligations).
  Qt states that some store rules may conflict with the LGPL.
- [Apple standard EULA](https://www.apple.com/legal/internet-services/itunes/dev/stdeula/):
  restricts reverse engineering and modification except as open-source license
  terms permit.
- [Apple Developer Program License Agreement](https://developer.apple.com/support/terms/apple-developer-program-license-agreement/),
  section 3.3.4(A)(v): requires complying with FOSS terms and forbids use that
  would subject Apple software to them. Only that part was read.
- [Google Play Developer Distribution Agreement](https://play.google/developer-distribution-agreement.html)
  (effective 2025-09-15, read in a German rendering): the developer needs the
  rights to third-party material, and the agreement takes precedence over the
  developer's EULA. App signing terms were not reviewed.
- Microsoft Store terms were not reviewed.
- [Microsoft Visual C++ redistribution rules](https://learn.microsoft.com/en-us/cpp/windows/redistributing-visual-cpp-files).

## CLI executables

The `app-kit-for-qt` executables contain the Go runtime and standard library and
`golang.org/x/sys` (both BSD-3-Clause), the MIT templates and toolkit snapshot,
and the GPL and LGPL license texts that generated apps ship. `tools/build-cli.sh`
writes the notices and checksums beside them; distribute them together.
