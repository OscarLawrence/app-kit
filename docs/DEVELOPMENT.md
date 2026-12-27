# Development

The initial baseline uses Rust 1.100.1, GPUI 0.3.0, and a committed
`Cargo.lock`. The Linux build enables the Wayland and X11 backends via
`gpui_platform`. A graphical session and a working graphics driver are
required to open the Counter window.

```sh
cargo fmt --all -- --check
cargo check --locked --all-targets
cargo build --locked --example counter
cargo run --locked --example counter
```

For the graphical smoke check, confirm the window opens at zero, Count and
Space increment it, R resets it, and closing the last window exits. Record
the compositor and any unchecked behavior in the handoff. Cargo commands
accept `--offline` once the required crates are cached.
