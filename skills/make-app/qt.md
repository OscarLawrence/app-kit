# Qt apps

- Name the targets the brief needs when checking the machine: `app-kit doctor qt --platforms desktop`. Desktop is the
  default and always included. Add mobile targets only when the brief asks for them, with
  `--platforms desktop,android,ios`. They share the backend and QML; follow the README's Android or iOS section. A
  generated iOS starter has only been built and launched on the Simulator, so claim no more than you have checked.
- Agree on a reverse-DNS app ID that the user controls and on the QML URI: `--app-id com.example.ExampleTool
  --qml-uri Example.Tool`. Ask whether the user bought a commercial Qt license (`--qt-license lgpl|commercial`).
- Keep C++ responsible for state and work, and bind typed state into the QML view. Use Qt services before adding
  platform dependencies. Omarchy appearance and language are optional and read-only.

## Verify

Run `cmake --preset dev`, `cmake --build --preset dev`, `ctest --preset dev --output-on-failure --no-tests=error` and
`cmake --build --preset dev --target all_qmllint`. Use `dev-make` when Ninja is absent and Make is available. Exercise
the actual user flow. Run the README's `--capture` command and inspect compact, normal, light and dark layouts and
keyboard focus.

Stage with the `package` preset and exercise the staged app with `cmake -P packaging/check.cmake`. The README has the
commands for Arch, an unsigned macOS DMG and unsigned Windows packages, and there is a native CI matrix. Record the
platforms and packages you verified.

For a real local install, confirm the destination and use
`cmake --install out/build/dev --prefix <approved-prefix>`.

## Before any distribution

Keep `licensing/licensing.json` and `THIRD_PARTY.md` current. Run `app-kit qt license <project>` and follow the next
steps it lists with the user. Mobile packages need their own notices and a relink kit; see the generated
`THIRD_PARTY.md`. Never fill in `legal_review`, `reviewed_runtimes` or a source address yourself: those record what a
person did. A passing `check --release` is not legal clearance.
