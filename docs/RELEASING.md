# Releasing

Publishing, signing, pushing and hosted runs need the owner's approval.

## Versioning

The project uses [Semantic Versioning](https://semver.org/) with Git
tags `vMAJOR.MINOR.PATCH`. Before 1.0, a minor version may change the
generated layout or toolkit APIs; a patch version does not. Every such change
is listed under **Changed** or **Removed** in the [changelog](../CHANGELOG.md).

The toolkit snapshot has its own version (`0.1.0-git.<commit>`), recorded in
`tools/scaffold/snapshot/manifest.json`. Generated apps own their source and version. A new
release never modifies an existing app.

## What a release contains

The tagged source. No executables, no application binaries and no Qt. The CLI is
released from [App Kit](https://github.com/OscarLawrence/app-kit); releases up
to 0.2.0 carried their own.

## Procedure

1. Date the version in the changelog and update the
   [release notes](RELEASE_NOTES.md), [platform support](PLATFORM_SUPPORT.md) and
   [licensing](LICENSING.md) status.
2. From a clean checkout run the
   [template check](DEVELOPMENT.md#generator-and-snapshot-workflow), the
   [desktop baseline](DEVELOPMENT.md#app-kit-desktop-workflow) and, for each
   reference app, the `package` preset, tests, lint and stage check.
3. If `kit/` or `LICENSE` changed, refresh the snapshot and the reference apps'
   vendored copies ([workflow](DEVELOPMENT.md#generator-and-snapshot-workflow)).
4. With approval, push and require `build.yml` to pass on all three hosts. Run
   `reference-apps.yml`.
5. Tag with `git tag -a v0.3.0 -m "App Kit for Qt 0.3.0"`. With approval, push the
   tag and create the GitHub release.
6. Pin the tag in App Kit with `pack-kit`, so that new apps get this version.

## Fixing a bad release

Do not move a tag or replace a release file. Mark the release as withdrawn in
its description and publish a new patch version.
