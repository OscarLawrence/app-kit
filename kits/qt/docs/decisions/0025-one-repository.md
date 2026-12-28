# 0025: The kits and the CLI share one repository

Date: 2026-12-28. Status: accepted. Replaces the repository split in
[ADR 0024](0024-shared-cli.md).

## Decision

- This kit is the directory `kits/qt` of App Kit, next to the other kits. Its
  history and commit hashes are kept.
- Git submodules were rejected: `snapshots/` already pins each kit, and a second
  pin could disagree with it.
- The kit's hosted workflows are at the repository root and start with `qt`.
  `.github/workflows/build.yml` stays here as the workflow that new apps get.
- Tags of this kit start with `qt-`.

## Consequences

- One change can cover the templates, the generator and the snapshot.
- `qt.yml` tests the templates with the generator of the same commit, so no
  App Kit commit needs to be pinned.
- A pinned commit must stay in the history: no squashing or rebasing of merges
  that contain a snapshot.
