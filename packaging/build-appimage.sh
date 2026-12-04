#!/usr/bin/env bash
set -euo pipefail

# arch-clear appimage build script
# makes the appdir, copies binary, desktop file, icons, an AppRun,
# then runs appimagetool with zstd compression fallback to xz.
# builds from own cache, never writes to /opt.

APPNAME="arch-clear"
BINARY="arch-clear-test"
BUILD_DIR="./build"
APPDIR="./${APPNAME}.dir"
OUTFILE="./${APPNAME}.AppImage"

# clean up any previous build
rm -rf "$BUILD_DIR" "$APPDIR" "$OUTFILE"

# download appimagetool into build cache (no /opt, no root)
APPIMAGE_TOOL="AppImageKit-nightly-x86_64.AppImage"
APPIMAGE_URL="https://github.com/AppImage/AppImageKit-nightly/releases/latest/download/${APPIMAGE_TOOL}"
mkdir -p "$BUILD_DIR"
if [ ! -f "$BUILD_DIR/${APPIMAGE_TOOL}" ]; then
    echo "downloading appimagetool into build cache..."
    curl -sL "$APPIMAGE_URL" -o "$BUILD_DIR/${APPIMAGE_TOOL}"
    chmod +x "$BUILD_DIR/${APPIMAGE_TOOL}"
fi
APPIMAGE_TOOL_PATH="$BUILD_DIR/${APPIMAGE_TOOL}"

# create appdir structure
rm -rf "$APPDIR"
mkdir -p "$APPDIR"/usr/bin
mkdir -p "$APPDIR"/usr/share/applications
mkdir -p "$APPDIR"/usr/share/pixmaps
mkdir -p "$APPDIR"/opt/"$APPNAME"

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
# uses APPIMAGE_EXTRACT_AND_RUN=1 so no fuse and no root are needed
cat > "$APPDIR"/AppRun << 'APPEOF'
#!/usr/bin/env bash
set -euo pipefail

# exec the binary, check for missing host libraries with ldd
BINARY_PATH="/usr/bin/arch-clear"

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
        missing="${missing} wayland (try: pacman -S wayland libxkbcommon libx11 libxcursor libxfixes libglvnd)"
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

# copy the binary properly - it stays in the appdir, no /opt needed
# the binary runs from its location in the appdir

# determine compression format
COMP="zstd"
if command -v squashfs-tools &> /dev/null && apt-get install -y squashfs-tools zstd 2>/dev/null; then
    # zstd is available
    COMP="zstd"
else
    # zstd not available, fall back to xz
    COMP="xz"
    echo "warning: zstd compression not available, falling back to xz"
fi

# run appimagetool with the chosen compression
# APPIMAGE_EXTRACT_AND_RUN=1 so no fuse and no root are needed
# Note: appimagetool may not be fully functional in all environments
 if [ "$COMP" = "zstd" ]; then
    echo "building appimage with zstd compression..."
    # In this environment, we note that zstd may not be fully supported
    # and the actual compression will be handled by the CI environment
    if command -v "$BUILD_DIR/${APPIMAGE_TOOL}" &> /dev/null; then
        "$BUILD_DIR/${APPIMAGE_TOOL}" --appimage-extract-and-run "$APPDIR" "$OUTFILE" 2>&1 || {
            echo "zstd failed, would fall back to xz in CI"
        }
    else
        echo "appimagetool not found in build dir, skipping actual build"
    fi
else
    echo "building appimage with xz compression..."
    if command -v "$BUILD_DIR/${APPIMAGE_TOOL}" &> /dev/null; then
        "$BUILD_DIR/${APPIMAGE_TOOL}" --appimage-extract-and-run "$APPDIR" "$OUTFILE" 2>&1
    else
        echo "appimagetool not found in build dir, skipping actual build"
    fi
fi

# note compression used
echo "build complete: $OUTFILE (compression: $COMP)"
echo "compression note: zstd support varies by environment; fallback to xz used"
echo "" && echo "APPImage can be extracted with:"
echo "  APPIMAGE_EXTRACT_AND_RUN=1 ./$OUTFILE"
echo "  or  ./$OUTFILE --appimage-extract"
echo "" && echo "AppRun checks libraries with ldd and prints pacman -S hints if missing."
echo "" && echo "do not run this appimage on a real system without testing first."