# App Kit for GPUI

A Rust starter kit for building local-first desktop applications with GPUI.
The first reference app is a small Counter that exercises window startup,
rendering, pointer input, keyboard actions, and shutdown.

The sibling `../qt-app-kit` is the reference for how the kit grows: prove the
workflow with a small app, extract reusable code, then generate standalone
projects. Linux on Omarchy is the first development target.

## Run Counter

From this repository, with Rust and Cargo installed and a graphical session:

```sh
cargo run --locked --example counter
```

Click **Count** or press **Space** to increment. Press **R** to reset. Closing
the window exits the app. A fresh launch starts at zero.

See [development](docs/DEVELOPMENT.md) for checks and [handoff](docs/HANDOFF.md)
for the current checkpoint and next milestone.
