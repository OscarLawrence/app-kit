# App starter

Read `README.md` first.

- `src/view.blood` holds the `Model`, the `Msg` enum, `draw` and `on`. Both the web build and the native build
  use this one view. Edit this file to change the app.
- `src/web.blood` is the Wasm wrapper for the browser host. `src/desktop.blood` is the native entry.
- `web/js/` and `web/ui.wgsl` come from Blood's `pkg/ui/web` and `pkg/ui/linux`. They belong to the kit. Do not
  edit them. Update them only by updating the kit.
- Build the web app with `bash scripts/build-web.sh` and the native app with `bash scripts/build-native.sh`.
  `blood check` checks the Blood sources.
- Data stays in memory for now. A reload starts fresh. Add storage only when the app needs it, and keep it local.
- Run the tests and build before committing. After a visual change, look at the app in the browser or window.
- State only what you verified, and on which system.
