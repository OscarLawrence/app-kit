# App Kit

Read `README.md` and `docs/CONTRACT.md` first.

- Shared behavior lives in `cmd/app-kit` and the packages directly under `internal`. A kit's package under
  `internal/kits` holds only what its technology needs. To add a kit, implement `kit.Kit` and list it in
  `internal/kits/kits.go`; the tests then cover it.
- Templates belong to the kits in `kits/`, which have their own `AGENTS.md`. Never edit `snapshots/` by hand: change
  the kit, commit, run `cmd/pack-kit`, then commit the snapshot.
- Move something into the contract only when more than one kit needs it.
- Keep dependencies to `golang.org/x/sys`. The CLI makes no network requests.
- Run `gofmt -l *.go cmd internal`, `go vet ./...` and `go test ./...` before committing. After changing a generator or a snapshot,
  also create an app with it, then build and test that app.
- Record changes that users notice under `## Unreleased` in `CHANGELOG.md`. Turning that into a version number and
  pushing it to `main` publishes a release, so do it only when the user asks for one.
