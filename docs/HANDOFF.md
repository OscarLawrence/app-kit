# Handoff: Milestone 18, iOS Simulator check open

- **Repository:** `main` of `OscarLawrence/app-kit-for-qt`, public. Local commits
  after `74b9b7e` are **not pushed**. Last release: `v0.2.0`.
- **Done:** [Milestone 18](ROADMAP.md#18-licensing-guidance-and-setup--in-progress)
  is implemented and [verified locally](DEVELOPMENT.md#milestone-18-verification)
  ([ADR 0023](decisions/0023-licensing-setup.md)).
- **Remaining for M18:** with approval, push and run `generated-ios.yml`, which
  now checks the iOS `.app` and a seeded violation; read its artifacts; then mark
  the milestone complete. Expect to adjust file classification for Xcode output.
- **Note:** pushing `main` also runs `build.yml`, which exercises the new
  template on Windows and macOS for the first time (plugin trimming, re-signing).
- **Open items:** iOS device checks, Android AAB and relink kit, mobile builds of
  the reference apps with notices, and legal review before any app distribution.
- **Local tools:** Ninja is in `out/m5/ninja/usr/bin`. Android:
  `source out/m10/android-env.sh`, then `NAK_ANDROID_QT="$work/qt-sdk/6.12.1"`.
  Qt sources and the rebuilt Qt are in ignored `out/m18/` (large; safe to delete).

## Fresh session

```text
Continue App Kit for Qt on main. Read AGENTS.md and docs/HANDOFF.md, check Git
status and history, and run the baseline. Finish Milestone 18: with my approval,
push and run generated-ios.yml, fix what it finds and close the milestone. Ask
before pushing, tagging, hosted runs, configuration changes, signing or publishing.
```
