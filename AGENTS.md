# App Kit for GPUI

Read `docs/HANDOFF.md` and `docs/DEVELOPMENT.md` before editing. Check
`git status --short --branch` and review the current examples. Use the sibling
`../qt-app-kit` for workflow and project structure where relevant.

Keep the reference apps local-first. Prefer GPUI's public APIs and keep
application state separate from platform integration as the code grows.
Keep dependencies pinned and the lockfile committed. Run the development
checks and record which graphical behavior and platforms were verified.
