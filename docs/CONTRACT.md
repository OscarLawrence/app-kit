# What every kit has in common

A kit is free in its technology and bound by this contract. Something belongs here once more than one kit needs it.

## Commands

| Command            | What it guarantees                                                                                  |
| ------------------ | --------------------------------------------------------------------------------------------------- |
| `new <kit> <slug>` | Works offline. Checks all input first, then creates a complete project or nothing. Never overwrites. |
| `doctor [kit]`     | Only looks. Names each missing requirement with a fix, and fails if a required one is missing.       |
| `<kit> <command>`  | For what only one technology needs, such as Qt licensing.                                           |

- A slug has 1 to 64 lowercase letters, digits and single hyphens, and starts with a letter.
- A kit that can show another name to people accepts `--display-name`. The default is made from the slug.
- Exit status 2 means the command was called wrongly, 1 means it failed.
- A generated app builds and runs without this CLI and without this repository.
- Every web export is an installable PWA with a manifest, icons, and offline shell. Its default screen
  offers the shared `<app-install>` component, which uses the browser prompt when available and
  gives manual instructions otherwise. The component ships with the generated app and can be
  placed elsewhere in its UI.
- The service worker of a web export installs a version only when every file matches the digests from its build.
  The person decides when to switch to it.

## The generated app

- `app-kit.json` records the kit, its version, its commit and the checksums of the files that belong to the kit.
  Commit it with the app, and don't update the checksums by hand.
- `README.md` says how to build, test and run the app.
- Dependencies are pinned, with a lockfile where the technology has one.
- `LICENSE` holds the license the user chose with `--license` and `--copyright-holder`. A person at a terminal is
  asked; otherwise the app is proprietary. Notices for kit code are kept.

## Principles of the apps

- **Local first:** data stays on the device. No account, no telemetry and no request to others by default.
- **No silent data loss:** show failed writes, and keep what the person typed. A change is made to a copy, stored, and
  only then shown. Data that cannot be read is reported and never overwritten. A second window cannot overwrite the
  first one's changes. A backup is checked completely before it replaces anything.
- **For everyone:** keyboard use, visible focus, names for screen readers, scalable text, light and dark. Color
  never carries a meaning alone.
- **Honest claims:** state only what was verified, and on what.

## Not built yet

**Store preparation.** `prepare` checks and packages an app for one store. It waits for the first real app that is
going to a store.

**Feedback.** It comes from finished apps, not from the people who use them and not from free-form notes. `prepare`
writes a report from facts: the kit and its version, the store, the kit files the app changed, and the checks that
failed on the way. A person sees the report and decides whether to send it. It never contains the app's code.

**Design tokens.** Qt and the web kit share roles and colors, GPUI has its own smaller palette. One source should
produce all three.
