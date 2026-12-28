# Blood apps

- Check the machine with `app-kit doctor blood`. It checks Blood 0.0.25, Clang, `wasm-ld` and a browser or static
  server. It notes `wgpu-native` and a Vulkan driver as optional for the native build. Ask before installing anything
  it reports as missing.
- Agree on the name shown to users and pass `--display-name`. The shared options set the license and copyright
  holder.
- The default build is the installable web app (PWA). Run `bash scripts/build-web.sh`, then serve `dist/` on
  localhost or HTTPS. The browser menu can install it. `web/sw.js` caches the app shell for offline use.
- The native Linux desktop build is optional. Run `bash scripts/build-native.sh`. It needs `wgpu-native`, a Vulkan
  driver and a Wayland or X11 session. The same `src/view.blood` runs in both builds.
- `src/web.blood` is the Wasm wrapper, `web/js/` is Blood's browser host and `web/ui.wgsl` is the shader. These and
  `scripts/` and `packaging/` belong to the kit. Edit `src/view.blood`, the page shell, the manifest, `web/sw.js`
  and the icons for the app.
- The example keeps state in memory only. A reload or restart starts fresh. There is no storage bridge yet. Do not
  claim that data is saved.
- `package.blood` pins Blood with `toolchain: "0.0.25"` and locks `ui` and `ui.web` in `package.lock`. The package
  declares the `ffi` symbols of the wrapper exports. Standalone projects do not set `BLOOD_STD_STORE=0`; they use
  the toolchain's standard library. If `wasm-ld` is not on `PATH`, set `BLOOD_WASM_LD`, or let the build script
  find the copy in the Rust sysroot.

## Verify

Run `blood check`, `bash scripts/build-web.sh` and `bash scripts/build-native.sh`. Serve `dist/` and open it in a
browser. Check that the checklist renders, keyboard focus is visible, and the controls work. Run the native binary
from a desktop session and look at the window. Record what you checked and on which system. Do not say that a page
or window works unless you saw it.
