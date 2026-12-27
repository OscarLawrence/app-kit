# First release

App Kit for GPUI gives people and coding agents a repeatable workflow for
turning an app brief into a maintainable, local-first Rust desktop app. The
first release targets x86-64 Linux, with Omarchy and native Wayland as the
graphical verification environment. Use the sibling Qt kit as a reference
for the developer workflow and project structure.

## Acceptance criteria

- The CLI provides `doctor` to check the documented Linux prerequisites and
  report actionable fixes, and `new` to generate a standalone app with pinned
  dependencies and a lockfile.
- A developer following the README on a clean Linux environment can run
  `doctor`, generate an app outside the kit checkout, then build, test, and
  launch it using the generated project's instructions.
- The generated app has a documented Linux packaging path. A package built
  from a fresh generated project installs and launches on the reference
  desktop.
- An installable agent skill guides an agent through the same workflow using
  the kit CLI. Verify the installed skill and CLI from outside the checkout.
- CI checks the kit and a fresh generated project. The release documents the
  verified workflow, supported environment, and graphical checks.

## Order of work

1. Implement `doctor` and verify the prerequisite check, scaffold, build,
   test, and launch from a clean Linux environment.
2. Package a fresh generated app for the reference Linux environment.
3. Ship the installable skill and verify the workflow from outside the kit.
4. Put the repeatable checks in CI and publish the first release once the
   acceptance criteria pass.

Use Counter for quick kit smoke checks and Focus to validate the scaffold in
a working app. Add or change an example when it verifies a kit capability
needed for the release. Timer feature expansion, Omarchy-specific palettes,
and additional desktop and mobile targets are outside the first release.
