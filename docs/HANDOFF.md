# Handoff

## Next kit milestone

Implement `doctor` and verify the documented `doctor` → `new` → build,
test, and launch workflow from a clean Linux environment. The
[roadmap](ROADMAP.md) defines the first-release acceptance criteria and
tracks the order of work. The example checks below record what has already
been verified.

## Focus sprint

Focus was generated with `cargo run --locked --offline -- new focus --parent examples`
after separating the starter window from Counter. Following the Qt kit's
standalone and vendored-source workflow, Focus carries its own manifest,
lockfile, and appearance module. The palette is the shared code proven in
both apps. Timer transitions, duration controls, and persistence belong to
Focus.

Focus uses a monotonic deadline for each running interval and keeps the
remaining duration when paused. Completion leaves the timer at zero until
the user starts the next phase. Only the two duration preferences are
saved. Defaults apply per field when saved values are invalid. Preferences
are written through an atomic file replacement in the app's config directory.

### Build and test

On x86-64 Omarchy Linux with Rust 1.100.1, the final check used the commands
below from the kit checkout. `verification` was an external temporary
directory. The shared target directory reused build artifacts while each
standalone project resolved its own manifest and lockfile.

```sh
export CARGO_PROFILE_DEV_DEBUG=0
kit=$PWD
verification=$(mktemp -d /tmp/gpui-focus-verify.XXXXXXXX)
cargo fmt --all -- --check
cargo fmt --manifest-path examples/focus/Cargo.toml -- --check
rustfmt --check --edition 2024 --config skip_children=true templates/application/src/main.rs
cargo check --locked --offline --all-targets -j 4
cargo build --locked --offline --example counter --bin gpui-app-kit -j 4
target/debug/gpui-app-kit new sample-tool --parent "$verification"
mkdir "$verification/focus"
cp -r examples/focus/Cargo.toml examples/focus/Cargo.lock examples/focus/src "$verification/focus/"
export CARGO_TARGET_DIR="$kit/target"
cd "$verification/focus"
cargo test --locked --offline -j 4
cargo build --locked --offline -j 4
cd "$verification/sample-tool"
cargo build --locked --offline -j 4
```

All commands passed. Focus passed four tests covering transitions, delayed
ticks, preference round trips, and invalid preferences. A second generation
of `sample-tool` failed with `File exists`, as did generation over a regular
file and a dangling symlink placed in that same parent.

### Native Wayland

The graphical checks ran from the kit checkout with desktop access on
Hyprland. The Focus harness launched the standalone build with a disposable
config directory and identified the mapped window with
`hyprctl -j clients`. Hyprland reported `xwayland: false`.

```sh
bash /tmp/gpui-focus-smoke.sh target/debug/focus
```

The harness sets `XDG_CONFIG_HOME=$(mktemp -d /tmp/gpui-focus-config.XXXXXXXX)`
before launch. For each mapped window it runs
`hyprctl dispatch "hl.dsp.focus({ window = \"address:$address\" })"`.
It sends keyboard input with `wtype -P "$key" -s 80 -p "$key" -s 80` and
reverse Tab with `wtype -M shift -k Tab -m shift -s 100`. It captures the
window with `grim -s 1 -g "$geometry" "$XDG_CONFIG_HOME/screen.png"` and
reads the countdown and status with ImageMagick and Tesseract. It closes the
window with
`hyprctl dispatch "hl.dsp.window.close({ window = \"address:$address\" })"`.

- Enter started the timer, paused it at 24:59, and resumed it. Two seconds
  elapsed while paused without changing the displayed time. Tab then Enter
  activated Reset and restored the idle 25:00 display.
- Tab and Enter changed the saved focus and break durations to 26 and 6
  minutes. After closing while running, Focus reopened idle at 26:00 with
  both adjusted durations visible. Shift+Tab moved to the break increment
  control and Space saved a 7-minute break. The app exited cleanly on close.
- With both durations set to one minute in the temporary config, Enter
  started a focus interval. After `sleep 61`, the window showed 00:00,
  Focus complete, and Start break. The virtual key sent after that wait
  did not start a break on the initial run. A completion-only rerun with
  `bash /tmp/gpui-focus-smoke.sh target/debug/focus completion` explicitly
  focused the window and confirmed it was active before sending Space.
  Focus started a one-minute break, R restored the idle focus countdown,
  and closing the window exited cleanly. The controlled-time tests passed
  both the focus-to-break and break-to-focus transitions.


Counter also passed the native Wayland smoke check with
`bash /tmp/gpui-kit-smoke.sh target/debug/examples/counter`. The window
showed 0 on launch, 1 after Space, and 0 after R, then exited cleanly on
close.

Pointer input, physical keyboard input, Focus with a light palette, suspend,
Focus on X11, and starting a focus interval from the break completion
screen remain unverified graphically.

## Earlier Counter and scaffold checks

The root Cargo package owns the Counter example and pins GPUI and its
platform crate to 0.3.0. Counter covers native window startup, in-memory
state, GPUI actions, and clean shutdown. Before the Focus sprint, the scaffold
embedded that same source along with the kit’s manifest and lockfile.

```sh
cargo run --locked -- new sample-tool --parent /tmp
cd /tmp/sample-tool
cargo build --locked
cargo run --locked
```

The parent must exist. The generator claims the destination with a single
directory creation. Existing directories, files, and dangling symlinks
were rejected. A missing parent and invalid names were rejected, and two
concurrent attempts at the same name produced one project and one failure.

## Verification

On x86-64 Omarchy Linux with Rust 1.100.1, the kit passed:

```sh
cargo fmt --all -- --check
CARGO_PROFILE_DEV_DEBUG=0 cargo check --locked --offline --all-targets -j 4
CARGO_PROFILE_DEV_DEBUG=0 cargo build --locked --offline --example counter --bin gpui-app-kit -j 4
```

The generated `sample-tool` project built in a separate directory under
`/tmp` using its own target directory and
`CARGO_PROFILE_DEV_DEBUG=0 cargo build --locked --offline -j 4`.

The kit Counter and generated `sample-tool` both opened as native Wayland
windows on Hyprland with desktop access. Each displayed 0 on launch, 1
after Space, and 0 after R, then exited cleanly on window close. Clicking
Count and other desktop platforms remain unverified. The
sandboxed launch could not connect to the Wayland compositor.

## System appearance

Counter and generated projects select a light or dark palette from GPUI's
window appearance and redraw when GPUI reports an appearance change.
Formatting, the locked offline all-targets check, and builds of Counter,
the scaffold CLI, and a fresh generated project passed.

On Hyprland with the desktop set to dark, the Counter example opened as a
native Wayland window and rendered the dark background. Space changed the
displayed count, R restored the initial display, and window close exited
cleanly. The light palette, live appearance changes, and pointer input
remain unverified.

## X11 smoke check

On the same Hyprland session, launching Counter with
`env -u WAYLAND_DISPLAY target/debug/examples/counter` opened a window
that Hyprland identified as XWayland. It displayed 0 and exited cleanly
on window close. Injected Space input from both a Wayland virtual
keyboard and XTest left the display at 0. Physical keyboard input and
Reset on XWayland still need verification.
