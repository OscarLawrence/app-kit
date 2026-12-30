# Handoff: Milestone 18 complete

- **Repository:** `kits/qt` in `OscarLawrence/app-kit`; before that
  `OscarLawrence/app-kit-for-qt`, public. Code is pushed there
  and verified at `b15aa51`; check whether the closing records commit is pushed.
  Last release: `v0.2.0` (here `qt-v0.2.0`). Milestone 18 is under "Unreleased" in the changelog.
- **Done:** [Milestone 18](ROADMAP.md#18-licensing-guidance-and-setup--complete)
  ([verification](DEVELOPMENT.md#milestone-18-verification),
  [ADR 0023](decisions/0023-licensing-setup.md)).
- **Since then:** the CLI, its tests and the agent skill moved to
  [App Kit](https://github.com/OscarLawrence/app-kit)
  ([ADR 0024](decisions/0024-shared-cli.md)). The kit then joined them
  ([ADR 0025](decisions/0025-one-repository.md)). No hosted workflow has run since that move.
- **Next:** no milestone is planned. Ask the owner what to do.
- **Open items:** `qt-notices` and `check --release` on Windows, macOS and iOS
  packages, iOS device checks, Android AAB and relink kit, mobile builds of the
  reference apps with notices, and legal review before any app distribution.
- **Hosted runs:** macOS runners are sometimes not assigned; that job then shows
  as cancelled and only needs a rerun.
- **Local tools:** Ninja is in `out/m5/ninja/usr/bin`. Android:
  `source out/m10/android-env.sh`, then `NAK_ANDROID_QT="$work/qt-sdk/6.12.1"`.
  The Qt sources and rebuilt Qt of Milestone 18 (`out/m18/`) were deleted on 2026-12-30.

## Fresh session

```text
Continue App Kit for Qt on main. Read AGENTS.md, docs/HANDOFF.md and
docs/STATUS.md, check Git status and history, and run the baseline. Milestone 18
is complete; tell me the open items and ask what to do next. Ask before pushing,
tagging, hosted runs, configuration changes, signing or publishing.
```
