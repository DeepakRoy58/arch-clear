#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

APPIMAGETOOL="${APPIMAGETOOL:-appimagetool}"
if ! command -v "$APPIMAGETOOL" >/dev/null 2>&1; then
    printf 'error: appimagetool was not found; set APPIMAGETOOL to an installed executable\n' >&2
    exit 1
fi
if ! command -v rsvg-convert >/dev/null 2>&1; then
    printf 'error: rsvg-convert is required to create the AppImage icon\n' >&2
    exit 1
fi

WAILS="${WAILS:-wails}"
if ! command -v "$WAILS" >/dev/null 2>&1; then
    if [[ -x "$HOME/go/bin/wails" ]]; then
        WAILS="$HOME/go/bin/wails"
    else
        printf 'error: wails was not found; set WAILS to an installed executable\n' >&2
        exit 1
    fi
fi

SHA="$(git rev-parse --short HEAD)"
BUILT="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
LDFLAGS="-X arch-clear/internal/buildinfo.SHA=$SHA -X arch-clear/internal/buildinfo.Built=$BUILT"

"$WAILS" build -tags webkit2_41 -ldflags "$LDFLAGS"
BINARY="$ROOT/build/bin/arch-clear"
if [[ ! -s "$BINARY" ]]; then
    printf 'error: Wails did not produce %s\n' "$BINARY" >&2
    exit 1
fi

APPDIR="$(mktemp -d "${TMPDIR:-/tmp}/arch-clear-appdir.XXXXXX")"
trap 'rm -rf -- "$APPDIR"' EXIT
mkdir -p "$APPDIR/usr/bin" "$APPDIR/usr/share/applications" \
    "$APPDIR/usr/share/icons/hicolor/256x256/apps" \
    "$APPDIR/usr/share/icons/hicolor/scalable/apps"
install -m 0755 "$BINARY" "$APPDIR/usr/bin/arch-clear"
install -m 0644 packaging/arch-clear.desktop "$APPDIR/arch-clear.desktop"
install -m 0644 packaging/arch-clear.desktop "$APPDIR/usr/share/applications/arch-clear.desktop"
install -m 0644 packaging/arch-clear.svg "$APPDIR/arch-clear.svg"
install -m 0644 packaging/arch-clear.svg "$APPDIR/usr/share/icons/hicolor/scalable/apps/arch-clear.svg"
rsvg-convert -w 256 -h 256 packaging/arch-clear.svg -o "$APPDIR/arch-clear.png"
install -m 0644 "$APPDIR/arch-clear.png" "$APPDIR/.DirIcon"
install -m 0644 "$APPDIR/arch-clear.png" "$APPDIR/usr/share/icons/hicolor/256x256/apps/arch-clear.png"

cat >"$APPDIR/AppRun" <<'APPEOF'
#!/usr/bin/env sh
set -eu
exec "$(dirname "$0")/usr/bin/arch-clear" "$@"
APPEOF
chmod 0755 "$APPDIR/AppRun"
chmod 0755 "$APPDIR"

APPIMAGE_EXTRACT_AND_RUN=1 "$APPIMAGETOOL" --comp zstd "$APPDIR" "$ROOT/arch-clear-x86_64.AppImage"
(cd "$ROOT" && sha256sum arch-clear-x86_64.AppImage >arch-clear-x86_64.AppImage.sha256)
mkdir -p "$ROOT/dist"
cp "$ROOT/arch-clear-x86_64.AppImage" "$ROOT/dist/arch-clear-x86_64.AppImage"
cp "$ROOT/arch-clear-x86_64.AppImage.sha256" "$ROOT/dist/arch-clear-x86_64.AppImage.sha256"
printf 'created %s\n' "$ROOT/arch-clear-x86_64.AppImage"
printf 'dist %s\n' "$ROOT/dist/arch-clear-x86_64.AppImage"
printf 'sha256 %s\n' "$(cut -d' ' -f1 "$ROOT/arch-clear-x86_64.AppImage.sha256")"
