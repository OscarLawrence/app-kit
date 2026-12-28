# Blood apps

- Check the machine with `app-kit doctor blood`. It checks Blood 0.0.25, Clang, Python 3 and `wasm-ld`.
  It notes `wgpu-native` and a Vulkan driver as optional for the native build.
- Pass the user's display name with `--display-name`. The shared options set the license and copyright holder.
- Build the PWA with `bash scripts/build-web.sh` and serve `dist/` on localhost or HTTPS. The browser can install it.
  The downloaded shell works offline and changes builds after the person accepts the update.
- Build the optional Linux desktop app with `bash scripts/build-native.sh`. It uses the same view and needs a
  Wayland or X11 desktop, `wgpu-native` and a Vulkan driver.
- Start in `src/view.blood`. Keep drawing free of host calls. The checklist's backup format, translations and tests
  are example code. Use `Platform` for storage, backup, updates and wake lock. Keep app changes outside
  `src/kit/`, the entry points, `web/js/`, `web/sw.js`, `web/ui.wgsl`, `scripts/` and `packaging/`.
- Keep the Blood and dependency pins in `package.blood` and `package.lock`. Set `BLOOD_WASM_LD` if necessary.
  The build also looks for `wasm-ld` in the Rust sysroot.

## Verify

Run `blood check`, `blood test`, `blood lint`, both builds and the Chromium suite in `e2e/`.
Inspect the web app at phone and desktop sizes and check keyboard controls and visible focus.
Report the platforms and tests you ran.
