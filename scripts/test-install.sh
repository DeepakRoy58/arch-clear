#!/usr/bin/env bash
# Tests install.sh with a fake curl, a temp HOME and fixtures. Never touches the real home.
set -euo pipefail

root="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
installer="$root/scripts/install.sh"
failures=0

report() {
    local name="$1" ok="$2" detail="${3:-}"
    if [[ "$ok" == 0 ]]; then
        printf 'pass %s %s\n' "$name" "$detail"
    else
        printf 'fail %s %s\n' "$name" "$detail"
        failures=$((failures + 1))
    fi
}

make_fixture() {
    local dir="$1"
    mkdir -p "$dir/bin" "$dir/server" "$dir/fakehome"
    cat >"$dir/bin/curl" <<'CURL'
#!/usr/bin/env bash
# fake curl: serves the fixtures and logs every call
printf '%s\n' "$*" >>"${FAKE_LOG:?}"
output=""
url=""
while [[ $# -gt 0 ]]; do
    case "$1" in
        -o) output="$2"; shift 2 ;;
        http*) url="$1"; shift ;;
        *) shift ;;
    esac
done
case "$url" in
    */releases/latest) cat "$FIXTURE/server/stable.json" ;;
    */releases?per_page=1) cat "$FIXTURE/server/newest.json" ;;
    */releases/download/*/arch-clear-x86_64.AppImage) cp "$FIXTURE/server/arch-clear-x86_64.AppImage" "$output" ;;
    */releases/download/*/arch-clear-x86_64.AppImage.sha256) cp "$FIXTURE/server/arch-clear-x86_64.AppImage.sha256" "$output" ;;
    *) exit 22 ;;
esac
CURL
    chmod +x "$dir/bin/curl"
    printf '#!/usr/bin/env bash\necho 1000\n' >"$dir/bin/id"
    chmod +x "$dir/bin/id"
    printf '#!/usr/bin/env bash\nexit 0\n' >"$dir/server/arch-clear-x86_64.AppImage"
    chmod +x "$dir/server/arch-clear-x86_64.AppImage"
    (cd "$dir/server" && sha256sum arch-clear-x86_64.AppImage >arch-clear-x86_64.AppImage.sha256)
    printf '{"tag_name":"v0.2.0","prerelease":false}\n' >"$dir/server/newest.json"
    printf '{"tag_name":"v0.2.0","prerelease":false}\n' >"$dir/server/stable.json"
}

run_installer() {
    local dir="$1"
    shift
    HOME="$dir/fakehome" XDG_DATA_HOME="$dir/fakehome/.local/share" XDG_CONFIG_HOME="$dir/fakehome/.config" \
        XDG_STATE_HOME="$dir/fakehome/.local/state" XDG_BIN_HOME="$dir/fakehome/.local/bin" \
        FIXTURE="$dir" FAKE_LOG="$dir/curl.log" \
        PATH="$dir/bin:$PATH" bash "$installer" "$@"
}

# 1. happy path
dir="$(mktemp -d)"
make_fixture "$dir"
if run_installer "$dir" >"$dir/out" 2>&1; then
    binary="$dir/fakehome/.local/bin/arch-clear"
    if [[ -f "$binary" && ! -L "$binary" ]] \
        && [[ "$(stat -c %a "$binary")" == 755 ]] \
        && [[ -f "$dir/fakehome/.local/share/arch-clear/installed-version" ]] \
        && [[ -f "$dir/fakehome/.local/share/applications/arch-clear.desktop" ]]; then
        report "happy path" 0 "$(tail -1 "$dir/out")"
    else
        report "happy path" 1 "an expected file is missing or wrong"
    fi
else
    report "happy path" 1 "$(tail -2 "$dir/out")"
fi

# 2. checksum mismatch keeps the old binary
printf 'old binary\n' >"$dir/fakehome/.local/bin/arch-clear"
printf '%064d  arch-clear-x86_64.AppImage\n' 0 >"$dir/server/arch-clear-x86_64.AppImage.sha256"
if run_installer "$dir" >"$dir/out" 2>&1; then
    report "checksum mismatch" 1 "installer exited 0"
else
    if [[ "$(cat "$dir/fakehome/.local/bin/arch-clear")" == "old binary" ]]; then report "checksum mismatch" 0; else report "checksum mismatch" 1 "old binary was replaced"; fi
fi
make_fixture "$dir"

# 3. a bad tag aborts before a download
printf '{"tag_name":"../../x"}\n' >"$dir/server/newest.json"
: >"$dir/curl.log"
if run_installer "$dir" >"$dir/out" 2>&1; then
    report "bad tag" 1 "installer exited 0"
else
    if [[ "$(grep -c 'releases/download' "$dir/curl.log" || true)" == 0 ]]; then report "bad tag" 0 "no download"; else report "bad tag" 1 "it downloaded"; fi
fi
make_fixture "$dir"

# 4. endpoint choice and pinned tag
: >"$dir/curl.log"
run_installer "$dir" --stable >/dev/null 2>&1 || true
if grep -q 'releases/latest' "$dir/curl.log"; then report "stable endpoint" 0; else report "stable endpoint" 1; fi
: >"$dir/curl.log"
run_installer "$dir" --version v9.9.9 >/dev/null 2>&1 || true
if [[ "$(grep -c 'api.github.com' "$dir/curl.log" || true)" == 0 ]]; then report "pinned tag skips api" 0; else report "pinned tag skips api" 1; fi

# 5. root and wrong arch are refused
cp "$dir/bin/id" "$dir/bin/id.user"
printf '#!/usr/bin/env bash\necho 0\n' >"$dir/bin/id"
if run_installer "$dir" >"$dir/out" 2>&1; then report "root refused" 1; else report "root refused" 0; fi
cp "$dir/bin/id.user" "$dir/bin/id"
printf '#!/usr/bin/env bash\necho aarch64\n' >"$dir/bin/uname"
chmod +x "$dir/bin/uname"
if run_installer "$dir" >"$dir/out" 2>&1; then report "arch refused" 1; else report "arch refused" 0; fi
rm -f "$dir/bin/uname"

# 6. dry run writes nothing
before="$(find "$dir/fakehome" | wc -l)"
run_installer "$dir" --dry-run >/dev/null 2>&1 || true
after="$(find "$dir/fakehome" | wc -l)"
if [[ "$before" == "$after" ]]; then report "dry run" 0 "same file count"; else report "dry run" 1 "$before then $after"; fi

# 7. uninstall removes only its files, purge only the two folders
foreign="$dir/fakehome/.local/share/arch-clear/keep.me"
printf 'keep\n' >"$foreign"
mkdir -p "$dir/fakehome/.config/arch-clear" "$dir/fakehome/.local/state/arch-clear"
run_installer "$dir" --uninstall >/dev/null 2>&1
if [[ ! -e "$dir/fakehome/.local/bin/arch-clear" && -e "$foreign" ]]; then report "uninstall" 0; else report "uninstall" 1; fi
run_installer "$dir" --uninstall --purge >/dev/null 2>&1
if [[ ! -e "$dir/fakehome/.config/arch-clear" && ! -e "$dir/fakehome/.local/state/arch-clear" && -e "$foreign" ]]; then report "purge" 0; else report "purge" 1; fi
if run_installer "$dir" --uninstall >/dev/null 2>&1; then report "uninstall idempotent" 0; else report "uninstall idempotent" 1; fi
rm -rf "$dir"

# 8. static gates
for pattern in 'sudo' 'pkexec' 'pacman ' 'eval' 'sh -c' 'rm -rf' 'curl | sh'; do
    if grep -qF -- "$pattern" "$installer"; then report "gate $pattern" 1 "found"; else report "gate $pattern" 0; fi
done
count="$(grep -c 'DeepakRoy58/arch-clear' "$installer" || true)"
if [[ "$count" == 1 ]]; then report "repo constant once" 0 "$count"; else report "repo constant once" 1 "$count"; fi
longest="$(awk '{ if (length > max) max = length } END { print max }' "$installer")"
if [[ "$longest" -le 120 ]]; then report "line length" 0 "$longest"; else report "line length" 1 "$longest"; fi
if command -v shellcheck >/dev/null 2>&1; then
    if shellcheck -x "$installer" "$root/scripts/test-install.sh"; then report "shellcheck" 0; else report "shellcheck" 1; fi
else
    report "shellcheck" 0 "not installed"
fi

printf '%d failures\n' "$failures"
[[ "$failures" == 0 ]]
