# Development

The initial baseline uses Rust 1.100.1, GPUI 0.3.0, and a committed
`Cargo.lock`. The Linux build enables the Wayland and X11 backends via
`gpui_platform`. A graphical session and a working graphics driver are
required to open the Counter window.

```sh
cargo fmt --all -- --check
cargo check --locked --all-targets
cargo build --locked --example counter
cargo test --locked --examples
cargo run --locked --example counter
cargo run --locked --example starter
```

`starter` is the template in `templates/application`, built with the kit's
name. It keeps its data in `~/.local/share/gpui-app-kit`; set `XDG_DATA_HOME`
to use another folder.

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

## Verify a fresh generated app

From the kit checkout, run:

```sh
scripts/verify-generated-app.sh starter
scripts/verify-generated-app.sh starter --run
scripts/verify-generated-app.sh arch
```

The starter check runs doctor and generates, builds, and tests a fresh app.
Use `--run` in a graphical session and close the window to finish. The Arch
check also builds and tests the release package through makepkg, validates
its desktop entry, and checks the archive's package metadata and payload
paths. It requires the Arch packaging prerequisites in the generated
README and `desktop-file-utils`.

Both checks allocate a unique directory under `/var/tmp` or under the
existing directory named by `TMPDIR`. This also holds temporary files
created by child tools during the run. The generated app uses a fresh
Cargo target, and makepkg uses a separate fresh release target. The CLI and Cargo download cache can be reused. The script cleans up the
generated project, builds, and package on exit. Follow the generated
project's README to keep an archive for an installation check.

After scaffold changes, commit, run `go run ./cmd/pack-kit --kit gpui` from the
repository root, and build a fresh app with its generated lockfile. That
lockfile is the kit's own `Cargo.lock` with another name in it, so the
dependencies in `Cargo.toml` and `templates/application/Cargo.toml.in` must be
the same. Counter reads the palette from the template, and Focus carries its
own copy.
