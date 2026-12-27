# Licensing and third-party components

Practical guidance, **not legal advice**. No tool here makes an app compliant.

## Your decisions

| Decision | Where it is recorded | Choices |
|---|---|---|
| License of your app | `LICENSE`, `app_license` | `LicenseRef-Proprietary`, `MIT`, or another SPDX identifier |
| License under which you use Qt | `qt_license` | `LGPL-3.0-only` (free, with duties) or `LicenseRef-Qt-Commercial` (bought from The Qt Company) |
| Who holds the copyright | `copyright_holder` and `LICENSE` | Your name or company |

The fields are in `licensing/licensing.json`.

- **Open-source app, LGPL Qt:** your license must be compatible with LGPLv3 and
  GPLv3. The duties below still apply when your package contains Qt.
- **Closed-source app, LGPL Qt:** possible when users can replace Qt. Keep the
  Qt clause in `LICENSE` and have a lawyer review it. Do not link Qt statically
  without advice.
- **Commercial Qt:** the LGPL duties for Qt fall away; third-party notices and
  runtime terms remain. Qt limits moving an open-source project to commercial
  terms, so ask The Qt Company early.

`cmake -P packaging/licenses.cmake -- explain` (or `app-kit-for-qt license`)
shows the recorded state and the next step for everything still missing. Add
`--stage <directory>` to the CLI command, or the directory after `explain`, to
check a particular package.

## Components

| Component | License | Conveyed by your package |
|---|---|---|
| Qt Core, Gui, Qml, Quick, Quick Controls, Svg and their plugins | As recorded in `qt_license` | Windows, macOS, Android, iOS, bundled Linux: yes. Linux system packages: no |
| Third-party code inside Qt | Various, see `licensing/qt-third-party` | With Qt |
| Vendored toolkit in `third_party/native-app-kit` | [MIT](third_party/native-app-kit/LICENSE) | Yes, compiled into the app |
| Placeholder `app/icon.svg`, `.icns`, `.ico` | [MIT](third_party/native-app-kit/LICENSE) | Yes, until you replace them |
| MSVC and Direct3D runtime files | Microsoft terms | Windows |
| C++ runtime, AndroidX, Kotlin | NDK notices, Apache-2.0 | Android |

Add every library, font, icon or other asset you introduce, both here and in
the `third_party` list of `licensing/licensing.json`:

```json
{"name": "Example", "version": "1.0", "license": "MIT", "files": ["bin/example.dll"]}
```

`files` holds patterns relative to the package root for files you ship
separately. The in-app About view lists these entries.

## What the kit does and what you do

| The kit | You |
|---|---|
| Ships license texts, notices and `REPLACING-QT.md` in packages, and shows them in the About view | Keep the holder, licenses and component list correct |
| Removes debugging, networking and virtual keyboard plugins (`NAK_TRIM_PLUGINS` in `CMakeLists.txt`) | Put back what your app uses, such as `tls` |
| Writes Qt's third-party notices from the SDK's SBOM and Qt's sources | Read them |
| Makes a source-offer page and a relink kit | Host them, keep them available, record the addresses |
| Inventories packages, writes an SPDX SBOM, fails on unknown or GPL-only files | Read the Microsoft, Android and store terms; get legal review |

## Preparing a release

With your app staged in `out/stage`:

1. Get the sources of **exactly** the Qt you ship: the archives for every
   module you package (`qtbase`, `qtdeclarative`, `qtsvg`, `qttranslations`, `qtshadertools`, which
   is needed to build Qt Quick, and
   any other), from the same version, plus your changes. Unpack them in one
   directory.
2. Write the notices, then build and stage again so the package carries them:

   ```sh
   app-kit-for-qt qt-notices --stage out/stage --qt <Qt SDK directory> --qt-source <unpacked sources>
   # A two-ABI Android package: unzip the APK, pass both SDKs as --qt a,b.
   ```

3. Make the source offer from the archives, host the new directory, and record
   its address in `qt_source_url`:

   ```sh
   app-kit-for-qt source-offer --sources <archives> --output out/source-offer \
     --app "My App" --app-version 1.0 --contact you@example.com
   ```

4. For Android, iOS or a static Qt, users cannot swap libraries. Make a relink
   kit from the release build, test it, host it and set `relink_url`:

   ```sh
   app-kit-for-qt relink-kit --build <build directory> --qt <Qt SDK directory> --output out/relink-kit
   ```

   The Ninja kit relinks with a script. The Xcode kit only collects the object
   files and instructions, and you must verify it on a Mac. Make either kit from a
   build on Linux or macOS; `relink-kit` does not run on Windows.
5. Read the runtime terms named by the check and list them in
   `reviewed_runtimes`: `msvc-runtime`, `graphics-runtime`, `ndk-runtime`,
   `android-libraries`.
6. Have the result reviewed and record who and when in `legal_review`.
7. Check every package you ship:

   ```sh
   cmake -P packaging/licenses.cmake -- check out/stage --release --sbom out/sbom.spdx.json
   cmake -P packaging/licenses.cmake -- check path/to/app.apk --release
   ```

   An iOS `.app` directory is checked the same way. In staged packages the
   toolkit license and manifest are named `NativeAppKit-LICENSE` and
   `NativeAppKit-manifest.json`.

### Linux packages

A package that uses the system's Qt (the Arch recipe) does not convey Qt. One
that carries its own Qt does; build it against a Qt SDK with
`-DNAK_BUNDLE_QT=ON`, and test that it starts on a machine without Qt.

## Get legal advice

Before selling a closed-source app, using an app store, linking Qt statically,
modifying Qt, using a GPL-only module or distributing for someone else. Open
questions include App Store terms with a statically linked Qt, whether
installation information is owed for mobile apps, and store app signing.

A passing check is not legal clearance. It does not test that a user can
replace Qt, review store terms, check that an address still serves the source,
or see libraries compiled into a binary.
