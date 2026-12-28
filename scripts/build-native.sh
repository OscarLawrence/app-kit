#!/usr/bin/env bash
# Build the optional Linux desktop binary into dist/.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

pkg=$(sed -n 's/^[[:space:]]*name:[[:space:]]*"\([^"]*\)".*/\1/p' package.blood | head -n1)
[[ -n $pkg ]] || { echo "package.blood has no package name" >&2; exit 1; }
blood=${BLOOD:-blood}
if ! command -v "$blood" >/dev/null 2>&1; then
    echo "Blood was not found. Install Blood 0.0.25 and add ~/.blood/bin to PATH." >&2
    exit 1
fi

mkdir -p dist
"$blood" build preview.main -o "dist/$pkg"
echo "Built dist/$pkg. Run it from a desktop session."
