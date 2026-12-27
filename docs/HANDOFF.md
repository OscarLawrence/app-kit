# Handoff

## First-release milestone 2

The generated app includes a local Arch package recipe and a desktop entry
whose basename matches the GPUI window app ID. The recipe follows App Kit for
Qt's `packaging/arch` layout and its separate build, check, and installation
steps. The GPUI recipe builds directly from the generated checkout. It
disables makepkg's LTO because GCC LTO objects from `wayland-backend` failed
to link with Rust's LLD in the first package build.

### Disk-backed verification runs

The earlier `gpui-starter.*` and `gpui-arch-verify.*` directories came from
one-off host checks. The maintained entry point is now
`scripts/verify-generated-app.sh`. On x86-64 Omarchy 4.6.1, these commands
used the existing Cargo download cache and clean, per-run build targets:

```sh
CARGO_NET_OFFLINE=true CARGO_BUILD_JOBS=4 scripts/verify-generated-app.sh starter --run
CARGO_NET_OFFLINE=true CARGO_BUILD_JOBS=4 scripts/verify-generated-app.sh arch
```

The starter built and passed its palette test. Hyprland reported
`xwayland: false`, and the app returned status 0 when closed. The Arch
check passed the development and release palette tests,
desktop entry validation, archive inspection, and the lockfile checksum.
The starter target reached 1.9 GiB on the disk-backed filesystem mounted at
`/`. The Arch check put its development target, makepkg release target,
and archive under the same disk-backed `/var/tmp` run parent. Both run
directories were removed on success.

With an explicit `TMPDIR` override, controlled failures returned 42 for
the starter and 4 for makepkg. The makepkg failure occurred during
`build()`, with its staging directory at mode 0111. The runner restored
owner access to staging and removed the run directory. A controlled
TERM returned 143 and removed its run directory. Each test preserved a
sibling file in the override directory. Existing `/tmp` runs were left
in place. Package installation was covered by the earlier host
verification below.

### Fresh app and package

The following commands ran on x86-64 Omarchy 4.6.1 on 2026-12-27 with Rust
1.100.1 and pacman/makepkg 7.1.0.r9.g54d9411-4. The kit's existing Cargo
cache supplied the dependencies. The source build reused the kit's dev
target directory, and makepkg used a separate release target directory.

```sh
kit=$PWD
CARGO_PROFILE_DEV_DEBUG=0 cargo build --locked --offline --bin gpui-app-kit -j 4
verification=$(mktemp -d /tmp/gpui-arch-verify.XXXXXXXX)
target/debug/gpui-app-kit new gpui-package-smoke --parent "$verification"
cd "$verification/gpui-package-smoke"
sha256sum Cargo.lock > "$verification/lock.sha256"
export CARGO_PROFILE_DEV_DEBUG=0 CARGO_BUILD_JOBS=4
CARGO_TARGET_DIR="$kit/target" cargo build --locked
CARGO_TARGET_DIR="$kit/target" cargo test --locked
desktop-file-validate packaging/arch/gpui-package-smoke.desktop
cd packaging/arch
CARGO_NET_OFFLINE=true makepkg
```

The locked source build, palette test, and desktop entry validation passed.
A separate `CARGO_TARGET_DIR="$kit/target" cargo run --locked` from the generated
app opened a window with title and class `gpui-package-smoke`. Hyprland
reported `xwayland: false`, and the source process exited with status 0
after a compositor close request.

The release build and its palette test passed on the first attempt with LTO
disabled. The temporary filesystem hit its quota while makepkg wrote the
archive. After moving the first failed build's artifacts out of `/tmp`, the
following commands passed from the packaging directory:

```sh
CARGO_NET_OFFLINE=true CARGO_PROFILE_DEV_DEBUG=0 CARGO_BUILD_JOBS=4 makepkg --force
archive=$(makepkg --packagelist)
pacman -Qip "$archive"
pacman -Qlp "$archive"
zstd -t "$archive"
sha256sum "$archive"
cd ../..
sha256sum -c ../lock.sha256
```

The archive was `gpui-package-smoke-0.1.0-1-x86_64.pkg.tar.zst` (10.14 MiB).
It contained `/usr/bin/gpui-package-smoke` and
`/usr/share/applications/gpui-package-smoke.desktop`. Archive SHA-256 was
`e873c3f7529b08a7e00007aa058876d07498c59236072253d1a5fd3d058f6aa2`.
The generated lockfile checksum matched after the build and packaging steps.

Kit, template, and Focus formatting passed, along with the kit's locked
offline all-targets check, CLI and Counter builds, and the standalone Focus
build and four tests.

### Installed native Wayland launch

On the same Omarchy host, `sudo -n pacman -U` required authentication.
The desktop's authentication prompt authorized the following install from
`packaging/arch`:

```sh
archive=$(makepkg --packagelist)
pkexec /usr/bin/pacman -U --noconfirm "$archive"
pacman -Qo /usr/bin/gpui-package-smoke /usr/share/applications/gpui-package-smoke.desktop
desktop-file-validate /usr/share/applications/gpui-package-smoke.desktop
```

Pacman installed version `0.1.0-1` and reported ownership of both files.
The desktop entry passed validation. A temporary Python harness ran
`gio launch /usr/share/applications/gpui-package-smoke.desktop` and queried
`hyprctl -j clients`. Hyprland 0.57.2 reported one mapped window with title
and class `gpui-package-smoke` and `xwayland: false`. The client PID's
`/proc/<pid>/exe` resolved to the installed binary. The harness captured
the window with `grim -s 1 -g "$geometry" "$capture"` and
`tesseract "$capture" stdout --psm 11` read `gpui-package-smoke`. It closed
the window with:

```sh
hyprctl dispatch "hl.dsp.window.close({ window = \"address:$address\" })"
```

The harness registered as a child subreaper before running `gio launch`.
It collected exit status 0 from the compositor's client PID using
`waitpid` and confirmed the window disappeared. The test package remains
installed on the host.

Packaging with a cold Cargo cache, other desktop environments, and package
upgrade and removal remain unverified. Milestone 3 is the installable
agent skill and its verification outside the kit checkout. See the
[roadmap](ROADMAP.md).

## First-release milestone 1

The CLI provides a read-only `doctor` check for x86-64 Linux, Rust and Cargo
1.100.1 or later, the native build tools, and the Wayland and X11 library
modules used by the scaffold. Font and display checks are advisory. A
headless run passed. Setting `PKG_CONFIG_LIBDIR=/nonexistent` caused doctor
to exit with status 1 and print package fixes for each missing module.

### Clean Linux onboarding

Verified on 2026-12-27 in a fresh x86-64 Arch Linux Podman container from
`docker.io/library/archlinux:base` (image ID `10ce2859f6a2`). The
container started without a Rust toolchain, Cargo cache, or app build
artifacts. A source-only copy of the kit was at `/kit`. The app used its
own manifest, lockfile, and target directory under `/tmp`. Cargo fetched
dependencies from crates.io.

The container used DejaVu fonts and Mesa's software Vulkan driver. The
host's Omarchy Hyprland socket was mounted at `/desktop-wayland` for the
native Wayland launch.

```sh
pacman -Syu --noconfirm --needed gcc binutils pkgconf fontconfig libxcb libxkbcommon libxkbcommon-x11 wayland rustup ttf-dejavu vulkan-swrast vulkan-icd-loader
rustup default 1.100.1
install -d -m 700 /run/gpui-runtime
export XDG_RUNTIME_DIR=/run/gpui-runtime WAYLAND_DISPLAY=/desktop-wayland
export CARGO_PROFILE_DEV_DEBUG=0 CARGO_BUILD_JOBS=4 WGPU_BACKEND=vulkan
cd /kit
cargo run --locked -- doctor
app_parent=$(mktemp -d)
cargo run --locked -- new sample-tool --parent "$app_parent"
cd "$app_parent/sample-tool"
cargo build --locked
cargo test --locked
cargo run --locked
```

All commands passed. The generated light/dark palette test passed. Hyprland
reported `xwayland: false`, and the window capture showed `sample-tool` in
the content area. Closing the window returned exit status zero.

On Omarchy, kit and Focus formatting, standalone template formatting, the
kit's locked all-targets check, CLI and Counter builds, and the standalone
Focus build and four tests passed. Debian-based prerequisites and the
starter launch on X11, OpenGL, and hardware Vulkan remain unverified in a
clean environment.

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
