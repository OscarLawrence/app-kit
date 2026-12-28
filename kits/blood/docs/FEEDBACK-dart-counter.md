# Feedback from the dart counter

Date: 2026-12-28. App: `dart-counter`, made with `app-kit new blood` from kit commit `c224973`. It has about 4,000
lines of Blood, seven screens, bots, statistics, backups, English and German.

**How this was checked:** comparing the app with the kit, reading both, and running both web builds in headless
Chromium 390 px wide (Canvas 2D, because no WebGPU adapter was available). `blood check` and the web and native builds
of the app pass on Omarchy x86-64 with Blood 0.0.25. The native window, a real phone, WebGPU, other browsers, file
import, the wake lock and screen readers were not checked. "Seen" below means observed in that run, "read" means found
in the code.

## Verdict

One view for web and desktop works for a real app. But the kit has no way to reach the host, so the app had to edit
files that belong to the kit: `web/js/window.js` (about 300 lines), `web/js/host.js`, `src/web.blood` and
`scripts/build-web.sh`. Those edits are the main thing to bring back. They should not be copied as they are: names are
specific to the app and some problems below are in them, too.

`render.js` and the renderer fallback in `host.js` are already in the kit.

## Problems in the kit

### 1. Installed apps never get an update (seen)

`web/sw.js` serves from the cache first, under the fixed name `<app>-shell-v1`. After changing `index.html` on the
server, three reloads still showed the old page. Unless the developer remembers to edit `CACHE`, users stay on the
first version. If they do edit it, `skipWaiting` and `clients.claim` replace the files under a running app without
asking.

The app's version works (seen): each build gets an ID, the old version stays in use, a notice offers the new one, and
the reload happens only after "Update now". It follows the web kit's `service-worker.ts`, `versions.ts` and
`updates.ts`. When taking it over:

- Name caches by scope, as the web kit does. The app uses the prefix `<app-id>-`, so two copies on one origin, or apps
  named `dart` and `dart-counter`, would treat each other's caches as their own versions (read).
- `APP_ID` and the cache prefix are repeated in `sw.js` and `window.js`. Use one source.
- The build ID is the time of the build, so identical content still announces an update (read). Use a hash of the files.

### 2. No storage (seen)

A reload empties the checklist. The README says so, but the contract requires that data is never lost silently, and
every real app needs this first.

### 3. No bridge to the host (read)

The kit's `openWindow` rejects every Wasm import. The app added a `Platform` service with a web and a native layer, 16
imports, and a linker wrapper that passes `--allow-undefined`. The service with two layers is a good design: the view
stays free of browser details. See "Suggested design".

### 4. Always dark, in a small box (seen)

The page and the view are fixed to dark, also when the system is light. The surface is 300 px high in the middle of the
window, which every app has to replace. The debug line "Blood / Wasm / Canvas 2D" is shown to users.

### 5. No example of tests (seen)

`blood test` finds no tests in a new app. The app has three, all for the game rules, and none for storage or backups. The
`ui` package has `ui.Window.headless` and `ui.FakeShell` for views, and the web kit has browser tests to copy.

### 6. Small things

- `app-kit new` replaces the manifest's `description` with the app's name.
- The generated README keeps `<your app name>` as a placeholder, although the generator knows the slug.
- Both READMEs and `AGENTS.md` tell developers not to edit `web/js/`, while every real app had to.

## Problems in the app's solution

Fix these when the code moves into the kit.

1. **Two open tabs lose data (seen).** Each tab writes its whole state. "Ann" added in tab 1 was gone after "Bob" was
   added in tab 2. The other tab must notice the change (`storage` event) or be stopped from writing (Web Locks).
2. **Theme changes are ignored (seen).** Light or dark is read once at the start. After switching the system to dark, the
   page around the app changed and the app stayed light.
3. **The error for a failed save is cut off (seen).** With storage full, the app correctly undoes the change and shows a
   notice, but the text ends at "If that doesn't help," because it does not wrap.
4. **Text wrapping is a guess (seen).** The app breaks lines by counting bytes times 0.47 of the font size. Line spacing
   came out uneven, and umlauts count twice. The label "Remove" is clipped in its button. `View.measure_text` exists,
   and so does `ui.engine.text_wrap`; look there first, then add one `paragraph` helper.
5. **The page language stays `en` (seen)** while the app shows German, so screen readers use the wrong voice.
6. **`localStorage` holds everything as one text (read).** It is limited to about 5 MB, and every change rewrites all
   data. IndexedDB would fit better, but it is asynchronous. See the open question.
7. **Side effects in `draw` (read).** `Platform.wake_set`, `now_ms` and `update_ready` are called on every frame. Drawing
   should only read the model.
8. **Polling (read).** The file picker is polled every 150 ms for up to 45 seconds and then given up silently. The
   protection status is polled, too. The host already wakes the view for updates with `blood:refresh`, which sends a
   fake resize. A real host event would replace all of this.
9. **Native gaps (read).** The desktop build is always dark, cannot load a backup, and overwrites a backup in
   `~/Downloads` made on the same day. The app data path contains the app's name in code. A failing `Fs.exists` counts as
   "no data", so the next save could replace data that could not be read.
10. **Fixed names (read).** The `dc_` symbols, the storage key fallback and the supported languages are written into
    `window.js`.

What worked and should stay: damaged data is reported and kept, not overwritten (seen); a failed save undoes the change
(seen); native saves write a temporary file and rename it; a backup is checked completely before it replaces anything;
the app works offline (seen).

## Suggested design

- `src/kit/platform.blood`: the `Platform` service with a web and a native layer, owned by the kit. Neutral symbol names
  such as `host_*`. Capabilities as named fields, not bits.
- `web/js/bridge.js`: the browser side in its own file, so that `window.js` and `host.js` stay close to Blood's originals.
  They need one small hook: pass imports in, and deliver one "host changed" event to the view.
- One host event covers theme, language, update ready, file chosen, storage changed elsewhere and protection status.
- `src/kit/ui.blood`: theme colors for light and dark, button, field, card, notice, page header, scrolling page and
  paragraph. The dart counter's helpers are a start. Add only what the example uses.
- The example checklist becomes a real small app: it stores its items, has settings with backup and update notice, and
  has tests. `src/view.blood` stays the file to replace.

## Order

1. Bridge and platform service, storage with two-tab safety, tests.
2. Updates with consent.
3. Light and dark, full-height layout, paragraph and notice helpers.
4. Backup, wake lock, language.
5. READMEs, `AGENTS.md`, `make-app/blood.md`, the generator's `Owned` and edits, then the snapshot.

## Open question

Storage can stay on `localStorage`, which is simple and answers at once but is limited to about 5 MB, or move to
IndexedDB, which has room but needs saves that finish later. Contract: "show new state once it is stored". Suggestion:
start with `localStorage` behind `Platform`, report a full store clearly, and move only when an app needs the space.

## Kit follow-up

| Feedback | Result |
| --- | --- |
| Host access and polling | Shared Platform service, separate browser bridge and one host-change event. The checklist reads host state during initialization and in handlers. |
| Storage and concurrent tabs | Local storage scoped to the app URL. Web Locks and a stale-value check protect writes. The native layer checks read errors and saves atomically. |
| Offline and updates | Complete caches are isolated by scope. Builds are identified by their contents and the shell stays on its current version until consent. |
| Full-height view, theme and text | Scrollable full-height web shell, live browser appearance, measured notice wrapping, and themed labels. Native starts with the palette indicated by `GTK_THEME` and defaults to light. Live desktop theme changes are still open. |
| Backups, wake lock and language | Versioned backups are checked before confirmation. Native export uses unique names and native import accepts a file path. Browser wake lock follows the saved setting. The page language follows the displayed English or German. |
| Generated app | The checklist, Platform, layout helpers and tests ship with the kit. The generator inserts the slug and display name, records kit-owned files, and preserves the manifest's description. |

The old web starter failed the update regression in Chromium. A browser run against the dart counter's
existing build also reproduced the lost first write across two tabs. The dart counter was read only.

Verified on Linux x86-64 with Blood 0.0.25 and headless Chromium using Canvas 2D. Blood check, tests, lint,
web and native builds passed. Chromium exercised reload, two tabs, a concurrent stale write, full,
damaged and unreadable stores, offline, update consent, theme changes, German, backup download and
restore, and wake-lock request and release with a mock. Inspected 390 px and 1200 px screenshots and the
wrapped storage notice at 280 px.

### Native Linux verification

Generated `blood-native-smoke` from the snapshot pinned at `1de7491` using App Kit at
`9303ab4`. Blood 0.0.25 (store vintage `e480e909`) passed `blood check`, all four
Blood tests, and the native build. The binary opened as a native Wayland window on
Linux x86-64 in Hyprland 0.57.2. The run used isolated home and data directories.

- Tab and Shift+Tab moved focus through checklist controls. Space and Enter toggled
  items. The window closed with exit status 0, and the next launch showed the saved checklist.
- Two successive uses of **Save backup** produced distinct JSON files in Downloads.
  Both contained the expected checklist state. **Read backup** rejected a file with
  an invalid checklist payload and preserved the current checklist on disk. Reading
  a valid backup left the saved state intact until **Replace checklist** was
  activated. The restored checklist persisted across another restart.
- The rendered checklist used the light palette with `GTK_THEME` unset and the dark
  palette when launched with `GTK_THEME=Adwaita:dark`.

The installed Blood 0.0.25 event definitions and native runner expose no system
appearance-change event. `ui.Window.set_theme` applies a theme chosen by the app.
`ui.Window.post_event` and `ui.Window.watch_fd` provide ways to deliver app-defined
events, which would still need a Linux appearance source and a native event loop
that handles the custom event. Live system appearance remains open on Linux.

Browser wake-lock behavior on a physical device, WebGPU, other browsers, mobile
hardware, screen readers and Arch packaging were not verified.
