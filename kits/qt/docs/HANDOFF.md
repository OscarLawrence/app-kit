# Handoff: Milestone 18 complete

- **Repository:** `main` of `OscarLawrence/app-kit-for-qt`, public. Code is pushed
  and verified at `b15aa51`; check whether the closing records commit is pushed.
  Last release: `v0.2.0`. Milestone 18 is under "Unreleased" in the changelog.
- **Done:** [Milestone 18](ROADMAP.md#18-licensing-guidance-and-setup--complete)
  ([verification](DEVELOPMENT.md#milestone-18-verification),
  [ADR 0023](decisions/0023-licensing-setup.md)).
- **Since then:** the CLI, its tests and the agent skill moved to
  [App Kit](https://github.com/OscarLawrence/app-kit)
  ([ADR 0024](decisions/0024-shared-cli.md)). `generated-ios.yml` has not run
  since that change.
- **Next:** no milestone is planned. Ask the owner what to do.
- **Open items:** `qt-notices` and `check --release` on Windows, macOS and iOS
  packages, iOS device checks, Android AAB and relink kit, mobile builds of the
  reference apps with notices, and legal review before any app distribution.
- **Hosted runs:** macOS runners are sometimes not assigned; that job then shows
  as cancelled and only needs a rerun.
- **Local tools:** Ninja is in `out/m5/ninja/usr/bin`. Android:
  `source out/m10/android-env.sh`, then `NAK_ANDROID_QT="$work/qt-sdk/6.12.1"`.
  Qt sources and the rebuilt Qt are in ignored `out/m18/` (large; safe to delete).

## Fresh session

```text
Continue App Kit for Qt on main. Read AGENTS.md, docs/HANDOFF.md and
docs/STATUS.md, check Git status and history, and run the baseline. Milestone 18
is complete; tell me the open items and ask what to do next. Ask before pushing,
tagging, hosted runs, configuration changes, signing or publishing.
```
