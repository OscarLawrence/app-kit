# App Kit

One command line for several app kits. Each kit uses its own technology. They share the workflow and the principles
in [docs/CONTRACT.md](docs/CONTRACT.md). Web exports are offline-capable PWAs and include a reusable
**Install app** button on the default screen.

| Kit     | Makes                                                  | Directory                |
| ------- | ------------------------------------------------------ | ------------------------ |
| `pwa`   | installable, offline web apps in TypeScript and Preact | [kits/pwa](kits/pwa)     |
| `qt`    | native desktop and mobile apps in C++ and Qt Quick     | [kits/qt](kits/qt)       |
| `gpui`  | native Linux desktop apps in Rust and GPUI             | [kits/gpui](kits/gpui)   |
| `blood` | installable web apps and Linux desktop apps in Blood   | [kits/blood](kits/blood) |

## Use it

Download the executable for Linux x86-64, macOS arm64 or Windows x86-64 from the
[latest release](https://github.com/OscarLawrence/app-kit/releases/latest). It is a single file that carries all kits
and creates apps without a network. On Linux:

```sh
curl -fLO https://github.com/OscarLawrence/app-kit/releases/latest/download/app-kit-linux-amd64
curl -fLO https://github.com/OscarLawrence/app-kit/releases/latest/download/SHA256SUMS
sha256sum --check --ignore-missing SHA256SUMS
install -Dm755 app-kit-linux-amd64 ~/.local/bin/app-kit
```

Then:

```sh
app-kit doctor pwa
app-kit new pwa my-app --display-name "My App"
app-kit new qt --help                # The options of a kit
app-kit qt                           # The commands that only this kit has
```

The executables are not signed, so macOS and Windows may warn about them. To build the CLI yourself, use
`go build -o out/app-kit ./cmd/app-kit`; see `go.mod` for the Go version.

`new` asks for the license of the app and the copyright holder. Without a terminal, pass `--license` and
`--copyright-holder`; the default is proprietary.

Every new app contains an `app-kit.json` that names its kit and the exact version,
and holds checksums of the files that belong to the kit. Inside the app, `app-kit doctor`
needs no kit name.

For coding agents, `app-kit install-skill --skills-dir <directory>` installs the skill `make-app` with a copy of
the executable.

## How it works

The kits live in `kits/` and own their templates. `snapshots/` holds the files that the CLI needs from each kit, pinned
to a commit and verified by checksum before use. After changing a kit, commit the change, then:

```sh
go run ./cmd/pack-kit --kit pwa
go test ./...
```

`pack-kit` reads committed files only, by default at `HEAD`. Commit the archive and its manifest together. The pinned
commit must stay in the history, so merge branches that contain a new snapshot without squashing or rebasing them.

Apps from the Qt kit also carry a pinned copy of its toolkit. After a change to `kits/qt/kit/`, refresh that copy with
`cmd/pack-qt-toolkit` and commit it before running `pack-kit`.

The PWA and Blood kits each ship a copy of the same install component so their generated apps are
self-contained. Keep `kits/pwa/src/kit/install-button.js` and `kits/blood/web/js/install-button.js`
in sync when changing it.

For a site that wasn't made from a kit, [PWA Setup](https://github.com/OscarLawrence/pwa-setup) adds a manifest, icons,
the same install component and an offline worker to a finished static build. Don't run it on an app from a kit, which has
all of that and asks before it updates.

The kits had their own repositories until December 2026. Their history is part of this one, with the same commit
hashes. Paths in those older commits are relative to the kit. Tags of a kit start with its name, such as `qt-v0.2.0`.

## Release

Add a section for the new version at the top of `CHANGELOG.md`, such as `## 0.2.0`, and push it to `main`. When the
tests pass on Linux, macOS and Windows, CI builds the executables, checks that all systems produced identical files,
and publishes the release with that section as its notes. A version that is already released is left alone.

- Collect changes under `## Unreleased` until then. That section is never released.
- Before 1.0, a minor version may change commands or generated projects.
- Never move a tag or replace a released file. Publish a new version instead.
- If GitHub cancels the macOS job because no machine was free, rerun the failed jobs. The release follows.

`tools/build-cli.sh out/dist <version>` builds the same files locally. The same commit, version and Go toolchain give
identical bytes.

## State

`new`, `doctor` and `install-skill` work for all kits. The CLI comes from App Kit for Qt at commit `a5dd6e2`.

Planned: store preparation with the first real app that needs it, a report from it back to the kit, and shared design
tokens. See the contract.
