# App Kit for GPUI

Read `docs/ROADMAP.md`, `docs/HANDOFF.md`, and `docs/DEVELOPMENT.md` before editing. Check
`git status --short --branch` and review the current examples. Use the sibling
`../qt-app-kit` for workflow and project structure where relevant.

Use the roadmap's first-release acceptance criteria to choose the next task.
Tie example changes to a named kit capability or acceptance criterion when
choosing work. Record the current kit milestone in the handoff.

Keep the reference apps local-first. Prefer GPUI's public APIs and keep
application state separate from platform integration as the code grows.
Keep dependencies pinned and the lockfile committed. Run the development
checks and record which graphical behavior and platforms were verified.
