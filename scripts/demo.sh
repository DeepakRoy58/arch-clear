#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

if (($# > 0)); then
    printf 'usage: scripts/demo.sh\n' >&2
    exit 2
fi

(
    cd frontend
    npm ci
    npm run build
)
mkdir -p build/bin
go build -tags webkit2_41,production -o build/bin/arch-clear .
export ARCH_CLEAR_DEMO=1
exec ./build/bin/arch-clear
