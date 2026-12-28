# Blood app

Read `README.md` first.

- Change the app in `src/view.blood` and its checklist-specific backup, language, and test files.
- Keep host operations in event handlers. Use `Platform` for storage, updates, backup and wake lock.
  Change displayed state after a successful save. Keep damaged data available for recovery.
- `src/kit/`, the web and desktop entry points, `web/js/`, `web/ui.wgsl`, `web/sw.js`, `scripts/`,
  and `packaging/` belong to the kit. Bring changes to those files back to the kit repository.
- Run `blood check`, `blood test`, `blood lint`, the web and native builds, and the browser tests.
  After a visual change, look at the app at phone and wider sizes. Record the system and checks performed.
