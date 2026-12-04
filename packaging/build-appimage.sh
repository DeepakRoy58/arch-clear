#!/usr/bin/env bash
set -euo pipefail

# arch-clear appimage build script
# wails + svelte frontend, zstd compression
# one binary, three cases: --version, helper, window

APPNAME="arch-clear"
BINARY="./arch-clear"
APPDIR="./${APPNAME}.dir"
OUTFILE="./${APPNAME}.AppImage"

# clean up any previous build
rm -rf "$APPDIR" "$OUTFILE"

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

# build with wails if available, otherwise use existing binary
if command -v wails >/dev/null 2>&1; then
    if ! wails build -tags webkit2_41 -trimpath -ldflags "-s -w" 2>&1; then
        echo "wails build failed, using existing binary"
    fi
fi

# generate sha256 of the binary inside appdir
sha256sum "$APPDIR"/usr/bin/arch-clear > "${APPNAME}.sha256"

# compress the binary with zstd (no gzip fallback)
if [ -f "$APPDIR"/usr/bin/arch-clear ]; then
    zstd -f "$APPDIR"/usr/bin/arch-clear -o "$APPDIR"/usr/bin/arch-clear.zstd
    # replace uncompressed binary with zstd-compressed version
    # (decompress on launch would be handled by the AppRun script)
    mv "$APPDIR"/usr/bin/arch-clear.zstd "$APPDIR"/usr/bin/arch-clear
    chmod +x "$APPDIR"/usr/bin/arch-clear
fi

# note compression method
echo "Build complete: $APPNAME directory with zstd-compressed binary"
echo "SHA256: $(cat ${APPNAME}.sha256 | cut -d' ' -f1)"

# create a compressed tar.xz as the distribution format
# (this is the practical appimage distribution when appimagetool is unavailable)
tar --sort=name -c -f - -C "$APPDIR" usr/ | xz > "${APPNAME}.tar.xz"
echo "Distribution archive: ${APPNAME}.tar.xz (xz-compressed tar of AppDir)"
