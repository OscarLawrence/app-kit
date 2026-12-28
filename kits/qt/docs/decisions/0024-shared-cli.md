# 0024: The CLI is shared with the sibling kits

Date: 2026-12-27. Status: accepted. Replaces the location, name and
distribution in [ADR 0006](0006-standalone-go-cli.md).

## Decision

- [App Kit](https://github.com/OscarLawrence/app-kit) holds the CLI, its tests,
  the agent skill, the snapshot packer and the release builds for all kits.
- This repository owns the toolkit, the templates and the reference apps. App Kit
  embeds them from a pinned commit.
- `build.yml` tests the current templates with a pinned App Kit commit, so a
  change is checked here before App Kit adopts it.

## Consequences

- This repository contains no Go code.
- A template change that needs a new generator feature starts in App Kit. Then the
  pin in `build.yml` and `generated-ios.yml` is raised here.
- Generated apps still need neither the CLI nor Git.
