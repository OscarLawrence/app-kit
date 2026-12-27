# App Kit for GPUI

An opinionated Rust development kit for building local-first GPUI desktop
applications with people and coding agents. Counter demonstrates the shared
palette and GPUI startup. Focus exercises the standalone scaffold in a
working application.

The sibling `../qt-app-kit` provides the workflow for generating standalone
projects, building real apps, and bringing proven shared code back into the kit. Linux is the first development target.

## Run Counter

From this repository, with Rust and Cargo installed and a graphical session:

```sh
cargo run --locked --example counter
```

Click **Count** or press **Space** to increment. Press **R** to reset. Closing
the window exits the app. A fresh launch starts at zero.
Counter uses a light or dark palette based on the desktop appearance
reported by GPUI.

## Run Focus

```sh
cd examples/focus
cargo run --locked
```

Start, pause, resume, or reset the timer using the on-screen controls. Use
**Tab** and **Shift+Tab** to move between controls, **Enter** or **Space**
to activate, and **R** to reset. Each finished interval stays on screen
until you start the next one or reset. Adjust the durations while idle.
Focus reloads your saved durations at launch and starts idle.

The [Focus project](examples/focus/README.md) includes its own manifest,
lockfile, and tests and can be copied outside this checkout.

## Start a standalone app

Choose an existing parent directory and a name that starts with a lowercase
ASCII letter and contains only lowercase letters, digits, or hyphens.

```sh
cargo run --locked -- new sample-tool --parent /tmp
cd /tmp/sample-tool
cargo build --locked
cargo run --locked
```

The command refuses to overwrite an existing directory, file, or symlink.
The generated project includes a minimal GPUI window, the kit appearance
palette, a Cargo manifest with pinned dependencies, and a lockfile. It builds
independently of this checkout using the normal Cargo registry or an existing
local cache.

See [development](docs/DEVELOPMENT.md) for checks and [handoff](docs/HANDOFF.md)
for the current checkpoint. The [roadmap](docs/ROADMAP.md) defines the first
release and the order of work.
