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

Focus in `examples/focus` is a standalone Cargo project. Run its checks
from that directory or use `--manifest-path examples/focus/Cargo.toml`:

```sh
cargo fmt --manifest-path examples/focus/Cargo.toml -- --check
cargo test --locked --manifest-path examples/focus/Cargo.toml
cargo build --locked --manifest-path examples/focus/Cargo.toml
```

After scaffold changes, generate a fresh app with `new` and build it with
its generated lockfile. The CLI copies `kit/appearance.rs` into new projects.
Counter reads that source directly and Focus carries its own scaffolded
copy. When changing the palette, review both consumers. The starter lockfile
is seeded from the root lockfile, so verify a locked build of a fresh project
when changing the GPUI dependency set.
