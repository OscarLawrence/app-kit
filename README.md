# App Kit

One command line for several app kits. Each kit uses its own technology. They share the workflow and the principles
in [docs/CONTRACT.md](docs/CONTRACT.md).

| Kit    | Makes                                                  | Repository                                                        |
| ------ | ------------------------------------------------------ | ----------------------------------------------------------------- |
| `pwa`  | installable, offline web apps in TypeScript and Preact | [pwa-app-kit](https://github.com/OscarLawrence/pwa-app-kit)       |
| `qt`   | native desktop and mobile apps in C++ and Qt Quick     | [app-kit-for-qt](https://github.com/OscarLawrence/app-kit-for-qt) |
| `gpui` | native Linux desktop apps in Rust and GPUI             | [app-kit-for-gpui](https://github.com/OscarLawrence/app-kit-for-gpui) |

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

The kits stay in their own repositories and own their templates. `snapshots/` holds the files that the CLI needs from
each kit, pinned to a commit and verified by checksum before use. To take over a newer kit:

```sh
go run ./cmd/pack-kit --kit pwa --source ../pwa-app-kit --ref main
go test ./...
```

`pack-kit` reads committed files only. Commit the archive and its manifest together.

Apps from the Qt kit also carry a pinned copy of its toolkit. After a change to `kit/` there, refresh that copy with
`cmd/pack-qt-toolkit` and commit it in the Qt repository before running `pack-kit`.

## Release

`tools/build-cli.sh out/dist <version>` writes the executables for Linux x86-64, macOS arm64 and Windows x86-64 with
their notices and checksums. The same commit, version and Go toolchain give identical bytes.

1. Require the CI run of the commit to pass on all three systems. Its log shows the Go version to build with.
2. Tag the commit, for example `git tag -a v0.2.0 -m "App Kit 0.2.0"`, and build with that version from two fresh
   clones. The checksums must match.
3. Push the tag and create the GitHub release with the three executables, `SHA256SUMS` and the notices as one archive.

Never move a tag or replace a released file. Before 1.0, a minor version may change commands or generated projects.

## State

`new`, `doctor` and `install-skill` work for all three kits. The CLI comes from App Kit for Qt at commit `a5dd6e2`.

Planned: store preparation with the first real app that needs it, a report from it back to the kit, and shared design
tokens. See the contract.
