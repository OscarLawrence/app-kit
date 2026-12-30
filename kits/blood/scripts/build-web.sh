#!/usr/bin/env bash
# Build the installable web app into dist/.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

pkg=$(sed -n 's/^[[:space:]]*name:[[:space:]]*"\([^"]*\)".*/\1/p' package.blood | head -n1)
[[ -n $pkg ]] || { echo "package.blood has no package name" >&2; exit 1; }
blood=${BLOOD:-blood}
if ! command -v "$blood" >/dev/null 2>&1; then
    echo "Blood was not found. Install Blood 0.0.25 and add ~/.blood/bin to PATH." >&2
    exit 1
fi

# wasm-ld may live in a Rust toolchain when the system lld is not on PATH.
if [[ -z ${BLOOD_WASM_LD:-} ]] && ! command -v wasm-ld >/dev/null 2>&1 && command -v rustc >/dev/null 2>&1; then
    wasm_ld=$(find "$(rustc --print sysroot)/lib/rustlib" -path '*/bin/gcc-ld/wasm-ld' -type f 2>/dev/null | head -n1 || true)
    if [[ -n $wasm_ld ]]; then export BLOOD_WASM_LD=$wasm_ld; fi
fi

# Blood 0.0.25 applies common linker flags to native tests as well.
# Pass the Wasm import flag through a wrapper for this build only.
wasm_ld=${BLOOD_WASM_LD:-$(command -v wasm-ld || true)}
[[ -n $wasm_ld ]] || { echo "Install wasm-ld or set BLOOD_WASM_LD." >&2; exit 1; }
wrapper=$(mktemp -d /tmp/blood-wasm-linker.XXXXXXXX)
trap 'rm -rf -- "$wrapper"' EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
cat > "$wrapper/wasm-ld" <<'WRAPPER'
#!/usr/bin/env bash
exec "$BLOOD_APP_WASM_LD" --allow-undefined "$@"
WRAPPER
chmod +x "$wrapper/wasm-ld"
export BLOOD_APP_WASM_LD="$wasm_ld" BLOOD_WASM_LD="$wrapper/wasm-ld"

rm -rf dist
mkdir -p dist/icons
cp web/index.html web/manifest.webmanifest web/sw.js web/ui.wgsl dist/
cp web/icons/*.png dist/icons/
cp web/js/{install-button.js,wake-lock.js,bridge.js,versions.js,abi.js,trap.js,host.js,window.js,render.js,editor.js} dist/

"$blood" build "$pkg" --cdylib --target wasm32-unknown-unknown -o dist/surface.wasm
python3 scripts/version-web.py
echo "Built dist/. Serve it with: python3 -m http.server 8080 --directory dist"
