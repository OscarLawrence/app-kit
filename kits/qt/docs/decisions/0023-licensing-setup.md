# 0023: Licensing setup in generated apps

Date: 2026-12-27. Status: accepted.

## Decision

- The package check stays in CMake (`packaging/licenses.cmake`), so generated
  projects and their CI need no CLI. `explain` and `check --release` share one
  list of missing items, each with a next step.
- Work that reads large SBOMs, Qt sources or build outputs is in the Go CLI:
  `qt-notices`, `source-offer`, `relink-kit`, and `license`, which runs
  `explain`.
- Qt third-party notices are derived, not curated: the target SDK's SBOM maps
  each packaged binary to its recorded components, and license texts come from
  the Qt sources the developer must offer anyway. `files.txt` records what was
  covered, so the release check detects stale notices.
- `--release` also requires `legal_review` and, where users cannot swap
  libraries (Android, iOS, static Qt), `relink_url`. These record what a person
  did; the check cannot verify them.
- Plugins are trimmed after deployment by a list the app owns
  (`NAK_TRIM_PLUGINS`). TLS and network information are removed by default.
- `NAK_BUNDLE_QT` builds a Linux package that carries Qt.

## Consequences

- An app that uses HTTPS must remove `tls` from the trim list.
- `check --release` is stricter than in 0.2.0. Existing projects keep their own
  copy of the check and do not change.
- Replacing `qtbase` requires rebuilding the modules built against its private
  interfaces; `REPLACING-QT.md` says so.
- Xcode relink kits only collect inputs. Their instructions are unverified.
