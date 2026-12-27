# Handoff

## Baseline

The root Cargo package owns the Counter example and pins GPUI and its
platform crate to 0.3.0. Counter is the reference for starting a native app,
binding GPUI actions, managing in-memory state, and closing cleanly.

Formatting and the Linux Counter build passed with:

```sh
cargo fmt --all -- --check
CARGO_PROFILE_DEV_DEBUG=0 cargo build --locked --offline --example counter -j 4
```

Launching the built binary inside the agent sandbox failed because it could
not connect to the Wayland compositor (OS error 1). The desktop smoke check
and other platforms are unverified.

## Next milestone

Build the first standalone starter workflow. Use Counter as the smoke
fixture and read `../qt-app-kit/README.md` and its scaffold implementation
for the expected developer experience. Define the smallest reusable GPUI
starter surface from actual consumer code. Add a `new` command that generates
a self-contained Cargo app in an existing parent directory and refuses to
overwrite an existing path. Verify the generated app builds and launches
outside this checkout. Add a prerequisite check if it addresses an observed
setup problem.

Keep the first verification on Linux. Revisit theme integration, packaging,
other desktop platforms, and an installable agent skill after the standalone
workflow works.
