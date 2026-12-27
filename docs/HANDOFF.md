# Handoff: Milestone 18, hosted Windows and macOS build open

- **Repository:** `main` of `OscarLawrence/app-kit-for-qt`, public. `origin/main`
  is at `64a41fc`; the later Windows fix is **not pushed**. Last release: `v0.2.0`.
- **Done:** [Milestone 18](ROADMAP.md#18-licensing-guidance-and-setup--in-progress)
  acceptance criteria are met, including the iOS Simulator check
  ([verification](DEVELOPMENT.md#milestone-18-verification),
  [ADR 0023](decisions/0023-licensing-setup.md)).
- **Remaining:** with approval, push and read `build.yml` on Windows and macOS.
  It is the first hosted build of the new template there (plugin trimming,
  re-signing). Then mark the milestone complete.
- **Open items:** iOS device checks, Android AAB and relink kit, mobile builds of
  the reference apps with notices, and legal review before any app distribution.
- **Local tools:** Ninja is in `out/m5/ninja/usr/bin`. Android:
  `source out/m10/android-env.sh`, then `NAK_ANDROID_QT="$work/qt-sdk/6.12.1"`.
  Qt sources and the rebuilt Qt are in ignored `out/m18/` (large; safe to delete).

## Fresh session

```text
Continue App Kit for Qt on main. Read AGENTS.md and docs/HANDOFF.md, check Git
status and history, and run the baseline. Finish Milestone 18: with my approval,
push, read the Windows and macOS build, fix what it finds and close the
milestone. Ask before pushing, tagging, hosted runs, configuration changes,
signing or publishing.
```
