
## Android and iOS packages

Mobile packages carry Qt itself, include the notices (Android
`assets/licenses/`, iOS `licenses/`) and show them in the About view. Check an
APK, AAB or iOS `.app` with `packaging/licenses.cmake`, and follow "Preparing a
release" above: write the Qt notices from the *target* SDK and provide a relink
kit, because users cannot swap libraries inside an installed app.

Android also adds the NDK C++ runtime and AndroidX libraries. Qt for iOS is
linked statically; whether a closed-source app can meet the LGPL on the App
Store is an open legal question. Pass `--static-modules` to `qt-notices` to name
the modules a static build links.
