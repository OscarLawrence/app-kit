---
name: make-app
description: Create and build a local-first app with App Kit - an installable web app (PWA), a native Qt app for desktop and mobile, a Rust GPUI app for Linux, or a Blood app for web and Linux desktop. Use for a new app brief, a starter project, or work on an app that contains app-kit.json.
---

# Make an app

The CLI is `bin/app-kit` next to this file (`bin\app-kit.exe` on Windows). It carries every kit and creates
projects without a network or a checkout. Run it without arguments for its commands.

1. **Existing app?** If `app-kit.json` is in the project, read the project's `README.md` and `AGENTS.md` and
   continue at step 5. Don't create a new project.
2. **Choose the kit** from the brief: what the app does, where it must run and which system features it needs.
   - `pwa`: phone or desktop through a browser, installable, offline.
   - `qt`: native on Linux, macOS or Windows, optionally Android and iOS.
   - `gpui`: native on x86-64 Linux, in Rust. The youngest kit.
   - `blood`: installable web app (PWA), with an optional native Linux desktop build from the same Blood view.

   If more than one fits, recommend one and let the user decide. Agree on the slug and the parent directory. For
   `pwa`, `qt` and `blood`, agree on the name shown to users, too.
3. **Check the machine:** `app-kit doctor <kit>`. Ask before installing anything it reports as missing.
4. **Create the project:** `app-kit new <kit> <slug> --parent <directory>`. See `app-kit new <kit> --help` for the
   kit's options. The command never overwrites. Ask the
   user for the license of the app (proprietary or MIT) and the copyright holder, and pass `--license` and
   `--copyright-holder`. Don't choose for them.
5. **Build the app** by the generated `README.md`, and `AGENTS.md` where there is one. For `qt`, read `qt.md`
   next to this file first. For `blood`, read `blood.md` next to this file first. Replace the example with the
   requested workflow.
6. **Verify** with the project's own checks, then use the running app and look at it in light and dark. Say what
   you verified and on which system, and what you didn't.

`app-kit <kit>` lists the commands that only one kit has, such as licensing for Qt. Commit, push, sign or publish
only when the user asks for it.
