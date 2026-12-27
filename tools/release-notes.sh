#!/bin/sh
# Prints the newest version in CHANGELOG.md, or with --notes its section.
set -eu
cd "$(dirname -- "$0")/.."
version=$(sed -n 's/^## \([0-9].*\)$/\1/p' CHANGELOG.md | head -n 1 | tr -d '\r')
if ! printf '%s\n' "$version" | grep -Eqx '[0-9]+\.[0-9]+\.[0-9]+'; then
    echo "release-notes: the newest version in CHANGELOG.md is not like 1.2.3: '$version'" >&2
    exit 1
fi
if [ "${1-}" != --notes ]; then
    echo "$version"
    exit
fi
notes=$(awk -v heading="## $version" '{ sub(/\r$/, "") } $0 == heading { on = 1; next } /^## / { on = 0 } on' CHANGELOG.md)
if [ -z "$notes" ]; then
    echo "release-notes: $version has no notes" >&2
    exit 1
fi
printf '%s\n' "$notes"
