#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

cd frontend
npm run build
cd "$ROOT"

go build -tags webkit2_41 ./...
printf 'go build exit: 0\n'
go vet -tags webkit2_41 ./...
printf 'go vet exit: 0\n'
go test ./...
printf 'go test exit: 0\n'
