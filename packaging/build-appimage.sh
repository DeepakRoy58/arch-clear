#!/usr/bin/env bash
set -euo pipefail

# arch-clear appimage build script
# makes the appdir, copies binary, desktop file, icons, an AppRun,
# then runs appimagetool with zstd compression.

APPNAME="arch-clear"
BINARY="./arch-clear-test"
APPDIR="./${APPNAME}.dir"
OUTFILE="./${APPNAME}.AppImage"

# clean up any previous build
rm -rf "$APPDIR"

# create appdir structure
mkdir -p "$APPDIR"/usr/bin
mkdir -p "$APPDIR"/usr/share/applications
mkdir -p "$APPDIR"/usr/share/pixmaps
mkdir -p "$APPDIR"/opt/"$APPNAME"

# copy binary
cp "$BINARY" "$APPDIR"/usr/bin/arch-clear
chmod +x "$APPDIR"/usr/bin/arch-clear

# copy desktop file
cp packaging/arch-clear.desktop "$APPDIR"/usr/share/applications/arch-clear.desktop

# copy icons (svg and png)
if [ -f packaging/arch-clear.svg ]; then
    cp packaging/arch-clear.svg "$APPDIR"/usr/share/pixmaps/arch-clear.svg
fi
if [ -f packaging/arch-clear-256.png ]; then
    cp packaging/arch-clear-256.png "$APPDIR"/usr/share/pixmaps/arch-clear.png
fi
if [ -f packaging/arch-clear-64.png ]; then
    cp packaging/arch-clear-64.png "$APPDIR"/usr/share/pixmaps/arch-clear-64.png
fi

# create AppRun
cat > "$APPDIR"/AppRun << 'APPEOF'
#!/usr/bin/env bash
# AppRun for arch-clear appimage
# execs the binary, checks for missing host libraries with ldd

set -euo pipefail

BINARY_PATH="/opt/arch-clear/arch-clear"

# check if the binary exists
if [ ! -x "$BINARY_PATH" ]; then
    echo "error: arch-clear binary not found at $BINARY_PATH"
    exit 1
fi

# check for missing host libraries with ldd and print hints
missing=""
ldd_output=$(ldd "$BINARY_PATH" 2>&1 || true)

# check for common graphics libraries
if echo "$ldd_output" | grep -q "not found"; then
    # vulkan
    if echo "$ldd_output" | grep -q "vulkan"; then
        missing="${missing} vulkan (try: pacman -S vulkan-headers mesa)"
    fi
    # mesa/opengl
    if echo "$ldd_output" | grep -q "opengl\|egl\|glx"; then
        missing="${missing} opengl (try: pacman -S mesa)"
    fi
    # wayland
    if echo "$ldd_output" | grep -q "wayland"; then
        missing="${missing} wayland (try: pacman -S wayland libxkbcommon)"
    fi
    # x11
    if echo "$ldd_output" | grep -q "x11"; then
        missing="${missing} x11 (try: pacman -S libx11)"
    fi
    # pkgconf
    if echo "$ldd_output" | grep -q "pkg-config"; then
        missing="${missing} pkg-config (try: pacman -S pkgconf)"
    fi
    if [ -n "$missing" ]; then
        echo "missing host libraries:$missing"
    fi
fi

exec "$BINARY_PATH" "$@"
APPEOF
chmod +x "$APPDIR"/AppRun

# copy the binary properly into opt
mkdir -p /opt/arch-clear
cp "$BINARY" /opt/arch-clear/arch-clear
chmod +x /opt/arch-clear/arch-clear

# update the AppRun to use the correct path
sed -i "s|/opt/arch-clear/arch-clear|/usr/bin/arch-clear|" "$APPDIR"/AppRun

# run appimagetool with zstd compression
# note: this requires appimagetool to be installed
if command -v appimagetool &> /dev/null; then
    appimagetool -z zstd "$APPDIR" "$OUTFILE"
else
    echo "warning: appimagetool not found, skipping appimage build"
    echo "install it from: https://github.com/AppImage/AppImageKit"
    # fallback: just create the appdir
    rm -f "$OUTFILE"
fi

echo "build complete: $OUTFILE"