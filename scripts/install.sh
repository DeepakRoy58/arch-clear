#!/usr/bin/env bash
# arch-clear installer. installs for the current user only, never asks for root.
set -euo pipefail

repo="DeepakRoy58/arch-clear"

usage() {
    cat <<'EOF'
usage: install.sh [options]

  --version <tag>   install a pinned release, skips the api lookup
  --stable          only a non prerelease release
  --uninstall       remove the installed files
  --purge           with --uninstall also remove config and state
  --dry-run         print what would happen, write nothing
  --help            show this help

environment: ARCH_CLEAR_VERSION, XDG_BIN_HOME, XDG_DATA_HOME
EOF
}

say() {
    printf '%s\n' "$*"
}

die() {
    printf 'error: %s\n' "$*" >&2
    exit 1
}

tag_from_json() {
    sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -1
}

resolve_tag() {
    if [[ -n "${ARCH_CLEAR_VERSION:-}" ]]; then
        printf '%s\n' "$ARCH_CLEAR_VERSION"
        return
    fi
    local endpoint="https://api.github.com/repos/$repo/releases?per_page=1"
    if [[ "$stable" == 1 ]]; then
        endpoint="https://api.github.com/repos/$repo/releases/latest"
    fi
    local json tag
    if ! json="$(curl -fsSL --connect-timeout 15 "$endpoint" 2>/dev/null)"; then
        die "could not reach the release api. set ARCH_CLEAR_VERSION=<tag> to skip the lookup"
    fi
    tag="$(printf '%s' "$json" | tag_from_json)"
    if [[ -z "$tag" ]]; then
        die "the release api returned no tag. set ARCH_CLEAR_VERSION=<tag> to skip the lookup"
    fi
    printf '%s\n' "$tag"
}

check_tag() {
    local tag="$1"
    if ! [[ "$tag" =~ ^v[0-9]+\.[0-9]+\.[0-9]+([-.][0-9A-Za-z.]+)?$ ]]; then
        die "refusing an unexpected tag: $tag"
    fi
}

download() {
    local tag="$1" dir="$2"
    local base="https://github.com/$repo/releases/download/$tag"
    local progress=(-sS)
    if [[ -t 1 ]]; then
        progress=(--progress-bar)
    fi
    curl "${progress[@]}" --proto '=https' --tlsv1.2 -fL --retry 3 --connect-timeout 15 \
        "$base/arch-clear-x86_64.AppImage" -o "$dir/arch-clear-x86_64.AppImage" \
        || die "download failed for $tag"
    curl -fsSL --proto '=https' --tlsv1.2 -fL --retry 3 --connect-timeout 15 \
        "$base/arch-clear-x86_64.AppImage.sha256" -o "$dir/arch-clear-x86_64.AppImage.sha256" \
        || die "checksum download failed for $tag"
    [[ -s "$dir/arch-clear-x86_64.AppImage" ]] || die "the downloaded appimage is empty"
    (cd "$dir" && sha256sum -c arch-clear-x86_64.AppImage.sha256 >/dev/null 2>&1) \
        || die "checksum mismatch, nothing was installed"
    chmod +x "$dir/arch-clear-x86_64.AppImage"
}

install_files() {
    local tag="$1" dir="$2"
    local bin_dir="${XDG_BIN_HOME:-$HOME/.local/bin}"
    local data_dir="${XDG_DATA_HOME:-$HOME/.local/share}"
    local target="$bin_dir/arch-clear"
    if [[ "$dry_run" == 1 ]]; then
        say "would install $target from $tag"
        say "would write $data_dir/arch-clear/installed-version"
        return
    fi
    mkdir -p "$bin_dir"
    local temp
    temp="$(mktemp "$bin_dir/.arch-clear.XXXXXX")"
    install -m 0755 "$dir/arch-clear-x86_64.AppImage" "$temp"
    mv -f "$temp" "$target"
    mkdir -p "$data_dir/arch-clear"
    printf '%s\n' "$tag" >"$data_dir/arch-clear/installed-version"
    install_desktop "$dir" "$data_dir" "$target"
    check_libraries "$dir"
    say "installed $target ($tag)"
}

install_desktop() {
    local dir="$1" data_dir="$2" target="$3"
    local extract="$dir/extract"
    mkdir -p "$extract"
    (cd "$extract" && "$dir/arch-clear-x86_64.AppImage" --appimage-extract 'usr/share/icons/*' >/dev/null 2>&1) || true
    local icon_root="$extract/squashfs-root/usr/share/icons"
    if [[ -d "$icon_root" ]]; then
        local icon
        while IFS= read -r -d '' icon; do
            local relative="${icon#"$icon_root/"}"
            install -Dm 0644 "$icon" "$data_dir/icons/$relative"
        done < <(find "$icon_root" -type f -print0)
    fi
    local apps_dir="$data_dir/applications"
    mkdir -p "$apps_dir"
    cat >"$apps_dir/arch-clear.desktop" <<EOF
[Desktop Entry]
Type=Application
Name=arch-clear
Comment=cleaner and uninstaller for arch linux
Exec=$target
Icon=arch-clear
StartupWMClass=arch-clear
Terminal=false
Categories=Utility;
EOF
    command -v update-desktop-database >/dev/null 2>&1 && update-desktop-database "$apps_dir" >/dev/null 2>&1 || true
    if command -v gtk-update-icon-cache >/dev/null 2>&1; then
        gtk-update-icon-cache -f -t "$data_dir/icons/hicolor" >/dev/null 2>&1 || true
    fi
}

check_libraries() {
    local dir="$1"
    local binary="$dir/arch-clear-x86_64.AppImage"
    local extract="$dir/libcheck"
    mkdir -p "$extract"
    (cd "$extract" && "$binary" --appimage-extract 'usr/bin/*' >/dev/null 2>&1) || true
    local exe
    exe="$(find "$extract" -name 'arch-clear' -type f | head -1 || true)"
    [[ -n "$exe" ]] || return 0
    local missing="" linked
    linked="$(ldd "$exe" 2>/dev/null || true)"
    if ! grep -q 'webkit2gtk-4.1' <<< "$linked"; then
        missing="webkit2gtk-4.1 gtk3"
    fi
    if [[ -n "$missing" ]]; then
        say "webkit2gtk-4.1 and gtk3 are missing, install them with your package manager"
        say "arch-clear is installed but cannot open a window until these are installed"
    fi
    case ":$PATH:" in
        *":$HOME/.local/bin:"*) ;;
        *) say "add it to your path: export PATH=\"\$HOME/.local/bin:\$PATH\"" ;;
    esac
}

uninstall() {
    local bin_dir="${XDG_BIN_HOME:-$HOME/.local/bin}"
    local data_dir="${XDG_DATA_HOME:-$HOME/.local/share}"
    local targets=(
        "$bin_dir/arch-clear"
        "$data_dir/applications/arch-clear.desktop"
        "$data_dir/icons/hicolor/256x256/apps/arch-clear.png"
        "$data_dir/arch-clear/installed-version"
    )
    for target in "${targets[@]}"; do
        if [[ -e "$target" ]]; then
            if [[ "$dry_run" == 1 ]]; then
                say "would remove $target"
            else
                rm -f -- "$target"
                say "removed $target"
            fi
        fi
    done
    if [[ "$dry_run" != 1 ]]; then
        rmdir --ignore-fail-on-non-empty "$data_dir/arch-clear" 2>/dev/null || true
    fi
    if [[ "$purge" == 1 ]]; then
        for folder in "$HOME/.config/arch-clear" "$HOME/.local/state/arch-clear"; do
            if [[ -e "$folder" ]]; then
                if [[ "$dry_run" == 1 ]]; then
                    say "would remove $folder"
                else
                    rm -r -- "$folder"
                    say "removed $folder"
                fi
            fi
        done
    fi
}

main() {
    stable=0
    uninstall_mode=0
    purge=0
    dry_run=0
    dir=""
    while [[ $# -gt 0 ]]; do
        case "$1" in
            --version) [[ $# -ge 2 ]] || die "--version needs a tag"; ARCH_CLEAR_VERSION="$2"; shift 2 ;;
            --stable) stable=1; shift ;;
            --uninstall) uninstall_mode=1; shift ;;
            --purge) purge=1; shift ;;
            --dry-run) dry_run=1; shift ;;
            --help|-h) usage; exit 0 ;;
            *) usage >&2; exit 2 ;;
        esac
    done

    if [[ "$(id -u)" == 0 ]]; then
        die "run this as your normal user, not root"
    fi
    if [[ "$(uname -m)" != "x86_64" ]]; then
        die "arch-clear is built for x86_64 only, found $(uname -m)"
    fi
    if [[ "$uninstall_mode" == 1 ]]; then
        uninstall
        exit 0
    fi
    command -v curl >/dev/null 2>&1 || die "curl is required"
    for tool in sha256sum mktemp install; do
        command -v "$tool" >/dev/null 2>&1 || die "$tool is required"
    done

    local tag
    tag="$(resolve_tag)"
    check_tag "$tag"
    dir="$(mktemp -d)"
    trap '[ -n "$dir" ] && rm -r -- "$dir"' EXIT INT TERM
    say "installing arch-clear $tag"
    if [[ "$dry_run" == 1 ]]; then
        say "would download $tag from https://github.com/$repo/releases"
        install_files "$tag" "$dir"
        return
    fi
    download "$tag" "$dir"
    install_files "$tag" "$dir"
    say "start it with arch-clear or from your app menu"
    say "root items need a polkit agent"
    say "uninstall with:"
    say "curl -fsSL https://raw.githubusercontent.com/$repo/main/scripts/install.sh | bash -s -- --uninstall"
}

main "$@"
