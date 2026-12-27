# App Kit for web apps

A starter that apps copy. Read `README.md` first.

- Keep it small. Add something only when a real app needs it, or when code proven in an app returns here.
  No generator, component library, routing library or state library.
- `src/kit` is reusable and knows nothing about notes. The one exception is `language.ts`, which reads the
  app's German table. `src/app` is the example that a new app replaces.
- Prefer platform APIs. Every dependency needs a reason in the README and an exact version.
- No request to another server, no analytics, no accounts. The content security policy in `vite.config.ts`
  enforces this. Don't loosen it to make something work.
- Data exists only on the person's device. Never edit a released migration, add another. When the shape of the
  data changes, raise the backup version and keep reading older files. Never change `APP_ID` after release.
- Show new state only after it is stored. Show every failed write, and keep what the person typed.
- Never restart or update the app without consent, and don't offer it while something is unfinished: pass
  `busy` to `UpdateNotice`.
- Every text goes through `t()` with a German translation. Write German for people who aren't technical.
- Use the color roles from `tokens.css`, `rem` for text and at least `--touch-target` for anything to touch.
  Never set a root font size in px. Color never carries a meaning alone.
- Run `npm run check` and `npm run test:browser` before committing. After visual changes, look at the images in
  `screenshots/`. Passing tests don't prove that a page looks right.
- State only what was verified, and on what.
