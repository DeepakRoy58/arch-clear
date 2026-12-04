#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

APPIMAGETOOL="${APPIMAGETOOL:-appimagetool}"
if ! command -v "$APPIMAGETOOL" >/dev/null 2>&1; then
    printf 'error: appimagetool was not found; set APPIMAGETOOL to an installed executable\n' >&2
    exit 1
fi

wails build -tags webkit2_41
BINARY="$ROOT/build/bin/arch-clear"
if [[ ! -s "$BINARY" ]]; then
    printf 'error: Wails did not produce %s\n' "$BINARY" >&2
    exit 1
fi

APPDIR="$(mktemp -d "${TMPDIR:-/tmp}/arch-clear-appdir.XXXXXX")"
trap 'rm -rf -- "$APPDIR"' EXIT
mkdir -p "$APPDIR/usr/bin" "$APPDIR/usr/share/applications" "$APPDIR/usr/share/icons/hicolor/scalable/apps"
install -m 0755 "$BINARY" "$APPDIR/usr/bin/arch-clear"
install -m 0644 packaging/arch-clear.desktop "$APPDIR/arch-clear.desktop"
install -m 0644 packaging/arch-clear.desktop "$APPDIR/usr/share/applications/arch-clear.desktop"
install -m 0644 packaging/arch-clear.svg "$APPDIR/arch-clear.svg"
install -m 0644 packaging/arch-clear.svg "$APPDIR/.DirIcon"
install -m 0644 packaging/arch-clear.svg "$APPDIR/usr/share/icons/hicolor/scalable/apps/arch-clear.svg"

cat >"$APPDIR/AppRun" <<'APPEOF'
#!/usr/bin/env sh
set -eu
exec "$(dirname "$0")/usr/bin/arch-clear" "$@"
APPEOF
chmod 0755 "$APPDIR/AppRun"

APPIMAGE_EXTRACT_AND_RUN=1 "$APPIMAGETOOL" --comp zstd "$APPDIR" "$ROOT/arch-clear-x86_64.AppImage"
(cd "$ROOT" && sha256sum arch-clear-x86_64.AppImage >arch-clear-x86_64.AppImage.sha256)
printf 'created %s\n' "$ROOT/arch-clear-x86_64.AppImage"
printf 'sha256 %s\n' "$(cut -d' ' -f1 "$ROOT/arch-clear-x86_64.AppImage.sha256")"
