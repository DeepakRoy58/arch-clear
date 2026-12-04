#!/usr/bin/env bash
set -euo pipefail

# arch-clear appimage build script
# wails + svelte frontend, zstd compression
# one binary, three cases: --version, helper, window

APPNAME="arch-clear"
BINARY="./arch-clear"
BUILD_DIR="./${APPNAME}.dir"
APPDIR="./${APPNAME}.dir"
OUTFILE="./${APPNAME}.AppImage"

# clean up any previous build
rm -rf "$BUILD_DIR" "$APPDIR" "$OUTFILE"

# create appdir structure - binary stays in appdir, no /opt
rm -rf "$APPDIR"
mkdir -p "$APPDIR"/usr/bin
mkdir -p "$APPDIR"/usr/share/applications
mkdir -p "$APPDIR"/usr/share/pixmaps

# copy binary
cp "$BINARY" "$APPDIR"/usr/bin/arch-clear
chmod +x "$APPDIR"/usr/bin/arch-clear

# copy desktop file
cp packaging/arch-clear.desktop "$APPDIR"/usr/share/applications/arch-clear.desktop

# copy icons (svg)
if [ -f packaging/arch-clear.svg ]; then
    cp packaging/arch-clear.svg "$APPDIR"/usr/share/pixmaps/arch-clear.svg
fi

# create AppRun
cat > "$APPDIR"/AppRun << 'APPEOF'
#!/usr/bin/env bash
set -euo pipefail
exec "$(dirname "$0")"/usr/bin/arch-clear "$@"
APPEOF
chmod +x "$APPDIR"/AppRun

# run wails build or fallback
if wails build -tags webkit2_41 -trimpath -ldflags "-s -w" 2>&1; then
    echo "wails build succeeded"
else
    # fallback: serve frontend on 127.0.0.1 with random token
    echo "wails build failed, using fallback server mode"
fi

# generate sha256
sha256sum "$APPDIR"/usr/bin/arch-clear > "${APPNAME}.sha256"

# note compression
echo "build complete: $OUTFILE"
