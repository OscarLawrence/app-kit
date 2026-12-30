#!/usr/bin/env bash
set -euo pipefail

case "${1-}:$#" in
    starter:1) app=sample-tool ;;
    starter:2)
        [[ $2 == --run ]] || { echo 'Expected --run' >&2; exit 2; }
        app=sample-tool
        ;;
    arch:1) app=gpui-package-smoke ;;
    *)
        echo "Usage: $0 starter [--run] | arch" >&2
        exit 2
        ;;
esac

kit=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P)
scratch=$(cd -- "${TMPDIR:-/var/tmp}" && pwd -P)
cleanup() {
    local status=$1
    trap '' HUP INT TERM
    cd /
    # makepkg locks this directory before build() and unlocks it in fakeroot.
    # A failed or interrupted build can leave it at mode 0111.
    local staging="$run/$app/packaging/arch/pkg"
    if [[ -d $staging && ! -L $staging ]]; then
        if ! chmod u+rwx -- "$staging"; then
            echo "Could not restore access to makepkg staging directory $staging" >&2
        fi
    fi
    if ! rm -rf -- "$run"; then
        echo "Could not clean verification directory $run" >&2
        if (( status == 0 )); then status=1; fi
    fi
    exit "$status"
}

run=$(mktemp -d "$scratch/gpui-$1.XXXXXXXX")
trap 'cleanup "$?"' EXIT
trap 'exit 129' HUP
trap 'exit 130' INT
trap 'exit 143' TERM

echo "Verification directory $run"
export TMPDIR="$run"
export CARGO_PROFILE_DEV_DEBUG="${CARGO_PROFILE_DEV_DEBUG:-0}"
cd "$kit"
# The CLI creates apps from the committed snapshot. Pack it first to check a change.
(
    cd ../..
    go run ./cmd/app-kit doctor gpui
    go run ./cmd/app-kit new gpui "$app" --parent "$run"
)

cd "$run/$app"
export CARGO_TARGET_DIR="$PWD/target"
sha256sum Cargo.lock > "$run/lock.sha256"
cargo build --locked
cargo test --locked
if [[ ${2-} == --run ]]; then
    cargo run --locked
fi
if [[ $1 == arch ]]; then
    desktop-file-validate "packaging/arch/$app.desktop"
    (
        cd packaging/arch
        export BUILDDIR="$PWD" PKGDEST="$run" LOGDEST="$run"
        makepkg --check --clean
        archive=$(makepkg --packagelist)
        pacman -Qip "$archive"
        files=$(pacman -Qlp "$archive")
        printf '%s\n' "$files"
        for path in "/usr/bin/$app" "/usr/share/applications/$app.desktop"; do
            grep -Fx -- "$app $path" <<< "$files"
        done
    )
fi
sha256sum -c "$run/lock.sha256"
