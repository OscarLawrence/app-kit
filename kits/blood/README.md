# Blood App Kit

An App Kit starter for local-first apps in Blood. A generated app is an installable web app (PWA). The same
Blood view can also build as a native Linux desktop binary.

The app in this repository is a working example. App Kit copies it and replaces the identity strings. The kit
ships Blood's browser host files in `web/js/` and `web/ui.wgsl`, because the installed Blood toolchain does not
include them.

## Structure

- `package.blood` and `package.lock`: toolchain pin `0.0.25`, `ui` and `ui.web` packages, locked contents.
- `src/view.blood`: the shared checklist view (`Model`, `Msg`, `draw`, `on`).
- `src/web.blood`: the Wasm export wrapper that the browser host calls.
- `src/desktop.blood`: the optional native entry with `ui.run`.
- `web/`: the PWA shell, manifest, service worker, icons, vendored host JavaScript and shader.
- `scripts/`: `build-web.sh` and `build-native.sh`.
- `packaging/arch/`: PKGBUILD and desktop entry for the native binary.
- `README.md.in`: the generated app's README, with `@NAME@`.

## Verify

```sh
export PATH="$HOME/.blood/bin:$PATH"
blood check
bash scripts/build-web.sh
bash scripts/build-native.sh
```

Serve `dist/` on localhost and open it in a browser. Run the native binary from a desktop session.

## Identity strings

`app-kit new blood` replaces these exact strings, with a count check:

- `blood-app-kit`: package name, `APP_ID` in `web/sw.js`, PKGBUILD `pkgname`, desktop `Exec`, and the desktop
  file name.
- `Blood App Kit`: page title, manifest name and short name, desktop window title, desktop entry name.
- `A local-first starter app in Blood`: manifest description.
