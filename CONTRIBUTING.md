# Contributing

Bug reports and focused pull requests are welcome. For a larger change, open an
issue first. Report security problems as described in [SECURITY](SECURITY.md).

## Set up and check

You need CMake 3.25+, a C++20 compiler and Qt 6.12.1. Ninja
is optional; use the `dev-make` preset without it.

```sh
cmake --preset dev
cmake --build --preset dev
ctest --preset dev --output-on-failure --no-tests=error
cmake --build --preset dev --target all_qmllint
```

More commands are in [Development](docs/DEVELOPMENT.md).

## Where changes go

- `templates/`: what a new app starts with. The CLI that writes it, its tests and the agent skill are in
  [App Kit](https://github.com/OscarLawrence/app-kit). To check a template change, commit it and run the
  [generator check](docs/DEVELOPMENT.md#generator-and-snapshot-workflow) there.
- `kit/`: the shared toolkit. A change reaches generated apps only after the
  [snapshot is refreshed](docs/DEVELOPMENT.md#generator-and-snapshot-workflow).
- `examples/`: reference apps. Do not edit their `third_party/` directories.

## Expectations

- Add a test for changed behaviour, and keep warnings visible.
- Include screenshots for layout changes.
- Say which platforms you ran. Do not claim support for one you did not.
- Keep personal paths, credentials and signing material out of commits.
- Record the source, commit and license of anything imported.
- Contributions are accepted under the [MIT license](LICENSE).

Contributor conventions for coding agents are in [AGENTS](AGENTS.md).
