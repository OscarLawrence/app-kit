# App Kit

One command line for several app kits. Each kit uses its own technology. They share the workflow and the principles
in [docs/CONTRACT.md](docs/CONTRACT.md).

| Kit    | Makes                                                  | Repository                                                        |
| ------ | ------------------------------------------------------ | ----------------------------------------------------------------- |
| `pwa`  | installable, offline web apps in TypeScript and Preact | [pwa-app-kit](https://github.com/OscarLawrence/pwa-app-kit)       |
| `qt`   | native desktop and mobile apps in C++ and Qt Quick     | [app-kit-for-qt](https://github.com/OscarLawrence/app-kit-for-qt) |
| `gpui` | native Linux desktop apps in Rust and GPUI             | [app-kit-for-gpui](https://github.com/OscarLawrence/app-kit-for-gpui) |

## Use it

Building the CLI needs Go; see `go.mod` for the version. The result is a single executable that carries all kits and
creates apps without a network.

```sh
go build -o out/app-kit ./cmd/app-kit

out/app-kit doctor pwa
out/app-kit new pwa my-app --display-name "My App" --parent ..
out/app-kit new qt --help            # The options of a kit
out/app-kit qt                       # The commands that only this kit has
```

`new` asks for the license of the app and the copyright holder. Without a terminal, pass `--license` and
`--copyright-holder`; the default is proprietary.

Every new app contains an `app-kit.json` that names its kit and the exact version,
and holds checksums of the files that belong to the kit. Inside the app, `app-kit doctor`
needs no kit name.

For coding agents, `out/app-kit install-skill --skills-dir <directory>` installs the skill `make-app` with a copy of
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
their notices and checksums. The same commit, version and Go toolchain give identical bytes. Nothing is released yet.

## State

`new`, `doctor` and `install-skill` work for all three kits. The CLI comes from App Kit for Qt at commit `a5dd6e2`.

Planned: store preparation with the first real app that needs it, a report from it back to the kit, and shared design
tokens. See the contract.
