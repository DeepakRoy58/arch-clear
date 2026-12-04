#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

binary="$(mktemp /tmp/arch-clear-smoke.XXXXXX)"
trap 'rm -f -- "$binary"' EXIT

go build -tags webkit2_41 -o "$binary" ./cmd/arch-clear
printf 'go build exit: 0\n'
"$binary" --version

set +e
helper_output="$(ARCH_CLEAR_DEMO=1 "$binary" helper 2>&1)"
helper_status=$?
set -e
printf '%s\n' "$helper_output"
if [[ "$helper_status" -ne 1 || "$helper_output" != "helper is disabled in demo mode" ]]; then
    printf 'demo helper check failed with exit %s\n' "$helper_status" >&2
    exit 1
fi
printf 'demo helper exit: %s\n' "$helper_status"
