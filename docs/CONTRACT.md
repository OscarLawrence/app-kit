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
- A generated app builds and runs without this CLI and without the kit's repository.

## The generated app

- `app-kit.json` records the kit, its version and its commit. Commit it with the app.
- `README.md` says how to build, test and run the app.
- Dependencies are pinned, with a lockfile where the technology has one.
- `LICENSE` holds the license the user chose with `--license` and `--copyright-holder`. A person at a terminal is
  asked; otherwise the app is proprietary. Notices for kit code are kept.

## Principles of the apps

- **Local first:** data stays on the device. No account, no telemetry and no request to others by default.
- **No silent data loss:** show new state once it is stored, show failed writes, and keep what the person typed.
- **For everyone:** keyboard use, visible focus, names for screen readers, scalable text, light and dark. Color
  never carries a meaning alone.
- **Honest claims:** state only what was verified, and on what.

## Not built yet

**Feedback.** It comes from building apps, not from the people who use them. A record in the app's repository holds
problems, workarounds and missing features, and a comparison with the pinned kit shows where the app had to change kit
code. A person approves anything before it leaves the app's repository.

**Design tokens.** Qt and the web kit share roles and colors, GPUI has its own smaller palette. One source should
produce all three.

**Store preparation.** To be added for the first app that needs it.
