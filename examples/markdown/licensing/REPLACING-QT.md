# Running this application with your own Qt

This application uses Qt under the GNU Lesser General Public License version 3.
You may modify Qt and run the application with your interface-compatible build.

The source of the Qt in this package, and the relink kit where one is needed,
are offered at the addresses in `licensing.json` beside this file
(`qt_source_url`, `relink_url`). The Qt version is `qt_version` in
`build-info.json`.

## Build Qt

Unpack the offered `qtbase` source, and the other modules you change, then
build each with the same major and minor version as `build-info.json`:

```sh
mkdir build && cd build
/path/to/qtbase-source/configure -release -prefix /path/to/my-qt
cmake --build . --parallel && cmake --install .
# Then, for each other module, in this order: qtshadertools (needed to build
# Qt Quick), qtdeclarative, then qtsvg and the rest:
/path/to/my-qt/bin/qt-configure-module /path/to/module-source
cmake --build . --parallel && cmake --install .
```

Use a new build directory for each module. Without `qtshadertools`,
`qtdeclarative` builds without error but leaves out Qt Quick: check that your
prefix has `libQt6Quick` before going on.

**If you replace `qtbase`, rebuild every other module in the package with it**
(for example `qtdeclarative` and then `qtsvg`): they use private interfaces of
`qtbase`, which change with its configuration. To replace only a module that
nothing else was built against, such as `qtsvg`, you may instead run
`qt-configure-module` from an installed Qt of the same version.

## Replace the libraries

Work on a copy of the package. Keep the file names the package already uses.

- **Linux package that carries Qt:** copy your `lib/libQt6Name.so.6` over the
  file of the same name in the package's `lib/`, following links with `cp -L`.
  Replace plugins in `plugins/` and `qml/` the same way.
- **Linux package using the system's Qt:** install or point
  `LD_LIBRARY_PATH` at your Qt.
- **Windows:** copy your `Qt6Name.dll` files over those beside the application
  in `bin/`, and plugin DLLs over those of the same name.
- **macOS:** replace the framework or plugin inside
  `Name.app/Contents/Frameworks` or `PlugIns`, then sign the bundle again for
  your own computer: `codesign --force --deep --sign - Name.app`.
- **Android and iOS:** the system does not let you swap libraries in an
  installed app. Build a new package from the relink kit offered at
  `relink_url`, following its instructions, and sign it with your own key.

The application does not check the integrity of its libraries and its terms do
not forbid these changes.
