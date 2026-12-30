# Blood App Kit

An App Kit starter for installable, offline web apps and optional Linux desktop apps in Blood.
The kit itself is a working checklist with local storage, backups, and tests. App Kit copies it
and fills in its identity.

- `src/view.blood`, the checklist backup and language files, and their tests are the example app.
- `src/kit/` provides `Platform` and the shared UI helpers. The browser bridge reports storage, theme,
  language, backup selection and update changes through one host event. Native storage uses atomic file writes.
- `src/web.blood` and `src/desktop.blood` connect the same view to each host.
- `web/js/bridge.js` handles browser services. The other host files build on Blood's browser host.
  `web/sw.js` serves the complete version in use until the person accepts a downloaded update.
- The web shell uses `<app-install>`, the same install component as the PWA kit.
- `e2e/` contains the Chromium tests. `README.md.in` is the generated app README.

## Verify

```sh
export PATH="$HOME/.blood/bin:$PATH"
blood check
blood test
blood lint
bash scripts/build-web.sh
bash scripts/build-native.sh
npm ci --prefix e2e
npm exec --prefix e2e -- playwright install chromium
node e2e/browser.cjs
```

Serve `dist/` on localhost or HTTPS. Run `./dist/blood-app-kit` from a Linux desktop session.
The generated README lists the required tools and explains app storage and backups.

## Identity

The generator sets the package and desktop launcher slug, `APP_SLUG` used for native storage and
backup identity, and the web and desktop display names. It keeps the manifest description available
for the app developer to edit. Web storage and update caches are scoped by the deployed URL.
